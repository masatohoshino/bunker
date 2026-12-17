package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type issueInfo struct {
	state, title interface{}
	comments     interface{}
}

var (
	limitRx = regexp.MustCompile(`^[1-9][0-9]*$`)
	isoRx   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}(T[0-9]{2}:[0-9]{2}:[0-9]{2}Z)?$`)
)

// pages is the number of API pages (per_page=100) a count of comments takes.
func pages(v interface{}) int {
	f, _ := num(v)
	p := int(math.Floor((f + 99) / 100))
	if p < 1 {
		p = 1
	}
	return p
}

func issueOfURL(v interface{}) (string, bool) {
	u, ok := v.(string)
	if !ok {
		jqFail("a comment's issue_url")
	}
	m := issueURLRx.FindStringSubmatch(u)
	if m == nil {
		return "", false
	}
	return m[1], true
}

func lim(n int) int {
	if limit != "" {
		l, _ := strconv.Atoi(limit)
		if l > 0 && l < n {
			return l
		}
	}
	return n
}

func cmdDigest() {
	s, opt, active := since, "--since", false
	if limit != "" && !limitRx.MatchString(limit) {
		die("--limit expects a positive number, got '" + limit + "'")
	}
	if activeSince != "" {
		if s != "" {
			die("use --since or --active-since, not both")
		}
		s, opt, active = activeSince, "--active-since", true
	}
	if s != "" {
		if !isoRx.MatchString(s) {
			die(opt + " expects an ISO date (YYYY-MM-DD or YYYY-MM-DDTHH:MM:SSZ), got '" + s + "'")
		}
		if !strings.Contains(s, "T") {
			s += "T00:00:00Z"
		}
	}
	// The Issues API also returns pull requests, and the repository-wide comment
	// list includes their conversation comments. Runs live only on real Issues,
	// so pull requests are dropped here and comments are kept only on an Issue.
	var issues []interface{}
	if cacheOn {
		issues = cache.cachedIssues()
	} else {
		issues = apiList("repos/"+repo+"/issues?state=all&per_page=100", "cannot list Issues in "+repo)
	}
	I := map[string]issueInfo{}
	for _, it := range issues {
		m, _ := it.(map[string]interface{})
		if _, pr := m["pull_request"]; pr {
			continue
		}
		f, _ := num(m["number"])
		I[fmtNum(f)] = issueInfo{m["state"], m["title"], m["comments"]}
	}
	var all []interface{}
	if cacheOn {
		// The cache holds every comment: --active-since keeps the Issues with
		// one created or updated since then, each whole, as below.
		since := ""
		if active {
			since = s
		}
		all = cache.cachedComments(since)
	} else if !active {
		// Every comment, so the awaiting list is complete; --since narrows results only.
		all = apiList("repos/"+repo+"/issues/comments?per_page=100", "cannot list comments in "+repo)
	} else {
		// --active-since: only the comments updated since then are listed, which
		// names the Issues with activity. Each of those is read whole, so its
		// Runs classify as they do in status; any other Issue is not checked,
		// and the output says so. They are read one by one unless the repository
		// listing takes fewer API pages (per_page=100); the result is the same.
		seen := map[string]bool{}
		var touched []string
		for _, c := range apiList("repos/"+repo+"/issues/comments?since="+s+"&per_page=100", "cannot list comments in "+repo) {
			n, ok := issueOfURL(jGet(c, "issue_url"))
			if _, known := I[n]; ok && known && !seen[n] {
				seen[n] = true
				touched = append(touched, n)
			}
		}
		sortStrings(touched)
		oneByOne := 0
		for _, n := range touched {
			oneByOne += pages(I[n].comments)
		}
		total := 0.0
		for _, it := range issues {
			if c := jGet(it, "comments"); truthy(c) {
				f, _ := num(c)
				total += f
			}
		}
		listing := pages(total)
		if oneByOne <= listing {
			all = []interface{}{}
			for _, n := range touched {
				all = append(all, comments(n)...)
			}
		} else {
			all = []interface{}{}
			for _, c := range apiList("repos/"+repo+"/issues/comments?per_page=100", "cannot list comments in "+repo) {
				if n, ok := issueOfURL(jGet(c, "issue_url")); ok && seen[n] {
					all = append(all, c)
				}
			}
		}
	}
	tokenUser(false)
	if s == "" {
		s = time.Unix(time.Now().Unix()-7*86400, 0).UTC().Format("2006-01-02T15:04:05Z")
	}
	var cs []*Comment
	for _, c := range parseAll(all) {
		if c.Issue == nil {
			continue
		}
		if _, ok := I[strconv.FormatInt(*c.Issue, 10)]; !ok {
			continue
		}
		c.Marks = marks(c, me)
		cs = append(cs, c)
	}
	// One Issue at a time, in Issue order.
	sort.SliceStable(cs, func(i, j int) bool { return *cs[i].Issue < *cs[j].Issue })
	var rs []*Run
	for i := 0; i < len(cs); {
		j := i
		for j < len(cs) && *cs[j].Issue == *cs[i].Issue {
			j++
		}
		rs = append(rs, runs(live(cs[i:j]))...)
		i = j
	}
	item := func(r *Run) *Run {
		info := I[strconv.FormatInt(*r.Issue, 10)]
		r.Title, r.IssueState = info.title, info.state
		return r
	}
	awaiting, results := []*Run{}, []*Run{}
	onClosed := 0
	for _, r := range rs {
		if r.State == "open" || r.State == "collision" {
			item(r)
			if !(r.IssueState == "closed") {
				awaiting = append(awaiting, r)
			} else if r.State == "open" {
				onClosed++
			}
		}
	}
	for _, r := range rs {
		if r.ResultedAt != nil && *r.ResultedAt >= s {
			results = append(results, item(r))
		}
	}
	sort.SliceStable(awaiting, func(i, j int) bool { return lessStr(awaiting[i].RequestedAt, awaiting[j].RequestedAt) })
	sort.SliceStable(results, func(i, j int) bool { return lessStr(results[i].ResultedAt, results[j].ResultedAt) })
	reverseRuns(results)
	unmarked, invalid := 0, 0
	for _, c := range cs {
		if c.CreatedAt != nil && *c.CreatedAt >= s {
			switch c.Kind {
			case "unmarked":
				unmarked++
			case "invalid":
				invalid++
			}
		}
	}
	out := obj{{"repo", repo}, {"since", s}, {"awaiting_complete", !active}}
	tail := obj{{"awaiting_on_closed", onClosed}, {"unmarked_since", unmarked}, {"invalid_since", invalid}}
	type perIssueRow struct {
		issue      *int64
		title      interface{}
		awaiting   int
		marks      []string
		collisions int
		results    int
		lastAt     *string
		latest     *Run
	}
	var rows []*perIssueRow
	var omitted obj
	var shownAwait, shownRes []*Run
	if perIssue {
		type entry struct {
			w  string
			at *string
			r  *Run
		}
		var es []entry
		for _, r := range awaiting {
			es = append(es, entry{"await", r.RequestedAt, r})
		}
		for _, r := range results {
			es = append(es, entry{"result", r.ResultedAt, r})
		}
		sort.SliceStable(es, func(i, j int) bool { return *es[i].r.Issue < *es[j].r.Issue })
		for i := 0; i < len(es); {
			j := i
			for j < len(es) && *es[j].r.Issue == *es[i].r.Issue {
				j++
			}
			g := es[i:j]
			row := &perIssueRow{issue: g[0].r.Issue, title: g[0].r.Title, marks: []string{}}
			var res []*Run
			ms := map[string]bool{}
			for _, e := range g {
				m := e.r.ResultMarks
				if e.w == "await" {
					row.awaiting++
					m = e.r.RequestMarks
					if e.r.State == "collision" {
						row.collisions++
					}
				} else {
					res = append(res, e.r)
				}
				for _, x := range m {
					ms[x] = true
				}
				if e.at != nil && (row.lastAt == nil || *e.at > *row.lastAt) {
					row.lastAt = e.at
				}
			}
			for x := range ms {
				row.marks = append(row.marks, x)
			}
			sortStrings(row.marks)
			sort.SliceStable(res, func(a, b int) bool { return lessStr(res[a].ResultedAt, res[b].ResultedAt) })
			row.results = len(res)
			if len(res) > 0 {
				row.latest = res[len(res)-1]
			}
			rows = append(rows, row)
			i = j
		}
		sort.SliceStable(rows, func(i, j int) bool { return lessStr(rows[i].lastAt, rows[j].lastAt) })
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
		n := lim(len(rows))
		omitted = obj{{"issues", len(rows) - n}}
		rows = rows[:n]
	} else {
		na, nr := lim(len(awaiting)), lim(len(results))
		omitted = obj{{"awaiting", len(awaiting) - na}, {"results", len(results) - nr}}
		shownAwait, shownRes = awaiting[:na], results[:nr]
	}
	if jsonOut {
		runObjs := func(a []*Run) []obj {
			o := []obj{}
			for _, r := range a {
				o = append(o, append(r.obj(), kv{"title", r.Title}, kv{"issue_state", r.IssueState}))
			}
			return o
		}
		if perIssue {
			io := []obj{}
			for _, row := range rows {
				var latest interface{}
				if row.latest != nil {
					l := row.latest
					latest = obj{{"run", l.Run}, {"status", l.Status}, {"actor", l.Actor}, {"result_id", l.ResultID}, {"resulted_at", l.ResultedAt}}
				}
				io = append(io, obj{{"issue", row.issue}, {"title", row.title}, {"awaiting", row.awaiting},
					{"marks", row.marks}, {"collisions", row.collisions}, {"results", row.results},
					{"last_at", row.lastAt}, {"latest", latest}})
			}
			out = append(append(out, tail...), kv{"issues", io}, kv{"omitted", omitted})
		} else {
			out = append(append(append(out, kv{"awaiting", runObjs(shownAwait)}, kv{"results", runObjs(shownRes)}), tail...), kv{"omitted", omitted})
		}
		fmt.Print(stripTrailing(pretty(out)))
		return
	}
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	line("# coord digest " + repo + " (results since " + s + ")")
	// A Run is not the human's turn, but an agent asked what waits reads this.
	if cacheOn {
		if turn := turnItems(); len(turn) > 0 {
			line("# on the human's turn (coord turn --with-notes shows each with its note): " + strconv.Itoa(len(turn)))
			n := lim(len(turn))
			for _, t := range turn[:n] {
				line("TURN  " + t.line)
			}
			if n < len(turn) {
				line("(" + strconv.Itoa(len(turn)-n) + " more: coord turn)")
			}
		}
	}
	title50 := func(t interface{}) string {
		if ts, ok := t.(string); ok {
			return *cut(&ts, 50)
		}
		if t == nil {
			return ""
		}
		x := jRaw(t)
		return *cut(&x, 50)
	}
	issueNo := func(p *int64) string { return "#" + strconv.FormatInt(*p, 10) }
	for _, row := range rows {
		latest := "-"
		if row.latest != nil {
			latest = strings.Join([]string{row.latest.Run, derefOr(row.latest.Status, "-"), derefOr(row.latest.Actor, "-")}, " ")
		}
		col := ""
		if row.collisions > 0 {
			col = "[COLLISION] "
		}
		line(cols([]interface{}{issueNo(row.issue), "await=" + strconv.Itoa(row.awaiting), "results=" + strconv.Itoa(row.results),
			cut(&latest, 30), col + mtag(row.marks) + title50(row.title)}, []int{6, 9, 11, 30, 0}))
	}
	for _, r := range shownAwait {
		col := ""
		if r.State == "collision" {
			col = "[COLLISION] "
		}
		w := derefOr(r.Worker, "?")
		line(cols([]interface{}{"AWAIT", issueNo(r.Issue) + " " + r.Run, "worker=" + *cut(&w, 12),
			"req=" + i64String(r.RequestID) + " " + kb(r.RequestSize), date10(r.RequestedAt),
			col + mtag(r.RequestMarks) + title50(r.Title)}, []int{6, 10, 20, 26, 11, 0}))
	}
	for _, r := range shownRes {
		kind := "RESULT"
		if r.State == "orphan" {
			kind = "ORPHAN"
		}
		last := title50(r.Title)
		if r.Next != nil && *r.Next != "none" {
			last = "next: " + *cut(r.Next, 60)
		}
		line(cols([]interface{}{kind, issueNo(r.Issue) + " " + r.Run, cut(r.Status, 11), cut(r.Actor, 19),
			"res=" + i64String(r.ResultID) + " " + kb(r.ResultSize), date10(r.ResultedAt),
			mtag(r.ResultMarks) + last}, []int{6, 10, 11, 20, 26, 11, 0}))
	}
	var shown []string
	for _, m := range omitted {
		if n := m.v.(int); n > 0 {
			shown = append(shown, fmt.Sprintf("%d %s", n, m.k))
		}
	}
	if len(shown) > 0 {
		l := limit
		if l == "" {
			l = "0"
		}
		line("# not shown (--limit " + l + "): " + strings.Join(shown, ", "))
	}
	if onClosed > 0 {
		line("# requests without a result on closed Issues: " + strconv.Itoa(onClosed))
	}
	if unmarked > 0 {
		line("# unmarked comments since " + s + ": " + strconv.Itoa(unmarked))
	}
	if invalid > 0 {
		line("# comments with an invalid v1 marker since " + s + ": " + strconv.Itoa(invalid))
	}
	if active {
		line("# --active-since: awaiting requests on Issues without a comment since " + s + " were not checked")
	}
	fmt.Print(stripTrailing(b.String()))
}

// lessStr orders strings as jq does, null first.
func lessStr(a, b *string) bool {
	if a == nil {
		return b != nil
	}
	if b == nil {
		return false
	}
	return *a < *b
}

func reverseRuns(a []*Run) {
	for i, j := 0, len(a)-1; i < j; i, j = i+1, j-1 {
		a[i], a[j] = a[j], a[i]
	}
}

func i64String(p *int64) string {
	if p == nil {
		return "null"
	}
	return strconv.FormatInt(*p, 10)
}

// date10 is the date part of a timestamp, or null.
func date10(p *string) *string {
	if p == nil {
		return nil
	}
	return sp(runeSlice(*p, 0, 10))
}
