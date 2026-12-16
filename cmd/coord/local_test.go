package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRecord creates a local record named name in dir and makes it this
// process's record, as init --local and chooseRecord do.
func newRecord(t *testing.T, dir, name string) *store {
	t.Helper()
	s := &store{path: filepath.Join(dir, "local-"+name+".db"), remote: localRemote}
	if err := s.open(true, func() error { return s.prepareLocal(name) }); err != nil {
		t.Fatal(err)
	}
	return s
}

// useRecord makes s the record ghCall answers from.
func useRecord(s *store) {
	local, cache, cacheOn = s, s, true
	repo = "local/" + s.name
	shownStates = map[int64][]string{}
}

// lpost makes one write through ghCall, as a command does.
func lpost(t *testing.T, path, body string) map[string]interface{} {
	t.Helper()
	out, ok := ghCall([]byte(body), os.Stderr, "api", "--method", "POST", "repos/"+repo+"/"+path, "--input", "-")
	if !ok {
		t.Fatalf("POST %s refused", path)
	}
	v, _ := decode(out)
	m, _ := v.(map[string]interface{})
	return m
}

// Two coords writing one local record at once: every Issue gets its own
// number, every note its own id, and each writer's events keep its order in
// the one seq order. Run with -count=N to repeat.
func TestTwoProcessesWriteOneLocalRecord(t *testing.T) {
	if w := os.Getenv("COORD_TEST_LOCAL_WRITER"); w != "" {
		s, err := openLocal(os.Getenv("COORD_TEST_DB"))
		if err != nil {
			fmt.Println("open:", err)
			os.Exit(1)
		}
		useRecord(s)
		for i := 0; i < 20; i++ {
			out, ok := ghCall([]byte(fmt.Sprintf(`{"title":"%s-%02d","body":""}`, w, i)), os.Stdout,
				"api", "--method", "POST", "repos/"+repo+"/issues", "--input", "-")
			if !ok {
				os.Exit(1)
			}
			v, _ := decode(out)
			n := jRawOr(jGet(v, "number"), "")
			if _, ok := ghCall([]byte(fmt.Sprintf(`{"body":"%s-%02d note"}`, w, i)), os.Stdout,
				"api", "--method", "POST", "repos/"+repo+"/issues/"+n+"/comments", "--input", "-"); !ok {
				os.Exit(1)
			}
		}
		os.Exit(0)
	}
	dir := t.TempDir()
	s := newRecord(t, dir, "two")
	s.db.Close()
	var cmds []*exec.Cmd
	for _, w := range []string{"a", "b"} {
		c := exec.Command(os.Args[0], "-test.run=^TestTwoProcessesWriteOneLocalRecord$")
		c.Env = append(os.Environ(), "COORD_TEST_LOCAL_WRITER="+w, "COORD_TEST_DB="+s.path)
		cmds = append(cmds, c)
	}
	outs := make([]chan string, len(cmds))
	for i, c := range cmds {
		outs[i] = make(chan string, 1)
		go func(c *exec.Cmd, out chan string) {
			if b, err := c.CombinedOutput(); err != nil {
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
	s, err := openLocal(s.path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	var items, distinct, maxN, notes, ids, maxID int
	s.db.QueryRow(`select count(*), count(distinct number), max(number) from item`).Scan(&items, &distinct, &maxN)
	s.db.QueryRow(`select count(*), count(distinct json_extract(data, '$.id')), max(json_extract(data, '$.id'))
		from event where kind = 'note.add'`).Scan(&notes, &ids, &maxID)
	if items != 40 || distinct != 40 || maxN != 40 {
		t.Fatalf("items %d, distinct numbers %d, max %d; want 40, 40, 40", items, distinct, maxN)
	}
	if notes != 40 || ids != 40 || maxID != 40 {
		t.Fatalf("notes %d, distinct ids %d, max %d; want 40, 40, 40", notes, ids, maxID)
	}
	// Each writer's own events, in seq order, are the order it wrote them.
	for _, w := range []string{"a", "b"} {
		rows, err := s.db.Query(`select coalesce(json_extract(data, '$.title'), json_extract(data, '$.text')) from event
			where coalesce(json_extract(data, '$.title'), json_extract(data, '$.text')) like ? order by seq`, w+"-%")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var x string
			rows.Scan(&x)
			got = append(got, x)
		}
		rows.Close()
		for i := 0; i < 20; i++ {
			if len(got) != 40 || got[2*i] != fmt.Sprintf("%s-%02d", w, i) || got[2*i+1] != fmt.Sprintf("%s-%02d note", w, i) {
				t.Fatalf("writer %s's events in seq order: %v", w, got)
			}
		}
	}
}

// A number is the largest number in the record plus one, not a count: an
// imported record with a gap goes on after its largest number.
func TestLocalNumbersFollowTheLargest(t *testing.T) {
	s := newRecord(t, t.TempDir(), "n")
	defer s.db.Close()
	useRecord(s)
	defer func() { local, cache = nil, nil }()
	if n := jRawOr(lpost(t, "issues", `{"title":"one","body":""}`)["number"], ""); n != "1" {
		t.Fatalf("the first Issue is #%s", n)
	}
	row := exportRow{ID: "01J0000000000000000000000A", Item: "01J0000000000000000000000A", Kind: "item.open",
		Actor: "test", Origin: "01J0000000000000000000000B", At: "2026-01-01T00:00:00.000Z",
		Data: map[string]interface{}{"number": float64(7), "title": "seven", "body": "", "state": "open", "labels": []interface{}{}}}
	if n, _, err := s.importRows([]exportRow{row}); err != nil || n != 1 {
		t.Fatalf("import: %d rows, %v", n, err)
	}
	if n := jRawOr(lpost(t, "issues", `{"title":"next","body":""}`)["number"], ""); n != "8" {
		t.Fatalf("after #7 the next Issue is #%s, want #8", n)
	}
	a := lpost(t, "issues/1/comments", `{"body":"first"}`)
	b := lpost(t, "issues/8/comments", `{"body":"second"}`)
	if jRawOr(a["id"], "") != "1" || jRawOr(b["id"], "") != "2" {
		t.Fatalf("comment ids %v and %v, want 1 and 2 across Issues", a["id"], b["id"])
	}
}

// An import adds each event once, whatever runs it twice, and leaves out a
// write that was still waiting for GitHub in the record it came from.
func TestImportIsPutIfAbsent(t *testing.T) {
	s := newRecord(t, t.TempDir(), "i")
	defer s.db.Close()
	rows := []exportRow{
		{ID: "01J0000000000000000000000A", Item: "01J0000000000000000000000A", Kind: "item.open", Actor: "test",
			Origin: "github", At: "2026-01-01T00:00:00.000Z",
			Data: map[string]interface{}{"number": float64(1), "title": "one", "body": "", "state": "open"}},
		{ID: "01J0000000000000000000000C", Item: "01J0000000000000000000000A", Kind: "note.add", Actor: "test",
			Origin: "coord:x", At: "2026-01-01T00:00:01.000Z", Pending: true,
			Data: map[string]interface{}{"text": "queued"}},
	}
	if n, skipped, err := s.importRows(rows); err != nil || n != 1 || skipped != 1 {
		t.Fatalf("first import: %d added, %d skipped, %v; want 1, 1", n, skipped, err)
	}
	if n, _, err := s.importRows(rows); err != nil || n != 0 {
		t.Fatalf("second import added %d (%v); want 0", n, err)
	}
	if got := itemTitle(t, s, "01J0000000000000000000000A"); got != "one" {
		t.Fatalf("the imported Issue's title is %q", got)
	}
}

// Which record a command uses (docs/REFERENCE.md "A record on this machine
// only"): rows of the bunker directory's contents and the environment.
func TestRecordChoice(t *testing.T) {
	for _, c := range []struct {
		name            string
		records         []string
		repoOpt, envRep string
		bunkerDB        string // a record name, or "cache"
		moved           bool
		want            string // the record's name, "" for GitHub
	}{
		{name: "no record", want: ""},
		{name: "one record", records: []string{"a"}, want: "a"},
		{name: "one record, --repo", records: []string{"a"}, repoOpt: "x/y", want: ""},
		{name: "one record, COORD_REPO", records: []string{"a"}, envRep: "x/y", want: ""},
		{name: "two records, BUNKER_DB names one", records: []string{"a", "b"}, bunkerDB: "b", want: "b"},
		{name: "BUNKER_DB names a cache", records: []string{"a"}, bunkerDB: "cache", want: ""},
		{name: "a moved record", records: []string{"a"}, moved: true, want: ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("BUNKER_DIR", dir)
			t.Setenv("COORD_REPO", c.envRep)
			t.Setenv("BUNKER_DB", "")
			for _, n := range c.records {
				s := newRecord(t, dir, n)
				if c.moved {
					for _, kv := range [][2]string{{"mode", "moved"}, {"remote", "github:x/moved"}, {"moved_repo", "x/moved"}, {"moved_done", "1"}} {
						metaSet(s.db, kv[0], kv[1])
					}
				}
				s.db.Close()
			}
			switch c.bunkerDB {
			case "":
			case "cache":
				p := filepath.Join(dir, "cache.db")
				s, err := tryOpen(p, testRemote)
				if err != nil {
					t.Fatal(err)
				}
				s.db.Close()
				t.Setenv("BUNKER_DB", p)
			default:
				t.Setenv("BUNKER_DB", filepath.Join(dir, "local-"+c.bunkerDB+".db"))
			}
			local, cache, cacheOn, recordFromDB, cacheFile = nil, nil, false, false, ""
			repo, repoFrom, cmdName = c.repoOpt, "", "items"
			defer func() {
				if local != nil {
					local.db.Close()
				}
				local, cache, cacheOn, repo, cacheFile = nil, nil, false, "", ""
			}()
			chooseRecord()
			got := ""
			if local != nil {
				got = local.name
			}
			if got != c.want {
				t.Fatalf("chose %q, want %q", got, c.want)
			}
			if c.moved && (repo != "x/moved" || cacheFile != filepath.Join(dir, cacheName("x/moved"))) {
				t.Fatalf("a moved record hands over to repo %q, cache %q", repo, cacheFile)
			}
		})
	}
}

// A write that reached a record after its move's last pass (§10.6) is sent
// to GitHub by the next command that opens the record. The stub gh is the
// boundary, as in tests/run-tests.sh.
func TestLateWriteAfterMoveIsSent(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("the stub gh needs jq")
	}
	stub, _ := filepath.Abs("../../tests/stub")
	sd := t.TempDir()
	for f, b := range map[string]string{
		"repo":          "example/moved\n",
		"labels.json":   "[]\n",
		"comments.json": "[]\n",
		"issues.json":   `[{"number": 1, "title": "one", "body": "", "state": "open", "labels": []}]` + "\n",
	} {
		os.WriteFile(filepath.Join(sd, f), []byte(b), 0o600)
	}
	t.Setenv("STUB_DIR", sd)
	t.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := t.TempDir()
	s := newRecord(t, dir, "late")
	useRecord(s)
	lpost(t, "issues", `{"title":"one","body":""}`)
	lpost(t, "issues/1/comments", `{"body":"sent by the move"}`)
	local, cache = nil, nil
	// The move sent both events and finished.
	target := "github:example/moved"
	s.db.Exec(`insert into item_ref(item, remote, number, node_id) select id, ?, number, 'n1' from item`, target)
	s.db.Exec(`insert into remote_ref(event, remote, ref) select id, ?, '1' from event`, target)
	for _, kv := range [][2]string{{"mode", "moved"}, {"remote", target}, {"moved_repo", "example/moved"}, {"moved_done", "1"}} {
		metaSet(s.db, kv[0], kv[1])
	}
	// Then one more note reached the record.
	s.target = target
	useRecord(s)
	lpost(t, "issues/1/comments", `{"body":"written late"}`)
	local, cache, repo = nil, nil, ""
	if n := s.unpushed(); n != 1 {
		t.Fatalf("%d events wait to be sent, want 1", n)
	}
	s.db.Close()
	s, err := openLocal(s.path)
	if err != nil {
		t.Fatal(err)
	}
	movedOver(s)
	b, _ := os.ReadFile(filepath.Join(sd, "comments.json"))
	if strings.Count(string(b), `"body"`) != 1 || !strings.Contains(string(b), "written late") {
		t.Fatalf("GitHub's comments after the next command: %s", b)
	}
	if repo != "example/moved" {
		t.Fatalf("the command goes on with %q", repo)
	}
	s, _ = openLocal(s.path)
	defer s.db.Close()
	if n := s.unpushed(); n != 0 {
		t.Fatalf("%d events still wait", n)
	}
	repo = ""
}

// A local record's board moves a ref only forward, as GitHub does with force
// false: to a commit whose parent is the commit the ref is at. Else 422 and
// the ref stays, so of two sessions taking an entry over one wins.
func TestLocalBoardRefMovesOnlyForward(t *testing.T) {
	s := newRecord(t, t.TempDir(), "board")
	const ref = "refs/bunker/claims/1"
	call := func(method, p string, body map[string]interface{}) (map[string]interface{}, int) {
		out, code := s.boardAnswer(ghReq{method: method, body: body}, p)
		v, _ := decode(out)
		m, _ := v.(map[string]interface{})
		return m, code
	}
	commit := func(parent string) string {
		b := map[string]interface{}{"message": "Lead check-in: #1\n\nLead: a/b\n", "tree": emptyTree}
		if parent != "" {
			b["parents"] = []interface{}{parent}
		}
		m, code := call("POST", "commits", b)
		if code != 0 {
			t.Fatalf("POST commits: %d", code)
		}
		return jStr(m["sha"])
	}
	at := func() string {
		m, code := call("GET", "ref/bunker/claims/1", nil)
		if code != 0 {
			return ""
		}
		return jStr(jGet(jGet(m, "object"), "sha"))
	}
	first := commit("")
	if _, code := call("POST", "refs", map[string]interface{}{"ref": ref, "sha": first}); code != 0 {
		t.Fatalf("POST refs: %d", code)
	}
	var second string
	for _, row := range []struct {
		name     string
		sha      func() string // the commit the ref is to move to
		del      bool          // the ref is deleted first
		want     int
		wantAt   func() string
		oldReads bool // the commit the ref was at still reads
	}{
		{"its parent is the ref's commit: moves", func() string { second = commit(first); return second }, false, 0, func() string { return second }, true},
		{"another parent: refused, the ref stays", func() string { return commit(first) }, false, 422, func() string { return second }, false},
		{"no parent: refused, the ref stays", func() string { return commit("") }, false, 422, func() string { return second }, false},
		{"no ref: refused", func() string { return commit(second) }, true, 422, func() string { return "" }, false},
	} {
		before := at()
		if row.del {
			if _, code := call("DELETE", ref, nil); code != 0 {
				t.Fatalf("%s: DELETE: %d", row.name, code)
			}
		}
		_, code := call("PATCH", ref, map[string]interface{}{"sha": row.sha(), "force": false})
		if code != row.want {
			t.Errorf("%s: PATCH answered %d, want %d", row.name, code, row.want)
		}
		if got, want := at(), row.wantAt(); got != want {
			t.Errorf("%s: the ref is at %q, want %q", row.name, got, want)
		}
		if row.oldReads {
			if _, code := call("GET", "commits/"+before, nil); code != 0 {
				t.Errorf("%s: the commit the ref was at no longer reads (%d)", row.name, code)
			}
		}
	}
	// doctor --fix deletes the Mission check-ins kept before 0.25.0, one
	// moved by a takeover, with their commits, and leaves the claim.
	call("POST", "refs", map[string]interface{}{"ref": ref, "sha": commit("")})
	board := func() (b string) {
		s.db.QueryRow(`select group_concat(ref) || (select count(*) from lead_commit) from lead_ref`).Scan(&b)
		return b
	}
	before, in1 := board(), commit("")
	call("POST", "refs", map[string]interface{}{"ref": "refs/bunker/leads/7", "sha": in1})
	call("PATCH", "refs/bunker/leads/7", map[string]interface{}{"sha": commit(in1)})
	call("POST", "refs", map[string]interface{}{"ref": "refs/bunker/leads/9", "sha": commit("")})
	useRecord(s)
	defer func() { local, cache, repo, fixes = nil, nil, "", 0 }()
	if deleteCheckins(checkinRows("")); fixes != 0 || board() != before {
		t.Errorf("after --fix: %d fixes, the board %q, want 0 and %q", fixes, board(), before)
	}
}

// A local record keeps GitHub's sub-issue limits in the write itself: at
// most 100 under one Issue, closed ones included, and one parent per Issue,
// so a writer that read room or no parent before another wrote cannot
// break either. A refused write changes nothing.
func TestLocalSubIssueLimits(t *testing.T) {
	s := newRecord(t, t.TempDir(), "cap")
	defer s.db.Close()
	useRecord(s)
	defer func() { local, cache, cmdName, parent = nil, nil, "", "" }()
	send := func(method, path, body string) bool {
		_, ok := ghCall([]byte(body), nil, "api", "--method", method, "repos/"+repo+"/"+path, "--input", "-")
		return ok
	}
	lpost(t, "issues", `{"title":"mission","body":""}`)
	lpost(t, "issues", `{"title":"successor","body":""}`)
	cmdName, parent = "issue-new", "1"
	for i := 0; i < 100; i++ {
		lpost(t, "issues", fmt.Sprintf(`{"title":"task %d","body":""}`, i))
	}
	cmdName, parent = "", ""
	lpost(t, "issues", `{"title":"loose","body":""}`)
	if !send("PATCH", "issues/3", `{"state":"closed"}`) {
		t.Fatal("cannot close #3")
	}
	state := func() string {
		var items, under1 int
		var p103, p3 string
		s.db.QueryRow(`select count(*) from item`).Scan(&items)
		s.db.QueryRow(`select count(*) from item where parent = (select id from item where number = 1)`).Scan(&under1)
		s.db.QueryRow(`select coalesce((select number from item p where p.id = i.parent), 0) from item i where number = 103`).Scan(&p103)
		s.db.QueryRow(`select coalesce((select number from item p where p.id = i.parent), 0) from item i where number = 3`).Scan(&p3)
		return fmt.Sprintf("items %d, under #1 %d, #103 under %s, #3 under %s", items, under1, p103, p3)
	}
	want := "items 103, under #1 100, #103 under 0, #3 under 1"
	if got := state(); got != want {
		t.Fatalf("before: %s, want %s", got, want)
	}
	cmdName, parent = "issue-new", "1"
	if send("POST", "issues", `{"title":"task 100","body":""}`) {
		t.Fatal("a create under a parent with 100 went through")
	}
	cmdName, parent = "", ""
	if send("POST", "issues/1/sub_issues", `{"sub_issue_id":103}`) {
		t.Fatal("a link under a parent with 100 went through")
	}
	if got := state(); got != want {
		t.Fatalf("after the refusals: %s, want %s", got, want)
	}
	if !send("POST", "issues/2/sub_issues", `{"sub_issue_id":103}`) || !send("POST", "issues/2/sub_issues", `{"sub_issue_id":103}`) {
		t.Fatal("a link to a parent with room, or its rerun, was refused")
	}
	if send("POST", "issues/2/sub_issues", `{"sub_issue_id":3}`) {
		t.Fatal("an Issue with a parent got a second one")
	}
	if got, want := state(), "items 103, under #1 100, #103 under 2, #3 under 1"; got != want {
		t.Fatalf("after the links: %s, want %s", got, want)
	}
}
