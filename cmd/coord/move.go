package main

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// coord remote add github OWNER/NAME moves a local record to a GitHub
// repository (store spec §10): it checks the target, marks the record as
// moving, creates the Issues in number order, then sends every event in seq
// order through the same REST calls a GitHub-mode write makes. Each step it
// finishes is written down in the record (item_ref, remote_ref), so a rerun
// goes on from there; once nothing is left, it builds the cache of the
// repository, keeps a backup of the record, and marks the move done.

// moveRec is the record coord remote opens.
var moveRec *store

// errMove is a failure the move has reported; a rerun goes on from there.
var errMove = errors.New("the move stopped")

func cmdRemote() {
	if arg(0) != "add" || arg(1) != "github" || len(args) > 3 {
		die("usage: coord remote add github [OWNER/NAME]")
	}
	t := arg(2)
	if t != "" {
		repoName(t)
	}
	s := moveRec
	if s == nil {
		die("no local record to move: set BUNKER_DB to it, or run this where coord init --local made it")
	}
	moving := metaGet(s.db, "moved_repo")
	if t == "" && s.mode == "moved" {
		t = moving
	}
	if s.mode == "moved" && asciiLower(moving) != asciiLower(t) {
		die(s.path + " is moving to " + moving + ", not " + t + "; run coord remote add github " + moving + " to finish that move")
	}
	if s.done {
		fmt.Printf("%s moved to %s already; commands use the cache %s\n", s.path, moving, filepath.Join(filepath.Dir(s.path), cacheName(moving)))
		return
	}
	if n := s.boardCount(); n > 0 {
		die(fmt.Sprintf("%s holds %d Task claim(s) or desk holder record(s), which a move would drop: each lead releases its claims (coord claims lists them), and coord desk-free frees each desk, first; nothing written", s.path, n))
	}
	tokenUser(true)
	if meKey == "" {
		die("gh is not signed in to GitHub: run gh auth login, then this again; nothing written")
	}
	if t == "" {
		if me == "" {
			die("cannot read the account gh is signed in to (gh api user): name the repository, coord remote add github OWNER/NAME; nothing written")
		}
		t = me + "/bunker-memory"
		repoName(t)
	}
	repo, repoFrom = t, "remote add"
	resuming := s.mode == "moved"
	created := moveTarget(t, resuming)
	if !resuming {
		err := s.tx(func(tx *sql.Tx) error {
			for _, kv := range [][2]string{{"mode", "moved"}, {"remote", "github:" + asciiLower(t)}, {"moved_repo", t}} {
				if err := metaSet(tx, kv[0], kv[1]); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			if created {
				die("cannot mark " + s.path + " as moving (" + err.Error() + "); " + t + " was created and nothing else written: run this again to go on")
			}
			die("cannot mark " + s.path + " as moving (" + err.Error() + "); nothing written")
		}
		s.mode, s.target = "moved", "github:"+asciiLower(t)
		fmt.Printf("moving %s to %s\n", s.path, t)
	} else {
		fmt.Printf("moving %s to %s: going on from where it stopped\n", s.path, t)
	}
	// The page and entries go first: in a repository with no commit they make the one
	// a release needs, and a file past the contents API goes to a release.
	kept, err := s.moveContext(t, true)
	if err != nil {
		moveStopped(t, err)
	}
	if err := s.pushMove(t, true); err != nil {
		moveStopped(t, err)
	}
	// The switch (§10.6): a fresh cache of the repository, a backup, then done.
	dir := filepath.Dir(s.path)
	cp := filepath.Join(dir, cacheName(t))
	np := cp + ".move-" + procID
	removeDB(np)
	c, err := tryOpen(np, "github:"+asciiLower(t))
	if err != nil {
		moveStopped(t, errors.New("cannot create the cache "+np+": "+err.Error()))
	}
	cache = c
	if err := c.syncNow(); err != nil {
		c.db.Close()
		removeDB(np)
		moveStopped(t, errors.New("cannot build the cache of "+t+": "+err.Error()))
	}
	// GitHub may not list yet what the move just posted: as after any write,
	// the next command syncs again instead of reusing this sync, and offline
	// it reads this cache as of this sync. A note GitHub lists after a later
	// one can fall behind the comments mark and stay out of the cache until
	// coord sync --issue N (that Issue's comments) or coord sync --full reads
	// it again.
	if t, err := time.Parse(time.RFC3339Nano, c.synced); err == nil {
		setMark(c.db, c.remote, "written", t.Add(time.Millisecond).UTC().Format("2006-01-02T15:04:05.000Z"), "")
	}
	c.db.Close()
	cache = nil
	removeDB(cp)
	if err := os.Rename(np, cp); err != nil {
		removeDB(np)
		moveStopped(t, errors.New("cannot put the cache in place at "+cp+": "+err.Error()))
	}
	bk := filepath.Join(dir, "local-"+s.name+".moved-"+time.Now().Format("2006-01-02")+".db")
	removeDB(bk)
	if _, err := s.db.Exec(`vacuum into ?`, bk); err != nil {
		moveStopped(t, errors.New("cannot write the backup "+bk+": "+err.Error()))
	}
	if st, err := os.Stat(s.path); err == nil {
		os.Chmod(bk, st.Mode().Perm())
	}
	err = s.tx(func(tx *sql.Tx) error { return metaSet(tx, "moved_done", "1") })
	if err != nil {
		moveStopped(t, errors.New("cannot mark the move done: "+err.Error()))
	}
	s.done = true
	// A write that reached the record before the mark goes now; one after it,
	// the next command sends.
	if err := s.pushMove(t, true); err != nil {
		warn("a write made during the move could not be sent yet (" + err.Error() + "); the next command tries again")
	}
	items, notes := s.sent()
	fmt.Printf("moved %s to %s: %s, %s, %s; backup %s; from now on coord uses the cache %s\n",
		s.path, t, plural(items, "item", "items"), plural(notes, "note", "notes"), plural(kept, "page and entry file", "page and entry files"), bk, cp)
}

// sent counts what the move sent, from the record: the Issues it created and
// the notes it posted.
func (s *store) sent() (items, notes int) {
	s.db.QueryRow(`select count(*) from item_ref where remote = ?`, s.target).Scan(&items)
	s.db.QueryRow(`select count(*) from remote_ref r join event e on e.id = r.event
		where r.remote = ? and e.kind in ('note.add', 'state.set') and r.ref != 'none'`, s.target).Scan(&notes)
	return
}

// repoName stops on a name that is not OWNER/NAME.
func repoName(t string) {
	o, n := t, t
	if i := strings.Index(t, "/"); i >= 0 {
		o, n = t[:i], t[i+1:]
	}
	if !repoRx.MatchString(t) || o == "." || o == ".." || n == "." || n == ".." {
		die("'" + t + "' is not a repository name (OWNER/NAME)")
	}
}

// contentsPath is a repository path in a contents API URL.
func contentsPath(p string) string {
	seg := strings.Split(p, "/")
	for i := range seg {
		seg[i] = uriEscape(seg[i])
	}
	return strings.Join(seg, "/")
}

// moveContext gives the target the record's page and entries (§10.5): a
// file the target lacks is added, one it holds the same is left, and a page
// that is still the one doctor --fix adds is replaced. Any other file of the
// same path holds what the record would overwrite: the move stops there,
// and with send false (the check before the first write) nothing is
// written; so does a record still in the old layout, which doctor --fix
// moves first. It returns how many of the record's files the target holds
// once done.
func (s *store) moveContext(t string, send bool) (int, error) {
	m := &mover{s: s, t: t}
	kept := 0
	if len(s.recordFiles(true)) > 0 {
		return 0, errors.New("the record still keeps its page in " + filepath.Join(s.recordDir(), oldDir) + ": run coord doctor --fix first, which moves it")
	}
	for _, p := range s.recordFiles(false) {
		b, err := os.ReadFile(filepath.Join(s.recordDir(), filepath.FromSlash(p)))
		if err != nil {
			return kept, errors.New("cannot read " + p + " beside the record: " + err.Error())
		}
		sha := ""
		out, e, ok := ghErr(nil, "repos/"+t+"/contents/"+contentsPath(p))
		switch {
		case !ok && has404(e):
		case !ok:
			return kept, m.fail("reading "+p, e)
		default:
			v, _ := decode(out)
			have := jRawOr(jGet(v, "sha"), "")
			switch {
			case have == blobSHA(b):
				kept++
				continue
			case p == pagePath && lf(decodeContent(v)) == pageTemplate:
				sha = have
			default:
				if s.mode == "moved" {
					return kept, errors.New(t + " has " + p + " with other content than this record's, which the move would overwrite: restore or remove that file on GitHub")
				}
				return kept, errors.New(t + " already has " + p + " with other content than this record's; the move would overwrite it: move that file aside on GitHub, or name another repository")
			}
		}
		if !send {
			continue
		}
		msg := "Add " + p + " (coord remote add)"
		if sha != "" {
			msg = "Update " + p + " (coord remote add)"
		}
		body := obj{{"message", msg}, {"content", base64.StdEncoding.EncodeToString(b)}}
		if sha != "" {
			body = append(body, kv{"sha", sha})
		}
		if _, err := m.send("PUT", "contents/"+contentsPath(p), body, "adding "+p); err != nil {
			return kept, err
		}
		fmt.Printf("added %s\n", p)
		kept++
	}
	return kept, nil
}

func moveStopped(t string, err error) {
	if !errors.Is(err, errMove) {
		errf("coord: %s\n", err.Error())
	}
	errf("coord: the move to %s stopped; what it sent is recorded: run coord remote add github %s again to go on\n", t, t)
	exit(1)
}

// moveDescription is the description of a repository the move creates, the
// same one setup and the phone guide's link give; nothing reads it back.
const moveDescription = "Bunker memory: the record of my work with my agents."

// moveTarget checks the repository (§10.1): private, empty (unless the move
// is going on), with no page or entry the move would overwrite, and with
// Bunker memory's four labels. A repository of the signed-in account that
// does not exist is created private; one the move created, one with no
// commit, or one the move is going on into is given the labels it lacks,
// as doctor --fix gives them. It says whether it created the repository.
func moveTarget(t string, resuming bool) bool {
	created := false
	// left says what this run left on GitHub when it stops.
	left := func() string {
		switch {
		case resuming:
			return "; the move to " + t + " has begun, and what it sent is recorded: run this again once that is resolved"
		case created:
			return "; " + t + " was created and nothing else written: run this again to go on"
		}
		return "; nothing written"
	}
	stop := func(why string) { die(why + left()) }
	out, e, ok := ghErr(nil, "repos/"+t)
	if !ok && has404(e) && !resuming && me != "" && asciiLower(t[:strings.Index(t, "/")]) == asciiLower(me) {
		out, e, ok = ghErr([]byte(pretty(obj{{"name", t[strings.Index(t, "/")+1:]}, {"private", true}, {"description", moveDescription}})),
			"--method", "POST", "user/repos", "--input", "-")
		if !ok {
			ghErrOut(e)
			die("cannot create the private repository " + t + "; nothing written")
		}
		created = true
		fmt.Printf("created the private repository %s\n", t)
	}
	if !ok {
		if offlineText(string(e)) {
			stop("GitHub cannot be reached")
		}
		ghErrOut(e)
		if resuming {
			stop("cannot read " + t)
		}
		die("cannot read " + t + "; create it first (bunker-maintenance), private, with the four labels; nothing written")
	}
	v, _ := decode(out)
	if full := jRawOr(jGet(v, "full_name"), ""); full != "" && asciiLower(full) != asciiLower(t) {
		stop(t + " was renamed or moved to " + full)
	}
	if b, isBool := jGet(v, "private").(bool); !isBool || !b {
		stop(t + " is not private, and a record moves only into a private repository")
	}
	if !resuming {
		out, ok = gh("repos/" + t + "/issues?state=all&per_page=1")
		if !ok {
			stop("cannot list the Issues of " + t)
		}
		if a, _ := decode(out); a != nil {
			if l, isArr := a.([]interface{}); !isArr || len(l) > 0 {
				stop(t + " already has Issues or pull requests; a record moves only into an empty repository (its numbers must match)")
			}
		}
	}
	if _, err := moveRec.moveContext(t, false); err != nil {
		stop(err.Error())
	}
	labels := apiList("repos/"+t+"/labels?per_page=100", "cannot list labels in "+t+left())
	add := created || resuming || anyLabelWord(labels, "mission")
	if !add {
		out, ok := gh("repos/" + t + "/branches?per_page=1")
		a, _ := decode(out)
		l, isArr := a.([]interface{})
		add = ok && isArr && len(l) == 0
	}
	for _, l := range canon() {
		if anyLabelWord(labels, lword(l.name)) {
			continue
		}
		if !add {
			stop(t + " has commits and no " + l.name + " label: a record moves only into a new repository or one set up as a Bunker memory")
		}
		if e, ok := ghWrite("POST", "repos/"+t+"/labels", []byte(l.json())); !ok {
			die("cannot create the label " + l.name + " in " + t + " (" + e + "); run this again")
		}
		fmt.Printf("created the label %s\n", l.name)
	}
	return created
}

// unpushed counts the events the move has not sent.
func (s *store) unpushed() int {
	var n int
	s.db.QueryRow(`select count(*) from event e where not exists
		(select 1 from remote_ref r where r.event = e.id and r.remote = ?)`, s.target).Scan(&n)
	return n
}

// pushMove sends what the move has not sent, pass after pass, until a pass
// finds nothing.
func (s *store) pushMove(t string, verbose bool) error {
	saved := repo
	repo = t
	defer func() { repo = saved }()
	for {
		n, err := s.movePass(t, verbose)
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
	}
}

// mover sends one pass.
type mover struct {
	s       *store
	t       string
	remote  string
	sent    int
	verbose bool
}

func (s *store) movePass(t string, verbose bool) (int, error) {
	m := &mover{s: s, t: t, remote: s.target, verbose: verbose}
	if x := metaGet(s.db, "move_mismatch"); x != "" {
		errf("coord: %s on %s, so a #N in the text would point at the wrong Issue; the move cannot go on into this repository\n", x, t)
		return 0, errMove
	}
	if err := m.items(); err != nil {
		return m.sent, err
	}
	if err := m.parents(); err != nil {
		return m.sent, err
	}
	if err := m.events(); err != nil {
		return m.sent, err
	}
	return m.sent, nil
}

// fail reports a call GitHub refused or did not answer.
func (m *mover) fail(what string, e []byte) error {
	if offlineText(string(e)) {
		return errors.New("GitHub cannot be reached (" + firstLine(strings.TrimSpace(string(e))) + ") while " + what)
	}
	ghErrOut(e)
	return errors.New("GitHub refused " + what)
}

// pace keeps a long move within GitHub's limits on content-creating requests
// (80 a minute, 500 an hour).
func (m *mover) pace() {
	m.sent++
	moveWrites++
	if moveWrites > 60 {
		time.Sleep(moveGap)
	}
}

// moveWrites counts this process's writes to the target; past the first 60,
// each waits moveGap, which keeps a long move within 500 an hour.
var (
	moveWrites int
	moveGap    = 7200 * time.Millisecond
)

func (m *mover) ref(tx querier, event, ref string) error {
	_, err := tx.Exec(`insert or replace into remote_ref(event, remote, ref) values(?, ?, ?)`, event, m.remote, ref)
	return err
}

// numberOf is the Issue number an item has on the target.
func (m *mover) numberOf(item string) int64 {
	var n int64
	m.s.db.QueryRow(`select number from item_ref where item = ? and remote = ?`, item, m.remote).Scan(&n)
	return n
}

// items creates the Issues not yet created, in number order (§10.3).
func (m *mover) items() error {
	rows, err := m.s.db.Query(`select i.id, i.number, i.kind from item i where i.number is not null
		and not exists (select 1 from item_ref r where r.item = i.id and r.remote = ?) order by i.number`, m.remote)
	if err != nil {
		return err
	}
	type it struct {
		key  string
		n    int64
		kind string
	}
	var todo []it
	for rows.Next() {
		var x it
		rows.Scan(&x.key, &x.n, &x.kind)
		todo = append(todo, x)
	}
	rows.Close()
	for _, x := range todo {
		if x.kind == "pr" {
			errf("coord: #%d is a pull request in this record; GitHub would give the Issue after it another number, so the move cannot keep the numbers\n", x.n)
			return errMove
		}
		if err := m.item(x.key, x.n); err != nil {
			return err
		}
	}
	return nil
}

func (m *mover) item(key string, n int64) error {
	var openID, data string
	if m.s.db.QueryRow(`select id, data from event where item = ? and kind = 'item.open' order by seq limit 1`, key).Scan(&openID, &data) != nil {
		errf("coord: #%d has no opening event in this record; it cannot be moved\n", n)
		return errMove
	}
	d := decodeData(data)
	title := dStr(d, "title")
	body, err := m.rewrite(dStr(d, "body"))
	if err != nil {
		return err
	}
	labels := dStrs(d, "labels")
	var got map[string]interface{}
	// An earlier pass that did not hear back may have created it.
	if metaGet(m.s.db, "move_attempt") == openID {
		if out, ok := ghQuiet("repos/" + m.t + "/issues/" + strconv.FormatInt(n, 10)); ok {
			v, _ := decode(out)
			if g, _ := v.(map[string]interface{}); g != nil && dStr(g, "title") == title {
				got = g
			}
		}
	}
	if got == nil {
		if err := metaSet(m.s.db, "move_attempt", openID); err != nil {
			return err
		}
		m.pace()
		out, e, ok := ghErr([]byte(pretty(obj{{"title", title}, {"body", body}, {"labels", labels}})),
			"--method", "POST", "repos/"+m.t+"/issues", "--input", "-")
		if !ok {
			return m.fail("creating #"+strconv.FormatInt(n, 10), e)
		}
		v, _ := decode(out)
		got, _ = v.(map[string]interface{})
	}
	gn := dNum(got, "number")
	node := dStr(got, "node_id")
	if gn == 0 {
		return errors.New("GitHub did not answer the creation of #" + strconv.FormatInt(n, 10) + " with an Issue")
	}
	if node == "" {
		node = "number:" + strconv.FormatInt(gn, 10)
	}
	ns := strconv.FormatInt(n, 10)
	if gn == n && dStr(d, "state") == "closed" && dStr(got, "state") != "closed" {
		// An Issue the record first saw closed is closed now; its later
		// events follow.
		r := dStr(d, "state_reason")
		if r == "" {
			r = "completed"
		}
		if _, err := m.send("PATCH", "issues/"+ns, obj{{"state", "closed"}, {"state_reason", r}}, "closing #"+ns); err != nil {
			return err
		}
	}
	err = m.s.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`insert or replace into item_ref(item, remote, number, node_id) values(?, ?, ?, ?)`, key, m.remote, gn, node); err != nil {
			return err
		}
		if err := m.ref(tx, openID, strconv.FormatInt(gn, 10)); err != nil {
			return err
		}
		if gn != n {
			if err := metaSet(tx, "move_mismatch", "#"+ns+" was created as #"+strconv.FormatInt(gn, 10)); err != nil {
				return err
			}
		}
		return metaSet(tx, "move_attempt", "")
	})
	if err != nil {
		return err
	}
	if gn != n {
		errf("coord: #%d was created on %s as #%d: something else took a number there meanwhile, and a #N in the text would point at the wrong Issue; the move stops here\n", n, m.t, gn)
		return errMove
	}
	if m.verbose {
		fmt.Printf("created #%d\n", n)
	}
	return nil
}

// parents links each Issue to the parent its opening event names, once both
// exist (§10.3).
func (m *mover) parents() error {
	rows, err := m.s.db.Query(`select e.id, e.item, json_extract(e.data, '$.parent') from event e
		where e.kind = 'item.open' and json_extract(e.data, '$.parent') > 0
		and not exists (select 1 from remote_ref r where r.event = e.id and r.remote = ?) order by e.seq`, m.remote+"#parent")
	if err != nil {
		return err
	}
	type link struct {
		ev, item string
		parent   int64
	}
	var todo []link
	for rows.Next() {
		var l link
		rows.Scan(&l.ev, &l.item, &l.parent)
		todo = append(todo, l)
	}
	rows.Close()
	for _, l := range todo {
		child := m.numberOf(l.item)
		pk := itemKeyOfNumber(m.s.db, l.parent)
		if child == 0 || pk == "" || m.numberOf(pk) == 0 {
			continue
		}
		if err := m.adopt(m.numberOf(pk), child); err != nil {
			return err
		}
		if _, err := m.s.db.Exec(`insert or replace into remote_ref(event, remote, ref) values(?, ?, ?)`, l.ev, m.remote+"#parent", strconv.FormatInt(m.numberOf(pk), 10)); err != nil {
			return err
		}
	}
	return nil
}

// adopt makes child a sub-issue of parent on the target.
func (m *mover) adopt(parent, child int64) error {
	out, ok := gh("repos/" + m.t + "/issues/" + strconv.FormatInt(child, 10))
	if !ok {
		return errors.New("cannot read #" + strconv.FormatInt(child, 10) + " on " + m.t)
	}
	v, _ := decode(out)
	m.pace()
	if _, e, ok := ghErr([]byte(pretty(obj{{"sub_issue_id", jGet(v, "id")}})), "--method", "POST",
		"repos/"+m.t+"/issues/"+strconv.FormatInt(parent, 10)+"/sub_issues", "--input", "-"); !ok {
		if strings.Contains(string(e), "HTTP 422") && subIssueListed(strconv.FormatInt(parent, 10), child) {
			return nil
		}
		return m.fail("making #"+strconv.FormatInt(child, 10)+" a sub-issue of #"+strconv.FormatInt(parent, 10), e)
	}
	return nil
}

// events sends every event without a remote_ref in seq order (§10.4).
func (m *mover) events() error {
	rows, err := m.s.db.Query(`select e.seq, e.id, e.item, e.kind, e.origin, e.data from event e
		where not exists (select 1 from remote_ref r where r.event = e.id and r.remote = ?) order by e.seq`, m.remote)
	if err != nil {
		return err
	}
	var todo []*ev
	for rows.Next() {
		e := &ev{}
		var data string
		rows.Scan(&e.seq, &e.id, &e.item, &e.kind, &e.origin, &data)
		e.data = decodeData(data)
		todo = append(todo, e)
	}
	rows.Close()
	for _, e := range todo {
		n := m.numberOf(e.item)
		if n == 0 {
			var has int
			m.s.db.QueryRow(`select count(*) from item where id = ? and number is not null`, e.item).Scan(&has)
			if has > 0 {
				// An Issue opened during this pass; the next pass creates it first.
				m.sent++
				continue
			}
			// Nothing on GitHub stands for it.
			if err := m.ref(m.s.db, e.id, "none"); err != nil {
				return err
			}
			continue
		}
		if e.kind == "item.open" {
			continue
		}
		ref, err := m.event(e, strconv.FormatInt(n, 10))
		if err != nil {
			return err
		}
		if err := m.ref(m.s.db, e.id, ref); err != nil {
			return err
		}
	}
	return nil
}

// send makes one write on the target.
func (m *mover) send(method, path string, body interface{}, what string) ([]byte, error) {
	m.pace()
	a := []string{"--method", method, "repos/" + m.t + "/" + path}
	var in []byte
	if body != nil {
		in = []byte(pretty(body))
		a = append(a, "--input", "-")
	}
	out, e, ok := ghErr(in, a...)
	if !ok {
		return nil, m.fail(what, e)
	}
	return out, nil
}

func (m *mover) event(e *ev, n string) (string, error) {
	d := e.data
	switch e.kind {
	case "note.add", "state.set":
		if _, has := d["text"].(string); !has {
			return "none", nil
		}
		text, err := m.rewrite(dStr(d, "text"))
		if err != nil {
			return "", err
		}
		var id string
		if metaGet(m.s.db, "move_attempt") == e.id {
			// An earlier pass that did not hear back may have posted it.
			if cs, ok := apiListSoft("repos/"+m.t+"/issues/"+n+"/comments?per_page=100", "cannot read #"+n+" on "+m.t); ok {
				for _, c := range cs {
					if b, _ := jGet(c, "body").(string); trimNL(b) == trimNL(text) {
						id = jRawOr(jGet(c, "id"), "")
					}
				}
			}
		}
		if id == "" {
			if err := metaSet(m.s.db, "move_attempt", e.id); err != nil {
				return "", err
			}
			out, err := m.send("POST", "issues/"+n+"/comments", obj{{"body", text}}, "posting a note on #"+n)
			if err != nil {
				return "", err
			}
			v, _ := decode(out)
			id = jRawOr(jGet(v, "id"), "")
		}
		if localOrigin(e.origin) {
			if err := m.states(e, n); err != nil {
				return "", err
			}
		}
		metaSet(m.s.db, "move_attempt", "")
		return id, nil
	case "note.edit":
		var ref string
		m.s.db.QueryRow(`select ref from remote_ref where event = ? and remote = ?`, dStr(d, "note"), m.remote).Scan(&ref)
		t, has := d["text"].(string)
		if ref == "" || ref == "none" || !has {
			return "none", nil
		}
		t, err := m.rewrite(t)
		if err != nil {
			return "", err
		}
		_, err = m.send("PATCH", "issues/comments/"+ref, obj{{"body", t}}, "editing comment "+ref)
		return "done", err
	case "item.edit":
		return "done", m.edit(e, n)
	case "body.revise":
		b, has := d["body"].(string)
		if !has {
			return "none", nil
		}
		b, err := m.rewrite(b)
		if err != nil {
			return "", err
		}
		_, err = m.send("PATCH", "issues/"+n, obj{{"body", b}}, "editing the body of #"+n)
		return "done", err
	case "item.close":
		if localOrigin(e.origin) {
			if err := m.setStates(n, ""); err != nil {
				return "", err
			}
		}
		r := strings.ReplaceAll(dStr(d, "reason"), "-", "_")
		if r == "" {
			r = "completed"
		}
		_, err := m.send("PATCH", "issues/"+n, obj{{"state", "closed"}, {"state_reason", r}}, "closing #"+n)
		return "done", err
	case "item.reopen":
		_, err := m.send("PATCH", "issues/"+n, obj{{"state", "open"}}, "reopening #"+n)
		return "done", err
	}
	return "none", nil
}

// states gives the target the state a local note set (§4): a state.set
// leaves its one state label, a decision takes needs decision off.
func (m *mover) states(e *ev, n string) error {
	if e.kind == "state.set" {
		st := dStr(e.data, "state")
		if st == "clear" {
			st = ""
		}
		return m.setStates(n, st)
	}
	if t, _ := e.data["text"].(string); hfield(headerLines(t), "Decided-by") != nil {
		return m.dropStates(n, "needs decision")
	}
	return nil
}

func (m *mover) stateNow(n string) ([]string, error) {
	out, ok := gh("repos/" + m.t + "/issues/" + n)
	if !ok {
		return nil, errors.New("cannot read #" + n + " on " + m.t)
	}
	v, _ := decode(out)
	mm, _ := v.(map[string]interface{})
	return issueStates(mm), nil
}

func (m *mover) dropStates(n, which string) error {
	have, err := m.stateNow(n)
	if err != nil {
		return err
	}
	for _, l := range have {
		if which == "" || lword(l) == which {
			if _, err := m.send("DELETE", "issues/"+n+"/labels/"+uriEscape(l), nil, "removing "+l+" from #"+n); err != nil {
				return err
			}
		}
	}
	return nil
}

// setStates leaves exactly the state word st ("" for none) on #n.
func (m *mover) setStates(n, st string) error {
	have, err := m.stateNow(n)
	if err != nil {
		return err
	}
	want := ""
	if st != "" {
		want = stateLabel(st)
	}
	has := false
	for _, l := range have {
		if l == want {
			has = true
			continue
		}
		if _, err := m.send("DELETE", "issues/"+n+"/labels/"+uriEscape(l), nil, "removing "+l+" from #"+n); err != nil {
			return err
		}
	}
	if want != "" && !has {
		if _, err := m.send("POST", "issues/"+n+"/labels", obj{{"labels", []string{want}}}, "adding "+want+" to #"+n); err != nil {
			return err
		}
	}
	return nil
}

func (m *mover) edit(e *ev, n string) error {
	d := e.data
	if t, ok := d["title"].(string); ok {
		if _, err := m.send("PATCH", "issues/"+n, obj{{"title", t}}, "editing the title of #"+n); err != nil {
			return err
		}
	}
	if _, ok := d["labels"]; ok {
		if _, err := m.send("PUT", "issues/"+n+"/labels", obj{{"labels", dStrs(d, "labels")}}, "setting the labels of #"+n); err != nil {
			return err
		}
	}
	if add := dStrs(d, "labels_add"); len(add) > 0 {
		if _, err := m.send("POST", "issues/"+n+"/labels", obj{{"labels", add}}, "adding labels to #"+n); err != nil {
			return err
		}
	}
	for _, l := range dStrs(d, "labels_remove") {
		if _, e2, ok := ghErr(nil, "--method", "DELETE", "repos/"+m.t+"/issues/"+n+"/labels/"+uriEscape(l)); !ok && !strings.Contains(string(e2), "HTTP 404") {
			return m.fail("removing "+l+" from #"+n, e2)
		}
	}
	if v, ok := d["parent"]; ok {
		p, _ := num(v)
		child, _ := strconv.ParseInt(n, 10, 64)
		if p > 0 {
			pk := itemKeyOfNumber(m.s.db, int64(p))
			if pn := m.numberOf(pk); pn > 0 {
				return m.adopt(pn, child)
			}
		} else if old := m.parentBefore(e); old > 0 {
			out, ok := gh("repos/" + m.t + "/issues/" + n)
			if !ok {
				return errors.New("cannot read #" + n + " on " + m.t)
			}
			v, _ := decode(out)
			_, err := m.send("DELETE", "issues/"+strconv.FormatInt(old, 10)+"/sub_issue", obj{{"sub_issue_id", jGet(v, "id")}}, "unlinking #"+n)
			return err
		}
	}
	return nil
}

// parentBefore is the parent number (on the target) an item had before e.
func (m *mover) parentBefore(e *ev) int64 {
	evs, _ := loadEvents(m.s.db, m.s.remote, e.item)
	var before []*ev
	for _, x := range evs {
		if x.seq < e.seq {
			before = append(before, x)
		}
	}
	f := fold(e.item, before)
	if f.parent == 0 {
		return 0
	}
	return m.numberOf(itemKeyOfNumber(m.s.db, f.parent))
}

var (
	refHeaderRx = regexp.MustCompile(`^(Supersedes|Withdraws):(\s*)([0-9]+)(\s*)$`)
	mediaLinkRx = regexp.MustCompile(`(!?)\[((?:[^\]\\\n]|\\[^\n])*)\]\((media/[0-9a-f]{64}(?:\.[a-z0-9]+)?)((?:[ \t]+"sha256:[0-9a-f]{64}")?)\)`)
)

// rewrite makes a text of the record read right on the target: a comment id
// in a Supersedes: or Withdraws: header becomes the id that comment got
// there, and a file the record keeps beside it is sent and linked there. A
// file the target did not take stops the move, so no text links it.
func (m *mover) rewrite(text string) (string, error) {
	L := strings.Split(text, "\n")
	if len(L) > 0 && strings.HasPrefix(trimWS(L[0]), "<!--") {
		for i := 1; i < len(L) && trimWS(L[i]) != ""; i++ {
			x := refHeaderRx.FindStringSubmatch(L[i])
			if x == nil {
				continue
			}
			id, _ := strconv.ParseInt(x[3], 10, 64)
			var ref string
			if ev := eventByRef(m.s.db, m.s.remote, id); ev != "" {
				m.s.db.QueryRow(`select ref from remote_ref where event = ? and remote = ?`, ev, m.remote).Scan(&ref)
			}
			if isDigits(ref) {
				L[i] = x[1] + ":" + x[2] + ref + x[4]
			}
		}
	}
	text = strings.Join(L, "\n")
	var failed error
	text = mediaLinkRx.ReplaceAllStringFunc(text, func(s string) string {
		x := mediaLinkRx.FindStringSubmatch(s)
		if failed != nil {
			return s
		}
		link, err := m.media(strings.TrimPrefix(x[3], "media/"))
		if failed = err; link == "" {
			return s
		}
		// The title, the hash, stays as it was.
		return x[1] + "[" + x[2] + "](" + link + x[4] + ")"
	})
	return text, failed
}

// media sends a file of the record to the target, where a write there
// keeps a new file (REFERENCE, Files), and returns the URL it is read by
// there ("" when the record does not have it).
func (m *mover) media(name string) (string, error) {
	p := filepath.Join(m.s.mediaDir(), name)
	b, err := os.ReadFile(p)
	if err != nil {
		warn("media/" + name + " is not beside the record; its link is left as it is")
		return "", nil
	}
	f := fileFor(p, b, "")
	if !keptName(name, f.sha) {
		warn("media/" + name + " beside the record does not hash to its name; its link is left as it is")
		return "", nil
	}
	m.pace()
	link, err := keepGitHub(f)
	if err != nil {
		var e []byte
		if g, isGH := err.(*ghFail); isGH {
			e = g.e
		}
		if offlineText(string(e)) {
			return "", m.fail("adding "+name, e)
		}
		ghErrOut(e)
		return "", errors.New("cannot keep " + name + " on " + m.t + ": " + err.Error())
	}
	return link, nil
}
