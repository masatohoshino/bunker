package main

import (
	"database/sql"
	"math"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Normalization (store spec §8.2): NFC and NFD match, full and half width
// match, ß folds to ss, and the segments find cuts snippets with join to the
// same text.
func TestNormalization(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Café", "café"},  // NFC
		{"Café", "café"}, // NFD composes
		{"ＰＲ　ﾚﾋﾞｭｰ", "pr レビュー"}, // full-width Latin, ideographic space, half-width kana
		{"ｶﾀｶﾅ", "カタカナ"},
		{"Straße", "strasse"},
		{"ΣΊΣΥΦΟΣ", "σίσυφοσ"},
		{"判断　ＤＢ", "判断 db"},
		{"To-Do list, e\u2011mail", "todo list, email"},    // a hyphen between letters drops (NFKC maps U+2011 to U+2010)
		{"a--b 2026-12-16 -x x-", "a--b 2026-12-16 -x x-"}, // elsewhere it stays
	} {
		if got := normSearch(c.in); got != c.want {
			t.Errorf("normSearch(%q) = %q, want %q", c.in, got, c.want)
		}
		var b strings.Builder
		last := -1
		normSegments(c.in, func(at int, seg string) {
			if at <= last || at >= len(c.in) {
				t.Errorf("normSegments(%q): offset %d after %d", c.in, at, last)
			}
			last = at
			b.WriteString(seg)
		})
		if b.String() != c.want {
			t.Errorf("normSegments(%q) joined = %q, want %q", c.in, b.String(), c.want)
		}
	}
	if got := normTerms(" ＰＲ　Straße\tcafé "); !reflect.DeepEqual(got, []string{"pr", "strasse", "café"}) {
		t.Errorf("normTerms = %q", got)
	}
}

// fx builds a cache for find's tests.
type fx struct {
	t *testing.T
	s *store
	n int
}

func newFx(t *testing.T) *fx {
	s, err := tryOpen(filepath.Join(t.TempDir(), "cache.db"), testRemote)
	if err != nil {
		t.Fatal(err)
	}
	cache, cacheOn = s, true
	t.Cleanup(func() { s.db.Close(); cache, cacheOn = nil, false })
	return &fx{t: t, s: s}
}

func (f *fx) emit(key string, e *ev) {
	f.t.Helper()
	f.n++
	if e.id == "" {
		e.id = key + ":" + strconv.Itoa(f.n)
	}
	e.item, e.actor, e.origin = key, "test", "github"
	if err := f.s.tx(func(tx *sql.Tx) error {
		if err := insertEvent(tx, e); err != nil {
			return err
		}
		return newFoldCache(tx, f.s.remote).write(key)
	}); err != nil {
		f.t.Fatal(err)
	}
}

// item opens #n at day d (2026-10-dd) with labels.
func (f *fx) item(n int64, d int, title, body string, labels ...string) string {
	key := "k" + strconv.FormatInt(n, 10)
	ls := []interface{}{}
	for _, l := range labels {
		ls = append(ls, l)
	}
	f.emit(key, &ev{kind: "item.open", at: day(d), data: map[string]interface{}{
		"title": title, "body": body, "number": float64(n), "state": "open", "labels": ls}})
	return key
}

func (f *fx) close(key string, d int) {
	f.emit(key, &ev{kind: "item.close", at: day(d), data: map[string]interface{}{}})
}

// note adds comment id to key at day d.
func (f *fx) note(key string, id int64, d int, text string) {
	f.emit(key, &ev{id: "gh:comment:" + strconv.FormatInt(id, 10), kind: "note.add", at: day(d),
		data: map[string]interface{}{"text": text, "id": float64(id)}})
}

func (f *fx) context(path, text string) {
	f.t.Helper()
	title, typ, status, search := contextFields(text)
	if _, err := f.s.db.Exec(`insert or replace into context_entry(path, sha, title, type, status, text, search) values(?, 'x', ?, ?, ?, ?, ?)`,
		path, title, typ, status, text, search); err != nil {
		f.t.Fatal(err)
	}
}

func day(d int) string { return "2026-10-" + twoDigits(d) + "T00:00:00.000Z" }

func twoDigits(d int) string {
	if d < 10 {
		return "0" + strconv.Itoa(d)
	}
	return strconv.Itoa(d)
}

// refs runs a search and returns the result lines' refs in rank order, at
// most limit of them (0: all).
func (f *fx) refs(query string, o fOpts, scanOnly bool, limit int) []string {
	f.t.Helper()
	var ts []fTerm
	for _, w := range normTerms(query) {
		if scanOnly {
			ts = append(ts, fTerm{text: w})
		} else {
			ts = append(ts, termMatch(f.s.db, w))
		}
	}
	gs, err := search(f.s.db, ts, o, query, limit)
	if err != nil {
		f.t.Fatal(err)
	}
	out := []string{}
	for _, g := range gs {
		out = append(out, g.ref())
	}
	return out
}

// The index finds what a scan of the search column finds, for terms of every
// length, after edits and closes too: it is only a faster path to the same
// documents.
func TestIndexFindsWhatTheScanFinds(t *testing.T) {
	f := newFx(t)
	a := f.item(1, 1, "Release policy", "判断を記録する。PR の方針")
	b := f.item(2, 2, "ｶﾀｶﾅ notes", "nothing here")
	c := f.item(3, 3, "Straße names", "a \"quoted\" word")
	f.item(4, 4, "Export", "the to-do list")
	f.item(5, 5, "Build", "set up the build")
	f.item(6, 6, "Docs", "how to document it")
	f.note(a, 11, 4, "<!-- coord:note -->\n決定: 週次でリリース")
	f.note(b, 12, 5, "the 判 alone, and ab")
	f.note(c, 13, 6, "x")
	f.context("decisions/a.md", "---\ntype: decision\n---\n# 判断の基準\n\nStrasse rules\n")
	// Rewrite a note and a body: the index follows.
	f.emit(c, &ev{kind: "note.edit", at: day(7), data: map[string]interface{}{"note": "gh:comment:13", "text": "now 判断 here"}})
	f.emit(b, &ev{kind: "body.revise", at: day(8), data: map[string]interface{}{"body": "PR review"}})
	f.close(a, 9)
	for _, q := range []string{"判断", "判", "断を", "pr", "p", "release", "ＲＥＬＥＡＳＥ", "strasse", "STRASSE", "カタカナ",
		"\"quoted\"", "quot", "nothing", "週次", "判断 strasse", "zz", "ab", "coord", "todo", "to-do", "to do", "setup"} {
		got, want := f.refs(q, fOpts{}, false, 0), f.refs(q, fOpts{}, true, 0)
		sort.Strings(got)
		sort.Strings(want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: index %v, scan %v", q, got, want)
		}
	}
	// What the edits removed is gone from the index too.
	if got := f.refs("nothing", fOpts{}, false, 0); len(got) != 0 {
		t.Errorf("a revised body is still found: %v", got)
	}
	if got := f.refs("判断", fOpts{}, false, 0); !reflect.DeepEqual(sorted(got), []string{"#1", "#3", "decisions/a.md"}) {
		t.Errorf("判断 finds %v", got)
	}
}

// A word written whole, with a hyphen or as two words is one word to find
// (to-do, todo and to do; setup and set up), whichever way the query writes
// it. Written as two words, it is two whole words: not the start or the end
// of another word ("to document", "auto do", "not essential", "import
// antlr"); and a side of one letter is not a word ("a pple" is not apple).
// Two whole words are taken whatever they mean: into finds "log in to".
func TestAWordWrittenApart(t *testing.T) {
	f := newFx(t)
	f.item(1, 1, "Export", "the to-do list")
	f.item(2, 2, "App", "a todo app")
	f.item(3, 3, "Next", "what to do next, (to do)")
	f.item(4, 4, "Build", "set up the build")
	f.item(5, 5, "Fruit", "a pple")
	f.item(6, 6, "Mail", "send an e-mail")
	f.item(7, 7, "API", "how to document the API, then to download it; auto do")
	f.item(8, 8, "Essay", "this is not essential")
	f.item(9, 9, "Parser", "import antlr grammar")
	f.item(10, 10, "Site", "log in to the site")
	f.item(11, 11, "Record", "Keep the record in bunker-memory")
	for _, c := range []struct {
		q    string
		want []string
	}{
		{"todo", []string{"#1", "#2", "#3"}},
		{"to-do", []string{"#1", "#2", "#3"}},
		{"TODO", []string{"#1", "#2", "#3"}},
		{"setup", []string{"#4"}},
		{"set-up", []string{"#4"}},
		{"email", []string{"#6"}},
		{"apple", []string{}},
		{"notes", []string{}},
		{"important", []string{}},
		{"into", []string{"#10"}},
		// A hyphen at a query word's end or start, touching a letter, is
		// dropped as the text drops it: bunker- finds bunker-memory.
		{"bunker-", []string{"#11"}},
		{"-memory", []string{"#11"}},
	} {
		if got := f.refs(c.q, fOpts{}, false, 0); !reflect.DeepEqual(sorted(got), c.want) {
			t.Errorf("%q finds %v, want %v", c.q, got, c.want)
		}
	}
	// Two words in the query find the word written whole too (among the
	// other texts that hold either word, as any query's words do).
	got := strings.Join(f.refs("to do", fOpts{}, false, 0), " ")
	for _, r := range []string{"#1", "#2", "#3"} {
		if !strings.Contains(" "+got+" ", " "+r+" ") {
			t.Errorf("\"to do\" finds %v, not %s", got, r)
		}
	}
}

func sorted(a []string) []string { sort.Strings(a); return a }

// Ranking (store spec §8.1 item 5, as corrected on #508): the item titled as
// the query first; then relevance, so an old closed item that is about the
// words ranks above newer open ones that only mention them; a title match
// above a body match; a rare word above a common one; and only between equal
// scores, open on someone's turn, then waiting, then closed, newest first.
func TestFindRanking(t *testing.T) {
	f := newFx(t)
	// Documents that hold none of the words, so the words stay rare enough
	// for BM25 to weigh.
	for n := int64(20); n < 32; n++ {
		f.item(n, 1, "Filler "+strconv.FormatInt(n, 10), "unrelated text about other things")
	}
	f.item(1, 1, "Release notes", "we deploy sometimes")
	cl := f.item(2, 2, "Deploy policy", "deploy on fridays, deploy with care")
	f.close(cl, 3)
	f.item(3, 10, "Something", "deploy now", "🙋 needs decision")
	f.item(4, 20, "Twin", "deploy twin", "⏳ waiting")
	f.item(5, 5, "Twin", "deploy twin")
	f.item(6, 6, "Twin", "deploy twin")
	f.item(7, 4, "deploy", "the exact title")
	f.item(8, 7, "Other", "zebra")
	f.item(9, 8, "Quokka habits", "notes about it")
	f.item(10, 9, "Notes", "about quokka")
	got := f.refs("Deploy", fOpts{}, false, 0)
	at := map[string]int{}
	for i, r := range got {
		at[r] = i
	}
	if len(got) == 0 || got[0] != "#7" {
		t.Fatalf("the exact title is not first: %v", got)
	}
	for _, r := range []string{"#1", "#3", "#4", "#5", "#6"} {
		if at["#2"] > at[r] {
			t.Errorf("the closed item about deploys ranks below %s, which only mentions it: %v", r, got)
		}
	}
	if !(at["#6"]+1 == at["#5"] && at["#5"]+1 == at["#4"]) {
		t.Errorf("equal scores are not broken by class, then recency (#6, #5, #4): %v", got)
	}
	// The limit applies after ranking: the exact title survives limit 1.
	if got := f.refs("deploy", fOpts{}, false, 1); !reflect.DeepEqual(got, []string{"#7"}) {
		t.Errorf("limit 1: %v", got)
	}
	// More of the words first.
	if got := f.refs("deploy fridays", fOpts{}, false, 1); !reflect.DeepEqual(got, []string{"#2"}) {
		t.Errorf("deploy fridays: %v", got)
	}
	// A rare word outweighs a common one.
	got = f.refs("deploy zebra", fOpts{}, false, 0)
	if i := indexOf(got, "#8"); i < 0 || i > indexOf(got, "#1") || i > indexOf(got, "#3") {
		t.Errorf("the item with the rare word ranks below items with the common one: %v", got)
	}
	// A title match above a body match, though the body match is in a
	// shorter and newer item.
	if got := f.refs("quokka", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"#9", "#10"}) {
		t.Errorf("quokka: %v", got)
	}
	// The same, through the two-character path.
	f.item(11, 9, "Habits of qz", "nothing")
	f.item(12, 9, "Nothing", "qz")
	if got := f.refs("qz", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"#11", "#12"}) {
		t.Errorf("qz: %v", got)
	}
	// The exact title first, though another item holds the word far more.
	f.item(13, 3, "Rollout", "a long body that says nothing about it, only other words that go on and on for a while")
	f.item(14, 3, "Rollout plan rollout", "rollout rollout rollout")
	if got := f.refs("rollout", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"#13", "#14"}) {
		t.Errorf("rollout: %v", got)
	}
	// Filters apply before the limit.
	if got := f.refs("deploy", fOpts{state: "closed"}, false, 1); !reflect.DeepEqual(got, []string{"#2"}) {
		t.Errorf("--state closed: %v", got)
	}
	if got := f.refs("deploy", fOpts{turn: "waiting"}, false, 0); !reflect.DeepEqual(got, []string{"#4"}) {
		t.Errorf("--turn waiting: %v", got)
	}
	got = f.refs("deploy", fOpts{since: "2026-10-10"}, false, 0)
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"#3", "#4"}) {
		t.Errorf("--since: %v", got)
	}
}

func indexOf(a []string, s string) int {
	for i, x := range a {
		if x == s {
			return i
		}
	}
	return len(a)
}

// A context entry ranks among the items by its own score, and a note's
// words find its item; --kind narrows to either.
func TestFindNotesAndContext(t *testing.T) {
	f := newFx(t)
	for n := int64(20); n < 30; n++ {
		f.item(n, 1, "Filler "+strconv.FormatInt(n, 10), "unrelated text about other things")
	}
	k := f.item(1, 1, "Old item", "nothing")
	f.note(k, 11, 2, "<!-- coord:note -->\nDecided-by: human\n\nWe deploy on Fridays.")
	f.item(2, 3, "Newer", "a long body that mentions deploy once among many other words here")
	f.context("decisions/deploy.md", "---\ntype: decision\nverified: 2026-10-05\n---\n# Deploys\n\nHow we deploy.\n")
	if got := f.refs("deploy", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"decisions/deploy.md", "#1", "#2"}) {
		t.Errorf("deploy: %v", got)
	}
	if got := f.refs("deploy", fOpts{kind: "note"}, false, 0); !reflect.DeepEqual(got, []string{"#1"}) {
		t.Errorf("--kind note: %v", got)
	}
	if got := f.refs("deploy", fOpts{kind: "context"}, false, 0); !reflect.DeepEqual(got, []string{"decisions/deploy.md"}) {
		t.Errorf("--kind context: %v", got)
	}
	if got := f.refs("deploy", fOpts{until: "2026-10-04"}, false, 0); !reflect.DeepEqual(got, []string{"#1", "#2"}) {
		t.Errorf("--until before the entry's verified date: %v", got)
	}
}

// Any term matches; a document holding more of them ranks first, and the line
// shows the document holding the most.
// A term scores the same through each of find's three paths: FTS5's bm25()
// for a phrase, the counts of the fts5vocab instance table for a 1- or
// 2-character term, and the scan's own counts. A 3-character term can take
// all three (its only trigram is itself), so the "same basis" is checked on
// one term, with matches in titles and bodies of several lengths.
func TestFindScoresOnOneBasis(t *testing.T) {
	f := newFx(t)
	for n := int64(20); n < 32; n++ {
		f.item(n, 1, "Filler "+strconv.FormatInt(n, 10), "unrelated text about other things")
	}
	f.item(1, 2, "Zeb", "nothing else")
	f.item(2, 3, "About it", "zeb once in a body of middling length")
	f.item(3, 4, "Zeb and zeb", "zeb zeb in a much longer body that goes on with many more words than the others do")
	f.item(4, 5, "Short", "zeb")
	scores := func(ft fTerm) map[string]float64 {
		gs, err := search(f.s.db, []fTerm{ft}, fOpts{}, "zeb x", 0)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]float64{}
		for _, g := range gs {
			m[g.ref()] = g.score
		}
		return m
	}
	phrase := termMatch(f.s.db, "zeb")
	if phrase.short || phrase.flat || phrase.none {
		t.Fatalf("zeb is not a plain phrase term: %+v", phrase)
	}
	want := scores(phrase)
	if len(want) != 4 {
		t.Fatalf("the phrase path finds %v", want)
	}
	vocab := phrase
	vocab.short = true
	for name, got := range map[string]map[string]float64{"fts5vocab": scores(vocab), "scan": scores(fTerm{text: "zeb"})} {
		for r, w := range want {
			if g, ok := got[r]; !ok || math.Abs(g-w) > 1e-9*w {
				t.Errorf("%s: %s scores %v, bm25() %v", name, r, g, w)
			}
		}
	}
}

// --kind mission|task|other and --label keep only the items they name; the
// rest of the ranking binds its parameters around theirs.
func TestFindKindAndLabel(t *testing.T) {
	f := newFx(t)
	for n := int64(20); n < 26; n++ {
		f.item(n, 1, "Filler "+strconv.FormatInt(n, 10), "unrelated text")
	}
	f.item(1, 2, "Alpha plan", "the mission", "🎯 mission")
	k := f.item(2, 3, "Alpha step", "a task under it")
	f.emit(k, &ev{kind: "item.edit", at: day(3), data: map[string]interface{}{"parent": float64(1)}})
	f.item(3, 4, "Alpha aside", "neither", "bug")
	for _, c := range []struct {
		o    fOpts
		want []string
	}{
		{fOpts{kind: "mission"}, []string{"#1"}},
		{fOpts{kind: "task"}, []string{"#2"}},
		{fOpts{kind: "other"}, []string{"#3"}},
		{fOpts{labels: []string{"mission"}}, []string{"#1"}},
		{fOpts{labels: []string{"bug"}}, []string{"#3"}},
	} {
		if got := f.refs("alpha", c.o, false, 0); !reflect.DeepEqual(got, c.want) {
			t.Errorf("alpha %+v: %v, want %v", c.o, got, c.want)
		}
	}
}

func TestFindMatchesAnyTerm(t *testing.T) {
	f := newFx(t)
	for n := int64(20); n < 30; n++ {
		f.item(n, 1, "Filler "+strconv.FormatInt(n, 10), "unrelated text about other things")
	}
	a := f.item(1, 1, "Alpha", "apple banana")
	f.item(2, 2, "Beta", "apple")
	f.note(a, 11, 3, "cherry apple banana")
	if got := f.refs("apple banana", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"#1", "#2"}) {
		t.Errorf("apple banana: %v", got)
	}
	if got := f.refs("banana durian", fOpts{}, false, 0); !reflect.DeepEqual(got, []string{"#1"}) {
		t.Errorf("banana durian: %v", got)
	}
	if got := f.refs("durian", fOpts{}, false, 0); len(got) != 0 {
		t.Errorf("a word nowhere: %v", got)
	}
	g := &fGroup{key: a, itemHit: true, notes: 1, title: "Alpha"}
	d := bestDoc(f.s.db, g, []string{"cherry", "banana"}, fOpts{})
	if d.note != "11" || d.held != 2 {
		t.Errorf("the note holding both terms is not shown: %+v", d)
	}
	d = bestDoc(f.s.db, g, []string{"alpha"}, fOpts{})
	if d.note != "" {
		t.Errorf("a title match lost to a note without the term: %+v", d)
	}
}

// Of two notes written at one time, find shows the one a rebuild shows (the
// lower comment id), whichever was folded first.
func TestFindNotesAtOneTime(t *testing.T) {
	f := newFx(t)
	k := f.item(1, 1, "Alpha", "nothing")
	f.note(k, 2000, 3, "gamma later comment")
	f.note(k, 1999, 3, "gamma earlier comment")
	g := &fGroup{key: k, notes: 2, title: "Alpha"}
	if d := bestDoc(f.s.db, g, []string{"gamma"}, fOpts{}); d.note != "1999" {
		t.Errorf("folded one by one, find shows note %q", d.note)
	}
	if err := f.s.tx(func(tx *sql.Tx) error { return rebuildDerived(tx, f.s.remote) }); err != nil {
		t.Fatal(err)
	}
	if d := bestDoc(f.s.db, g, []string{"gamma"}, fOpts{}); d.note != "1999" {
		t.Errorf("rebuilt, find shows note %q", d.note)
	}
}

// A 0.10 cache is rebuilt on open with no network: items and notes refold,
// context entries stay and are found.
func TestDerivedRebuildIndexesEverything(t *testing.T) {
	db := filepath.Join(t.TempDir(), "cache.db")
	s, err := tryOpen(db, testRemote)
	if err != nil {
		t.Fatal(err)
	}
	f := &fx{t: t, s: s}
	cache, cacheOn = s, true
	defer func() { cache, cacheOn = nil, false }()
	k := f.item(1, 1, "Ｗｉｄｅ title", "body")
	f.note(k, 11, 2, "Straße")
	f.context("lessons/x.md", "# Ｘ entry\n")
	// What 0.10 left: lower-cased search columns, no index, derived 1.
	s.db.Exec(`update item set search = lower(title)`)
	s.db.Exec(`update note set search = lower(` + noteText("note") + `)`)
	s.db.Exec(`update context_entry set search = lower(text)`)
	s.db.Exec(searchDropSQL)
	metaSet(s.db, "derived_version", "1")
	s.db.Close()
	if s, err = tryOpen(db, testRemote); err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	f.s, cache = s, s
	for q, want := range map[string][]string{"wide": {"#1"}, "strasse": {"#1"}, "x entry": {"lessons/x.md"}} {
		if got := f.refs(q, fOpts{}, false, 0); !reflect.DeepEqual(got, want) {
			t.Errorf("%q after the rebuild: %v, want %v", q, got, want)
		}
	}
}

// A word in half the documents or more is counted only where a rarer word
// is when the rarer word fills the limit; the lines are then those of the
// full search, with their notes and dates counted over all their documents.
func TestFindCommonWordFirstPass(t *testing.T) {
	f := newFx(t)
	for n := int64(1); n <= 16; n++ {
		body := "common words here"
		if n%3 == 0 {
			body += " rare"
		}
		if n%5 == 0 {
			body += " rare rare"
		}
		k := f.item(n, int(n), "Item "+strconv.FormatInt(n, 10), body)
		// A newer note with the common word only.
		f.note(k, 100+n, 30, "common again")
	}
	f.item(17, 2, "Nothing", "unrelated")
	ts := func(q string) []fTerm {
		var out []fTerm
		for _, w := range normTerms(q) {
			out = append(out, termMatch(f.s.db, w))
		}
		return out
	}
	q := "common rare"
	if tt := ts(q); !tt[0].flat || tt[1].flat {
		t.Fatalf("the fixture does not make one word common and one rare: %+v", tt)
	}
	full, err := search(f.s.db, ts(q), fOpts{}, q, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{1, 3, 5, 10} {
		got, err := search(f.s.db, ts(q), fOpts{}, q, limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != limit {
			t.Fatalf("limit %d: %d lines", limit, len(got))
		}
		for i, g := range got {
			w := full[i]
			if g.ref() != w.ref() || g.notes != w.notes || g.itemHit != w.itemHit || g.at != w.at {
				t.Errorf("limit %d line %d: %s notes %d hit %v at %s; the full search has %s notes %d hit %v at %s",
					limit, i, g.ref(), g.notes, g.itemHit, g.at, w.ref(), w.notes, w.itemHit, w.at)
			}
		}
	}
}

// A search no line answers whole lists the newest decisions by heading,
// since a decision is often worded otherwise than the search; plain notes
// stay out, one not yet sent is pending, and the list stops at find's
// default page.
func TestOtherDecisionsAfterAMiss(t *testing.T) {
	f := newFx(t)
	a := f.item(1, 1, "Shop conventions", "Conventions the shop follows.")
	f.note(a, 11, 2, "Actor: codex@pc\nDecided-by: the human\n\n## Decision: money\n\nAmounts are integer cents.")
	f.note(a, 12, 3, "Actor: codex@pc\n\n## Progress\n\nPrice field started.")
	if got, want := otherDecisions(f.s.db), "decisions on record, which may be worded otherwise (coord show '#N' lists an item's):\n  #1  Decision: money\n"; got != want {
		t.Errorf("one decision:\n%q\nwant\n%q", got, want)
	}
	f.s.db.Exec(`insert into outbox(event) values('gh:comment:11')`)
	if got := otherDecisions(f.s.db); !strings.HasSuffix(got, "\n  #1  Decision: money (pending)\n") {
		t.Errorf("a decision not yet sent:\n%s", got)
	}
	f.s.db.Exec(`delete from outbox`)
	b := f.item(2, 1, "Later work", "More.")
	for d := 4; d < 15; d++ {
		f.note(b, int64(100+d), d, "Actor: codex@pc\nDecided-by: the human\n\n## Decision: topic "+strconv.Itoa(d)+"\n\nText.")
	}
	got := strings.Split(strings.TrimSuffix(otherDecisions(f.s.db), "\n"), "\n")
	if len(got) != 11 || !strings.HasPrefix(got[0], "the newest 10 decisions on record") || got[1] != "  #2  Decision: topic 14" || got[10] != "  #2  Decision: topic 5" {
		t.Errorf("eleven decisions after the first:\n%s", strings.Join(got, "\n"))
	}
}

// A time a reader reads is in this computer's zone, to the minute, with
// its age: a claim a minute old, dated the 15th in UTC, is not yesterday's
// on the 16th in Tokyo.
func TestMinute(t *testing.T) {
	loc, clk := time.Local, clock
	defer func() { time.Local, clock = loc, clk }()
	time.Local = time.FixedZone("JST", 9*3600)
	clock = func() time.Time { return time.Date(2026, 12, 16, 0, 5, 0, 0, time.UTC) }
	for _, c := range []struct{ at, want string }{
		{"2026-12-15T23:59:30Z", "2026-12-16 08:59 +09:00, 5 min ago"},
		{"2026-12-16T00:04:30Z", "2026-12-16 09:04 +09:00, under 1 min ago"},
		{"2026-12-15T21:05:00Z", "2026-12-16 06:05 +09:00, 3 h ago"},
		{"2026-12-14T00:05:00Z", "2026-12-14 09:05 +09:00, 2 days ago"},
		{"2026-12-16T00:10:00Z", "2026-12-16 09:10 +09:00, ahead of this computer's clock"},
		{"", "unknown"},
	} {
		if got := minute(c.at); got != c.want {
			t.Errorf("minute(%q) = %q, want %q", c.at, got, c.want)
		}
	}
}

// --since and --until name dates as show prints them, in this computer's
// zone: a note GitHub dates 2026-10-05T04:39Z is shown as 2026-10-04 20:39
// eight hours west of UTC, so --until 2026-10-04 keeps it there; nine
// hours east, a note dated 2026-10-04T20:00Z is the 5th's. A context
// entry's date is a date already.
func TestFindDatesAreLocal(t *testing.T) {
	loc := time.Local
	defer func() { time.Local = loc }()
	f := newFx(t)
	a := f.item(1, 1, "Birds", "nothing")
	b := f.item(2, 1, "Mammals", "nothing")
	f.emit(a, &ev{id: "gh:comment:11", kind: "note.add", at: "2026-10-05T04:39:00.000Z", data: map[string]interface{}{"text": "zebrafinch west", "id": float64(11)}})
	f.emit(b, &ev{id: "gh:comment:12", kind: "note.add", at: "2026-10-04T20:00:00Z", data: map[string]interface{}{"text": "zebrafinch east", "id": float64(12)}})
	for _, c := range []struct {
		zone         *time.Location
		since, until string
		want         []string
	}{
		{time.FixedZone("W", -8*3600), "", "2026-10-04", []string{"#1", "#2"}},
		{time.FixedZone("W", -8*3600), "2026-10-05", "", []string{}},
		{time.FixedZone("E", 9*3600), "2026-10-05", "", []string{"#1", "#2"}},
		{time.FixedZone("E", 9*3600), "", "2026-10-04", []string{}},
		{time.UTC, "2026-10-05", "2026-10-05", []string{"#1"}},
	} {
		time.Local = c.zone
		o := fOpts{since: c.since, until: c.until}
		if got := f.refs("zebrafinch", o, false, 0); !reflect.DeepEqual(sorted(got), c.want) {
			t.Errorf("%s since %q until %q finds %v, want %v", c.zone, c.since, c.until, got, c.want)
		}
	}
	time.Local = time.FixedZone("W", -8*3600)
	for _, c := range []struct {
		at   string
		want bool
	}{
		{"2026-10-05T04:39:00.000Z", true}, // the 4th, 20:39, here
		{"2026-10-05T08:00:00Z", false},    // the 5th, 00:00, here
		{"2026-10-05T08:00:00.000Z", false},
		{"2026-10-04T07:59:59Z", false}, // the 3rd, 23:59, here
		{"2026-10-04", true},            // an entry's date
		{"2026-10-05", false},
		{"", false},
	} {
		if got := (fOpts{since: "2026-10-04", until: "2026-10-04"}).within(c.at); got != c.want {
			t.Errorf("within(%q) = %v, want %v", c.at, got, c.want)
		}
	}
}
