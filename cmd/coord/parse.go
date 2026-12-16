package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The parser shared by every command. A comment's marker is its first line
// only, so a marker quoted later in a body (a template, a fenced launch
// script, prose naming the expected result) never classifies the comment.

// Comment is one Issue comment as the record reads it. A nil pointer is null.
type Comment struct {
	ID               int64
	CreatedAt        *string
	Author           *string
	Size             int
	Issue            *int64
	App              *string
	Edited           bool
	Format           string
	Kind             string
	Run              *string
	Status           *string
	StatusRaw        *string
	Actor            *string
	Supersedes       *string
	Next             *string
	Worker           *string
	Media            *string
	Withdraws        *int64
	WithdrawsIgnored bool
	Sup              *int64
	Marks            []string
	Body             string
}

func sp(s string) *string { return &s }

func strOrNil(v interface{}) *string {
	if s, ok := v.(string); ok {
		return &s
	}
	if v == nil {
		return nil
	}
	s := jRaw(v)
	return &s
}

func derefOr(p *string, d string) string {
	if p == nil {
		return d
	}
	return *p
}

var (
	runidRx    = regexp.MustCompile(`r0*([0-9]+)`)
	tokenRx    = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_]*`)
	hfieldRxs  = map[string]*regexp.Regexp{}
	statusARx  = rx("(?i)^\\s*(?:#+\\s*)?(?:[0-9]+\\.\\s*)?(?:\\*\\*)?(?:final )?(?:status|verdict)(?:\\*\\*)?\\s*:\\s*(?:\\*\\*)?\\s*`?([A-Za-z][A-Za-z0-9_]*)")
	statusBRx  = rx("^\\s*`([A-Z][A-Z0-9_]{2,})`")
	v1markRx   = rx(`^<!--\s*coord:v1\s+kind=(request|result|note)(?:\s+run=(r[0-9]+))?\s*-->$`)
	blankRx    = rx(`^\s*$`)
	withdrawRx = rx(`(?i)^\s*withdraws\s*:`)
	digitsRx   = regexp.MustCompile(`^[0-9]+$`)
	legacyMRx  = rx(`^<!--\s*(.*?)\s*-->$`)
	hdrRunRx   = rx(`(?i)^\s*Run:\s*(r[0-9]+)`)
	leg1Rx     = rx(`^(?:openclaw-)?run-(?:request|result)(?::|\s+id=)r[0-9]+`)
	leg1KRx    = regexp.MustCompile(`run-(request|result)`)
	leg2Rx     = regexp.MustCompile(`^openclaw-run:r[0-9]+`)
	leg3Rx     = regexp.MustCompile(`^run:r[0-9]+:(?:request|result)$`)
	leg3KRx    = regexp.MustCompile(`:(request|result)$`)
	leg4Rx     = regexp.MustCompile(`^coordination-repo:run-(?:request|result|superseded)$`)
	leg5Rx     = regexp.MustCompile(`(?:^|[^a-z0-9])(r[0-9]+)(?:$|[^0-9])`)
	supersRx   = regexp.MustCompile(`(?i)supersed`)
	supIDRx    = rx(`(?:issuecomment-|comment\s+)([0-9]{4,})`)
	coordNSRx  = rx(`(?i)^<!--\s*coord:`)
	anyMarkRx  = regexp.MustCompile(`^<!--.*-->$`)
	issueURLRx = regexp.MustCompile(`/issues/([0-9]+)$`)
	slugBadRx  = regexp.MustCompile(`[^a-z0-9._-]+`)
	upstreamRx = regexp.MustCompile(`^Upstream:(.*)$`)
)

// runid pads a Run id's number to two digits: r4 and r004 are r04.
func runid(s string) (string, bool) {
	m := runidRx.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	if runeLen(m[1]) < 2 {
		return "r0" + m[1], true
	}
	return "r" + m[1], true
}

// hfield is the value of the first header line "Key: value" (case-insensitive,
// a list bullet and bold allowed), or null.
func hfield(lines []string, k string) *string {
	re, ok := hfieldRxs[k]
	if !ok {
		re = rx(`(?i)^\s*(?:[-*]\s+)?(?:\*\*)?(?:` + k + `)(?:\*\*)?\s*:\s*(?:\*\*)?\s*(.*?)\s*$`)
		hfieldRxs[k] = re
	}
	for _, l := range lines {
		if m := re.FindStringSubmatch(l); m != nil {
			return sp(m[1])
		}
	}
	return nil
}

func token(p *string) *string {
	if p == nil {
		return nil
	}
	t := tokenRx.FindString(*p)
	if t == "" {
		return nil
	}
	return sp(asciiUpper(t))
}

func norm(p *string) *string {
	if p == nil {
		return nil
	}
	s := *p
	switch s {
	case "COMPLETE", "PARTIAL", "BLOCKED", "FAILED", "SUPERSEDED":
		return sp(s)
	}
	switch {
	case strings.Contains(s, "BLOCK"):
		return sp("BLOCKED")
	case strings.Contains(s, "FAIL"):
		return sp("FAILED")
	case strings.Contains(s, "PARTIAL"):
		return sp("PARTIAL")
	case strings.Contains(s, "SUPERSED"):
		return sp("SUPERSEDED")
	case strings.Contains(s, "COMPLETE"), strings.Contains(s, "PASS"), strings.Contains(s, "DONE"):
		return sp("COMPLETE")
	}
	return sp("~" + s)
}

// slug names a worker or an actor by the harness it mentions first.
func slug(p *string) *string {
	if p == nil || *p == "" {
		return nil
	}
	s := asciiLower(*p)
	pairs := [][2]string{{"claude", "claude-code"}, {"codex", "codex"}, {"chatgpt", "chatgpt"}, {"openclaw", "openclaw"},
		{"operator", "human"}, {"human", "human"}, {"shell", "human"}}
	best, bi := "", -1
	for _, pr := range pairs {
		if i := strings.Index(s, pr[0]); i >= 0 && (bi < 0 || i < bi) {
			best, bi = pr[1], i
		}
	}
	if bi >= 0 {
		return sp(best)
	}
	s = slugBadRx.ReplaceAllString(s, "-")
	s = strings.TrimPrefix(s, "-")
	s = runeSlice(s, 0, 16)
	s = strings.TrimSuffix(s, "-")
	return sp(s)
}

func legacyStatus(L []string) *string {
	n := len(L)
	if n > 25 {
		n = 25
	}
	for _, l := range L[:n] {
		if m := statusARx.FindStringSubmatch(l); m != nil {
			return sp(asciiUpper(m[1]))
		}
		if m := statusBRx.FindStringSubmatch(l); m != nil {
			return sp(asciiUpper(m[1]))
		}
	}
	return nil
}

func sliceLines(L []string, from, to int) []string {
	if to > len(L) {
		to = len(L)
	}
	if from >= to {
		return []string{}
	}
	return L[from:to]
}

func parseV1(c *Comment, L []string, m []string) {
	rest := sliceLines(L, 1, len(L))
	e := len(rest)
	for i, l := range rest {
		if blankRx.MatchString(l) {
			e = i
			break
		}
	}
	H := rest[:e]
	st := token(hfield(H, "Status"))
	c.Format, c.Kind = "v1", m[1]
	if m[2] != "" {
		r, _ := runid(m[2])
		c.Run = sp(r)
	}
	c.Status, c.StatusRaw = norm(st), st
	c.Actor = hfield(H, "Actor")
	c.Supersedes = hfield(H, "Supersedes")
	c.Next = hfield(H, "Next")
	c.Worker = slug(hfield(H, "Worker"))
	c.Media = hfield(H, "Media")
	if w := hfield(H, "Withdraws"); w != nil && digitsRx.MatchString(*w) {
		if n, err := strconv.ParseInt(*w, 10, 64); err == nil {
			c.Withdraws = &n
		}
	}
	// A Withdraws line below the header block is body text and has no effect;
	// flag a note whose only Withdraws line is there.
	if c.Kind == "note" && hfield(H, "Withdraws") == nil {
		for _, l := range sliceLines(L, 1+len(H), len(L)) {
			if withdrawRx.MatchString(l) {
				c.WithdrawsIgnored = true
				break
			}
		}
	}
}

// parseLegacy reads a pre-v1 marker. ok is false when the marker carries a
// form whose Run id cannot be read, and the comment is then left out.
func parseLegacy(c *Comment, L []string, first string) bool {
	mm := legacyMRx.FindStringSubmatch(first)
	if mm == nil {
		return false
	}
	m := asciiLower(mm[1])
	var hdr *string
	for _, l := range sliceLines(L, 1, 5) {
		if x := hdrRunRx.FindStringSubmatch(l); x != nil {
			hdr = sp(x[1])
			break
		}
	}
	kind, superseded := "", false
	var run *string
	switch {
	case leg1Rx.MatchString(m):
		kind = leg1KRx.FindStringSubmatch(m)[1]
		r, ok := runid(m)
		if !ok {
			return false
		}
		run = sp(r)
	case leg2Rx.MatchString(m):
		kind = "request"
		r, ok := runid(m)
		if !ok {
			return false
		}
		run = sp(r)
	case leg3Rx.MatchString(m):
		kind = leg3KRx.FindStringSubmatch(m)[1]
		r, ok := runid(m)
		if !ok {
			return false
		}
		run = sp(r)
	case leg4Rx.MatchString(m):
		kind = "result"
		if strings.HasSuffix(m, "request") {
			kind = "request"
		}
		run = hdr
		superseded = strings.HasSuffix(m, "superseded")
	default:
		kind = "note"
		run = hdr
		if x := leg5Rx.FindStringSubmatch(m); x != nil {
			if r, ok := runid(x[1]); ok {
				run = sp(r)
			}
		}
	}
	H := sliceLines(L, 1, 14)
	var st *string
	if kind == "result" {
		if superseded {
			st = sp("SUPERSEDED")
		} else {
			st = legacyStatus(L)
		}
	}
	c.Format, c.Kind, c.Run = "legacy", kind, run
	c.Status, c.StatusRaw = norm(st), st
	c.Actor = slug(hfield(H, "By|Actor"))
	for _, l := range sliceLines(L, 1, 15) {
		if !supersRx.MatchString(l) {
			continue
		}
		if x := supIDRx.FindStringSubmatch(l); x != nil {
			c.Supersedes = sp(x[1])
			break
		}
	}
	c.Worker = slug(hfield(H, "Target worker|Outer worker|Workers|Worker|Target"))
	return true
}

// parse reads one comment as GitHub lists it; ok is false when it is left out.
func parse(v interface{}) (*Comment, bool) {
	body := ""
	if s, isStr := jGet(v, "body").(string); isStr {
		body = s
	}
	L := linesOf(body)
	first := ""
	if len(L) > 0 {
		first = trimWS(L[0])
	}
	c := &Comment{Body: body, Size: len(body)}
	if f, ok := num(jGet(v, "id")); ok {
		c.ID = int64(f)
	}
	c.CreatedAt = strOrNil(jGet(v, "created_at"))
	c.Author = strOrNil(jGet(v, "user", "login"))
	if u, _ := jGet(v, "issue_url").(string); u != "" {
		if m := issueURLRx.FindStringSubmatch(u); m != nil {
			if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				c.Issue = &n
			}
		}
	}
	if a := jGet(v, "performed_via_github_app"); truthy(a) {
		switch {
		case truthy(jGet(a, "slug")):
			c.App = sp(jRaw(jGet(a, "slug")))
		case truthy(jGet(a, "name")):
			c.App = sp(jRaw(jGet(a, "name")))
		default:
			c.App = sp("app")
		}
	}
	up, cr := jGet(v, "updated_at"), jGet(v, "created_at")
	c.Edited = up != nil && cr != nil && compact(up) != compact(cr)
	// The coord: namespace is v1 only: any other form there is invalid, never legacy.
	switch {
	case coordNSRx.MatchString(first):
		if m := v1markRx.FindStringSubmatch(first); m != nil {
			parseV1(c, L, m)
		} else {
			c.Format, c.Kind = "v1", "invalid"
		}
	case anyMarkRx.MatchString(first):
		if !parseLegacy(c, L, first) {
			return nil, false
		}
	default:
		c.Format, c.Kind = "none", "unmarked"
	}
	// Sup: the comment id a result supersedes, or null for none.
	if c.Supersedes != nil && digitsRx.MatchString(*c.Supersedes) {
		if n, err := strconv.ParseInt(*c.Supersedes, 10, 64); err == nil {
			c.Sup = &n
		}
	}
	return c, true
}

func parseAll(vs []interface{}) []*Comment {
	out := []*Comment{}
	for _, v := range vs {
		if c, ok := parse(v); ok {
			out = append(out, c)
		}
	}
	return out
}

// Run id collision recovery (OPERATE §5): the request with the lowest comment id
// holds a Run id. A note for that Run with "Withdraws: <id>" withdraws a later
// request for the same Run that precedes the note; it cannot withdraw the
// canonical request or any other comment. Ascending.
func withdrawn(cs []*Comment) []int64 {
	later := map[string][]int64{}
	for _, run := range sortedRuns(cs, func(c *Comment) bool { return c.Kind == "request" }) {
		var ids []int64
		for _, c := range cs {
			if c.Kind == "request" && c.Run != nil && *c.Run == run {
				ids = append(ids, c.ID)
			}
		}
		sortIDs(ids)
		later[run] = ids[1:]
	}
	set := map[int64]bool{}
	for _, n := range cs {
		if n.Kind != "note" || n.Run == nil || n.Withdraws == nil {
			continue
		}
		for _, id := range later[*n.Run] {
			if id == *n.Withdraws && id < n.ID {
				set[id] = true
			}
		}
	}
	out := []int64{}
	for id := range set {
		out = append(out, id)
	}
	sortIDs(out)
	return out
}

// sortedRuns lists the distinct Run ids of the comments that pass keep, sorted.
func sortedRuns(cs []*Comment, keep func(*Comment) bool) []string {
	seen := map[string]bool{}
	var runs []string
	for _, c := range cs {
		if c.Run != nil && keep(c) && !seen[*c.Run] {
			seen[*c.Run] = true
			runs = append(runs, *c.Run)
		}
	}
	sortStrings(runs)
	return runs
}

func sortIDs(a []int64) { sort.Slice(a, func(i, j int) bool { return a[i] < a[j] }) }

// sortStrings sorts by bytes, as jq orders strings.
func sortStrings(a []string) { sort.Strings(a) }

func containsID(a []int64, id int64) bool {
	for _, x := range a {
		if x == id {
			return true
		}
	}
	return false
}

// live drops the withdrawn requests.
func live(cs []*Comment) []*Comment {
	w := withdrawn(cs)
	out := []*Comment{}
	for _, c := range cs {
		if !containsID(w, c.ID) {
			out = append(out, c)
		}
	}
	return out
}

// Source marks of a parsed comment (SECURITY.md): written by someone other than
// me (the user of the gh token; "" when unknown, then not checked), posted
// through a GitHub App, or edited after posting. They mark; they never filter.
func marks(c *Comment, me string) []string {
	m := []string{}
	if me != "" && (c.Author == nil || *c.Author != me) {
		m = append(m, "author:"+derefOr(c.Author, "ghost"))
	}
	if c.App != nil {
		m = append(m, "app:"+*c.App)
	}
	if c.Edited {
		m = append(m, "edited")
	}
	return m
}

func mtag(m []string) string {
	if len(m) > 0 {
		return "[" + strings.Join(m, ",") + "] "
	}
	return ""
}

// The Supersedes chain of the results of one Run (OPERATE §5), ascending by id:
// a result superseding nothing of the Run starts it, and a result superseding
// the last link extends it. The last link is the authoritative result; any
// other result lost its place and is off the chain. A pre-v1 result names what
// it supersedes only in prose and followed the pre-v1 rule, where a later
// result replaced the last one, so it always extends the chain.
func chain(res []*Comment) []*Comment {
	ids := make([]int64, len(res))
	for i, r := range res {
		ids[i] = r.ID
	}
	ch := []*Comment{}
	for _, r := range res {
		var s, last *int64
		if len(ch) > 0 {
			id := ch[len(ch)-1].ID
			last = &id
		}
		if r.Format == "legacy" {
			s = last
		} else if r.Sup != nil && containsID(ids, *r.Sup) {
			s = r.Sup
		}
		if (s == nil && last == nil) || (s != nil && last != nil && *s == *last) {
			ch = append(ch, r)
		}
	}
	return ch
}

// Run is the state of one Run on one Issue.
type Run struct {
	Run          string
	Issue        *int64
	Kinds        []string
	State        string
	Results      int
	OffChain     []int64
	Status       *string
	StatusRaw    *string
	Actor        *string
	Next         *string
	Worker       *string
	RequestID    *int64
	RequestMarks []string
	ResultMarks  []string
	RequestSize  *int64
	RequestedAt  *string
	ResultID     *int64
	ResultSize   *int64
	ResultedAt   *string
	Notes        int
	Format       string
	// Of the digest: the Issue's title and state.
	Title      interface{}
	IssueState interface{}
}

func i64(n int64) *int64 { return &n }

func byID(cs []*Comment) []*Comment {
	out := append([]*Comment(nil), cs...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// runNumber is a Run id's number; ok is false where jq's tonumber failed.
func runNumber(r string) (float64, bool) {
	s := strings.TrimPrefix(r, "r")
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || strings.ContainsAny(s, "xXpP_") {
		return 0, false
	}
	return f, true
}

func runs(cs []*Comment) []*Run {
	out := []*Run{}
	for _, run := range sortedRuns(cs, func(*Comment) bool { return true }) {
		var g []*Comment
		for _, c := range cs {
			if c.Run != nil && *c.Run == run {
				g = append(g, c)
			}
		}
		var req, res []*Comment
		kinds := map[string]bool{}
		formats := map[string]bool{}
		notes := 0
		for _, c := range g {
			kinds[c.Kind] = true
			formats[c.Format] = true
			switch c.Kind {
			case "request":
				req = append(req, c)
			case "result":
				res = append(res, c)
			default:
				notes++
			}
		}
		req, res = byID(req), byID(res)
		ch := chain(res)
		r := &Run{Run: run, Issue: g[0].Issue, Results: len(res), Notes: notes, OffChain: []int64{},
			RequestMarks: []string{}, ResultMarks: []string{}}
		for k := range kinds {
			r.Kinds = append(r.Kinds, k)
		}
		sortStrings(r.Kinds)
		switch {
		case len(req) > 1:
			r.State = "collision"
		case len(res) == 0 && len(req) == 1:
			r.State = "open"
		case len(res) == 0:
			r.State = "note-only"
		case len(req) == 0:
			r.State = "orphan"
		default:
			r.State = "result"
		}
		for _, x := range res {
			in := false
			for _, y := range ch {
				if y.ID == x.ID {
					in = true
				}
			}
			if !in {
				r.OffChain = append(r.OffChain, x.ID)
			}
		}
		if len(ch) > 0 {
			a := ch[len(ch)-1]
			r.Status, r.StatusRaw, r.Actor, r.Next = a.Status, a.StatusRaw, a.Actor, a.Next
			if a.Marks != nil {
				r.ResultMarks = a.Marks
			}
			r.ResultID, r.ResultSize, r.ResultedAt = i64(a.ID), i64(int64(a.Size)), a.CreatedAt
		}
		if len(req) > 0 {
			q := req[0]
			r.Worker, r.RequestID = q.Worker, i64(q.ID)
			if q.Marks != nil {
				r.RequestMarks = q.Marks
			}
			r.RequestSize, r.RequestedAt = i64(int64(q.Size)), q.CreatedAt
		}
		if len(formats) == 1 {
			for f := range formats {
				r.Format = f
			}
		} else {
			r.Format = "mixed"
		}
		out = append(out, r)
	}
	for _, r := range out {
		if _, ok := runNumber(r.Run); !ok {
			errf("jq: error: Cannot parse '%s' as JSON\n", strings.TrimPrefix(r.Run, "r"))
			exit(2)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, _ := runNumber(out[i].Run)
		b, _ := runNumber(out[j].Run)
		return a < b
	})
	return out
}

func (r *Run) obj() obj {
	o := obj{
		{"run", r.Run}, {"issue", r.Issue}, {"kinds", r.Kinds}, {"state", r.State},
		{"results", r.Results}, {"off_chain", r.OffChain}, {"status", r.Status},
		{"status_raw", r.StatusRaw}, {"actor", r.Actor}, {"next", r.Next}, {"worker", r.Worker},
		{"request_id", r.RequestID}, {"request_marks", r.RequestMarks}, {"result_marks", r.ResultMarks},
		{"request_size", r.RequestSize}, {"requested_at", r.RequestedAt}, {"result_id", r.ResultID},
		{"result_size", r.ResultSize}, {"resulted_at", r.ResultedAt}, {"notes", r.Notes}, {"format", r.Format},
	}
	return o
}

// kb is a size in bytes as the tables show it.
func kb(p *int64) string {
	if p == nil {
		return "-"
	}
	n := *p
	if n < 1000 {
		return strconv.FormatInt(n, 10) + "b"
	}
	return fmtNum(float64(n/100)/10) + "k"
}

// pad fills a cell to its width and one space more.
func pad(s string, n int) string {
	if l := runeLen(s); l < n {
		return s + strings.Repeat(" ", n-l+1)
	}
	return s + " "
}

// cell is a value as a table cell: null and false are "-".
func cell(v interface{}) string {
	if !truthy(v) {
		return "-"
	}
	switch x := v.(type) {
	case *string:
		if x == nil {
			return "-"
		}
		return *x
	case *int64:
		if x == nil {
			return "-"
		}
		return strconv.FormatInt(*x, 10)
	}
	return jRaw(v)
}

func cols(cells []interface{}, w []int) string {
	var b strings.Builder
	for i, c := range cells {
		n := 0
		if i < len(w) {
			n = w[i]
		}
		b.WriteString(pad(cell(c), n))
	}
	return b.String()
}

// cut collapses whitespace and shortens a value to n characters, ending in ~.
func cut(p *string, n int) *string {
	if p == nil {
		return nil
	}
	s := collapseWS(*p)
	if runeLen(s) > n {
		return sp(runeSlice(s, 0, n-1) + "~")
	}
	return sp(s)
}

// heading is the first "## " line of a text outside a code fence, trimmed,
// or null.
func heading(text string) *string {
	L := linesOf(text)
	head := headsWith(L, func(l string) bool { return strings.HasPrefix(l, "## ") })
	for i, l := range L {
		if head[i] {
			return sp(trimWS(strings.TrimPrefix(l, "## ")))
		}
	}
	return nil
}

// sameText is equality up to line endings and trailing whitespace, which an
// editor or a shell capture adds or drops without changing what the text says.
func sameText(a, b string) bool {
	return trimRightWS(strings.ReplaceAll(a, "\r", "")) == trimRightWS(strings.ReplaceAll(b, "\r", ""))
}

// upstreams are the external items a body names on its "Upstream:" lines.
func upstreams(text string) []string {
	out := []string{}
	for _, l := range linesOf(text) {
		if m := upstreamRx.FindStringSubmatch(l); m != nil {
			if t := trimWS(m[1]); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}
