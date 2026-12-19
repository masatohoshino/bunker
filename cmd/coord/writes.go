package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// readFile reads a text file the caller named; a missing one has been
// checked first. A file that starts with a byte order mark, as Windows
// editors and PowerShell write, is read as the UTF-8 text it holds. Any
// other text that is not UTF-8 is refused, since it would be stored garbled.
func readFile(path string) []byte {
	b := readBytes(path)
	if (bytes.HasPrefix(b, []byte{0xff, 0xfe}) || bytes.HasPrefix(b, []byte{0xfe, 0xff})) && len(b)%2 != 0 {
		die(path + " is UTF-16 with an odd number of bytes, so its last character is cut off; save it again; nothing written")
	}
	t := utf8Text(b)
	if !utf8.Valid(t) {
		die(path + " is not UTF-8 text, so it would be stored garbled: save it as UTF-8, then run the same command again (Windows PowerShell's Set-Content writes the system's code page: give it -Encoding utf8, or use Out-File -Encoding utf8); nothing written")
	}
	return t
}

// readBytes reads a file the caller named as it is.
func readBytes(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		die("cannot read " + path)
	}
	return b
}

// utf8Text is b without a UTF-8 byte order mark, or b decoded from UTF-16
// when it starts with that one's.
func utf8Text(b []byte) []byte {
	le := bytes.HasPrefix(b, []byte{0xff, 0xfe})
	if !le && !bytes.HasPrefix(b, []byte{0xfe, 0xff}) {
		return bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	}
	u := make([]uint16, (len(b)-2)/2)
	for i := range u {
		hi, lo := uint16(b[2+2*i]), uint16(b[3+2*i])
		if le {
			hi, lo = lo, hi
		}
		u[i] = hi<<8 | lo
	}
	return []byte(string(utf16.Decode(u)))
}

// isFile is test -f: a regular file, through symlinks.
func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// hasMarkerFile is has_marker on a file: grep reads it line by line.
func hasMarkerFile(b []byte) bool { return hasMarker(string(b)) }

// noteBody reads a note's body file and refuses what a note cannot carry:
// what checkBody refuses, a blank file, and a header line coord writes.
func noteBody(path string) []byte {
	b := checkBody(path)
	nonblank(bodyWhere(), b)
	// coord writes the header block; a body that starts with one would get two.
	if noteHeaderRx.MatchString(strings.SplitN(string(b), "\n", 2)[0]) {
		die(bodyWhere() + " starts with a header line; coord writes the header (--actor, --decided-by), so start the body after it")
	}
	return b
}

// checkBody: a template or result body must not carry a literal marker
// anywhere: grep-based readers (and people) match it as if it were a real
// request or result.
func checkBody(path string) []byte {
	if !isFile(path) {
		die("body file not found: " + path)
	}
	b := readFile(path)
	if hasMarkerFile(b) {
		die(bodyWhere() + " contains a literal Run marker; describe the expected result instead (OPERATE §9)")
	}
	noMention(bodyWhere(), string(b))
	return b
}

var actorRx = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*(@[a-z0-9][a-z0-9._-]*)?$`)

func needActor() {
	if actor == "" {
		actor = os.Getenv("COORD_ACTOR")
	}
	h, own := hostCell(), hostActor()
	switch {
	case own != "" && (actor == "" || !actorRx.MatchString(actor)):
		die("--actor (or COORD_ACTOR) must name the writer as <harness>@<cell>: here, --actor " + actorArg(own))
	case h != "" && (actor == "" || !actorRx.MatchString(actor)):
		die("--actor (or COORD_ACTOR) must name the writer as <harness>@<cell>, the cell being this computer's name: here, --actor " + actorArg("claude-code@"+h) + " from Claude Code (" + actorArg("codex@"+h) + " from Codex; from any other agent, its own name in lowercase before @" + h + ")")
	case !actorRx.MatchString(actor):
		die("--actor (or COORD_ACTOR) must name the writer, e.g. claude-code, codex, chatgpt, openclaw, human, optionally with @<instance>")
	case own != "" && replayID == "" && nearHarness(strings.SplitN(actor, "@", 2)[0], hostHarness()):
		die("--actor " + actor + " misspells this host's name: here, --actor " + actorArg(own) + "; nothing written")
	}
}

// hostHarness is the harness this command runs under, as an actor names
// it, when the host says so in the environment of the commands it runs; ""
// for any other host, which keeps its actor in its own memory. Codex run
// from a Claude Code session inherits Claude Code's variables and adds its
// own, so Codex's come first.
func hostHarness() string {
	switch {
	case os.Getenv("CODEX_THREAD_ID") != "":
		return "codex"
	case os.Getenv("CLAUDECODE") != "" || os.Getenv("CLAUDE_CODE_SESSION_ID") != "":
		return "claude-code"
	}
	return ""
}

// hostActor is this host's actor on this computer, "" when either part
// cannot be told.
// actorArg is an actor as an agent copies it onto a command line: single-
// quoted, as every shell takes it, since Codex on Windows matches no rule
// on a command with a bare word holding @. It is given only actors that
// match actorRx, which holds no quote.
func actorArg(a string) string {
	return "'" + a + "'"
}

func hostActor() string {
	if h, c := hostHarness(), hostCell(); h != "" && c != "" {
		return h + "@" + c
	}
	return ""
}

// nearHarness says whether name is a slip for the host's harness: its
// first word ("claude" for claude-code), or it spelled with other
// separators ("claudecode", "claude_code"). Any other name is the writer's
// own choice.
func nearHarness(name, harness string) bool {
	if harness == "" || name == harness {
		return false
	}
	squash := func(s string) string { return strings.NewReplacer("-", "", "_", "", ".", "").Replace(s) }
	first := strings.SplitN(harness, "-", 2)[0]
	return (first != harness && name == first) || squash(name) == squash(harness)
}

// hostCell is this computer's name as an actor's cell (OPERATE §9): the host
// name up to its first dot, in lowercase, or "" when an actor cannot carry it.
func hostCell() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	h = strings.ToLower(strings.SplitN(h, ".", 2)[0])
	if !actorRx.MatchString(h) {
		return ""
	}
	return h
}

// nonblank stops on a file with nothing but whitespace.
func nonblank(path string, b []byte) {
	if !hasNonSpace(string(b)) {
		die(path + " is empty")
	}
}

// hereString is a value as a shell here-string feeds it: with a newline.
func hereString(v string) string { return v + "\n" }

// bodyJSON is the {body: ...} a comment or an Issue edit sends.
func bodyJSON(body string) []byte {
	return []byte(pretty(obj{{"body", validUTF8([]byte(body))}}))
}

func trimNL(s string) string { return strings.TrimSuffix(s, "\n") }

// post sends a comment, then confirms it by reading it back. When the POST
// fails the outcome is uncertain: it reads before anyone retries (OPERATE §5),
// and never posts again. It returns the comment id, or the exit code of a
// failure whose message it has printed.
func post(issue, body string) (string, int) {
	b := validUTF8([]byte(body))
	// A queued comment an earlier push may have posted is looked for first.
	if t := sentText(); t != "" {
		cs, good := apiListSoft("repos/"+repo+"/issues/"+issue+"/comments?per_page=100", "cannot read Issue #"+issue+" comments in "+repo)
		for _, c := range cs {
			if s, isStr := jGet(c, "body").(string); good && isStr && trimNL(s) == trimNL(t) {
				warn("the queued comment is on #" + issue + " already as comment " + jRawOr(jGet(c, "id"), "") + "; not posting it again")
				outboxComment(c)
				return jRawOr(jGet(c, "id"), ""), 0
			}
		}
	}
	out, ok := ghSend("POST", "repos/"+repo+"/issues/"+issue+"/comments", bodyJSON(body))
	if !ok && local != nil {
		// The local record answers at once: a refused post wrote nothing.
		errf("coord: nothing written to #%s\n", issue)
		return "", 1
	}
	if !ok {
		for read := 1; read <= 2; read++ {
			if read > 1 {
				settle()
			}
			cs, good := apiListSoft("repos/"+repo+"/issues/"+issue+"/comments?per_page=100", "cannot read Issue #"+issue+" comments in "+repo)
			if !good {
				continue
			}
			id := ""
			for _, c := range cs {
				if s, isStr := jGet(c, "body").(string); isStr && trimNL(s) == trimNL(b) {
					id = jRawOr(jGet(c, "id"), "")
				}
			}
			if id != "" {
				warn("the post reported failure, but comment " + id + " holds this body; not retrying")
				for _, c := range cs {
					if jRawOr(jGet(c, "id"), "") == id {
						outboxComment(c)
					}
				}
				return id, 0
			}
		}
		// The listing can lag behind a post that did land, so absence is not proof.
		errf("coord: post failed and no matching comment is listed on #%s after two reads: nothing written, as far as GitHub shows;\n", issue)
		errf("      the listing can lag, so confirm on #%s that it is absent before posting again\n", issue)
		return "", 1
	}
	v, _ := decode(out)
	id := jRaw(jGet(v, "id"))
	back, ok := gh("repos/" + repo + "/issues/comments/" + id)
	bv, good := decode(back)
	if s, isStr := jGet(bv, "body").(string); !ok || !good || !isStr || trimNL(s) != trimNL(b) {
		errf("coord: comment %s did not read back with the posted body\n", id)
		return "", 2
	}
	outboxComment(bv)
	return id, 0
}

// mustPost is post where any failure ends the command with its code.
func mustPost(issue, body string) string {
	id, code := post(issue, body)
	if code != 0 {
		exit(code)
	}
	return id
}

// claim is the read-back after a post that claims a slot (OPERATE §5): the
// lowest comment id in a slot holds it. list gives the slot's comment ids
// ascending. Any visible lower id holds it, whether or not the listing shows
// ours yet. Ours holds only after a delayed settle re-read still shows nothing
// lower, because the listing can show ours before an earlier rival. When ours
// stays unlisted after two re-reads, the holder is ours and the slot lacks it:
// the caller warns. ok is false when a read fails.
func claim(id int64, list func() ([]int64, bool)) (holder int64, slot []int64, ok bool) {
	reads := 0
	for {
		slot, ok = list()
		if !ok {
			return 0, nil, false
		}
		if len(slot) > 0 && slot[0] < id {
			return slot[0], slot, true
		}
		if containsID(slot, id) && reads != 0 {
			return id, slot, true
		}
		if reads >= 2 {
			return id, slot, true
		}
		reads++
		settle()
	}
}

// parsedSoft is parsed comments for a check that reports a failed read
// instead of stopping.
func parsedSoft(issue string) ([]*Comment, bool) {
	cs, ok := apiListSoft("repos/"+repo+"/issues/"+issue+"/comments?per_page=100", "cannot read Issue #"+issue+" comments in "+repo)
	if !ok {
		return nil, false
	}
	return parseAll(cs), true
}

// resultIDs are the ids of the results for one Run that supersede sup (nil
// for none), ascending: the place in the Supersedes chain a new result claims.
func resultIDs(issue, run string, sup *int64) ([]int64, bool) {
	cs, ok := parsedSoft(issue)
	if !ok {
		return nil, false
	}
	ids := []int64{}
	for _, c := range cs {
		if c.Run != nil && *c.Run == run && c.Kind == "result" &&
			((sup == nil && c.Sup == nil) || (sup != nil && c.Sup != nil && *sup == *c.Sup)) {
			ids = append(ids, c.ID)
		}
	}
	sortIDs(ids)
	return ids, true
}

// requestIDs are the live request ids for one Run, ascending.
func requestIDs(issue, run string) ([]int64, bool) {
	cs, ok := parsedSoft(issue)
	if !ok {
		return nil, false
	}
	ids := []int64{}
	for _, c := range live(cs) {
		if c.Run != nil && *c.Run == run && c.Kind == "request" {
			ids = append(ids, c.ID)
		}
	}
	sortIDs(ids)
	return ids, true
}

// headerLines are a body's lines up to its first blank one.
func headerLines(b string) []string {
	var out []string
	for _, l := range strings.Split(b, "\n") {
		if !strings.ContainsFunc(l, func(r rune) bool { return !isSpace(r) }) {
			break
		}
		out = append(out, l)
	}
	return out
}

func parseID(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// rest is the slot listing after ours, which leads it.
func restAfter(slot []int64, id int64) string {
	s := idStrings(slot)
	return strings.TrimPrefix(s, strconv.FormatInt(id, 10)+" ")
}

func cmdRequest() {
	issue := arg(0)
	needIssue(issue)
	if bodyFile == "" {
		die("request needs --body-file")
	}
	b := checkBody(bodyFile)
	hdr := headerLines(string(b))
	for _, f := range strings.Fields(requestFields) {
		found := false
		for _, l := range hdr {
			if strings.HasPrefix(l, f+":") {
				found = true
			}
		}
		if !found {
			die("request header is missing '" + f + ":' (OPERATE §9)")
		}
	}
	var run string
	if runOpt != "" {
		run = normRun(runOpt)
		n := 0
		for _, c := range live(parsedComments(issue)) {
			if c.Run != nil && *c.Run == run && c.Kind == "request" {
				n++
			}
		}
		if n != 0 {
			die("Run " + run + " already has a request on #" + issue + "; use coord next-id")
		}
	} else {
		run = cmdNextID()
	}
	b = takeFiles(b)
	ids := mustPost(issue, "<!-- coord:v1 kind=request run="+run+" -->\n"+string(b))
	id := parseID(ids)
	// Two writers can allocate the same id concurrently; the read-back is the check.
	// When the listing is consistent exactly one writer holds the id. When it lags
	// past the settle re-read, a writer that sees no lower request succeeds with a
	// warning, and coord status shows any remaining collision.
	holder, slot, ok := claim(id, func() ([]int64, bool) { return requestIDs(issue, run) })
	if !ok {
		errf("coord: posted request %s on #%s as comment %s, but the collision check could not run; check coord status %s\n", run, issue, ids, issue)
		exit(4)
	}
	if holder != id {
		note := fmt.Sprintf("<!-- coord:v1 kind=note run=%s -->\nWithdraws: %s\n\n", run, ids) +
			fmt.Sprintf("Run id collision: request %d holds %s on this Issue, so duplicate request %s is withdrawn and must not be launched.\n", holder, run, ids)
		wid, code := post(issue, note)
		if code != 0 {
			errf("coord: Run id collision on #%s %s: request %d holds it, and withdrawing ours (%s) failed.\n", issue, run, holder, ids)
			errf("      Read #%s first; if no withdraw note exists, post a note for %s with \"Withdraws: %s\" (OPERATE §5).\n", issue, run, ids)
			exit(3)
		}
		errf("coord: Run id collision on #%s %s: request %d was posted first and holds it;\n", issue, run, holder)
		errf("      withdrew our request %s with note %s. Nothing was launched: request again\n", ids, wid)
		errf("      without --run, and coord allocates the next free id.\n")
		exit(3)
	}
	// Ours holds the id, so any other listed id is later.
	if containsID(slot, id) {
		if len(slot) != 1 {
			warn(fmt.Sprintf("Run id collision on #%s %s: ours (%s) was posted first and holds it; the writer of %s withdraws theirs (OPERATE §5)", issue, run, ids, restAfter(slot, id)))
		}
	} else {
		warn("request " + ids + " is not listed on #" + issue + " yet, so a Run id collision could not be ruled out; check coord status " + issue)
	}
	fmt.Printf("posted request %s on #%s: comment %s\n", run, issue, ids)
}

var statusRx = regexp.MustCompile(`^(COMPLETE|PARTIAL|BLOCKED|FAILED|SUPERSEDED)$`)

func cmdResult() {
	issue := arg(0)
	needIssue(issue)
	if arg(1) == "" {
		die("result needs a Run id")
	}
	run := normRun(arg(1))
	if bodyFile == "" {
		die("result needs --body-file")
	}
	// Each value becomes one header line, so each is matched whole.
	if !statusRx.MatchString(statusOpt) {
		die("--status must be one of: " + statuses)
	}
	needActor()
	oneLine("--next", nextOpt)
	noMention("--next", hereString(nextOpt))
	if supersedes != "" && !isDigits(supersedes) {
		die("--supersedes expects a comment id, got '" + supersedes + "'")
	}
	b := checkBody(bodyFile)
	all := parsedComments(issue)
	req := 0
	var existing []string
	for _, c := range all {
		if c.Run != nil && *c.Run == run {
			switch c.Kind {
			case "request":
				req++
			case "result":
				existing = append(existing, strconv.FormatInt(c.ID, 10))
			}
		}
	}
	tip := ""
	for _, r := range runs(live(all)) {
		if r.Run == run {
			if r.ResultID != nil {
				tip = strconv.FormatInt(*r.ResultID, 10)
			}
			break
		}
	}
	var sup *int64
	// A new result extends the Supersedes chain at its end (OPERATE §5).
	if supersedes == "" {
		if tip != "" {
			die("Run " + run + " already has result " + tip + "; append a superseding result with --supersedes " + tip + " (OPERATE §5)")
		}
		supersedes = "none"
	} else {
		ex := strings.Join(existing, " ")
		if !strings.Contains(" "+ex+" ", " "+supersedes+" ") {
			if ex == "" {
				ex = "none"
			}
			die("--supersedes " + supersedes + " is not a result of " + run + " (results: " + ex + ")")
		}
		if supersedes != tip {
			die("--supersedes " + supersedes + " is not the authoritative result of " + run + "; supersede " + tip + ", the last in its Supersedes chain (OPERATE §5)")
		}
		sup = i64(parseID(supersedes))
	}
	if req == 0 {
		warn("no request for " + run + " on #" + issue + "; this result will be an orphan")
	}
	budget := os.Getenv("COORD_RESULT_BUDGET")
	if budget == "" {
		budget = "6000"
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(budget), 10, 64); err != nil || int64(len(b)) > n {
		warn(fmt.Sprintf("result body is %d bytes; readers see the header first, keep bulky evidence in the target environment", len(b)))
	}
	next := nextOpt
	if next == "" {
		next = "none"
	}
	b = takeFiles(b)
	body := fmt.Sprintf("<!-- coord:v1 kind=result run=%s -->\nActor: %s\nStatus: %s\nSupersedes: %s\nNext: %s\n\n", run, actor, statusOpt, supersedes, next) + string(b)
	ids := mustPost(issue, body)
	id := parseID(ids)
	// Two writers can append a result for the same place in the chain at once;
	// the lowest comment id holds it, as with a Run id.
	holder, slot, ok := claim(id, func() ([]int64, bool) { return resultIDs(issue, run, sup) })
	if !ok {
		errf("coord: posted result %s on #%s as comment %s, but the concurrency check could not run; check coord status %s\n", run, issue, ids, issue)
		exit(4)
	}
	if holder != id {
		errf("coord: result %d for %s on #%s was posted first with Supersedes: %s and holds that place;\n", holder, run, issue, supersedes)
		errf("      ours (%s) stays as record, off the Supersedes chain, and is not authoritative.\n", ids)
		errf("      Read coord status %s; if ours should stand, post it again with --supersedes <the authoritative result>.\n", issue)
		exit(3)
	}
	if containsID(slot, id) {
		if len(slot) != 1 {
			warn(fmt.Sprintf("result %s for %s on #%s also claims Supersedes: %s; ours (%s) holds, and theirs is off the Supersedes chain (OPERATE §5)", restAfter(slot, id), run, issue, supersedes, ids))
		}
	} else {
		warn("result " + ids + " is not listed on #" + issue + " yet, so a concurrent result could not be ruled out; check coord status " + issue)
	}
	fmt.Printf("posted result %s %s on #%s: comment %s\n", run, statusOpt, issue, ids)
}

var noteHeaderRx = regexp.MustCompile(`(?i)^(Actor|Decided-by|State|Status|Supersedes|Withdraws):`)

// awkLines are a file's lines as awk reads them: a last newline ends a line.
func awkLines(s string) []string {
	if s == "" {
		return nil
	}
	ls := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") {
		ls = ls[:len(ls)-1]
	}
	return ls
}

// cmdNote posts a note, a plain log entry on any Issue. --key makes it
// idempotent: a writer that runs again, or a turn replayed after its session
// moved to the background, finds the same heading on the Issue's latest
// comment and does not post a second copy. Only the latest comment counts, so
// a heading that recurs later in the thread (a second decision) still posts.
// The same heading with another body is neither a replay nor safe to post
// blind: it exits 3 so the caller picks a distinct heading.
func cmdNote() {
	issue := arg(0)
	needIssue(issue)
	build, b := prepNote()
	postNote(issue, build, b, false)
}

// prepNote checks a note's options and body before anything is read, and
// gives the note as written with a body (build) and the body read (b).
func prepNote() (build func([]byte) string, b []byte) {
	// A state note may be its heading alone (cmdState sets stateWord).
	if bodyFile == "" && stateWord == "" {
		die("note needs --body-file")
	}
	needActor()
	oneLine("--key", key)
	oneLine("--decided-by", decidedBy)
	noMention("--key", hereString(key))
	noMention("--decided-by", hereString(decidedBy))
	if bodyFile != "" {
		b = noteBody(bodyFile)
	}
	run := ""
	if runOpt != "" {
		run = normRun(runOpt)
	}
	// The heading is read back trimmed, so the key is compared trimmed too.
	key = sedTrim(key)
	if keySet && key == "" {
		die("--key is empty; give the heading the note is keyed on")
	}
	first := ""
	if bodyFile != "" {
		if h := heading(validUTF8(b)); h != nil {
			first = *h
		}
	}
	// A state note's body may carry the heading without the emoji coord puts in
	// front: that heading line is dropped and written once as the key.
	drop := false
	if first != "" && stateKey != "" && first == stateKey && key != stateKey {
		first, drop = "", true
	}
	if key != "" && first != "" && first != key {
		die("the body's heading '## " + first + "' is not --key '" + key + "'")
	}
	// The note as written, with the body b: the files --file named are kept
	// only once the --key comparison lets it be posted.
	build = func(b []byte) string {
		var t strings.Builder
		t.WriteString("<!-- coord:v1 kind=note")
		if run != "" {
			t.WriteString(" run=" + run)
		}
		t.WriteString(" -->\nActor: " + actor + "\n")
		if decidedBy != "" {
			t.WriteString("Decided-by: " + decidedBy + "\n")
		}
		if stateWord != "" {
			t.WriteString("State: " + stateWord + "\n")
		}
		t.WriteString("\n")
		if key != "" && first == "" {
			t.WriteString("## " + key + "\n\n")
		}
		if drop {
			// The first "## " line, and the blank line after it.
			done, skip := false, false
			ls := awkLines(string(b))
			head := headsWith(ls, func(l string) bool { return strings.HasPrefix(l, "## ") })
			for i, l := range ls {
				if !done && head[i] {
					done, skip = true, true
					continue
				}
				if skip && !strings.ContainsFunc(l, func(r rune) bool { return !isSpace(r) }) {
					skip = false
					continue
				}
				skip = false
				t.WriteString(l + "\n")
			}
		} else if bodyFile != "" {
			t.Write(b)
		}
		return t.String()
	}
	return build, b
}

// postNote posts the note prepNote built, unless it is there already: with
// --key, as the Issue's latest comment, or, with thread, anywhere in the
// thread (coord done, whose rerun finds its note under comments posted
// since).
func postNote(issue string, build func([]byte) string, b []byte, thread bool) {
	if key != "" {
		cs := comments(issue)
		for _, c := range cs {
			cb, isStr := jGet(c, "body").(string)
			if h := heading(cb); thread && isStr && h != nil && *h == key && sameText(cb, validUTF8([]byte(build(asShownIn(b, cb))))) {
				fmt.Printf("note \"%s\" is on #%s already: comment %s; not posted again\n", key, issue, jRawOr(jGet(c, "id"), ""))
				decided(issue)
				return
			}
		}
		var latest interface{}
		var maxID float64
		for _, c := range cs {
			if f, ok := num(jGet(c, "id")); ok && (latest == nil || f >= maxID) {
				latest, maxID = c, f
			}
		}
		lid := jRawOr(jGet(latest, "id"), "")
		lbody, isStr := jGet(latest, "body").(string)
		lhead := ""
		if h := heading(lbody); h != nil {
			lhead = *h
		}
		if lid != "" && lhead == key {
			body := build(asShownIn(b, lbody))
			if !isStr || !sameText(lbody, validUTF8([]byte(body))) {
				errf("coord: the latest comment on #%s (%s) has heading \"%s\" with a different body; nothing posted.\n", issue, lid, key)
				errf("      Read it (coord show %s); post again under a heading that says what is new.\n", lid)
				exit(3)
			}
			fmt.Printf("note \"%s\" is already the latest comment on #%s: comment %s; not posted again\n", key, issue, lid)
			decided(issue)
			return
		}
	}
	id, code := post(issue, build(takeFiles(b)))
	if code != 0 {
		exit(1)
	}
	fmt.Printf("posted note on #%s: comment %s\n", issue, id)
	decided(issue)
}

// State labels (README "Mission and Task"): an open Issue carries at most one,
// and no label means nothing is asked of the human. Labels are matched by their
// ASCII words, so the emoji in front (or a skin-tone variant of it) does not
// matter; the exact name to write is read from the repository's labels.
var stateWords = []string{"needs decision", "needs action", "waiting"}

// lword is a label's ASCII words, lower case.
func lword(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= ' ' && s[i] <= '~' {
			b.WriteByte(s[i])
		}
	}
	w := b.String()
	for strings.Contains(w, "  ") {
		w = strings.ReplaceAll(w, "  ", " ")
	}
	w = strings.TrimPrefix(w, " ")
	w = strings.TrimSuffix(w, " ")
	return asciiLower(w)
}

func isStateWord(w string) bool {
	for _, s := range stateWords {
		if w == s {
			return true
		}
	}
	return false
}

// labelName is a label as an Issue or a listing gives it: an object's name,
// or the label itself.
func labelName(l interface{}) string {
	if n := jGet(l, "name"); truthy(n) {
		return jRaw(n)
	}
	return jRaw(l)
}

func anyLabelWord(labels []interface{}, w string) bool {
	for _, l := range labels {
		if lword(labelName(l)) == w {
			return true
		}
	}
	return false
}

// issueStates are the state labels on an Issue, exact names.
func issueStates(issue map[string]interface{}) []string {
	out := []string{}
	ls, _ := jGet(issue, "labels").([]interface{})
	for _, l := range ls {
		if n := labelName(l); isStateWord(lword(n)) {
			out = append(out, n)
		}
	}
	return out
}

func removeLabel(issue, name string) {
	if _, ok := gh("--method", "DELETE", "repos/"+repo+"/issues/"+issue+"/labels/"+uriEscape(name)); !ok {
		errf("coord: removing \"%s\" from #%s failed; read its labels before trying again\n", name, issue)
		exit(1)
	}
}

// checkStates reads the labels back: the Issue's state labels must be exactly
// want (a name, or empty for none).
func checkStates(issue, want string) {
	got := strings.Join(issueStates(issueJSONSoft(issue)), "\n")
	if got != want {
		errf("coord: #%s reads back with state labels [%s], not [%s]; read it before trying again\n", issue, strings.ReplaceAll(got, "\n", ", "), want)
		exit(1)
	}
}

func needsDecision(names []string) string {
	var out []string
	for _, n := range names {
		if lword(n) == "needs decision" {
			out = append(out, n)
		}
	}
	return strings.Join(out, "\n")
}

// decided: a note recording the human's decision ends the wait for it:
// --decided-by removes the needs-decision label, and leaves any other state
// as it is.
func decided(issue string) {
	if decidedBy == "" {
		return
	}
	name := needsDecision(issueStates(issueJSONSoft(issue)))
	if name == "" {
		return
	}
	removeLabel(issue, name)
	if needsDecision(issueStates(issueJSONSoft(issue))) != "" {
		errf("coord: #%s still reads back with \"%s\"; read its labels before trying again\n", issue, name)
		exit(1)
	}
	fmt.Printf("removed \"%s\" from #%s\n", name, issue)
}

var (
	dateRx       = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)
	emojiTailRx  = regexp.MustCompile(`[ -~].*$`)
	trailingWSRx = rx(`\s+$`)
)

// cmdState: one note and one label change. The note goes first and is keyed
// on its heading, so a rerun after a failed label edit posts nothing and
// finishes the edit. Labels are added and removed one by one, never replaced
// as a set, so other labels (the mission label) stay.
func cmdState() {
	issue, word := arg(0), arg(1)
	needIssue(issue)
	if word == "" || !strings.Contains(" needs-decision needs-action waiting clear ", " "+word+" ") {
		die("state takes needs-decision, needs-action, waiting or clear, got '" + word + "'")
	}
	key = sedTrim(key)
	if key == "" {
		die("state needs --key: the heading of the note that says why (and, for waiting, what and until when)")
	}
	if word == "waiting" && !dateRx.MatchString(key) {
		die("waiting needs the date to look again in --key, e.g. --key 'Waiting: upstream review / 2026-10-17'")
	}
	needActor()
	// The body is checked before the first read, which may queue the write:
	// what cmdNote refuses on content, and a heading that is neither the key
	// nor ends with it (the label's emoji goes in front once it is read;
	// clear has no label, so its heading is the key).
	if bodyFile != "" {
		if h := heading(validUTF8(noteBody(bodyFile))); h != nil && *h != key && (word == "clear" || !strings.HasSuffix(*h, " "+key)) {
			die("the body's heading '## " + *h + "' is not --key '" + key + "'")
		}
	}
	current := issueJSON(issue)
	if _, pr := current["pull_request"]; pr {
		die("#" + issue + " is a pull request, not an Issue")
	}
	target := ""
	if word != "clear" {
		if jRaw(current["state"]) != "open" {
			die("#" + issue + " is closed; a state belongs on an open Issue")
		}
		labels := apiList("repos/"+repo+"/labels?per_page=100", "cannot list labels in "+repo)
		w := strings.ReplaceAll(word, "-", " ")
		for _, l := range labels {
			if lword(jRaw(jGet(l, "name"))) == w {
				target = jRaw(jGet(l, "name"))
				break
			}
		}
		if target == "" {
			die(repo + " has no label for '" + w + "'; create the labels first (coord guide mission)")
		}
		total, _ := num(jGet(current, "sub_issues_summary", "total"))
		done, _ := num(jGet(current, "sub_issues_summary", "completed"))
		if total > done {
			warn("#" + issue + " has open Tasks; a state belongs on the open Task it concerns, and on the Mission only when it asks about no one Task (a revision a chat app asks for, a delegation)")
		}
		// The heading starts with the label's emoji, so the thread reads like the label.
		emoji := trailingWSRx.ReplaceAllString(emojiTailRx.ReplaceAllString(target, ""), "")
		emoji = strings.TrimRight(emoji, "\n")
		stateKey = key
		if emoji != "" && !strings.HasPrefix(key, emoji) {
			key = emoji + " " + key
		}
	}
	stateWord, keySet = word, true
	cmdNote()
	// Read the labels again: the note may have changed them (--decided-by takes
	// needs decision off), and so may another writer meanwhile.
	was := issueStates(issueJSONSoft(issue))
	hasTarget := false
	for _, name := range was {
		if name == target {
			hasTarget = true
		}
		if name != "" && name != target {
			removeLabel(issue, name)
		}
	}
	if target != "" && !hasTarget {
		if _, ok := ghSend("POST", "repos/"+repo+"/issues/"+issue+"/labels", []byte(pretty(obj{{"labels", []string{target}}}))); !ok {
			errf("coord: adding \"%s\" to #%s failed; read its labels before trying again\n", target, issue)
			exit(1)
		}
	}
	checkStates(issue, target)
	if word == "needs-decision" || word == "waiting" {
		releaseDone(issue, "the next turn is another's")
	}
	t, w := target, strings.Join(was, "\n")
	if t == "" {
		t = "none"
	}
	if w == "" {
		w = "none"
	}
	fmt.Printf("state of #%s: %s (was: %s)\n", issue, t, w)
}

var (
	resultHeadRx  = rx(`^##\s+Result\s*$`)
	sectionHeadRx = rx(`^##\s`)
	nonBlankRx    = rx(`\S`)
	placeholderRx = regexp.MustCompile(`^([(][^\n]*[)]|（[^\n]*）)$`)
)

func bodyOf(issue map[string]interface{}) string {
	s, _ := issue["body"].(string)
	return s
}

// cmdClose: the state label comes off, then the Issue closes, each read back.
// A Task or Mission closes with its Result (OPERATE §1): a body without a
// Result section, or with an empty or parenthesized placeholder there, is
// refused.
func cmdClose() {
	issue := arg(0)
	needIssue(issue)
	r := reason
	if r == "" {
		r = "completed"
	}
	switch r {
	case "completed":
	case "not-planned":
		r = "not_planned"
	default:
		die("--reason is completed or not-planned, got '" + r + "'")
	}
	closeIssue(issue, r, issueJSON(issue))
}

// closeIssue closes an Issue as current, a read of it just before, shows it.
func closeIssue(issue, r string, current map[string]interface{}) {
	if _, pr := current["pull_request"]; pr {
		die("#" + issue + " is a pull request, not an Issue")
	}
	// An open Mission closes only when its Tasks have. A Task opened under
	// it between this read and the close is not caught (REFERENCE, Limits).
	if isMission(current) && jRaw(current["state"]) == "open" {
		var open []string
		for _, s := range apiList("repos/"+repo+"/issues/"+issue+"/sub_issues?per_page=100", "cannot list the Tasks of #"+issue+"; nothing written") {
			if jStr(jGet(s, "state")) == "open" {
				open = append(open, "#"+jRaw(jGet(s, "number")))
			}
		}
		if len(open) > 0 {
			die("#" + issue + " is a Mission with open Tasks (" + strings.Join(open, ", ") + "); close them first; nothing written")
		}
	}
	L := linesOf(bodyOf(current))
	result := resultState(L)
	if result == "missing" && openFence(L) {
		errf("coord: #%s has no Result outside a code block that is never closed; close the block with body-set first\n", issue)
		exit(3)
	}
	if result != "ok" {
		what := "only a placeholder for its"
		if result == "missing" {
			what = "no"
		}
		errf("coord: #%s has %s Result; fill it with coord result-set before closing\n", issue, what)
		exit(3)
	}
	for _, name := range issueStates(current) {
		if name != "" {
			removeLabel(issue, name)
		}
	}
	if jRaw(current["state"]) == "closed" {
		checkStates(issue, "")
		fmt.Printf("#%s was already closed; no state label left\n", issue)
		releaseDone(issue, "it is closed")
		return
	}
	if _, ok := ghSend("PATCH", "repos/"+repo+"/issues/"+issue, []byte(pretty(obj{{"state", "closed"}, {"state_reason", r}}))); !ok {
		errf("coord: closing #%s reported failure; read it before trying again\n", issue)
		exit(1)
	}
	current = issueJSON(issue)
	if jRaw(current["state"]) != "closed" {
		errf("coord: #%s does not read back as closed\n", issue)
		exit(1)
	}
	if len(issueStates(current)) > 0 {
		errf("coord: #%s closed but still has a state label\n", issue)
		exit(1)
	}
	fmt.Printf("closed #%s as %s\n", issue, r)
	releaseDone(issue, "it is closed")
}

// resultState says what the Result section of a body's lines L holds:
// "ok", "placeholder" (empty, or one line in parentheses) or "missing".
func resultState(L []string) string {
	head := headsOf(L)
	for i, l := range L {
		if !head[i] || !resultHeadRx.MatchString(l) {
			continue
		}
		var keep []string
		for k, x := range L[i+1:] {
			if head[i+1+k] {
				break
			}
			if nonBlankRx.MatchString(x) {
				keep = append(keep, x)
			}
		}
		if t := trimWS(strings.Join(keep, "\n")); t == "" || placeholderRx.MatchString(t) {
			return "placeholder"
		}
		return "ok"
	}
	return "missing"
}

// setBody replaces an Issue body in one step that cannot blank or close it:
// the file must have content, the edit is a single PATCH of the body field,
// and the body must read back as written. Closing stays a separate,
// deliberate step. It gives the Issue as it read it last.
func setBody(issue, path string, b []byte, current map[string]interface{}) map[string]interface{} {
	nonblank(path, b)
	text := validUTF8(b)
	was := len(bodyOf(current))
	if sameText(bodyOf(current), text) {
		fmt.Printf("body of #%s already reads as written (%d bytes); not edited\n", issue, was)
		return current
	}
	if _, ok := ghSend("PATCH", "repos/"+repo+"/issues/"+issue, bodyJSON(text)); !ok {
		errf("coord: the edit of #%s reported failure; read its body before editing again\n", issue)
		exit(1)
	}
	now := issueJSON(issue)
	if !sameText(bodyOf(now), text) {
		errf("coord: the body of #%s does not read back as written; compare it with %s and restore it from the edit history if needed\n", issue, path)
		exit(1)
	}
	fmt.Printf("set body of #%s: %d bytes (was %d)\n", issue, len(bodyOf(now)), was)
	return now
}

func cmdBodySet() {
	issue := arg(0)
	needIssue(issue)
	if bodyFile == "" {
		die("body-set needs --body-file")
	}
	if !isFile(bodyFile) {
		die("body file not found: " + bodyFile)
	}
	// An empty value is a hash the caller failed to take from show, not one
	// to compare.
	if ifHashSet && strings.TrimSpace(ifHash) == "" {
		die("--if-hash is empty: pass the hash coord show '#" + issue + "' printed; nothing written")
	}
	b := readFile(bodyFile)
	noMention(bodyFile, string(b))
	current := issueJSON(issue)
	was := bodyOf(current)
	if !ifHashSet && isMission(current) {
		die("#" + issue + " is a Mission: pass --if-hash with the hash coord show '#" + issue + "' printed, so a body changed since it was read is not overwritten; nothing written")
	}
	// With a hash the body no longer has, only a rerun after the edit goes
	// on: it finds the body as written, its files linked as the body shows
	// them (asShownIn), and is no change. Either way nothing is kept or
	// written. A body changed between this read and the write is not caught
	// (REFERENCE, Limits).
	if ifHashSet && bodyHash(was) != ifHash {
		if sameText(was, validUTF8(asShownIn(b, was))) {
			fmt.Printf("body of #%s already reads as written (%d bytes); not edited\n", issue, len(was))
			return
		}
		errf("coord: the body of #%s changed since it was read (--if-hash %s, now %s); read it again with coord show '#%s' and rebuild the file; nothing written\n", issue, ifHash, bodyHash(was), issue)
		exit(3)
	}
	setBody(issue, bodyFile, takeFiles(b), current)
}

// cmdTitleSet replaces an Issue's title as setBody replaces its body: one
// PATCH of the title field, read back, and nothing when the title already
// reads as written. The title keeps issue-new's rules (not empty, one line,
// no mention). A title another open Issue has goes through, as a rename on
// GitHub does: issue-new then finds two and exits 3.
func cmdTitleSet() {
	issue := arg(0)
	needIssue(issue)
	t := sedTrim(title)
	if t == "" {
		die("title-set needs --title, and it is empty")
	}
	oneLine("--title", t)
	noMention("--title", hereString(t))
	current := issueJSON(issue)
	if _, pr := current["pull_request"]; pr {
		die("#" + issue + " is a pull request, not an Issue")
	}
	was := jStr(current["title"])
	if was == t {
		fmt.Printf("title of #%s already reads as written; not edited\n", issue)
		return
	}
	if _, ok := ghSend("PATCH", "repos/"+repo+"/issues/"+issue, []byte(pretty(obj{{"title", t}}))); !ok {
		errf("coord: the edit of #%s reported failure; read its title before editing again\n", issue)
		exit(1)
	}
	if now := jStr(issueJSON(issue)["title"]); now != t {
		errf("coord: the title of #%s does not read back as written (it reads %q)\n", issue, now)
		exit(1)
	}
	fmt.Printf("set title of #%s: %s (was: %s)\n", issue, t, was)
}

// bodyHash is what show '#N' prints and body-set --if-hash takes: the
// sha256 of a body as sameText compares it, so a body read from the cache
// and the same body read from GitHub give one hash.
func bodyHash(body string) string {
	sum := sha256.Sum256([]byte(trimRightWS(strings.ReplaceAll(body, "\r", ""))))
	return hex.EncodeToString(sum[:])
}

var (
	htextHeadRx = rx(`^##\s+`)
	htextTailRx = rx(`\s+$`)
	boxTickRx   = rx(`^\s*[-*]\s+\[[xX]\]\s+(.*?)\s*$`)
	boxOpenRx   = rx(`^\s*[-*]\s+\[ \]\s+(.*?)\s*$`)
)

// headsOf marks the lines of L that are "## " headings outside a code fence
// (plainLines), where close, section-set and result-set find a section.
func headsOf(L []string) []bool { return headsWith(L, sectionHeadRx.MatchString) }

// headsWith marks the lines of L that is takes as a heading and that are
// outside a code fence: every check and reader of a body's headings goes
// through it, so a line quoted in a fence is never one.
func headsWith(L []string, is func(string) bool) []bool {
	h := fencedOf(L)
	for i := range L {
		h[i] = !h[i] && is(L[i])
	}
	return h
}

// fencedOf is fencedLines on lines that may end in a carriage return.
func fencedOf(L []string) []bool {
	return fencedLines(strings.Split(strings.ReplaceAll(strings.Join(L, "\n"), "\r", ""), "\n"))[:len(L)]
}

// openFence says whether L ends inside a code fence never closed, where a
// section added at the end would be part of it.
func openFence(L []string) bool {
	return !headsOf(append(append([]string{}, L...), "", "## x"))[len(L)+1]
}

func htext(l string) string {
	return htextTailRx.ReplaceAllString(htextHeadRx.ReplaceAllLiteralString(l, ""), "")
}

func boxes(re *regexp.Regexp, ls []string) []string {
	var out []string
	for _, l := range ls {
		if m := re.FindStringSubmatch(l); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

func grepHeading(b []byte) bool {
	for _, h := range headsWith(strings.Split(string(b), "\n"), func(l string) bool {
		r := []rune(strings.TrimPrefix(l, "##"))
		return strings.HasPrefix(l, "##") && len(r) > 0 && isGrepSpace(r[0])
	}) {
		if h {
			return true
		}
	}
	return false
}

// cmdSectionSet replaces one "## <section>" of a Task or Mission body,
// keeping every other section as it is (line endings become LF). The section
// runs to the next "## " heading or the end; a body without it gets it
// appended. The body is read right before the edit, so an edit elsewhere in
// the body (a Result, a human ticking a box in another section) is kept.
// Inside the section, a box the current body has ticked may not come back
// unticked: a file built from an older read would silently undo the human's
// tick, so that exits 3.
func cmdSectionSet() {
	sectionSet()
}

// sectionSet is section-set; it gives the Issue as it read it last.
func sectionSet() map[string]interface{} {
	issue := arg(0)
	needIssue(issue)
	sec, rb := sectionText()
	current := issueJSON(issue)
	body := sectionNew(issue, sec, rb, current, true)
	tmp, err := os.CreateTemp("", "tmp.")
	if err != nil {
		die("cannot write a scratch file")
	}
	addScratch(tmp.Name())
	tmp.WriteString(body)
	tmp.Close()
	return setBody(issue, tmp.Name(), []byte(body), current)
}

// sectionText checks --section and the body file before anything is read,
// and gives the heading and the text.
func sectionText() (string, []byte) {
	sec := sedTrim(section)
	if sec == "" {
		die("section-set needs --section <heading>, e.g. --section 'Action needed'")
	}
	oneLine("--section", sec)
	noMention("--section", hereString(sec))
	if strings.HasPrefix(sec, "#") {
		die("--section takes the heading text without '##'")
	}
	if bodyFile == "" {
		die(cmdName + " needs --body-file")
	}
	if !isFile(bodyFile) {
		die("body file not found: " + bodyFile)
	}
	rb := readFile(bodyFile)
	nonblank(bodyWhere(), rb)
	noMention(bodyWhere(), string(rb))
	if grepHeading(rb) {
		die(bodyWhere() + " has a '## ' heading, which would split the " + sec + " section; use '###' inside it")
	}
	return sec, rb
}

// sectionNew is the body of current with its section sec holding rb, or a
// refusal: a heading that only resembles sec, two of them, a fence left
// open, a ticked box unticked. With keep, the files --file named are kept
// and linked; without, the body is only checked, and nothing is kept.
func sectionNew(issue, sec string, rb []byte, current map[string]interface{}, keep bool) string {
	L := linesOf(bodyOf(current))
	var H []int
	for i, h := range headsOf(L) {
		if h {
			H = append(H, i)
		}
	}
	var exact []int
	var near []string
	for _, i := range H {
		t := htext(L[i])
		if t == sec {
			exact = append(exact, i)
		} else if strings.HasPrefix(asciiLower(t), asciiLower(sec)) {
			// A heading that starts like the section but differs (Result: or Result (draft)).
			near = append(near, L[i])
		}
	}
	i, j := -1, -1
	if len(exact) > 0 {
		i = exact[0]
		for _, h := range H {
			if h > i {
				j = h
				break
			}
		}
	}
	if len(exact) > 1 {
		die("#" + issue + " has more than one '## " + sec + "' heading; fix the body with body-set")
	}
	if len(near) > 0 {
		q := make([]string, len(near))
		for k, n := range near {
			q[k] = "'" + n + "'"
		}
		die("#" + issue + " has " + strings.Join(q, ", ") + ", not '## " + sec + "'; fix the heading with body-set first")
	}
	if i < 0 && openFence(L) {
		die("#" + issue + " ends inside a code block that is never closed, so a new '## " + sec + "' would be part of it; close the block with body-set first")
	}
	if j >= 0 && openFence(linesOf(string(rb))) {
		die(bodyWhere() + " leaves a code fence open, which would take the sections after it into the fence; close the fence")
	}
	// A box's text holds its links as the body shows them (asShownIn), so a
	// refusal comes before any file is kept.
	nw := trimRightWS(strings.ReplaceAll(validUTF8(asShownIn(rb, bodyOf(current))), "\r", ""))
	var old []string
	if i >= 0 {
		end := len(L)
		if j >= 0 {
			end = j
		}
		old = L[i+1 : end]
	}
	newLines := strings.Split(nw, "\n")
	still := boxes(boxTickRx, newLines)
	var ticked []string
	for _, t := range boxes(boxTickRx, old) {
		in := false
		for _, s := range still {
			if s == t {
				in = true
			}
		}
		if !in {
			ticked = append(ticked, t)
		}
	}
	var unticked []string
	for _, t := range boxes(boxOpenRx, newLines) {
		for _, x := range ticked {
			if x == t {
				unticked = append(unticked, t)
				break
			}
		}
	}
	if len(unticked) > 0 {
		errf("coord: #%s has these ticked in \"%s\", and the file unticks them: %s\n", issue, sec, strings.Join(unticked, "; "))
		errf("      Someone ticked them since the file was made; read the section again and rebuild the file.\n")
		exit(3)
	}
	if keep {
		rb = takeFiles(rb)
	}
	nw = trimRightWS(strings.ReplaceAll(validUTF8(rb), "\r", ""))
	var body string
	if i < 0 {
		body = trimRightWS(strings.Join(L, "\n")) + "\n\n## " + sec + "\n" + nw + "\n"
	} else {
		parts := append(append([]string{}, L[:i+1]...), nw)
		if j >= 0 {
			parts = append(append(parts, ""), L[j:]...)
		}
		body = strings.Join(parts, "\n")
		if j < 0 {
			body += "\n"
		}
	}
	return body
}

// openIssue is an open Issue (not a pull request) as issue-new compares it.
type openIssue struct {
	number, id interface{}
	url, title interface{}
	body       interface{}
}

func openIssues() []openIssue {
	var out []openIssue
	for _, v := range apiList("repos/"+repo+"/issues?state=open&per_page=100", "cannot list open Issues in "+repo) {
		m, _ := v.(map[string]interface{})
		if _, pr := m["pull_request"]; pr || jRaw(m["state"]) != "open" {
			continue
		}
		out = append(out, openIssue{m["number"], m["id"], m["html_url"], m["title"], m["body"]})
	}
	return out
}

func (o openIssue) bodyText() string { s, _ := o.body.(string); return s }

func labelNames(issue map[string]interface{}) []string {
	ls, _ := jGet(issue, "labels").([]interface{})
	out := []string{}
	for _, l := range ls {
		out = append(out, labelName(l))
	}
	return out
}

func minus(a, b []string) []string {
	out := []string{}
	for _, x := range a {
		in := false
		for _, y := range b {
			if x == y {
				in = true
			}
		}
		if !in {
			out = append(out, x)
		}
	}
	return out
}

// missionCap is the most sub-issues GitHub keeps under one Issue, closed
// ones included, so closing a Task frees no place. A local record keeps the
// same limit, so it stays movable to GitHub.
const missionCap = 100

// missionAsk is where the lead digest starts asking whether a Mission's
// goal has grown: it leaves 20 places while a successor Mission is decided,
// with several agents opening Tasks under it in parallel.
const missionAsk = 80

// missionFull is the refusal of k more Tasks under Mission m, read as it,
// "" when they fit. It goes by the count GitHub reports: with none, it
// claims neither room nor a full Mission, and GitHub decides at the link.
func missionFull(m string, it map[string]interface{}, k int) string {
	total, ok := num(jGet(it, "sub_issues_summary", "total"))
	n := int(total)
	if !ok || k == 0 || n+k <= missionCap {
		return ""
	}
	ground := "GitHub keeps at most 100 under one Issue"
	if local != nil {
		ground = "a record on this machine keeps GitHub's limit of 100 under one Issue, so it stays movable to GitHub"
	}
	if n < missionCap {
		return fmt.Sprintf("Mission #%s has room for %d more Tasks, not %d: it has %d, closed ones included, and %s; closing a Task frees no place.", m, missionCap-n, k, n, ground)
	}
	return fmt.Sprintf("Mission #%s is full: it has %d Tasks, closed ones included, and %s; closing a Task frees no place.", m, n, ground)
}

// repoFlag is the --repo a printed command needs to reach this record.
func repoFlag() string {
	if local != nil {
		return ""
	}
	return " --repo " + repo
}

// parentIn is the number of item it's parent, "" for none; ok is false
// when that parent is an Issue of another repository.
func parentIn(it map[string]interface{}) (string, bool) {
	u := jStr(jGet(it, "parent_issue_url"))
	p := leadIssueNum(u)
	if p == nil {
		return "", u == ""
	}
	n := jRaw(p)
	pre := "/repos/" + repo + "/issues/"
	if local != nil {
		pre = repo + "/issues/"
	}
	return n, strings.HasSuffix(strings.ToLower(u), strings.ToLower(pre+n))
}

// parentNow reads Issue n's parent again after a link reported failure,
// which may have landed all the same.
func parentNow(n string) string {
	p, _ := parentIn(issueJSON(n))
	return p
}

// unlinked stops a command that left the Issues in left open with no
// Mission, after it linked those in done under m: full is m's refusal, or
// "" when the link failed for another reason. desk-move --parent is the one
// step that finishes them.
func unlinked(m string, done, left []string, full string) {
	list := func(ns []string) string { return "#" + strings.Join(ns, ", #") }
	switch len(done) {
	case 0:
	case 1:
		errf("coord: %s is a Task of #%s now.\n", list(done), m)
	default:
		errf("coord: %s are Tasks of #%s now.\n", list(done), m)
	}
	is, it, tasks := "is", "it a sub-issue", "Task"
	if len(left) > 1 {
		is, it, tasks = "are", "them sub-issues", "Tasks"
	}
	if full != "" {
		errf("coord: %s %s open with no Mission: %s\n", list(left), is, full)
		errf("coord: Open a successor Mission; then coord desk-move %s --parent <its number>%s makes %s its %s.\n", strings.Join(left, " "), repoFlag(), list(left), tasks)
	} else {
		errf("coord: %s %s open with no Mission: making %s of #%s failed.\n", list(left), is, it, m)
		errf("coord: coord desk-move %s --parent %s%s makes %s its %s.\n", strings.Join(left, " "), m, repoFlag(), list(left), tasks)
	}
	exit(1)
}

func subIssueListed(parent string, n interface{}) bool {
	subs, ok := apiListSoft("repos/"+repo+"/issues/"+parent+"/sub_issues?per_page=100", "cannot list the sub-issues of #"+parent)
	if !ok {
		return false
	}
	want, _ := num(n)
	for _, s := range subs {
		if f, ok := num(jGet(s, "number")); ok && f == want {
			return true
		}
	}
	return false
}

// cmdIssueNew opens a Mission or a Task. Everything is checked before the one
// create: the title, the body file, the parent, and that each label exists
// and is not a state (GitHub would create an unknown label, and a state is
// set with its note by coord state). An open Issue with the same title
// stands in for the new one, so a command that runs twice, or a turn
// replayed after its session moved to the background, opens one Issue: with
// the same body, the rerun adds what is missing (labels, then the parent);
// with another body nothing is written and it exits 3. A new Issue whose
// body names an "Upstream:" item that an open Issue with another title also
// names is opened all the same, with a line naming that Issue. A parent
// with missionCap sub-issues takes no new one, so nothing is created; an
// Issue a failed link leaves with no parent is finished by desk-move
// --parent.
func cmdIssueNew() {
	if arg(0) != "" {
		die("issue-new takes no Issue number; name the parent with --parent")
	}
	t := sedTrim(title)
	if t == "" {
		die("issue-new needs --title, and it is empty")
	}
	oneLine("--title", t)
	noMention("--title", hereString(t))
	if bodyFile == "" {
		die("issue-new needs --body-file")
	}
	if !isFile(bodyFile) {
		die("body file not found: " + bodyFile)
	}
	rb := readFile(bodyFile)
	nonblank(bodyFile, rb)
	noMention(bodyFile, string(rb))
	b := validUTF8(rb)
	if len(deskList) > 1 && parent == "" {
		die("a new Mission goes on one desk: pass --desk with the one your proposal named; nothing written")
	}
	full := ""
	if parent != "" {
		needIssue(parent)
		now := issueJSON(parent)
		full = missionFull(parent, now, 1)
		if _, pr := now["pull_request"]; pr {
			die("#" + parent + " is a pull request, not an Issue")
		}
		if jRaw(now["state"]) != "open" {
			die("#" + parent + " is closed; a new Task belongs under an open Mission")
		}
		if leadWriter() {
			// A Task is on its Mission's desk, and carries no label of its own.
			deskCheck(parent, now, "nothing written")
		}
	}
	names := []string{}
	if labelsOpt != "" {
		// A label is named exactly, or by its ASCII words (mission for 🎯 mission).
		all := apiList("repos/"+repo+"/labels?per_page=100", "cannot list labels in "+repo)
		type want struct {
			want  string
			names []string
			state bool
		}
		var ws []want
		for _, x := range strings.Split(labelsOpt, "\n") {
			if x == "" {
				continue
			}
			var m []string
			for _, l := range all {
				if n := jRaw(jGet(l, "name")); n == x {
					m = append(m, n)
				}
			}
			if len(m) == 0 {
				for _, l := range all {
					if n := jRaw(jGet(l, "name")); lword(x) != "" && lword(n) == lword(x) {
						m = append(m, n)
					}
				}
			}
			ws = append(ws, want{x, m, len(m) == 1 && isStateWord(lword(m[0]))})
		}
		for _, w := range ws {
			if len(w.names) == 0 {
				die(repo + " has no label '" + w.want + "'; nothing written")
			}
		}
		for _, w := range ws {
			if len(w.names) > 1 {
				die("label " + w.want + " (" + strings.Join(w.names, ", ") + ") names more than one label; give it exactly")
			}
		}
		for _, w := range ws {
			if w.state {
				die("'" + w.names[0] + "' is a state label; open the Issue, then set its state with coord state")
			}
		}
		seen := map[string]bool{}
		for _, w := range ws {
			if !seen[w.names[0]] {
				seen[w.names[0]] = true
				names = append(names, w.names[0])
			}
		}
		sortStrings(names)
	}
	// The files --file named are kept only once no open Issue refuses the
	// write: until then the text is compared as an Issue already open shows
	// them.
	all := openIssues()
	var found []openIssue
	for _, o := range all {
		if s, ok := o.title.(string); ok && s == t {
			found = append(found, o)
		}
	}
	num := ""
	var url interface{}
	switch len(found) {
	case 0:
	case 1:
		num, url = jRaw(found[0].number), found[0].url
		b = validUTF8(asShownIn(rb, found[0].bodyText()))
		if !sameText(found[0].bodyText(), b) {
			errf("coord: #%s is open with this title and a different body: %s; nothing written.\n", num, jRaw(url))
			errf("      Read it; if it is another Issue, give the new one a title that says how it differs.\n")
			exit(3)
		}
	default:
		var ns []string
		for _, o := range found {
			ns = append(ns, "#"+jRaw(o.number))
		}
		errf("coord: more than one open Issue has this title: %s; nothing written\n", strings.Join(ns, " "))
		exit(3)
	}
	verb := "already open"
	refuseFull := func(full string) {
		errf("coord: %s\n", full)
		errf("coord: No Issue was created; open a successor Mission and pass its number to --parent.\n")
		exit(2)
	}
	if num == "" && full != "" {
		refuseFull(full)
	}
	if num == "" {
		// No open Issue has this title, so any that names the same item is another Task.
		u := upstreams(b)
		dup := ""
	scan:
		for _, o := range all {
			for _, m := range upstreams(o.bodyText()) {
				for _, x := range u {
					if m == x {
						dup = fmt.Sprintf("#%s is open for the same upstream item (%s): %s", jRaw(o.number), m, jRaw(o.url))
						break scan
					}
				}
			}
		}
		if dup != "" {
			errf("coord: note: %s\n", dup)
		}
		b = validUTF8(takeFiles(rb))
		verb = "created"
		out, ok := ghSend("POST", "repos/"+repo+"/issues", []byte(pretty(obj{{"title", t}, {"body", b}, {"labels", names}})))
		if !ok && local != nil && parent != "" {
			// A local create names its parent, so another writer that filled
			// the Mission since it was read refuses it whole.
			if full := missionFull(parent, issueJSON(parent), 1); full != "" {
				refuseFull(full)
			}
		}
		if !ok {
			// The outcome is uncertain: look for it before anyone creates it again.
			var hit []openIssue
			for n := 1; n <= 2; n++ {
				if n > 1 {
					settle()
				}
				hit = nil
				for _, o := range openIssues() {
					if s, isStr := o.title.(string); isStr && s == t && sameText(o.bodyText(), b) {
						hit = append(hit, o)
					}
				}
				if len(hit) > 0 {
					break
				}
			}
			if len(hit) == 0 {
				errf("coord: creating the Issue failed and no open Issue with this title is listed after two reads;\n")
				errf("      the listing can lag, so confirm in %s that it is absent before running again\n", repo)
				exit(1)
			}
			num = jRaw(hit[0].number)
			warn("creating reported failure, but #" + num + " holds this title and body; not creating again")
		} else {
			v, _ := decode(out)
			num = jRaw(jGet(v, "number"))
		}
	}
	now := issueJSON(num)
	outboxIssue(now)
	id := jRawOr(now["id"], "")
	urlS := jRawOr(now["html_url"], "")
	if jRaw(now["title"]) != t || !sameText(bodyOf(now), b) {
		errf("coord: #%s does not read back with this title and body; read it before running again\n", num)
		exit(1)
	}
	// Labels go on one by one, never as a replacement set, so others stay; a
	// desk's too, so GitHub's add makes it when the repository has none.
	if len(deskList) == 1 && parent == "" {
		names = append(names, deskLabel(deskList[0]))
	}
	if add := minus(names, labelNames(now)); len(add) > 0 {
		if _, ok := ghSend("POST", "repos/"+repo+"/issues/"+num+"/labels", []byte(pretty(obj{{"labels", add}}))); !ok {
			errf("coord: adding labels to #%s failed; run the same command again to finish\n", num)
			exit(1)
		}
		now = issueJSON(num)
		if len(minus(names, labelNames(now))) > 0 {
			errf("coord: #%s does not read back with labels %s\n", num, strings.Join(names, ", "))
			exit(1)
		}
	}
	if parent != "" {
		if id == "" {
			die("cannot read the id of #" + num + ", so it cannot become a sub-issue of #" + parent)
		}
		if !subIssueListed(parent, now["number"]) {
			// GitHub gives an Issue one parent and refuses a second, so a rerun
			// cannot finish this one.
			if p, _ := parentOf(now); p > 0 && strconv.FormatInt(p, 10) != parent {
				errf("coord: #%s is open, but it is a sub-issue of #%d, and an Issue has one parent; running this again cannot change that.\n", num, p)
				// coord changes no parent, and a local record has no other way to.
				if local == nil {
					errf("coord: To move it under #%s, change its parent on GitHub; for a new Issue under #%s, give it another title.\n", parent, parent)
				} else {
					errf("coord: For a new Issue under #%s, give it another title.\n", parent)
				}
				exit(1)
			}
			if full != "" {
				unlinked(parent, nil, []string{num}, full)
			}
			if _, ok := ghSend("POST", "repos/"+repo+"/issues/"+parent+"/sub_issues", []byte(pretty(obj{{"sub_issue_id", now["id"]}}))); !ok {
				// The link may have landed, or another writer may have filled
				// the Mission since it was read.
				switch p := parentNow(num); {
				case p == parent:
				case p != "":
					errf("coord: #%s is open, but it is a sub-issue of #%s, and an Issue has one parent.\n", num, p)
					exit(1)
				default:
					unlinked(parent, nil, []string{num}, missionFull(parent, issueJSON(parent), 1))
				}
			}
			if !subIssueListed(parent, now["number"]) {
				errf("coord: #%s does not read back as a sub-issue of #%s\n", num, parent)
				exit(1)
			}
		}
	}
	tail := ""
	if parent != "" {
		tail = " (sub-issue of #" + parent + ")"
	}
	if len(names) > 0 {
		tail += " [" + strings.Join(names, ", ") + "]"
	}
	fmt.Printf("%s #%s: %s%s\n", verb, num, urlS, tail)
}
