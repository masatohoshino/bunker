// Command coord is the helper for the Run comment schema v1
// (docs/OPERATE.md §9). It reaches GitHub through gh, and the only writes are
// the Issue comments (and, where a command says so, the labels, bodies and
// files) the caller explicitly asks it to write. Its one piece of state is a
// local SQLite cache of the record (cache.go), which can be deleted at any
// time and grants no authority. It is run through the launcher at
// skills/bunker-memory/scripts/coord, which fetches the binary for the
// plugin's version on first use.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	statuses      = "COMPLETE PARTIAL BLOCKED FAILED SUPERSEDED"
	requestFields = "Worker Launch-from Work-target Authorized Result-format"
	// Delay before each read-back re-read. GitHub's comment listing can lag a
	// post by a moment, so a comment is never judged from the first read alone.
	settleSeconds = "2"
)

// startLine is what session-start prints: the one fixed line, under 700
// bytes and with no titles or counts, that Claude Code's SessionStart hook
// (hooks/session-start) gives every session. Its wording was measured;
// change it only with a new measurement.
// maxInlineBody is the most characters --body takes.
const maxInlineBody = 8000

// docsURL is where a message names a document of bunker's repository that
// the plugin does not ship (SECURITY.md, docs/REFERENCE.md).
const docsURL = "https://github.com/masatohoshino/bunker/blob/main/"

const startLine = "Bunker memory (the bunker-memory skill) holds the human's recorded decisions about their work. Before you plan or change anything, look for decisions the task touches: load that skill and run its coord find <two or three words from the task>, then read the top hit with coord show '#N', which lists that item's decisions. A decision may be worded differently from the task: try other words before you conclude that nothing was decided. This agent's own memory is not shared: when the human states a decision or a fact about the work, keep it in Bunker memory before going on; facts about the human and how this agent should behave stay in this agent's own memory."

const usageText = `usage: coord <command> [--repo OWNER/NAME] ...
       (a read also takes --no-sync, which skips the sync before it)

  status  <issue> [--json]        one line per Run: state, status, actor, sizes
  next-id <issue>                 the next free Run id (rNN)
  show    <comment-id> | '#N' [--json] | BUNKER.md | FOLDER/PATH.md
                                  print one comment body, an item's title,
                                  comment count and body (--json: the Issue
                                  and its comments as GitHub lists them, with
                                  marks), the page, or an entry in decisions/,
                                  lessons/, cells/ or archive/
  digest  [--since ISO | --active-since ISO] [--limit N] [--per-issue] [--json]
                                  Runs awaiting results and recent results, all Issues,
                                  after the items on the human's turn
  request <issue> --body-file F [--run rNN]
  result  <issue> <rNN> --body-file F --status S [--actor A]
                  [--supersedes COMMENT-ID] [--next TEXT]
  note    <issue> --body-file F [--key HEADING] [--run rNN] [--actor A]
                  [--decided-by TEXT]
                                  post a note; with --key, skip it when the
                                  Issue's latest comment has that heading and
                                  body, and exit 3 when only the heading matches
  page-line Preferences --body LINE --issue N --actor A [--key START]
                                  on a record on this machine, add LINE to
                                  the page's Preferences with today's date
                                  and a link to #N, or with --key change the
                                  one line that starts with START; a note on
                                  #N says what changed
  body-set   <issue> --body-file F [--if-hash H]
                                  replace the Issue body, then read it back;
                                  with --if-hash, only while the body is still
                                  the one show '#N' printed H for (required on
                                  a Mission)
  section-set <issue> --section HEADING --body-file F
                                  replace one "## HEADING" section of the body, then
                                  read it back; a ticked box may not come back unticked
  result-set <issue> --body-file F
                                  section-set --section Result
  title-set <issue> --title T     replace the Issue title, then read it back
  state   <issue> needs-decision|needs-action|waiting|clear --key HEADING
                  [--body-file F] [--actor A]
                                  post a note keyed on HEADING and set the Issue's
                                  one state label (or remove it); waiting needs a
                                  YYYY-MM-DD in HEADING
  issue-new --title T --body-file F [--parent N] [--label L]... [--desk D]
                                  open an Issue (a Mission or a Task) and print its
                                  number and URL; --parent makes it a sub-issue of N,
                                  --label adds a label the repository has (not a
                                  state). An open Issue with the same title and body
                                  stands in for it, and a rerun finishes its
                                  labels; one with another body exits 3. An
                                  open Issue with another title whose body has
                                  the same "Upstream:" line is named in a note.
                                  A parent with 100 sub-issues, closed ones
                                  included (the count GitHub reports; a local
                                  record keeps the limit too), takes none:
                                  nothing is created. A link that fails leaves
                                  the Issue with no parent, and names the
                                  desk-move --parent that finishes it
  store   <issue> <file> --source TEXT --body-file F [--key HEADING] [--type TYPE]
                  [--actor A]
                                  keep one file of any type, as --file does, and post
                                  its note: a Media: line (link, type, size), a
                                  Source: line (who or what made the file), the
                                  description in F, then the file with that
                                  description, made one line, as its text. A rerun
                                  finds both and writes nothing
  fetch   <comment-id>|'#N'|<sha256> [--out DIR]
                                  save into DIR (default ., made when missing)
                                  the files a comment or the body of Issue N
                                  shows, or the one file of that sha256. A
                                  file is a link titled "sha256:<hash>", or
                                  one into the repository named
                                  <sha256>.<ext>. Each is read from this
                                  host's cache, the place its link names, the
                                  release media-<first hex digit>, media/ and
                                  the release media, in that order, and used
                                  only when its bytes hash to its sha256; a file
                                  read from GitHub is kept in the cache
  close   <issue> [--reason completed|not-planned]
                                  remove the state label and close the Issue; a
                                  missing or empty Result section, or one holding
                                  only a placeholder (one line in parentheses),
                                  refuses, and so does an open Task under a
                                  Mission
  done    <task> --body-file F [--key HEADING --note-file F [--decided-by TEXT]]
                 [--reason completed|not-planned] [--actor A]
                                  finish a Task in one command: post the note
                                  keyed on HEADING unless the thread holds it,
                                  set the Result to F and close, each as note,
                                  result-set and close do; the Task, the
                                  Result and its claim are checked before
                                  anything is written. A rerun after a stop
                                  finishes the rest; a Task closed with that
                                  Result gets only a note it lacks. Queued
                                  offline, it is sent as the whole command,
                                  checked again. --note and --note-line give
                                  the note inline, as --body and --body-line
                                  give the Result
  doctor  [--fix [--shared-group G]]
                                  check that the repository is a Bunker memory in
                                  shape: reachable, private, Issues on, the four
                                  labels, skills/bunker-memory/connector.md at
                                  the plugin's Revision, BUNKER.md with the
                                  page's three sections, links that point
                                  nowhere, and Mission check-ins left from
                                  before 0.25.0 (refs/bunker/leads/), which
                                  --fix deletes. One row per check: ok, fix
                                  (--fix would do it), ask (only the human can)
                                  or info. A record in the old layout (context/)
                                  gets a fix row and the planned moves; --fix
                                  moves it in one commit and points its links
                                  at the new places. --fix creates only the
                                  missing labels and files, replaces a
                                  connector.md of an older Revision (or none)
                                  with the plugin's, and reads each back; it
                                  edits nothing else, renames or deletes nothing
                                  but that move and those check-ins, and writes
                                  nothing to a repository that is not private
                                  (unless COORD_ALLOW_PUBLIC names it),
                                  or that has no 🎯 mission label unless it has
                                  no Issues and is empty or made from the
                                  bunker template (or --add-mission-label,
                                  below). Exit 0 all ok, 1 something to fix, 3
                                  something to ask
  doctor  --fix --add-mission-label
                                  on the human's word that a repository without
                                  🎯 mission is their Bunker memory, create that
                                  one label, and nothing else, where --fix may
                                  write (a private repository, or one that
                                  COORD_ALLOW_PUBLIC names); run coord doctor
                                  --fix again for the rest
  doctor  --clear-files           delete the files fetch keeps in this host's
                                  cache (cache/files/ beside the cache) and
                                  nothing else; a file deleted is fetched again
                                  when read
  sync    [--full] [--issue N]    bring the local cache up to date with GitHub;
                                  --full reads everything again, --issue N
                                  reads one Issue and all its comments again
  push                            send the writes queued offline now
  lead-digest [--brief] [--actor HARNESS@CELL] [--lead self|ID]
              [--missions N,M | --desk D,E | --except D,E]
              [--host-sessions | --claude-sessions F --openclaw-sessions F]
                                  the lead's one-screen status, as the
                                  lead skill's lead-digest script prints
                                  it; --host-sessions reads each host's session
                                  list (claude agents --json, openclaw sessions
                                  --all-agents --json --limit all), F is one in
                                  a file, empty when the host gave none;
                                  --missions shows only those Missions and
                                  their Tasks and counts the others;
                                  --desk shows only the items on the desks
                                  this lead holds of those named, --except
                                  all but the items on those desks; with a
                                  desk label or holder record, a == Desks
                                  table: each desk, its holder, whether work
                                  is in progress and its last change;
                                  --brief prints only the warnings about whom to
                                  trust, the human's turn and what is due. It
                                  exits 2 when the default repository cannot be
                                  read, 1 on any other failure
  turn [--with-notes]             open items on the human's turn (needs decision,
                                  needs action), oldest first, each with the
                                  note that set its state to show; with
                                  --with-notes, that note's text but its
                                  marker and State: under it, indented,
                                  the notes within what the list leaves of
                                  10000 bytes and 250 lines, a cut one
                                  followed by the command that reads it
                                  whole
  items   [--state open|closed|all] [--kind mission|task|other]
          [--turn human|agent|waiting] [--label L] [--parent N] [--limit N]
          [--json]                list items from the cache: #N  state  title
                                  (--json: the record and its Issues as GitHub
                                  lists them)
  find    <words> | '#N' [--state open|closed|all] [--turn human|agent|waiting]
          [--label L] [--kind mission|task|other|note|context]
          [--since YYYY-MM-DD] [--until YYYY-MM-DD] [--limit N] [--json]
                                  search items, notes, the page and entries in
                                  the cache: one line per item or entry that
                                  holds any word, the one titled as the words
                                  first, then by relevance (BM25: rarer words,
                                  more of them, and a title above a body);
                                  between equal scores, open items on
                                  someone's turn first, then waiting, then
                                  closed, newest first. When no line holds
                                  every word, it says so. Each line has a
                                  snippet and what to show; the default limit
                                  is 10, the most 50
  init    --github OWNER/NAME     create the cache of that repository and sync it
  init    --local [--name N] [--shared-group G] [--import FILE]
                                  create a local record, local-N.db (N default:
                                  "default") in the bunker data directory, or
                                  BUNKER_DB; it is the record itself, and no
                                  command reaches GitHub. --shared-group makes
                                  the directory 2770 and the files 0660 for OS
                                  users of group G, refused when a folder above
                                  lets no other account through; --import starts
                                  it from an export. Refused on a network or
                                  synced folder
  export  [--jsonl]               print every event of the record or cache in
                                  seq order (bunker's docs/SYNC.md), as a JSON
                                  array or one event per line
  remote  add github [OWNER/NAME] move the local record to that repository
                                  (default <login>/bunker-memory, created private
                                  with the four labels if missing; one that
                                  exists must be private, hold no Issues or pull
                                  requests, and have no commits, then given the
                                  labels, or have them already): the page and
                                  entries, every Issue in number order, then
                                  every event, each file in media/ that a text
                                  links kept first, as --file keeps one, and
                                  the link rewritten to it; a rerun goes on
                                  where it stopped.
                                  Once done, the record is kept as
                                  local-N.moved-DATE.db and coord uses the cache
                                  of the repository
  claim   <task> --lead self|ID [--decided-by TEXT] [--host-sessions]
                                  claim an open Task for the lead
                                  ACTOR/SESSION-ID, the id its host gives this
                                  session; once claimed, it does nothing. Another
                                  lead's claim exits 2 naming it, unless it is a
                                  session of this actor and Claude Code
                                  configuration directory that the session list
                                  F (claude agents --json) shows not live: then
                                  it is taken over and its id adopted. With
                                  --decided-by (who, route, date) it is taken
                                  over on the human's word, adopting none
  release <task> --lead self|ID   end the lead's own claim
  claims  [--json]                each claim: the Task, the lead, since when,
                                  the last change to the Task, and whether it
                                  is closed (a closed Task counts as free)
  desk-move <n>... --to <desk|none>
                                  put Missions and Issues with no parent on a
                                  desk (label desk: D) or on none: per item it
                                  adds the new label, removes every other desk
                                  label and reads them back; a rerun finishes
  desk-move <n>... --parent <mission>
                                  make Issues with no parent (not Missions)
                                  Tasks of that open Mission (🎯 mission, on
                                  one desk at most), on its desk: their own
                                  desk labels go; a rerun finishes
  desk-rename <old> <new>         desk-move for every open item on desk old,
                                  then its holder record
  desk-take <desk>... --lead self|ID
                                  make this lead the holder of each desk (its
                                  record refs/bunker/desks/<desk>), from no
                                  holder, one who left, or another lead
  desk-drop <desk>... --lead self|ID
                                  leave each desk this lead holds: its record
                                  says who left, and no lead covers it until
                                  the human names it
  desk-free <desk>...             delete each desk's holder record: a lead
                                  started with no desk named covers it again
  guide   [TOPIC]                 print one of the skills' reference topics, the
                                  files in skills/*/references/ of this
                                  plugin, or mission (the plugin README's
                                  Mission and Task) or changes [OLD] (CHANGELOG since
                                  OLD); with no TOPIC, list them
  version                         print coord's version and its cache's schema
  session-start                   one fixed line (under 700 bytes, no titles or
                                  counts) on what Bunker memory is, for a
                                  session's start, when this machine keeps a
                                  record (a local one, a GitHub cache, or the
                                  file BUNKER_DB names), else nothing; it opens
                                  no record and reaches no network
  mcp                             the plugin's MCP server for Codex (stdio): one
                                  instruction line on when to look, when this
                                  machine keeps a record, and the tool find
  context-check [DIR] [--max-age DAYS]
                                  lint a record's folder (default .): the page
                                  or archive/README.md lists every entry, entries carry
                                  their front matter, each line of the page's
                                  three sections has a date and a link, and old
                                  verifications and lines are reported (no GitHub)

The record is a local record when BUNKER_DB names one, or when exactly one
local record (local-N.db) is in the bunker data directory and neither --repo
nor COORD_REPO is given; one BUNKER_DB names refuses --repo and COORD_REPO.
Otherwise it is GitHub.
The repository comes from --repo, then COORD_REPO, as a literal OWNER/NAME
(gh placeholders such as {owner}/{repo} are refused), then the default
LOGIN/bunker-memory, where LOGIN is the token's user. It never comes from the
current checkout, which could post Run comments to an unrelated (possibly
public) repository. When the default cannot be read, coord exits 2.
A repository whose name GitHub redirects (it was renamed or transferred)
prints a warning on a read; a write exits 2 and names the new name.
Every write reads the repository first and exits 2 when its visibility cannot
be read, or when it is public unless COORD_ALLOW_PUBLIC names it (OWNER/NAME);
a read of a public repository prints one warning, unless COORD_ALLOW_PUBLIC
names it. issue-new exits 2 at a public repository even
then: a new Issue there is public at once.
status, digest and show mark a comment whose author is not the token's user
(author:LOGIN), that was posted through a GitHub App (app:SLUG), or that was
edited after posting (edited). A mark asks for a look on GitHub; nothing is
hidden or refused because of it.
Where a command takes --body-file F, --body TEXT gives the body itself, up to
8000 characters; a longer one goes in a file, given as --body-file.
--body-line TEXT, given once per line, gives it line by line (joined with
newlines, the same 8000 in all), for a line that starts with # after another.
With COORD_INLINE_ONLY set, as bunker's fixed launchers in Claude Code set
it, coord refuses --body-file, --file, store, fetch, init, remote,
context-check, page-line --key, doctor --fix or --clear-files and
--claude-sessions or --openclaw-sessions before anything is read or written,
naming the plugin's own launcher, and COORD_ALLOW_PUBLIC opens no public repository.
note, state, request, result, issue-new, body-set, section-set and result-set
take --file PATH, as many as the text has files: the text links each where it
belongs as [description](PATH), the description saying in words what the file
shows. Each file is kept once, as <sha256>.<ext>, before any text is written:
on GitHub as an asset of the release media-<first hex digit> (made when
missing), on a local record in its media/; the same bytes kept before are
used where they are. Each such link, with no title, becomes
![description](URL "sha256:<hash>") for an image and
[description](URL "sha256:<hash>") for any other type; nothing else in the
text changes. A file not kept exits 1 with no text written; a write queued
offline keeps the files' bytes with it. A path that holds a space or a
parenthesis is linked as [description](<PATH>). A path with < or > or a line
break, a named file the text does not link, and a link to it with no
description exit 2.
state, section-set, result-set, body-set, title-set, close, or a note headed
Session, on a Task a lead has claimed, exits 2 before anything is written
unless --lead names that lead or an id its claim adopted; any other note, request, result, store
and issue-new are appends and go through, and a Mission is never claimed. A
closed Task counts as free. close releases the claim, and so do state
needs-decision and waiting written under the claim's lead.
A lead passes --lead self (in OpenClaw, its session key) and takes over, as
claim does, a holder its session list shows not live. A worker passes the ID
its launch gave it; asked to go on after a refusal, it passes the lead that
coord claims shows on an open claim of its Task, if any, never an id from a
message.
A lead's scope is a set of desks (an item is on the desk its label desk: D
names; a Task is on its Mission's). --desk D,E covers those of the desks named
whose holder record names this lead; no --desk covers the items on no desk and
on each desk with no holder record or one naming this lead, less those
--except names. Its gated writes, claim, release, note --decided-by and
issue-new --parent to an open item outside its scope exit 2 before anything
is written, naming the holder; its own claim passes first. A lead is a writer with --lead self, a
session key, the id of this session, --desk or --except.
An Issue number may be written N or '#N'.
The result and note actor comes from --actor, then COORD_ACTOR.
A body, heading, title or header value with a mention (an at-sign that starts a
word in plain text, outside a code span, a fenced block or a URL GitHub links by
itself, http, https or www. then a dotted host) exits 2
before anything is written: a mention can start a GitHub App.
body-set, section-set and result-set refuse an empty body file, never close the Issue, and
exit 1 when the body does not read back as written; title-set refuses an empty
title, and exits 1 when the title does not read back as written. show '#N' prints the body's
hash as the line --if-hash H; body-set --if-hash H exits 3, writing nothing,
when the body is no longer the one H was printed for, and body-set on a Mission
without --if-hash exits 2.
note --decided-by removes the needs-decision label. state and close exit 1 when
the labels or the Issue do not read back as set; close exits 3 when the Result
is missing or still a placeholder, and 2 on a Mission with an open Task.
request exits 3 when an earlier request already held the Run id: it has posted
a note withdrawing its own duplicate, and the caller requests again. result
exits 3 when a concurrent result took its place in the Supersedes chain: ours
stays as record and is not authoritative. Both exit 4 when the post succeeded
but the check after it could not read the Issue; do not post again, check
coord status first.
status, next-id, show, digest, turn, items and find read a local cache of the
repository (BUNKER_DB, else the bunker data directory), synced with GitHub
first; a sync within 10 seconds is reused, --no-sync skips it. The cache can
be deleted at any time: the next command builds it again from GitHub.
A write GitHub cannot be reached for is queued in the cache and exits 5:
queued offline, done later; do not run it again. A later command sends it
once its retry time has come (2 seconds, doubling after each failed try up
to 10 minutes); coord push sends it at once.
store exits 1 when the file cannot be kept, as --file does (no note is
posted). fetch
exits 1 when a file cannot be saved, when no store gives bytes of its sha256
(it names the file by its description and hash, says when a place could not be
read, and still saves the others),
or when the text shows no file; it leaves a file already in DIR with other
content as it is.
`

// The options of one invocation, as the command line set them.
var (
	cmdName     string
	args        []string
	repo        string
	jsonOut     bool
	bodyFile    string
	bodyText    string
	bodySet     bool
	bodyLines   []string
	hostSess    bool
	runOpt      string
	statusOpt   string
	actor       string
	supersedes  string
	nextOpt     string
	since       string
	activeSince string
	limit       string
	perIssue    bool
	maxAge      string
	key         string
	keySet      bool
	decidedBy   string
	section     string
	reason      string
	stateWord   string
	stateKey    string
	title       string
	parent      string
	labelsOpt   string
	fix         bool
	addMission  bool
	clearOpt    bool
	source      string
	typeOpt     string
	outDir      string
	ifHash      string
	ifHashSet   bool
	withNotes   bool
)

// commands are the commands coord runs; any other is named as unknown,
// whether or not this machine has a record.
var commands = strings.Fields(`status next-id show digest request result note body-set section-set result-set
	title-set state close done store fetch issue-new context-check page-line doctor sync push init export remote turn items find
	lead-digest claim release claims desk-move desk-rename desk-take desk-drop desk-free version session-start mcp
	guide help -h --help`)

// The commands whose first argument is an Issue number.
var issueCmds = map[string]bool{"status": true, "next-id": true, "request": true, "result": true, "note": true,
	"body-set": true, "section-set": true, "result-set": true, "title-set": true, "state": true, "close": true, "done": true,
	"store": true, "claim": true, "release": true}

// The commands a lead runs that take --desk and --except: its writes, and its
// digest. The desk commands take them and ignore them: the desks named say
// which.
var deskCmds = map[string]bool{"request": true, "result": true, "note": true, "body-set": true, "section-set": true,
	"result-set": true, "title-set": true, "state": true, "close": true, "done": true, "store": true, "issue-new": true, "claim": true, "release": true,
	"lead-digest": true, "desk-move": true, "desk-rename": true, "desk-take": true, "desk-drop": true, "desk-free": true}

// bodyFromText puts --body's text in a scratch file, read from then on as
// --body-file is, so a short body needs no file of the caller's.
func bodyFromText() {
	opt := "--body"
	if bodyLines != nil {
		if bodySet {
			die("give --body or --body-line, not both")
		}
		opt, bodyText, bodySet = "--body-line", strings.Join(bodyLines, "\n"), true
	}
	if bodyFile != "" {
		die("give " + opt + " or --body-file, not both")
	}
	// A command line near 10,000 characters makes Claude Code ask, and
	// Windows takes 32,767 at most, so a longer body goes in a file. A
	// write queued before 0.34.0 had no limit, and is sent as it was.
	if n := utf8.RuneCountInString(bodyText); n > maxInlineBody && replayID == "" {
		die(fmt.Sprintf("%s holds %d characters, more than the %d it takes: write the body to a file and pass --body-file F instead; nothing written", opt, n, maxInlineBody))
	}
	tmp, err := os.CreateTemp("", "coord-body.")
	if err != nil {
		die("cannot write a scratch file")
	}
	addScratch(tmp.Name())
	tmp.WriteString(bodyText)
	tmp.Close()
	bodyFile, bodyInline = tmp.Name(), true
}

// bodyInline says the body came as --body or --body-line, which a message
// names instead of the scratch file.
var bodyInline bool

func bodyWhere() string {
	if bodyNamed != "" {
		return bodyNamed
	}
	if bodyInline && bodyLines != nil {
		return "--body-line"
	}
	if bodyInline {
		return "--body"
	}
	return bodyFile
}

// valueOpts are the options that take a value, each between spaces.
const valueOpts = " --repo --body-file --body --body-line --run --status --actor --supersedes --next --since --active-since --limit --max-age --key --decided-by --section --reason --title --parent --label --source --type --out --issue --github --state --kind --turn --until --name --shared-group --lead --missions --import --claude-sessions --openclaw-sessions --file --if-hash --desk --except --to --note --note-line --note-file "

// Scratch files of one invocation, removed on exit.
var scratch []string

func addScratch(p string) { scratch = append(scratch, p) }

func exit(code int) {
	if code != 0 && cmdName == "lead-digest" {
		code = leadExit(code)
	}
	finishWrite(code)
	closeStores()
	for _, p := range scratch {
		os.RemoveAll(p)
	}
	os.Exit(code)
}

func errf(format string, a ...interface{}) { fmt.Fprintf(os.Stderr, format, a...) }
func outf(format string, a ...interface{}) { fmt.Fprintf(os.Stdout, format, a...) }

func die(msg string) {
	errf("coord: %s\n", msg)
	exit(2)
}

func warn(msg string) { errf("coord: warning: %s\n", msg) }

func main() {
	if filepath.Base(os.Args[0]) == "bunker-claude-setup" || windowsSetup() {
		claudeSetupMain()
		os.Exit(0)
	}
	argv := os.Args[1:]
	if len(argv) > 0 {
		cmdName = argv[0]
		argv = argv[1:]
	}
	if cmdName != "" && !slices.Contains(commands, cmdName) {
		die("unknown command " + cmdName + "; coord help lists the commands")
	}
	takesValue := valueOpts
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if strings.Contains(takesValue, " "+a+" ") && i+1 >= len(argv) {
			die(a + " needs a value")
		}
		val := func() string { i++; return argv[i] }
		switch a {
		case "--repo":
			repo = val()
		case "--json":
			jsonOut = true
		case "--body-file":
			bodyFile = nativePath(val())
		case "--body":
			bodyText = val()
			bodySet = true
		case "--body-line":
			bodyLines = append(bodyLines, val())
		case "--note":
			noteArg, noteSet = val(), true
		case "--note-line":
			noteLineOpts = append(noteLineOpts, val())
		case "--note-file":
			noteFile = nativePath(val())
		case "--run":
			runOpt = val()
		case "--status":
			statusOpt = val()
		case "--actor":
			if actor = val(); actor == "" {
				die("--actor is empty: name the writer, or leave --actor out to use COORD_ACTOR")
			}
		case "--supersedes":
			supersedes = val()
		case "--next":
			nextOpt = val()
		case "--since":
			since = val()
		case "--active-since":
			activeSince = val()
		case "--limit":
			limit = val()
		case "--per-issue":
			perIssue = true
		case "--fix":
			fix = true
		case "--add-mission-label":
			addMission = true
		case "--clear-files":
			clearOpt = true
		case "--max-age":
			maxAge = val()
		case "--key":
			key = val()
			keySet = true
		case "--section":
			section = val()
		case "--decided-by":
			decidedBy = val()
		case "--lead":
			leadOpt = val()
		case "--missions":
			missionsOpt = val()
		case "--desk":
			deskList, deskSet = append(deskList, val()), true
		case "--except":
			exceptList, exceptSet = append(exceptList, val()), true
		case "--to":
			toOpt, toSet = val(), true
		case "--reason":
			reason = val()
		case "--title":
			title = val()
		case "--parent":
			parent = val()
		case "--source":
			source = val()
		case "--type":
			typeOpt = val()
		case "--file":
			p := nativePath(val())
			if p == "" {
				die("--file is empty: name a file")
			}
			dup := false
			for _, q := range fileOpts {
				dup = dup || q == p
			}
			if !dup {
				fileOpts = append(fileOpts, p)
			}
		case "--out":
			outDir = nativePath(val())
		case "--if-hash":
			ifHash, ifHashSet = val(), true
		case "--label":
			v := val()
			oneLine("--label", v)
			labelsOpt += v + "\n"
		case "--no-sync":
			noSync = true
		case "--with-notes":
			withNotes = true
		case "--full":
			fullOpt = true
		case "--issue":
			issueOpt = val()
		case "--github":
			github = val()
		case "--state":
			stateOpt = val()
		case "--kind":
			kindOpt = val()
		case "--turn":
			turnOpt = val()
		case "--until":
			untilOpt = val()
		case "--local":
			localOpt = true
		case "--jsonl":
			jsonlOpt = true
		case "--name":
			nameOpt = val()
		case "--shared-group":
			sharedGroup = val()
		case "--import":
			importOpt = nativePath(val())
		case "--brief":
			briefOpt = true
		case "--claude-sessions":
			claudeSessions, claudeSet = nativePath(val()), true
		case "--openclaw-sessions":
			openclawSessions, openclawSet = nativePath(val()), true
		case "--host-sessions":
			hostSess = true
		case "-h", "--help":
			fmt.Print(usageText)
			exit(0)
		case "--remove-body-file":
			// A write queued before 0.34.0 is sent; its file stays.
			if replayID == "" {
				die("--remove-body-file was withdrawn in bunker 0.34.0: give the body with --body, and remove a file you wrote yourself; nothing written")
			}
		default:
			if strings.HasPrefix(a, "-") {
				die("unknown option " + a)
			}
			args = append(args, a)
		}
	}
	if fix && cmdName != "doctor" {
		die("unknown option --fix")
	}
	if clearOpt && cmdName != "doctor" {
		die("unknown option --clear-files")
	}
	if clearOpt && fix {
		die("--clear-files runs alone: run coord doctor --fix apart")
	}
	if (fullOpt || issueOpt != "") && cmdName != "sync" && !(issueOpt != "" && cmdName == "page-line") {
		die("unknown option " + map[bool]string{true: "--full", false: "--issue"}[fullOpt])
	}
	for _, o := range []struct {
		set  bool
		name string
		ok   bool
	}{
		{localOpt, "--local", cmdName == "init"},
		{nameOpt != "", "--name", cmdName == "init" && localOpt},
		{importOpt != "", "--import", cmdName == "init" && localOpt},
		{sharedGroup != "", "--shared-group", cmdName == "init" && localOpt || cmdName == "doctor" && fix},
		{addMission, "--add-mission-label", cmdName == "doctor" && fix},
		{jsonlOpt, "--jsonl", cmdName == "export"},
		{briefOpt, "--brief", cmdName == "lead-digest"},
		{withNotes, "--with-notes", cmdName == "turn"},
		{missionsOpt != "", "--missions", cmdName == "lead-digest"},
		{claudeSet, "--claude-sessions", cmdName == "lead-digest" || leadOpt == "self"},
		{openclawSet, "--openclaw-sessions", cmdName == "lead-digest"},
		{hostSess, "--host-sessions", cmdName == "lead-digest" || leadOpt == "self"},
		{ifHashSet, "--if-hash", cmdName == "body-set"},
		{deskSet, "--desk", deskCmds[cmdName]},
		{exceptSet, "--except", deskCmds[cmdName]},
		{toSet, "--to", cmdName == "desk-move"},
		{noteSet, "--note", cmdName == "done"},
		{noteLineOpts != nil, "--note-line", cmdName == "done"},
		{noteFile != "", "--note-file", cmdName == "done"},
	} {
		if o.set && !o.ok {
			die("unknown option " + o.name)
		}
	}
	if deskSet || exceptSet {
		switch {
		case deskSet && exceptSet:
			die("give --desk or --except, not both: --desk names the desks this lead covers, --except those it leaves out")
		case missionsOpt != "":
			die("give --desk, --except or --missions, not two: a desk already says which work is this lead's")
		}
		deskList, exceptList = deskWords("--desk", deskList...), deskWords("--except", exceptList...)
	}
	if inline {
		inlineOnly()
	}
	claudeHint()
	codexHint()
	if bodySet || bodyLines != nil {
		bodyFromText()
	}
	if hostSess {
		readHostSessions()
	}
	prepFiles()
	// find and turn print "show note <id>"; it runs as printed, and quoted
	// as one word, as '#N' is.
	if cmdName == "show" && len(args) > 1 && args[0] == "note" {
		args = args[1:]
	} else if cmdName == "show" && len(args) > 0 && strings.HasPrefix(args[0], "note ") {
		args[0] = strings.TrimSpace(strings.TrimPrefix(args[0], "note "))
	}
	// An Issue number may be written #N, as show and find print it.
	if issueCmds[cmdName] && len(args) > 0 {
		args[0] = strings.TrimPrefix(args[0], "#")
	}
	parent = strings.TrimPrefix(parent, "#")
	issueOpt = strings.TrimPrefix(issueOpt, "#")
	// Where the digest says the repository was named, before it is resolved.
	switch {
	case repo != "":
		leadFrom = "--repo"
	case os.Getenv("COORD_REPO") != "":
		leadFrom = "COORD_REPO"
	default:
		leadFrom = "default"
	}
	if cmdName == "guide" {
		cmdGuide()
	}
	// session-start only looks for a record: a hook runs it in every session.
	if cmdName == "session-start" {
		if recordHere() {
			fmt.Println(startLine)
		}
		exit(0)
	}
	if cmdName == "mcp" {
		cmdMCP()
		exit(0)
	}
	chooseRecord()
	// Clearing the fetched files reads no record and needs no network.
	if clearOpt {
		clearFiles()
		exit(0)
	}
	if addMission && local != nil {
		die("--add-mission-label is for a record on GitHub, and the record here is on this machine")
	}
	if local != nil {
		localMain()
		exit(0)
	}
	if sharedGroup != "" && cmdName == "doctor" {
		die("--shared-group is for a record on this machine, and there is none here (coord init --local --shared-group G makes one); a record on GitHub is shared through its repository's access")
	}
	switch {
	case cmdName == "init" && localOpt, cmdName == "version", cmdName == "context-check",
		cmdName == "", cmdName == "-h", cmdName == "--help", cmdName == "help":
	default:
		if _, err := exec.LookPath("gh"); err != nil {
			if cmdName == "remote" && moveRec != nil {
				die("gh, which reaches GitHub, is not installed (https://cli.github.com): install it, sign it in (gh auth login), then run this again; nothing written")
			}
			if repo != "" || os.Getenv("COORD_REPO") != "" {
				die("gh is required for a record on GitHub (https://cli.github.com); to keep the record on this machine instead, run coord init --local")
			}
			if c := usedGitHub(); c != "" {
				die("gh is required for a record on GitHub (https://cli.github.com), and this machine keeps Bunker memory there (its cache " + c + "); nothing written")
			}
			if cmdName == "doctor" {
				doctorNoRecord("gh is not installed to read one on GitHub")
			}
			die("no Bunker memory on this machine, and gh, which reads one on GitHub, is not installed (https://cli.github.com); to make one here, run coord init --local")
		}
	}
	switch cmdName {
	// A read the cache serves checks the repository in useCache, live only
	// when it reaches GitHub; fetch, sync and push always reach it.
	case "status", "next-id", "show", "digest":
		resolveRepo()
		useCache(cmdName == "digest" && activeSince != "")
	case "turn", "items", "find", "lead-digest":
		resolveRepo()
	case "fetch", "sync", "push":
		resolveRepo()
		checkPrivate("read")
	case "doctor":
		doctorSandbox()
		resolveRepo()
	case "export":
		resolveRepo()
		useCache(false)
	case "remote":
	case "request", "result", "note", "body-set", "section-set", "result-set", "title-set", "state", "close", "store":
		resolveRepo()
		openWrite()
		inCheck = true
		checkPrivate("write")
		inCheck = false
		armGate()
	case "done":
		// done arms its gate itself, once it has read the Task.
		resolveRepo()
		openWrite()
		inCheck = true
		checkPrivate("write")
		inCheck = false
	case "issue-new":
		resolveRepo()
		openWrite()
		inCheck = true
		checkPrivate("create")
		inCheck = false
		armGate()
	case "claim", "release", "desk-move", "desk-rename", "desk-take", "desk-drop", "desk-free":
		resolveRepo()
		checkPrivate("write")
	case "claims":
		resolveRepo()
		// The claims are read beside the check, which is judged first.
		claimsSoon()
		checkPrivate("read")
	case "init", "version":
	case "context-check":
	case "page-line":
		die("page-line writes the page of a record on this machine; on GitHub, change BUNKER.md in a checkout of Bunker memory as coord guide page says; nothing written")
	case "", "-h", "--help", "help":
		fmt.Print(usageText)
		exit(0)
	default:
		fmt.Fprint(os.Stderr, usageText)
		exit(2)
	}
	switch cmdName {
	case "status":
		cmdStatus()
	case "next-id":
		fmt.Println(cmdNextID())
	case "show":
		cmdShow()
	case "digest":
		cmdDigest()
	case "request":
		cmdRequest()
	case "result":
		cmdResult()
	case "note":
		cmdNote()
	case "body-set":
		cmdBodySet()
	case "section-set":
		cmdSectionSet()
	case "result-set":
		section = "Result"
		cmdSectionSet()
	case "title-set":
		cmdTitleSet()
	case "state":
		cmdState()
	case "close":
		cmdClose()
	case "done":
		cmdDone()
	case "store":
		cmdStore()
	case "fetch":
		cmdFetch()
	case "issue-new":
		cmdIssueNew()
	case "context-check":
		cmdContextCheck()
	case "doctor":
		cmdDoctor()
	case "sync":
		cmdSync()
	case "push":
		cmdPush()
	case "init":
		if localOpt {
			cmdInitLocal()
		} else {
			cmdInit()
		}
	case "export":
		cmdExport()
	case "remote":
		cmdRemote()
	case "turn":
		cmdTurn()
	case "items":
		cmdItems()
	case "find":
		cmdFind()
	case "lead-digest":
		cmdLeadDigest()
	case "claim":
		cmdClaim()
	case "release":
		cmdRelease()
	case "claims":
		cmdClaims()
	case "desk-move":
		cmdDeskMove()
	case "desk-rename":
		cmdDeskRename()
	case "desk-take":
		cmdDeskTake()
	case "desk-drop":
		cmdDeskDrop()
	case "desk-free":
		cmdDeskFree()
	case "version":
		cmdVersion()
	}
	exit(0)
}

// localMain runs a command on a local record: the same commands, with no
// repository to resolve and nothing to check on GitHub.
func localMain() {
	localSetup()
	switch cmdName {
	case "issue-new", "body-set", "section-set", "result-set", "title-set", "close", "done", "desk-move", "desk-rename":
		// These need no actor, but a local event keeps the one given.
		if a := localActor(); a != "unknown" && !actorRx.MatchString(a) {
			needActor()
		}
	}
	if cmdName == "show" || cmdName == "find" || cmdName == "lead-digest" {
		local.readContextDir()
	}
	switch cmdName {
	case "request", "result", "note", "body-set", "section-set", "result-set", "title-set", "state", "close", "store", "issue-new":
		armGate()
	}
	switch cmdName {
	case "status":
		cmdStatus()
	case "next-id":
		fmt.Println(cmdNextID())
	case "show":
		cmdShow()
	case "digest":
		cmdDigest()
	case "request":
		cmdRequest()
	case "result":
		cmdResult()
	case "note":
		cmdNote()
	case "body-set":
		cmdBodySet()
	case "section-set":
		cmdSectionSet()
	case "result-set":
		section = "Result"
		cmdSectionSet()
	case "title-set":
		cmdTitleSet()
	case "state":
		cmdState()
	case "close":
		cmdClose()
	case "done":
		cmdDone()
	case "store":
		cmdStore()
	case "fetch":
		cmdFetch()
	case "issue-new":
		cmdIssueNew()
	case "doctor":
		localDoctor()
	case "page-line":
		cmdPageLine()
	case "turn":
		cmdTurn()
	case "items":
		cmdItems()
	case "find":
		cmdFind()
	case "lead-digest":
		cmdLeadDigest()
	case "export":
		cmdExport()
	case "claim":
		cmdClaim()
	case "release":
		cmdRelease()
	case "claims":
		cmdClaims()
	case "desk-move":
		cmdDeskMove()
	case "desk-rename":
		cmdDeskRename()
	case "desk-take":
		cmdDeskTake()
	case "desk-drop":
		cmdDeskDrop()
	case "desk-free":
		cmdDeskFree()
	default:
		fmt.Fprint(os.Stderr, usageText)
		exit(2)
	}
}
