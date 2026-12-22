package main

// bunker's standing permission rules for Claude Code (docs/REFERENCE.md,
// Claude Code). claude/setup runs this program under the name
// bunker-claude-setup to write them, after Claude Code asked the human: no
// coord command and no argument reaches that, since the launchers always run
// it as coord-<version>-<os>-<arch>. Everything else here only reads: the
// inline-only mode the fixed launchers set, coord guide, the line pointing
// an agent at the fixed launchers, and doctor's row.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// inline is coord's inline-only mode (COORD_INLINE_ONLY), which bunker's
// fixed launchers in Claude Code set.
var inline = os.Getenv("COORD_INLINE_ONLY") != ""

// claudeConfig is the Claude Code configuration folder the plugin at root
// is installed in, as <config>/plugins/cache/<marketplace>/<name>/<version>,
// told by its location: CLAUDE_CONFIG_DIR may be gone from the commands
// Claude Code runs. A copy loaded in place (claude --plugin-dir, a
// local-path marketplace, a skills folder) cannot tell.
func claudeConfig(root string) (string, bool) {
	c := filepath.Dir(filepath.Dir(filepath.Dir(root)))
	if filepath.Base(c) != "cache" || filepath.Base(filepath.Dir(c)) != "plugins" {
		return "", false
	}
	return filepath.Dir(filepath.Dir(c)), true
}

// claudeLaunchers are the names setup writes into <config>/bunker.
var claudeLaunchers = []string{"coord", "lead-coord", "lead-digest"}

// claudeRules are the rules setup adds: one exact path per launcher, with a
// trailing " *" (which also matches the bare command), in forward slashes,
// as Claude Code's Bash tool runs them on Windows too. No Skill rule: a
// skill's load stays the host's question, since a rule cannot say which
// copy of the skill it lets in.
func claudeRules(dir string) []string {
	var r []string
	for _, n := range claudeLaunchers {
		r = append(r, "Bash("+filepath.ToSlash(dir)+"/"+n+" *)")
	}
	return r
}

// launcherMark is the first comment line of claude/launcher, by which
// --remove knows a launcher as bunker's.
const launcherMark = "# bunker's launcher for Claude Code."

// inlineOnly refuses, before anything is read or written, what coord does
// not run inline-only: a file read into the record, a file written out, and
// setup. Reads (which first send writes queued offline) and writes whose
// text is in the command line go on.
func inlineOnly() {
	why := inlineWhy()
	if why == "" {
		return
	}
	at := "the bunker-memory skill's scripts/coord"
	if root, ok := pluginRoot(); ok {
		at = root + "/skills/bunker-memory/scripts/coord (a lead's write: " + root + "/skills/bunker/scripts/lead-coord)"
	}
	die(why + ", which bunker's fixed launchers do not run (only reads, and writes with --body or --body-line): run the same command by " + at + ", where Claude Code asks outside a skill's turn; nothing written")
}

// inlineWhy says why the fixed launchers do not run this command, or "".
func inlineWhy() string {
	why := ""
	switch {
	case cmdName == "store":
		why = "store keeps a file in the record"
	case cmdName == "fetch":
		why = "fetch saves files into a folder"
	case cmdName == "init" || cmdName == "remote":
		why = cmdName + " sets up a record"
	case cmdName == "context-check":
		why = "context-check reads a folder of files"
	case cmdName == "page-line" && keySet:
		why = "page-line --key changes a line already on the page"
	case cmdName == "doctor" && (fix || clearOpt):
		why = "doctor --fix and --clear-files change the record or this computer"
	case bodyFile != "":
		why = "--body-file reads a file into the record"
	case noteFile != "":
		why = "--note-file reads a file into the record"
	case len(fileOpts) > 0:
		why = "--file keeps a file in the record"
	case claudeSet || openclawSet:
		why = "--claude-sessions and --openclaw-sessions read a file (lead-coord and lead-digest read the sessions themselves)"
	}
	return why
}

// guideTopics are the reference files coord guide prints, a closed list:
// a name never becomes a path.
var guideTopics = [][2]string{
	{"claim", "skills/bunker/references/claim.md"},
	{"claude-code", "skills/bunker-maintenance/references/claude-code.md"},
	{"decisions", "skills/bunker/references/decisions.md"},
	{"desks", "skills/bunker/references/desks.md"},
	{"digest", "skills/bunker/references/digest.md"},
	{"files", "skills/bunker-memory/references/files.md"},
	{"handover", "skills/bunker/references/handover.md"},
	{"issues", "skills/bunker-memory/references/issues.md"},
	{"launch", "skills/bunker/references/launch.md"},
	{"local", "skills/bunker-maintenance/references/local.md"},
	{"missions", "skills/bunker/references/missions.md"},
	{"openclaw", "skills/bunker/references/openclaw.md"},
	{"openclaw-setup", "skills/bunker-maintenance/references/openclaw-setup.md"},
	{"page", "skills/bunker-memory/references/page.md"},
	{"publish", "skills/bunker/references/publish.md"},
	{"read", "skills/bunker-memory/references/read.md"},
	{"recall", "skills/bunker-memory/references/recall.md"},
	{"record", "skills/bunker/references/record.md"},
	{"report-format", "skills/bunker/references/report-format.md"},
	{"runs", "skills/bunker-memory/references/runs.md"},
	{"workers", "skills/bunker/references/workers.md"},
	{"write", "skills/bunker-memory/references/write.md"},
}

// cmdGuide prints one topic from the plugin the launcher belongs to.
func cmdGuide() {
	names := []string{"changes", "mission"}
	for _, t := range guideTopics {
		names = append(names, t[0])
	}
	sort.Strings(names)
	if len(args) == 0 {
		fmt.Println(strings.Join(names, "\n"))
		exit(0)
	}
	if len(args) > 1 && !(len(args) == 2 && args[0] == "changes") {
		die("coord guide takes one topic: " + strings.Join(names, ", "))
	}
	t := args[0]
	if strings.ContainsAny(t, `/\`) || strings.Contains(t, "..") {
		die("coord guide takes a topic's name, not a path: " + strings.Join(names, ", "))
	}
	root, ok := pluginRoot()
	if !ok {
		die("coord guide reads the plugin's own files: run it by the launcher, skills/bunker-memory/scripts/coord")
	}
	switch t {
	case "mission":
		fmt.Print(mdSection(pluginText(filepath.Join(root, "README.md")), "## Mission and Task"))
		guideActor()
		exit(0)
	case "changes":
		fmt.Print(changesSince(pluginText(filepath.Join(root, "CHANGELOG.md")), arg(1)))
		guideActor()
		exit(0)
	}
	for _, g := range guideTopics {
		if g[0] == t {
			fmt.Print(pluginText(filepath.Join(root, filepath.FromSlash(g[1]))))
			if t == "claude-code" {
				fmt.Print(claudeReach(root))
			}
			if t == "openclaw-setup" {
				fmt.Print("\n```text\n" + openclawLine + "\n```\n")
			}
			guideActor()
			exit(0)
		}
	}
	die("no guide topic " + t + "; the topics are " + strings.Join(names, ", "))
}

// mdSection is the part of a Markdown text from the line head up to the
// next heading of its level or higher.
func mdSection(text, head string) string {
	level := strings.Index(head, " ")
	var b strings.Builder
	on := false
	for _, l := range strings.SplitAfter(text, "\n") {
		t := strings.TrimRight(l, "\r\n")
		if on && strings.HasPrefix(t, "#") {
			if n := strings.Index(t, " "); n > 0 && n <= level && strings.Trim(t[:n], "#") == "" {
				break
			}
		}
		on = on || t == head
		if on {
			b.WriteString(l)
		}
	}
	return b.String()
}

// changesSince is every section of the changelog newer than the version
// old, or, with old "", newer than the newest earlier coord this computer
// keeps: what changed since the version that ran here before. With
// neither, it is the newest section and a line saying so. The Unreleased
// section, which a pull request adds to and a release renames, is never
// one: no installed copy has those changes yet.
func changesSince(text, old string) string {
	if old == "" {
		old = earlierCoord()
	}
	if old != "" && !semverRx.MatchString(old) {
		die("coord guide changes takes the version it was updated from, as 0.33.7; got " + old)
	}
	var b strings.Builder
	n := 0
	for _, sec := range strings.SplitAfter(text, "\n## ")[1:] {
		v := strings.TrimSpace(strings.SplitN(sec, "\n", 2)[0])
		if v == "Unreleased" {
			continue
		}
		if old != "" && semverRx.MatchString(v) && !semverLess(old, v) || old == "" && n == 1 {
			break
		}
		b.WriteString("## " + strings.TrimSuffix(sec, "## "))
		n++
	}
	switch {
	case old == "":
		return "(the version this computer ran before is not known: coord guide changes <that version> shows every section since)\n\n" + b.String()
	case n == 0:
		return "nothing in the changelog is newer than " + old + "\n"
	}
	return "# Changes since " + old + ", newest first\n\n" + b.String()
}

var semverRx = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

// semverLess says a < b for two versions semverRx matches.
func semverLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := range pa {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x < y
		}
	}
	return false
}

// earlierCoord is the version the launcher named in "(was X)": of the
// binaries an earlier version left in bunker's data directory, other than
// this version's, the newest by time; "" when there is none.
func earlierCoord() string {
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}
	tail := "-" + runtime.GOOS + "-" + runtime.GOARCH + exe
	best, at := "", time.Time{}
	ms, _ := filepath.Glob(filepath.Join(dataDir(), "bin", "coord-*"+tail))
	for _, m := range ms {
		v := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(m), "coord-"), tail)
		st, err := os.Stat(m)
		if err != nil || !st.Mode().IsRegular() || v == version || !semverRx.MatchString(v) {
			continue
		}
		if best == "" || st.ModTime().After(at) {
			best, at = v, st.ModTime()
		}
	}
	return best
}

// guideActor ends a guide with the language to write in, since the guide's
// own English is what a session read last, and the actor: the one set, else
// this host's as the default for a session whose instructions name none, so
// a session's first write needs no refusal to learn it.
func guideActor() {
	fmt.Print("\nWrite to the human, and every note, in the human's language (the page's, else the one they write in).\n")
	if a := os.Getenv("COORD_ACTOR"); actorRx.MatchString(a) {
		fmt.Printf("Your actor: --actor %s, on every write.\n", actorArg(a))
	} else if a := hostActor(); a != "" {
		fmt.Printf("With no actor of your own (your instructions name none): --actor %s, on every write.\n", actorArg(a))
	}
}

// grant is what Claude Code's user settings and <config>/bunker hold of
// bunker's rules and launchers.
type grant struct {
	settings string   // the user settings file
	dir      string   // <config>/bunker
	have     []string // bunker's rules found
	lacking  []string // bunker's rules and launchers missing or not current
	managed  bool     // managed settings allow only their own rules
	broken   string   // why the settings cannot be read
}

func (g grant) state() string {
	switch {
	case len(g.lacking) == 0:
		return "present"
	case len(g.have) == 0 && len(g.lacking) == len(claudeRules(""))+len(claudeLaunchers):
		return "missing"
	}
	return "stale"
}

// rawJSON is a number as the settings file wrote it, printed back the same.
type rawJSON string

// parseOrdered reads JSON keeping each object's members in their order and
// each number as written, so a rewrite changes only what it means to.
func parseOrdered(b []byte) (interface{}, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var value func() (interface{}, error)
	value = func() (interface{}, error) {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch x := t.(type) {
		case json.Delim:
			switch x {
			case '{':
				o, seen := obj{}, map[string]bool{}
				for dec.More() {
					k, err := dec.Token()
					if err != nil {
						return nil, err
					}
					v, err := value()
					if err != nil {
						return nil, err
					}
					if seen[k.(string)] {
						return nil, errors.New("the key " + k.(string) + " twice")
					}
					seen[k.(string)] = true
					o = append(o, kv{k.(string), v})
				}
				_, err := dec.Token()
				return o, err
			case '[':
				a := []interface{}{}
				for dec.More() {
					v, err := value()
					if err != nil {
						return nil, err
					}
					a = append(a, v)
				}
				_, err := dec.Token()
				return a, err
			}
			return nil, errors.New("unexpected " + x.String())
		case json.Number:
			return rawJSON(x), nil
		}
		return t, nil
	}
	v, err := value()
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("more than one value")
	}
	return v, nil
}

// bom is the mark Windows editors put at the start of a UTF-8 file; a
// settings file keeps it, or its absence, when rewritten.
var bom = []byte("\xef\xbb\xbf")

// readSettings reads the user settings: the whole file as an ordered
// object, and its permissions.allow list. A file that is missing reads as
// empty; one that is not a JSON object, or whose permissions or allow is
// of another type, is refused.
func readSettings(path string) (top obj, allow []interface{}, raw []byte, err error) {
	raw, err = os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return obj{}, nil, nil, nil
	}
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%s cannot be read (%v)", path, err)
	}
	v, perr := parseOrdered(bytes.TrimPrefix(raw, bom))
	top, isObj := v.(obj)
	if perr != nil || !isObj {
		why := "not a JSON object, as Claude Code's settings are"
		if perr != nil && strings.HasPrefix(perr.Error(), "the key ") {
			why = "an object with " + perr.Error() + ", which reads either way"
		}
		return nil, nil, nil, fmt.Errorf("%s is %s; fix it first", path, why)
	}
	p := top.get("permissions")
	if p == nil {
		return top, nil, raw, nil
	}
	po, ok := p.(obj)
	if !ok {
		return nil, nil, nil, fmt.Errorf("%s: permissions is not an object", path)
	}
	switch a := po.get("allow").(type) {
	case nil:
	case []interface{}:
		allow = a
	default:
		return nil, nil, nil, fmt.Errorf("%s: permissions.allow is not a list", path)
	}
	return top, allow, raw, nil
}

// managedDirs are where Claude Code reads managed settings files. MDM
// profiles, the registry and settings from claude.ai are not read here.
func managedDirs() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"/Library/Application Support/ClaudeCode"}
	case "linux":
		return []string{"/etc/claude-code"}
	case "windows":
		return []string{`C:\Program Files\ClaudeCode`}
	}
	return nil
}

// managedRulesOnly says whether a managed settings file in dirs sets
// allowManagedPermissionRulesOnly, which makes Claude Code ignore the
// rules in the user settings.
func managedRulesOnly(dirs []string) bool {
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "managed-settings.d", "*.json"))
		for _, f := range append([]string{filepath.Join(d, "managed-settings.json")}, files...) {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			var m map[string]interface{}
			if json.Unmarshal(bytes.TrimPrefix(b, bom), &m) == nil && m["allowManagedPermissionRulesOnly"] == true {
				return true
			}
		}
	}
	return false
}

// launcherText is claude/launcher of root with its folders filled in: the
// folder Claude Code installs each of bunker's versions in, and bunker, the
// bunker folder whose bin the launchers take coord's program from whatever
// BUNKER_DIR says, shell-quoted; in forward slashes, which Git Bash's
// patterns need on Windows. A plugins folder whose name holds a quote or a
// line break, which no rule names anyway, fills in nothing.
func launcherText(root, bunker string) (string, bool) {
	pre, post, ok := launcherParts(root)
	return pre + shQuote(bunker) + post, ok && bunker != ""
}

// launcherParts is claude/launcher of root with its plugins folder filled
// in, cut where the bunker folder goes.
func launcherParts(root string) (string, string, bool) {
	b, err := os.ReadFile(filepath.Join(root, "claude", "launcher"))
	plugins := filepath.ToSlash(filepath.Dir(root))
	pre, post, ok := strings.Cut(strings.ReplaceAll(string(b), "@PLUGINS@", plugins), "@BUNKER@")
	if err != nil || !ok || strings.ContainsAny(plugins, "'\r\n") {
		return "", "", false
	}
	return pre, post, true
}

// setupPin is the bunker folder whose bin holds the program running this,
// which setup writes into the launchers.
func setupPin() string {
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err != nil {
		return ""
	}
	return filepath.ToSlash(filepath.Dir(filepath.Dir(exe)))
}

// installedPin is the bunker folder the installed launcher p takes coord's
// program from, read from the file itself, when p is root's launcher text
// with a folder filled in; "" for a launcher of another version or one
// written before launchers took their program from a fixed folder.
func installedPin(root, p string) string {
	pre, post, ok := launcherParts(root)
	b, err := os.ReadFile(p)
	t := string(b)
	if !ok || err != nil || !strings.HasPrefix(t, pre) || !strings.HasSuffix(t, post) || len(t) < len(pre)+len(post) {
		return ""
	}
	q := t[len(pre) : len(t)-len(post)]
	if len(q) < 2 || q[0] != '\'' || q[len(q)-1] != '\'' {
		return ""
	}
	dir := strings.ReplaceAll(q[1:len(q)-1], `'\''`, "'")
	if dir == "" || shQuote(dir) != q {
		return ""
	}
	return dir
}

// shQuote is s as one single-quoted shell word.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// windowsSetup says this program runs as claude/setup's writer on Windows,
// where Git Bash passes no program name: the setup script names the plugin
// it is part of in BUNKER_CLAUDE_SETUP and as the argument, and never
// behind the fixed launchers, whose inline-only mode no command lifts.
func windowsSetup() bool {
	return runtime.GOOS == "windows" && os.Getenv("COORD_INLINE_ONLY") == "" && len(os.Args) == 3 &&
		os.Args[2] != "" && os.Getenv("BUNKER_CLAUDE_SETUP") == os.Args[2]
}

// claudeReach is what coord guide claude-code adds for this install: the
// exact rules, the files they touch and the commands that add and remove
// them, so the human sees them before setup asks.
func claudeReach(root string) string {
	config, ok := claudeConfig(root)
	switch {
	case !ok:
		return "\nThis copy of bunker, " + root + ", is loaded in place (claude --plugin-dir, a local-path marketplace, a skills folder), not installed in a Claude Code configuration folder, so setup writes no rules for it.\n"
	}
	dir := filepath.Join(config, "bunker")
	if !ruleNamable(dir) {
		return "\n" + unnamable(dir) + ", and setup writes nothing.\n"
	}
	var b strings.Builder
	b.WriteString("\nFor this install, in Claude Code's configuration folder " + config + ":\n")
	b.WriteString("- The rules, added to \"permissions\" \"allow\" in " + filepath.Join(config, "settings.json") + ":\n")
	for _, r := range claudeRules(dir) {
		b.WriteString("    " + r + "\n")
	}
	b.WriteString("- The launchers, written in " + dir + ": coord, lead-coord and lead-digest.\n")
	// The backup line states this install's fact, so an offer cannot
	// promise one where there is no settings file.
	settings := filepath.Join(config, "settings.json")
	if _, err := os.Lstat(settings); err != nil {
		b.WriteString("- Backup: none, as there is no settings file yet; setup creates it.\n")
	} else if len(readGrant(config, "", "", nil).have) == 0 {
		b.WriteString("- Backup: the settings file as it is before the rules, kept as " + settings + ".bunker-backup.\n")
	}
	r := filepath.ToSlash(root)
	b.WriteString("- Set up: '" + r + "/claude/setup'\n")
	b.WriteString("- Remove: '" + r + "/claude/setup' --remove\n")
	b.WriteString("- A file into or out of the record, and setup: by " + r + "/skills/bunker-memory/scripts/coord, which asks in a later turn and not in the turn that loaded a bunker skill, as before.\n")
	return b.String()
}

// readGrant compares what is there with what setup writes. root is the
// plugin whose launcher text counts as current ("" compares presence
// only), with pin as its bunker folder; with pin "", the folder the
// installed coord launcher names, so a launcher setup pinned elsewhere
// is current and one from before the pin is not.
func readGrant(config, root, pin string, managed []string) grant {
	dir := filepath.Join(config, "bunker")
	g := grant{settings: filepath.Join(config, "settings.json"), dir: dir, managed: managedRulesOnly(managed)}
	_, allow, _, err := readSettings(g.settings)
	if err != nil {
		g.broken = err.Error()
	}
	for _, r := range claudeRules(dir) {
		found := false
		for _, a := range allow {
			found = found || a == r
		}
		if found {
			g.have = append(g.have, r)
		} else {
			g.lacking = append(g.lacking, r)
		}
	}
	want, known := "", false
	if _, _, ok := launcherParts(root); root != "" && ok {
		if pin == "" {
			pin = installedPin(root, filepath.Join(dir, "coord"))
		}
		want, known = launcherText(root, pin)
		if pin == "" {
			want, known = "", true
		}
	}
	for _, n := range claudeLaunchers {
		if p := filepath.Join(dir, n); !launcherOK(p, want, known) {
			g.lacking = append(g.lacking, p)
		}
	}
	return g
}

// launcherOK says p is a launcher that runs: a file that can be run (on
// Windows, where Git Bash runs any script, a file), and with the text want
// where it is known.
func launcherOK(p, want string, known bool) bool {
	b, err := os.ReadFile(p)
	st, serr := os.Lstat(p)
	return err == nil && serr == nil && st.Mode().IsRegular() && (runtime.GOOS == "windows" || st.Mode().Perm()&0o100 != 0) && (!known || string(b) == want)
}

// claudeHint points an agent in Claude Code that ran the plugin's own
// launcher at the fixed ones, once the human has set them up: a later turn
// runs without asking only by those paths. Launchers that are not this
// version's text with the folder they name (an earlier version's) get a
// line to set them up again instead.
func claudeHint() {
	switch cmdName {
	case "", "session-start", "mcp", "help", "-h", "--help", "version":
		return
	}
	if os.Getenv("CLAUDECODE") == "" || inline || inlineWhy() != "" {
		return
	}
	root, _ := pluginRoot()
	config, ok := claudeConfig(root)
	if !ok || helperShared() != nil {
		return
	}
	g := readGrant(config, root, "", nil)
	d := filepath.ToSlash(filepath.Join(config, "bunker"))
	if len(g.have) != len(claudeLaunchers) {
		return
	}
	if g.state() != "present" {
		errf("coord: bunker's Claude Code launchers in %s are not this bunker's: run bunker's Claude Code setup again (the bunker-maintenance skill's check, on \"I updated bunker\", offers it); until then run bunker's commands by this path\n", d)
		return
	}
	tool := ""
	if runtime.GOOS == "windows" {
		tool = " in the Bash tool"
	}
	errf("coord: in Claude Code, run bunker's commands from now on as %s/coord, %s/lead-coord and %s/lead-digest, each alone%s: the human allowed those paths (a --file, --body-file, store, fetch or setup command keeps this one)\n", d, d, d, tool)
}

// claudeRow is doctor's one row on the rules in Claude Code, only where
// one of bunker's rules is in the settings: information, never a fault,
// and never written by a check. Where none is (launchers a failed setup
// left, settings that do not read), it says nothing, so a check offers
// nothing; setup and coord guide claude-code report the rest.
// On Windows, where the launchers check nothing at each run, it names what
// another account could change (grantUnsafe).
func claudeRow() {
	if os.Getenv("CLAUDECODE") == "" {
		return
	}
	root, _ := pluginRoot()
	config, ok := claudeConfig(root)
	if !ok {
		return
	}
	g := readGrant(config, root, "", managedDirs())
	if len(g.have) == 0 {
		return
	}
	where := filepath.ToSlash(g.settings)
	unsafeNow := ""
	if runtime.GOOS == "windows" && !g.managed && g.state() == "present" {
		unsafeNow = grantUnsafe(config, root)
	}
	switch {
	case g.managed:
		row("info", "Claude Code: your organization's managed settings allow only their own permission rules, so bunker's rules in "+where+" are ignored")
	case unsafeNow != "":
		row("info", "Claude Code: bunker's permission rules are in "+where+", but "+unsafeNow+": remove them ('"+filepath.ToSlash(root)+"/claude/setup' --remove) or make that this account's alone")
	case g.state() == "present":
		row("info", "Claude Code: bunker's permission rules are in "+where)
	default:
		var short []string
		for _, l := range g.lacking {
			short = append(short, filepath.ToSlash(l))
		}
		row("info", "Claude Code: bunker's permission rules are stale, lacking "+strings.Join(short, ", "))
	}
}

var shellPlainRx = regexp.MustCompile(`^[A-Za-z0-9/._-]+$`)

// ruleNamable says whether a rule can name dir: past a drive letter, ASCII
// letters, digits and /._- only, and on Windows letters outside ASCII too,
// which the Bash tool takes unquoted (a Japanese account name), but no
// space of any width, dash or quote mark a shell or PowerShell may read
// as syntax, as codex/setup refuses.
func ruleNamable(dir string) bool {
	rest := strings.TrimPrefix(filepath.ToSlash(dir), filepath.VolumeName(dir))
	if rest == "" || !utf8.ValidString(rest) {
		return false
	}
	for _, r := range rest {
		switch {
		case r < utf8.RuneSelf:
			if !shellPlainRx.MatchString(string(r)) {
				return false
			}
		case runtime.GOOS != "windows", r >= 0x2013 && r <= 0x2015, r >= 0x2018 && r <= 0x201e, !unicode.IsPrint(r):
			return false
		}
	}
	return true
}

// unnamable is setup's refusal of a configuration folder no rule can name.
func unnamable(dir string) string {
	return dir + " has a space or a character a shell reads as syntax, so no rule can name bunker's launchers there: Claude Code keeps asking for bunker's commands on this account"
}

// claudeSetupMain is claude/setup's writer: add or remove bunker's rules
// and launchers. It takes no rule from its arguments: the rules come from
// the configuration folder the plugin at root is installed in alone.
func claudeSetupMain() {
	fail := func(msg string) {
		fmt.Fprintln(os.Stderr, "claude/setup: "+msg)
		os.Exit(2)
	}
	if len(os.Args) != 3 {
		fail("usage: claude/setup [--remove]")
	}
	mode := os.Args[1]
	root, err := filepath.EvalSymlinks(os.Args[2])
	config, ok := claudeConfig(root)
	if err != nil || !ok {
		fail(os.Args[2] + " is not a bunker installed in a Claude Code configuration folder's plugins/cache; nothing written")
	}
	dir := filepath.Join(config, "bunker")
	g := readGrant(config, root, setupPin(), managedDirs())
	if g.broken != "" {
		fail(g.broken + "; nothing written")
	}
	switch mode {
	case "remove":
		claudeRemove(g)
		os.Exit(0)
	case "add":
	default:
		fail("unknown mode " + mode)
	}
	if !ruleNamable(dir) {
		fail(unnamable(dir) + "; nothing written")
	}
	if g.managed {
		fail("your organization's managed settings allow only their own permission rules (allowManagedPermissionRulesOnly), so rules in " + g.settings + " would be ignored; bunker's commands keep asking; nothing written")
	}
	want, ok := launcherText(root, setupPin())
	if !ok {
		fail(root + " has no claude/launcher, or its folder has a quote or a line break in its name; nothing written")
	}
	if why := grantUnsafe(config, root); why != "" {
		fail(why + "; nothing written")
	}
	if st, err := os.Lstat(g.settings); err == nil && st.Mode()&os.ModeSymlink != 0 {
		fail(g.settings + " is a link, which a rewrite would replace with a file; add the rules by hand (coord guide claude-code lists them); nothing written")
	}
	if g.state() == "present" {
		fmt.Println("bunker's Claude Code rules and launchers are current; nothing written")
		os.Exit(0)
	}
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		fail("cannot create " + dir + " (" + err.Error() + "); nothing written")
	}
	var wrote []string
	for _, n := range claudeLaunchers {
		p := filepath.Join(dir, n)
		if launcherOK(p, want, true) {
			continue
		}
		if err := writeAtomic(p, []byte(want), 0o755); err != nil {
			fail("cannot write " + p + " (" + err.Error() + ")")
		}
		wrote = append(wrote, p)
	}
	// The rules present, the merge and whether a backup is kept all come
	// from this one read, the one saveSettings compares before its rename:
	// another setup that finished since the first read is seen here.
	top, allow, raw, rerr := readSettings(g.settings)
	if rerr != nil {
		fail(rerr.Error() + "; its rules are unchanged")
	}
	n := len(allow)
	for _, r := range claudeRules(dir) {
		found := false
		for _, a := range allow[:n] {
			found = found || a == r
		}
		if !found {
			allow = append(allow, r)
		}
	}
	if len(allow) > n {
		setAllow(&top, allow)
		saveSettings(g.settings, raw, len(allow)-n < len(claudeLaunchers), top, fail)
		wrote = append(wrote, g.settings)
	}
	if len(wrote) == 0 {
		fmt.Println("bunker's Claude Code rules and launchers are current; nothing written")
		os.Exit(0)
	}
	fmt.Println("wrote " + strings.Join(wrote, ", "))
	// An ask or deny rule wins over an allow rule: say so, and leave it.
	top, _, _, _ = readSettings(g.settings)
	if p, ok := top.get("permissions").(obj); ok {
		for _, k := range []string{"ask", "deny"} {
			list, _ := p.get(k).([]interface{})
			for _, r := range list {
				if s, ok := r.(string); ok && strings.Contains(s, filepath.ToSlash(dir)+"/") {
					fmt.Printf("your %s rule %s stays, and wins over bunker's allow rules\n", k, s)
				}
			}
		}
	}
}

// grantUnsafe says why what the launchers run, or the launchers, may be
// changed by another account. The launchers run whatever the plugins
// folder holds, so it, the version they run and its scripts with the
// folders down to them, the configuration folder, coord's program with its
// folder and the launchers with their own folder must be this account's
// alone; claude/launcher checks the same at every run, except on Windows,
// where setup and coord doctor check it.
func grantUnsafe(config, root string) string {
	dir := filepath.Join(config, "bunker")
	for _, p := range append([]string{config, filepath.Dir(root)}, launcherPaths(root)...) {
		if err := mine(p); err != nil {
			return err.Error()
		}
	}
	if err := helperShared(); err != nil {
		return err.Error() + ", so bunker's launchers would run nothing from there: a bunker folder shared with a group gets no standing rules, and Claude Code keeps asking for bunker's commands"
	}
	for _, p := range append([]string{dir}, filepath.Join(dir, "coord"), filepath.Join(dir, "lead-coord"), filepath.Join(dir, "lead-digest")) {
		if _, err := os.Lstat(p); err == nil {
			if err := mine(p); err != nil {
				return err.Error()
			}
		}
	}
	return ""
}

// helperShared says why the coord binary running this, or its bin folder,
// fails the test the plugin's coord applies under the fixed launchers: as
// where init --local --shared-group made the bunker folder a group's.
func helperShared() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := mine(filepath.Dir(exe)); err != nil {
		return err
	}
	return mine(exe)
}

// launcherPaths are the version folder, the scripts the launchers run and
// the folders down to them.
func launcherPaths(root string) []string {
	p := []string{root}
	for _, r := range []string{"skills", "skills/bunker-memory", "skills/bunker-memory/scripts", "skills/bunker-memory/scripts/coord",
		"skills/bunker", "skills/bunker/scripts", "skills/bunker/scripts/lead-coord", "skills/bunker/scripts/lead-digest"} {
		p = append(p, filepath.Join(root, filepath.FromSlash(r)))
	}
	return p
}

// mine says why p is not this account's alone: a link, another owner, or
// writable by others (by its group only where ownGroup says the group is
// the account's alone, as a umask of 002 leaves a new folder). Windows
// gives Go no owner and no write bits: there aclMine reads the owner and
// access list of p and of each folder above it up to the user folder.
func mine(p string) error {
	st, err := os.Lstat(p)
	switch {
	case err != nil:
		return err
	case st.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0:
		return errors.New(p + " is a link")
	case runtime.GOOS == "windows":
		return aclMine(p)
	case uidOf(st) != os.Getuid():
		return errors.New(p + " belongs to another account")
	case st.Mode().Perm()&0o002 != 0 || st.Mode().Perm()&0o020 != 0 && !ownGroup(gidOf(st)):
		return errors.New(p + " can be written by other accounts (chmod go-w)")
	}
	return nil
}

// ownGroup says whether gid is the account's primary group with no other
// member, as getent lists it; without getent, no group is.
func ownGroup(gid int) bool {
	u, err := user.Current()
	if err != nil || gid != os.Getgid() {
		return false
	}
	out, err := exec.Command("getent", "group", itoa(gid)).Output()
	f := strings.Split(strings.TrimSpace(string(out)), ":")
	return err == nil && len(f) == 4 && (f[3] == "" || f[3] == u.Username)
}

// setAllow puts allow back into top's permissions, adding either where it
// is missing and dropping either where it is left empty.
func setAllow(top *obj, allow []interface{}) {
	p, _ := top.get("permissions").(obj)
	if len(allow) == 0 {
		p = p.del("allow")
	} else {
		p = p.set("allow", allow)
	}
	if len(p) == 0 {
		*top = top.del("permissions")
	} else {
		*top = top.set("permissions", p)
	}
}

// saveSettings writes the settings atomically, keeping the file as it was
// before bunker's rules in <file>.bunker-backup (a file that holds them
// already, ours, is not kept there, nor a file that was not there), and
// stops when the file changed since it was read (Claude Code or the human
// writing it meanwhile): the new file is staged first, the check is the
// last step before the rename. A writer in the moment between the two is
// not caught; nothing locks. A stop leaves no staged file.
func saveSettings(path string, raw []byte, ours bool, top obj, fail func(string)) {
	mode := os.FileMode(0o600)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	b := []byte(pretty(top))
	if bytes.HasPrefix(raw, bom) {
		b = append(append([]byte{}, bom...), b...)
	}
	tmp, err := stage(path, b, mode)
	if err != nil {
		fail("cannot write " + path + " (" + err.Error() + "); its rules are unchanged")
	}
	stop := func(msg string) {
		os.Remove(tmp)
		fail(msg)
	}
	if raw != nil && !ours {
		if err := writeAtomic(path+".bunker-backup", raw, mode); err != nil {
			stop("cannot keep a backup of " + path + " (" + err.Error() + "); its rules are unchanged")
		}
	}
	now, err := os.ReadFile(path)
	if (err == nil) != (raw != nil) || !bytes.Equal(now, raw) {
		stop(path + " changed while this ran; run it again; its rules are unchanged")
	}
	if err := os.Rename(tmp, path); err != nil {
		stop("cannot write " + path + " (" + err.Error() + "); its rules are unchanged")
	}
}

// writeAtomic writes a file beside the target, then renames it over it.
func writeAtomic(path string, b []byte, mode os.FileMode) error {
	tmp, err := stage(path, b, mode)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, path)
}

// stage writes b, synced, to a new file beside path, and names it.
func stage(path string, b []byte, mode os.FileMode) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".")
	if err != nil {
		return "", err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// claudeRemove takes out exactly bunker's rules and the launchers that are
// bunker's, and the folder when nothing else is left in it.
func claudeRemove(g grant) {
	var gone []string
	if len(g.have) > 0 {
		top, allow, raw, _ := readSettings(g.settings)
		if st, err := os.Lstat(g.settings); err == nil && st.Mode()&os.ModeSymlink != 0 {
			fmt.Fprintln(os.Stderr, "claude/setup: "+g.settings+" is a link; remove bunker's rules in /permissions; nothing written")
			os.Exit(2)
		}
		keep := []interface{}{}
		ours := map[string]bool{}
		for _, r := range claudeRules(g.dir) {
			ours[r] = true
		}
		for _, a := range allow {
			if s, ok := a.(string); !ok || !ours[s] {
				keep = append(keep, a)
			}
		}
		setAllow(&top, keep)
		saveSettings(g.settings, raw, true, top, func(m string) {
			fmt.Fprintln(os.Stderr, "claude/setup: "+m)
			os.Exit(2)
		})
		gone = append(gone, strings.Join(g.have, ", ")+" from "+g.settings)
	}
	for _, n := range claudeLaunchers {
		p := filepath.Join(g.dir, n)
		b, err := os.ReadFile(p)
		if err == nil && strings.Contains(string(b), "\n"+launcherMark+" ") && os.Remove(p) == nil {
			gone = append(gone, p)
		}
	}
	if os.Remove(g.dir) == nil {
		gone = append(gone, g.dir)
	}
	if len(gone) == 0 {
		fmt.Println("no rule or launcher of bunker's here; nothing removed")
		return
	}
	fmt.Println("removed " + strings.Join(gone, "; "))
}
