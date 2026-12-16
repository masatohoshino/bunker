package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	// An older coord's fold: stale rows and an older derived version.
	s.db.Exec(`update item set title = 'stale'`)
	metaSet(s.db, "derived_version", strconv.Itoa(derivedVersion-1))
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
