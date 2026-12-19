package main

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	sqlite "modernc.org/sqlite"
)

// find answers "what did we decide about …" from the cache (store spec §8):
// items (title and body), notes, the page and its entries are the documents;
// a document matches when its normalized text holds any term of the query.
// Results are one line per item or context entry, ranked by relevance (BM25,
// a title above a body), with turn class and recency breaking ties.

const (
	findLimit    = 10
	findMaxLimit = 50
	snippetRunes = 160
	// A term of one or two characters is looked up through the trigrams it
	// starts; past this many it is matched by a scan instead.
	maxExpand = 300
)

var untilOpt string

// term_count(text, term) is countTerm in SQL: how many times a normalized
// text holds a query term, a form of two words only between word boundaries.
func init() {
	str := func(v driver.Value) string {
		switch x := v.(type) {
		case string:
			return x
		case []byte:
			return string(x)
		}
		return ""
	}
	sqlite.MustRegisterDeterministicScalarFunction("term_count", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		return int64(countTerm(str(args[0]), str(args[1]))), nil
	})
}

var jumpRx = regexp.MustCompile(`^#?([1-9][0-9]*)$`)

// fTerm is one term of a query and how find scores it. fts is an FTS5
// query for the documents holding it: the phrase of a term of three
// characters or more (with forms, the phrases of its forms), or the
// trigrams a shorter one starts, joined by OR; short says a shorter term is
// counted through those trigrams; flat says the term is in half the
// documents or more, where BM25's IDF is not positive and FTS5 scores it at
// a floor; none says no document holds it; forms says a document holds one
// of its forms of two words (termForms), so search counts each candidate's
// matches itself, since the index cannot see word boundaries. With no fts
// the term is matched by a scan of the text.
type fTerm struct {
	text                     string
	fts                      string
	short, flat, none, forms bool
}

// ftsString quotes s as an FTS5 string.
func ftsString(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// termMatch decides how the index finds t. Three characters or more: the
// phrase of its trigrams, or, when a document holds one of its forms of two
// words, the phrases of all its forms, counted by search (forms). One or two: the trigrams it starts (the index pads
// each column, so each of its characters starts one), when there are few
// enough; else a scan. It counts the documents holding an indexed term, so a
// term in half of them or more is scored at the floor without counting it.
func termMatch(q querier, t string) fTerm {
	ft := fTerm{text: t}
	if utf8.RuneCountInString(t) >= 3 {
		ft.fts = ftsString(t)
		// A form of two words the index finds may sit inside other words
		// ("to document"), which the index cannot tell: when a document
		// holds one, search counts each document's matches itself.
		var sp []string
		for _, f := range termForms(t)[1:] {
			sp = append(sp, ftsString(f))
		}
		var c int
		if len(sp) > 0 && q.QueryRow(`select count(*) from search_fts where search_fts match ?`, strings.Join(sp, " OR ")).Scan(&c) == nil && c > 0 {
			ft.fts, ft.forms = ft.fts+" OR "+strings.Join(sp, " OR "), true
			return ft
		}
	} else {
		rows, err := q.Query(`select term from search_vocab where term >= ? and term <= ? limit ?`,
			t, t+"\U0010FFFF\U0010FFFF", maxExpand+1)
		if err != nil {
			return ft
		}
		var tg []string
		for rows.Next() {
			var s string
			if rows.Scan(&s) == nil {
				tg = append(tg, ftsString(s))
			}
		}
		rows.Close()
		switch {
		case len(tg) == 0:
			ft.none = true
			return ft
		case len(tg) > maxExpand:
			return ft
		}
		ft.fts, ft.short = strings.Join(tg, " OR "), true
	}
	var df, n int
	if q.QueryRow(`select (select count(*) from search_fts where search_fts match ?), (select count(*) from search_doc)`, ft.fts).Scan(&df, &n) == nil {
		ft.none, ft.flat = df == 0, 2*df >= n
	}
	return ft
}

// fOpts are find's filters.
type fOpts struct {
	state, turn, kind, since, until string
	labels                          []string
}

// localDayStart is the UTC time, as GitHub writes one, at which the local
// day days after the date ymd starts: --since and --until name dates as
// show prints them, in this computer's zone, so --until 2026-12-15 keeps a
// note show dates 2026-12-15 20:39 -08:00, which GitHub dates the 16th.
// The milliseconds keep the comparison as text right against a time with
// or without them.
func localDayStart(ymd string, days int) string {
	t, err := time.ParseInLocation("2006-01-02", ymd, time.Local)
	if err != nil {
		return ymd
	}
	return t.AddDate(0, 0, days).UTC().Format("2006-01-02T15:04:05.000Z")
}

// within says whether a document's time at lies within o's dates: a time
// from its local day on, a context entry's date (YYYY-MM-DD) as written.
func (o fOpts) within(at string) bool {
	if len(at) == 10 {
		return (o.since == "" || at >= o.since) && (o.until == "" || at <= o.until)
	}
	return (o.since == "" || at >= localDayStart(o.since, 0)) && (o.until == "" || at != "" && at < localDayStart(o.until, 1))
}

// fGroup is one result line: an item with its matching documents, or a
// context entry.
type fGroup struct {
	ctx                bool
	key, path          string
	number             sql.NullInt64
	state, title, kind string
	open, pending      bool
	itemHit            bool
	notes              int
	class              int
	at                 string
	exact              bool
	score              float64
	status, text       string
}

// collapse is s with every run of white space one space, trimmed.
func collapse(s string) string { return strings.Join(strings.FieldsFunc(s, unicode.IsSpace), " ") }

// Relevance (store spec §8.1 item 5, as the lead corrected it on #508): a
// document's score is BM25 over the query's terms, any of them matching,
// with FTS5's own parameters and a title weight fixed before the gold set
// was run. Terms of three characters or more are scored by FTS5's bm25();
// shorter ones by the same formula, from their counts in search_inst (or in
// the text, for a term too common to look up that way), so the two add up.
const (
	titleWeight = 3.0 // a title match counts as three body matches
	bm25K1      = 1.2 // FTS5's k1
	bm25B       = 0.75
)

// search scores every document holding any term, ranks the result lines,
// and returns at most limit of them (0: all). An item's line ranks by its
// best document: the item titled as the query first, then by score; turn
// class (open on someone's turn, waiting, closed) and recency break ties
// only. Context entries rank among the items
// by their own score. All of it runs in SQL, so a common term's thousands of
// matching documents never leave it.
func search(q querier, terms []fTerm, o fOpts, query string, limit int) ([]*fGroup, error) {
	// A term in half the documents or more scores 1e-6 in each of them, so
	// a line holding only such terms scores at most flat*1e-6. When a rarer
	// term fills the limit with lines above that, the first pass, which
	// counts the common terms only where a rarer one is, is the answer, and
	// the full pass, which reads every document holding a common term, is
	// not needed.
	flat, rare, scan := 0, false, false
	for _, t := range terms {
		switch {
		case t.none:
		case t.flat:
			flat++
		case t.fts == "":
			scan = true
		default:
			rare = true
		}
	}
	if limit > 0 && flat > 0 && rare && !scan {
		gs, err := searchPass(q, terms, o, query, limit, true)
		if err == nil && len(gs) == limit && gs[limit-1].score > float64(flat)*1e-6*(1+1e-9) {
			return exactLines(q, gs, terms, o), nil
		}
	}
	return searchPass(q, terms, o, query, limit, false)
}

// exactLines recomputes, over all of each item's documents, what the first
// pass counted only where a rarer term is (whether the item's own text
// matches, its matching notes, its newest matching document), and sorts the
// lines again by the same keys.
func exactLines(q querier, gs []*fGroup, terms []fTerm, o fOpts) []*fGroup {
	var ts []string
	for _, t := range terms {
		ts = append(ts, t.text)
	}
	in := o.within
	for _, g := range gs {
		if g.ctx {
			continue
		}
		var se, up string
		q.QueryRow(`select search, updated_at from item where id = ?`, g.key).Scan(&se, &up)
		g.itemHit = o.kind != "note" && countTerms(se, ts) > 0 && in(up)
		g.notes, g.at = 0, ""
		if g.itemHit {
			g.at = up
		}
		rows, err := q.Query(`select at, search from note where item = ?`, g.key)
		if err != nil {
			continue
		}
		for rows.Next() {
			var at, ns string
			if rows.Scan(&at, &ns) == nil && countTerms(ns, ts) > 0 && in(at) {
				g.notes++
				g.at = max(g.at, at)
			}
		}
		rows.Close()
	}
	sort.SliceStable(gs, func(i, j int) bool {
		a, b := gs[i], gs[j]
		switch {
		case a.exact != b.exact:
			return a.exact
		case a.score != b.score:
			return a.score > b.score
		case a.class != b.class:
			return a.class < b.class
		case a.at != b.at:
			return a.at > b.at
		case a.number.Int64 != b.number.Int64:
			return a.number.Int64 > b.number.Int64
		}
		return a.key < b.key
	})
	return gs
}

// searchPass is one pass of search; prune counts the common terms only in
// documents holding a rarer one.
func searchPass(q querier, terms []fTerm, o fOpts, query string, limit int, prune bool) ([]*fGroup, error) {
	var ctes, parts, long, rare []string
	var a []interface{}
	stats := false
	for _, t := range terms {
		switch {
		case t.none:
		case t.forms:
			stats = true
			rare = append(rare, "("+t.fts+")")
		case t.fts != "" && !t.short && !t.flat:
			long = append(long, t.fts)
			rare = append(rare, "("+t.fts+")")
		case t.fts == "" || t.short && !t.flat:
			stats = true
			rare = append(rare, "("+t.fts+")")
		}
	}
	tw := strconv.FormatFloat(titleWeight, 'f', -1, 64)
	if stats {
		ctes = append(ctes, `st(n, avgdl) as materialized (select count(*), total(len) / max(count(*), 1) from search_doc)`)
	}
	if len(long) > 0 {
		ctes = append(ctes, `L(rid, s) as (select rowid, -bm25(search_fts, `+tw+`, 1.0) from search_fts where search_fts match ?)`)
		a = append(a, strings.Join(long, " OR "))
		parts = append(parts, `select rid, s from L`)
	}
	// idf and tf are BM25's two factors, as FTS5 computes them, for a term
	// held by df of n documents f times (title weighted) in a document of
	// length len.
	idf := func(df, n string) string { return `max(ln((` + n + ` - ` + df + ` + 0.5) / (` + df + ` + 0.5)), 1e-6)` }
	tf := func(f, l string) string {
		return fmt.Sprintf(`%s * %g / (%s + %g * (%g + %g * %s / st.avgdl))`, f, bm25K1+1, f, bm25K1, 1-bm25B, bm25B, l)
	}
	// docCount is a document's count of a term, a title's weighted, from
	// cnt, the count in one text; t.rid names the document.
	docCount := func(cnt func(x string) string) string {
		ti := func(x string) string { return `substr(` + x + `, 1, instr(` + x + `, char(10)) - 1)` }
		bo := func(x string) string { return `substr(` + x + `, instr(` + x + `, char(10)) + 1)` }
		return `case t.rid & 3 when 0 then (select ` + tw + ` * ` + cnt(ti("x.search")) + ` + ` + cnt(bo("x.search")) + ` from item x where x.rowid = t.rid >> 2)
				when 1 then (select ` + cnt("x.search") + ` from note x where x.rowid = t.rid >> 2)
				else (select ` + tw + ` * ` + cnt(ti("x.search")) + ` + ` + cnt(bo("x.search")) + ` from context_entry x where x.rowid = t.rid >> 2) end`
	}
	for k, t := range terms {
		if t.none || t.fts != "" && !t.short && !t.flat && !t.forms {
			continue
		}
		T, S := "T"+strconv.Itoa(k), "S"+strconv.Itoa(k)
		switch {
		case t.forms || t.fts == "" && len(termForms(t.text)) > 1:
			// A term with a form of two words: the documents the index
			// finds holding any form (or, with no index, every document)
			// are counted by term_count, which takes a two-word form only
			// between word boundaries, and kept where it holds the term.
			f := docCount(func(x string) string {
				a = append(a, t.text)
				return `term_count(` + x + `, ?)`
			})
			cands := `select i.rowid*4 as rid from item i where i.kind != 'pr'
				union all select n.rowid*4+1 from note n union all select c.rowid*4+2 from context_entry c`
			if t.fts != "" {
				cands = `select rowid as rid from search_fts where search_fts match ?`
				a = append(a, t.fts)
			}
			ctes = append(ctes, T+`(rid, f) as materialized (select t.rid, `+f+` from (`+cands+`) t)`)
			F := "F" + strconv.Itoa(k)
			ctes = append(ctes, F+`(rid, f, df, len) as materialized (select t.rid, t.f, c.df, d.len
				from `+T+` t join search_doc d on d.rid = t.rid, (select count(*) as df from `+T+` where f > 0) c where t.f > 0)`)
			ctes = append(ctes, S+`(rid, s) as (select rid, case when 2 * df >= st.n then 1e-6 else `+idf("df", "st.n")+` * `+tf("f", "len")+` end from `+F+`, st)`)
		case t.flat:
			// A term in half the documents or more: FTS5 gives it the floor
			// IDF, 1e-6, so its count adds nothing that ranks.
			ctes = append(ctes, S+`(rid, s) as (select rowid, 1e-6 from search_fts where search_fts match ?)`)
			if prune {
				a = append(a, "("+strings.Join(rare, " OR ")+") AND ("+t.fts+")")
			} else {
				a = append(a, t.fts)
			}
		case t.short:
			ctes = append(ctes, T+`(rid, f) as materialized (select doc, total(case when col = 'ti' then `+tw+` else 1.0 end)
				from search_inst where term >= ? and term <= ? group by doc)`)
			a = append(a, t.text, t.text+"\U0010FFFF\U0010FFFF")
			ctes = append(ctes, S+`(rid, s) as (select t.rid, `+idf("c.df", "st.n")+` * `+tf("t.f", "d.len")+`
				from `+T+` t join search_doc d on d.rid = t.rid, st, (select count(*) as df from `+T+`) c)`)
		default:
			// A scan: the documents holding the term, then its count in each
			// only when it is in fewer than half of them.
			ctes = append(ctes, T+`(rid) as materialized (select i.rowid*4 from item i where i.kind != 'pr' and instr(i.search, ?) > 0
				union all select n.rowid*4+1 from note n where instr(n.search, ?) > 0
				union all select c.rowid*4+2 from context_entry c where instr(c.search, ?) > 0)`)
			a = append(a, t.text, t.text, t.text)
			tl := strconv.Itoa(utf8.RuneCountInString(t.text))
			f := docCount(func(x string) string {
				a = append(a, t.text)
				return `(length(` + x + `) - length(replace(` + x + `, ?, ''))) / ` + tl + `.0`
			})
			F := "F" + strconv.Itoa(k)
			ctes = append(ctes, F+`(rid, f, df, len) as materialized (select t.rid, case when 2 * c.df >= st.n then 0 else `+f+` end, c.df, d.len
				from `+T+` t join search_doc d on d.rid = t.rid, st, (select count(*) as df from `+T+`) c)`)
			ctes = append(ctes, S+`(rid, s) as (select rid, case when 2 * df >= st.n then 1e-6 else `+idf("df", "st.n")+` * `+tf("f", "len")+` end from `+F+`, st)`)
		}
		parts = append(parts, `select rid, s from `+S)
	}
	if len(parts) == 0 {
		return nil, nil
	}
	if len(parts) == 1 {
		ctes = append(ctes, `ds(rid, s) as (`+parts[0]+`)`)
	} else {
		ctes = append(ctes, `ds(rid, s) as (select rid, sum(s) from (`+strings.Join(parts, ` union all `)+`) group by rid)`)
	}
	// dd: the scored documents within the dates.
	w := ""
	if o.since != "" {
		w += ` and (case when length(d.at) = 10 then d.at >= ? else d.at >= ? end)`
		a = append(a, o.since, localDayStart(o.since, 0))
	}
	if o.until != "" {
		w += ` and d.at != '' and (case when length(d.at) = 10 then d.at <= ? else d.at < ? end)`
		a = append(a, o.until, localDayStart(o.until, 1))
	}
	ctes = append(ctes, `dd as materialized (select d.rid, d.item, d.at, ds.s from ds join search_doc d on d.rid = ds.rid where 1`+w+`)`)
	var sel []string
	cols := `ctx, key, number, st, open, title, pending, kind, hit, nn, exact, cls, at, s, text`
	if o.kind != "context" {
		t := `(rid & 3) in (0, 1)`
		if o.kind == "note" {
			t = `(rid & 3) = 1`
		}
		ctes = append(ctes, `g as (select item, max(s) as s, max((rid & 3) = 0) as hit, sum((rid & 3) = 1) as nn,
			max(case when (rid & 3) = 1 then at end) as nat
			from dd where `+t+` group by item)`)
		// Item filters, on i.
		w := ""
		switch o.state {
		case "open":
			w += " and i.open = 1"
		case "closed":
			w += " and i.open = 0"
		}
		switch o.turn {
		case "human":
			w += " and i.open = 1 and i.state in ('needs-decision', 'needs-action')"
		case "waiting":
			w += " and i.open = 1 and i.state = 'waiting'"
		case "agent":
			w += " and i.open = 1 and i.state is null"
		}
		// The exact-title parameters come first: r's SQL holds them before
		// the filters' in w.
		nq := strings.Join(normTerms(query), " ")
		a = append(a, 3*utf8.RuneCountInString(nq)+8, nq+"\n", nq+"\n")
		switch o.kind {
		case "mission", "task", "other":
			w += " and i.kind = ?"
			a = append(a, o.kind)
		}
		for _, l := range o.labels {
			w += ` and exists(select 1 from json_each(i.labels) j where j.value = ? or lower(trim(j.value, ' ')) like '%' || lower(?))`
			a = append(a, l, l)
		}
		// The class breaks ties: open on someone's turn 1, waiting 2,
		// closed 3; then the item's newest matching document. An item titled as the query (its
		// search column starts with the query and a line break) ranks
		// first.
		ctes = append(ctes, `r as (select i.id, i.number, coalesce(i.state, '') as st, i.open, i.title, i.pending, i.updated_at, i.kind,
			g.hit, coalesce(g.nn, 0) as nn, g.nat, g.s,
			case when not i.open then 3 when i.state = 'waiting' then 2 else 1 end as c,
			case when g.hit and length(i.title) <= ? then substr(i.search, 1, length(?)) = ? else 0 end as exact
			from g join item i on i.id = g.item where i.kind != 'pr'`+w+`)`)
		sel = append(sel, `select 0 as ctx, id as key, number, st, open, title, pending, kind, hit, nn, exact,
			c as cls, max(coalesce(case when hit then updated_at end, ''), coalesce(nat, '')) as at,
			s, '' as text from r`)
	}
	if (o.kind == "" || o.kind == "context") && o.turn == "" && len(o.labels) == 0 {
		// A context entry: superseded counts as closed; dated by its last
		// verification.
		w := ""
		switch o.state {
		case "open":
			w = " and coalesce(c.status, '') != 'superseded'"
		case "closed":
			w = " and c.status = 'superseded'"
		}
		sel = append(sel, `select 1 as ctx, c.path as key, null as number, coalesce(c.status, '') as st, coalesce(c.status, '') != 'superseded' as open,
			coalesce(c.title, '') as title, 0 as pending, 'context' as kind, 1 as hit, 0 as nn, 0 as exact,
			case when c.status = 'superseded' then 3 else 1 end as cls, dd.at as at, dd.s as s, c.text as text
			from dd join context_entry c on c.rowid = (dd.rid >> 2) where (dd.rid & 3) = 2`+w)
	}
	if len(sel) == 0 {
		return nil, nil
	}
	stmt := `with ` + strings.Join(ctes, ",\n") + "\nselect " + cols + ` from (` + strings.Join(sel, "\nunion all\n") +
		`) order by exact desc, s desc, cls, at desc, number desc, key`
	if limit > 0 {
		stmt += ` limit ` + strconv.Itoa(limit)
	}
	rows, err := q.Query(stmt, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*fGroup
	for rows.Next() {
		g := &fGroup{}
		var ctx, open, pending, hit, exact int
		if err := rows.Scan(&ctx, &g.key, &g.number, &g.state, &open, &g.title, &pending, &g.kind, &hit, &g.notes, &exact,
			&g.class, &g.at, &g.score, &g.text); err != nil {
			return nil, err
		}
		g.ctx, g.open, g.pending, g.itemHit, g.exact = ctx == 1, open == 1, pending == 1, hit == 1, exact == 1
		if g.ctx {
			g.path, g.status = g.key, g.state
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// fDoc is the document a result line shows.
type fDoc struct {
	note, display string // note: the note's id ("" for the item itself)
	pending       bool
	more          int // other notes on the item that match as well as it does
	held          int // how many of the terms it holds
}

// displayText is a note's text without its coord marker line.
func displayText(t string) string {
	if strings.HasPrefix(t, "<!--") {
		if i := strings.IndexByte(t, '\n'); i >= 0 {
			return t[i+1:]
		}
		return ""
	}
	return t
}

// contextDisplay is an entry's text without its front matter and
// its title line, which the result line already shows.
func contextDisplay(t string) string {
	if strings.HasPrefix(t, "---\n") {
		if i := strings.Index(t[4:], "\n---\n"); i >= 0 {
			t = t[4+i+5:]
		}
	}
	var out []string
	title := false
	for _, l := range strings.Split(t, "\n") {
		if !title && strings.HasPrefix(l, "# ") {
			title = true
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// countTerms is how many of terms s holds.
func countTerms(s string, terms []string) int {
	n := 0
	for _, t := range terms {
		if holdsTerm(s, t) {
			n++
		}
	}
	return n
}

// bestDoc picks what an item's line shows: the document holding the most
// terms, a note before the title before the body, then the newer. more counts
// the other notes holding every term when it does, else any.
func bestDoc(q querier, g *fGroup, terms []string, o fOpts) fDoc {
	type cand struct {
		n, typ  int // typ: 0 note, 1 title, 2 body
		at, id  string
		text    string // a title's or body's display; a note's is read once chosen
		event   string
		pending bool
	}
	var cs []cand
	var body string
	q.QueryRow(`select body from item where id = ?`, g.key).Scan(&body)
	if g.itemHit {
		nt := normSearch(g.title)
		n := countTerms(normSearch(g.title+"\n"+body), terms)
		typ := 2
		if countTerms(nt, terms) == n {
			typ = 1
		}
		cs = append(cs, cand{n: n, typ: typ, text: displayText(body)})
	}
	if g.notes > 0 {
		// A local record's comment id is in its event; a cache's is the
		// remote's ref. Notes at one time come in the fold's order (comment
		// id, then those with none in the order written), so the one shown
		// does not depend on the order the rows were written in.
		rows, err := q.Query(`select n.event, n.at, n.search,
			coalesce(r.ref, case when ? then cast(json_extract(e.data, '$.id') as text) end, ''),
			o.event is not null
			from note n left join event e on e.id = n.event
			left join remote_ref r on r.event = n.event and r.remote = ? left join outbox o on o.event = n.event
			where n.item = ? order by n.at, `+noteIDSQL+` is null, `+noteIDSQL+`, e.seq`, local != nil, cache.remote, g.key)
		if err == nil {
			for rows.Next() {
				var ev, at, se, ref string
				var pend bool
				rows.Scan(&ev, &at, &se, &ref, &pend)
				if !o.within(at) {
					continue
				}
				n := countTerms(se, terms)
				if n == 0 {
					continue
				}
				cs = append(cs, cand{n: n, typ: 0, at: at, id: showID(ev, ref), event: ev, pending: pend})
			}
			rows.Close()
		}
	}
	if len(cs) == 0 {
		return fDoc{display: displayText(body)}
	}
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if a.n != b.n {
			return a.n > b.n
		}
		if a.typ != b.typ {
			return a.typ < b.typ
		}
		return a.at > b.at
	})
	best := cs[0]
	if best.typ == 0 {
		var text string
		q.QueryRow(`select `+noteText("n")+` from note n where n.event = ?`, best.event).Scan(&text)
		best.text = displayText(text)
	}
	d := fDoc{note: best.id, display: best.text, pending: best.pending, held: best.n}
	for _, c := range cs {
		if c.typ == 0 && (c.n == len(terms) || best.n < len(terms)) {
			d.more++
		}
	}
	if best.typ == 0 {
		d.more--
	}
	return d
}

// snippet is up to snippetRunes characters of text, white space collapsed,
// around the first place it holds a term, from the original text.
func snippet(text string, terms []string) string {
	disp := collapse(text)
	if disp == "" {
		return ""
	}
	// The normalized form, with the original byte offset of each segment.
	var nb strings.Builder
	var segN, segAt []int
	normSegments(disp, func(at int, seg string) {
		segN = append(segN, nb.Len())
		segAt = append(segAt, at)
		nb.WriteString(seg)
	})
	ns := nb.String()
	first := -1
	for _, t := range terms {
		if i := firstTerm(ns, t); i >= 0 && (first < 0 || i < first) {
			first = i
		}
	}
	at := 0
	if first > 0 {
		k := sort.Search(len(segN), func(i int) bool { return segN[i] > first }) - 1
		if k >= 0 {
			at = segAt[k]
		}
	}
	r := []rune(disp)
	pos := utf8.RuneCountInString(disp[:at])
	start := pos - snippetRunes/4
	if start < 0 {
		start = 0
	}
	end := start + snippetRunes
	if end > len(r) {
		end = len(r)
		if start = end - snippetRunes; start < 0 {
			start = 0
		}
	}
	pre, post := "", ""
	if start > 0 {
		pre, start = "…", start+1
	}
	if end < len(r) {
		post, end = "…", end-1
	}
	return pre + strings.TrimSpace(string(r[start:end])) + post
}

// ref is how a line names an item: #N, or pending:<key> before it has one.
func (g *fGroup) ref() string {
	if g.ctx {
		return g.path
	}
	if g.number.Valid {
		return "#" + strconv.FormatInt(g.number.Int64, 10)
	}
	k := g.key
	if len(k) > 10 {
		k = k[:10]
	}
	return "pending:" + k
}

func (g *fGroup) stateWord() string {
	switch {
	case g.ctx:
		if g.status == "" {
			return "-"
		}
		return g.status
	case !g.open:
		return "closed"
	case g.state == "":
		return "-"
	}
	return g.state
}

// findQueryOpts reads find's options.
func findQueryOpts() (fOpts, int) {
	o := fOpts{state: stateOpt, turn: turnOpt, kind: kindOpt, since: since, until: untilOpt}
	switch o.state {
	case "", "all":
		o.state = ""
	case "open", "closed":
	default:
		die("--state is open, closed or all, got '" + o.state + "'")
	}
	switch o.turn {
	case "", "human", "agent", "waiting":
	default:
		die("--turn is human, agent or waiting, got '" + o.turn + "'")
	}
	switch o.kind {
	case "", "mission", "task", "other", "note", "context":
	default:
		die("--kind is mission, task, other, note or context, got '" + o.kind + "'")
	}
	for _, d := range []struct{ name, v string }{{"--since", o.since}, {"--until", o.until}} {
		if d.v != "" && !ymdRx.MatchString(d.v) {
			die(d.name + " takes a date, YYYY-MM-DD, got '" + d.v + "'")
		}
	}
	for _, l := range strings.Split(labelsOpt, "\n") {
		if l != "" {
			o.labels = append(o.labels, l)
		}
	}
	n := findLimit
	if limit != "" {
		if !limitRx.MatchString(limit) {
			die("--limit expects a positive number, got '" + limit + "'")
		}
		v, err := strconv.Atoi(limit)
		if err != nil || v > findMaxLimit {
			die("--limit is at most " + strconv.Itoa(findMaxLimit) + ", got '" + limit + "'")
		}
		n = v
	}
	return o, n
}

// cmdFind: find <query> [--state S] [--turn T] [--label L] [--kind K]
// [--since D] [--until D] [--limit N] [--json].
func cmdFind() {
	query := strings.Join(args, " ")
	terms := normTerms(query)
	if len(terms) == 0 {
		die("find needs a query: find <words> (or #N)")
	}
	o, n := findQueryOpts()
	useCache(false)
	if !cacheOn {
		die("no cache of " + repo + " to read (GitHub cannot be reached, or answered with an error)")
	}
	q := cache.db
	var gs []*fGroup
	if m := jumpRx.FindStringSubmatch(strings.TrimSpace(query)); m != nil {
		num, _ := strconv.ParseInt(m[1], 10, 64)
		if it := cache.itemByNumber(num); it != nil && !it.pr {
			g := &fGroup{key: it.key, number: sql.NullInt64{Int64: num, Valid: true}, title: it.title, state: it.state, open: it.open, itemHit: true}
			var kind string
			var pend int
			q.QueryRow(`select kind, pending from item where id = ?`, it.key).Scan(&kind, &pend)
			g.kind, g.pending = kind, pend == 1
			gs = []*fGroup{g}
		}
	}
	jump := gs != nil
	if !jump {
		ft := make([]fTerm, len(terms))
		for i, t := range terms {
			ft[i] = termMatch(q, t)
		}
		var err error
		if gs, err = search(q, ft, o, query, n); err != nil {
			die("find: " + err.Error())
		}
	}
	if len(gs) > n {
		gs = gs[:n]
	}
	// Each line's document; all says one of them holds every term.
	docs := make([]fDoc, len(gs))
	all := jump
	for i, g := range gs {
		var d fDoc
		switch {
		case g.ctx:
			d = fDoc{display: contextDisplay(g.text), held: countTerms(normSearch(g.text), terms)}
		case jump:
			q.QueryRow(`select body from item where id = ?`, g.key).Scan(&d.display)
			d.display = displayText(d.display)
		default:
			d = bestDoc(q, g, terms, o)
		}
		docs[i] = d
		all = all || d.held == len(terms)
	}
	var results []interface{}
	var b strings.Builder
	if !all && len(gs) > 0 && !jsonOut {
		b.WriteString("no item has every term; showing items with any\n")
	}
	for i, g := range gs {
		d := docs[i]
		show := g.ref()
		if d.note != "" {
			show = d.note
		}
		snip := ""
		if jump {
			snip = snippet(d.display, nil)
		} else {
			snip = snippet(d.display, terms)
		}
		state := g.stateWord()
		if g.pending {
			state += " (pending)"
		}
		if jsonOut {
			var number, note interface{}
			if g.number.Valid {
				number = g.number.Int64
			}
			if d.note != "" {
				note = d.note
			}
			results = append(results, obj{{"ref", g.ref()}, {"number", number}, {"kind", g.kind}, {"state", g.stateWord()},
				{"pending", g.pending || d.pending}, {"title", g.title}, {"snippet", snip}, {"show", show},
				{"note", note}, {"more_notes", d.more}})
			continue
		}
		b.WriteString(g.ref() + "  " + state + "  " + g.title + "\n")
		if snip != "" {
			b.WriteString("    " + snip + "\n")
		}
		// "note" keeps a small comment id from reading as an Issue number.
		line := "    show " + show
		if d.note != "" {
			line = "    show note " + show
		}
		if d.pending {
			line += " (pending)"
		}
		if d.more > 0 {
			line += ", and " + plural(d.more, "more note matches", "more notes match")
		}
		b.WriteString(line + "\n")
	}
	if jsonOut {
		if results == nil {
			results = []interface{}{}
		}
		match := "all"
		if !all {
			match = "any"
		}
		if jump {
			match = "number"
		}
		ts := make([]interface{}, len(terms))
		for i, t := range terms {
			ts[i] = t
		}
		fmt.Println(pretty(obj{{"repo", repo}, {"query", query}, {"terms", ts}, {"match", match}, {"results", results}}))
		return
	}
	if len(gs) == 0 {
		b.WriteString("nothing matches\n")
	}
	if !all && reflect.DeepEqual(o, fOpts{}) {
		b.WriteString(otherDecisions(q))
	}
	fmt.Print(b.String())
}

// otherDecisions lists the newest decisions on record by their headings,
// after a search where no line held every word and no option narrowed it:
// a decision is often worded otherwise than the task ("price" against a
// note on "money"), and a reader of no hit would conclude that nothing was
// decided. At most findLimit, find's own default page; one not yet sent is
// pending, as a hit is.
func otherDecisions(q querier) string {
	rows, err := q.Query(`select i.number, coalesce(n.heading, ''), `+noteText("n")+`, o.event is not null
		from note n join item i on i.id = n.item left join outbox o on o.event = n.event
		where json_extract(n.headers, '$."Decided-by"') is not null and i.number is not null
		order by n.at desc limit ?`, findLimit+1)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var ls []string
	for rows.Next() {
		var num int64
		var head, text string
		var pend bool
		if rows.Scan(&num, &head, &text, &pend) != nil {
			continue
		}
		if head == "" {
			head = noteGist(text)
		}
		l := fmt.Sprintf("  #%d  %s", num, cutRunes(head, 80))
		if pend {
			l += " (pending)"
		}
		ls = append(ls, l)
	}
	if len(ls) == 0 {
		return ""
	}
	h := "decisions on record, which may be worded otherwise (coord show '#N' lists an item's):"
	if len(ls) > findLimit {
		ls = ls[:findLimit]
		h = "the newest " + strconv.Itoa(findLimit) + " decisions on record, which may be worded otherwise (coord show '#N' lists an item's):"
	}
	return h + "\n" + strings.Join(ls, "\n") + "\n"
}

// showItem prints an item for show #N: its line, the hash body-set
// --if-hash takes, then its body.
func showItem(n string) {
	if jsonOut {
		showItemJSON(n)
		return
	}
	if cacheOn {
		num, _ := strconv.ParseInt(n, 10, 64)
		if it := cache.itemByNumber(num); it != nil && !it.pr {
			var body, kind string
			var pend int
			cache.db.QueryRow(`select body, pending, kind from item where id = ?`, it.key).Scan(&body, &pend, &kind)
			g := &fGroup{state: it.state, open: it.open}
			st := g.stateWord()
			if pend == 1 {
				st += " (pending)"
			}
			f := cache.foldItem(it.key)
			from := f.labels
			if f.parent > 0 {
				from = nil
				if p := cache.itemByNumber(f.parent); p != nil {
					from = cache.foldItem(p.key).labels
				}
			}
			var c int
			cache.db.QueryRow(`select count(*) from note where item = ?`, it.key).Scan(&c)
			if len(f.notes) > 0 {
				tokenUser(false)
			}
			fmt.Printf("#%s  %s  %s\n%s%s--if-hash %s\n%s%s\n%s\n%s\n", n, st, it.title, deskLine(from, f.parent), claimLine(n, it.open && kind != "mission"), bodyHash(body), commentsLine(n, c), taskLines(it.key, n), noteLines(strconv.FormatInt(num, 10), f), body)
			return
		}
	}
	m := issueJSON(n)
	if m["pull_request"] != nil {
		die("#" + n + " is a pull request")
	}
	st := issueStateWord(m)
	from, pn := labelNames(m), int64(0)
	if p := leadIssueNum(m["parent_issue_url"]); p != nil {
		pn, from = int64(p.(float64)), nil
		if pm := readIssue(jRaw(p)); pm != nil {
			from = labelNames(pm)
		}
	}
	c := int(jNum0(m["comments"]))
	cl := commentsLine(n, c)
	if c > 0 {
		cl += "\nno previews of decisions or notes: read from GitHub, not the cache; read them by the ids coord status " + n + " lists"
	}
	// This path has reached GitHub, so it reads the claim, or a Mission's
	// Tasks, there too, as the cached path does.
	mission := false
	for _, l := range labelList(m) {
		mission = mission || lword(l) == "mission"
	}
	claim, tasks := "", ""
	switch {
	case mission:
		tasks = directTasks(n)
	case st != "closed":
		claim = claimText(n, unreadClaim)
	}
	fmt.Printf("#%s  %s  %s\n%s%s--if-hash %s\n%s%s\n\n%s\n", n, st, dStr(m, "title"), deskLine(from, pn), claim, bodyHash(dStr(m, "body")), cl, tasks, dStr(m, "body"))
}

// issueStateWord is the state show prints for an Issue read from GitHub:
// closed, the state its label names, or "-".
func issueStateWord(m map[string]interface{}) string {
	if dStr(m, "state") == "closed" {
		return "closed"
	}
	for _, w := range stateWords {
		for _, l := range labelList(m) {
			if lword(l) == w {
				return strings.ReplaceAll(w, " ", "-")
			}
		}
	}
	return "-"
}

// claimLine is show's line on an open item that may be claimed (not a
// Mission, which never is): who holds it and since when, as coord claims
// prints it, so a reader of a Task sees that another session holds it
// before changing anything; nothing when the claim was read and no one
// holds it; and, when it could not be read, a line saying so and why, so
// that is never read as free. A claim is a ref on GitHub: --no-sync, or a
// read that cannot reach GitHub, reads none.
func claimLine(n string, claimable bool) string {
	unread := unreadClaim
	switch {
	case !claimable:
		return ""
	case noSync && local == nil:
		return unread("--no-sync")
	case offline:
		return unread("GitHub cannot be reached")
	}
	return claimText(n, unread)
}

// claimText reads item n's claim and says who holds it, nothing when no one
// does, or unread's line when it cannot be read.
func claimText(n string, unread func(why string) string) string {
	e, ok := claimRead(n)
	switch {
	case !ok && claimUnreachable:
		return unread("GitHub cannot be reached")
	case !ok:
		return unread("GitHub answered with an error")
	case e == nil:
		return ""
	}
	return heldBy(e) + ": that session holds this Task (coord claims lists claims)\n"
}

// unreadClaim is show's line on a claim it could not read, and why.
func unreadClaim(why string) string {
	return "claim not read (" + why + "): coord claims says whether a session holds this Task\n"
}

// taskRow is one Task in show's list of a Mission's Tasks.
type taskRow struct {
	num            sql.NullInt64
	key, st, title string
	pending        int
	open           bool
	updated        string
}

// taskLines are show's lines on the items whose parent is key (a Mission's
// Tasks), closed ones too, so a reader of a Mission reaches the decisions
// its Tasks hold; "" when it has none.
func taskLines(key, n string) string {
	rows, err := cache.db.Query(`select number, id, case when open = 0 then 'closed' else coalesce(state, '') end, title, pending, open, updated_at
		from item where parent = ? and kind != 'pr'`, key)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var ts []taskRow
	for rows.Next() {
		var t taskRow
		var o int
		if rows.Scan(&t.num, &t.key, &t.st, &t.title, &t.pending, &o, &t.updated) == nil {
			t.open = o == 1
			ts = append(ts, t)
		}
	}
	return renderTasks(ts, n)
}

// renderTasks prints a Mission's Tasks: open ones first by number, then
// closed ones, the last changed first; past findLimit, find's own page, the
// rest are numbers on one line, so a Mission of 100 Tasks stays short.
func renderTasks(ts []taskRow, n string) string {
	if len(ts) == 0 {
		return ""
	}
	sort.SliceStable(ts, func(i, j int) bool {
		a, b := ts[i], ts[j]
		switch {
		case a.open != b.open:
			return a.open
		case a.open:
			return a.num.Int64 < b.num.Int64
		case a.updated != b.updated:
			return a.updated > b.updated
		}
		return a.num.Int64 > b.num.Int64
	})
	var ls, more []string
	open := 0
	for _, t := range ts {
		if t.open {
			open++
		}
		l := itemLine(t.num, t.key, t.st, t.title, t.pending)
		if len(ls) < findLimit {
			ls = append(ls, "  "+l)
		} else {
			more = append(more, strings.SplitN(l, "  ", 2)[0])
		}
	}
	if len(more) > 0 {
		ls = append(ls, "  and "+strconv.Itoa(len(more))+" more: "+strings.Join(more, " ")+" (coord items --parent "+n+" --state all lists them)")
	}
	return fmt.Sprintf("\ntasks: %d, %d open (coord show '#N' reads each):\n%s", len(ts), open, strings.Join(ls, "\n"))
}

// directTasks are show's lines on a Mission's Tasks read from GitHub, for a
// show that reads GitHub directly: its sub-issues (a Mission holds at most
// 100, one page), or a line saying they were not read.
func directTasks(n string) string {
	out, ok := ghQuiet("repos/" + repo + "/issues/" + n + "/sub_issues?per_page=100")
	v, _ := decode(out)
	list, isList := v.([]interface{})
	if !ok || !isList {
		return "\ntasks not read (GitHub answered with an error): coord items --parent " + n + " --state all lists them"
	}
	var ts []taskRow
	for _, x := range list {
		m, _ := x.(map[string]interface{})
		if m == nil || m["pull_request"] != nil {
			continue
		}
		t := taskRow{num: sql.NullInt64{Int64: int64(jNum0(m["number"])), Valid: true}, title: dStr(m, "title"),
			st: issueStateWord(m), open: dStr(m, "state") != "closed", updated: dStr(m, "updated_at")}
		if t.st == "-" {
			t.st = ""
		}
		ts = append(ts, t)
	}
	return renderTasks(ts, n)
}

// commentsLine is show's line on the item's comments, so a reader of the
// body alone knows whether notes are there.
func commentsLine(n string, c int) string {
	if c == 0 {
		return "comments: none"
	}
	return fmt.Sprintf("comments: %d (coord status %s lists them)", c, n)
}

// pageIssueRx finds a link to an Issue of a record on GitHub, as a page line
// gives its source (coord guide page): https://github.com/OWNER/NAME/issues/N,
// alone or with #issuecomment-ID; the number ends at a non-word character.
var pageIssueRx = regexp.MustCompile(`https://github\.com/([A-Za-z0-9._-]+/[A-Za-z0-9._-]+)/issues/([0-9]+)\b`)

// pageLineLinks says whether a page line links item n: as page-line writes
// it on a local record, [#N](#N), or by its Issue's address in this record's
// repository, the form a GitHub record's page uses. The repository is the
// name given or, after a rename, the name GitHub gave (full).
func pageLineLinks(l, n, full string) bool {
	if strings.Contains(l, "[#"+n+"](") {
		return true
	}
	for _, m := range pageIssueRx.FindAllStringSubmatch(l, -1) {
		if m[2] == n && (asciiLower(m[1]) == asciiLower(repo) || asciiLower(m[1]) == asciiLower(full)) {
			return true
		}
	}
	return false
}

// noteLines are show's lines on the item's notes, so a reader answers from
// show alone and needs no read of each note: the page's lines that link the
// item, which hold over its notes; its decisions (the notes with
// a Decided-by line) in the record's comment order, the newest decisionMax,
// with the ids of older ones; the note that set its current state; and its
// newest comment. Each is printed once, with its source marks, as an
// excerpt of at most previewRunes; a Run's request or result is named, not
// excerpted, since coord status says which result holds.
func noteLines(n string, f *fItem) string {
	var b strings.Builder
	var page string
	if cache.db.QueryRow(`select text from context_entry where path = ?`, pagePath).Scan(&page) == nil {
		var ls []string
		full, _ := repoFacts()
		for _, l := range linesOf(page) {
			if strings.HasPrefix(l, "- ") && pageLineLinks(l, n, full) {
				ls = append(ls, "  "+cutRunes(trimWS(l), previewRunes))
			}
		}
		if len(ls) > 0 {
			b.WriteString("on the page (" + pagePath + "), which holds over an older note:\n" + strings.Join(ls, "\n") + "\n")
		}
	}
	shown := map[*fNote]bool{}
	var ds []*fNote
	for _, x := range f.notes {
		if hfield(headerLines(x.text), "Decided-by") != nil {
			ds = append(ds, x)
		}
	}
	if len(ds) > 0 {
		head := fmt.Sprintf("decisions: %d, oldest first", len(ds))
		if len(ds) > decisionMax {
			var older []string
			for _, d := range ds[:len(ds)-decisionMax] {
				older = append(older, showID(d.event, noteRef(d.event)))
			}
			head = fmt.Sprintf("decisions: %d, the newest %d here, oldest first; older ones, which may still hold: %s (coord show <id>)", len(ds), decisionMax, strings.Join(older, " "))
			ds = ds[len(ds)-decisionMax:]
		}
		b.WriteString(head + "; the latest on a subject holds\n")
		for _, d := range ds {
			b.WriteString(notePreview("  ", n, f, d) + "\n")
			shown[d] = true
		}
	}
	if st := f.stateOf(); st != "" {
		for i := len(f.notes) - 1; i >= 0; i-- {
			if x := f.notes[i]; stateHeader(x.text) == st {
				if !shown[x] {
					b.WriteString(notePreview("state: ", n, f, x) + "\n")
					shown[x] = true
				}
				break
			}
		}
	}
	if len(f.notes) > 0 {
		if last := f.notes[len(f.notes)-1]; !shown[last] {
			b.WriteString(notePreview("newest comment: ", n, f, last) + "\n")
		}
	}
	return b.String()
}

const decisionMax = 20

// previewRunes is how much of a note show '#N' prints, heading and text
// together; a longer one is followed by the command that reads it whole.
const previewRunes = 600

// previewHeaders are the header lines a preview leaves out; any other
// "Key: value" line is the note's own text.
var previewHeaders = map[string]bool{"actor": true, "decided-by": true, "state": true, "run": true,
	"status": true, "supersedes": true, "next": true, "worker": true, "media": true, "withdraws": true,
	"launch-from": true, "work-target": true}

// notePreview is one note for show '#N': label, its id, date and source
// marks, then its heading and its text indented under it, cut at
// previewRunes on a line, never inside a code fence it would leave open.
func notePreview(label, n string, f *fItem, x *fNote) string {
	id := showID(x.event, noteRef(x.event))
	line := label + id + " (" + minute(x.at) + ")"
	if c, ok := parse(x.commentJSON(repo, f.number)); ok {
		if m := marks(c, me); len(m) > 0 {
			line += " [source marks, check on GitHub: " + strings.Join(m, ",") + "]"
		}
		if c.Kind == "request" || c.Kind == "result" {
			line += ": a Run " + c.Kind
			if c.Run != nil {
				line += " of " + *c.Run
			}
			if c.Kind == "result" && c.StatusRaw != nil {
				line += ", Status " + *c.StatusRaw
			}
			return line + "; coord status " + n + " says which result holds"
		}
	}
	L := linesOf(stripTrailing(x.text))
	i := afterHeader(L)
	head := ""
	if i < len(L) && strings.HasPrefix(trimWS(L[i]), "## ") {
		head = trimWS(strings.TrimPrefix(trimWS(L[i]), "## "))
		i++
	}
	R := L[min(i, len(L)):]
	for len(R) > 0 && trimWS(R[0]) == "" {
		R = R[1:]
	}
	for len(R) > 0 && trimWS(R[len(R)-1]) == "" {
		R = R[:len(R)-1]
	}
	if head == "" && len(R) > 0 && !fencedOf(R[:1])[0] {
		head, R = trimWS(R[0]), R[1:]
	}
	cut := false
	left := previewRunes
	if r := []rune(head); len(r) > left {
		head, R, cut = string(r[:left]), nil, true
	}
	left -= runeLen(head)
	var keep []string
	for j, l := range R {
		if runeLen(l) > left {
			if !fencedOf(R[:j+1])[j] && left > 0 {
				keep = append(keep, string([]rune(l)[:left]))
			}
			cut = true
			break
		}
		keep = append(keep, l)
		left -= runeLen(l)
	}
	if cut {
		for len(keep) > 0 && openFence(keep) {
			keep = keep[:len(keep)-1]
		}
	}
	var b strings.Builder
	b.WriteString(line + ": " + head)
	for _, l := range keep {
		b.WriteString("\n")
		if trimWS(l) != "" {
			b.WriteString("    " + l)
		}
	}
	if cut {
		b.WriteString("\n    … coord show " + id + " reads it whole")
	}
	return b.String()
}

// afterHeader is where a note's own text begins in its lines L: past its
// markers, the header lines previewHeaders names and the blank lines
// around them.
func afterHeader(L []string) int {
	i := 0
	for i < len(L) && strings.HasPrefix(trimWS(L[i]), "<!--") {
		for i < len(L) && !strings.Contains(L[i], "-->") {
			i++
		}
		i++
		for i < len(L) && trimWS(L[i]) == "" {
			i++
		}
	}
	for i < len(L) {
		m := hdrLineRx.FindStringSubmatch(L[i])
		if m == nil || !previewHeaders[strings.ToLower(m[1])] {
			break
		}
		i++
	}
	for i < len(L) && trimWS(L[i]) == "" {
		i++
	}
	return min(i, len(L))
}

// noteGist is a note's heading and first line of text after its header
// block, outside a code fence, joined by a colon.
func noteGist(text string) string {
	var head, first string
	inHead := true
	L := linesOf(text)
	fenced := fencedOf(L)
	for i, l := range L {
		t := trimWS(l)
		switch {
		case i == 0 && strings.HasPrefix(t, "<!--"):
		case fenced[i]:
			inHead = false
		case inHead && t == "":
			inHead = false
		case inHead && hdrLineRx.MatchString(l):
		case strings.HasPrefix(t, "## ") && head == "" && first == "":
			inHead, head = false, trimWS(strings.TrimPrefix(t, "## "))
		case t != "":
			inHead, first = false, t
		}
		if first != "" {
			break
		}
	}
	if head != "" && first != "" {
		return head + ": " + first
	}
	return head + first
}

// deskLine is show's line naming the item's desk, from the labels of the
// item or of its Mission (parent > 0); none when it is on no desk.
func deskLine(labels []string, parent int64) string {
	ds := labelDesks(labels)
	if len(ds) == 0 {
		return ""
	}
	l := "Desk: " + strings.Join(ds, ", ")
	if parent > 0 {
		l += " (Mission #" + strconv.FormatInt(parent, 10) + ")"
	}
	return l + "\n"
}

// showID is what show takes for the note of event ev, given its remote ref:
// its comment id.
func showID(ev, ref string) string {
	switch {
	case strings.HasPrefix(ev, "gh:comment:"):
		return strings.TrimPrefix(ev, "gh:comment:")
	case ref != "":
		return ref
	}
	return ev
}

// noteRef is ref for showID: the note's comment id on the remote, or in a
// local record the one in its event.
func noteRef(ev string) string {
	var ref string
	cache.db.QueryRow(`select coalesce((select ref from remote_ref where event = ?1 and remote = ?2),
		case when ?3 then (select cast(json_extract(data, '$.id') as text) from event where id = ?1) end, '')`,
		ev, cache.remote, local != nil).Scan(&ref)
	return ref
}

// showItemJSON prints show '#N' --json: the Issue and its comments as
// GitHub lists them, each comment with its source marks (marks).
func showItemJSON(n string) {
	var issue interface{}
	if cacheOn {
		num, _ := strconv.ParseInt(n, 10, 64)
		if it := cache.itemByNumber(num); it != nil && !it.pr {
			issue = cache.issueJSON(cache.foldItem(it.key))
		}
	}
	if issue == nil {
		m := issueJSON(n)
		if m["pull_request"] != nil {
			die("#" + n + " is a pull request")
		}
		issue = m
	}
	cs, _ := readComments(n)
	tokenUser(false)
	for _, c := range cs {
		pc, _ := parse(c)
		m := []interface{}{}
		for _, k := range marks(pc, me) {
			m = append(m, k)
		}
		if cm, ok := c.(map[string]interface{}); ok {
			cm["marks"] = m
		}
	}
	if cs == nil {
		cs = []interface{}{}
	}
	fmt.Print(pretty(obj{{"repo", repo}, {"issue", issue}, {"comments", cs}}))
}

// showContext prints the page or an entry for show BUNKER.md or
// show <folder>/<path>.md.
func showContext(p string) {
	if !recordFile(p) {
		die("expected a comment id, #N, " + pagePath + " or the path of an entry")
	}
	if cacheOn {
		var t string
		if cache.db.QueryRow(`select text from context_entry where path = ?`, p).Scan(&t) == nil {
			fmt.Print(t)
			if !strings.HasSuffix(t, "\n") {
				fmt.Println()
			}
			return
		}
	}
	out, ok := gh("-H", "Accept: application/vnd.github.raw+json", "repos/"+repo+"/contents/"+p)
	if !ok {
		if oldLayoutLeft() {
			die("cannot read " + p + " in " + repo + ": " + oldLayoutHint)
		}
		die("cannot read " + p + " in " + repo)
	}
	fmt.Print(string(out))
}

// cutRunes is s cut to n characters, with … where it was cut.
func cutRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// firstN is s cut to its first n bytes.
func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
