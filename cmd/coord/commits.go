package main

import (
	"database/sql"
	"encoding/json"
	"os"
)

// Commit details kept by SHA in the cache file (commit_detail). What a
// commit says never changes, so a kept detail is never stale; the listings
// that name the SHAs (the refs under refs/bunker/, the page's commits) are
// read live on every run, and a kept detail is used only for what a read
// shows: a write's checks read the claim live (refRead), never from here.
// A row is derived: without it (or the cache) the commit is read from
// GitHub again. A row whose SHA its listing no longer names is deleted
// when the listing is read.
//
// The file is opened apart from the command's own cache: read-only to
// read, so the reads can run beside the sync, and to write without
// waiting, so a write another coord holds makes the keeping skip, not wait.
// Neither open makes, migrates or rebuilds a cache.

// commitDetailSQL is created on every open of the cache (prepare), so a
// cache of the same schema gains it with no rebuild, and an older coord
// reads the file as before.
const commitDetailSQL = `create table if not exists commit_detail(
  kind text not null,
  sha text not null,
  data text not null,
  primary key(kind, sha)) without rowid;`

// The kinds of detail: refDetail is the message of the commit a ref under
// refs/bunker/ names (a claim or a desk's holder record); pageDetail(path)
// is that file's patches in a commit to it.
const refDetail = "ref"

func pageDetail(path string) string { return "page:" + path }

// openDetails opens the cache file in mode (ro or rw), creating nothing
// and waiting for no lock; nil when the record is local, or the file is not
// a cache of this repository in this coord's schema with commit_detail.
func openDetails(mode string) *sql.DB {
	p := cachePath(repo)
	if _, err := os.Stat(p); err != nil || local != nil {
		return nil
	}
	db, err := sql.Open("sqlite", fileURI(p, "mode="+mode+"&_pragma=busy_timeout(0)&_txlock=immediate"))
	if err != nil {
		return nil
	}
	db.SetMaxOpenConns(1)
	var n int
	db.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = 'commit_detail'`).Scan(&n)
	if n == 0 || metaGet(db, "schema_version") != itoa(schemaVersion) || metaGet(db, "remote") != "github:"+asciiLower(repo) {
		db.Close()
		return nil
	}
	return db
}

// details are the commit details of one listing: got by SHA, from the
// cache or read from GitHub; failed, gh's answer for each SHA gh could not
// read. keep stores what was read and deletes what the listing no longer
// names.
type details struct {
	kind            string
	got, kept, read map[string]string
	failed          map[string]ghAnswer
	live            map[string]bool
}

// readDetails gives the detail of each SHA in shas, the whole listing:
// kept ones from the cache, the rest read from path(sha) in parallel and
// reduced by reduce, which says whether the answer is good, and whether it
// is whole, so it may be kept. One that is not good is in neither got nor
// failed. It writes nothing.
func readDetails(kind string, shas []string, path func(string) string, reduce func([]byte) (d string, good, whole bool)) details {
	d := details{kind: kind, got: map[string]string{}, kept: map[string]string{}, read: map[string]string{},
		failed: map[string]ghAnswer{}, live: map[string]bool{}}
	if db := openDetails("ro"); db != nil {
		if rows, err := db.Query(`select sha, data from commit_detail where kind = ?`, kind); err == nil {
			for rows.Next() {
				var sh, v string
				if rows.Scan(&sh, &v) == nil {
					d.kept[sh] = v
				}
			}
			rows.Close()
		}
		db.Close()
	}
	var need, paths []string
	for _, sh := range shas {
		if d.live[sh] {
			continue
		}
		d.live[sh] = true
		if v, ok := d.kept[sh]; ok {
			d.got[sh] = v
			continue
		}
		need = append(need, sh)
		paths = append(paths, path(sh))
	}
	for i, a := range ghEach(paths) {
		sh := need[i]
		if !a.ok {
			d.failed[sh] = a
		} else if v, good, whole := reduce(a.out); good {
			d.got[sh] = v
			if whole {
				d.read[sh] = v
			}
		}
	}
	return d
}

// keep stores the details read from GitHub, and deletes the kept ones
// whose SHA the listing no longer names. It writes when it can at once:
// another coord writing the cache makes it skip, and the details are read
// from GitHub again next time.
func (d details) keep() {
	var stale []string
	for sh := range d.kept {
		if !d.live[sh] {
			stale = append(stale, sh)
		}
	}
	if len(d.read) == 0 && len(stale) == 0 {
		return
	}
	db := openDetails("rw")
	if db == nil {
		return
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	for sh, v := range d.read {
		if _, err := tx.Exec(`insert or ignore into commit_detail(kind, sha, data) values(?, ?, ?)`, d.kind, sh, v); err != nil {
			return
		}
	}
	for _, sh := range stale {
		if _, err := tx.Exec(`delete from commit_detail where kind = ? and sha = ?`, d.kind, sh); err != nil {
			return
		}
	}
	tx.Commit()
}

// commitMessage is a git commit's message; good is false when the answer
// is not JSON, which reads as no message, and whole when it has one.
func commitMessage(b []byte) (string, bool, bool) {
	v, good := decode(b)
	_, whole := jGet(v, "message").(string)
	return jStr(jGet(v, "message")), good, whole
}

// pagePatches is the kept detail of a commit to path: the patch of each of
// its files named path, as GitHub lists them. good is false when the
// answer is not JSON; whole is false when it has no list of files, which
// GitHub may leave out of one answer, so it is read again next time.
func pagePatches(b []byte, path string) (string, bool, bool) {
	v, good := decode(b)
	if !good {
		return "", false, false
	}
	_, whole := jGet(v, "files").([]interface{})
	patches := []string{}
	for _, f := range jList(jGet(v, "files")) {
		if jStr(jGet(f, "filename")) == path {
			patches = append(patches, jStr(jGet(f, "patch")))
		}
	}
	d, _ := json.Marshal(patches)
	return string(d), true, whole
}
