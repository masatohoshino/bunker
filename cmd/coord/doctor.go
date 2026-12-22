package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// doctor checks that the repository is a Bunker memory in shape, one row per
// check, and with --fix creates labels and the page and reads each back. It
// replaces connector.md, which the plugin owns and a connector-only chat app
// reads from the repository each chat: an older Revision (or none) is
// replaced with the plugin's copy, never a newer one. It says when the page
// lacks its sections and when a link of the record points nowhere. The one
// rename it makes is the move from the old layout (layout.go), in one commit;
// besides that, it deletes only the Mission check-ins left from before 0.25.0
// (board.go), and never changes the repository's settings.

// The canonical labels, one JSON object per line; the README's Labels table
// mirrors them, and a test reads them from these lines. A description avoids
// ` (it would end this string) and | (it would split the README's table cell).
var canonLabels = `
{"name": "🎯 mission", "color": "8250df", "description": "A Mission: the agreed goal; its Tasks are sub-issues"}
{"name": "🙋 needs decision", "color": "d73a4a", "description": "Your call — reply to decide; works from any device"}
{"name": "✋ needs action", "color": "e16f24", "description": "Only you can do this — the comment heading says where"}
{"name": "⏳ waiting", "color": "fbca04", "description": "Waiting on someone outside — the comment heading says what and until when"}
`

// pageRow is doctor's row for a page that lacks its three sections: an index
// from before the page moves to it as the bunker-memory skill's
// references/page.md says; one that lists no entry needs only the headings.
func pageRow(where, text string) {
	if ok, _ := pageRead(text); ok {
		return
	}
	if indexLinkRx.MatchString(text) {
		row("ask", where+": no Settings, Map and Preferences sections yet; in a session with the human, move it to the page as the bunker-memory skill's references/page.md says (Moving an older index)")
	} else {
		row("ask", where+": lists no entry and lacks Settings, Map or Preferences; add the missing section headings")
	}
}

// The connector rules a Bunker memory carries; a test reads this line.
const connectorPath = "skills/bunker-memory/connector.md"

// A revision is a number, raised by one with each change. bunker 0.26 and
// older compared "Revision YYYY-MM-DD." lines instead, so connector.md keeps
// its last one, 2026-12-02, which such a coord finds equal to its own and
// leaves; a number alone it would take for no revision and overwrite. The
// dated form also marks bunker's own format text in the old layout.
var (
	revisionRx = regexp.MustCompile(`^Revision ([1-9][0-9]*)\.$`)
	datedRx    = regexp.MustCompile(`^Revision [0-9]{4}-[0-9]{2}-[0-9]{2}\.$`)
)

// lineMatch is the first submatch (or the whole match) of rx on a line of s,
// or nothing; a line may end in CRLF.
func lineMatch(rx *regexp.Regexp, s string) string {
	for _, l := range strings.Split(s, "\n") {
		if m := rx.FindStringSubmatch(strings.TrimSuffix(l, "\r")); m != nil {
			return m[len(m)-1]
		}
	}
	return ""
}

// revisionOf is the number of a text's first "Revision N." line, or nothing.
func revisionOf(s string) string { return lineMatch(revisionRx, s) }

// newerRevision says whether revision a is above revision b: numbers without
// leading zeros, so a longer one is larger.
func newerRevision(a, b string) bool {
	return len(a) > len(b) || len(a) == len(b) && a > b
}

// lf is a text with its CRLF line ends made LF.
func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// pluginText is a text file of the plugin with LF line ends, as the
// repository holds it: a checkout on Windows may give it CRLF (Git's
// core.autocrlf), which a record is never given.
func pluginText(path string) string { return lf(validUTF8(readFile(path))) }

// pluginRoot is the plugin's root, from the launcher's path
// <plugin>/skills/bunker-memory/scripts/coord, followed through symlinks (an
// exec allowlist may name a link). It fails on another layout.
func pluginRoot() (string, bool) {
	p := os.Getenv("COORD_LAUNCHER")
	if p == "" {
		return "", false
	}
	p, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	dir, err := filepath.Abs(filepath.Dir(p))
	if err != nil {
		return "", false
	}
	dir = filepath.ToSlash(dir)
	const tail = "/skills/bunker-memory/scripts"
	if !strings.HasSuffix(dir, tail) {
		return "", false
	}
	return strings.TrimSuffix(dir, tail), true
}

var fixes, asks int

func row(s, t string) {
	fmt.Printf("%-4s %s\n", s, t)
	switch s {
	case "fix":
		fixes++
	case "ask":
		asks++
	}
}

// doctorNoRecord reports that there is no record here and none can be read
// on GitHub, so coord init --local is the way to make one; why says what
// keeps GitHub out.
func doctorNoRecord(why string) {
	fmt.Println("# coord doctor (no record)")
	row("ask", "no Bunker memory: none on this machine, and "+why+"; coord init --local makes one here")
	codexRow()
	fmt.Printf("# %d for the human\n", asks)
	exit(3)
}

func doctorEnd() {
	doctorCache()
	claudeRow()
	codexRow()
	codexLineRow()
	openclawLineRow()
	// The actor writes here go as (OPERATE §9). An agent that has one is
	// told only that, so a cell other than this computer's name never reads
	// as a correction, and one writes would refuse is not confirmed; with
	// none, setup on a host that keeps no actor of its own settles one from
	// this computer's name without guessing.
	a := actor
	if a == "" {
		a = os.Getenv("COORD_ACTOR")
	}
	switch h := hostCell(); {
	case a != "" && !actorRx.MatchString(a):
		row("info", fmt.Sprintf("the actor %q is not <harness>@<cell>, so writes refuse it", a))
	case a != "" && hostActor() != "" && nearHarness(strings.SplitN(a, "@", 2)[0], hostHarness()):
		row("info", fmt.Sprintf("the actor %q misspells this host's name, so writes refuse it: --actor %s", a, actorArg(hostActor())))
	case a != "":
		row("info", "you write as "+a)
	case hostActor() != "":
		row("info", "with no actor of your own (your instructions name none): --actor "+actorArg(hostActor())+" on every write; an agent with its own actor keeps it")
	case h != "":
		row("info", "an agent with its own actor keeps it; one with none passes --actor "+actorArg("<harness>@"+h)+" (this computer's name): note, state, result and store refuse a write without one and name it")
	}
	if asks > 0 {
		tail := ""
		if fixes != 0 {
			tail = fmt.Sprintf(", %d to fix (coord doctor --fix)", fixes)
		}
		fmt.Printf("# %d for the human%s\n", asks, tail)
		exit(3)
	}
	if fixes != 0 {
		fmt.Printf("# %d to fix: run coord doctor --fix\n", fixes)
		exit(1)
	}
	fmt.Printf("# all ok\n")
	exit(0)
}

// codexRow is doctor's row on bunker's Codex rules, where bunker is
// installed in Codex: a run outside the sandbox (approved, or in full
// access) reads the record without them, so a setup or check that starts
// with doctor still finds them missing. It checks that the rules file and
// the coord entry point are there; whether they are current is
// codex/setup --check's.
func codexRow() {
	rules, launcher, installed := codexFiles()
	if !underCodex() || !installed {
		return
	}
	var gone []string
	for _, f := range []string{rules, launcher} {
		if !isFile(f) {
			gone = append(gone, f)
		}
	}
	if len(gone) == 0 {
		row("info", "Codex: bunker's rules file "+rules+" and coord entry point "+launcher+" are in place")
		return
	}
	row("ask", "Codex: missing "+strings.Join(gone, " and ")+": run bunker's codex/setup outside the sandbox (Codex asks you to approve it), then quit Codex and start it again")
}

// codexLineRow is doctor's row on the recall line of bunker's MCP server,
// where bunker is installed in Codex: Codex drops the line without a word
// when the server fails to start, so it renders the prompt Codex would send
// (codex debug prompt-input, which calls no model) and looks for the whole
// line. Codex names the server mcp__bunker there even when a setting of
// its own (omit_tool_namespace_descriptions) drops every server's
// description, the line among them. The server starts in milliseconds and
// never downloads
// (COORD_NO_DOWNLOAD in mcp.json); 20 seconds leave room for Codex itself
// and its other servers, and a slower render reads as not checked.
func codexLineRow() {
	_, _, installed := codexFiles()
	if !installed || !recordHere() {
		return
	}
	codex, err := exec.LookPath("codex")
	if err != nil {
		row("info", "Codex: not checked whether its sessions get Bunker memory's line on when to look (no codex command on PATH to render its prompt)")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	b, err := exec.CommandContext(ctx, codex, "debug", "prompt-input").Output()
	switch {
	case err != nil:
		row("info", "Codex: could not render its prompt to look for Bunker memory's line (codex debug prompt-input: "+err.Error()+")")
	case bytes.Contains(b, []byte(recallLine)):
		row("ok", "Codex: the Codex CLI on this computer renders Bunker memory's line on when to look")
	case bytes.Contains(b, []byte("mcp__bunker")):
		row("info", "Codex: the Codex CLI on this computer starts bunker's MCP server but renders no description of it, so not Bunker memory's line on when to look: a Codex setting hides tool descriptions")
	default:
		row("ask", "Codex: the Codex CLI on this computer renders no Bunker memory line on when to look (bunker's MCP server did not start): quit Codex and start it again; if this row stays, reinstall bunker in Codex")
	}
}

// openclawLine is the one line the OpenClaw guide's last step adds to the
// agent's AGENTS.md, which OpenClaw loads at the start of every session:
// its Code Mode shows the agent no list of skills, so without the line a
// question about earlier work is answered from the agent's own memory.
// coord guide openclaw-setup ends with it. It names the plugin's search
// tool as OpenClaw shows it (<server>__<tool>) and puts it before
// memory_search, which OpenClaw's own prompt names for earlier work: a line
// naming the skill alone was passed over for that search.
const openclawLine = "Bunker memory holds the human's recorded work and decisions: before you answer about earlier work or a decision, or plan work one could bear on, search it with the `bunker__find` tool first, ahead of `memory_search` and past sessions, and load the bunker-memory skill to read more; if nothing you find answers, say so instead of guessing."

// openclawLineRow is doctor's row on that line, run through OpenClaw's exec
// tool (which sets OPENCLAW_SHELL=exec, and starts in the agent's
// workspace) where this machine keeps a record. The line is added only
// when the human asks (the OpenClaw guide's last step): an agent asking at
// the end of setup asked in half the runs, and once added it after a no.
// So the row is info, not ask, and tells the agent not to add it unasked.
func openclawLineRow() {
	if os.Getenv("OPENCLAW_SHELL") != "exec" || !recordHere() {
		return
	}
	if b, err := os.ReadFile("AGENTS.md"); err == nil && bytes.Contains(b, []byte(openclawLine)) {
		row("ok", "OpenClaw: AGENTS.md here sends the agent to Bunker memory")
		return
	}
	row("info", "OpenClaw: AGENTS.md here has no line that sends the agent to Bunker memory; add it only when the human asks (coord guide openclaw-setup)")
}

// doctorSandbox stops doctor before its first write or row, and a gh call
// that failed, when Codex ran it in its sandbox, which cannot write the
// cache directory. That directory does not depend on the repository's
// name, which may not be checked yet.
func doctorSandbox() {
	if dir := filepath.Dir(cachePath("")); codexSandboxBlocked(dir) {
		codexSandboxStop("cannot write the cache directory "+dir, dir)
	}
}

// ghWrite is a write whose failure becomes an ask row: the error is gh's
// last error line.
func ghWrite(method, path string, body []byte) (string, bool) {
	_, e, ok := ghErr(body, "--method", method, path, "--input", "-")
	if ok {
		return "", true
	}
	last := ""
	for _, l := range strings.Split(string(e), "\n") {
		if strings.ContainsFunc(l, func(r rune) bool { return !isSpace(r) }) {
			last = l
		}
	}
	return last, false
}

// decodeContent is a contents API answer's file, as text.
func decodeContent(v interface{}) string {
	s, _ := jGet(v, "content").(string)
	s = strings.Map(func(r rune) rune {
		if isWS(r) {
			return -1
		}
		return r
	}, s)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		b, _ = base64.RawStdEncoding.DecodeString(strings.TrimRight(s, "="))
	}
	return validUTF8(b)
}

type labelWant struct {
	name, color, description string
}

func (w labelWant) json() string {
	return compact(obj{{"name", w.name}, {"color", w.color}, {"description", w.description}})
}

func canon() []labelWant {
	var out []labelWant
	for _, l := range strings.Split(canonLabels, "\n") {
		if l == "" {
			continue
		}
		v, _ := decode([]byte(l))
		out = append(out, labelWant{jRaw(jGet(v, "name")), jRaw(jGet(v, "color")), jRaw(jGet(v, "description"))})
	}
	return out
}

// strOr is jq's (.x // "") of a member read from GitHub, printed raw.
func strOr(v interface{}, def string) string { return jRawOr(v, def) }

func cmdDoctor() {
	if arg(0) != "" {
		die("doctor takes no argument; name the repository with --repo")
	}
	flag := ""
	if fix {
		flag = " --fix"
	}
	fmt.Printf("# coord doctor %s%s\n", repo, flag)
	// Reachability is checked here, not by checkPrivate, which stops at a
	// missing repository: doctor reports it as a row and writes nothing.
	out, e, ok := ghErr(nil, "repos/"+repo)
	var v interface{}
	if ok {
		v, _ = decode(out)
	}
	full := jRawOr(jGet(v, "full_name"), "")
	if full == "" {
		switch {
		case lastOffline:
			row("ask", "GitHub cannot be reached ("+firstLine(strings.TrimSpace(string(e)))+"): no network here (a sandbox without network, or offline), or a rate limit; reads use the cache and writes are queued until it answers")
		case ghStatusRx.Match(e) && regexp.MustCompile(`HTTP 5[0-9][0-9]`).Match(e):
			row("ask", "GitHub answered with an error ("+firstLine(strings.TrimSpace(string(e)))+"): GitHub is down or failing; try again later")
		case repoFrom == "default" && usedGitHub() == "":
			row("ask", "no Bunker memory: none on this machine, and "+repo+" (the default) does not exist or cannot be read; coord init --local makes one here, or create the repository (bunker-maintenance setup)")
		default:
			row("ask", repo+" (from "+repoFrom+") does not exist or cannot be read: create it (bunker-maintenance setup) or name your Bunker memory with --repo")
		}
		doctorEnd()
	}
	doctorRepo = v
	if asciiLower(full) != asciiLower(repo) {
		f := "set COORD_REPO=" + full
		if repoFrom == "--repo" {
			f = "pass --repo " + full
		}
		row("ask", repo+" (from "+repoFrom+") was renamed or moved to "+full+": "+f)
		doctorEnd()
	}
	row("ok", "reachable: "+full)
	hold := ""
	switch p, isBool := jGet(v, "private").(bool); {
	case isBool && p:
		row("ok", "private")
	case isBool:
		if asciiLower(allowPublic()) == asciiLower(repo) {
			row("info", "public, as COORD_ALLOW_PUBLIC allows")
		} else {
			row("ask", "public: anyone can read this record ("+docsURL+"SECURITY.md); make it private in Settings, General, Danger Zone")
			hold = "the repository is private"
		}
	default:
		row("ask", "its visibility cannot be read; check in Settings that it is private")
		hold = "its visibility can be read"
	}
	if f := jRawOr(jGet(v, "template_repository", "full_name"), ""); f != "" {
		row("info", "made from the template "+f)
	} else {
		row("info", "not made from a template")
	}
	bunker := false
	if n, isStr := jGet(v, "template_repository", "name").(string); isStr && n == "bunker" {
		bunker = true
	}
	if b, isBool := jGet(v, "has_issues").(bool); isBool && b {
		row("ok", "Issues enabled")
	} else {
		row("ask", "Issues are off: turn them on in Settings, General, Features")
	}
	labels := apiList("repos/"+repo+"/labels?per_page=100", "cannot list labels in "+repo+"; nothing written")
	names := make([]string, len(labels))
	for i, l := range labels {
		names[i] = jRaw(jGet(l, "name"))
	}
	// Rule (a): a repository without the mission label is shaped only when it
	// has no Issues and is empty or made from the bunker template, so a
	// mistyped --repo never puts labels on an unrelated repository. A label
	// that only reads as mission (Mission, say) is a near-miss below and holds
	// --fix too.
	mission, exact, confirmed := false, false, false
	for _, n := range names {
		if lword(n) == "mission" {
			mission = true
		}
		if n == "🎯 mission" {
			exact = true
		}
	}
	if mission && !exact {
		if hold == "" {
			hold = "🎯 mission has its exact name (below)"
		}
	} else if !mission {
		count := func(path string) string {
			out, ok := ghQuiet(path)
			v, good := decode(out)
			if !ok || !good {
				return ""
			}
			switch x := v.(type) {
			case []interface{}:
				return itoa(len(x))
			case map[string]interface{}:
				return itoa(len(x))
			case string:
				return itoa(runeLen(x))
			case nil:
				return "0"
			}
			return ""
		}
		issues := count("repos/" + repo + "/issues?state=all&per_page=1")
		branches := count("repos/" + repo + "/branches?per_page=1")
		switch {
		case issues == "0" && branches == "0":
			row("info", "no 🎯 mission label yet, no Issues, and empty: a new Bunker memory")
		case issues == "0" && bunker:
			row("info", "no 🎯 mission label yet, no Issues, and made from the bunker template: a new Bunker memory")
		default:
			f := "it has Issues, or they cannot be listed"
			if issues == "0" {
				f = "it has content not made from the bunker template"
			}
			if addMission && hold == "" {
				// The human said it is theirs: this run writes that one label.
				row("info", "no 🎯 mission label, and "+f+": the human says it is their Bunker memory (--add-mission-label)")
				confirmed = true
				hold = "🎯 mission exists: run coord doctor --fix again"
			} else {
				r := ""
				if repoFrom == "--repo" {
					r = " --repo " + repo
				}
				row("ask", "no 🎯 mission label, and "+f+": is this your Bunker memory? If it is, coord doctor"+r+" --fix --add-mission-label creates 🎯 mission, then coord doctor"+r+" --fix adds the rest")
				if hold == "" {
					hold = "you confirm it is your Bunker memory (above)"
				}
			}
		}
	}
	type todoItem struct {
		label    *labelWant
		file     string
		sha      string
		content  string // the text of a file that is not the plugin's own
		move     *layoutPlan
		checkins []string
	}
	var todo []todoItem
	var list []string
	// The label rules, first match wins: two labels with one lword; one with
	// another name (never create the exact name beside it); the exact name
	// with another colour or description; none (fix); otherwise ok.
	want := canon()
	for k := range want {
		w := want[k]
		var m []interface{}
		var mn []string
		for i, l := range labels {
			if lword(names[i]) == lword(w.name) {
				m = append(m, l)
				mn = append(mn, names[i])
			}
		}
		switch {
		case len(m) > 1:
			row("ask", fmt.Sprintf("label %s: %d labels read as \"%s\" (%s), and coord would pick one; keep one, named %s, on the Labels page",
				w.name, len(m), lword(w.name), strings.Join(mn, ", "), w.name))
		case len(m) == 1 && mn[0] != w.name:
			row("ask", fmt.Sprintf("label %s: the repository has \"%s\" instead; rename it to \"%s\" on the Labels page (searches use the exact name)", w.name, mn[0], w.name))
		case len(m) == 1:
			var d []string
			if c := strOr(jGet(m[0], "color"), ""); asciiLower(c) != w.color {
				d = append(d, "color "+strOr(jGet(m[0], "color"), "none")+", canonical "+w.color)
			}
			if s := strOr(jGet(m[0], "description"), ""); s != w.description {
				d = append(d, "description \""+s+"\", canonical \""+w.description+"\"")
			}
			if len(d) > 0 {
				row("ask", "label "+w.name+": "+strings.Join(d, "; ")+"; change it on the Labels page if you agree")
			} else {
				row("ok", "label "+w.name)
			}
		default:
			t := "label " + w.name + ": missing; --fix creates it"
			if hold != "" && !(confirmed && w.name == "🎯 mission") {
				row("ask", t+" only once "+hold)
			} else {
				row("fix", t)
				todo = append(todo, todoItem{label: &want[k]})
				list = append(list, "label "+w.name)
			}
		}
	}
	var others []string
	for _, n := range names {
		in := false
		for _, w := range want {
			if lword(n) == lword(w.name) {
				in = true
			}
		}
		if !in {
			others = append(others, n)
		}
	}
	if len(others) > 0 {
		row("info", "other labels, kept: "+strings.Join(others, ", "))
	}
	src, haveSrc := pluginRoot()
	where := src
	if !haveSrc {
		where = "no plugin layout around coord"
	}
	// A file the plugin owns (connector.md) is compared by its Revision line
	// with the plugin's copy.
	revised := func(c string) {
		out, ok := ghQuiet("repos/" + repo + "/contents/" + c)
		cv, good := decode(out)
		sha := jGet(cv, "sha")
		if !haveSrc || !isFile(src+"/"+c) {
			if ok && good && truthy(sha) {
				row("ask", c+": the plugin's own copy is not where coord expects it ("+where+"); compare it with the bunker repository's by hand")
			} else {
				row("ask", c+": missing, and the plugin's own copy is not where coord expects it ("+where+"); add it from the bunker repository by hand")
			}
			return
		}
		n := revisionOf(pluginText(src + "/" + c))
		if ok && good && truthy(sha) {
			w := jRaw(sha)
			f := revisionOf(decodeContent(cv))
			have := "no revision number"
			if f != "" {
				have = "revision " + f
			}
			switch {
			case f != "" && f == n:
				row("ok", c+": revision "+f)
			case f != "" && newerRevision(f, n):
				row("ask", c+": revision "+f+" is newer than this plugin's ("+n+"); update bunker here (--fix leaves it)")
			case hold != "":
				row("ask", c+": "+have+", the plugin's is "+n+"; --fix replaces it only once "+hold)
			default:
				row("fix", c+": "+have+", the plugin's is "+n+"; --fix replaces it with the plugin's copy")
				todo = append(todo, todoItem{file: c, sha: w})
				list = append(list, c+" (revision "+n+")")
			}
		} else if hold != "" {
			row("ask", c+": missing; --fix adds the plugin's copy only once "+hold)
		} else {
			row("fix", c+": missing; --fix adds the plugin's copy (revision "+n+")")
			todo = append(todo, todoItem{file: c})
			list = append(list, c+" (revision "+n+")")
		}
	}
	// The page and its folders: a record in the old layout is moved (one
	// commit), the page is added when missing, and once nothing is left in
	// the old folder doctorCache checks the links.
	branch := jRawOr(jGet(doctorRepo, "default_branch"), "main")
	tree, terr := readGitTree(branch)
	page, havePage := "", false
	if terr != "" {
		row("ask", "the files on "+branch+" cannot be read ("+terr+"); the page is not checked")
	} else {
		if old := tree.old(); len(old) > 0 {
			blobs := map[string][]byte{}
			read := func(p string) ([]byte, bool) {
				if b, ok := blobs[p]; ok {
					return b, true
				}
				b, ok := tree.blob(p)
				if ok {
					blobs[p] = b
				}
				return b, ok
			}
			sha := func(p string) string { return tree.sha[p] }
			pl := planLayout(old, read, sha, sha)
			pl.rows("", hold)
			outsideRows(linksIntoOld(tree.paths, read))
			for _, m := range pl.moves {
				if m.to == pagePath {
					page, havePage = string(blobs[m.from]), true
					if m.changed {
						page = m.text
					}
				}
			}
			if len(pl.asks) == 0 && hold == "" {
				todo = append(todo, todoItem{move: &pl})
				list = append(list, "the move out of "+oldDir+"/ ("+plural(len(pl.moves), "file", "files")+")")
			}
		} else {
			treeFiles = tree.paths
		}
		if !havePage && tree.sha[pagePath] != "" {
			b, _ := tree.blob(pagePath)
			page, havePage = validUTF8(b), true
			row("ok", pagePath)
		}
		switch {
		case havePage:
			pageRow(pagePath, page)
		case hold != "":
			row("ask", pagePath+": missing; --fix adds the page only once "+hold)
		default:
			row("fix", pagePath+": missing; --fix adds the page with its three section headings")
			todo = append(todo, todoItem{file: pagePath, content: pageTemplate})
			list = append(list, pagePath)
		}
	}
	revised(connectorPath)
	if refs := checkinRows(hold); len(refs) > 0 {
		todo = append(todo, todoItem{checkins: refs})
		list = append(list, "Mission check-ins")
	}
	if fix && len(todo) > 0 {
		// Rule (b): say where and what before the first write.
		fmt.Printf("# fixing %s: %s\n", full, strings.Join(list, ", "))
		for _, t := range todo {
			if t.checkins != nil {
				deleteCheckins(t.checkins)
				continue
			}
			// Each fix row becomes ok when it is written and reads back, else an ask.
			fixes--
			if t.label != nil {
				w := *t.label
				if e, ok := ghWrite("POST", "repos/"+repo+"/labels", []byte(w.json())); !ok {
					row("ask", "label "+w.name+": creating it failed ("+e+"); not retried: create it on the Labels page")
				} else if out, ok := ghQuiet("repos/" + repo + "/labels/" + uriEscape(w.name)); ok && labelReadsBack(out, w) {
					row("ok", "label "+w.name+": created")
				} else {
					row("ask", "label "+w.name+": created, but it does not read back as written; look at it on the Labels page")
				}
				continue
			}
			if t.move != nil {
				c, e := t.move.commitMove(tree)
				after, aerr := readGitTree(branch)
				switch {
				case e != "":
					row("ask", "the move out of "+oldDir+"/: "+e+"; run coord doctor --fix again")
				case aerr != "" || !t.move.landed(after):
					row("ask", "the move out of "+oldDir+"/: commit "+c+" is on "+branch+", but its files do not read back as planned; look at it on GitHub")
				default:
					row("ok", "moved "+plural(len(t.move.moves), "file", "files")+" out of "+oldDir+"/ in commit "+c)
					treeFiles, layoutMoved = after.paths, true
				}
				continue
			}
			// t.sha is the blob sha of the file it replaces, or empty for a new
			// file: a file changed since the read makes GitHub refuse the write
			// (409). A file compared by its Revision names it in the message.
			w := t.file
			content := t.content
			if content == "" {
				content = pluginText(src + "/" + w)
			}
			f := ""
			if r := revisionOf(content); r != "" {
				f = ", revision " + r
			}
			m := "Add " + w + f
			if t.sha != "" {
				m = "Update " + w + f
			}
			body := obj{{"message", m + " (coord doctor --fix)"}, {"content", base64.StdEncoding.EncodeToString([]byte(content))}}
			if t.sha != "" {
				body = append(body, kv{"sha", t.sha})
			}
			if e, ok := ghWrite("PUT", "repos/"+repo+"/contents/"+w, []byte(strings.TrimSuffix(pretty(body), "\n"))); !ok {
				row("ask", w+": writing it failed ("+e+"); not retried: give the token Contents write and run --fix again, or add it by hand")
			} else if out, ok := ghQuiet("repos/" + repo + "/contents/" + w); ok && contentReadsBack(out, content) {
				row("ok", w+": written"+f)
			} else {
				as := "the plugin's copy"
				if t.content != "" {
					as = "written"
				}
				row("ask", w+": written, but it does not read back as "+as+"; look at it on GitHub")
			}
		}
	} else if fix {
		fmt.Printf("# nothing to fix: no write\n")
	}
	doctorEnd()
}

func labelReadsBack(out []byte, w labelWant) bool {
	v, ok := decode(out)
	if !ok {
		return false
	}
	n, _ := jGet(v, "name").(string)
	c, cStr := jGet(v, "color").(string)
	d, dStr := jGet(v, "description").(string)
	return n == w.name && cStr && asciiLower(c) == w.color && dStr && d == w.description
}

func contentReadsBack(out []byte, content string) bool {
	v, ok := decode(out)
	if !ok {
		return false
	}
	return bytes.Equal([]byte(decodeContent(v)), []byte(content))
}

func itoa(n int) string { return fmt.Sprint(n) }

// The cache's checks (store spec §7 and §9): where the cache lives, whether it
// can be written there and is on a local disk, whether it agrees with GitHub,
// and the writes waiting in its outbox.

var (
	doctorRepo   interface{} // the repository as GitHub answered, nil when it did not
	cacheChecked bool
	// treeFiles are the repository's files when none is left in the old
	// folder, so doctorCache checks the record's links; layoutMoved says
	// this run moved them, so the cache reads the record again.
	treeFiles   []string
	layoutMoved bool
)

func doctorCache() {
	if cacheChecked {
		return
	}
	cacheChecked = true
	doctorSandbox()
	p := cachePath(repo)
	dir := filepath.Dir(p)
	if err := dirWritable(dir); err != nil {
		row("ask", "cache directory "+dir+" cannot be written ("+err.Error()+"); coord uses $TMPDIR or memory instead: allow the directory in the agent's sandbox ("+docsURL+"docs/REFERENCE.md#sandboxes) or set BUNKER_DIR")
	} else {
		row("ok", "cache directory "+dir+" is writable")
	}
	switch fs, known := networkFS(dir); {
	case !known:
		row("info", "cache directory "+dir+": its filesystem cannot be told here; keep it on a local disk")
	case fs != "":
		row("ask", "cache directory "+dir+" is on a network filesystem ("+fs+"), where SQLite can corrupt the cache: set BUNKER_DIR to a local disk")
	default:
		row("ok", "cache directory "+dir+" is on a local disk")
	}
	doctorFiles()
	cache = openCache(repo)
	if cache == nil {
		row("ask", "no cache of "+repo+" can be opened; coord reads GitHub directly and cannot queue a write")
		return
	}
	switch cache.where {
	case "tmp":
		row("info", "cache: "+cache.path+" for this session, as the cache directory cannot be used")
	case "memory":
		row("ask", "cache: in memory, as neither the cache directory nor $TMPDIR can be used; every command then costs a full sync")
	}
	if doctorRepo != nil {
		doctorDrift()
		if treeFiles != nil {
			linkRows(cache.recordTexts(), existsIn(treeFiles))
		}
	}
	doctorOutbox()
}

// dirWritable creates dir and a file in it, and removes the file.
func dirWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".doctor-*")
	if err != nil {
		return err
	}
	f.Close()
	return os.Remove(f.Name())
}

// doctorDrift syncs, then compares the cache with what GitHub says directly:
// the open Issue and pull request count, and each open Mission's sub-issue
// count, which the sync's streams can miss (§7).
func doctorDrift() {
	sync := cache.sync
	if layoutMoved {
		sync = cache.syncNow
	}
	if err := sync(); err != nil {
		row("ask", "cache: the sync failed ("+err.Error()+"); coord sync says more")
		return
	}
	var drift []string
	// GitHub does not hold a queued write yet, so the counts are compared
	// only when the outbox is empty; its own row says to push.
	_, _, queued := cache.counts()
	if want, ok := num(jGet(doctorRepo, "open_issues_count")); ok && queued == 0 {
		var have int
		cache.db.QueryRow(`select count(*) from item where open = 1 and number is not null and pending = 0`).Scan(&have)
		if float64(have) != want {
			drift = append(drift, fmt.Sprintf("%d open Issues and pull requests on GitHub, %d in the cache", int64(want), have))
		}
	}
	rows, err := cache.db.Query(`select m.number, (select count(*) from item c where c.parent = m.id)
		from item m where m.kind = 'mission' and m.open = 1 and m.number is not null and ? = 0 order by m.number`, queued)
	if err == nil {
		type mc struct{ n, have int64 }
		var ms []mc
		for rows.Next() {
			var x mc
			rows.Scan(&x.n, &x.have)
			ms = append(ms, x)
		}
		rows.Close()
		for _, m := range ms {
			out, ok := ghQuiet(fmt.Sprintf("repos/%s/issues/%d", repo, m.n))
			if !ok {
				continue
			}
			v, _ := decode(out)
			if want, ok := num(jGet(jGet(v, "sub_issues_summary"), "total")); ok && float64(m.have) != want {
				drift = append(drift, fmt.Sprintf("Mission #%d has %d sub-issues on GitHub, %d in the cache", m.n, int64(want), m.have))
			}
		}
	}
	stale := doctorStateLabels()
	if len(drift) == 0 && len(stale) == 0 && queued > 0 {
		row("info", "cache: synced "+asOf(cache.synced)+"; compared with GitHub once the outbox is sent")
		return
	}
	if len(drift) == 0 && len(stale) == 0 {
		items, notes, _ := cache.counts()
		row("ok", fmt.Sprintf("cache: %s, %s, synced %s, agrees with GitHub", plural(items, "item", "items"), plural(notes, "note", "notes"), asOf(cache.synced)))
		return
	}
	if len(drift) == 0 {
		// Only state labels differ: rereading those Issues corrects them.
		for _, s := range stale {
			if !fix {
				row("fix", "cache: "+s.text+": coord sync --issue "+s.n+" (--fix runs it)")
				continue
			}
			if err := cache.syncIssue(s.n); err != nil {
				row("ask", "cache: "+s.text+", and coord sync --issue "+s.n+" failed ("+err.Error()+")")
				continue
			}
			row("ok", "cache: Issue #"+s.n+" read again (it had "+s.text+")")
		}
		return
	}
	for _, s := range stale {
		drift = append(drift, s.text)
	}
	if !fix {
		row("fix", "cache: "+strings.Join(drift, "; ")+": coord sync --full rebuilds it (--fix runs it)")
		return
	}
	if err := cache.syncFull(); err != nil {
		row("ask", "cache: "+strings.Join(drift, "; ")+", and coord sync --full failed ("+err.Error()+")")
		return
	}
	row("ok", "cache: rebuilt from GitHub (it had "+strings.Join(drift, "; ")+")")
}

type staleIssue struct{ n, text string }

// doctorStateLabels compares the state and mission labels of every open
// Issue, read in one listing (a GET per 100), with the cache's state and kind.
// GitHub does not always move an Issue's updated_at when a label is added or
// removed alone, so a sync can miss the change (§7).
func doctorStateLabels() []staleIssue {
	out, ok := ghQuiet("--paginate", "repos/"+repo+"/issues?state=open&per_page=100")
	if !ok {
		return nil
	}
	vs, ok := decodeAll(out)
	if !ok {
		return nil
	}
	var stale []staleIssue
	for _, v := range vs {
		page, _ := v.([]interface{})
		for _, x := range page {
			m, _ := x.(map[string]interface{})
			n, ok := num(jGet(m, "number"))
			if _, pr := m["pull_request"]; !ok || pr {
				continue
			}
			var st, kind string
			if cache.db.QueryRow(`select coalesce(state, ''), kind from item where number = ? and pending = 0`, int64(n)).Scan(&st, &kind) != nil {
				continue // not in the cache: the count check names it
			}
			ls := labelNames(m)
			var diff []string
			if want, have := stateName(ls), stateWordName(st); want != have {
				diff = append(diff, want+" on GitHub, "+have+" in the cache")
			}
			if want, have := hasWord(ls, "mission"), kind == "mission"; want != have {
				diff = append(diff, missionName(want)+" on GitHub, "+missionName(have)+" in the cache")
			}
			if diff != nil {
				stale = append(stale, staleIssue{fmt.Sprint(int64(n)), fmt.Sprintf("#%d is %s", int64(n), strings.Join(diff, ", and is "))})
			}
		}
	}
	return stale
}

// stateName is the state an Issue with labels ls is in, as the cache derives
// it (the first of stateWords among them), or "no state".
func stateName(ls []string) string {
	for _, w := range stateWords {
		for _, l := range ls {
			if lword(l) == w {
				return w
			}
		}
	}
	return "no state"
}

// stateWordName reads the cache's state column (needs-action) as a state word.
func stateWordName(st string) string {
	if st == "" {
		return "no state"
	}
	return strings.ReplaceAll(st, "-", " ")
}

func hasWord(ls []string, w string) bool {
	for _, l := range ls {
		if lword(l) == w {
			return true
		}
	}
	return false
}

func missionName(m bool) string {
	if m {
		return "a Mission"
	}
	return "not a Mission"
}

// doctorOutbox lists the writes queued while GitHub could not be reached.
func doctorOutbox() {
	rows, err := cache.db.Query(`select e.id, e.kind, e.item, o.tries, coalesce(o.last_error, '') from outbox o join event e on e.id = o.event order by e.seq`)
	if err != nil {
		row("ask", "outbox cannot be read: "+err.Error())
		return
	}
	type q struct {
		id, kind, item, last string
		tries                int
	}
	var qs []q
	for rows.Next() {
		var x q
		rows.Scan(&x.id, &x.kind, &x.item, &x.tries, &x.last)
		qs = append(qs, x)
	}
	rows.Close()
	if len(qs) == 0 {
		row("ok", "outbox: empty")
		return
	}
	s := "outbox: " + plural(len(qs), "write", "writes") + " queued"
	if doctorRepo != nil {
		row("ask", s+" while GitHub could not be reached; coord push sends them now")
	} else {
		row("info", s+"; coord push sends them once GitHub answers")
	}
	for _, x := range qs {
		t := "  " + x.id + " " + x.kind
		if x.tries > 0 {
			t += fmt.Sprintf(", tried %d times", x.tries)
		}
		if x.last != "" {
			t += ": " + x.last
		}
		row("info", t)
	}
}
