package main

import (
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Task claims (docs/REFERENCE.md "Several leads"): one entry per Task a lead
// has claimed, beside the record and never in it (no Issue, label, body or
// note names a holder). On GitHub an entry is the ref refs/bunker/claims/<task>,
// at a commit on the empty tree whose message holds the entry; creating a ref
// that exists fails (HTTP 422), so of two leads claiming at once one wins. An
// entry is created or deleted, except that a takeover moves the ref forward to
// a commit on the old entry's, which fails the same way when the entry
// changed. A local record answers the same calls from tables of its own file
// (localgh.go), so one path serves both. Nothing here ends a claim by time:
// release, close, needs-decision or waiting set under the holder's id, or a
// takeover, which coord makes by itself when the session list shows the
// holder not live, or on the human's word.

const (
	emptyTree   = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	claimPrefix = "refs/bunker/claims/"
)

// leadOpt is --lead: the lead a write is made for. A lead passes self, and
// coord makes the id <actor>/<session id> from the actor it resolves
// (--actor, then COORD_ACTOR) and the session id its host gives every
// command it runs, read again at each command, so a lead never composes its
// id and the human never names it. In OpenClaw, where no variable holds it,
// the lead passes its session key (it has a ":"). A worker passes the whole
// id its launch gave it, since its own actor may be another harness's.
var leadOpt string

// leadSelf is set when --lead self was read from the host, with the host
// and, for Claude Code, a hash of its configuration directory: the session
// list a lead gives (--claude-sessions) covers that directory only.
var (
	leadSelf            bool
	leadHost, leadScope string
	claudeList          []map[string]interface{}
	claudeListRead      bool
)

// missionsOpt is the digest's --missions: the Missions the human started the
// lead for.
var missionsOpt string

// A lead id: <harness>@<cell>/<the host's session id or an OpenClaw session
// key>.
var (
	leadIDRx  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*(@[a-z0-9][a-z0-9._-]*)?/[A-Za-z0-9][A-Za-z0-9._:-]*$`)
	leadKeyRx = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(:[A-Za-z0-9._-]+)+$`)
)

func needLead() {
	if leadOpt == "" {
		die("--lead self is needed: coord reads this session's id from the host (in OpenClaw, --lead <session key>)")
	}
	checkLeadID()
}

// hostSession is this session's id as its host gives it to the commands
// the session runs, the host's name, and for Claude Code a short hash of its
// configuration directory; "" when no host gives one.
func hostSession() (host, sid, scope string) {
	switch hostHarness() {
	case "codex":
		return "codex", os.Getenv("CODEX_THREAD_ID"), ""
	case "claude-code":
		if s := os.Getenv("CLAUDE_CODE_SESSION_ID"); s != "" {
			return "claude", s, claudeScope()
		}
	}
	return "", "", ""
}

// claudeScope is a short hash of Claude Code's configuration directory: its
// session list (claude agents) shows only the sessions run under it.
func claudeScope() string {
	d := os.Getenv("CLAUDE_CONFIG_DIR")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".claude")
	}
	sum := sha256.Sum256([]byte(filepath.Clean(d)))
	return hex.EncodeToString(sum[:])[:12]
}

// checkLeadID turns --lead into the lead's id and checks it.
func checkLeadID() {
	switch {
	case leadOpt == "self":
		host, sid, scope := hostSession()
		if sid == "" {
			die("--lead self reads this session's id from the host (CLAUDE_CODE_SESSION_ID in Claude Code, CODEX_THREAD_ID in Codex), and none is set here: in OpenClaw pass --lead <your session key>; nothing written")
		}
		needActor()
		leadOpt, leadSelf, leadHost, leadScope = actor+"/"+sid, true, host, scope
	case leadKeyRx.MatchString(leadOpt):
		needActor()
		leadOpt, leadHost = actor+"/"+leadOpt, "openclaw"
	}
	if !leadIDRx.MatchString(leadOpt) {
		die("--lead must be self, or the id a launch gave, <harness>@<cell>/<session id>; got '" + leadOpt + "'")
	}
	if leadSelf && claudeSet && !claudeListRead {
		claudeList, claudeListRead = readClaudeSessions(claudeSessions)
	}
}

// leadActor is the actor part of a lead id, and leadSID the rest: the
// session id or session key.
func leadActor(id string) string {
	if i := strings.IndexByte(id, '/'); i >= 0 {
		return id[:i]
	}
	return id
}

func leadSID(id string) string { return id[strings.IndexByte(id, '/')+1:] }

// liveAs is how many live sessions in the list run under the session id
// sid, and the name of one.
func liveAs(list []map[string]interface{}, sid string) (int, string) {
	n, name := 0, ""
	for _, x := range list {
		if x["live"] == true && jStr(x["sessionId"]) == sid {
			n++
			if name == "" {
				name = jStr(x["name"])
			}
		}
	}
	return n, name
}

// whyKept says why this session (--lead self) does not take e over by
// itself, "" when it does: the holder is another Claude Code session of the
// same actor and configuration directory, the session list of that
// directory was read and shows this session live, and it shows the holder
// not live. Codex and OpenClaw cannot show a session not live, so their
// holders are always the human's to settle.
func whyKept(e *claimEntry) string {
	if !leadSelf || e.lead == leadOpt {
		return "not a session's own claim"
	}
	switch {
	case leadActor(e.lead) != leadActor(leadOpt):
		return "it is another harness's or another computer's"
	case leadHost != "claude" || e.host != "claude":
		return "this host cannot show whether a session is live"
	case e.scope != leadScope:
		return "it runs under another Claude Code configuration directory"
	case !claudeListRead:
		return "no session list was read (the lead's writes go through lead-coord, which gives it)"
	}
	if n, _ := liveAs(claudeList, leadSID(leadOpt)); n == 0 {
		return "the session list does not show this session live, so it is not this directory's"
	}
	if n, name := liveAs(claudeList, leadSID(e.lead)); n > 0 {
		if name != "" {
			return "its session is live here (" + name + ")"
		}
		return "its session is live here"
	}
	return ""
}

// notLiveWord is the Decided-by of a takeover coord makes by itself: why,
// where and when.
func notLiveWord(e *claimEntry) string {
	return "coord: " + e.lead + " not live in " + leadCell(leadOpt) + " " + time.Now().UTC().Format("2006-01-02T15:04Z")
}

func newClaim(task string) *claimEntry {
	return &claimEntry{task: task, lead: leadOpt, host: leadHost, scope: leadScope, since: time.Now().UTC().Format(time.RFC3339)}
}

// takeOver replaces e with this session's claim in one compare-and-swap: a
// commit on e's and a ref update that only moves forward, so of two sessions
// taking e over at once one wins and the other's update is refused, and the
// Task is never left without a claim. A takeover coord makes by itself
// adopts e's lead, with the ids e had adopted, so the workers launched under
// any of them write on; one on the human's word adopts none, so they stop
// at their next gated write. false when e was no longer the claim; the
// caller reads it again and follows its rule.
func takeOver(e *claimEntry, word string, adopt bool) (*claimEntry, bool) {
	on := outOn
	outOn = false // claims are beside the record: no part of a queued write
	defer func() { outOn = on }()
	ne := newClaim(e.task)
	ne.takenFrom, ne.decidedBy = e.lead, word
	for _, a := range append(append([]string{}, e.adopted...), e.lead) {
		if adopt && a != leadOpt && !ne.adopts(a) {
			ne.adopted = append(ne.adopted, a)
		}
	}
	return ne, claimReplace(e, ne)
}

// takeTries bounds how often a write reads a claim again after losing a
// takeover.
var takeTries int

func lostTakeover(n string) {
	if takeTries++; takeTries > 2 {
		die("cannot take #" + n + " over: its claim keeps changing; run this again")
	}
}

// A claimEntry is one Task's claim, or, with desk set, one desk's holder
// record: task is then the desk, and an entry with no lead says who left it
// (left) and when (since).
type claimEntry struct {
	task, sha                         string
	lead, since, takenFrom, decidedBy string
	host, scope                       string
	adopted                           []string
	desk                              bool
	left                              string
}

// ref is the entry's ref.
func (e *claimEntry) ref() string {
	if e.desk {
		return deskRefPrefix + e.task
	}
	return claimPrefix + e.task
}

// what names the entry in a message.
func (e *claimEntry) what() string {
	if e.desk {
		return "the holder of desk '" + e.task + "'"
	}
	return "the claim of #" + e.task
}

// adopts says whether a lead id writes under this claim as its holder's:
// an id a takeover coord made by itself adopted, so the workers launched
// under it write on.
func (e *claimEntry) adopts(id string) bool {
	for _, a := range e.adopted {
		if a == id {
			return true
		}
	}
	return false
}

// passes says whether this write's --lead writes under e: its holder, or,
// for a worker, an id e adopted. A lead session that had an adopted id
// (resumed after a takeover) settles it as any other.
func (e *claimEntry) passes() bool {
	return leadOpt != "" && (e.lead == leadOpt || !leadSelf && e.adopts(leadOpt))
}

func (e *claimEntry) message() string {
	m := "Task claim: #" + e.task + "\n\n"
	if e.desk {
		m = "Desk: " + e.task + "\n\n"
	}
	if e.lead != "" {
		m += "Lead: " + e.lead + "\n"
	}
	if e.left != "" {
		m += "Left: " + e.left + "\n"
	}
	m += "Since: " + e.since + "\n"
	if e.host != "" {
		m += "Host: " + e.host + "\n"
	}
	if e.scope != "" {
		m += "Scope: " + e.scope + "\n"
	}
	if e.takenFrom != "" {
		m += "Taken-from: " + e.takenFrom + "\n"
	}
	if e.decidedBy != "" {
		m += "Decided-by: " + e.decidedBy + "\n"
	}
	for _, a := range e.adopted {
		m += "Adopted: " + a + "\n"
	}
	return m
}

func parseEntry(task, sha, msg string) *claimEntry {
	e := &claimEntry{task: task, sha: sha, desk: strings.HasPrefix(msg, "Desk: ")}
	for _, l := range strings.Split(msg, "\n") {
		k, v, ok := strings.Cut(l, ": ")
		if !ok {
			continue
		}
		switch k {
		case "Lead":
			e.lead = v
		case "Since":
			e.since = v
		case "Taken-from":
			e.takenFrom = v
		case "Decided-by":
			e.decidedBy = v
		case "Host":
			e.host = v
		case "Scope":
			e.scope = v
		case "Adopted":
			e.adopted = append(e.adopted, v)
		case "Left":
			e.left = v
		}
	}
	return e
}

func claimPath(p string) string { return "repos/" + repo + "/git/" + p }

// board is what readBoard reads: claims and desks, ok, and e, gh's error
// for the first commit that could not be read, which the reader prints;
// keep stores the commit details read.
type board struct {
	claims, desks map[string]*claimEntry
	ok            bool
	e             []byte
	details
}

// boardSoon is the board, read in the background from the command's
// start, beside the repository check and the sync.
var boardSoon chan board

// readBoardSoon starts readBoard(listed) in the background; on a local
// record, which answers in this process, it reads it at once.
func readBoardSoon(listed func(tasks []string)) {
	boardSoon = make(chan board, 1)
	if local != nil {
		boardSoon <- readBoard(listed)
		return
	}
	go func() { boardSoon <- readBoard(listed) }()
}

// takeBoard is the board: the one read in the background, else read now.
// It prints gh's error, and keeps the commit details read.
func takeBoard() board {
	var b board
	if c := boardSoon; c != nil {
		boardSoon, b = nil, <-c
	} else {
		b = readBoard(nil)
	}
	os.Stderr.Write(b.e)
	b.keep()
	return b
}

// boardEntries reads every claim and every desk's holder record in one
// listing, for the digest and coord claims: Task number, and desk, to entry.
// A repository with no commit has no refs, so it has none. ok is false when
// they cannot be read, after gh's error for the first commit that could not.
func boardEntries() (claims, desks map[string]*claimEntry, ok bool) {
	b := takeBoard()
	return b.claims, b.desks, b.ok
}

// readBoard reads the board. The listing is read live; the commits it
// names come from the commit details kept by SHA, and those not kept are
// read in parallel. listed, when not nil, is given the claimed Tasks once
// the listing is read, before the commits are.
func readBoard(listed func(tasks []string)) board {
	out, e, ok := ghErr(nil, "--paginate", claimPath("matching-refs/bunker/?per_page=100"))
	if !ok {
		return board{ok: strings.Contains(string(e), "HTTP 409")}
	}
	vs, ok := decodeAll(out)
	if !ok {
		return board{}
	}
	type want struct {
		to     map[string]*claimEntry
		n, sha string
	}
	var wants []want
	var shas, tasks []string
	claims, desks := map[string]*claimEntry{}, map[string]*claimEntry{}
	for _, v := range vs {
		a, _ := v.([]interface{})
		for _, r := range a {
			ref := jStr(jGet(r, "ref"))
			sha := jStr(jGet(jGet(r, "object"), "sha"))
			to, n := claims, strings.TrimPrefix(ref, claimPrefix)
			desk := strings.HasPrefix(ref, deskRefPrefix)
			if desk {
				to, n = desks, strings.TrimPrefix(ref, deskRefPrefix)
				if !deskRx.MatchString(n) {
					continue
				}
			} else if !strings.HasPrefix(ref, claimPrefix) || !isNumber(n) {
				continue
			}
			if sha == "" {
				continue
			}
			wants = append(wants, want{to, n, sha})
			shas = append(shas, sha)
			if !desk {
				tasks = append(tasks, n)
			}
		}
	}
	if listed != nil {
		listed(tasks)
	}
	d := readDetails(refDetail, shas, func(sh string) string { return claimPath("commits/" + sh) }, commitMessage)
	for _, w := range wants {
		if a, bad := d.failed[w.sha]; bad {
			return board{e: a.e, details: d}
		}
		w.to[w.n] = parseEntry(w.n, w.sha, d.got[w.sha])
	}
	return board{claims: claims, desks: desks, ok: true, details: d}
}

func isNumber(s string) bool { return s != "" && s[0] != '0' && strings.Trim(s, "0123456789") == "" }

func entryRead(task, sha string) (*claimEntry, bool) {
	out, ok := gh(claimPath("commits/" + sha))
	if !ok {
		return nil, false
	}
	v, _ := decode(out)
	return parseEntry(task, sha, jStr(jGet(v, "message"))), true
}

// leadCell is a lead id's cell.
func leadCell(id string) string { return jStr(actorCell(leadActor(id))) }

// claimRead reads one Task's claim, nil when it has none; ok is false when
// it cannot be read.
func claimRead(task string) (*claimEntry, bool) { return refRead(claimPrefix, task) }

// claimUnreachable says the last claim read failed because GitHub could not
// be reached, not because it answered with an error.
var claimUnreachable bool

// refRead reads the entry of one ref, a claim or a desk's holder record.
func refRead(prefix, name string) (*claimEntry, bool) {
	out, e, ok := ghErr(nil, claimPath("ref/"+strings.TrimPrefix(prefix, "refs/")+name))
	claimUnreachable = !ok && offlineText(string(e))
	if !ok {
		return nil, has404(e) || strings.Contains(string(e), "HTTP 409")
	}
	v, _ := decode(out)
	return entryRead(name, jStr(jGet(jGet(v, "object"), "sha")))
}

func claimGet(task string) *claimEntry {
	c, ok := claimRead(task)
	if !ok {
		die("cannot read the claim of #" + task + " in " + repo + " (" + claimPrefix + task + "); nothing written")
	}
	return c
}

// claimCommit writes an entry's commit, on parent when it replaces one.
func claimCommit(e *claimEntry, parent string) string {
	body := obj{{"message", e.message()}, {"tree", emptyTree}}
	if parent != "" {
		body = append(body, kv{"parents", []interface{}{parent}})
	}
	out, msg, ok := ghErr([]byte(pretty(body)), "--method", "POST", claimPath("commits"), "--input", "-")
	if !ok {
		errf("%s", msg)
		if strings.Contains(string(msg), "HTTP 409") {
			die(repo + " has no commit yet, and a claim needs one: run coord doctor --fix, which adds its first files; nothing changed")
		}
		die("cannot write " + e.what() + " to " + repo + "; nothing changed")
	}
	v, _ := decode(out)
	return jStr(jGet(v, "sha"))
}

// claimCreate writes a claim; false when the Task already has one.
func claimCreate(e *claimEntry) bool {
	sha := claimCommit(e, "")
	_, msg, ok := ghErr([]byte(pretty(obj{{"ref", e.ref()}, {"sha", sha}})),
		"--method", "POST", claimPath("refs"), "--input", "-")
	if !ok {
		if strings.Contains(string(msg), "HTTP 422") {
			return false
		}
		errf("%s", msg)
		die("cannot write " + e.what() + " to " + repo + "; nothing changed")
	}
	e.sha = sha
	return true
}

// claimReplace moves a Task's claim from old to ne, only when it is still
// old: ne's commit has old's as its parent, and the ref moves only forward
// (force false), so GitHub refuses it (HTTP 422) when another claim took
// old's place. false then.
func claimReplace(old, ne *claimEntry) bool {
	sha := claimCommit(ne, old.sha)
	_, msg, ok := ghErr([]byte(pretty(obj{{"sha", sha}, {"force", false}})),
		"--method", "PATCH", claimPath(ne.ref()), "--input", "-")
	if !ok {
		if strings.Contains(string(msg), "HTTP 422") {
			return false
		}
		errf("%s", msg)
		die("cannot write " + ne.what() + " to " + repo + "; nothing changed")
	}
	ne.sha = sha
	return true
}

// claimDelete removes a Task's claim: true when it removed one, and the
// error GitHub gave when it could not. It is beside the record, so no part
// of a queued write.
func claimDelete(task string) (bool, string) { return refDelete(claimPrefix + task) }

// refDelete removes a claim or a desk's holder record, as claimDelete.
func refDelete(ref string) (bool, string) {
	on := outOn
	outOn = false
	defer func() { outOn = on }()
	_, msg, ok := ghErr(nil, "--method", "DELETE", claimPath(ref))
	if !ok {
		if strings.Contains(string(msg), "HTTP 422") || has404(msg) {
			return false, ""
		}
		return false, firstLine(string(msg))
	}
	return true, ""
}

// releaseNow is coord release's delete, which exits on an error.
func releaseNow(task string) {
	if _, msg := claimDelete(task); msg != "" {
		die("cannot remove the claim of #" + task + " in " + repo + " (" + msg + ")")
	}
}

func isMission(issue map[string]interface{}) bool {
	for _, n := range labelNames(issue) {
		if lword(n) == "mission" {
			return true
		}
	}
	return false
}

func isClosed(issue map[string]interface{}) bool { return jStr(issue["state"]) == "closed" }

// readIssue reads one Issue, nil when it cannot be read.
func readIssue(n string) map[string]interface{} {
	return issueOf(ghQuiet(issuePath(n)))
}

func issuePath(n string) string { return "repos/" + repo + "/issues/" + n }

// issueOf is an Issue read from GitHub, nil when it could not be.
func issueOf(out []byte, ok bool) map[string]interface{} {
	if !ok {
		return nil
	}
	v, _ := decode(out)
	m, _ := v.(map[string]interface{})
	return m
}

// minute shows a time for a reader: this computer's local time to the
// minute with its offset, and how long before now it was ("2026-12-16 02:03
// +09:00, 1 min ago"). A date in UTC misled: a claim a minute old, dated the
// day before in UTC, read as yesterday's; the offset keeps a time copied
// into a note true on another computer. Machine-read output (--json,
// export) keeps the record's time.
func minute(t string) string {
	p, err := time.Parse(time.RFC3339, t)
	if err != nil {
		if t == "" {
			return "unknown"
		}
		return t
	}
	return p.In(time.Local).Format("2006-01-02 15:04 -07:00") + ", " + ago(p, clock())
}

// clock is now; the lead digest sets it to LEAD_DIGEST_NOW when given.
var clock = time.Now

// ago says how long before now p was: "under 1 min ago", "7 min ago",
// "3 h ago", "2 days ago".
func ago(p, now time.Time) string {
	d := now.Sub(p)
	switch {
	case d < -time.Minute:
		return "ahead of this computer's clock"
	case d < time.Minute:
		return "under 1 min ago"
	case d < time.Hour:
		return strconv.Itoa(int(d/time.Minute)) + " min ago"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d/time.Hour)) + " h ago"
	}
	return strconv.Itoa(int(d/(24*time.Hour))) + " days ago"
}

func heldBy(e *claimEntry) string { return "claimed by " + e.lead + " since " + minute(e.since) }

// The gate: a write armGate arms, to a Task another lead has claimed, stops
// before anything is written. It runs at the write's first call to GitHub
// after the visibility check, where the command's own refusals have run, so
// an offline write queues (exit 5) as before and is checked again when sent.
// It reads that Issue's own claim, once, and the Issue only before it
// refuses: a closed Task's claim counts as free. A Mission is never claimed,
// so it is never gated.
var (
	gateArmed, gateDone bool
	gateClaim           *claimEntry // the claim the gate let the write through, or nil
)

func leadGate() {
	issue := arg(0)
	if !isNumber(issue) {
		return
	}
	// The writer's own claim passes before its scope is checked, so a Task
	// whose Mission moved is still finished by its holder.
	var it map[string]interface{}
	var e *claimEntry
	if !deskOnly {
		if e = claimGet(issue); e != nil && e.passes() {
			gateClaim = e
			return
		}
	}
	if deskArmed {
		if it = gateRead(issue); it == nil {
			die("cannot read #" + issue + " to check its desk; nothing written")
		}
		if why := deskWhy(issue, it, "nothing written"); why != "" {
			if deskOnly {
				e = claimGet(issue)
			}
			if e == nil || !e.passes() {
				deskRefuse(why)
			}
		}
		if deskOnly {
			return
		}
	}
	if gateClaim = e; e == nil {
		return
	}
	if it == nil {
		it = gateRead(issue)
	}
	if it == nil {
		die("cannot read #" + issue + " to check its claim; nothing written")
	}
	if isClosed(it) {
		return
	}
	why := ""
	if leadSelf {
		if why = whyKept(e); why == "" {
			now, ok := takeOver(e, notLiveWord(e), true)
			if ok {
				gateClaim = now
				errf("coord: took #%s over from %s (%s); its workers write on\n", issue, e.lead, now.decidedBy)
				return
			}
			lostTakeover(issue)
			leadGate()
			return
		}
	}
	refuseHeld(issue, it, e, "nothing written", why)
}

// gateIssue is the Task coord done read just before its gate, which the
// gate takes instead of reading it again.
var gateIssue map[string]interface{}

func gateRead(n string) map[string]interface{} {
	if gateIssue != nil {
		return gateIssue
	}
	return readIssue(n)
}

// releaseDone removes the claim when coord close has closed the Task, or
// when its holder, or a worker under its id, has set needs-decision or
// waiting: the work stopped and the next turn is another's. The session
// that takes the work up again claims again. Only a write the gate let
// through gets here, so the claim is the writer's, or the Task is closed; a
// state ends it only when it is still the claim the gate read. The release
// is a plain delete after that read, so a takeover in between is removed
// too: the new holder sees it and claims again. The write is done by now,
// so a release that fails only warns.
func releaseDone(issue, why string) {
	e := gateClaim
	if e == nil {
		return
	}
	if why != "it is closed" {
		now, ok := claimRead(issue)
		if !ok {
			claimStays(issue, "cannot read it again")
			return
		}
		if now == nil || now.sha != e.sha {
			return
		}
	}
	done, msg := claimDelete(issue)
	if msg != "" {
		claimStays(issue, msg)
	} else if done {
		fmt.Printf("released #%s: %s\n", issue, why)
	}
}

// claimStays warns that a done write left its claim, naming the release to
// run under the --lead the write passed.
func claimStays(issue, why string) {
	lead := leadOpt
	if leadSelf {
		lead = "self"
	}
	errf("coord: the write to #%s is done, and its claim stays (%s): end it with coord release %s --lead %s\n", issue, why, issue, lead)
}

func noteValue(name, v string) {
	oneLine(name, v)
	noMention(name, v)
}

func cmdClaim() {
	n := arg(0)
	needIssue(n)
	needLead()
	if decidedBy != "" {
		noteValue("--decided-by", decidedBy)
	}
	it := issueJSON(n)
	if isMission(it) {
		die("#" + n + " is a Mission (🎯 mission label), and a lead claims the Task it works on: coord claim <task>; nothing changed")
	}
	if isClosed(it) {
		die("#" + n + " is closed; nothing changed")
	}
	e := claimGet(n)
	if leadWriter() && (e == nil || !e.passes()) {
		deskCheck(n, it, "not claimed")
	}
	why := ""
	if e != nil && e.lead != leadOpt && leadSelf {
		why = whyKept(e)
	}
	switch {
	case e == nil:
		if claimCreate(newClaim(n)) {
			fmt.Printf("claimed #%s as %s\n", n, leadOpt)
			return
		}
		// Another claim landed first: one wins.
		if e = claimGet(n); e == nil {
			die("cannot claim #" + n + ": run this again")
		}
		if e.lead != leadOpt {
			refuseHeld(n, it, e, "not claimed", "")
		}
		fallthrough
	case e.lead == leadOpt:
		fmt.Printf("claimed #%s already, as %s since %s\n", n, e.lead, minute(e.since))
	case leadSelf && why == "" || decidedBy != "":
		// This lead's own earlier session, or one that has ended, is taken
		// over by itself and its workers adopted; any other only on the
		// human's word, adopting none.
		auto := leadSelf && why == ""
		word := decidedBy
		if word == "" {
			word = notLiveWord(e)
		}
		now, ok := takeOver(e, word, auto)
		if !ok {
			lostTakeover(n)
			cmdClaim()
			return
		}
		if auto {
			fmt.Printf("claimed #%s as %s, taken over from %s (%s); its workers write on\n", n, leadOpt, e.lead, now.decidedBy)
			return
		}
		fmt.Printf("claimed #%s as %s, taken over from %s on the word of %s\n", n, leadOpt, e.lead, decidedBy)
	default:
		refuseHeld(n, it, e, "not claimed", why)
	}
}

func refuseHeld(n string, it map[string]interface{}, e *claimEntry, what, why string) {
	mine := ""
	if leadOpt != "" {
		mine = " (not by your --lead " + leadOpt + ")"
	}
	errf("coord: #%s is %s%s; last change %s; %s.\n", n, heldBy(e), mine, minute(jStr(it["updated_at"])), what)
	if e.takenFrom != "" && len(e.adopted) == 0 {
		// Taken over on the human's word, which adopts no id: the workers of
		// the lead it was taken from stop here.
		errf("coord: Taken over from %s on the word of %s.\n", e.takenFrom, e.decidedBy)
	}
	if why != "" {
		errf("coord: Not taken over by itself: %s.\n", why)
	}
	errf("coord: Ask the human. On their word, a lead takes it over: coord claim %s --lead self --decided-by \"<who, route, date>\". A worker passes the --lead its launch gave; when a lead asks it to go on, the id coord claims shows for this Task.\n", n)
	exit(2)
}

func cmdRelease() {
	n := arg(0)
	needIssue(n)
	needLead()
	e := claimGet(n)
	if leadWriter() && e != nil && !e.passes() {
		it := readIssue(n)
		if it == nil {
			die("cannot read #" + n + " to check its desk; nothing changed")
		}
		deskCheck(n, it, "nothing changed")
	}
	switch {
	case e == nil:
		fmt.Printf("#%s has no claim; nothing to do\n", n)
	case e.passes():
		releaseNow(n)
		fmt.Printf("released #%s\n", n)
	case leadSelf && whyKept(e) == "":
		releaseNow(n)
		fmt.Printf("released #%s, claimed by %s, whose session is not live here\n", n, e.lead)
	default:
		it := readIssue(n)
		if it != nil && isClosed(it) {
			// A closed Task's claim binds nothing, so any lead clears it.
			releaseNow(n)
			fmt.Printf("released #%s, claimed by %s: it is closed\n", n, e.lead)
			return
		}
		why := ""
		if leadSelf {
			why = whyKept(e)
		}
		refuseHeld(n, it, e, "nothing changed", why)
	}
}

// claimsIssues are the claimed Tasks, read live, beside their claims'
// commits; claimsRead is closed once they are.
var (
	claimsIssues map[string]ghAnswer
	claimsRead   chan struct{}
)

// claimsSoon starts coord claims' reads (readBoardSoon): the board, and
// each claimed Task once the listing names them.
func claimsSoon() {
	readBoardSoon(func(tasks []string) {
		claimsRead = make(chan struct{})
		get := func() {
			defer close(claimsRead)
			var paths []string
			for _, n := range tasks {
				paths = append(paths, issuePath(n))
			}
			claimsIssues = map[string]ghAnswer{}
			for i, a := range ghEach(paths) {
				claimsIssues[tasks[i]] = a
			}
		}
		if local != nil {
			get()
		} else {
			go get()
		}
	})
}

// cmdClaims lists each claim: the Task, its holder, since when, the last
// change to the Task, and whether it is closed.
func cmdClaims() {
	if boardSoon == nil {
		claimsSoon()
	}
	es, _, ok := boardEntries()
	if !ok {
		die("cannot read the claims of " + repo + " (" + claimPrefix + ")")
	}
	if claimsRead != nil {
		<-claimsRead
	}
	var ns []string
	for n := range es {
		ns = append(ns, n)
	}
	sort.Slice(ns, func(i, j int) bool {
		a, _ := strconv.Atoi(ns[i])
		b, _ := strconv.Atoi(ns[j])
		return a < b
	})
	a := []interface{}{}
	for _, n := range ns {
		e, it := es[n], issueOf(claimsIssues[n].out, claimsIssues[n].ok)
		title, last, closed := jStr(it["title"]), jStr(it["updated_at"]), it != nil && isClosed(it)
		if jsonOut {
			num, _ := strconv.Atoi(n)
			adopted := []interface{}{}
			for _, x := range e.adopted {
				adopted = append(adopted, x)
			}
			a = append(a, obj{{"task", num}, {"title", title}, {"lead", e.lead}, {"host", nz(e.host)}, {"since", e.since},
				{"adopted", adopted}, {"taken_from", nz(e.takenFrom)}, {"decided_by", nz(e.decidedBy)},
				{"last_change", nz(last)}, {"closed", closed}})
			continue
		}
		l := "#" + n + "  " + heldBy(e) + ", last change " + minute(last)
		if closed {
			l += "  (closed: free)"
		}
		fmt.Println(l + "  " + title)
	}
	if jsonOut {
		fmt.Print(pretty(a))
	} else if len(ns) == 0 {
		fmt.Println("no claims: every Task is free")
	}
}

// The Mission check-ins coord kept before 0.25.0, one ref per Mission, in the
// repository or a local record's tables below. Nothing reads them; doctor
// reports them, and with --fix deletes them, one ref at a time, and never a
// claim.
const checkinPrefix = "refs/bunker/leads/"

// checkinRefs lists them. A repository with no commit has no refs, so none;
// e is the error when they cannot be read.
func checkinRefs() (refs []string, e string) {
	out, msg, ok := ghErr(nil, "--paginate", claimPath("matching-refs/bunker/leads/?per_page=100"))
	if !ok {
		if strings.Contains(string(msg), "HTTP 409") {
			return nil, ""
		}
		return nil, firstLine(string(msg))
	}
	vs, ok := decodeAll(out)
	if !ok {
		return nil, "an answer that is not JSON"
	}
	for _, v := range vs {
		a, _ := v.([]interface{})
		for _, r := range a {
			if ref := jStr(jGet(r, "ref")); strings.HasPrefix(ref, checkinPrefix) {
				refs = append(refs, ref)
			}
		}
	}
	return refs, ""
}

// checkinRows is doctor's row for them: none when there are none, a fix row
// when --fix may delete them (they are returned), and an ask when it may not
// yet (hold says until when) or they cannot be read.
func checkinRows(hold string) []string {
	refs, e := checkinRefs()
	if e != "" {
		row("ask", "cannot read "+checkinPrefix+" ("+e+"): Mission check-ins left from before 0.25.0 are not checked")
		return nil
	}
	if len(refs) == 0 {
		return nil
	}
	t := plural(len(refs), "Mission check-in", "Mission check-ins") + " left from before 0.25.0 (" + checkinPrefix + "), which nothing reads: --fix deletes them; Task claims stay"
	if hold != "" {
		row("ask", t+" only once "+hold)
		return nil
	}
	row("fix", t)
	return refs
}

// deleteCheckins is --fix for them: each ref is deleted (one already gone
// counts as deleted), then the list is read again.
func deleteCheckins(refs []string) {
	fixes--
	for _, ref := range refs {
		if _, msg, ok := ghErr(nil, "--method", "DELETE", claimPath(ref)); !ok && !strings.Contains(string(msg), "HTTP 422") {
			row("ask", "deleting "+ref+" failed ("+firstLine(string(msg))+"); run coord doctor --fix again")
			return
		}
	}
	if left, e := checkinRefs(); e != "" || len(left) > 0 {
		row("ask", "deleted "+plural(len(refs), "Mission check-in", "Mission check-ins")+", but "+checkinPrefix+" does not read back empty; run coord doctor again")
		return
	}
	row("ok", "deleted "+plural(len(refs), "Mission check-in", "Mission check-ins")+" ("+checkinPrefix+")")
}

// Claims in a local record: three tables of its own file, outside the event
// log, answering the git calls above. A record kept before 0.25.0 may hold
// Mission check-ins under refs/bunker/leads/ there, which doctor --fix
// deletes with the commits they lead to.
const localBoardSQL = `
create table if not exists lead_commit(sha text primary key, message text not null);
create table if not exists lead_ref(ref text primary key, sha text not null);
create table if not exists lead_parent(sha text primary key, parent text not null);`

// dropCommit removes a commit no ref leads to any longer: a local record
// keeps only the claims it holds and the ones they replaced.
func dropCommit(tx *sql.Tx, sha string) error {
	if _, err := tx.Exec(`delete from lead_commit where sha = ?`, sha); err != nil {
		return err
	}
	_, err := tx.Exec(`delete from lead_parent where sha = ?`, sha)
	return err
}

func (s *store) hasBoard() bool {
	var n int
	s.db.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = 'lead_ref'`).Scan(&n)
	return n > 0
}

// boardCount is how many claims a local record holds.
func (s *store) boardCount() int {
	if !s.hasBoard() {
		return 0
	}
	var n int
	s.db.QueryRow(`select count(*) from lead_ref where ref like ? or ref like ?`, claimPrefix+"%", deskRefPrefix+"%").Scan(&n)
	return n
}

func refJSON(ref, sha string) obj {
	return obj{{"ref", ref}, {"object", obj{{"sha", sha}, {"type", "commit"}}}}
}

func (s *store) boardAnswer(r ghReq, p string) ([]byte, int) {
	switch {
	case r.method == "GET" && strings.HasPrefix(p, "matching-refs/"):
		pre := "refs/" + strings.TrimPrefix(p, "matching-refs/")
		out := []interface{}{}
		if s.hasBoard() {
			rows, err := s.db.Query(`select ref, sha from lead_ref order by ref`)
			if err != nil {
				return []byte(err.Error()), 500
			}
			defer rows.Close()
			for rows.Next() {
				var ref, sha string
				rows.Scan(&ref, &sha)
				if strings.HasPrefix(ref, pre) {
					out = append(out, refJSON(ref, sha))
				}
			}
		}
		return js(out), 0
	case r.method == "GET" && strings.HasPrefix(p, "ref/"):
		ref := "refs/" + strings.TrimPrefix(p, "ref/")
		var sha string
		if !s.hasBoard() || s.db.QueryRow(`select sha from lead_ref where ref = ?`, ref).Scan(&sha) != nil {
			return nil, 404
		}
		return js(refJSON(ref, sha)), 0
	case r.method == "GET" && strings.HasPrefix(p, "commits/"):
		sha := strings.TrimPrefix(p, "commits/")
		var msg string
		if !s.hasBoard() || s.db.QueryRow(`select message from lead_commit where sha = ?`, sha).Scan(&msg) != nil {
			return nil, 404
		}
		return js(obj{{"sha", sha}, {"message", msg}}), 0
	case r.method == "POST" && p == "commits":
		msg, _ := r.body["message"].(string)
		h := sha1.Sum([]byte(newULID() + "\n" + msg))
		sha := hex.EncodeToString(h[:])
		err := s.tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(localBoardSQL); err != nil {
				return err
			}
			if _, err := tx.Exec(`insert into lead_commit(sha, message) values(?, ?)`, sha, msg); err != nil {
				return err
			}
			if ps, _ := r.body["parents"].([]interface{}); len(ps) == 1 {
				_, err := tx.Exec(`insert into lead_parent(sha, parent) values(?, ?)`, sha, jStr(ps[0]))
				return err
			}
			return nil
		})
		if err != nil {
			return writeFailed(err)
		}
		return js(obj{{"sha", sha}, {"message", msg}}), 0
	case r.method == "POST" && p == "refs":
		ref, _ := r.body["ref"].(string)
		sha, _ := r.body["sha"].(string)
		taken := false
		err := s.tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(localBoardSQL); err != nil {
				return err
			}
			var n int
			if err := tx.QueryRow(`select count(*) from lead_ref where ref = ?`, ref).Scan(&n); err != nil || n > 0 {
				taken = n > 0
				return err
			}
			_, err := tx.Exec(`insert into lead_ref(ref, sha) values(?, ?)`, ref, sha)
			return err
		})
		if taken {
			return nil, 422
		}
		if err != nil {
			return writeFailed(err)
		}
		return js(refJSON(ref, sha)), 0
	case r.method == "DELETE" && strings.HasPrefix(p, "refs/"):
		ref := p
		var gone int64
		err := s.tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(localBoardSQL); err != nil {
				return err
			}
			var sha string
			if tx.QueryRow(`select sha from lead_ref where ref = ?`, ref).Scan(&sha) != nil {
				return nil
			}
			res, err := tx.Exec(`delete from lead_ref where ref = ?`, ref)
			if err != nil {
				return err
			}
			gone, _ = res.RowsAffected()
			// The entry goes with the entries it replaced, its parents.
			for sha != "" {
				var parent string
				tx.QueryRow(`select parent from lead_parent where sha = ?`, sha).Scan(&parent)
				if err := dropCommit(tx, sha); err != nil {
					return err
				}
				sha = parent
			}
			return nil
		})
		if err != nil {
			return writeFailed(err)
		}
		if gone == 0 {
			return nil, 422
		}
		return []byte{}, 0
	case r.method == "PATCH" && strings.HasPrefix(p, "refs/"):
		// Only forward, as GitHub with force false: the new commit's parent
		// is the commit the ref is at.
		ref := p
		sha, _ := r.body["sha"].(string)
		moved := false
		err := s.tx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(localBoardSQL); err != nil {
				return err
			}
			var at, parent string
			if tx.QueryRow(`select sha from lead_ref where ref = ?`, ref).Scan(&at) != nil ||
				tx.QueryRow(`select parent from lead_parent where sha = ?`, sha).Scan(&parent) != nil || parent != at {
				return nil
			}
			// The old commit stays, as on GitHub, where it is the new one's
			// parent: a reader that listed the ref before the move still
			// reads it. A DELETE removes the chain.
			if _, err := tx.Exec(`update lead_ref set sha = ? where ref = ?`, sha, ref); err != nil {
				return err
			}
			moved = true
			return nil
		})
		if err != nil {
			return writeFailed(err)
		}
		if !moved {
			return nil, 422
		}
		return js(refJSON(ref, sha)), 0
	}
	return nil, 404
}

// armGate makes the write's first call to GitHub after its visibility check
// read the Task's claim first (ghCall). An append cannot collide, so it is not
// gated: a note, a Run request or result, a stored file and a new Issue. A
// Session note is, since it says who works on the Task; its heading is read
// as the digest reads it. A lead's write is checked against its desk where
// it is gated, and a lead's decision note for its desk alone.
func armGate() {
	if leadOpt != "" {
		checkLeadID()
	}
	lead := leadWriter()
	switch cmdName {
	case "request", "result", "store", "issue-new":
		return
	case "note":
		h := sedTrim(key)
		if h == "" && bodyFile != "" && isFile(bodyFile) {
			h = leadHeading(&leadComment{body: string(readFile(bodyFile))})
		}
		if !isSession(h) {
			gateArmed, deskArmed, deskOnly = lead && decidedBy != "", true, true
			return
		}
	}
	gateArmed, deskArmed = true, lead
}

// What the digest knows of the claims: each entry, and, under --missions, how
// many open Missions are outside that scope.
var (
	digestClaims    map[string]*claimEntry
	digestClaimsBad bool
	// deskOthersClaim marks the items another lead claimed, which stay out
	// of this lead's turn once the digest reads desks, unless the digest
	// marks the claim's session not live here.
	deskOthersClaim = map[string]bool{}
	digestOthers    int
)

// leadBoard reads the claims for the digest and, under --missions, keeps only
// those Missions and their Tasks. The scope is what the human named, not what
// the lead has claimed.
func leadBoard(items []interface{}) []interface{} {
	scope := map[string]bool{}
	if missionsOpt != "" {
		for _, n := range strings.Split(missionsOpt, ",") {
			n = strings.TrimPrefix(strings.TrimSpace(n), "#")
			if !limitRx.MatchString(n) {
				die("--missions takes Mission numbers separated by commas, e.g. 12,30, got '" + missionsOpt + "'")
			}
			scope[n] = true
		}
	}
	es, ds, ok := boardEntries()
	if !ok {
		digestClaimsBad = true
		es, ds = map[string]*claimEntry{}, map[string]*claimEntry{}
	}
	digestClaims, digestDesks = es, ds
	if len(scope) == 0 {
		return items
	}
	var keep []interface{}
	for _, it := range items {
		n, m := jRaw(jGet(it, "number")), ""
		if leadHasLabel(it, func(l string) bool { return lword(l) == "mission" }) {
			m = n
		} else if p := leadIssueNum(jGet(it, "parent_issue_url")); p != nil {
			m = jRaw(p)
		}
		if scope[m] {
			keep = append(keep, it)
		} else if m != "" && m == n && jStr(jGet(it, "state")) == "open" {
			digestOthers++
		}
	}
	return keep
}

// digestHolder is heldBy for the digest: a claim shows its holder's actor, a
// short session id and the label the host shows for it now, which the human
// may change at any time.
func digestHolder(e *claimEntry, sessions []map[string]interface{}) string {
	sid := leadSID(e.lead)
	who := leadActor(e.lead) + "/" + runeSlice(sid, 0, 8)
	for _, x := range sessions {
		if jStr(x["sessionId"]) == sid && jStr(x["name"]) != "" {
			who += " (" + jStr(x["name"]) + ")"
			break
		}
	}
	return "claimed by " + who + " since " + minute(e.since)
}

// digestHolderWarn is what the digest adds to a claim made on this computer:
// that its holder is not live (the next claim or gated write from a lead
// here takes it over), or live in more than one process.
const digestNotLive = "; its session is not live here: the next claim or gated write from a lead session here takes it over"

func digestHolderWarn(e *claimEntry, sessions []map[string]interface{}) string {
	if e.host != "claude" || !claudeSet || e.scope != claudeScope() {
		return ""
	}
	sid := leadSID(e.lead)
	var pids []string
	for _, x := range sessions {
		if x["host"] == "claude" && x["live"] == true && jStr(x["sessionId"]) == sid {
			pid := "?"
			if x["pid"] != nil {
				pid = jRaw(x["pid"])
			}
			pids = append(pids, pid)
		}
	}
	switch {
	case len(pids) == 0:
		return digestNotLive
	case len(pids) > 1:
		return "; its session runs in " + strconv.Itoa(len(pids)) + " processes (pid " + strings.Join(pids, ", ") +
			"): stop all but one"
	}
	return ""
}

// Desks. An item is on a desk by its own label desk: <word>; a Task is on its
// Mission's. No label is no desk. A lead's scope is a set of desks, fixed when
// it starts: a lead started with no desk named (plain) covers the items on no
// desk and on every desk with no holder record; --except leaves the desks it
// names out of that; a named lead (--desk a,b) covers only the desks it named
// whose holder record names it. A desk's holder record is the ref
// refs/bunker/desks/<desk>, written as a Task claim is, in one of three
// states: none (never held, or freed), held (Lead:), or left (Left:, and no
// Lead:, which nobody picks up). Only a named lead writes one (desk-take,
// desk-drop); desk-free deletes it. A lead's write to an item its scope does
// not cover is refused, naming the holder. Nothing here reads whether a
// session is live.
var (
	deskList     []string // --desk: the desks a named lead holds
	exceptList   []string // --except: the desks a plain lead leaves out
	deskSet      bool
	exceptSet    bool
	toOpt        string // desk-move's --to
	toSet        bool
	deskArmed    bool // the gate checks the scope first
	deskOnly     bool // and only the scope: a decision note
	deskWarn     []string
	deskTable    []deskRow // the digest's == Desks rows
	deskAnyLabel bool      // some item carries a desk label
	deskOpenAll  []float64 // the open items on every desk, for the Sessions
	digestDesks  map[string]*claimEntry
	deskHeld     = map[string]*claimEntry{} // the holder records this command read
	deskHeldRead = map[string]bool{}
)

const deskRefPrefix = "refs/bunker/desks/"

var deskRx = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

const deskPrefix = "desk:"

func deskLabel(w string) string { return deskPrefix + " " + w }

// deskWord checks a desk named on the command line; none is no desk.
func deskWord(opt, v string) string {
	if v == "none" {
		return ""
	}
	if !deskRx.MatchString(v) {
		die(opt + " takes a desk: up to 32 of a-z, 0-9 and -, or none; got '" + v + "'")
	}
	return v
}

// deskWords checks desks named as a comma list (--desk, --except), or as
// arguments, each once.
func deskWords(opt string, vs ...string) []string {
	var out []string
	for _, v := range vs {
		for _, w := range strings.Split(v, ",") {
			if w = strings.TrimSpace(w); !deskRx.MatchString(w) {
				die(opt + " takes desks, each up to 32 of a-z, 0-9 and -, separated by commas; got '" + v + "'")
			}
			if !inList(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}

func inList(l []string, w string) bool {
	for _, x := range l {
		if x == w {
			return true
		}
	}
	return false
}

// desksText names desks in a message: desk 'a', or desks 'a', 'b'.
func desksText(ds []string) string {
	t := "desk '"
	if len(ds) > 1 {
		t = "desks '"
	}
	return t + strings.Join(ds, "', '") + "'"
}

// labelDesks are the words of the desk labels among names.
func labelDesks(names []string) []string {
	var out []string
	for _, l := range names {
		if strings.HasPrefix(l, deskPrefix) {
			if w := strings.TrimSpace(l[len(deskPrefix):]); w != "" {
				out = append(out, w)
			}
		}
	}
	return out
}

func showDesk(w string) string {
	if w == "" {
		return "no desk"
	}
	return "desk '" + w + "'"
}

// ownDesk is an item's own desk. Two stop the command: a move left half done.
func ownDesk(n string, it map[string]interface{}) string {
	ds := labelDesks(labelNames(it))
	switch len(ds) {
	case 0:
		return ""
	case 1:
		return ds[0]
	}
	errf("coord: #%s has two desks (%s); finish the move: coord desk-move %s --to <the one it is on>\n", n, strings.Join(ds, ", "), n)
	exit(2)
	return ""
}

// itemDesk is an item's desk and the item that carries it: a Task's
// Mission, read live.
func itemDesk(n string, it map[string]interface{}, what string) (string, string) {
	if p := leadIssueNum(jGet(it, "parent_issue_url")); p != nil {
		m := jRaw(p)
		pit := readIssue(m)
		if pit == nil {
			die("cannot read Mission #" + m + " of #" + n + " to check its desk; " + what)
		}
		return ownDesk(m, pit), m
	}
	return ownDesk(n, it), n
}

// leadWriter says the writer is a lead, the one kind of writer a scope
// binds: --lead self, an OpenClaw session key, the full id of this very
// session, or any --desk or --except. A worker passes its lead's id from
// another session, so its writes read nothing more. checkLeadID has run.
func leadWriter() bool {
	if leadSelf || leadHost == "openclaw" || deskSet || exceptSet {
		return true
	}
	if leadOpt == "" {
		return false
	}
	_, sid, _ := hostSession()
	return sid != "" && leadSID(leadOpt) == sid
}

// deskHolder reads a desk's holder record, once a command; nil when it has
// none. One that cannot be read stops the command.
func deskHolder(d, what string) *claimEntry {
	if !deskHeldRead[d] {
		e, ok := refRead(deskRefPrefix, d)
		if !ok {
			die("cannot read the holder of desk '" + d + "' (" + deskRefPrefix + d + "); " + what)
		}
		if e != nil {
			e.desk = true
		}
		deskHeld[d], deskHeldRead[d] = e, true
	}
	return deskHeld[d]
}

// holderText says who holds a desk, or who left it.
func holderText(e *claimEntry) string {
	if e.lead == "" {
		return "which no lead holds (left by " + e.left + " at " + minute(e.since) + ")"
	}
	return "held by " + e.lead + " since " + minute(e.since)
}

// deskWhy is the refusal of a lead's write to item n when its scope does not
// cover it, "" when it does. A plain lead reads nothing more for an item on
// no desk.
func deskWhy(n string, it map[string]interface{}, what string) string {
	if isClosed(it) {
		return ""
	}
	d, m := itemDesk(n, it, what)
	var why, hint string
	free := "On the human's word, coord desk-free " + d + " brings it back to every lead started with no desk named."
	if deskSet {
		e := (*claimEntry)(nil)
		if inList(deskList, d) {
			e = deskHolder(d, what)
		}
		switch {
		case d == "":
			why = "outside your " + desksText(deskList)
			hint = "A lead started with no desk named covers it. On the human's word, coord desk-move " + m + " --to <one of yours> brings it to you."
		case !inList(deskList, d):
			h := deskHolder(d, what)
			why = "outside your " + desksText(deskList) + ", and no lead holds it"
			hint = "A lead started with no desk named covers it. On the human's word, " + deskTake(d) + " brings it to you."
			switch {
			case h == nil:
			case h.lead != "" && h.lead == leadOpt:
				why = "outside your " + desksText(deskList)
				hint = "You hold desk '" + d + "': if one of your desks was renamed to it, pass it in --desk."
			case h.lead == "":
				why = "outside your " + desksText(deskList) + ", and no lead holds it (left by " + h.left + " at " + minute(h.since) + ")"
				hint = "No lead covers it. On the human's word, " + deskTake(d) + " brings it to you."
			default:
				why = "outside your " + desksText(deskList) + ", and " + holderText(h)
				hint = "That lead acts on it. On the human's word, " + deskTake(d) + " brings it to you."
			}
		case e == nil:
			why = "which has no holder record"
			hint = "On the human's word, " + deskTake(d) + " makes it yours."
		case e.lead != "" && e.lead == leadOpt:
			return ""
		case e.lead == "":
			why = holderText(e)
			hint = "On the human's word, " + deskTake(d) + " makes it yours."
		default:
			why = holderText(e)
			hint = "That lead acts on it. On the human's word, " + deskTake(d) + " brings it to you."
		}
	} else {
		if d == "" {
			return ""
		}
		if inList(exceptList, d) {
			why = "outside your scope (--except " + strings.Join(exceptList, ",") + ")"
			hint = "On the human's word, leave it out of --except."
		} else {
			e := deskHolder(d, what)
			switch {
			case e == nil || e.lead != "" && e.lead == leadOpt:
				return ""
			case e.lead == "":
				why, hint = holderText(e), free
			default:
				why, hint = holderText(e), "That lead acts on it. "+free
			}
		}
	}
	via := ""
	if m != n {
		via = " through Mission #" + m
	}
	return fmt.Sprintf("coord: #%s is on %s%s, %s; %s.\ncoord: %s\n", n, showDesk(d), via, why, what, hint)
}

// deskTake is the desk-take a hint names for desk d, with this lead's
// --lead as it was given: self, an OpenClaw session key, or an id.
func deskTake(d string) string {
	l := leadOpt
	switch {
	case l == "" || leadSelf:
		l = "self"
	case leadHost == "openclaw":
		l = l[strings.Index(l, "/")+1:]
	}
	return "coord desk-take " + d + " --lead " + l
}

func deskRefuse(why string) {
	errf("%s", why)
	exit(2)
}

// deskCheck stops a lead's write to an open item its scope does not cover,
// before anything is written.
func deskCheck(n string, it map[string]interface{}, what string) {
	if why := deskWhy(n, it, what); why != "" {
		deskRefuse(why)
	}
}

// deskArgs are the desks a desk command names.
func deskArgs(usage string) []string {
	if len(args) == 0 {
		die("usage: " + usage)
	}
	return deskWords(cmdName, args...)
}

// deskTries bounds how often a desk command reads a record again after
// another write took its place.
func deskTries(d string, try int) {
	if try > 2 {
		die("cannot write the holder of desk '" + d + "': it keeps changing; run this again")
	}
}

func deskEntry(d string) *claimEntry {
	e := newClaim(d)
	e.desk = true
	return e
}

// cmdDeskTake makes this lead the holder of each desk: a desk with no
// record, or one left, and one another lead holds, which that lead learns
// at its next write there.
func cmdDeskTake() {
	ds := deskArgs("coord desk-take <desk>... --lead self|ID")
	needLead()
	for _, d := range ds {
		for try := 0; ; try++ {
			deskTries(d, try)
			e, ne := deskHolder(d, "nothing changed"), deskEntry(d)
			deskHeldRead[d] = false
			if e == nil {
				if !claimCreate(ne) {
					continue
				}
				fmt.Printf("took desk '%s' as %s\n", d, leadOpt)
			} else if e.lead == leadOpt {
				fmt.Printf("desk '%s' is yours already, as %s since %s\n", d, leadOpt, minute(e.since))
			} else {
				ne.takenFrom = e.lead
				if !claimReplace(e, ne) {
					continue
				}
				if e.lead == "" {
					fmt.Printf("took desk '%s' as %s; it was left by %s at %s\n", d, leadOpt, e.left, minute(e.since))
				} else {
					fmt.Printf("took desk '%s' as %s from %s, its holder since %s\n", d, leadOpt, e.lead, minute(e.since))
				}
			}
			break
		}
	}
}

// cmdDeskDrop leaves each desk this lead holds: its record says who left
// and when, and no lead picks it up until the human names it.
func cmdDeskDrop() {
	ds := deskArgs("coord desk-drop <desk>... --lead self|ID")
	needLead()
	for _, d := range ds {
		for try := 0; ; try++ {
			deskTries(d, try)
			e := deskHolder(d, "nothing changed")
			deskHeldRead[d] = false
			switch {
			case e == nil:
				fmt.Printf("desk '%s' has no holder; nothing to do\n", d)
			case e.lead == "":
				fmt.Printf("desk '%s' was left already, by %s at %s; nothing to do\n", d, e.left, minute(e.since))
			case e.lead != leadOpt:
				fmt.Printf("desk '%s' is held by %s since %s, not by you; nothing changed\n", d, e.lead, minute(e.since))
			default:
				ne := deskEntry(d)
				ne.lead, ne.left = "", leadOpt
				if !claimReplace(e, ne) {
					continue
				}
				fmt.Printf("left desk '%s': no lead takes it up until the human names it\n", d)
			}
			break
		}
	}
}

// cmdDeskFree deletes each desk's holder record: every plain lead covers
// the desk again.
func cmdDeskFree() {
	for _, d := range deskArgs("coord desk-free <desk>...") {
		e := deskHolder(d, "nothing changed")
		if e == nil {
			fmt.Printf("desk '%s' has no holder record; nothing to do\n", d)
			continue
		}
		if _, msg := refDelete(deskRefPrefix + d); msg != "" {
			die("cannot remove the holder of desk '" + d + "' in " + repo + " (" + msg + ")")
		}
		was := "held by " + e.lead
		if e.lead == "" {
			was = "left by " + e.left
		}
		fmt.Printf("freed desk '%s' (%s)\n", d, was)
	}
}

// cmdDeskMove puts Missions and parentless Issues on a desk, or on none. A
// Task follows its Mission and is not moved alone.
func cmdDeskMove() {
	if len(args) == 0 || toSet == (parent != "") {
		die("usage: coord desk-move <n>... --to <desk|none>, or coord desk-move <n>... --parent <mission>")
	}
	if parent != "" {
		deskAdopt()
		return
	}
	to := deskWord("--to", toOpt)
	var its []map[string]interface{}
	for i, a := range args {
		n := strings.TrimPrefix(a, "#")
		needIssue(n)
		args[i] = n
		it := issueJSON(n)
		if it["pull_request"] != nil {
			die("#" + n + " is a pull request; nothing changed")
		}
		if p := leadIssueNum(jGet(it, "parent_issue_url")); p != nil {
			die("#" + n + " is a Task of #" + jRaw(p) + ", and is on its desk: move #" + jRaw(p) + "; nothing changed")
		}
		its = append(its, it)
	}
	for i, it := range its {
		deskApply(args[i], it, to)
	}
}

// deskAdopt makes Issues with no parent Tasks of one open Mission, so they
// are on its desk: their own desk labels go. It is how an Issue that
// issue-new left with no Mission is finished. Every refusal comes before
// the first link; a rerun skips the Issues already linked.
func deskAdopt() {
	needIssue(parent)
	m := issueJSON(parent)
	switch p, _ := parentIn(m); {
	case m["pull_request"] != nil:
		die("#" + parent + " is a pull request, not a Mission; nothing changed")
	case jRaw(m["state"]) != "open":
		die("#" + parent + " is closed; a Task goes under an open Mission; nothing changed")
	case p != "":
		die("#" + parent + " is a Task of #" + p + ", not a Mission; nothing changed")
	case !anyLabelWord(jList(jGet(m, "labels")), "mission"):
		die("#" + parent + " has no 🎯 mission label, so it is not a Mission; nothing changed")
	}
	ownDesk(parent, m)
	var ns []string
	for _, a := range args {
		if n := strings.TrimPrefix(a, "#"); !inList(ns, n) {
			ns = append(ns, n)
		}
	}
	var its []map[string]interface{}
	k := 0
	for _, n := range ns {
		needIssue(n)
		it := issueJSON(n)
		p, here := parentIn(it)
		switch {
		case n == parent:
			die("#" + n + " is the Mission itself; nothing changed")
		case it["pull_request"] != nil:
			die("#" + n + " is a pull request; nothing changed")
		case !here:
			die("#" + n + " is a Task of an Issue in another repository, and an Issue has one parent; nothing changed")
		case p != "" && p != parent:
			die("#" + n + " is a Task of #" + p + ", and an Issue has one parent; nothing changed")
		case p == "" && anyLabelWord(jList(jGet(it, "labels")), "mission"):
			die("#" + n + " is a Mission, and a Mission goes under no other; nothing changed")
		case p == "":
			k++
		}
		its = append(its, it)
	}
	if full := missionFull(parent, m, k); full != "" {
		errf("coord: %s\n", full)
		errf("coord: Nothing changed; open a successor Mission and pass its number to --parent.\n")
		exit(2)
	}
	var done []string
	for i, it := range its {
		n := ns[i]
		p, _ := parentIn(it)
		linked := p == parent
		if !linked {
			if _, ok := ghSend("POST", "repos/"+repo+"/issues/"+parent+"/sub_issues", []byte(pretty(obj{{"sub_issue_id", it["id"]}}))); !ok {
				// The link may have landed; another writer may have linked
				// it elsewhere, or filled the Mission.
				if q := parentNow(n); q != parent {
					if q != "" {
						for _, d := range done {
							errf("coord: #%s is a Task of #%s now.\n", d, parent)
						}
						errf("coord: #%s is a Task of #%s, and an Issue has one parent.\n", n, q)
						exit(1)
					}
					left := []string{n}
					for j := i + 1; j < len(its); j++ {
						if q, _ := parentIn(its[j]); q == "" {
							left = append(left, ns[j])
						}
					}
					unlinked(parent, done, left, missionFull(parent, issueJSON(parent), len(left)))
				}
			} else if !subIssueListed(parent, it["number"]) {
				errf("coord: #%s does not read back as a Task of #%s; run the same command again to finish\n", n, parent)
				exit(1)
			}
		}
		// A Task is on its Mission's desk, and carries no label of its own.
		if len(labelDesks(labelNames(it))) > 0 {
			deskApply(n, it, "")
		}
		if linked {
			fmt.Printf("#%s is a Task of #%s already\n", n, parent)
		} else {
			done = append(done, n)
			fmt.Printf("#%s: no Mission -> Task of #%s\n", n, parent)
		}
	}
}

// cmdDeskRename moves every item on one desk to another, one by one as
// desk-move does, then the desk's holder record: a rerun finishes what a
// failed run left. Only open items move: a closed one keeps the desk it was
// done at.
func cmdDeskRename() {
	if len(args) != 2 {
		die("usage: coord desk-rename <old> <new>")
	}
	old, nw := deskWord("desk-rename", args[0]), deskWord("desk-rename", args[1])
	if old == "" || nw == "" || old == nw {
		die("desk-rename takes two different desks; nothing changed")
	}
	e := deskHolder(old, "nothing changed")
	if e != nil {
		if n := deskHolder(nw, "nothing changed"); n != nil && (n.lead != e.lead || n.left != e.left) {
			die("desk '" + nw + "' has a holder record of its own (" + holderText(n) + "): name another desk, or, on the human's word, coord desk-free " + nw + " first; nothing changed")
		}
	}
	var on []map[string]interface{}
	for _, v := range apiList("repos/"+repo+"/issues?state=open&labels="+uriEscape(deskLabel(old))+"&per_page=100", "cannot list the Issues in "+repo) {
		it, _ := v.(map[string]interface{})
		for _, w := range labelDesks(labelNames(it)) {
			if w == old && it["pull_request"] == nil {
				on = append(on, it)
				break
			}
		}
	}
	if len(on) == 0 && e == nil {
		fmt.Printf("no item is on desk '%s', and it has no holder record; nothing to do\n", old)
		return
	}
	for _, it := range on {
		deskApply(jRaw(it["number"]), it, nw)
	}
	if e == nil {
		return
	}
	on2 := outOn
	outOn = false // holder records are beside the record, as claims
	defer func() { outOn = on2 }()
	if deskHolder(nw, "the items moved; run the same command again to finish") == nil {
		ne := *e
		ne.task, ne.sha = nw, ""
		if !claimCreate(&ne) {
			die("desk '" + nw + "' got a holder record meanwhile; the items moved; run the same command again to finish")
		}
	}
	if _, msg := refDelete(deskRefPrefix + old); msg != "" {
		die("cannot remove the holder record of desk '" + old + "' in " + repo + " (" + msg + "); run the same command again to finish")
	}
	fmt.Printf("desk '%s' -> desk '%s': its holder record moved (%s)\n", old, nw, strings.TrimPrefix(holderText(e), "which "))
}

// deskApply adds the new desk's label, then removes every other desk label,
// then reads the labels back.
func deskApply(n string, it map[string]interface{}, to string) {
	was := labelDesks(labelNames(it))
	has := false
	var drop []string
	for _, l := range labelNames(it) {
		switch {
		case !strings.HasPrefix(l, deskPrefix):
		case to != "" && l == deskLabel(to):
			has = true
		default:
			drop = append(drop, l)
		}
	}
	if len(drop) == 0 && (has || to == "") {
		fmt.Printf("#%s is on %s already\n", n, showDesk(to))
		return
	}
	if to != "" && !has {
		if _, ok := ghSend("POST", "repos/"+repo+"/issues/"+n+"/labels", []byte(pretty(obj{{"labels", []string{deskLabel(to)}}}))); !ok {
			errf("coord: adding \"%s\" to #%s failed; run the same command again to finish\n", deskLabel(to), n)
			exit(1)
		}
	}
	for _, l := range drop {
		removeLabel(n, l)
	}
	if got := strings.Join(labelDesks(labelNames(issueJSON(n))), ", "); got != to {
		errf("coord: #%s reads back on desks [%s], not [%s]; run the same command again to finish\n", n, got, to)
		exit(1)
	}
	from := "no desk"
	if len(was) > 0 {
		from = "desk '" + strings.Join(was, "', '") + "'"
	}
	fmt.Printf("#%s: %s -> %s\n", n, from, showDesk(to))
}

// A deskRow is one line of the digest's == Desks table.
type deskRow struct {
	desk, holder, prog string
	last               float64 // seconds since the epoch; 0 when unknown
	rank               int     // 0 this lead's, 1 another lead's, 2 none
}

// digestSelf is this lead's id for the digest: --lead, or the actor and the
// session id the host gives, or, with no actor (a resume hook's environment
// may lack it), the id a desk holder record or claim gives that session;
// "" when it cannot be told, also for --lead self with no actor or session
// id, so the digest warns instead of failing.
func digestSelf() string {
	a := actor
	if a == "" {
		a = os.Getenv("COORD_ACTOR")
	}
	_, sid, _ := hostSession()
	if (leadOpt == "" || leadOpt == "self") && sid != "" && !actorRx.MatchString(a) {
		for _, m := range []map[string]*claimEntry{digestDesks, digestClaims} {
			for _, e := range m {
				if e.lead != "" && leadSID(e.lead) == sid {
					return e.lead
				}
			}
		}
	}
	switch {
	case leadOpt == "self" && (sid == "" || !actorRx.MatchString(a)):
		return ""
	case leadOpt != "":
		checkLeadID()
		return leadOpt
	case sid != "" && actorRx.MatchString(a):
		return a + "/" + sid
	}
	return ""
}

// deskSecs is a record's time in seconds, 0 when it cannot be read.
func deskSecs(s string) float64 {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return 0
	}
	return float64(t.Unix())
}

// deskScope keeps, for the digest, the items the lead's scope covers, and
// makes the == Desks table. With no desk label, no holder record and no
// --desk or --except it changes nothing and reads nothing more.
func deskScope(items []interface{}) []interface{} {
	var n int
	cache.db.QueryRow(`select count(*) from item where kind != 'pr' and labels like '%"desk:%'`).Scan(&n)
	if deskAnyLabel = n > 0; !deskAnyLabel && len(digestDesks) == 0 && !deskSet && !exceptSet {
		return items
	}
	self := digestSelf()
	// A lead that took desks and ran this without --desk (a resume hook
	// reads its last digest's flags) covers the desks its holder records
	// name, and is told of one another lead took from it.
	inferred := false
	if !deskSet && !exceptSet && missionsOpt == "" && self != "" {
		for d, e := range digestDesks {
			if e.lead == self || e.takenFrom == self {
				deskList = append(deskList, d)
			}
		}
		sort.Strings(deskList)
		deskSet, inferred = len(deskList) > 0, len(deskList) > 0
	}
	all := items
	if briefOpt {
		all = jList(leadItems("all")["items"])
	}
	own, parentOf := map[string][]string{}, map[string]string{}
	for _, it := range all {
		num := jRaw(jGet(it, "number"))
		var names []string
		for _, l := range jList(jGet(it, "labels")) {
			names = append(names, jStr(jGet(l, "name")))
		}
		own[num] = labelDesks(names)
		if jStr(jGet(it, "state")) == "open" {
			deskOpenAll = append(deskOpenAll, jNum0(jGet(it, "number")))
		}
		if len(own[num]) > 1 && jStr(jGet(it, "state")) == "open" {
			deskWarn = append(deskWarn, "#"+num+" has two desks ("+strings.Join(own[num], ", ")+"): finish the move with coord desk-move "+num+" --to <the one it is on>")
		}
		if p := leadIssueNum(jGet(it, "parent_issue_url")); p != nil {
			parentOf[num] = jRaw(p)
		}
	}
	desksOf := func(num string) []string {
		if p, ok := parentOf[num]; ok {
			num = p
		}
		if len(own[num]) == 0 {
			return []string{""}
		}
		return own[num]
	}
	mine := func(d string) bool {
		e := digestDesks[d]
		return e != nil && e.lead != "" && self != "" && e.lead == self
	}
	covers := func(d string) bool {
		switch {
		case deskSet:
			return inList(deskList, d) && mine(d)
		case d == "":
			return true
		case inList(exceptList, d):
			return false
		}
		return digestDesks[d] == nil || mine(d)
	}
	type tally struct {
		open, mission, human bool
		last                 float64
	}
	count := map[string]*tally{}
	at := func(d string) *tally {
		if count[d] == nil {
			count[d] = &tally{}
		}
		return count[d]
	}
	var keep []interface{}
	for _, it := range all {
		num, open := jRaw(jGet(it, "number")), jStr(jGet(it, "state")) == "open"
		for _, d := range desksOf(num) {
			t := at(d)
			if s := deskSecs(jStr(jGet(it, "updated_at"))); s > t.last {
				t.last = s
			}
			if !open {
				continue
			}
			t.open = true
			if parentOf[num] == "" && leadHasLabel(it, func(l string) bool { return lword(l) == "mission" }) {
				t.mission = true
			}
			if leadHasLabel(it, func(l string) bool { w := lword(l); return w == "needs decision" || w == "needs action" }) {
				t.human = true
			}
		}
	}
	for _, it := range items {
		num := jRaw(jGet(it, "number"))
		if c := digestClaims[num]; c != nil && self != "" {
			if c.lead == self || c.adopts(self) {
				keep = append(keep, it)
				continue
			}
			deskOthersClaim[num] = true
		}
		for _, d := range desksOf(num) {
			if covers(d) {
				keep = append(keep, it)
				break
			}
		}
	}
	for d, e := range digestDesks {
		t := at(d)
		if s := deskSecs(e.since); s > t.last {
			t.last = s
		}
	}
	// Without its id no desk is this lead's, so the items on a held desk
	// are not shown: say so wherever a holder record exists.
	if self == "" && !digestClaimsBad && (deskSet || len(digestDesks) > 0) {
		cell := hostCell()
		if cell == "" {
			cell = "<cell>"
		}
		deskWarn = append(deskWarn, "this lead's id is not known, so no desk counts as yours: pass --lead self with --actor "+actorArg("claude-code@"+cell)+
			" ("+actorArg("codex@"+cell)+" from Codex; in OpenClaw, your session key)")
	}
	if deskSet && !digestClaimsBad {
		held := false
		for _, d := range deskList {
			held = held || mine(d)
		}
		if self != "" && !held && !inferred {
			deskWarn = append(deskWarn, "you hold none of the desks named ("+strings.Join(deskList, ",")+"), so you cover nothing: keep your --desk, tell the human in one line and wait for their word")
		}
		for _, d := range deskList {
			switch e := digestDesks[d]; {
			case e == nil:
				deskWarn = append(deskWarn, "desk '"+d+"' has no holder record, so its items are not yours: on the human's word, "+deskTake(d))
			case e.lead == "":
				deskWarn = append(deskWarn, "desk '"+d+"' was left by "+e.left+" at "+minute(e.since)+": no lead covers it until the human names it")
			case self != "" && !mine(d):
				deskWarn = append(deskWarn, "desk '"+d+"' went to "+e.lead+" at "+minute(e.since)+": it is no longer yours; tell the human in one line")
			}
		}
	}
	if !deskAnyLabel && len(digestDesks) == 0 {
		return keep
	}
	for d, t := range count {
		e := digestDesks[d]
		if !t.open && e == nil {
			continue
		}
		r := deskRow{desk: d, holder: "—", last: t.last, rank: 2}
		switch {
		case mine(d):
			r.holder, r.rank = "✅", 0
		case e != nil && e.lead != "":
			r.holder, r.rank = leadActor(e.lead), 1
		}
		switch {
		case e != nil && e.lead == "" && t.human:
			r.prog = "🙋"
		case t.mission:
			r.prog = "✅"
		}
		if d == "" {
			r.desk = "no desk"
		}
		deskTable = append(deskTable, r)
	}
	sort.SliceStable(deskTable, func(i, j int) bool {
		a, b := deskTable[i], deskTable[j]
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		if (a.desk == "no desk") != (b.desk == "no desk") {
			return b.desk == "no desk"
		}
		return a.desk < b.desk
	})
	return keep
}
