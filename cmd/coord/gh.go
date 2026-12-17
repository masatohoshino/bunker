package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// GitHub is reached only through gh api, with the argument lists the bash
// coord used, over REST: a cloud session refuses GraphQL.

const (
	errPass    = iota // gh's error text goes to coord's stderr
	errDiscard        // it is dropped
)

// ghCall runs gh with args. stdin feeds --input -; errw takes gh's stderr
// (nil drops it). It reports whether gh exited 0.
func ghCall(stdin []byte, errw io.Writer, args ...string) ([]byte, bool) {
	if gateArmed && !gateDone && !inCheck {
		gateDone = true
		leadGate()
	}
	if local != nil {
		return localGH(stdin, errw, args)
	}
	beforeGH(args, stdin)
	ghSlots <- struct{}{}
	defer func() { <-ghSlots }()
	cmd := exec.Command("gh", args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, e bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &e
	err := cmd.Run()
	if err != nil {
		doctorSandbox()
	}
	// A write GitHub did not answer is queued (exit 5) before its error shows.
	afterGH(args, e.String(), err == nil)
	if errw != nil {
		errw.Write(e.Bytes())
	}
	return out.Bytes(), err == nil
}

// ghWidth is the most gh processes one coord runs at once, each one request
// to GitHub: the sync's wave (syncWidth) with the repository check and the
// listings read beside it, and the commits a digest reads. A call past it
// waits for a slot. GitHub allows 100 concurrent requests for a token, and
// two or three coords may run at once.
const ghWidth = 32

var ghSlots = make(chan struct{}, ghWidth)

// ghAnswer is the answer of one gh api call: its output, gh's error text,
// and whether it exited 0.
type ghAnswer struct {
	out, e []byte
	ok     bool
}

// ghEach runs gh api GET on each path, ghWidth at most at once, and gives
// each answer in the order of paths; nothing goes to stderr. A local record
// answers them one at a time.
func ghEach(paths []string) []ghAnswer {
	got := make([]ghAnswer, len(paths))
	var wg sync.WaitGroup
	for i, p := range paths {
		if local != nil {
			got[i].out, got[i].e, got[i].ok = ghErr(nil, p)
			continue
		}
		wg.Add(1)
		go func(i int, p string) {
			defer wg.Done()
			got[i].out, got[i].e, got[i].ok = ghErr(nil, p)
		}(i, p)
	}
	wg.Wait()
	return got
}

// underCodex says whether Codex runs this process: it sets CODEX_THREAD_ID
// for every command. A queued write replayed (COORD_REPLAY) carries the id
// of the thread that queued it, for attribution only.
func underCodex() bool {
	return os.Getenv("CODEX_THREAD_ID") != "" && os.Getenv("COORD_REPLAY") == ""
}

// codexSandboxMarked says whether Codex marked its sandbox: CODEX_SANDBOX
// (macOS) or CODEX_SANDBOX_NETWORK_DISABLED, which a sandbox with network
// on Linux leaves out.
func codexSandboxMarked() bool {
	return os.Getenv("CODEX_SANDBOX") != "" || os.Getenv("CODEX_SANDBOX_NETWORK_DISABLED") != ""
}

// codexSandboxBlocked says whether a failure comes from Codex's sandbox,
// where dir, bunker's, cannot be written. A command bunker's Codex rules
// allow runs outside, where dir can be written.
func codexSandboxBlocked(dir string) bool {
	if !underCodex() && !codexSandboxMarked() {
		return false
	}
	if os.MkdirAll(dir, 0o700) != nil {
		return true
	}
	f, err := os.CreateTemp(dir, ".probe-")
	if err != nil {
		return true
	}
	f.Close()
	os.Remove(f.Name())
	return false
}

// codexFiles are the rules file and the coord entry point codex/setup
// writes in Codex's home, and whether bunker is installed in Codex.
func codexFiles() (rules, launcher string, installed bool) {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		h, _ := os.UserHomeDir()
		home = filepath.Join(h, ".codex")
	}
	rules = filepath.Join(home, "rules", "bunker.rules")
	launcher = filepath.Join(home, "bunker", "coord")
	if runtime.GOOS == "windows" {
		launcher += ".ps1"
	}
	m, _ := filepath.Glob(filepath.Join(home, "plugins", "cache", "*", "bunker"))
	return filepath.ToSlash(rules), filepath.ToSlash(launcher), len(m) > 0
}

// codexSetup is the act that writes bunker's Codex rules and launcher.
const codexSetup = "bunker's codex/setup, run outside the sandbox (Codex asks you to approve it), writes it"

// codexSandboxStop stops a command Codex ran in its sandbox, in the
// launcher's words, before anything is written or queued: bunker's Codex
// rules name the launcher in the bunker folder of Codex's home, and match no
// other path (Claude Code's, the plugin's), nor a command line that is not
// that path alone and unquoted. With CODEX_THREAD_ID alone it cannot tell
// the sandbox from dir itself.
func codexSandboxStop(cause, dir string) {
	rules, launcher, _ := codexFiles()
	line, why := "Repair", "name another version of bunker"
	if !isFile(rules) {
		line, why = "Set up", "are not written yet"
	}
	ran := "Codex ran it in its sandbox"
	if !codexSandboxMarked() {
		ran = "Codex may have run it in its sandbox"
	}
	if isFile(launcher) {
		errf("coord: %s: %s. If the command was not %s\n", cause, ran, launcher)
		errf("      alone and unquoted (no quotes, cd, ;, &&, | or 2>&1), run it again so.\n")
		errf("      Otherwise bunker's Codex rules %s:\n", why)
	} else {
		errf("coord: %s: %s, and bunker's Codex launcher %s is missing:\n", cause, ran, launcher)
		errf("      %s.\n", codexSetup)
	}
	errf("      Type \"%s Bunker memory\", then quit Codex and start it again.\n", line)
	errf("      Run nothing in its place, from another folder or a copy.\n")
	if !codexSandboxMarked() {
		errf("      If it already ran by that launcher with current rules, %s itself cannot be written.\n", dir)
	}
	exit(2)
}

// codexHint points Codex, when it ran Claude Code's fixed launcher
// (inline-only), at its own: bunker's Codex rules name no other path.
func codexHint() {
	switch cmdName {
	case "", "session-start", "mcp", "help", "-h", "--help", "version":
		return
	}
	if !inline || !underCodex() {
		return
	}
	_, launcher, installed := codexFiles()
	switch {
	case !installed:
	case isFile(launcher):
		errf("coord: this is Claude Code's launcher; in Codex, run bunker's commands as %s, alone and unquoted: bunker's Codex rules name only that path\n", launcher)
	default:
		errf("coord: this is Claude Code's launcher, and bunker's Codex launcher %s is missing: %s\n", launcher, codexSetup)
	}
}

// gh runs gh api with its errors shown.
func gh(args ...string) ([]byte, bool) {
	return ghCall(nil, os.Stderr, append([]string{"api"}, args...)...)
}

// ghQuiet runs gh api with its errors dropped.
func ghQuiet(args ...string) ([]byte, bool) {
	return ghCall(nil, nil, append([]string{"api"}, args...)...)
}

// ghErr runs gh api and keeps its error text.
func ghErr(stdin []byte, args ...string) ([]byte, []byte, bool) {
	var e bytes.Buffer
	out, ok := ghCall(stdin, &e, append([]string{"api"}, args...)...)
	return out, e.Bytes(), ok
}

// ghSend writes a JSON body with --input -, errors shown.
func ghSend(method, path string, body []byte) ([]byte, bool) {
	return ghCall(body, os.Stderr, "api", "--method", method, path, "--input", "-")
}

// settle waits before a read-back re-read, through the sleep on PATH when
// there is one (the tests count the waits there).
func settle() {
	if local != nil {
		return
	}
	if p, err := exec.LookPath("sleep"); err == nil {
		c := exec.Command(p, settleSeconds)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if c.Run() == nil {
			return
		}
	}
	time.Sleep(2 * time.Second)
}

// decodeAll reads a stream of JSON values (gh --paginate prints one per page).
func decodeAll(b []byte) ([]interface{}, bool) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var vs []interface{}
	for {
		var v interface{}
		if err := d.Decode(&v); err == io.EOF {
			return vs, true
		} else if err != nil {
			return vs, false
		}
		vs = append(vs, v)
	}
}

// decode reads one JSON value; ok is false when b holds none.
func decode(b []byte) (interface{}, bool) {
	vs, ok := decodeAll(b)
	if !ok || len(vs) == 0 {
		return nil, false
	}
	return vs[0], true
}

// jqFail stops where the bash coord's jq could not read gh's output: exit 2,
// as there. Exit 5 is reserved for an offline queue.
func jqFail(what string) {
	errf("coord: %s is not the JSON GitHub sends\n", what)
	exit(2)
}

// apiList reads every page of a listing and joins them into one array. A
// failed or partial read stops the command, so it is never taken for an empty
// or truncated history.
func apiList(path, msg string) []interface{} {
	out, ok := gh("--paginate", path)
	if !ok {
		die(msg)
	}
	vs, ok := decodeAll(out)
	if !ok {
		jqFail(path)
	}
	all := []interface{}{}
	for _, v := range vs {
		switch a := v.(type) {
		case []interface{}:
			all = append(all, a...)
		case nil:
		default:
			jqFail(path)
		}
	}
	return all
}

// apiListSoft is apiList where the bash coord listed inside an expansion: a
// failed read prints its message and reports false instead of stopping.
func apiListSoft(path, msg string) ([]interface{}, bool) {
	out, ok := gh("--paginate", path)
	if !ok {
		errf("coord: %s\n", msg)
		return nil, false
	}
	vs, ok := decodeAll(out)
	if !ok {
		jqFail(path)
	}
	all := []interface{}{}
	for _, v := range vs {
		switch a := v.(type) {
		case []interface{}:
			all = append(all, a...)
		case nil:
		default:
			jqFail(path)
		}
	}
	return all, true
}

func comments(issue string) []interface{} {
	return apiList("repos/"+repo+"/issues/"+issue+"/comments?per_page=100", "cannot read Issue #"+issue+" comments in "+repo)
}

func parsedComments(issue string) []*Comment {
	return parseAll(comments(issue))
}

// issueJSON reads one Issue, or stops.
func issueJSON(n string) map[string]interface{} {
	out, ok := gh("repos/" + repo + "/issues/" + n)
	if !ok {
		die("cannot read Issue #" + n + " in " + repo)
	}
	v, _ := decode(out)
	m, _ := v.(map[string]interface{})
	return m
}

// issueJSONSoft reads one Issue where the bash coord read it inside an
// expansion: a failed read prints its message and the command goes on with
// no Issue.
func issueJSONSoft(n string) map[string]interface{} {
	out, ok := gh("repos/" + repo + "/issues/" + n)
	if !ok {
		errf("coord: cannot read Issue #%s in %s\n", n, repo)
		return nil
	}
	v, _ := decode(out)
	m, _ := v.(map[string]interface{})
	return m
}

// The login of the token's user, read once per command, for the default
// repository and the author mark. meKey is the token's key (tokenKey), ""
// when gh has no token.
var (
	me     string
	meRead bool
	meKey  string
)

// tokenUser finds the token's login. gh auth token answers locally, so the
// login a cache stored under the same token's key stands in for gh api user,
// which asks GitHub; another token, or none, asks GitHub again.
func tokenUser(quiet bool) {
	if !meRead {
		meRead = true
		meKey = tokenKey()
		if me = rememberedLogin(meKey); me == "" {
			out, ok := ghQuiet("user")
			if v, good := decode(out); ok && good {
				me = jRawOr(jGet(v, "login"), "")
			}
		}
		if cache != nil {
			cache.keepLogin()
		}
	}
	if me == "" && !quiet && local == nil {
		warn("cannot read the token's user (gh api user), so comment authors are not marked")
	}
}

// tokenKey is a key of gh's token: the first 16 bytes of a salted SHA-256 of
// it, in hex, or "" when gh has none. The token and its full hash are never
// stored or printed. gh auth token reads gh's own configuration (or GH_TOKEN)
// and does not reach GitHub.
func tokenKey() string {
	if local != nil {
		return ""
	}
	c := exec.Command("gh", "auth", "token")
	var out bytes.Buffer
	c.Stdout = &out
	if c.Run() != nil {
		return ""
	}
	t := bytes.TrimSpace(out.Bytes())
	if len(t) == 0 {
		return ""
	}
	h := sha256.Sum256(append([]byte("bunker coord login\x00"), t...))
	return hex.EncodeToString(h[:16])
}

// usedGitHub is a cache of a record on GitHub in bunker's data directory, or
// "": this machine keeps Bunker memory on GitHub, so a gh that is missing or
// signed out is not "no Bunker memory", and init --local would split it.
func usedGitHub() string {
	ps, _ := filepath.Glob(filepath.Join(dataDir(), "github-*.db"))
	if len(ps) == 0 {
		return ""
	}
	return ps[0]
}

// rememberedLogin is the login a cache stored under key: the open cache's;
// before one is open (the default repository is named after the login),
// that of BUNKER_DB, else of a cache in the bunker directory.
func rememberedLogin(key string) string {
	if key == "" {
		return ""
	}
	if cache != nil {
		return cache.loginFor(key)
	}
	ps := []string{os.Getenv("BUNKER_DB")}
	if ps[0] == "" {
		ps, _ = filepath.Glob(filepath.Join(dataDir(), "github-*.db"))
	}
	for _, p := range ps {
		if l := peekLogin(p, key); l != "" {
			return l
		}
	}
	return ""
}

// peekLogin reads the login stored under key in the cache at p, read-only,
// creating nothing; "" when p holds none.
func peekLogin(p, key string) string {
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	db, err := sql.Open("sqlite", fileURI(p, "mode=ro&_pragma=busy_timeout(1000)"))
	if err != nil {
		return ""
	}
	defer db.Close()
	s := &store{db: db}
	return s.loginFor(key)
}

// fileURI is the file: URI of the database at p with query, so SQLite
// takes its mode; the path is escaped in it.
func fileURI(p, query string) string {
	path := filepath.ToSlash(p)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // C:/... on Windows
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: query}
	return u.String()
}

// Where repo came from: --repo, COORD_REPO or the default; messages name it.
var repoFrom string

var repoRx = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

func resolveRepo() {
	if repoFrom != movedFrom {
		repoFrom = "--repo"
	}
	if repo == "" {
		repo, repoFrom = os.Getenv("COORD_REPO"), "COORD_REPO"
	}
	if repo == "" {
		tokenUser(true)
		if me == "" && usedGitHub() != "" {
			die("gh is not signed in, and this machine keeps Bunker memory on GitHub (its cache " + usedGitHub() + "): sign gh in (gh auth login); nothing written")
		}
		if me == "" && meKey == "" && cmdName == "doctor" {
			doctorNoRecord("gh is not signed in to read one on GitHub")
		}
		if me == "" {
			die("no repository: pass --repo OWNER/NAME, set COORD_REPO, or sign gh in (gh auth login) so the default LOGIN/bunker-memory can be read; to keep the record on this machine instead, run coord init --local")
		}
		repo, repoFrom = me+"/bunker-memory", "default"
	}
	// Only a literal OWNER/NAME may reach gh: it expands placeholders such as
	// {owner}/{repo} from the current checkout, and . or .. would walk the API path.
	owner, name := repo, repo
	if i := strings.Index(repo, "/"); i >= 0 {
		owner, name = repo[:i], repo[i+1:]
	}
	if !repoRx.MatchString(repo) || owner == "." || owner == ".." || name == "." || name == ".." {
		die("'" + repo + "' is not a repository name; pass --repo OWNER/NAME or set COORD_REPO")
	}
}

// allowPublic is the public repository COORD_ALLOW_PUBLIC names, for
// writes, doctor and the digest alike. Inline-only, in Claude Code under
// bunker's permission rules, it is none: coord asks nothing there, so an
// override the session inherited would go unseen.
func allowPublic() string {
	if inline {
		return ""
	}
	return os.Getenv("COORD_ALLOW_PUBLIC")
}

// The record is trusted only in a private repository (SECURITY.md). A write
// stops at a public one, or at one whose visibility cannot be read, unless
// COORD_ALLOW_PUBLIC names that repository; a read only warns. A create
// stops at a public one whatever COORD_ALLOW_PUBLIC says.
// The same read checks the name: GitHub answers an old name of a renamed or
// transferred repository with the new one, and a write through it is answered
// with a 307 that gh follows for some bodies and not others, so a write stops
// and a read warns.
// A read the cache serves without a sync makes no call: it judges what the
// last live check stored in the cache (storedCheck).
func checkPrivate(mode string) {
	out, e, ok := ghErr(nil, "repos/"+repo)
	if !ok {
		out = nil
	}
	if len(out) == 0 && repoFrom == "default" && usedGitHub() == "" {
		die("no Bunker memory on this machine, and " + repo + " (the default) does not exist or cannot be read: coord init --local makes one here, or set COORD_REPO; nothing written")
	}
	// A named one GitHub answers 404 for is said so, not as a failed sync.
	if len(out) == 0 && mode == "read" && has404(e) {
		die(repo + " does not exist or cannot be read: create it (ask your agent to set up Bunker memory) or check the name; nothing written")
	}
	v, _ := decode(out)
	full := jRawOr(jGet(v, "full_name"), "")
	private := ""
	if b, isBool := jGet(v, "private").(bool); isBool {
		private = "false"
		if b {
			private = "true"
		}
	}
	if full != "" {
		seenRepo = &[2]string{full, private}
	}
	judgeRepo(mode, full, private)
}

// seenRepo is what this run's live check read: full_name and private
// ("true", "false", or "" when GitHub did not say); nil when it read no
// repository.
var seenRepo *[2]string

// judgeRepo warns or stops on a repository's full name and visibility.
func judgeRepo(mode, full, private string) {
	if full != "" && asciiLower(full) != asciiLower(repo) {
		fix := "set COORD_REPO=" + full
		if repoFrom == "--repo" {
			fix = "pass --repo " + full
		}
		if mode != "read" {
			die(repo + " (from " + repoFrom + ") was renamed or moved to " + full + "; " + fix + "; nothing written")
		}
		warn(repo + " (from " + repoFrom + ") was renamed or moved to " + full + "; " + fix)
	}
	// A name the human chose is theirs; the default one may be an unrelated
	// repository, so a write there needs the mission label of a bunker memory.
	if repoFrom == "default" && mode != "read" {
		labels := apiList("repos/"+repo+"/labels?per_page=100", "cannot list labels in "+repo+"; nothing written")
		if !anyLabelWord(labels, "mission") {
			die(repo + " exists but has no 🎯 mission label; if it is your bunker memory, add the labels (ask your agent to set up Bunker memory), otherwise set COORD_REPO; nothing written")
		}
	}
	allow := asciiLower(allowPublic())
	switch private {
	case "true":
	case "false":
		if mode == "create" {
			die(repo + " is public, and coord issue-new opens Issues only in a private repository (COORD_ALLOW_PUBLIC does not apply); nothing written")
		}
		if allow == asciiLower(repo) {
			return
		}
		if mode != "write" {
			warn(repo + " is public: anyone can read this record and add Issues and comments to it (" + docsURL + "SECURITY.md)")
			return
		}
		if inline {
			die(repo + " is public, and coord writes only to a private repository; nothing written. If it is public on purpose, write by the plugin's own launcher (skills/bunker-memory/scripts/coord) with COORD_ALLOW_PUBLIC=" + repo + " set")
		}
		die(repo + " is public, and coord writes only to a private repository; nothing written. If it is public on purpose, set COORD_ALLOW_PUBLIC=" + repo)
	default:
		if mode != "read" && deferOffline != "" {
			return // GitHub cannot be reached: the write is queued, and checked again when pushed
		}
		if mode != "read" {
			die("cannot read " + repo + " to check that it is private; nothing written")
		}
	}
}
