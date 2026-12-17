package main

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The cache file is shared by every coord a machine runs at once (a lead and
// its workers), and outlives the coord that wrote it.

const testRemote = "github:example/coord-demo"

// writeItem appends one item.open event for key and folds it, in one
// transaction, as sync and the outbox do.
func writeItem(s *store, key, title string, n int64) error {
	return s.tx(func(tx *sql.Tx) error {
		e := &ev{id: key + ":open", item: key, kind: "item.open", actor: "test", origin: "github",
			data: map[string]interface{}{"title": title, "number": float64(n), "state": "open"}}
		if err := insertEvent(tx, e); err != nil {
			return err
		}
		return newFoldCache(tx, s.remote).write(key)
	})
}

func itemTitle(t *testing.T, s *store, key string) string {
	t.Helper()
	var title string
	if err := s.db.QueryRow(`select title from item where id = ?`, key).Scan(&title); err != nil {
		t.Fatalf("item %s: %v", key, err)
	}
	return title
}

// Two coords writing one cache at once both land every write: neither fails
// on the other's lock, the first open of a new file included.
func TestTwoProcessesWriteOneCache(t *testing.T) {
	if w := os.Getenv("COORD_TEST_WRITER"); w != "" {
		s, err := tryOpen(os.Getenv("COORD_TEST_DB"), testRemote)
		if err != nil {
			fmt.Println("open:", err)
			os.Exit(1)
		}
		base, _ := strconv.Atoi(w)
		for i := 0; i < 40; i++ {
			n := int64(base + i)
			if err := writeItem(s, "k"+strconv.FormatInt(n, 10), "item", n); err != nil {
				fmt.Println("write:", err)
				os.Exit(1)
			}
		}
		os.Exit(0)
	}
	db := filepath.Join(t.TempDir(), "cache.db")
	var cmds []*exec.Cmd
	for _, base := range []string{"1000", "2000"} {
		c := exec.Command(os.Args[0], "-test.run=^TestTwoProcessesWriteOneCache$")
		c.Env = append(os.Environ(), "COORD_TEST_WRITER="+base, "COORD_TEST_DB="+db)
		cmds = append(cmds, c)
	}
	outs := make([]chan string, len(cmds))
	for i, c := range cmds {
		outs[i] = make(chan string, 1)
		go func(c *exec.Cmd, out chan string) {
			b, err := c.CombinedOutput()
			if err != nil {
				out <- fmt.Sprintf("%v: %s", err, b)
				return
			}
			out <- ""
		}(c, outs[i])
	}
	for _, o := range outs {
		if msg := <-o; msg != "" {
			t.Fatalf("a writer failed: %s", msg)
		}
	}
	s, err := tryOpen(db, testRemote)
	if err != nil {
		t.Fatal(err)
	}
	var evs, items int
	s.db.QueryRow(`select count(*) from event`).Scan(&evs)
	s.db.QueryRow(`select count(*) from item`).Scan(&items)
	if evs != 80 || items != 80 {
		t.Fatalf("got %d events and %d items, want 80 and 80", evs, items)
	}
}

// A cache whose derived version differs is refolded from its events when it
// is opened; one of an older schema is emptied (GitHub holds the record); one
// of a newer schema or derived version is refused rather than misread.
func TestOpenMigratesAndRebuilds(t *testing.T) {
	db := filepath.Join(t.TempDir(), "cache.db")
	s, err := tryOpen(db, testRemote)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeItem(s, "k1", "From the events", 1); err != nil {
		t.Fatal(err)
	}
	// An older coord's fold: stale rows and a derived version older than 4,
	// from which only note.text changed (TestUpgradeFromDerived4).
	s.db.Exec(`update item set title = 'stale'`)
	metaSet(s.db, "derived_version", "3")
	s.db.Close()
	if s, err = tryOpen(db, testRemote); err != nil {
		t.Fatal(err)
	}
	if got := itemTitle(t, s, "k1"); got != "From the events" {
		t.Fatalf("after the derived rebuild the title is %q", got)
	}
	if got := metaGet(s.db, "derived_version"); got != strconv.Itoa(derivedVersion) {
		t.Fatalf("derived_version is %s after the rebuild", got)
	}
	inst := metaGet(s.db, "instance")

	metaSet(s.db, "derived_version", strconv.Itoa(derivedVersion+1))
	s.db.Close()
	if _, err := tryOpen(db, testRemote); err != errNewerSchema {
		t.Fatalf("a newer derived version opened: %v", err)
	}
	s, _ = tryOpen("", testRemote)
	s.db.Close()

	raw, _ := sql.Open("sqlite", db)
	metaSet(raw, "derived_version", strconv.Itoa(derivedVersion))
	metaSet(raw, "schema_version", strconv.Itoa(schemaVersion+1))
	raw.Close()
	if _, err := tryOpen(db, testRemote); err != errNewerSchema {
		t.Fatalf("a newer schema opened: %v", err)
	}

	// An older cache with a queued write is refused and left as it is: only
	// the coord that queued the write can send it.
	raw, _ = sql.Open("sqlite", db)
	metaSet(raw, "schema_version", strconv.Itoa(schemaVersion-1))
	var queuedEv string
	raw.QueryRow(`select id from event limit 1`).Scan(&queuedEv)
	raw.Exec(`insert into outbox(event) values(?)`, queuedEv)
	raw.Close()
	if _, err := tryOpen(db, testRemote); err != errOlderQueued {
		t.Fatalf("an older cache with a queued write opened: %v", err)
	}
	raw, _ = sql.Open("sqlite", db)
	var left int
	raw.QueryRow(`select count(*) from outbox`).Scan(&left)
	if queuedEv == "" || left != 1 || metaGet(raw, "schema_version") != strconv.Itoa(schemaVersion-1) {
		t.Fatalf("the refused cache changed: event %q, %d queued, schema %s", queuedEv, left, metaGet(raw, "schema_version"))
	}
	raw.Exec(`delete from outbox`)
	raw.Close()
	if s, err = tryOpen(db, testRemote); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow(`select count(*) from event`).Scan(&n)
	if n != 0 || metaGet(s.db, "schema_version") != strconv.Itoa(schemaVersion) || metaGet(s.db, "instance") == inst {
		t.Fatalf("an older schema was kept: %d events, schema %s", n, metaGet(s.db, "schema_version"))
	}
	s.db.Close()

	if _, err := tryOpen(db, "github:example/other"); err != errOtherRemote {
		t.Fatalf("a cache of another repository opened: %v", err)
	}
}

// A file a coord of derived version 4 left holds each note's text twice,
// in its event and in note.text, a column that could not be NULL. Opening
// it clears the copies without a rebuild, keeps a text an edit changed (to
// nothing too), and gives the freed pages back; each note then reads the text
// it read before, in a cache and in a local record alike.
func TestUpgradeFromDerived4(t *testing.T) {
	for _, local := range []bool{false, true} {
		t.Run(map[bool]string{false: "cache", true: "local record"}[local], func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "earlier.db")
			// open opens the file as a coord run does.
			open := func() *store {
				t.Helper()
				s := &store{path: p, remote: testRemote}
				prep := s.prepare
				if local {
					s.remote = localRemote
					prep = func() error { return s.prepareLocal("upgrade") }
				}
				if err := s.open(true, prep); err != nil {
					t.Fatal(err)
				}
				return s
			}
			s := open()
			f := &fx{t: t, s: s}
			k := f.item(1, 1, "Notes", "body")
			long := strings.Repeat("a long note that fills pages of the file. ", 100)
			for id := int64(11); id <= 40; id++ {
				f.note(k, id, 2, fmt.Sprintf("%d %s", id, long))
			}
			f.note(k, 41, 3, "first words")
			f.emit(k, &ev{kind: "note.edit", at: day(4), data: map[string]interface{}{"note": "gh:comment:41", "text": "edited words"}})
			f.note(k, 42, 3, "soon empty")
			f.emit(k, &ev{kind: "note.edit", at: day(4), data: map[string]interface{}{"note": "gh:comment:42", "text": ""}})
			f.note(k, 43, 3, "")
			s.db.Close()

			// What derived version 4 left: the text in every row, under a
			// definition that refuses NULL.
			raw, err := sql.Open("sqlite", p)
			if err != nil {
				t.Fatal(err)
			}
			raw.SetMaxOpenConns(1)
			var v int
			raw.QueryRow(`pragma schema_version`).Scan(&v)
			for _, q := range []string{
				`update note set text = ` + noteText("note"),
				`pragma writable_schema = on`,
				`update sqlite_master set sql = replace(sql, 'text text, edited_at', 'text text not null, edited_at') where name = 'note'`,
				`pragma schema_version = ` + strconv.Itoa(v+1),
				`pragma writable_schema = off`,
				`update meta set value = '4' where key = 'derived_version'`,
			} {
				if _, err := raw.Exec(q); err != nil {
					t.Fatal(q, err)
				}
			}
			want := map[string]string{}
			rows, _ := raw.Query(`select event, text from note`)
			for rows.Next() {
				var e, x string
				rows.Scan(&e, &x)
				want[e] = x
			}
			rows.Close()
			if _, err := raw.Exec(`insert into note(event, item, at, actor, headers, text, search) values('x', 'k1', 'x', 'x', '{}', null, 'x')`); err == nil {
				t.Fatal("the earlier definition took a NULL text")
			}
			var pages, segments int
			raw.QueryRow(`pragma page_count`).Scan(&pages)
			raw.QueryRow(`select count(distinct segid) from search_fts_idx`).Scan(&segments)
			raw.Close()
			if segments < 2 {
				t.Fatalf("the earlier file's search index has %d segments", segments)
			}
			if len(want) != 33 || want["gh:comment:41"] != "edited words" || want["gh:comment:42"] != "" || want["gh:comment:43"] != "" {
				t.Fatalf("the earlier file holds %d notes: %q %q %q", len(want), want["gh:comment:41"], want["gh:comment:42"], want["gh:comment:43"])
			}

			s = open()
			got := map[string]string{}
			kept := map[string]string{}
			rows, err = s.db.Query(`select n.event, ` + noteText("n") + `, n.text from note n`)
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var e, x string
				var stored sql.NullString
				rows.Scan(&e, &x, &stored)
				got[e] = x
				if stored.Valid {
					kept[e] = stored.String
				}
			}
			rows.Close()
			if !reflect.DeepEqual(got, want) {
				t.Errorf("the notes read otherwise after the upgrade")
			}
			// The two edits keep their texts; every other note is its event's.
			if !reflect.DeepEqual(kept, map[string]string{"gh:comment:41": "edited words", "gh:comment:42": ""}) {
				t.Errorf("note.text kept for %q", kept)
			}
			var after, free int
			var check string
			s.db.QueryRow(`pragma page_count`).Scan(&after)
			s.db.QueryRow(`pragma freelist_count`).Scan(&free)
			s.db.QueryRow(`pragma integrity_check`).Scan(&check)
			s.db.QueryRow(`select count(distinct segid) from search_fts_idx`).Scan(&segments)
			if after >= pages || free != 0 || check != "ok" || segments != 1 {
				t.Errorf("pages %d -> %d, %d free, integrity %s, %d index segments", pages, after, free, check, segments)
			}
			// A note written after the upgrade is kept once too.
			f.s = s
			f.note(k, 44, 5, "after the upgrade")
			var stored sql.NullString
			s.db.QueryRow(`select text from note where event = 'gh:comment:44'`).Scan(&stored)
			if stored.Valid {
				t.Errorf("a note written after the upgrade keeps note.text %q", stored.String)
			}
			if dv, c := metaGet(s.db, "derived_version"), metaGet(s.db, "compact"); dv != strconv.Itoa(derivedVersion) || c != "" {
				t.Errorf("derived version %s, compact mark %q", dv, c)
			}

			// Another coord leaves a compaction the upgrading one is running
			// to it, and runs one that coord stopped before finishing.
			for _, c := range []struct {
				mark string
				runs bool
			}{{nowMS(), false}, {"2026-01-01T00:00:00.000Z", true}} {
				metaSet(s.db, "compact", c.mark)
				s.db.Close()
				s = open()
				if ran := metaGet(s.db, "compact") == ""; ran != c.runs {
					t.Errorf("a mark of %s: compaction ran %v", c.mark, ran)
				}
			}

			// A compaction another coord's hold on the file stops is left
			// to the next command, and this coord's own writes still wait
			// for the file the usual time.
			const stale = "2026-01-01T00:00:00.000Z"
			metaSet(s.db, "compact", stale)
			hold, err := sql.Open("sqlite", p+"?_txlock=immediate")
			if err != nil {
				t.Fatal(err)
			}
			htx, err := hold.Begin()
			if err != nil {
				t.Fatal(err)
			}
			s.compact()
			go func() { time.Sleep(300 * time.Millisecond); htx.Rollback() }()
			if err := s.tx(func(tx *sql.Tx) error { return metaSet(tx, "probe", "1") }); err != nil {
				t.Errorf("a write after a compaction the hold stopped: %v", err)
			}
			hold.Close()
			if got := metaGet(s.db, "compact"); got != stale {
				t.Errorf("after a compaction the hold stopped, the mark is %q", got)
			}
			// One that fails otherwise is tried again a day later, not by
			// every command.
			s.db.Exec(searchDropSQL)
			s.compact()
			if at, due := s.compactMark(); !due || time.Until(at) < 23*time.Hour {
				t.Errorf("after a failed compaction the mark is %v", at)
			}
			s.db.Close()
		})
	}
}

// A refused new Issue takes the writes queued on it out of the outbox: they
// name an Issue GitHub never opened. No command can queue a write on a
// pending Issue yet (each takes an Issue number), so this reads the store.
func TestRefusedOpenTakesItsChain(t *testing.T) {
	s, err := tryOpen(filepath.Join(t.TempDir(), "cache.db"), testRemote)
	if err != nil {
		t.Fatal(err)
	}
	open := &ev{id: "01OPEN", item: "01OPEN", kind: "item.open", actor: "test", origin: "coord:test",
		data: map[string]interface{}{"title": "Queued", "kind": "issue"}}
	note := &ev{id: "01NOTE", item: "01OPEN", kind: "note.add", actor: "test", origin: "coord:test",
		data: map[string]interface{}{"text": "On the pending Issue."}}
	other := &ev{id: "01OTHER", item: "gh:number:104", kind: "note.add", actor: "test", origin: "coord:test",
		data: map[string]interface{}{"text": "Elsewhere."}}
	err = s.tx(func(tx *sql.Tx) error {
		for _, e := range []*ev{open, note, other} {
			if err := insertEvent(tx, e); err != nil {
				return err
			}
			if _, err := tx.Exec(`insert into outbox(event) values(?)`, e.id); err != nil {
				return err
			}
		}
		return newFoldCache(tx, s.remote).write("01OPEN")
	})
	if err != nil {
		t.Fatal(err)
	}
	s.drop("01OPEN", false)
	var queued, events int
	s.db.QueryRow(`select count(*) from outbox`).Scan(&queued)
	s.db.QueryRow(`select count(*) from event where item = '01OPEN'`).Scan(&events)
	if queued != 1 || events != 0 {
		t.Fatalf("after the refusal %d writes are queued and %d events name the Issue, want 1 and 0", queued, events)
	}
}

// A cache another process keeps locked past the busy timeout stops the
// command: it never moves to a cache in $TMPDIR, where its writes would
// queue out of sight of the next command.
func TestBusyCacheStops(t *testing.T) {
	if os.Getenv("COORD_TEST_BUSY") != "" {
		if s := openCache("example/coord-demo"); s != nil {
			fmt.Println("opened a cache in", s.where)
		}
		os.Exit(0)
	}
	dir := t.TempDir()
	db := filepath.Join(dir, "cache.db")
	raw, err := sql.Open("sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	conn, err := raw.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `begin exclusive`); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestBusyCacheStops$")
	c.Env = append(os.Environ(), "COORD_TEST_BUSY=1", "BUNKER_DB="+db, "TMPDIR="+filepath.Join(dir, "tmp"))
	out, err := c.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 || !strings.Contains(string(out), "is busy (another coord is opening it)") {
		t.Fatalf("a busy cache did not stop the command (%v): %s", err, out)
	}
}

// A rebuild keeps a parent the fold meets after its child: the child's
// "#N" is resolved once the parent's row exists, as a sync resolves it.
func TestRebuildKeepsParentFoldedAfterChild(t *testing.T) {
	db := filepath.Join(t.TempDir(), "cache.db")
	s, err := tryOpen(db, testRemote)
	if err != nil {
		t.Fatal(err)
	}
	// The parent arrives first, so the live fold resolves the child's parent;
	// the child's key sorts first, so a rebuild folds it before the parent.
	if err := writeItem(s, "z9", "Parent", 9); err != nil {
		t.Fatal(err)
	}
	if err := s.tx(func(tx *sql.Tx) error {
		e := &ev{id: "a2:open", item: "a2", kind: "item.open", actor: "test", origin: "github",
			data: map[string]interface{}{"title": "Child", "number": float64(2), "state": "open", "parent": float64(9)}}
		if err := insertEvent(tx, e); err != nil {
			return err
		}
		return newFoldCache(tx, s.remote).write("a2")
	}); err != nil {
		t.Fatal(err)
	}
	parent := func() string {
		var p sql.NullString
		s.db.QueryRow(`select parent from item where id = 'a2'`).Scan(&p)
		return p.String
	}
	if got := parent(); got != "z9" {
		t.Fatalf("before the rebuild the child's parent is %q", got)
	}
	metaSet(s.db, "derived_version", strconv.Itoa(derivedVersion-1))
	s.db.Close()
	if s, err = tryOpen(db, testRemote); err != nil {
		t.Fatal(err)
	}
	if got := parent(); got != "z9" {
		t.Fatalf("after the rebuild the child's parent is %q, want z9", got)
	}
}

// A write waits only for a queued write another coord claimed within
// heldWait: one held longer (its holder died with it, or GitHub is slow) and
// one nobody holds (GitHub cannot be reached) send it to the queue at once.
// The claim time is not an argument of any command, so this reads the store.
func TestWaitOnlyForARecentClaim(t *testing.T) {
	s, err := tryOpen(filepath.Join(t.TempDir(), "cache.db"), testRemote)
	if err != nil {
		t.Fatal(err)
	}
	e := &ev{id: "01HELD", item: "gh:number:104", kind: "note.add", actor: "test", origin: "coord:test",
		data: map[string]interface{}{"text": "In flight."}}
	if err := s.tx(func(tx *sql.Tx) error {
		if err := insertEvent(tx, e); err != nil {
			return err
		}
		_, err := tx.Exec(`insert into outbox(event) values(?)`, e.id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		claimed time.Duration // how long ago; 0: not held
		stale   int
	}{
		{"claimed just now", time.Second, 0},
		{"claimed a minute ago", time.Minute, 1},
		{"claimed nine minutes ago", 9 * time.Minute, 1},
		{"not held", 0, 1},
	} {
		var until interface{}
		if c.claimed > 0 {
			until = time.Now().Add(holdFor - c.claimed).UTC().Format("2006-01-02T15:04:05.000Z")
		}
		s.db.Exec(`update outbox set holder = 'other', held_until = ? where event = ?`, until, e.id)
		if got := s.stale(); got != c.stale {
			t.Errorf("%s: %d stale, want %d", c.name, got, c.stale)
		}
	}
}

// On Windows a value in Git Bash's form (a leading /) becomes cygpath's;
// any other value, another system, or a cygpath that fails keeps it as given.
func TestWinPath(t *testing.T) {
	cygpath := func(p string) (string, error) {
		if p == "/fail" {
			return "", fmt.Errorf("no cygpath")
		}
		return "C:/m" + p, nil
	}
	for _, c := range [][3]string{
		{"windows", "/c/a b/f.txt", "C:/m/c/a b/f.txt"},
		{"windows", `C:\a\f.txt`, `C:\a\f.txt`},
		{"windows", "C:/a/f.txt", "C:/a/f.txt"},
		{"windows", "rel/f.txt", "rel/f.txt"},
		{"windows", "/fail", "/fail"},
		{"linux", "/tmp/f.txt", "/tmp/f.txt"},
	} {
		if got := winPath(c[0], cygpath, c[1]); got != c[2] {
			t.Errorf("winPath(%s, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

// Each link goes to the one --file its whole destination names: on Windows
// in any of its spellings, but not to another drive; a literal %20 in a file
// name to that file, a %20 standing for a space to the other; a titled link
// keeps its title and is no file's link to rewrite.
func TestFileLinks(t *testing.T) {
	owners := func(goos, text string, paths ...string) string {
		ls, err := fileLinks(goos, text, paths)
		if err != nil {
			return err.Error()
		}
		var o []string
		for _, l := range ls {
			o = append(o, fmt.Sprintf("%d%v", l.owner, l.titled))
		}
		return strings.Join(o, " ")
	}
	for _, c := range []struct {
		goos, text, want string
		paths            []string
	}{
		{"windows", `[1](<C:\w\スクショ 置き場\在庫 1.png>) [2](C:/w/スクショ%20置き場/在庫%201.png) [3](/c/w/スクショ 置き場/在庫 1.png) [4](D:/w/スクショ 置き場/在庫 1.png)`,
			"0false 0false 0false -1false", []string{`C:\w\スクショ 置き場\在庫 1.png`}},
		{"linux", `[s](a%20b.txt) [l](<a b.txt>)`, "1false 0false", []string{"a b.txt", "a%20b.txt"}},
		{"linux", `[t](x "title") [u](x)`, "0true 0false", []string{"x", `x "title"`}},
	} {
		if got := owners(c.goos, c.text, c.paths...); got != c.want {
			t.Errorf("fileLinks(%s, %q) = %q, want %q", c.goos, c.text, got, c.want)
		}
	}
}

// The lookups a command or a write makes on every run go through an index
// rather than a scan that grows with the record, in a file an earlier coord
// made without those indexes: a child count, the "#N" parents and links a
// sync or a write resolves, the newest decisions, and a local record's
// comment by its id. fixKeys, otherDecisions and eventByRef run through a
// querier that explains each statement they send; a lookup by parent is
// explained as every child count and list asks it. Their rows are checked
// too.
func TestLookupsUseIndexes(t *testing.T) {
	for _, c := range []struct {
		name, mode, remote, metaRemote string
	}{
		{"cache", "github", testRemote, testRemote},
		{"local record", "local", localRemote, "local:growth"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "earlier.db")
			raw, err := sql.Open("sqlite", p)
			if err != nil {
				t.Fatal(err)
			}
			tx, _ := raw.Begin()
			if _, err := tx.Exec(schemaSQL + searchCreateSQL); err != nil {
				t.Fatal(err)
			}
			for _, kv := range [][2]string{{"schema_version", strconv.Itoa(schemaVersion)}, {"derived_version", strconv.Itoa(derivedVersion)},
				{"instance", "earlier"}, {"mode", c.mode}, {"remote", c.metaRemote}, {"name", "growth"}} {
				metaSet(tx, kv[0], kv[1])
			}
			// Three Missions, k1, k11 and k21, with nine Tasks each. Every
			// Task arrived before its Mission, so its parent and its mention
			// of the Mission are still "#N"; its mention of an Issue the
			// record does not hold stays so. Even numbers are closed.
			for n := 1; n <= 30; n++ {
				m := n - (n-1)%10
				var parent interface{}
				if n != m {
					parent = "#" + strconv.Itoa(m)
				}
				at := fmt.Sprintf("2026-01-01T00:00:%02d.000Z", n)
				k := "k" + strconv.Itoa(n)
				if _, err := tx.Exec(`insert into item(id, number, kind, title, body, body_event, parent, labels, open, opened_at, updated_at, search)
					values(?, ?, 'task', 't', 'b', 'e', ?, '[]', ?, ?, ?, 't')`, k, n, parent, n%2, at, at); err != nil {
					t.Fatal(err)
				}
				if n != m {
					tx.Exec(`insert into link(src, dst, kind) values(?, ?, 'mention'), (?, '#99999', 'mention')`, k, parent, k)
				}
				for j := 0; j < 3; j++ {
					ev := k + "-" + strconv.Itoa(j)
					headers := `{}`
					if j == 2 && n == m {
						headers = `{"Decided-by":"human"}`
					}
					tx.Exec(`insert into note(event, item, at, actor, headers, text, search) values(?, ?, ?, 'test', ?, 'x', 'x')`, ev, k, at, headers)
					tx.Exec(`insert into event(id, item, kind, actor, origin, at, data) values(?, ?, 'note.add', 'test', 'local', ?, ?)`,
						ev, k, at, `{"id":`+strconv.Itoa(n*3+j)+`}`)
				}
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			raw.Close()

			s := &store{path: p, remote: c.remote}
			prep := s.prepare
			if c.mode == "local" {
				prep = func() error { return s.prepareLocal("") }
			}
			if err := s.open(false, prep); err != nil {
				t.Fatal(err)
			}
			defer s.db.Close()
			// uses checks that a line of SQLite's plan for the statements
			// sent matches step: a SEARCH through an index finds rows by
			// its key; the SCAN of a partial index reads only its rows.
			uses := func(what string, pq *planQuerier, step string) {
				t.Helper()
				rx := regexp.MustCompile(`^` + step)
				for _, pl := range pq.plans {
					if rx.MatchString(pl) {
						return
					}
				}
				t.Errorf("%s has no plan step %s; plans:\n%s", what, step, strings.Join(pq.plans, "\n"))
			}

			if err := s.tx(func(tx *sql.Tx) error {
				pq := &planQuerier{q: tx, t: t}
				err := fixKeys(pq)
				uses("fixKeys", pq, `SEARCH p USING (COVERING )?INDEX item_number \(number=`)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			var left, toMission, toNone int
			s.db.QueryRow(`select count(*) from item where parent like '#%'`).Scan(&left)
			s.db.QueryRow(`select count(*) from link l join item i on i.id = l.src where l.dst = i.parent`).Scan(&toMission)
			s.db.QueryRow(`select count(*) from link where dst = '#99999'`).Scan(&toNone)
			if left != 0 || toMission != 27 || toNone != 27 {
				t.Errorf("after fixKeys: %d parents unresolved, %d mentions of the Mission resolved (want 27), %d of #99999 kept (want 27)", left, toMission, toNone)
			}

			pq := &planQuerier{q: s.db, t: t}
			var total, done int
			pq.QueryRow(`select count(*), coalesce(sum(open = 0), 0) from item where parent = ?`, "k1").Scan(&total, &done)
			uses("a lookup by parent", pq, `SEARCH item USING (COVERING )?INDEX item_parent \(parent=`)
			// Counted together, each item keeps its own counts: k2 has no
			// children, k11 and k21 have k12..k20 and k22..k30, five of them
			// closed.
			three, _ := decode(js(s.issuesJSON([]string{"k2", "k11", "k21"})))
			for i, want := range []string{`{"completed":0,"total":0}`, `{"completed":5,"total":9}`, `{"completed":5,"total":9}`} {
				if sub := string(js(jGet(three.([]interface{})[i], "sub_issues_summary"))); sub != want {
					t.Errorf("item %d of k2, k11, k21: sub_issues_summary %s, want %s", i, sub, want)
				}
			}

			pq = &planQuerier{q: s.db, t: t}
			if d := otherDecisions(pq); !strings.Contains(d, "#21 ") {
				t.Errorf("the newest decisions do not start at the newest Mission:\n%s", d)
			}
			uses("the newest decisions", pq, `SCAN n USING INDEX note_decided$`)

			if c.mode == "local" {
				pq = &planQuerier{q: s.db, t: t}
				if ev := eventByRef(pq, s.remote, 3*25+2); ev != "k25-2" {
					t.Errorf("comment %d is %q, want k25-2", 3*25+2, ev)
				}
				uses("a comment by its id", pq, `SEARCH event USING INDEX event_comment_id \(`)
			}
		})
	}
}

// planQuerier passes each statement on to q, keeping each line of SQLite's
// plan for it.
type planQuerier struct {
	q     querier
	t     *testing.T
	plans []string
}

func (p *planQuerier) explain(query string, args []interface{}) {
	rows, err := p.q.Query("explain query plan "+query, args...)
	if err != nil {
		p.t.Fatalf("explain %s: %v", query, err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, parent, notused int
		var detail string
		rows.Scan(&id, &parent, &notused, &detail)
		p.plans = append(p.plans, detail)
	}
}

func (p *planQuerier) Exec(query string, args ...interface{}) (sql.Result, error) {
	p.explain(query, args)
	return p.q.Exec(query, args...)
}

func (p *planQuerier) Query(query string, args ...interface{}) (*sql.Rows, error) {
	p.explain(query, args)
	return p.q.Query(query, args...)
}

func (p *planQuerier) QueryRow(query string, args ...interface{}) *sql.Row {
	p.explain(query, args)
	return p.q.QueryRow(query, args...)
}

// A fold rewrites only the note rows of the events changed since their item
// was last folded (foldChangedSQL); the rows it keeps must be what a whole
// fold writes. Random runs of the changes a record sees (new items, notes
// and states, edits, deletions, notes whose comment id sorts before older
// ones, queued writes acknowledged with a ref, a queued text refined, an
// Issue's number arriving after its first events, a placeholder's events
// moving to the Issue, items naming their own number as parent, notes under
// one heading), each folded as a write folds it, leave after every step the
// rows a whole fold of each item leaves (a second record, without
// fold_changed), and at the end the rows a rebuild from the events leaves.
// The seeds are fixed, so a failure names the run that shows it.
func TestFoldOfChangesEqualsRebuild(t *testing.T) {
	const seeds, steps = 1000, 6
	keys := []string{"k1", "k2", "k3", "gh:number:4", "k5"}
	for seed := int64(1); seed <= seeds; seed++ {
		changes, whole := openFoldTest(t, true), openFoldTest(t, false)
		ga := &changeGen{r: rand.New(rand.NewSource(seed)), keys: append([]string(nil), keys...)}
		gb := &changeGen{r: rand.New(rand.NewSource(seed)), keys: append([]string(nil), keys...)}
		var log []string
		for i := 0; i < steps; i++ {
			log = append(log, ga.apply(t, changes, i))
			gb.apply(t, whole, i)
			if got, want := derivedDump(t, changes.db, false), derivedDump(t, whole.db, false); got != want {
				t.Fatalf("seed %d: folding what changed differs from whole folds after\n  %s\n%s", seed, strings.Join(log, "\n  "), lineDiff(got, want))
			}
		}
		got := derivedDump(t, changes.db, true)
		if err := changes.tx(func(tx *sql.Tx) error { return rebuildDerived(tx, changes.remote) }); err != nil {
			t.Fatal(err)
		}
		if want := derivedDump(t, changes.db, true); got != want {
			t.Fatalf("seed %d: the folds differ from a rebuild after\n  %s\n%s", seed, strings.Join(log, "\n  "), lineDiff(got, want))
		}
		changes.db.Close()
		whole.db.Close()
	}
}

// A queued write (register) and a refused one taken out (drop) fold their
// item without fixKeys: an item that names its own number as parent keeps
// its own key there, and in its parent link, as a rebuild gives it.
func TestSelfParentFoldedWithoutFixKeys(t *testing.T) {
	for _, row := range []struct {
		name   string
		change func(tx *sql.Tx) error
	}{
		{"a queued note", func(tx *sql.Tx) error {
			e := &ev{id: "k1:queued", item: "k1", kind: "note.add", actor: "test", origin: "coord:x",
				data: map[string]interface{}{"text": "queued"}}
			if err := insertEvent(tx, e); err != nil {
				return err
			}
			_, err := tx.Exec(`insert into outbox(event) values(?)`, e.id)
			return err
		}},
		{"a refused note taken out", func(tx *sql.Tx) error {
			_, err := tx.Exec(`delete from event where id = 'k1:note'`)
			return err
		}},
	} {
		s := openFoldTest(t, true)
		err := s.tx(func(tx *sql.Tx) error {
			for _, e := range []*ev{
				{id: "k1:open", kind: "item.open", data: map[string]interface{}{"title": "t", "number": float64(1), "parent": float64(1), "state": "open"}},
				{id: "k1:note", kind: "note.add", data: map[string]interface{}{"text": "n", "id": float64(10)}},
			} {
				e.item, e.actor, e.origin = "k1", "test", "github"
				if err := insertEvent(tx, e); err != nil {
					return err
				}
			}
			if err := newFoldCache(tx, s.remote).write("k1"); err != nil {
				return err
			}
			return fixKeys(tx)
		})
		if err == nil {
			err = s.tx(func(tx *sql.Tx) error {
				if err := row.change(tx); err != nil {
					return err
				}
				return newFoldCache(tx, s.remote).write("k1")
			})
		}
		if err != nil {
			t.Fatalf("%s: %v", row.name, err)
		}
		got := derivedDump(t, s.db, false)
		if err := s.tx(func(tx *sql.Tx) error { return rebuildDerived(tx, s.remote) }); err != nil {
			t.Fatal(err)
		}
		if want := derivedDump(t, s.db, false); got != want {
			t.Errorf("%s: the fold differs from a rebuild:\n%s", row.name, lineDiff(got, want))
		}
		s.db.Close()
	}
}

// openFoldTest is a record in memory; without tracked changes, every fold
// in it is a whole one.
func openFoldTest(t *testing.T, tracked bool) *store {
	s, err := tryOpen("", testRemote)
	if err != nil {
		t.Fatal(err)
	}
	if !tracked {
		rows, _ := s.db.Query(`select name from sqlite_temp_master where type = 'trigger'`)
		var names []string
		for rows.Next() {
			var n string
			rows.Scan(&n)
			names = append(names, n)
		}
		rows.Close()
		for _, n := range names {
			s.db.Exec(`drop trigger temp."` + n + `"`)
		}
		s.db.Exec(`drop table temp.fold_changed`)
	}
	return s
}

// changeGen makes random changes to a record's events, refs and outbox, as
// the record's own writes, the outbox and the import make them: an Issue
// keeps its number, which its own queued item.open lacks until GitHub gives
// it; only notes, edits and queued writes are deleted; a placeholder
// (gh:number:4, a write queued before the Issue was seen) moves to the
// Issue's key once. One Issue, k5, moves between numbers 5 and 6 (a
// transfer) and may name either as its parent; nothing else names them,
// since a link to a number whose Issue moved stays where it was resolved
// until the item that holds it is folded again, which a rebuild does not
// reproduce whatever a fold keeps. Now and then an item.open makes an item a
// pull request.
type changeGen struct {
	r     *rand.Rand
	keys  []string
	moved bool
}

// apply makes one change, now and then up to three as an import does, and
// folds as a write does, in one transaction, and names the changes.
func (g *changeGen) apply(t *testing.T, s *store, step int) string {
	var names []string
	err := s.tx(func(tx *sql.Tx) error {
		var folds []string
		rebuild := false
		n := 1
		if g.r.Intn(3) == 0 {
			n += 1 + g.r.Intn(2)
		}
		for j := 0; j < n; j++ {
			name, f := g.change(tx, step*3+j)
			names = append(names, name)
			folds = append(folds, f...)
			rebuild = rebuild || f == nil
		}
		if rebuild {
			return rebuildDerived(tx, s.remote)
		}
		// Each item once, as a write and an import fold.
		fc := newFoldCache(tx, s.remote)
		done := map[string]bool{}
		for _, k := range folds {
			if done[k] {
				continue
			}
			done[k] = true
			if err := fc.write(k); err != nil {
				return err
			}
		}
		return fixKeys(tx)
	})
	if err != nil {
		t.Fatalf("step %d (%s): %v", step, strings.Join(names, ", "), err)
	}
	return strings.Join(names, ", ")
}

// change makes one change and names it and the items a write folds after
// it; nil for a rebuild.
func (g *changeGen) change(tx *sql.Tx, step int) (string, []string) {
	r := g.r
	ki := r.Intn(len(g.keys))
	key, number := g.keys[ki], float64(ki+1)
	parent := float64(r.Intn(4))
	if key == "k5" {
		number, parent = float64(5+r.Intn(2)), []float64{0, 5, 6}[r.Intn(3)]
	}
	pick := func(where string) (string, string) {
		rows, _ := tx.Query(`select id, item from event where ` + where + ` order by seq`)
		var ids, items []string
		for rows.Next() {
			var id, item string
			rows.Scan(&id, &item)
			ids, items = append(ids, id), append(items, item)
		}
		rows.Close()
		if len(ids) == 0 {
			return "", ""
		}
		i := r.Intn(len(ids))
		return ids[i], items[i]
	}
	at := fmt.Sprintf("2026-12-17T%02d:%02d:%02d.000Z", step/60, step%60, r.Intn(60))
	// Nothing names #4, which the placeholder holds until it moves.
	text := func() string {
		var b strings.Builder
		if r.Intn(4) > 0 {
			b.WriteString("<!-- coord:v1 kind=note -->\nActor: a" + strconv.Itoa(r.Intn(2)) + "@test\n")
			switch r.Intn(4) {
			case 0:
				b.WriteString("State: needs-decision\n")
			case 1:
				b.WriteString("State: waiting\n")
			case 2:
				b.WriteString("Decided-by: human\n")
			}
			b.WriteString("\n")
		}
		b.WriteString([]string{"## Same heading", "## Same heading 2026-12-2" + strconv.Itoa(r.Intn(3)), "## Other"}[r.Intn(3)])
		b.WriteString("\n\nsee #" + strconv.Itoa(1+r.Intn(3)) + " and #" + strconv.Itoa(1+r.Intn(3)) + "\n")
		return b.String()
	}
	add := func(e *ev, queued bool) string {
		e.origin = []string{"github", "coord:other", "local-instance"}[r.Intn(3)]
		e.item, e.actor, e.at = key, "test", at
		insertEvent(tx, e)
		if queued {
			tx.Exec(`insert into outbox(event) values(?)`, e.id)
		}
		return e.id
	}
	labels := []interface{}{"🎯 mission", "⏳ waiting", "🙋 needs decision", "✋ needs action", "other"}
	switch c := r.Intn(14); {
	case c == 0:
		queued := r.Intn(3) == 0
		d := map[string]interface{}{"title": "t" + strconv.Itoa(r.Intn(3)), "body": text(), "parent": parent,
			"state": []string{"open", "closed"}[r.Intn(2)], "labels": labels[:r.Intn(len(labels))]}
		if !queued {
			d["number"] = number
		}
		if r.Intn(8) == 0 {
			d["kind"] = "pr"
		}
		return fmt.Sprintf("item.open %s queued=%v", add(&ev{id: key + ":open", kind: "item.open", data: d}, queued), queued), []string{key}
	case c <= 5:
		kind := []string{"note.add", "state.set"}[r.Intn(2)]
		// A comment edited on GitHub before it was read has a later updated_at.
		d := map[string]interface{}{"text": text(), "created_at": at, "updated_at": []string{at, "2026-12-18T00:00:00Z"}[r.Intn(2)], "login": "someone"}
		if kind == "state.set" {
			d["state"] = []string{"needs-decision", "waiting", "clear"}[r.Intn(3)]
		}
		queued := r.Intn(3) == 0
		if !queued {
			// Mostly in order; now and then a comment that sorts before older ones.
			d["id"] = float64(1000 + step*10 - r.Intn(2)*500)
		}
		return fmt.Sprintf("%s %s queued=%v", kind, add(&ev{id: fmt.Sprintf("%s:n%d", key, step), kind: kind, data: d}, queued), queued), []string{key}
	case c == 6:
		note, item := pick(`kind in ('note.add', 'state.set')`)
		if note == "" {
			return "no note to edit", []string{key}
		}
		key = item
		return "note.edit " + add(&ev{id: fmt.Sprintf("%s:e%d", note, step), kind: "note.edit",
			data: map[string]interface{}{"note": note, "text": text(), "updated_at": at}}, false), []string{key}
	case c == 7:
		var d map[string]interface{}
		switch e := r.Intn(4); {
		case key == "k5" && e < 2:
			// A transfer gives k5 a new number; its parent may name the old one.
			d = map[string]interface{}{"number": number, "parent": parent}
		case e == 0:
			d = map[string]interface{}{"number": number}
		case e == 1:
			d = map[string]interface{}{"parent": parent}
		case e == 2:
			d = map[string]interface{}{"labels_add": []interface{}{labels[r.Intn(len(labels))]}}
		default:
			d = map[string]interface{}{"labels_remove": []interface{}{labels[r.Intn(len(labels))]}}
		}
		return "item.edit " + add(&ev{id: fmt.Sprintf("%s:x%d", key, step), kind: "item.edit", data: d}, false), []string{key}
	case c == 8:
		kind := []string{"item.close", "item.reopen", "body.revise"}[r.Intn(3)]
		return kind + " " + add(&ev{id: fmt.Sprintf("%s:x%d", key, step), kind: kind,
			data: map[string]interface{}{"reason": "completed", "body": text()}}, false), []string{key}
	case c == 9:
		id, item := pick(`kind in ('note.add', 'state.set', 'note.edit') or id in (select event from outbox)`)
		if id == "" {
			return "nothing to delete", []string{key}
		}
		for _, q := range []string{`delete from outbox where event = ?`, `delete from remote_ref where event = ?`, `delete from event where id = ?`} {
			tx.Exec(q, id)
		}
		return "delete " + id, []string{item}
	case c == 10:
		id, item := pick(`id in (select event from outbox)`)
		if id == "" {
			return "nothing queued", []string{key}
		}
		tx.Exec(`delete from outbox where event = ?`, id)
		tx.Exec(`insert or replace into remote_ref(event, remote, ref) values(?, ?, ?)`, id, testRemote, strconv.Itoa(2000+step))
		return "ack " + id, []string{item}
	case c == 11:
		id, item := pick(`kind in ('note.add', 'state.set')`)
		if id == "" {
			return "no note to refine", []string{key}
		}
		tx.Exec(`update event set data = json_set(data, '$.text', ?) where id = ?`, text(), id)
		return "refine " + id, []string{item}
	case c == 12:
		if g.moved {
			return "moved already", []string{key}
		}
		g.moved, g.keys[3], key = true, "k4", "k4"
		tx.Exec(`update event set item = 'k4' where item = 'gh:number:4'`)
		return "move gh:number:4 to k4", [][]string{{"k4", "gh:number:4"}, {"gh:number:4", "k4"}}[r.Intn(2)]
	default:
		return "rebuild", nil
	}
}

// derivedDump is every derived row and each document of the search index,
// with rowids replaced by the row they stand for, in one order; with terms,
// each term the index holds for a document too.
func derivedDump(t *testing.T, db *sql.DB, terms bool) string {
	t.Helper()
	doc := func(rid string) string {
		return `case ` + rid + ` % 4 when 0 then 'item ' || (select id from item where rowid = ` + rid + ` / 4)
			when 1 then 'note ' || (select event from note where rowid = ` + rid + ` / 4) else 'other' end`
	}
	var b strings.Builder
	qs := []string{
		`select * from item order by id`,
		`select * from note order by event`,
		`select * from link order by src, dst, kind`,
		`select ` + doc("rid") + `, item, at, len from search_doc order by 1`,
	}
	if terms {
		qs = append(qs, `select `+doc("doc")+`, term, col, offset from search_inst order by 1, 2, 3, 4`)
	}
	for _, q := range qs {
		rows, err := db.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			v := make([]interface{}, len(cols))
			p := make([]interface{}, len(cols))
			for i := range v {
				p[i] = &v[i]
			}
			if err := rows.Scan(p...); err != nil {
				t.Fatal(err)
			}
			for i, x := range v {
				if i > 0 {
					b.WriteString(" ")
				}
				switch x := x.(type) {
				case nil:
					b.WriteString("NULL")
				case string:
					b.WriteString(strconv.Quote(x))
				default:
					fmt.Fprint(&b, x)
				}
			}
			b.WriteString("\n")
		}
		rows.Close()
	}
	return b.String()
}

// lineDiff lists the lines only a has (-) and only b has (+).
func lineDiff(a, b string) string {
	n := map[string]int{}
	for _, l := range strings.Split(b, "\n") {
		n[l]++
	}
	var out []string
	for _, l := range strings.Split(a, "\n") {
		if n[l] > 0 {
			n[l]--
		} else {
			out = append(out, "- "+l)
		}
	}
	for _, l := range strings.Split(b, "\n") {
		if n[l] > 0 {
			n[l]--
			out = append(out, "+ "+l)
		}
	}
	return strings.Join(out, "\n")
}
