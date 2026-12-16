package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A local record (store spec §2, modes ① and ②): the SQLite file is the
// record itself, and no command reaches GitHub. Every command keeps its
// checks, refusals and exit codes, because it makes the same calls as with
// GitHub: in a local record, ghCall answers them from the record (localgh.go)
// instead of running gh, and a write is one event in one BEGIN IMMEDIATE
// transaction.

// local is the record this command works on, nil with GitHub.
var local *store

// localRemote is the remote a local record folds with: its own notes carry
// their ids, and no remote_ref is read.
const localRemote = "local"

var (
	errNotLocal  = errors.New("not a local record")
	errOlderRec  = errors.New("a local record of an older schema: run coord export with the bunker version that wrote it, then coord init --local --name NEW --import FILE with this one, and move the old file out of its folder")
	nameRx       = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	localOpt     bool
	nameOpt      string
	sharedGroup  string
	importOpt    string
	jsonlOpt     bool
	recordFromDB bool // BUNKER_DB named the record
)

// localPath is where init --local creates the record: BUNKER_DB, else
// local-<name>.db in the bunker directory.
func localPath(name string) string {
	if p := os.Getenv("BUNKER_DB"); p != "" {
		return p
	}
	return filepath.Join(dataDir(), "local-"+name+".db")
}

// localRecords are the local records in dir, backups of a move left out.
func localRecords(dir string) []string {
	ps, _ := filepath.Glob(filepath.Join(dir, "local-*.db"))
	var out []string
	for _, p := range ps {
		if !strings.Contains(filepath.Base(p), ".moved-") {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// openLocal opens an existing local record; errNotLocal when p is a cache.
func openLocal(p string) (*store, error) {
	s := &store{path: p, remote: localRemote}
	if err := s.open(false, func() error { return s.prepareLocal("") }); err != nil {
		return nil, err
	}
	return s, nil
}

// prepareLocal reads a local record's meta, or with name creates one.
func (s *store) prepareLocal(name string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = 'meta'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if name == "" {
			return errNotLocal
		}
		if _, err := tx.Exec(schemaSQL + searchCreateSQL); err != nil {
			return err
		}
		for _, kv := range [][2]string{
			{"schema_version", strconv.Itoa(schemaVersion)},
			{"derived_version", strconv.Itoa(derivedVersion)},
			{"instance", newULID()},
			{"mode", "local"},
			{"remote", "local:" + name},
			{"name", name},
			{"created_at", nowMS()},
		} {
			if err := metaSet(tx, kv[0], kv[1]); err != nil {
				return err
			}
		}
	}
	switch m := metaGet(tx, "mode"); m {
	case "local", "moved":
		s.mode = m
	default:
		return errNotLocal
	}
	sv, _ := strconv.Atoi(metaGet(tx, "schema_version"))
	switch {
	case sv > schemaVersion:
		return errNewerSchema
	case sv < schemaVersion:
		// A record is never dropped and rebuilt as a cache is.
		return errOlderRec
	}
	s.instance = metaGet(tx, "instance")
	s.name = metaGet(tx, "name")
	s.target = metaGet(tx, "remote")
	s.done = metaGet(tx, "moved_done") == "1"
	if dv, _ := strconv.Atoi(metaGet(tx, "derived_version")); dv != derivedVersion {
		if dv > derivedVersion {
			return errNewerSchema
		}
		if err := rebuildDerived(tx, s.remote); err != nil {
			return err
		}
		if err := metaSet(tx, "derived_version", strconv.Itoa(derivedVersion)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// chooseRecord picks the record (docs/REFERENCE.md "A record on this
// machine only"): the local record BUNKER_DB names, else the one local record
// in the bunker directory when neither --repo nor COORD_REPO names a
// repository; otherwise GitHub, as before. A
// record moved to GitHub sends what reached it late and hands over to the
// cache of its repository.
func chooseRecord() {
	switch cmdName {
	case "init", "version", "context-check", "", "-h", "--help", "help":
		return
	}
	p := os.Getenv("BUNKER_DB")
	if p != "" {
		if !isFile(p) {
			return
		}
		recordFromDB = true
	} else {
		if cmdName != "remote" && (repo != "" || os.Getenv("COORD_REPO") != "") {
			return
		}
		ps := localRecords(dataDir())
		switch len(ps) {
		case 0:
			return
		case 1:
			p = ps[0]
		default:
			die("more than one local record in " + dataDir() + " (" + strings.Join(ps, ", ") + "): set BUNKER_DB to the one to use")
		}
	}
	s, err := openLocal(p)
	switch {
	case errors.Is(err, errNotLocal):
		if cmdName == "remote" {
			die(p + " is a cache of a GitHub repository, not a local record; nothing to move")
		}
		return
	case errors.Is(err, errNewerSchema):
		die("the local record " + p + " was written by a newer coord; update bunker (nothing written)")
	case err != nil && codexSandboxBlocked(filepath.Dir(p)):
		codexSandboxStop("cannot open the local record "+p+" ("+err.Error()+")", filepath.Dir(p))
	case err != nil:
		die("cannot open the local record " + p + " (" + err.Error() + "); nothing written")
	}
	if cmdName == "remote" {
		// The move reaches GitHub; the record is what it reads.
		if repo != "" {
			die("remote add names the repository itself: drop --repo")
		}
		moveRec = s
		return
	}
	if s.done {
		movedOver(s)
		return
	}
	if repo != "" {
		die("--repo names a GitHub repository, but this machine's record is the local record " + p + ", which has none: drop --repo (to use GitHub instead, unset BUNKER_DB or move the local record aside)")
	}
	if recordFromDB && os.Getenv("COORD_REPO") != "" {
		die("COORD_REPO names a GitHub repository, but BUNKER_DB names the local record " + p + ", which has none: unset one of them")
	}
	local, cache, cacheOn = s, s, true
	repo, repoFrom = "local/"+s.name, "local"
	me, meRead = "", true
}

// localSetup prepares a command on a local record; it ends the ones that
// have nothing to do there.
func localSetup() {
	switch cmdName {
	case "sync":
		fmt.Printf("%s is a local record: nothing to sync\n", local.path)
		exit(0)
	case "push":
		fmt.Println("outbox empty (a local record writes each event at once)")
		exit(0)
	case "init":
		die("init: " + local.path + " already exists")
	}
}

// movedOver: a record whose move to GitHub is done (§10.6) sends the writes
// that reached it after the move's last pass, and the command goes on with
// the cache of its repository; under COORD_NO_PUSH it sends nothing.
func movedOver(s *store) {
	r := strings.TrimPrefix(s.target, "github:")
	if moved := metaGet(s.db, "moved_repo"); moved != "" {
		r = moved
	}
	if repo != "" && asciiLower(repo) != asciiLower(r) {
		die("the local record " + s.path + " moved to " + r + ", not " + repo + "; drop --repo or name " + r)
	}
	if n := s.unpushed(); n > 0 && os.Getenv("COORD_NO_PUSH") == "" {
		saved := repo
		repo = r
		if err := s.pushMove(r, false); err != nil {
			warn(plural(n, "write", "writes") + " made to " + s.path + " during its move to " + r + " could not be sent yet (" + err.Error() + "); the next command tries again")
		}
		repo = saved
	}
	if repo == "" {
		repo, repoFrom = r, movedFrom
	}
	cacheFile = filepath.Join(filepath.Dir(s.path), cacheName(r))
	s.db.Close()
}

// cacheFile is the cache a moved record hands over to.
var cacheFile string

const movedFrom = "the moved local record"

// localActor is the actor of a local event: the one given, else this
// host's as coord names it (OPERATE §9), else "unknown".
func localActor() string {
	if actor != "" {
		return actor
	}
	if a := os.Getenv("COORD_ACTOR"); a != "" {
		return a
	}
	if a := hostActor(); a != "" {
		return a
	}
	return "unknown"
}

// cmdInitLocal: init --local [--name N] [--shared-group G] [--import FILE].
func cmdInitLocal() {
	if github != "" {
		die("init takes --local or --github OWNER/NAME, not both")
	}
	if repo != "" {
		die("a local record has no repository: drop --repo")
	}
	name := nameOpt
	if name == "" {
		name = "default"
	}
	if !nameRx.MatchString(name) || name == "." || name == ".." {
		die("--name '" + name + "' is not a record name (letters, digits, . _ -)")
	}
	p := localPath(name)
	if _, err := os.Stat(p); err == nil {
		die(p + " already exists; nothing written")
	}
	// The export is read before anything is made, so a refused one leaves
	// no folder.
	var evs []exportRow
	if importOpt != "" {
		evs = readExport(importOpt)
	}
	dir := filepath.Dir(p)
	// A share that cannot work is refused before anything is made.
	var gid = -1
	if sharedGroup != "" {
		gid = groupID(sharedGroup)
		// A folder made here would be this account's alone (0700).
		if up := filepath.Dir(dir); !isDir(up) {
			die("make " + up + " first, where every account that shares the record can reach it; nothing written")
		}
		if c := closedAbove(dir, gid); c != "" {
			die("cannot share the record with group " + sharedGroup + ": " + c + " lets no other account through to " + dir + ": " + closedFix(dir, len(localRecords(dir)) > 0) + "; nothing written")
		}
		if st, err := os.Stat(dir); err == nil && uidOf(st) != os.Getuid() && os.Getuid() != 0 && !sharedAs(st, gid) {
			die(dir + " is another account's and not shared with group " + sharedGroup + ": its owner or an administrator makes it group " + sharedGroup + " and mode 2770 (chgrp " + sharedGroup + " " + dir + "; chmod 2770 " + dir + "), then run the same command again; nothing written")
		}
	}
	// A refusal after the folder is made removes the folders this run made,
	// deepest first, stopping at one that is not empty.
	var made []string
	for d := dir; !isDir(d) && filepath.Dir(d) != d; d = filepath.Dir(d) {
		made = append(made, d)
	}
	refuse := func(msg string) {
		for _, d := range made {
			if os.Remove(d) != nil {
				break
			}
		}
		die(msg)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		die("cannot create " + dir + " (" + err.Error() + ")")
	}
	if fs, known := networkFS(dir); known && fs != "" {
		refuse(dir + " is on a network filesystem (" + fs + "), where SQLite can lose a record: set BUNKER_DIR (or BUNKER_DB) to a local disk; nothing written")
	} else if !known {
		warn("cannot tell the filesystem of " + dir + "; keep the record on a local disk")
	}
	if f := syncFolder(dir); f != "" {
		refuse(dir + " is inside a folder " + f + " syncs, which copies a database file half-written: set BUNKER_DIR (or BUNKER_DB) outside it; nothing written")
	}
	if sharedGroup != "" {
		if err := shareDir(dir, gid); err != nil {
			refuse("cannot share " + dir + " with group " + sharedGroup + " (" + err.Error() + "); nothing written")
		}
	}
	if gid >= 0 {
		f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o660)
		if err != nil {
			die("cannot create " + p + " (" + err.Error() + ")")
		}
		f.Close()
		if err := shareFile(p, gid); err != nil {
			os.Remove(p)
			refuse("cannot share " + p + " with group " + sharedGroup + " (" + err.Error() + "); nothing written")
		}
	}
	s := &store{path: p, remote: localRemote}
	if err := s.open(true, func() error { return s.prepareLocal(name) }); err != nil {
		os.Remove(p)
		refuse("cannot create the local record " + p + " (" + err.Error() + ")")
	}
	n, skipped := 0, 0
	if evs != nil {
		var err error
		n, skipped, err = s.importRows(evs)
		if err != nil {
			s.db.Close()
			for _, x := range []string{p, p + "-wal", p + "-shm"} {
				os.Remove(x)
			}
			refuse("cannot import " + importOpt + " (" + err.Error() + "); nothing written")
		}
	}
	// A Bunker memory is given the page, as doctor --fix gives a repository;
	// a folder that still holds the old page gets it from the move instead.
	if isFile(filepath.Join(s.recordDir(), filepath.FromSlash(oldPage))) {
		warn(oldLayoutHint)
	} else if pg := filepath.Join(s.recordDir(), pagePath); !isFile(pg) {
		if err := addRecordFile(s.recordDir(), pg, pageTemplate); err != nil {
			warn("cannot write " + pg + " (" + err.Error() + "); coord doctor --fix adds it")
		}
	}
	items, notes, _ := s.counts()
	fmt.Printf("created the local record %s", p)
	if importOpt != "" {
		fmt.Printf(": imported %s from %s, %s, %s", plural(n, "event", "events"), importOpt, plural(items, "item", "items"), plural(notes, "note", "notes"))
		if skipped > 0 {
			fmt.Printf("; %s still queued for GitHub in the export left out", plural(skipped, "write", "writes"))
		}
	}
	fmt.Println()
	if sharedGroup != "" {
		mode := "2770"
		if st, err := os.Stat(dir); err == nil && !sharedAs(st, gid) {
			mode = fmt.Sprintf("%04o", st.Mode().Perm())
		}
		fmt.Printf("shared with group %s: %s %s, the record 0660\n", sharedGroup, dir, mode)
		for _, f := range sharedFolders(dir) {
			if _, left, err := f.share(gid); err != nil {
				warn("cannot share " + f.path + " with group " + sharedGroup + " (" + err.Error() + "); coord doctor --fix --shared-group " + sharedGroup + " tries again")
			} else if left != "" {
				warn(filepath.Join(f.path, left) + " is another account's, and the group cannot use it: " + theirsFix)
			}
		}
	}
}

// syncFolder names the file-sync service whose folder holds dir, "" for none.
func syncFolder(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for _, seg := range strings.Split(filepath.ToSlash(abs), "/") {
		l := asciiLower(seg)
		switch {
		case strings.HasPrefix(l, "dropbox"):
			return "Dropbox"
		case strings.HasPrefix(l, "onedrive"):
			return "OneDrive"
		case l == "google drive" || l == "googledrive" || strings.HasPrefix(l, "googledrive-") || l == "my drive":
			return "Google Drive"
		case l == "mobile documents" || l == "icloud drive" || l == "icloud~":
			return "iCloud Drive"
		case l == "cloudstorage":
			return "a cloud storage provider"
		case l == "box" || l == "box sync" || l == "pcloud drive" || l == "sync":
			return seg
		}
	}
	return ""
}

// groupID is the id of group g, or the command stops.
func groupID(g string) int {
	if runtime.GOOS == "windows" {
		die("--shared-group needs macOS or Linux: sharing a record with a group of OS accounts uses their POSIX group, which Windows files do not have")
	}
	gr, err := user.LookupGroup(g)
	if err != nil {
		if gr, err = user.LookupGroupId(g); err != nil {
			die("no group " + g + " on this machine: an administrator makes it and adds every account that shares the record, each account signs out and in again, then run the same command again; nothing written")
		}
	}
	id, err := strconv.Atoi(gr.Gid)
	if err != nil {
		die("group " + g + " has no numeric id here (--shared-group needs a POSIX group)")
	}
	return id
}

// shareDir makes dir group gid's, 2770: new files there take the group. A
// folder already so (one an administrator prepared, owned by root) is left
// as it is, since only its owner could change it.
func shareDir(dir string, gid int) error {
	if st, err := os.Stat(dir); err == nil && sharedAs(st, gid) {
		return nil
	}
	if err := chgrp(dir, gid); err != nil {
		return err
	}
	return os.Chmod(dir, 0o2770|os.ModeSetgid)
}

// chgrp gives p group gid. Unix lets an owner give its file only a group it
// is in, so a refusal on a file of this account's says it is not in the
// group, or joined it after signing in.
func chgrp(p string, gid int) error {
	err := os.Chown(p, -1, gid)
	if errors.Is(err, fs.ErrPermission) {
		if st, e := os.Stat(p); e == nil && uidOf(st) == os.Getuid() {
			return errNotMember
		}
	}
	return err
}

// sharedAs says whether a folder is group gid's with mode exactly 2770, as
// shareDir leaves it.
func sharedAs(st os.FileInfo, gid int) bool {
	return gidOf(st) == gid && st.Mode()&os.ModeSetgid != 0 && st.Mode().Perm() == 0o770
}

var errNotMember = errors.New("this account is not in the group yet: an administrator adds it, then it signs out and in again")

// closedAbove names the first folder above dir, links resolved, that
// another account of group gid cannot search ("" when none): no search bit
// for others, and its group not gid or no search bit for it. That is a
// home's ~/.local made 0700, a Mac's ~/Library, or a home 0750 of a group of
// its own. One cheap look at the mode bits: ACLs are out of scope, and a
// folder of another group both accounts happen to be in (a Mac's staff)
// counts as closed, so the record goes to a folder both reach.
func closedAbove(dir string, gid int) string {
	a, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(a); err == nil {
		a = r
	} else if r, err := filepath.EvalSymlinks(filepath.Dir(a)); err == nil {
		a = filepath.Join(r, filepath.Base(a))
	}
	for p := filepath.Dir(a); ; p = filepath.Dir(p) {
		if st, err := os.Stat(p); err == nil {
			m := st.Mode().Perm()
			if m&0o001 == 0 && (gidOf(st) != gid || m&0o010 == 0) {
				return p
			}
		}
		if filepath.Dir(p) == p {
			return ""
		}
	}
}

// closedFix is what to do when a folder above dir lets no other account
// through. A record already in dir (has) moves whole, its -wal holding
// what was written last, so none is made again empty; a record BUNKER_DB
// names is found again by BUNKER_DB.
func closedFix(dir string, has bool) string {
	set := "set BUNKER_DIR to that folder for each account"
	if os.Getenv("BUNKER_DB") != "" {
		set = "point BUNKER_DB at the record's .db file there for each account"
	}
	if has {
		return "move everything in " + dir + " (the record's .db, -wal and -shm, BUNKER.md and the folders beside them) into a folder every account that shares the record can reach, then " + set
	}
	return "keep the record in a folder every account that shares it can reach, and " + set
}

// sharedFolder is a folder beside a record that sharing it with a group
// shares too, and the files there it covers, with the group bits a member
// needs on them: read for media/ (a kept file is never rewritten), read and
// execute for bin/.
type sharedFolder struct {
	path string
	need os.FileMode
	file func(name string) bool
}

// sharedFolders are media/, and bin/, where the launcher keeps coord, when the
// record's folder is bunker's data directory, the launcher's: a member of the
// group runs coord there, downloads another version and reads stored files.
func sharedFolders(dir string) []sharedFolder {
	fs := []sharedFolder{{filepath.Join(dir, "media"), 0o040, func(n string) bool { return !strings.HasPrefix(n, ".") }}}
	a, _ := filepath.Abs(dir)
	if b, _ := filepath.Abs(dataDir()); a == b {
		fs = append(fs, sharedFolder{filepath.Join(dir, "bin"), 0o050, func(n string) bool { return strings.HasPrefix(n, "coord-") }})
	}
	return fs
}

// groupShared says whether a record's folder is shared with its group, as
// shareDir leaves it: group rwx and setgid, on every system. Writers and
// the launcher share what they make there by the same test.
func groupShared(st os.FileInfo) bool {
	return st.Mode()&os.ModeSetgid != 0 && st.Mode().Perm()&0o070 == 0o070
}

// subShared says whether a folder inside a shared one is the group's to
// write in: as groupShared, or group rwx alone on macOS, which gives a new
// file or folder its folder's group without setgid.
func subShared(st os.FileInfo) bool {
	return groupShared(st) || runtime.GOOS == "darwin" && st.Mode().Perm()&0o070 == 0o070
}

// fits says whether a member of group gid can use a file the folder covers:
// f.need in its group bits and the group gid, or f.need for any account
// (0644 in media/, 0755 in bin/), so one another account wrote needs no
// chown. The group bits count for a member of the file's group whatever
// the other bits say (0705 is not the group's).
func (f sharedFolder) fits(st os.FileInfo, gid int) bool {
	m := st.Mode().Perm()
	return m&f.need == f.need && (gidOf(st) == gid || m&(f.need>>3) == f.need>>3)
}

// unfit names the first file the folder covers that does not fit and is
// this account's, and the first that is another account's, following no
// link.
func (f sharedFolder) unfit(gid int) (mine, theirs string) {
	es, _ := os.ReadDir(f.path)
	for _, e := range es {
		if !e.Type().IsRegular() || !f.file(e.Name()) {
			continue
		}
		st, err := e.Info()
		switch {
		case err != nil || f.fits(st, gid):
		case uidOf(st) == os.Getuid():
			if mine == "" {
				mine = e.Name()
			}
		case theirs == "":
			theirs = e.Name()
		}
	}
	return mine, theirs
}

// share makes the folder group gid's, 2770, and gives each file it covers
// that does not fit the group and f.need, following no link (the folder
// itself may be one). A file of another account it cannot change does not
// stop the others; it names the first such. It says whether there was a
// folder.
func (f sharedFolder) share(gid int) (had bool, left string, err error) {
	st, err := os.Lstat(f.path)
	if err != nil || !st.IsDir() {
		return false, "", nil
	}
	if gidOf(st) != gid || !subShared(st) {
		if err := shareDir(f.path, gid); err != nil {
			return true, "", err
		}
	}
	es, err := os.ReadDir(f.path)
	if err != nil {
		return true, "", err
	}
	for _, e := range es {
		if !e.Type().IsRegular() || !f.file(e.Name()) {
			continue
		}
		st, err := e.Info()
		if err != nil {
			return true, left, err
		}
		if f.fits(st, gid) {
			continue
		}
		p := filepath.Join(f.path, e.Name())
		err = chgrp(p, gid)
		if err == nil {
			err = os.Chmod(p, st.Mode().Perm()|f.need)
		}
		switch {
		case err == nil:
		case uidOf(st) != os.Getuid():
			if left == "" {
				left = e.Name()
			}
		default:
			return true, left, err
		}
	}
	return true, left, nil
}

// shareFile makes a record file group gid's, 0660; SQLite gives its -wal and
// -shm the same mode.
func shareFile(p string, gid int) error {
	if err := chgrp(p, gid); err != nil {
		return err
	}
	return os.Chmod(p, 0o660)
}

// localDoctor: doctor on a local record (store spec §9.2 and §9.3).
func localDoctor() {
	flag := ""
	if fix {
		flag = " --fix"
	}
	fmt.Printf("# coord doctor (local record %s)%s\n", local.path, flag)
	row("ok", fmt.Sprintf("record: %s, schema %d, derived %d", local.mode, schemaVersion, derivedVersion))
	switch local.mode {
	case "moved":
		row("ask", "record: moving to "+strings.TrimPrefix(local.target, "github:")+", not done; run coord remote add github "+strings.TrimPrefix(local.target, "github:")+" again to finish")
	default:
		row("info", "GitHub: not used (a local record makes no GitHub call)")
	}
	recordChecks(local.path)
	localLayoutRows(local)
	if refs := checkinRows(""); len(refs) > 0 && fix {
		deleteCheckins(refs)
	}
	row("ok", "outbox: none (a local record writes each event at once)")
	items, notes, _ := local.counts()
	row("info", "record: "+plural(items, "item", "items")+", "+plural(notes, "note", "notes"))
	if n := len(localRecords(filepath.Dir(local.path))); n > 1 && !recordFromDB {
		row("ask", "more than one local record in "+filepath.Dir(local.path)+": set BUNKER_DB to the one to use")
	}
	cacheChecked = true
	doctorEnd()
}

// recordChecks are the §9.2 and §9.3 rows of a database file p: its
// directory can be written and is on a local disk, and the modes of the
// file, its -wal and its -shm let the same users write all three.
func recordChecks(p string) {
	dir := filepath.Dir(p)
	if err := dirWritable(dir); err != nil {
		row("ask", "directory "+dir+" cannot be written ("+err.Error()+"): allow it in the agent's sandbox ("+docsURL+"docs/REFERENCE.md#sandboxes), set BUNKER_DIR, or, if it is shared with a group, an administrator adds this account to the group and it signs in again")
	} else {
		row("ok", "directory "+dir+" is writable")
	}
	switch fs, known := networkFS(dir); {
	case !known:
		row("info", "directory "+dir+": its filesystem cannot be told here; keep it on a local disk")
	case fs != "":
		row("ask", "directory "+dir+" is on a network filesystem ("+fs+"), where SQLite can corrupt the file: set BUNKER_DIR to a local disk")
	default:
		row("ok", "directory "+dir+" is on a local disk")
	}
	if f := syncFolder(dir); f != "" {
		row("ask", "directory "+dir+" is inside a folder "+f+" syncs, which copies a database half-written: set BUNKER_DIR outside it")
	}
	fileModes(p)
}

// fileModes reports the modes of p, p-wal and p-shm; with doctor --fix
// --shared-group G it shares them (and the directory) with G.
func fileModes(p string) {
	dir := filepath.Dir(p)
	gid := -1
	if fix && sharedGroup != "" {
		gid = groupID(sharedGroup)
	} else if st, err := os.Stat(p); err == nil {
		gid = gidOf(st)
	}
	closed := closedAbove(dir, gid)
	// A share refused here gives the modes row no hint to share.
	hint := "; to share it with other OS users, coord doctor --fix --shared-group G"
	if closed != "" {
		hint = ""
	}
	if fix && sharedGroup != "" && closed == "" {
		err := shareDir(filepath.Dir(p), gid)
		for _, f := range []string{p, p + "-wal", p + "-shm"} {
			if _, e := os.Stat(f); e == nil && err == nil {
				err = shareFile(f, gid)
			}
		}
		if err != nil {
			row("ask", "cannot share "+p+" with group "+sharedGroup+" ("+err.Error()+")")
			hint = ""
		} else {
			row("ok", "shared "+filepath.Dir(p)+" (2770) and "+filepath.Base(p)+", -wal and -shm (0660) with group "+sharedGroup)
		}
		for _, f := range sharedFolders(filepath.Dir(p)) {
			shareRow(f, gid, "group "+sharedGroup)
		}
	}
	// Windows keeps no POSIX mode or group: the bits Go shows say nothing
	// of who can use the files.
	if runtime.GOOS == "windows" {
		return
	}
	var modes []string
	var first os.FileMode
	same := true
	for i, f := range []string{p, p + "-wal", p + "-shm"} {
		st, err := os.Stat(f)
		if err != nil {
			modes = append(modes, filepath.Base(f)+" none")
			continue
		}
		m := st.Mode().Perm()
		if i == 0 {
			first = m
		} else if m != first {
			same = false
		}
		modes = append(modes, fmt.Sprintf("%s %04o%s", filepath.Base(f), m, groupOf(st)))
	}
	t := "modes: " + strings.Join(modes, ", ")
	switch {
	case closed != "" && (first&0o060 == 0o060 || fix && sharedGroup != ""):
		row("ask", t+": not shared, since "+closed+" lets no other account through: "+closedFix(dir, true))
	case !same:
		row("ask", t+": they differ, so another user may read but not write; coord doctor --fix --shared-group G shares all three")
	case first&0o060 == 0o060:
		row("ok", t+" (shared with the group)")
	default:
		row("ok", t+" (this OS user only"+hint+")")
	}
	// A record shared with its group in a folder that lost its setgid (a
	// chmod, or a copy or restore into another folder): what is written there
	// from then on is not the group's. --fix makes the folder 2770 again,
	// with the record's group.
	if st, err := os.Stat(dir); err == nil && same && first&0o060 == 0o060 && !groupShared(st) && !(fix && sharedGroup != "") {
		rec, _ := os.Stat(p) // read above, for first
		why := fmt.Sprintf("%s: %04o, so new files there are not shared with the group the record is", dir, st.Mode().Perm())
		switch {
		case uidOf(st) != os.Getuid():
			row("ask", why+"; its owner runs coord doctor --fix")
		case !fix:
			row("fix", why+"; --fix makes it 2770 with the record's"+groupOf(rec))
		default:
			if err := shareDir(dir, gidOf(rec)); err != nil {
				shareAsk(dir, "the record's group", err)
			} else {
				row("ok", "shared "+dir+" (2770) with the record's"+groupOf(rec)+" again")
			}
		}
	}
	// bin/ and media/ of a shared folder, then the files there share covers
	// (a folder shared before they were, or a file one account kept as its
	// own): --fix shares them with the folder's own group, and a file or
	// folder of another account is its owner's to share.
	if st, err := os.Stat(dir); err == nil && groupShared(st) && !(fix && sharedGroup != "") {
		gid := gidOf(st)
		for _, f := range sharedFolders(filepath.Dir(p)) {
			b, err := os.Lstat(f.path)
			if err != nil || !b.IsDir() {
				continue
			}
			why := ""
			switch m := b.Mode().Perm(); {
			case gidOf(b) != gid:
				why = strings.TrimPrefix(groupOf(b), " ") + ", not the folder's" + groupOf(st) + ", so another account in the group may not use it"
			case !subShared(b) && m&0o070 == 0o070:
				why = fmt.Sprintf("%04o, so a file made there may not take the folder's group", m)
			case !subShared(b):
				why = fmt.Sprintf("%04o, so another account in the group cannot use it", m)
			}
			if why != "" {
				switch {
				case uidOf(b) != os.Getuid():
					row("ask", f.path+": "+why+", and it is another account's: its owner runs coord doctor --fix")
				case !fix:
					row("fix", f.path+": "+why+"; --fix shares it with the folder's group")
				default:
					shareRow(f, gid, "the folder's group")
				}
				continue
			}
			mine, theirs := f.unfit(gid)
			switch {
			case mine == "":
			case !fix:
				row("fix", filepath.Join(f.path, mine)+": another account in the group cannot use it; --fix shares it with the folder's group")
			default:
				shareRow(f, gid, "the folder's group")
				continue // its row names a file it could not share
			}
			if theirs != "" {
				theirsRow(filepath.Join(f.path, theirs))
			}
		}
	}
}

// theirsFix is what makes a file of another account the group's.
const theirsFix = "its owner runs coord doctor --fix, or removes it"

func theirsRow(p string) {
	row("ask", p+": another account in the group cannot use it, and it is another account's: "+theirsFix)
}

// shareRow shares f with group gid and gives its rows: ok, the file of
// another account it left, or what stopped it.
func shareRow(f sharedFolder, gid int, with string) {
	had, left, err := f.share(gid)
	switch {
	case err != nil:
		shareAsk(f.path, with, err)
		return
	case had:
		row("ok", "shared "+f.path+" (2770) and its files with "+with)
	}
	if left != "" {
		theirsRow(filepath.Join(f.path, left))
	}
}

// shareAsk is the row for a folder share could not share: the account that
// owns what the error names runs coord doctor --fix.
func shareAsk(path, with string, err error) {
	if errors.Is(err, errNotMember) {
		row("ask", "cannot share "+path+" with "+with+" ("+err.Error()+")")
		return
	}
	who := path
	var pe *fs.PathError
	if errors.As(err, &pe) {
		who = pe.Path
	}
	row("ask", "cannot share "+path+" with "+with+" ("+err.Error()+"): the owner of "+who+" runs coord doctor --fix")
}

// cmdExport: export [--jsonl] prints every event in seq order (docs/SYNC.md).
func cmdExport() {
	if arg(0) != "" {
		die("export takes no argument")
	}
	s := cache
	if s == nil {
		s = openCache(repo)
		if s == nil {
			die("no cache of " + repo + " to export")
		}
	}
	rows, err := s.db.Query(`select e.id, e.item, e.kind, e.actor, e.origin, e.at, e.data, o.event is not null
		from event e left join outbox o on o.event = e.id order by e.seq`)
	if err != nil {
		die(err.Error())
	}
	defer rows.Close()
	w := os.Stdout
	n := 0
	if !jsonlOpt {
		w.WriteString("[")
	}
	for rows.Next() {
		var r exportRow
		var data string
		var pending bool
		if err := rows.Scan(&r.ID, &r.Item, &r.Kind, &r.Actor, &r.Origin, &r.At, &data, &pending); err != nil {
			die(err.Error())
		}
		d := decodeData(data)
		if pending {
			// A queued write keeps its command to replay; the export keeps the event.
			delete(d, "replay")
			delete(d, "sent")
			r.Pending = true
		}
		r.Data = d
		line := r.json()
		if jsonlOpt {
			w.WriteString(line + "\n")
		} else {
			if n > 0 {
				w.WriteString(",")
			}
			w.WriteString("\n" + line)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		die(err.Error())
	}
	if !jsonlOpt {
		if n > 0 {
			w.WriteString("\n")
		}
		w.WriteString("]\n")
	}
}

// exportRow is one event as export prints it (§3.3's row without seq).
type exportRow struct {
	ID, Item, Kind, Actor, Origin, At string
	Data                              map[string]interface{}
	Pending                           bool
}

func (r exportRow) json() string {
	o := obj{{"id", r.ID}, {"item", r.Item}, {"kind", r.Kind}, {"actor", r.Actor}, {"origin", r.Origin}, {"at", r.At}, {"data", r.Data}}
	if r.Pending {
		o = append(o, kv{"pending", true})
	}
	return compact(o)
}

var eventKinds = map[string]bool{"item.open": true, "item.edit": true, "body.revise": true, "note.add": true,
	"note.edit": true, "state.set": true, "item.close": true, "item.reopen": true}

// readExport reads an export, a JSON array or JSON lines, or stops.
func readExport(path string) []exportRow {
	b := readBytes(path)
	// coord export prints UTF-8 with no byte order mark. Windows
	// PowerShell's > and Out-File write one, after reading a program's
	// output in the console's code page, so the non-ASCII text of such a
	// file may already be lost.
	if bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}) || bytes.HasPrefix(b, []byte{0xff, 0xfe}) || bytes.HasPrefix(b, []byte{0xfe, 0xff}) {
		die(path + " starts with a byte order mark, which coord export never writes; Windows PowerShell's > and Out-File write one and may change non-ASCII text on the way: write the export with Git Bash's >, which keeps the bytes (from PowerShell: & 'C:\\Program Files\\Git\\bin\\bash.exe' -c 'COORD export > FILE', COORD being the coord you run, as a /c/... path), then import that file; nothing written")
	}
	vs, ok := decodeAll(b)
	if !ok {
		die(path + " is not an export of coord (JSON, or JSON lines)")
	}
	if len(vs) == 1 {
		if a, isArr := vs[0].([]interface{}); isArr {
			vs = a
		}
	}
	out := []exportRow{}
	for i, v := range vs {
		m, _ := v.(map[string]interface{})
		r := exportRow{ID: dStr(m, "id"), Item: dStr(m, "item"), Kind: dStr(m, "kind"), Actor: dStr(m, "actor"),
			Origin: dStr(m, "origin"), At: dStr(m, "at"), Pending: m["pending"] == true}
		r.Data, _ = m["data"].(map[string]interface{})
		if r.ID == "" || r.Item == "" || !eventKinds[r.Kind] || r.Origin == "" || r.At == "" || r.Data == nil {
			die(fmt.Sprintf("%s: event %d is not an event row (id, item, kind, actor, origin, at, data)", path, i+1))
		}
		out = append(out, r)
	}
	return out
}

// importRows puts the rows into the record, in their order: put-if-absent by
// event id. Writes still queued for GitHub in the export are left out.
func (s *store) importRows(rows []exportRow) (n, skipped int, err error) {
	err = s.tx(func(tx *sql.Tx) error {
		for _, r := range rows {
			if r.Pending {
				skipped++
				continue
			}
			res, err := tx.Exec(`insert into event(id, item, kind, actor, origin, at, data) values(?, ?, ?, ?, ?, ?, ?)
				on conflict(id) do nothing`, r.ID, r.Item, r.Kind, r.Actor, r.Origin, r.At, encodeData(r.Data))
			if err != nil {
				return err
			}
			if c, _ := res.RowsAffected(); c == 1 {
				n++
			}
		}
		return rebuildDerived(tx, s.remote)
	})
	return
}

// localOrigin says an event was written to a local record: its origin is the
// record's instance, not github or a cache's coord:<instance>. Its state
// changes reach the item through the fold (§6.1), not through labels.
func localOrigin(origin string) bool {
	return origin != "" && origin != "github" && !strings.HasPrefix(origin, "coord:")
}

// stateLabel is the canonical name of a state's label.
func stateLabel(word string) string {
	w := strings.ReplaceAll(word, "-", " ")
	for _, l := range canon() {
		if lword(l.name) == w {
			return l.name
		}
	}
	return ""
}

func withoutStates(ls []string, which string) []string {
	out := []string{}
	for _, l := range ls {
		w := lword(l)
		if isStateWord(w) && (which == "" || w == which) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// localLabels applies a local event's state change to the item's labels:
// state.set leaves exactly its state, a Decided-by note takes needs decision
// off, a close takes every state off.
func (it *fItem) localLabels(e *ev) {
	switch e.kind {
	case "state.set":
		it.labels = withoutStates(it.labels, "")
		if st := dStr(e.data, "state"); st != "clear" && st != "" {
			if l := stateLabel(st); l != "" {
				it.labels = append(it.labels, l)
			}
		}
	case "note.add":
		if t, ok := e.data["text"].(string); ok && hfield(headerLines(t), "Decided-by") != nil {
			it.labels = withoutStates(it.labels, "needs decision")
		}
	case "item.close":
		it.labels = withoutStates(it.labels, "")
	}
}

// ghTime is an event time as GitHub prints one.
func ghTime(at string) string {
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return at
	}
	return t.UTC().Format(time.RFC3339)
}

// recordDir is the folder beside a local record, as media/ is: its page and
// entry folders are written and changed as files, as a repository's are by
// commits.
func (s *store) recordDir() string { return filepath.Dir(s.path) }

// recordFiles are the page and the .md files under the entry folders beside
// a local record, or with old every file under the old folder, as slash
// paths from that folder, sorted.
func (s *store) recordFiles(old bool) []string {
	root := s.recordDir()
	var out []string
	add := func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if rel, err := filepath.Rel(root, p); err == nil {
			if rel = filepath.ToSlash(rel); old || recordFile(rel) {
				out = append(out, rel)
			}
		}
		return nil
	}
	if old {
		filepath.WalkDir(filepath.Join(root, oldDir), add)
	} else {
		if isFile(filepath.Join(root, pagePath)) {
			out = append(out, pagePath)
		}
		for _, d := range entryDirs {
			filepath.WalkDir(filepath.Join(root, d), add)
		}
	}
	sort.Strings(out)
	return out
}

// readContextDir brings context_entry up to date with the page and entries
// beside a local record, as a sync does with the repository's: each path at
// its Git blob sha, so an unchanged folder writes nothing.
func (s *store) readContextDir() {
	want, texts := map[string]string{}, map[string]string{}
	for _, rel := range s.recordFiles(false) {
		b, err := os.ReadFile(filepath.Join(s.recordDir(), filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		want[rel], texts[rel] = blobSHA(b), validUTF8(b)
	}
	same, err := s.contextSame(want)
	if err == nil && !same {
		err = s.tx(func(tx *sql.Tx) error { return putContext(tx, want, texts) })
	}
	if err != nil {
		warn("cannot read the page and entries beside " + s.path + " into the record (" + err.Error() + "); they may be out of date")
	}
}

// localLayoutRows are doctor's rows for the page and entries beside a local
// record: the move from the old layout, the page (--fix adds a missing one)
// and links that point nowhere.
func localLayoutRows(s *store) {
	root := s.recordDir()
	if fix && sharedGroup != "" && closedAbove(root, groupID(sharedGroup)) == "" {
		if err := shareRecord(root, groupID(sharedGroup)); err != nil {
			row("ask", "cannot share the page and entry folders in "+root+" with group "+sharedGroup+" ("+err.Error()+")")
		} else {
			row("ok", "shared the page and entry folders in "+root+" (folders 2770, files 0660) with group "+sharedGroup)
		}
	}
	file := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	read := func(p string) ([]byte, bool) {
		b, err := os.ReadFile(file(p))
		return b, err == nil
	}
	sha := func(p string) string {
		b, _ := read(p)
		return blobSHA(b)
	}
	have := func(p string) string {
		if !isFile(file(p)) {
			return ""
		}
		return sha(p)
	}
	pg := file(pagePath)
	if old := s.recordFiles(true); len(old) > 0 {
		pl := planLayout(old, read, sha, have)
		pl.rows(root+string(filepath.Separator), "")
		outsideRows(linksIntoOld(s.recordFiles(false), read))
		if fix && len(pl.asks) == 0 {
			fixes--
			if err := pl.moveLocal(root); err != nil {
				row("ask", "the move out of "+file(oldDir)+" stopped ("+err.Error()+"); run coord doctor --fix again to go on")
				return
			}
			row("ok", "moved "+plural(len(pl.moves), "file", "files")+" out of "+file(oldDir))
		} else {
			return
		}
	}
	switch {
	case isFile(pg):
		row("ok", pg)
		pageRow(pg, string(readBytes(pg)))
	case !fix:
		row("fix", pg+": missing; --fix adds the page with its three section headings")
	default:
		if err := addRecordFile(root, pg, pageTemplate); err != nil {
			row("ask", pg+": writing it failed ("+err.Error()+")")
		} else {
			row("ok", pg+": written")
		}
	}
	files := s.recordFiles(false)
	linkRows(recordTexts(files, read), func(p string) bool {
		_, err := os.Stat(file(p))
		return err == nil
	})
}

// moveLocal makes the planned moves in the folder beside a local record,
// then removes the emptied old folder. A move that stops leaves each file
// either moved or where it was, so running it again goes on.
func (pl layoutPlan) moveLocal(root string) error {
	file := func(p string) string { return filepath.Join(root, filepath.FromSlash(p)) }
	for _, m := range pl.moves {
		src := file(m.from)
		if m.to == "" {
			if err := os.Remove(src); err != nil {
				return err
			}
			continue
		}
		dst := file(m.to)
		if err := mkdirRecord(root, filepath.Dir(dst)); err != nil {
			return err
		}
		if !m.changed {
			if err := os.Rename(src, dst); err != nil {
				return err
			}
			continue
		}
		st, err := os.Stat(src)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(m.text), st.Mode().Perm()); err != nil {
			return err
		}
		if err := os.Chmod(dst, st.Mode().Perm()); err != nil {
			return err
		}
		if err := os.Remove(src); err != nil {
			return err
		}
	}
	var dirs []string
	filepath.WalkDir(file(oldDir), func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Remove(dirs[i]); err != nil {
			return err
		}
	}
	return nil
}

// mkdirRecord makes dir, under the record's folder root; in a folder shared
// with a group (2770) each folder it makes is shared too, as media/ is.
func mkdirRecord(root, dir string) error {
	st, _ := os.Stat(root)
	shared := st != nil && groupShared(st)
	var made []string
	for d := dir; d != root && !isDir(d); d = filepath.Dir(d) {
		made = append(made, d)
		if filepath.Dir(d) == d {
			break
		}
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	if shared {
		for _, d := range made {
			if err := os.Chmod(d, 0o2770|os.ModeSetgid); err != nil {
				return err
			}
		}
	}
	return nil
}

// addRecordFile writes text at p in the record's folder root, with the
// record's mode: 0600 as the database, or the group's in a shared folder.
func addRecordFile(root, p, text string) error {
	st, _ := os.Stat(root)
	shared := st != nil && groupShared(st)
	err := mkdirRecord(root, filepath.Dir(p))
	if err == nil {
		err = os.WriteFile(p, []byte(text), 0o600)
	}
	if err == nil && shared {
		err = os.Chmod(p, 0o660)
	}
	return err
}

// shareRecord makes the page and the entry folders, and everything in them,
// group gid's, folders 2770 and files 0660, for doctor --fix --shared-group.
func shareRecord(root string, gid int) error {
	if p := filepath.Join(root, pagePath); isFile(p) {
		if err := shareFile(p, gid); err != nil {
			return err
		}
	}
	for _, d := range entryDirs {
		dir := filepath.Join(root, d)
		if !isDir(dir) {
			continue
		}
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir():
				return shareDir(p, gid)
			case d.Type().IsRegular():
				return shareFile(p, gid)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}
