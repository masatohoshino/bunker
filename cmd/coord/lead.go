package main

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// lead-digest: the lead's one-screen status (skills/bunker/scripts/
// lead-digest runs it). It reads the record as items --json and show --json
// give it, and the session list of each host found here (--host-sessions,
// as the script asks; --claude-sessions and --openclaw-sessions name a file
// each instead); it writes nothing of its own, and useCache sends the writes
// queued offline as on any read. Its lines are the bytes the script's jq 1.6
// program printed.

var (
	briefOpt         bool
	claudeSessions   string
	openclawSessions string
	claudeSet        bool
	openclawSet      bool
)

// OPERATE §1: comments on one Task before its work moves to a new Task.
const leadMaxComments = 20

// Lead times are shown for this many of the most recently closed Issues.
const leadClosedN = 10

// leadFrom is where the repository was named (--repo, COORD_REPO or the
// default), as the digest says it; leadRead is set once the record is read.
var (
	leadFrom    string
	leadRead    bool
	leadBadTime bool
)

// leadExit is lead-digest's exit code for a failure: a missing default is a
// setup step, as coord reports it (2); anything else, a named repository that
// cannot be read among them, is an error (1).
func leadExit(code int) int {
	if leadBadTime { // jq's own exit when fromdateiso8601 could not read a time
		return 5
	}
	if !leadRead && leadFrom == "default" {
		return 2
	}
	return 1
}

// leadIsState says whether a label is a state label, by its ASCII words.
func leadIsState(name string) bool { return isStateWord(lword(name)) }

var leadTaskRx = regexp.MustCompile(`^#([0-9]+)-`)

// leadTaskOf is the Task number a session's name starts with (#N-), or nil.
func leadTaskOf(name interface{}) interface{} {
	s, ok := name.(string)
	if !ok {
		return nil
	}
	m := leadTaskRx.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	f, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return nil
	}
	return f
}

// jOr is jq's a // b.
func jOr(a, b interface{}) interface{} {
	if truthy(a) {
		return a
	}
	return b
}

// jStr is a string value, "" for anything else.
func jStr(v interface{}) string {
	s, _ := v.(string)
	return s
}

// leadLines is jq 1.6's gsub("\r"; "") | split("\n"): an empty string has none.
func leadLines(s string) []string {
	s = strings.ReplaceAll(s, "\r", "")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func jList(v interface{}) []interface{} {
	a, _ := v.([]interface{})
	return a
}

func jNum0(v interface{}) float64 {
	f, _ := num(v)
	return f
}

// jqCmp orders two scalars as jq does: null, false, true, numbers,
// strings. The digest compares nothing else.
func jqCmp(a, b interface{}) int {
	rank := func(v interface{}) int {
		switch x := v.(type) {
		case bool:
			if x {
				return 2
			}
			return 1
		case string:
			return 4
		}
		if _, ok := num(v); ok {
			return 3
		}
		return 0
	}
	ra, rb := rank(a), rank(b)
	switch {
	case ra != rb:
		if ra < rb {
			return -1
		}
		return 1
	case ra == 4:
		return strings.Compare(a.(string), b.(string))
	case ra == 3:
		x, _ := num(a)
		y, _ := num(b)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

// sortBy is jq's sort_by: stable, by the key's jq order.
func sortBy[T any](xs []T, key func(T) interface{}) []T {
	out := append([]T(nil), xs...)
	sort.SliceStable(out, func(i, j int) bool { return jqCmp(key(out[i]), key(out[j])) < 0 })
	return out
}

// leadSecs is an ISO 8601 time in whole seconds since the epoch, as jq's
// fromdateiso8601 reads it after dropping the fraction: time.Parse takes a
// fraction after the seconds, and Unix drops it.
func leadSecs(t interface{}) float64 {
	s, _ := t.(string)
	tm, err := time.Parse("2006-01-02T15:04:05Z", s)
	if err != nil {
		errf("jq: error (at <unknown>): date \"%s\" does not match format \"%%Y-%%m-%%dT%%H:%%M:%%SZ\"\n", s)
		leadBadTime = true
		exit(5)
	}
	return float64(tm.Unix())
}

func leadDur(s float64) string {
	h := s / 3600
	switch {
	case h < 1:
		return fmtNum(math.Floor(h*60)) + "m"
	case h < 48:
		return fmtNum(math.Floor(h)) + "h"
	}
	return fmtNum(math.Floor(h/24)) + "d"
}

// leadComment is one comment of a thread: what the digest reads of it.
type leadComment struct {
	createdAt interface{}
	body      string
	marks     []string
}

// leadHeading is a comment's "## " line outside a code fence, or its first
// line after the marker and header block.
func leadHeading(c *leadComment) string {
	if c == nil {
		return ""
	}
	l := leadLines(c.body)
	head := headsWith(l, func(x string) bool { return strings.HasPrefix(x, "## ") })
	for i, x := range l {
		if head[i] {
			return strings.TrimPrefix(x, "## ")
		}
	}
	for _, x := range l {
		if x != "" && !strings.HasPrefix(x, "<!--") && !leadHeaderLineRx.MatchString(x) {
			return x
		}
	}
	return ""
}

var leadHeaderLineRx = regexp.MustCompile(`^[A-Za-z-]+: `)
var leadMarkerRx = rx(`^<!--\s*coord:v1 `)
var leadHeaderRxs = map[string]*regexp.Regexp{}

// leadHeader is a header line of a coord note (after the marker, up to a blank
// line), or nil.
func leadHeader(c *leadComment, k string) interface{} {
	if c == nil {
		return nil
	}
	l := leadLines(c.body)
	first := ""
	if len(l) > 0 {
		first = l[0]
	}
	if !leadMarkerRx.MatchString(first) {
		return nil
	}
	l = l[1:]
	for i, x := range l {
		if blankRx.MatchString(x) {
			l = l[:i]
			break
		}
	}
	r := leadHeaderRxs[k]
	if r == nil {
		r = rx(`^` + k + `:\s*(.*?)\s*$`)
		leadHeaderRxs[k] = r
	}
	for _, x := range l {
		if m := r.FindStringSubmatch(x); m != nil {
			return m[1]
		}
	}
	return nil
}

// leadIsSession says whether a comment's heading starts with the word Session.
func leadIsSession(c *leadComment) bool { return isSession(leadHeading(c)) }

func isSession(h string) bool {
	if !strings.HasPrefix(h, "Session") {
		return false
	}
	r, _ := utf8.DecodeRuneInString(h[len("Session"):])
	return len(h) == len("Session") || !(r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r))
}

// actorCell is what follows the first "@" of an Actor, <harness>@<cell>, or nil.
func actorCell(v interface{}) interface{} {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	i := strings.Index(s, "@")
	if i < 0 || i == len(s)-1 {
		return nil
	}
	return s[i+1:]
}

func leadLast(cs []*leadComment, keep func(*leadComment) bool) *leadComment {
	for i := len(cs) - 1; i >= 0; i-- {
		if keep == nil || keep(cs[i]) {
			return cs[i]
		}
	}
	return nil
}

func leadCreated(c *leadComment) interface{} {
	if c == nil {
		return nil
	}
	return c.createdAt
}

// leadItem is one open Issue as the digest sees it.
type leadItem struct {
	n            float64
	title        interface{}
	parent       interface{}
	mission      bool
	states       []string
	state        interface{} // the first state label, or nil
	version      interface{}
	subsTotal    float64
	subsDone     float64
	subsTotalRaw interface{}
	subsDoneRaw  interface{}
	comments     float64
	last, shown  *leadComment
	created      interface{}
	holder       interface{} // the cell of the lead that claimed it
	cell         string      // the cell its Constraints aim it at, or ""
	claim        *claimEntry
	snote        *leadComment
	since        interface{}
	asked        bool
	askedAt      interface{}
	marks        []string
	nRaw         interface{}
}

func (it *leadItem) line() string {
	s := "#" + jRaw(it.nRaw)
	if truthy(it.parent) {
		s += " (in #" + jRaw(it.parent) + ")"
	}
	return s
}

func (it *leadItem) stateWord() string { return lword(jStr(it.state)) }

func (it *leadItem) turn() string {
	switch {
	case it.state == nil:
		return "agent's turn"
	case it.stateWord() == "waiting":
		return "waiting"
	}
	return "human's turn"
}

func leadIssueNum(u interface{}) interface{} {
	m := issueURLRx.FindStringSubmatch(jStr(u))
	if m == nil {
		return nil
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	return f
}

// leadItems is items --json --state open|all, read back, so the digest sees
// the record exactly as items --json gives it.
func leadItems(state string) map[string]interface{} {
	q := `select id from item where kind != 'pr' and number is not null`
	if state == "open" {
		q += ` and open = 1`
	}
	q += ` order by updated_at desc, number desc`
	rows, err := cache.db.Query(q)
	if err != nil {
		die(err.Error())
	}
	var keys []string
	for rows.Next() {
		var k string
		rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()
	m, _ := decode([]byte(itemsJSON(keys)))
	r, _ := m.(map[string]interface{})
	return r
}

// leadThread is show #N --json's comments, with their source marks.
func leadThread(n string) []*leadComment {
	cs, _ := readComments(n)
	tokenUser(true)
	out := []*leadComment{}
	for _, c := range cs {
		pc, _ := parse(c)
		m := []interface{}{}
		for _, k := range marks(pc, me) {
			m = append(m, k)
		}
		lc := &leadComment{createdAt: jGet(c, "created_at"), body: jStr(jGet(c, "body"))}
		for _, k := range m {
			lc.marks = append(lc.marks, k.(string))
		}
		out = append(out, lc)
	}
	return out
}

// leadReadJSON is the one JSON value a file holds, or false.
func leadReadJSON(p string) (interface{}, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v interface{}
	if d.Decode(&v) != nil {
		return nil, false
	}
	var rest interface{}
	if d.Decode(&rest) != io.EOF {
		return nil, false
	}
	return v, true
}

// readClaudeSessions is the list claude agents --json printed to a file,
// each session marked live when it has a process (a status); false when the
// file holds no such list.
func readClaudeSessions(p string) ([]map[string]interface{}, bool) {
	v, good := leadReadJSON(p)
	a, isA := v.([]interface{})
	if !good || !isA {
		return nil, false
	}
	sessions := []map[string]interface{}{}
	for _, e := range a {
		m, isM := e.(map[string]interface{})
		if !isM {
			return nil, false
		}
		s := map[string]interface{}{}
		for k, x := range m {
			s[k] = x
		}
		s["host"] = "claude"
		s["live"] = m["status"] != nil
		sessions = append(sessions, s)
	}
	return sessions, true
}

// readHostSessions reads the session list of each host found here, as
// lead-coord and lead-digest ask with --host-sessions: claude agents --json,
// and for the digest openclaw sessions --all-agents --json --limit all
// (every row: the CLI shows the newest 100 by default). Each goes to a
// scratch file, empty when the host gave none, read as --claude-sessions
// and --openclaw-sessions are; so no caller names the file.
func readHostSessions() {
	if briefOpt {
		return
	}
	dir, err := os.MkdirTemp("", "coord-sessions.")
	if err != nil {
		die("cannot write a scratch folder")
	}
	addScratch(dir)
	list := func(name string, arg ...string) (string, bool) {
		if _, err := exec.LookPath(name); err != nil {
			return "", false
		}
		out, err := exec.Command(name, arg...).Output()
		if err != nil {
			out = nil
		}
		p := filepath.Join(dir, name)
		return p, os.WriteFile(p, out, 0o600) == nil
	}
	if !claudeSet {
		claudeSessions, claudeSet = list("claude", "agents", "--json")
	}
	if cmdName == "lead-digest" && !openclawSet {
		openclawSessions, openclawSet = list("openclaw", "sessions", "--all-agents", "--json", "--limit", "all")
	}
}

// leadSessions are the sessions of each host read here, in one shape, and
// the note naming a host that was not read.
func leadSessions() ([]map[string]interface{}, string) {
	sessions := []map[string]interface{}{}
	var notes []string
	if briefOpt {
		return sessions, ""
	}
	if claudeSet {
		if cs, ok := readClaudeSessions(claudeSessions); ok {
			sessions = append(sessions, cs...)
		} else {
			notes = append(notes, "(claude sessions not checked: claude agents --json gave no list)")
		}
	}
	if openclawSet {
		v, good := leadReadJSON(openclawSessions)
		a, isA := jGet(v, "sessions").([]interface{})
		if good && isA {
			for _, e := range a {
				s := map[string]interface{}{"host": "openclaw", "id": jGet(e, "key"), "sessionId": jGet(e, "sessionId"),
					"name": jGet(e, "label"), "cwd": jOr(jGet(e, "spawnedCwd"), jGet(e, "spawnedWorkspaceDir")),
					"ended": jGet(e, "status"), "live": jGet(e, "status") == nil}
				sessions = append(sessions, s)
			}
		} else {
			notes = append(notes, "(openclaw sessions not checked: openclaw sessions --all-agents --json --limit all gave no list)")
		}
	}
	if !claudeSet && !openclawSet {
		notes = append(notes, "(sessions not checked: neither claude nor openclaw found)")
	}
	return sessions, strings.Join(notes, "\n")
}

func leadHasLabel(item interface{}, keep func(string) bool) bool {
	for _, l := range jList(jGet(item, "labels")) {
		if keep(jStr(jGet(l, "name"))) {
			return true
		}
	}
	return false
}

func cmdLeadDigest() {
	// One clock for the whole digest. What it reads live (the claims, the
	// page's commits) is read in the background from here, beside the
	// repository check and the sync.
	leadNow = float64(time.Now().UnixNano()) / 1e9
	if s := os.Getenv("LEAD_DIGEST_NOW"); s != "" {
		leadNow = leadSecs(s)
	}
	if local == nil {
		readBoardSoon(nil)
		if !briefOpt {
			pageSoon = make(chan pageHistory, 1)
			go func() { pageSoon <- readPage(pageSince(leadNow)) }()
		}
	}
	useCache(false)
	if !cacheOn {
		die("no cache of " + repo + " to read (GitHub cannot be reached, or answered with an error)")
	}
	state := "all"
	if briefOpt {
		state = "open"
	}
	rec := leadItems(state)
	leadRead = true
	recItems := jList(rec["items"])
	recItems = leadBoard(recItems)
	recItems = deskScope(recItems)

	// The thread of every open Issue: the state note, its date, and
	// decisions. --brief reads only those that carry a state label.
	threads := map[string][]*leadComment{}
	var order []string
	read := func(n string) {
		if _, ok := threads[n]; !ok {
			order = append(order, n)
		}
		threads[n] = leadThread(n)
	}
	for _, it := range recItems {
		if jStr(jGet(it, "state")) == "open" && jNum0(jGet(it, "comments")) > 0 &&
			(!briefOpt || leadHasLabel(it, leadIsState)) {
			read(jRaw(jGet(it, "number")))
		}
	}

	sessions, note := leadSessions()
	// A session belongs to this repository when a Session note here names it;
	// for a session named for a closed Issue, read that thread too: a worker
	// stopped after its Task closed has its note only there.
	var closedNums []interface{}
	for _, it := range recItems {
		if jStr(jGet(it, "state")) == "closed" {
			closedNums = append(closedNums, jGet(it, "number"))
		}
	}
	var named []interface{}
	for _, s := range sessions {
		t := leadTaskOf(jOr(s["name"], ""))
		if t == nil {
			continue
		}
		for _, c := range closedNums {
			if jqCmp(t, c) == 0 {
				named = append(named, t)
				break
			}
		}
	}
	named = sortBy(named, func(v interface{}) interface{} { return v })
	for i, t := range named {
		if i > 0 && jqCmp(t, named[i-1]) == 0 {
			continue
		}
		read(fmtNum(t.(float64)))
	}

	leadPrint(rec, recItems, threads, order, sessions, note)
}

func leadPrint(rec map[string]interface{}, recItems []interface{}, threads map[string][]*leadComment, order []string,
	sessions []map[string]interface{}, note string) {
	nowsec := leadNow
	sec, frac := math.Modf(nowsec)
	clock = func() time.Time { return time.Unix(int64(sec), int64(frac*1e9)) }
	today := time.Unix(int64(sec), int64(frac*1e9)).In(time.Local).Format("2006-01-02")
	age := func(t interface{}) string {
		if t == nil {
			return "-"
		}
		return leadDur(nowsec - leadSecs(t))
	}
	from := leadFrom
	allow := allowPublic()
	act := actor
	if act == "" {
		act = os.Getenv("COORD_ACTOR")
	}
	host, _ := os.Hostname()
	if i := strings.Index(host, "."); i >= 0 {
		host = host[:i]
	}
	host = asciiLower(host)
	myCell := jStr(actorCell(act))
	here := myCell
	if here == "" {
		here = host
	}
	// holderWarn is what the digest adds to a claim made on this computer.
	holderWarn := func(e *claimEntry) string {
		if e == nil || note != "" || leadCell(e.lead) != here {
			return ""
		}
		return digestHolderWarn(e, sessions)
	}

	repoName := jStr(rec["repo"])
	moved := jStr(rec["full_name"])
	if asciiLower(moved) == asciiLower(repoName) {
		moved = ""
	}
	public := rec["private"] == false && asciiLower(allow) != asciiLower(repoName)

	var closed, recent []interface{}
	var open []interface{}
	for _, it := range recItems {
		switch jStr(jGet(it, "state")) {
		case "open":
			open = append(open, it)
		case "closed":
			if leadHasLabel(it, leadIsState) {
				closed = append(closed, it)
			}
			if jGet(it, "closed_at") != nil && !leadHasLabel(it, func(n string) bool { return lword(n) == "mission" }) {
				recent = append(recent, it)
			}
		}
	}
	recent = sortBy(recent, func(v interface{}) interface{} { return jGet(v, "number") })
	recent = sortBy(recent, func(v interface{}) interface{} { return jGet(v, "closed_at") })
	for i, j := 0, len(recent)-1; i < j; i, j = i+1, j-1 {
		recent[i], recent[j] = recent[j], recent[i]
	}

	var items []*leadItem
	for _, o := range open {
		c := threads[jRaw(jGet(o, "number"))]
		it := &leadItem{nRaw: jGet(o, "number"), title: jGet(o, "title"), created: jGet(o, "created_at")}
		it.n = jNum0(it.nRaw)
		it.parent = leadIssueNum(jGet(o, "parent_issue_url"))
		it.mission = leadHasLabel(o, func(n string) bool { return lword(n) == "mission" })
		for _, l := range jList(jGet(o, "labels")) {
			if n := jStr(jGet(l, "name")); leadIsState(n) {
				it.states = append(it.states, n)
			}
		}
		if len(it.states) > 0 {
			it.state = it.states[0]
		}
		if l := leadLines(jStr(jOr(jGet(o, "body"), ""))); len(l) > 0 {
			it.version = l[0]
		}
		subs := jOr(jGet(o, "sub_issues_summary"), map[string]interface{}{"total": 0.0, "completed": 0.0})
		it.subsTotalRaw, it.subsDoneRaw = jGet(subs, "total"), jGet(subs, "completed")
		it.subsTotal, it.subsDone = jNum0(it.subsTotalRaw), jNum0(it.subsDoneRaw)
		it.comments = jNum0(jGet(o, "comments"))
		it.last = leadLast(c, nil)
		it.shown = leadLast(c, func(x *leadComment) bool { return !leadIsSession(x) })
		if it.shown == nil {
			it.shown = it.last
		}
		it.cell = taskCell(jStr(jOr(jGet(o, "body"), "")))
		if e := digestClaims[jRaw(it.nRaw)]; e != nil {
			it.claim, it.holder = e, actorCell(leadActor(e.lead))
		}
		sn := leadLast(c, func(x *leadComment) bool { return leadHeader(x, "State") != nil })
		word := strings.ReplaceAll(it.stateWord(), " ", "-")
		if it.state != nil {
			it.snote = leadLast(c, func(x *leadComment) bool { return leadHeader(x, "State") == word })
			it.since = leadCreated(it.snote)
		} else {
			it.since = jOr(leadCreated(leadLast(c, func(x *leadComment) bool {
				return leadHeader(x, "State") != nil || leadHeader(x, "Decided-by") != nil
			})), it.created)
		}
		if sn != nil && leadHeader(sn, "State") == "needs-decision" {
			// A decision after the question in the thread answers it, though
			// both may carry the same second.
			it.asked = true
			for i := len(c) - 1; i >= 0 && c[i] != sn; i-- {
				if x := c[i]; leadHeader(x, "Decided-by") != nil {
					it.asked = false
					break
				}
			}
		}
		it.askedAt = leadCreated(sn)
		for _, x := range c {
			it.marks = append(it.marks, x.marks...)
		}
		items = append(items, it)
	}
	byN := func(xs []*leadItem) []*leadItem {
		return sortBy(xs, func(x *leadItem) interface{} { return x.nRaw })
	}
	filter := func(xs []*leadItem, keep func(*leadItem) bool) []*leadItem {
		var out []*leadItem
		for _, x := range xs {
			if keep(x) {
				out = append(out, x)
			}
		}
		return out
	}
	tasks := filter(items, func(x *leadItem) bool { return x.parent != nil })

	heads := map[string]bool{}
	var bodies []string
	for _, n := range order {
		for _, c := range threads[n] {
			heads[leadHeading(c)] = true
			bodies = append(bodies, c.body)
		}
	}
	allBodies := strings.Join(bodies, "\n")
	recorded := func(s map[string]interface{}) bool {
		i, u := jOr(s["id"], ""), jOr(s["sessionId"], "")
		return (jRaw(i) != "" && heads["Session "+jRaw(i)]) || (jRaw(u) != "" && strings.Contains(allBodies, jRaw(u)))
	}
	var s []map[string]interface{}
	for _, x := range sessions {
		if recorded(x) {
			x["task"] = leadTaskOf(jOr(x["name"], ""))
			s = append(s, x)
		}
	}
	untied := len(sessions) - len(s)
	// A session's Task on another desk is open too.
	openN := map[float64]bool{}
	for _, f := range deskOpenAll {
		openN[f] = true
	}
	for _, it := range items {
		openN[it.n] = true
	}
	held := filter(tasks, func(x *leadItem) bool {
		return myCell != "" && x.holder != nil && x.holder != myCell
	})
	byName := func(xs []map[string]interface{}) []map[string]interface{} {
		return sortBy(xs, func(x map[string]interface{}) interface{} { return jOr(x["name"], "") })
	}
	idOf := func(x map[string]interface{}) (string, bool) {
		id := x["id"]
		if id == nil || id == "" {
			return "", false
		}
		return jRaw(id), true
	}

	var warn []string
	if moved != "" {
		how := "set COORD_REPO="
		if from == "--repo" {
			how = "pass --repo "
		}
		warn = append(warn, repoName+" (from "+from+") was renamed or moved to "+moved+": coord will not write through the old name; "+how+moved)
	}
	if public {
		warn = append(warn, repoName+" is public: anyone can read it and add Issues and comments, and coord will not write to it ("+docsURL+"SECURITY.md)")
	}
	if digestClaimsBad {
		warn = append(warn, "cannot read the Task claims ("+claimPrefix+"): claims are not shown")
	}
	if rec["login"] == nil && !strings.HasPrefix(repoName, "local/") {
		warn = append(warn, "comment authors not checked: cannot read the token user (gh api user)")
	}
	warn = append(warn, deskWarn...)
	if !briefOpt {
		for _, t := range byN(tasks) {
			if t.comments > leadMaxComments {
				warn = append(warn, "#"+jRaw(t.nRaw)+" has "+fmtNum(t.comments)+" comments (over "+strconv.Itoa(leadMaxComments)+")")
			}
		}
		for _, it := range byN(items) {
			if len(it.states) > 1 {
				warn = append(warn, "#"+jRaw(it.nRaw)+" has "+strconv.Itoa(len(it.states))+" state labels ("+strings.Join(it.states, ", ")+"): keep one")
			}
		}
		for _, c := range sortBy(closed, func(v interface{}) interface{} { return jGet(v, "number") }) {
			var st []string
			for _, l := range jList(jGet(c, "labels")) {
				if n := jStr(jGet(l, "name")); leadIsState(n) {
					st = append(st, n)
				}
			}
			warn = append(warn, "#"+jRaw(jGet(c, "number"))+" is closed but still has "+strings.Join(st, ", "))
		}
		// A Task closed on the web keeps its claim: free, but left behind.
		for _, c := range sortBy(recItems, func(v interface{}) interface{} { return jGet(v, "number") }) {
			if n := jRaw(jGet(c, "number")); jStr(jGet(c, "state")) == "closed" && digestClaims[n] != nil {
				warn = append(warn, "claim on closed #"+n+": coord release "+n+" --lead self")
			}
		}
		for _, it := range byN(items) {
			nd := false
			for _, st := range it.states {
				if lword(st) == "needs decision" {
					nd = true
				}
			}
			if it.asked && !nd {
				warn = append(warn, "#"+jRaw(it.nRaw)+" asked for a decision "+age(it.askedAt)+" ago and none is recorded, but has no needs-decision label")
			}
		}
	}
	for _, it := range byN(items) {
		if len(it.marks) == 0 {
			continue
		}
		ms := sortBy(it.marks, func(m string) interface{} { return m })
		var groups []string
		for i := 0; i < len(ms); {
			j := i
			for j < len(ms) && ms[j] == ms[i] {
				j++
			}
			groups = append(groups, ms[i]+" x"+strconv.Itoa(j-i))
			i = j
		}
		warn = append(warn, "#"+jRaw(it.nRaw)+" has comments to check on GitHub: "+strings.Join(groups, ", "))
	}
	permRx := regexp.MustCompile(`(?i)permission`)
	for _, x := range byName(s) {
		wf, isS := x["waitingFor"].(string)
		if !(x["live"] == true && isS && permRx.MatchString(wf)) {
			continue
		}
		l := "session " + jRaw(jOr(jOr(x["name"], x["id"]), "unnamed")) + " waits on a " + wf + ": "
		if id, ok := idOf(x); ok {
			l += "answer it in a terminal (claude attach " + id + ")"
		} else {
			l += "open it from the Claude app (session has no id)"
		}
		warn = append(warn, l)
	}

	var out []string
	p := func(ls ...string) { out = append(out, ls...) }
	setAt := func(it *leadItem) interface{} { return leadCreated(it.snote) }
	shownOf := func(it *leadItem) *leadComment {
		if it.snote != nil {
			return it.snote
		}
		return it.shown
	}
	if len(warn) > 0 {
		p("== Warnings")
		p(warn...)
		p("")
	}
	// The desks, before the cut a host makes too: the last change as an age,
	// or after a week as a date.
	if len(deskTable) > 0 {
		p("== Desks", "| desk | lead | in progress | last change |", "| --- | --- | --- | --- |")
		for _, r := range deskTable {
			last := "-"
			switch {
			case r.last == 0:
			case nowsec-r.last > 7*86400:
				last = time.Unix(int64(r.last), 0).In(time.Local).Format("2006-01-02")
			default:
				last = leadDur(nowsec - r.last)
			}
			p("| " + r.desk + " | " + r.holder + " | " + r.prog + " | " + last + " |")
		}
		p("")
	}
	// The Preferences come before the long lists, so they survive the cut a
	// host makes to the brief digest after a compaction (lead-resume).
	prefs, changes := leadPage(nowsec)
	p(prefs...)
	p("", "== Your turn (oldest first)")
	for _, it := range sortBy(filter(items, func(x *leadItem) bool {
		return x.state != nil && x.stateWord() != "waiting" &&
			(!deskOthersClaim[jRaw(x.nRaw)] || holderWarn(x.claim) == digestNotLive)
	}),
		func(x *leadItem) interface{} { return jOr(setAt(x), "") }) {
		p(it.line() + "  " + jStr(it.state) + "  " + jRaw(it.title) + "\n    since " + age(setAt(it)) + ": " + leadHeading(shownOf(it)))
	}
	p("", "== Waiting, due by "+today)
	dateRx := regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)
	due := func(it *leadItem) interface{} {
		ds := dateRx.FindAllString(leadHeading(it.snote), -1)
		if len(ds) == 0 {
			return nil
		}
		return ds[len(ds)-1]
	}
	waiting := filter(items, func(x *leadItem) bool {
		if x.state == nil || x.stateWord() != "waiting" {
			return false
		}
		d := due(x)
		return d == nil || d.(string) <= today
	})
	for _, it := range sortBy(waiting, func(x *leadItem) interface{} { return jOr(due(x), "") }) {
		l := it.line() + "  " + jStr(it.state) + "  " + jRaw(jOr(due(it), "no date in its note")) + "  " + jRaw(it.title)
		if h := leadHeading(shownOf(it)); h != "" {
			l += "\n    " + h
		}
		p(l)
	}
	if len(changes) > 0 {
		p("")
		p(changes...)
	}
	if !briefOpt {
		p("", "== Close candidates (Missions with no state and every Task closed)")
		for _, it := range byN(filter(items, func(x *leadItem) bool {
			return x.mission && x.state == nil && x.subsTotal > 0 && x.subsDone >= x.subsTotal
		})) {
			p("#" + jRaw(it.nRaw) + "  tasks " + jRaw(it.subsDoneRaw) + "/" + jRaw(it.subsTotalRaw) + "  " + jRaw(it.title))
		}
		p("", "== Flow (open Issues that are not Missions; time in their state now)")
		work := filter(items, func(x *leadItem) bool { return !x.mission })
		type ts struct {
			n interface{}
			s float64
		}
		median := func(t []ts) ts { return t[int(math.Floor(float64(len(t)-1)/2))] }
		for _, k := range []string{"agent's turn", "human's turn", "waiting"} {
			g := filter(work, func(x *leadItem) bool { return x.turn() == k })
			var t []ts
			for _, x := range g {
				if x.since != nil {
					t = append(t, ts{x.nRaw, nowsec - leadSecs(x.since)})
				}
			}
			t = sortBy(t, func(x ts) interface{} { return x.s })
			l := runeSlice(k+"            ", 0, 12) + "  " + strconv.Itoa(len(g))
			if len(t) > 0 {
				l += "  median " + leadDur(median(t).s) + "  longest " + leadDur(t[len(t)-1].s) + " #" + jRaw(t[len(t)-1].n)
			}
			if len(g) > len(t) {
				l += "  (" + strconv.Itoa(len(g)-len(t)) + " with no state note)"
			}
			if k == "agent's turn" {
				liveN := 0
				for _, x := range g {
					for _, ss := range s {
						if ss["live"] == true && jqCmp(ss["task"], x.nRaw) == 0 {
							liveN++
							break
						}
					}
				}
				l += "  with a live session " + strconv.Itoa(liveN)
			}
			p(l)
		}
		completed := func(v interface{}) bool {
			r := jGet(v, "state_reason")
			return r == nil || r == "completed"
		}
		var week []interface{}
		for _, r := range recent {
			if leadSecs(jGet(r, "closed_at")) > nowsec-7*86400 {
				week = append(week, r)
			}
		}
		last := recent
		if len(last) > leadClosedN {
			last = last[:leadClosedN]
		}
		var lt []ts
		for _, r := range last {
			if completed(r) {
				lt = append(lt, ts{jGet(r, "number"), leadSecs(jGet(r, "closed_at")) - leadSecs(jGet(r, "created_at"))})
			}
		}
		lt = sortBy(lt, func(x ts) interface{} { return x.s })
		wc := 0
		for _, r := range week {
			if completed(r) {
				wc++
			}
		}
		l := "closed        " + strconv.Itoa(wc) + " completed, " + strconv.Itoa(len(week)-wc) + " not completed in the last 7 days"
		if len(lt) > 0 {
			l += "; lead time of the " + strconv.Itoa(len(lt)) + " completed among the last " + strconv.Itoa(len(last)) + ":" +
				" median " + leadDur(median(lt).s) + "  longest " + leadDur(lt[len(lt)-1].s) + " #" + jRaw(lt[len(lt)-1].n)
		}
		p(l)
		for _, r := range last {
			l := "  #" + jRaw(jGet(r, "number")) + "  took " + leadDur(leadSecs(jGet(r, "closed_at"))-leadSecs(jGet(r, "created_at"))) +
				"  closed " + age(jGet(r, "closed_at")) + " ago"
			if !completed(r) {
				l += "  (" + strings.ReplaceAll(jStr(jGet(r, "state_reason")), "_", " ") + ")"
			}
			p(l + "  " + jRaw(jGet(r, "title")))
		}
		p("", "== Missions in "+repoName)
		for _, it := range byN(filter(items, func(x *leadItem) bool { return x.mission })) {
			v := "null"
			if it.version != nil {
				v = runeSlice(it.version.(string), 0, 24)
			}
			l := "#" + jRaw(it.nRaw) + "  " + v + "  tasks " + jRaw(it.subsDoneRaw) + "/" + jRaw(it.subsTotalRaw) + "  " +
				jRaw(jOr(it.state, "-")) + "  " + jRaw(it.title)
			switch c := "\n    " + jRaw(it.subsTotalRaw) + " of " + strconv.Itoa(missionCap) + " Tasks, closed ones included: "; {
			case it.subsTotal >= missionCap:
				l += c + "the Mission has no place left, and a new Task needs a successor Mission."
			case it.subsTotal >= missionAsk:
				l += c + "can the rest of the work still meet Done when? If the goal has grown, propose a successor Mission."
			}
			p(l)
		}
		if missionsOpt != "" {
			p("other Missions: " + strconv.Itoa(digestOthers))
		}
		p("", "== Open tasks")
		lastAt := func(it *leadItem) interface{} { return leadCreated(it.last) }
		// This lead's own Tasks first, then those another lead holds, then
		// the free ones: aimed at this cell, at none, at another (marked).
		me := ""
		if _, sid, _ := hostSession(); sid != "" && act != "" {
			me = act + "/" + sid
		}
		group := func(it *leadItem) interface{} {
			switch {
			case it.claim != nil && it.claim.lead == me:
				return 0
			case it.claim != nil:
				return 1
			case it.cell == here:
				return 2
			case it.cell == "":
				return 3
			}
			return 4
		}
		for _, it := range sortBy(byN(tasks), group) {
			l := it.line() + "  " + jRaw(jOr(it.state, "-")) + "  " + age(it.since) + " in state  open " + age(it.created) +
				"  last " + age(lastAt(it)) + "  " + jRaw(it.title)
			if e := it.claim; e != nil {
				l += "\n    " + digestHolder(e, sessions)
				l += holderWarn(e)
			} else if group(it) == 4 {
				l += "\n    Cell: " + it.cell
			}
			p(l)
		}
		if others := byN(filter(items, func(x *leadItem) bool { return x.parent == nil && !x.mission })); len(others) > 0 {
			p("", "== Other open issues (no parent, no mission label)")
			for _, it := range others {
				p("#" + jRaw(it.nRaw) + "  " + jRaw(jOr(it.state, "-")) + "  " + age(it.since) + " in state  open " +
					age(it.created) + "  comments " + strconv.Itoa(int(it.comments)) + "  " + jRaw(it.title))
			}
		}
		p("", "== Sessions (this machine only)")
		if note != "" {
			p(strings.Split(note, "\n")...)
		}
		for _, x := range byName(s) {
			id, hasID := idOf(x)
			name := x["name"]
			if !truthy(name) {
				if hasID {
					name = x["id"]
				} else {
					name = "unnamed"
				}
			}
			l := jRaw(name) + "  "
			switch {
			case x["host"] == "openclaw":
				if x["ended"] == nil {
					l += "no run ended"
				} else {
					l += "last run " + jRaw(x["ended"])
				}
			case x["live"] == true:
				if st := jOr(x["state"], x["status"]); st != nil {
					l += jRaw(st)
				}
			default:
				l += "exited"
			}
			if x["live"] == true && x["waitingFor"] != nil {
				l += " (" + jRaw(x["waitingFor"]) + ")"
			}
			if !hasID {
				id = "no id"
			}
			cwd := ""
			if parts := leadSplit(jStr(jOr(x["cwd"], "")), "/"); len(parts) > 0 {
				cwd = parts[len(parts)-1]
			}
			l += "  id=" + id + "  " + cwd
			if t := x["task"]; t != nil {
				if f, _ := num(t); !openN[f] {
					l += "  (task #" + jRaw(t) + " is closed)"
				}
			}
			p(l)
		}
		if untied > 0 {
			p(strconv.Itoa(untied) + " not shown: no Session note in " + repoName + " names them")
		}
		if note == "" {
			heldN := map[float64]bool{}
			for _, h := range held {
				heldN[h.n] = true
			}
			var free []float64
			for _, t := range tasks {
				if t.state != nil || heldN[t.n] {
					continue
				}
				named := false
				for _, ss := range s {
					if f, ok := num(ss["task"]); ok && f == t.n {
						named = true
					}
				}
				if !named {
					free = append(free, t.n)
				}
			}
			sort.Float64s(free)
			if len(free) > 0 {
				var ns []string
				for _, f := range free {
					ns = append(ns, "#"+fmtNum(f))
				}
				p("open tasks with no named session: " + strings.Join(ns, " "))
			}
		}
		hostRx := regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
		switch {
		case myCell == "" && hostActor() != "":
			p("(actor not set: with no actor of your own (your instructions name none), pass --actor " + actorArg(hostActor()) + ", so Tasks held elsewhere can be told apart)")
		case myCell == "" && hostRx.MatchString(host):
			p("(actor not set: pass --actor " + actorArg("<harness>@"+host) + ", the name of this computer, so Tasks held elsewhere can be told apart)")
		case myCell == "":
			p("(actor not set: pass --actor '<harness>@<the name of this computer>', so Tasks held elsewhere can be told apart)")
		default:
			if hs := byN(held); len(hs) > 0 {
				var ls []string
				for _, h := range hs {
					ls = append(ls, "#"+jRaw(h.nRaw)+" ("+jRaw(h.holder)+", last "+age(lastAt(h))+")")
				}
				p("held by other cells: " + strings.Join(ls, ", "))
			}
		}
	}
	var b strings.Builder
	for _, l := range out {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	os.Stdout.WriteString(b.String())
}

// leadPage is the digest's sections about the page, BUNKER.md:
// its Preferences section as it stands, which a lead follows without relying
// on its own memory, each line indented so that no line of the page can pass
// for a line of the digest, and, outside --brief, its Settings section in the
// same form and who changed which lines of
// the page in the last contextMaxDays days, read from the commits to that
// file (on a local record, the notes coord page-line left). That is context-check's age
// for a line: a line not changed within it carries an older date, which
// context-check reports. The page begins at the newest commit whose patch
// adds all three section headings and removes none of them (one that removes
// and adds them again rewrote the page, and its removed lines were the
// page's): older commits changed the list of entries from
// before the page, so they are not shown, and of that commit only the lines
// it added are, the lines it removed being that list.
// leadNow is the digest's time, in seconds: LEAD_DIGEST_NOW, else when
// it started.
var leadNow float64

// pageSince is when the page's history shown at nowsec begins:
// contextMaxDays before.
func pageSince(nowsec float64) string {
	return time.Unix(int64(nowsec)-contextMaxDays*86400, 0).UTC().Format(time.RFC3339)
}

// pageHistory is the page's commits since a time, newest first, and what
// each changed in the page by SHA (patches, as pagePatches keeps them);
// ok is false when the list cannot be read.
type pageHistory struct {
	list []interface{}
	details
	ok bool
}

// pageSoon is the digest's pageHistory, read in the background.
var pageSoon chan pageHistory

// readPage reads the list live, and what each commit changed from the
// commit details kept by SHA, the rest in parallel. It writes nothing.
func readPage(since string) pageHistory {
	b, ok := ghQuiet("--paginate", "repos/"+repo+"/commits?path="+pagePath+"&since="+since+"&per_page=100")
	pages, good := decodeAll(b)
	var list []interface{}
	for _, pg := range pages {
		a, isList := pg.([]interface{})
		good = good && isList
		list = append(list, a...)
	}
	if !ok || !good || len(pages) == 0 {
		return pageHistory{}
	}
	var shas []string
	for _, c := range list {
		shas = append(shas, jStr(jGet(c, "sha")))
	}
	d := readDetails(pageDetail(pagePath), shas, func(sh string) string { return "repos/" + repo + "/commits/" + sh },
		func(b []byte) (string, bool, bool) { return pagePatches(b, pagePath) })
	return pageHistory{list, d, true}
}

func leadPage(nowsec float64) (prefs, changes []string) {
	const page = pagePath
	prefs = []string{"== Preferences (" + page + ")"}
	var text string
	have := cacheOn && cache.db.QueryRow(`select text from context_entry where path = ?`, page).Scan(&text) == nil
	if lines, ok := pageSection(text, "Preferences"); !have {
		prefs = append(prefs, "(no "+page+": coord doctor names the next step)")
	} else if !ok {
		prefs = append(prefs, "("+page+" has no Preferences section yet: coord doctor names the next step)")
	} else if len(lines) == 0 {
		prefs = append(prefs, "(none)")
	} else {
		for _, l := range lines {
			if l != "" {
				l = "    " + l
			}
			prefs = append(prefs, l)
		}
	}
	if briefOpt || !have {
		return prefs, nil
	}
	// The Settings (the workers' permission mode, the model table, the proof
	// drop) follow outside --brief: a lead needs them before a launch.
	if lines, _ := pageSection(text, "Settings"); len(lines) > 0 {
		prefs = append(prefs, "", "== Settings ("+page+")")
		for _, l := range lines {
			if l != "" {
				l = "    " + l
			}
			prefs = append(prefs, l)
		}
	}
	out := []string{}
	since := pageSince(nowsec)
	out = append(out, "== Changes to the page (last "+strconv.Itoa(contextMaxDays)+" days)")
	if local != nil {
		return prefs, append(out, localPageNotes(since)...)
	}
	var r pageHistory
	if c := pageSoon; c != nil {
		pageSoon, r = nil, <-c
	} else {
		r = readPage(since)
	}
	r.keep()
	list, changed := r.list, r.got
	if !r.ok {
		return prefs, append(out, "(cannot read the commits to "+page+" from GitHub)")
	}
	if len(list) == 0 {
		return prefs, append(out, "(none)")
	}
	coRx := regexp.MustCompile(`(?im)^co-authored-by:\s*([^<\n]*?)\s*(<|$)`)
	for _, c := range list {
		sha := jStr(jGet(c, "sha"))
		who := jStr(jGet(jGet(c, "author"), "login"))
		if who == "" {
			who = jStr(jGet(jGet(jGet(c, "commit"), "author"), "name"))
		}
		var co []string
		for _, m := range coRx.FindAllStringSubmatch(jStr(jGet(jGet(c, "commit"), "message")), -1) {
			if m[1] != "" {
				co = append(co, m[1])
			}
		}
		if len(co) > 0 {
			who += " with " + strings.Join(co, ", ")
		}
		when := minute(jStr(jGet(jGet(jGet(c, "commit"), "author"), "date")))
		short := sha
		if len(short) > 7 {
			short = short[:7]
		}
		out = append(out, when+"  "+who+"  "+short)
		d, ok := changed[sha]
		var patches []string
		if !ok || json.Unmarshal([]byte(d), &patches) != nil {
			out = append(out, "    (cannot read this commit's lines from GitHub)")
			continue
		}
		var lines []string
		heads := map[string]bool{}
		dropped := false
		for _, patch := range patches {
			for _, l := range strings.Split(patch, "\n") {
				if (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && strings.TrimSpace(l[1:]) != "" {
					lines = append(lines, l)
				}
				t := strings.TrimRight(l, " \t\r")
				for _, s := range pageSections {
					if t == "+## "+s {
						heads[s] = true
					}
					if t == "-## "+s {
						dropped = true
					}
				}
			}
		}
		made := len(heads) == len(pageSections) && !dropped
		for _, l := range lines {
			if !made || strings.HasPrefix(l, "+") {
				out = append(out, "    "+l)
			}
		}
		if made {
			break
		}
	}
	return prefs, out
}

// taskCell is the cell a "Cell: <cell>" line in a Task's Constraints
// section names (a list item or a plain line), both outside a code fence,
// "" when it has none.
func taskCell(body string) string {
	in := false
	L := leadLines(body)
	fenced := fencedOf(L)
	for i, l := range L {
		if fenced[i] {
			continue
		}
		if sectionHeadRx.MatchString(l) {
			in = htext(l) == "Constraints"
		} else if m := cellLineRx.FindStringSubmatch(l); in && m != nil {
			return asciiLower(m[1])
		}
	}
	return ""
}

var cellLineRx = regexp.MustCompile(`^\s*(?:[-*]\s+)?Cell:\s*([A-Za-z0-9][A-Za-z0-9._-]*)\s*$`)

// leadSplit is jq 1.6's split: an empty string has no parts.
func leadSplit(s, sep string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, sep)
}

// localPageNotes are, on a local record, the notes coord page-line left
// since then, newest last, the history the page itself does not keep.
func localPageNotes(since string) []string {
	rows, err := cache.db.Query(`select n.at, n.actor, `+noteText("n")+`, i.number from note n join item i on i.id = n.item
		where n.at >= ? and `+noteText("n")+` like '%Page: Preferences line %' order by n.at`, since)
	if err != nil {
		return []string{"(cannot read the notes page-line left)"}
	}
	var ls []string
	for rows.Next() {
		var at, who, text string
		var n int64
		rows.Scan(&at, &who, &text, &n)
		for _, l := range linesOf(text) {
			if strings.HasPrefix(l, "Page: ") {
				ls = append(ls, minute(at)+"  "+who+"  #"+strconv.FormatInt(n, 10)+"  "+cutRunes(strings.TrimPrefix(l, "Page: "), 200))
			}
		}
	}
	rows.Close()
	const max = 10
	head := []string{}
	if len(ls) > max {
		head = append(head, "("+strconv.Itoa(len(ls))+" changes; the newest "+strconv.Itoa(max)+": coord find 'Page: Preferences' finds the rest)")
		ls = ls[len(ls)-max:]
	}
	if len(ls) == 0 {
		ls = []string{"(none by coord page-line)"}
	}
	return append(append(head, ls...), "(a local record keeps no history of the page file itself: an edit by hand shows nowhere)")
}
