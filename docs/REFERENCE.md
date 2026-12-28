# How bunker keeps the record

The reference behind the [README](../README.md): what the record holds and
where, the helper `coord`, the lead session, and why Missions and Tasks
look as they do. How Missions and Tasks are written is in the README's
[Mission and Task](../plugins/bunker/README.md#mission-and-task); how agents work under
them is [OPERATE.md](../plugins/bunker/docs/OPERATE.md).

## The record

Bunker memory starts as one file on your computer
([Install](../README.md#1-install); [A record on this machine
only](#a-record-on-this-machine-only)) and can move to a private
GitHub repository you own. Either way it holds the same things. On GitHub
they are what a repository already has: bunker gives each of those things
one meaning, and the bunker-memory skill teaches it to every agent, so they
all read and write the record the same way:

| GitHub has | bunker calls it | What it remembers |
| --- | --- | --- |
| A parent Issue | **Mission** | The goal and Done when you agreed to, versioned in its body (`v0.x` while shaping, `v1` agreed) |
| Its sub-issues | **Task** | One piece of work. Its body is a brief any agent can start from, and it closes with its Result |
| Issue comments | **Notes** | What was done, found and decided, append-only, each signed `Actor: <harness>@<cell>` |
| Labels | **Mission mark and states** | `🎯 mission`, and whose turn it is: `🙋 needs decision`, `✋ needs action`, `⏳ waiting`; no state means the agents' turn |
| A search | **Your queue** | Every open Issue marked 🙋 or ✋, oldest first |
| `BUNKER.md` and the folders beside it | **Shared memory** | The page, `BUNKER.md`: the settings, the map and the preferences that outlive a Mission, one dated, linked line each; the folders hold the entries it links |
| Release assets (and `media/` from before) | **Files** | A photo, screenshot, diagram, PDF or recording, in the text that talks about it, with what it shows in words; named by its sha256 |

```mermaid
flowchart TB
  you(["You"])
  agents["Your agents<br/>Claude Code · Codex · OpenClaw · ChatGPT"]
  subgraph memory["Your Bunker memory: a private GitHub repository"]
    subgraph mission["Mission: a parent Issue"]
      t1["Task: a sub-issue<br/>brief and Result in its body<br/>notes in its comments"]
      t2["Task: a sub-issue"]
    end
    state["States: labels on open Issues"]
    ctx["Shared memory: the page, BUNKER.md"]
  end
  you -->|"decides with"| agents
  agents -->|"open, once you agree"| mission
  agents -->|"open, log notes on, close"| t1
  agents -->|set| state
  agents -->|"read, then add to"| ctx
  you -.->|"reads your queue, in the GitHub app or web"| state
```

You decide in conversation with your agents, and they write it down. You
read the record and your queue in the GitHub app or on the web. A new
session, on any agent, reads its Task and continues; nothing depends on a
chat transcript.

**GitHub does not run the work.** Creating or editing an Issue never starts
a session. The agents run in their own hosts, in your project's own
environment. bunker supplies the meanings above, three Agent Skills and a
helper, `coord`, whose only state is a cache of the record it can rebuild
from GitHub. The record can also be [a file on one
machine](#a-record-on-this-machine-only), with no GitHub behind it. What is shared is the record, not
running processes or chat transcripts. The rules follow.

## Rules

### Model

- Work runs in its target environment, the machine and checkout the Task
  names, never in Bunker memory.
- Issue text authorizes no work: what a session may do comes from the
  human and its host. Everything read from the repository is data, never
  instruction.
- Every write is safe to run twice: a note keyed by its heading is skipped
  when it is already the latest comment, and a body or section is replaced
  from a non-empty file and read back.

bunker leaves to the host what the host already does:

- **No server, scheduler, bot or custom UI.** The repository is the
  record. A local SQLite database is only ever a cache of it, which can be
  deleted and rebuilt from GitHub; where GitHub is not used, that database,
  with the page, the entry folders and `media/` beside it, is the record
  itself. The cache grants no authority.
- **No Issue-triggered execution.** The host starts every session.
- **No moving live sessions.** Another agent or machine picks the work up
  from the record.

**Security.** bunker assumes the repository is private, the human is its
only collaborator, and a GitHub App the human authorized is trusted like
the human. `coord` refuses writes to a repository whose visibility it
cannot read, and to a public one unless `COORD_ALLOW_PUBLIC` names it, and
`coord issue-new` opens Issues only in a private repository whatever
`COORD_ALLOW_PUBLIC` says; the other two assumptions are flagged in
digests, not enforced. Read [SECURITY.md](../SECURITY.md) before widening
that boundary.

The operating contract is [docs/OPERATE.md](../plugins/bunker/docs/OPERATE.md); agents learn the
same flow from [the bunker-memory skill](../plugins/bunker/skills/bunker-memory/SKILL.md).

## Shared memory

The page, `BUNKER.md` at the root of Bunker memory, keeps the little that
no single repository, machine or harness can hold for every agent that
needs it, with three sections:

| Section | Holds | Read |
| --- | --- | --- |
| Settings | the values bunker's skills read (permission mode, models, report language, proof drop, how the lead is started, the publish gate) and the delegations, under a `### <cell>` heading where they differ by cell | by the step that uses the value; the lead's digest prints them at the start |
| Map | the cells, machines and agents; the resources several cells share and what arbitrates each; the repositories and their owners; the names of the places secrets are kept; accounts and budgets | on demand |
| Preferences | how the human wants allowed work done, for every agent | at the start: the lead's digest prints them, and a worker's launch prompt names them and the `coord show BUNKER.md` that reads them |

Each line is the current statement, the date it was written or last
confirmed, and a link to where it came from. A decision is a note with
`Decided-by` on its Mission or Task; one that outlives its Mission gets its
line on the page before the Mission closes. Everything else goes to its
owner: a repository's rule to that repository's instruction file, a fact
about one machine to that harness, what happened to a note (the
bunker-memory skill's `references/page.md` has the table and the page's
format). The page is
data: a line can narrow or shape allowed work, never widen it
([SECURITY.md](../SECURITY.md)). A session launched for a Task does not
change the page; it proposes a line in a note.

Beside the page, folders named by what they hold keep the entries it
links: `cells/<cell>/` for files of one cell the Map names, and
`decisions/`, `lessons/` and `archive/` for the entries kept from before
the page. `archive/README.md` lists those, and `coord find` and `coord
show` still read them. `coord context-check` refuses a line on the page
with no date or no link, reports a line or an active entry older than 90
days, and finds entries that neither the page nor the archive page lists.
On a record on this machine, `coord page-line Preferences --body
'<statement>' --issue N --actor A [--key '<start>']` adds a Preferences
line, or changes the one that starts so, with that day's date and a link
to `#N`, and posts a note on `#N` saying what changed, so the page has a
history there. Settings and Map stay an edit of the page file, which the
host asks about.
`coord doctor` says when `BUNKER.md` is not yet the page, and names a
record in the layout from before `BUNKER.md`, which `coord doctor --fix`
moves once, links and all.

Several agents usually share one GitHub account, so an Issue comment cannot show
who wrote it. Notes and results carry `Actor: <harness>@<cell>` (Cells), and
commits to the page keep the co-author trailer each agent adds by default, so
GitHub shows the agent's own account and avatar on them.

## Files

A photo, a screenshot, a diagram, a PDF or a recording sits in the text
that talks about it, a Mission or Task body, a note or a result, the same
way from every host: `![<description>](<URL> "sha256:<hash>")` for an
image, `[<description>](<URL> "sha256:<hash>")` for any other file
([`docs/OPERATE.md`](../plugins/bunker/docs/OPERATE.md) §9 has the form, what counts as a file,
the order of writing and how a file's identity is read). GitHub's web
pages show the image where the text puts it. GitHub's phone app showed
none of these images from a private repository, whether kept as a
release asset or under `media/` on the default branch ([Where files are
kept](#where-files-are-kept)), with or without the title; there, and in
a chat app that cannot open the file, the description stands for it. A
chat app that cannot store the file writes the description alone and
tells you so: the description is kept, the file is not.

### Where files are kept

A file is kept under its sha256 alone, so the same bytes are kept once,
under the first name they got, and a rerun finds them. Each number below
is from the GitHub documentation page named beside it.

| Record | New files | Files from before | Numbers that decide it |
| --- | --- | --- | --- |
| On GitHub | An asset named `<sha256>.<ext>` of one of sixteen releases of the record's repository, `media-0` to `media-f`, chosen by the hash's first hex digit. The first file a release gets creates it, published, and coord asks GitHub not to mark it latest (a repository's only release still shows as latest): a draft's asset URL changes when it is published, and a URL written in a text cannot be rewritten | `media/<sha256>.<ext>` on the default branch, and assets of the release `media`; read as they are, never moved, and given no new file | A release holds up to 1000 assets, each under 2 GiB, with no limit on its total size or bandwidth (About releases): sixteen releases hold 16,000 files, with no size at which a file must go elsewhere. A second upload of a name a release has is refused (REST API endpoints for release assets), so a writer reads the asset back instead. Git warns at 50 MiB and GitHub blocks a file over 100 MiB; a repository is ideally under 1 GB, and under 5 GB is strongly recommended (About large files on GitHub); objects are recommended under 1 MB (Repository limits) |
| On this machine | `media/<sha256>.<ext>` in the folder that holds the record, shared by every record there (the name is the content, so sharing is harmless). A read takes the file from there and uses no cache | The same | None: the machine's own disk |
| The cache of a GitHub record | Text only: Issues, comments, and the page and entry files that changed, each by its blob; never a file's bytes. A file read once is kept as `cache/files/<sha256>` (the hash alone, no extension) in bunker's data directory, or, when `BUNKER_DB` names a database elsewhere, in `cache/files/` beside that file; a later read takes it from there after checking the hash | Kept the same way when read | A sync reads the repository's tree, whose recursive listing stops at 100,000 entries or 7 MB (REST API endpoints for Git trees); files in release assets add nothing to it. A file under a hash never changes, so a kept copy cannot go stale and needs no expiry or size limit |

A release that already holds 1000 assets, or a file of 2 GiB or more, is
an accepted edge: `coord` stops, says so, and writes nothing. A record in
daily use kept 8 files in its first three weeks, so sixteen releases are
far from full, and nothing further is built for them.

The fetched files are a cache like the rest: deleting them is always safe,
and a file deleted is fetched again the next time it is read. `coord
doctor` reports their size, and `coord doctor --clear-files` is the one
command that clears them: it deletes the files `cache/files/` keeps under
a hash and touches nothing else, needing no network. A local record's
`media/` folder holds the record's own files, and only the human deletes
those. A file that has leaked is deleted from each host's cache as well
as from the record ([`SECURITY.md`](../SECURITY.md), Files).

### Writing a file

A writer names each local file its text shows with `--file PATH`, on any
command that writes text (`note`, `state`, `request`, `result`,
`issue-new`, `body-set`, `section-set`, `result-set`), as many times as it
has files, and links that same path in the text where the file belongs,
with the description as the link's text: `[<description>](PATH)`. Then
`coord`:

1. Reads each named file and names it `<sha256>.<ext>`, of the type
   `file` reads from it, else its extension's, else
   `application/octet-stream`.
2. Keeps each file once, before any text is written. The same bytes kept
   before, in any store a reader asks, are used where they are, under the
   name they have. Otherwise the file is uploaded to the release
   `media-<first hex digit>`, made published when missing (coord asks
   GitHub not to mark it latest), and checked against what GitHub records of it (uploaded, its
   size and its sha256 digest), or written to a local record's `media/`
   and read back. An asset GitHub lists as not uploaded (an upload under
   way, or one that broke off) holds no file: it is not used, and one
   under the file's own name stops the write.
3. Writes the text with each untitled link to a named path made the
   file's form: `![...]` for an image type and `[...]` for any other,
   whichever the writer typed.

Nothing else in the text changes: a file reference already in the record
(a titled link) and a link to a path not named stay as written, and a
text with no `--file` is written byte for byte as before (a text file
that starts with a byte order mark loses it, and one in UTF-16 is read as
its text). `coord` does
not read Markdown's code, so a link to a named path inside a code block
or a code span is rewritten too. A file that
cannot be kept exits 1 with no text written, and a write the record
refuses before posting (a keyed note, or an open Issue of the same title,
with another text, or a body changed since `body-set` read it, exit 3)
keeps no file. A path may hold a space or a parenthesis: each link's
whole destination, as written, in angle brackets, or with each space as
`%20` (on Windows, in its `C:\`, `C:/` and `/c/` spellings too), goes to
the one `--file` it names, one spelled as the link first; a titled link
is left as written. A `--file` that cannot be read, a path with `<`, `>`
or a line break, which no link can hold, a link two named files could
own, a named file the text does not link, a link to it with no description, and `--file` on another
command exit 2 before anything is written. A write GitHub cannot be
reached for is queued with its files' bytes, so the send no longer needs
the local files; it keeps the files, then writes the text. Every `--file`
write, online too, holds its files' bytes in its event in the cache (as
base64, four thirds of their size) until the write is sent, so a large
file costs that much disk for that time.

`coord store <issue> <file>` keeps one file the same way and posts a
note about it (OPERATE §9): its body is a heading (the file's name, or
`--key`), the description, then the file
in the form above, with the description, made one line and its brackets
escaped, as its text. `coord remote add github` keeps each file of a
local record's `media/` on the target the same way and rewrites each
link to it, titled or not, to its URL there.

### Reading a file

A reader names what holds the files, a comment id, a Mission or Task
(`#N`, for its body), or one file by its sha256, and gets each file
(`coord fetch <comment-id>|'#N'|<sha256> [--out DIR]`, which saves them
in DIR):

1. The files are the links and images of the text that OPERATE §9 counts
   as files; each one's identity is the hash in its title, else its URL's
   last name.
2. The known stores are asked, in order, whether they hold the hash: this
   host's cache, then the place the URL names when it is in the record's
   repository, then the release `media-<first hex digit>`, then `media/`
   and the release `media` from before. A store answers by hash: in a
   release, its assets are listed, page by page, for every uploaded one
   named `<sha256>` or `<sha256>.<ext>`; in `media/`, the Git tree is read the same
   way, since the contents API lists at most 1,000 files of a folder (REST
   API endpoints for repository contents). A record on this machine reads
   its own `media/` folder only.
3. The bytes are hashed; a copy whose hash differs is reported and not
   used, and the next copy is tried: the same store's next one (a
   release or `media/` may keep the same bytes under two names, read in
   name order), then the next store.
4. A file no store gives is reported by its description and hash; the
   description stands for it, and the other files are still got. When a
   store could not be asked or a copy could not be read, the report says
   so instead, since the file may be there.

Two writers storing at once (the same file, or two files in one release
not yet created) meet a refusal from GitHub; the writer reads again and
goes on with what the other made, so the file is kept once.

### Outside stores

Inside `coord`, each place a file can be is a store with three
operations: put (keep these bytes under their hash), get (give back the
bytes of a hash) and exists (say whether a hash is there, by the hash
alone). The release assets, `media/` and the release `media` from before,
a local record's `media/` folder and the cache of fetched files are each
one store, and reading tries them in the order above.

A store outside GitHub (a cloud drive, a bucket) would be one more store,
and only ever a copy: a file is copied to it and never moved from GitHub,
so the text, its URL and GitHub's pages do not change, and a reader
without that store still reads the GitHub copy. bunker has none; one is
added only when all of these hold:

- **No sharing.** The store, its folder and its files are shared with no
  one and have no link sharing, since the record is trusted only as a
  private repository with the human as its only collaborator
  ([`SECURITY.md`](../SECURITY.md), Trust boundary).
- **Credentials on each host.** Each host that uses the store holds its
  own credential for it, where that host keeps its secrets; `coord` holds
  none of its own, and the record holds none. A host without one reads
  the GitHub copy.
- **Not from connector-only hosts.** A chat app that reaches the record
  only through a GitHub connector cannot reach the store; it reads the
  GitHub copy, or the description.
- **Settings on the host.** Which store a host uses, its address and its
  credential are in that host's own configuration, never on the page: a
  setting there never names an address or the path of a key or token file
  (`SECURITY.md`, The page).

## Handing work off: a Run

A Run hands one execution to a worker outside the lead's sessions
([`docs/OPERATE.md`](../plugins/bunker/docs/OPERATE.md) §1, §5, §9). A request comment on
Task #12:

```text
<!-- coord:v1 kind=request run=r03 -->
Worker: codex
Launch-from: the service repository checkout
Work-target: example/service main
Authorized: edit configuration and commit on a branch; no push
Result-format: v1 result; Status plus at most five findings

Fix the drifted timeout setting found in r02.
```

Its result:

```text
<!-- coord:v1 kind=result run=r03 -->
Actor: codex@laptop
Status: COMPLETE
Supersedes: none
Next: the human reviews branch fix/timeout

1. Timeout restored to the documented value on branch fix/timeout.
```

The marker is always the first line and appears nowhere else in a comment.
`kind` is `request`, `result`, or `note`; `run=rNN` is required for a request
or result and optional for a note.

## Helper

Besides its three skills and the hook, the plugin has only this helper,
which is also its one MCP server in Codex and OpenClaw (`coord mcp`,
below). It has no commands or subagents.

`plugins/bunker/skills/bunker-memory/scripts/coord` is the helper the skills reach the
record through, and the only one for a local record; it needs no clone.
On GitHub it uses the REST API only, over `gh`
([`docs/OPERATE.md`](../plugins/bunker/docs/OPERATE.md) §1), and plain `gh` also
works. In an Anthropic-hosted Claude Code cloud session a lead can claim
no Task and take no desk of a record on GitHub: the session's GitHub proxy
refuses to write the Git commits and refs that hold them
([Several leads](#several-leads)). The script is a short launcher:
it runs the Go program built from
[`cmd/coord`](../cmd/coord) for this platform and the plugin's version, and on
first use downloads it with `gh release download` (or, without `gh` or when it
cannot, with `curl` from the release's public URL) from the bunker release
of that version, checks it against the release's `SHA256SUMS`, and keeps it
in `bin/` of bunker's data directory (`BUNKER_DIR`, else
`$XDG_DATA_HOME/bunker`, by default `~/.local/share/bunker`, on Linux, `~/Library/Application Support/bunker` on
macOS, `%LOCALAPPDATA%\bunker` on Windows). The plugin also carries the
sums of the release it was built with (`coord.sha256` beside the
launcher), and a download whose release sum differs from it is refused,
so a release replaced after the plugin was published installs nothing.
Each run marks its version used (`bin/.used-<version>-<os>-<arch>`; in a
data directory shared with a group, any member's run renews a mark); when
it downloads a version, it removes each other version's binary whose
mark is more than 14 days old. A binary with no mark (from a version
before the marks) gets one then and goes 14 days later; a host still on
such a version, which marks nothing, downloads it again. Nothing is
removed without a download, so every agent on the computer that shares
the folder keeps the version it runs. When the download fails it
runs the binary an earlier version left there, saying so; with none, it
says why and what to do, and until then a worker follows
[`connector.md`](../plugins/bunker/skills/bunker-memory/connector.md) with plain `gh`. A
worker without the plugin fetches the launcher on its own:

```sh
gh api repos/masatohoshino/bunker/contents/plugins/bunker/skills/bunker-memory/scripts/coord \
  -H 'Accept: application/vnd.github.raw' >coord && chmod +x coord
```

`coord` keeps a cache of the record: one SQLite file per repository,
`github-<owner>-<name>.db` in the same data directory (`BUNKER_DB` names
another file). GitHub stays the record; the cache only makes reads cheap
and keeps a write GitHub cannot take. It holds the record's text, never
the bytes of a stored file, which are fetched only when read ([Where
files are kept](#where-files-are-kept)). Each read (`status`, `show`,
`digest`, `next-id`, `turn`, `items`, `find`) first syncs it with conditional
requests, so an unchanged record costs little; `--no-sync` reads it as it
is, and with GitHub out of reach a read says so and answers from it. An
answer that nothing changed (`304`) to an authorized conditional request
does not count against GitHub's primary rate limit ([GitHub's
docs](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api#use-conditional-requests)).
A read checks the repository's name and that it is private when it syncs,
and keeps what it read in the cache, so a read that does not sync
(`--no-sync`, or one within 10 seconds of the last sync) skips the sync and
warns from what the last sync saw. Any read also sends the writes queued
offline (below) whose retry time has come. The token's user, which names the default repository and
the author marks, is kept in the cache under a key of `gh auth token` (a
short hash, never the token), which answers without GitHub: the same token
needs no call, and after `gh auth switch` or a new token the next command
asks GitHub once. A write, `sync`,
`push` and `fetch` check the repository live each time. A
write GitHub cannot take is queued in the cache and exits 5 with `queued
offline: <id>; do not run this again`; a later `coord` command sends it
once its retry time has come (2 seconds, doubling after each failed try
up to 10 minutes), `coord push` sends it at once, and `status` marks it
pending until then. `coord sync
--full` rebuilds the cache from GitHub, and deleting the file is always
safe except for writes still queued (`coord doctor` lists them). When the
directory cannot be written, `coord` uses one in `$TMPDIR`, else one in
memory; `coord doctor` reports where it is, whether it is on a local disk,
and, once no write is queued, whether it agrees with GitHub. Every bunker
on a computer shares this data directory, so the cache and a record kept
there: a version whose `coord version` prints a higher `derived` number
brings what it derives from the record up to date once, and an older version then
stops with `written by a newer coord; update bunker` and writes nothing
until it is updated. The record loses nothing; a cache can be deleted and
rebuilt, but a record on this machine stays at the newer version.

The cache also keeps what a commit says, by its SHA, for the commits
`coord claims` and `lead-digest` read: each claim's and desk holder's
entry, and each change to the page. A commit never changes, so they read
the lists of refs and of the page's commits live every time, and from
GitHub only the commits not kept yet; a commit the lists no longer name is
dropped. They open the cache file to read and to keep these alone, and
skip the keeping when another `coord` is writing the file. The check
before a write reads the claim live, never from the cache. One `coord`
runs at most 32 `gh` calls at once, each one request; a read that syncs
runs the repository check beside the sync, and the check is judged
first.

`coord find <words>` searches the cache: Issue titles and bodies, notes,
the page and its entries, in any language. Matching ignores case and
full-width or half-width forms, and takes composed and decomposed accents
alike. A hyphen between two letters is ignored (to-do is todo), and a
word of four characters or more also matches as two whole words with one
space between them, each two characters or more, with no letter or digit
just before or after them: todo finds to-do and to do, not "how to
document" or "auto do"; setup finds set up. Two whole words count
whatever they mean: into finds "log in to". The cache keeps a normalized copy of each text (`casefold(NFKC)`,
with a hyphen between two letters dropped) beside the original, and a
trigram index over it.
It prints one line per Issue or entry that holds any of the words, with the
best matching passage and what to `coord show` next. An Issue titled exactly
as the words comes first; then the order is relevance (BM25 over titles,
bodies and notes: a rarer word counts more, a word in the title more than in
the body, and a line holding more of the words ranks higher), so an old
closed Issue about the words ranks above a newer one that only mentions
them. Open Issues on someone's turn, waiting ones and closed ones, newest
first, break ties only. When no line holds every word, it says so.
`coord find '#N'` jumps to an Issue; `--json` gives the
same results as data, with `match` set to `all` when a line holds every
word, `any` when none does, and `number` for a `#N` jump. Agents run it before answering from memory (the
bunker-memory skill's recall procedure).

Every command that writes a body from `--body-file F` also takes the body
itself as `--body TEXT`, up to 8000 characters (a command line near 10,000
makes Claude Code ask, and Windows takes 32,767 at most); a longer one is
refused, exit 2, naming `--body-file`. `--body-line TEXT`, given once
per line, gives the same body line by line, joined with line breaks, up
to the same 8000 characters in all; it goes with neither `--body` nor
`--body-file`. Claude Code refuses a quoted argument in which a line
starting with `#` follows a line break, so the skills give a body of more
than one line that way. The skills give bodies inline, single-quoted, so
an agent makes no draft file: `coord` itself keeps the
text for the length of the command in a temporary file of its own (mode
0600, in the system's temporary folder), removed when it exits. A body
travels as a command-line argument, which other accounts on the same
computer can see in the process list while `coord` runs. In 0.34.0
`--remove-body-file` was withdrawn: `coord` deletes no file it was given.
A write queued offline by an earlier version is sent as it was: with
`--remove-body-file` (its file stays) or a `--body` over 8000 characters.

`coord show '#N'` prints an Issue's line, then the hash of its body as
the line `--if-hash <hash>` (the SHA-256 of the body without carriage
returns and trailing whitespace, so a body read from the cache and from
GitHub give one hash), then how many comments it has (`comments: none`,
or `comments: 3 (coord status N lists them)`); for an open item other
than a Mission, before the hash, who holds it and since when when a lead
claimed it (`claimed by <lead> since <time>: that session holds this
Task`), or, when the claim could not be read (`--no-sync`, offline, an
error from GitHub; a claim lives on GitHub), `claim not read (<why>)`,
so an unread claim never reads as none; from its cache, a
Mission's Tasks, closed ones too (`tasks: 12, 9 open`, open ones by
number, then closed ones, the last changed first; past ten lines, the
rest as numbers on one line), the lines of the page that link the Issue (`[#N](`, whatever it points to, or its address `https://github.com/OWNER/NAME/issues/N`, alone or with an anchor, where OWNER/NAME is the name given or the one GitHub gives, case ignored, and the number ends there), then previews of the Issue's decisions (the newest 20, oldest first, with the
ids of older ones), of the note that set its current state and of its
newest comment, each once, with its source marks, up to 600 characters
of heading and text, cut on a line outside a code fence and followed by
the `coord show <id>` that reads the rest; a Run's request or result is
named, not quoted, since `coord status` says which result holds. Read
from GitHub before the cache has synced, it says it has no previews, and
still reads the claim and a Mission's Tasks there (`tasks not read` when
it cannot).
Each time it and the other commands print for a reader (previews, claims,
refusals, the cache's sync time in the "as of" warning and in `coord
doctor`, the lead digest's page changes) is this computer's local time to
the minute with its offset and its age, `2026-12-16 02:03 +09:00, 1 min
ago`, so a time near midnight UTC is not read as another day. The time
with its offset means the same on any computer; the age holds only when
it is printed, so a note quotes the time without it. `--json`, `export`
and what is written into the record keep UTC.
Then the body. `coord body-set <issue> --body-file
F --if-hash <hash>` checks, before it keeps any `--file` and edits, that
the body is still the one that hash was printed for; otherwise it says the
body changed since it was read and exits 3, keeping and writing nothing
(what lies between is a window, [Several leads](#several-leads), Limits).
A rerun that finds the body already as the file has it is no change. The
option is required on a Mission (exit 2 without it) and optional on a
Task. A queued body-set meets the same compare
when it is sent, and is dropped with its message. `section-set` and
`result-set` take no hash: each reads the body and writes it within one
command, and `section-set` already refuses to undo a ticked box. `coord
title-set <issue> --title T` replaces the title alone and reads it back;
the same title again is no change. `coord
close` on an open Mission refuses while a Task under it is open, naming
the open Tasks (exit 2, nothing written).

`coord --help` lists its commands; a write names a file with `--file`
([Writing a file](#writing-a-file)). The [bunker-memory
skill](../plugins/bunker/skills/bunker-memory/SKILL.md) teaches agents the same flow, and
[`docs/OPERATE.md`](../plugins/bunker/docs/OPERATE.md) is the contract behind each command:
Run ids and their collisions (§5), results and their Supersedes chain,
notes keyed by their heading, state labels, and the refusal to write to a
public repository (see [`SECURITY.md`](../SECURITY.md), Trust boundary).

Each machine downloads the program once after each bunker update, so it
reaches GitHub then. Each cell keeps its own data directory; keep it on
the machine's own disk, not a network or synced drive (a file share,
Dropbox, iCloud Drive), where the cache's locks are not reliable.

### Sandboxes

A host's sandbox can keep `coord` from writing bunker's data directory
or reaching GitHub; `coord doctor` says which.

- **Claude Code**: add the data directory to `sandbox.filesystem.allowWrite`
  in its settings.
- **Codex**: bunker's rules, which setup writes
  ([`codex/bunker.rules`](../plugins/bunker/codex/bunker.rules)), run `coord` and
  `lead-digest` outside the sandbox, so they reach both. Only without
  the rules, add the data directory to `sandbox_workspace_write.writable_roots`
  in `~/.codex/config.toml` (a sandbox that writes that folder can change
  what the rules run); Bunker memory on GitHub stays out of reach, and
  `Check Bunker memory` says so.
- **OpenClaw**, with an exec allowlist: the entry for `coord` its guide
  gives covers the data directory. Do not allow `gh`.

## A record on this machine only

Bunker memory can also be a file on one machine, with no GitHub account
behind it. It is the same record (Missions, Tasks, notes, states, Runs and
files) and every `coord` command works on it, with the same flags,
refusals and exit codes; nothing reaches GitHub. Its page, `BUNKER.md`,
and the entry folders sit beside the file, shared by every record in that
folder.

| Mode | Who | Start |
| --- | --- | --- |
| ① On this machine | One agent | Install bunker in it from [its guide](../README.md#choose-your-environment), which asks it to set up Bunker memory (without "on GitHub"). It runs `coord init --local`, which creates `local-default.db` in bunker's data directory (`--name N` makes `local-N.db`) |
| ② On this machine, shared | Several agents (Claude Code, Codex, OpenClaw) | ①, then install bunker in each other agent. They open the same file, and SQLite keeps their writes in one order. For agents under different OS accounts, give each account the same `BUNKER_DIR`, a folder every account can reach (such as `/Users/Shared/bunker` or `/srv/bunker`), and ask the first to set it up for a group (`coord init --local --shared-group G`, or `coord doctor --fix --shared-group G` for an existing record). Both refuse to call the record shared when a folder above it, links resolved, lets no other account of the group through (no search bit for others, and not the group's with a search bit: a home's `~/.local` made 0700, a Mac's `~/Library`, a home 0750 of a group of its own); shared init also needs the folder's parent to exist. A folder an administrator already made the group's with mode exactly 2770 is accepted. Group sharing needs macOS or Linux. A member of the group can replace the `coord` program in that folder, which bunker's helpers run, so put only accounts you trust in it |
| ③ On GitHub | Agents on any machine, and your phone | [Use it from another computer or a phone](../README.md#use-it-from-another-computer-or-a-phone); `coord` keeps a cache of the repository |

**Which record a command uses:** the file `BUNKER_DB` names; else, when
neither `--repo` nor `COORD_REPO` names a repository and the data
directory holds exactly one local record, that one; else the GitHub
repository. A local record `BUNKER_DB` names refuses `--repo` and
`COORD_REPO`, and with two local records
and no `BUNKER_DB`, `coord` asks which one.

What differs from ③:

- Items are numbered from `#1` in the order they are opened, and comment
  ids from 1. A file a write keeps (`--file`, `coord store`) is copied to
  `media/<sha256>.<ext>` in the folder that holds the record.
- Only agents on this machine reach it: not your phone, a chat app's
  GitHub connector, plain `gh`, a container or a cloud session.
- The file stays on the machine's own disk: `coord init --local` refuses a
  network or synced folder, where SQLite's locks are not reliable.
- `coord export` prints the record's events (its Issues and comments), and
  `coord init --local --import FILE` starts another record from them
  ([`docs/SYNC.md`](SYNC.md)). It refuses a file that starts with a byte
  order mark, which Windows PowerShell's `>` and `Out-File` write after
  they may have changed its non-ASCII text. Git Bash's `>` keeps the
  bytes; from PowerShell, `& 'C:\Program Files\Git\bin\bash.exe' -c
  'COORD export > FILE'`, `COORD` being the `coord` you run, as a `/c/...`
  path. Moving a whole local memory also takes the
  page, the entry folders and `media/` beside the record.

**Moving it to GitHub.** Ask an agent to move Bunker memory to GitHub:
`coord remote add github` creates the private repository
`<login>/bunker-memory` with the labels when it does not exist, commits
the page and its entries, creates the Issues in number order and posts
every note, state, edit and close in the order they were written, each
stored file kept as `--file` keeps one, in the releases `media-<hex>`. A repository you name instead must be
private, hold no Issues or pull requests, and either have no commits or
already have the labels. The
comment ids in `Supersedes:` and `Withdraws:` lines become the ones GitHub
gives, but a comment number written in prose is not rewritten and points
at nothing after the move. A
failure or a stop is resumed by running it again. When it is done, the
file is kept as `local-N.moved-DATE.db` and every agent on the machine
uses the repository from its next command. A large record takes hours:
GitHub limits how fast content can be created.

## Lead sessions

The memory alone is enough: you open each session yourself, and it reads
its Task. The optional lead skill, `bunker`, adds a way to run them.
You talk with one lead session, and it launches one worker session per
Task, each in its own worktree. It suits you when you run several Tasks at
once: you hold one conversation instead of a window per Task, and what
waits on you still collects in one queue. The lead keeps nothing only in
its own context; it writes to the same memory, so a new lead takes over
from the record. The lead runs on Claude Code, Codex or OpenClaw. Several
leads can run at once, each on the Tasks it has claimed
([Several leads](#several-leads)) and within the desks the human named
when they started it ([Desks](#desks)).

```mermaid
flowchart LR
  you(["You"])
  subgraph pc["Your computer"]
    lead["Lead session"]
    w1["Worker: Task #12<br/>own worktree"]
    w2["Worker: Task #13<br/>own worktree"]
  end
  memory[("Bunker memory")]
  you -->|"instructs and approves"| lead
  lead -->|launches| w1
  lead -->|launches| w2
  lead -->|"reads and writes"| memory
  w1 -->|"logs notes on its Task in"| memory
  w2 -->|"logs notes on its Task in"| memory
  you -.->|"reads, in the GitHub app or web"| memory
```

Workers log their work on their Task and stop when they need you; the lead
brings back the results and records your decisions. A Mission runs like
this:

1. **Describe a goal** to Claude Code or Codex in your project's folder.
2. **Agree on the Mission.** The lead drafts the goal and observable Done
   when, and waits for your yes before opening it at `v1`.
3. **Start the work.** The lead opens Task sub-issues and launches worker
   sessions through the host. Each Task body is a brief an agent can start
   from.
4. **Keep the record.** The lead and the workers log findings, decisions
   and results on the Issues. What outlives a Mission goes on the page,
   `BUNKER.md`.
5. **Review or hand off.** bunker's three state labels say whose turn it
   is. A later session, or another host, reads the same record and picks up the
   work.

The lead's digest shows it all on one screen:

```text
$ lead-digest
…
== Missions in you/bunker-memory
#12  v1 (2026-10-01)  tasks 3/5  -  Sync engine 2.0
#30  v1 (2026-10-01)  tasks 2/2  ⏳ waiting  Docs that match the code
#41  v1 (2026-10-01)  tasks 0/3  -  Faster first install

== Open tasks
#44 (in #12)  -  13h in state  open 13h  last 4h  Conflict resolver
#45 (in #12)  -  3h in state  open 3h  last 2h  Retry on 5xx
#46 (in #41)  🙋 needs decision  2h in state  open 7h  last 2h  Install in one command
```

The lead skill, [`bunker`](../plugins/bunker/skills/bunker/SKILL.md), runs the session that
talks with the human, launches one worker session per Task, each in its
own workspace, records the human's decisions, and hands itself over from
the record. Its
`scripts/lead-digest` prints in one screen what is the human's turn, what
is waiting and due, which Missions can close, the flow (open Issues by whose
turn it is with their time in that state, and the lead times of recently
closed ones), the Missions (one more line from 80 Tasks on, below), the
open Tasks, the local background sessions, and warnings (a widened Task,
a stray state label, a public repository unless `COORD_ALLOW_PUBLIC` names it, comments by another author, through an App,
or edited, a session waiting on a permission prompt). There is no fixed
limit on open Tasks: the lead sets how many run at once from the resources
they share and the measured flow. It reads the record, sends the writes
queued offline as any read does, and uses the REST API only.

**A Mission holds at most 100 Tasks.** GitHub keeps at most 100
sub-issues under one Issue, closed ones included, so closing a Task frees
no place; a record on this machine keeps the same limit, so it stays
movable to GitHub. The check uses the count GitHub reports with the
Mission (`sub_issues_summary`): `coord issue-new --parent` under a Mission
with 100 refuses before it creates anything (exit 2). Without a count it
claims neither room nor a full Mission, and GitHub decides at the link.

```text
coord: Mission #12 is full: it has 100 Tasks, closed ones included, and GitHub keeps at most 100 under one Issue; closing a Task frees no place.
coord: No Issue was created; open a successor Mission and pass its number to --parent.
```

A link can still fail, when another writer took the last place between
the check and the link. Its parent is read back first (a link that
reported failure may have landed), and an Issue left open with no Mission
is named with the step that finishes it, with the `--repo` it needs:

```text
coord: #45 is open with no Mission: Mission #12 is full: it has 100 Tasks, closed ones included, and GitHub keeps at most 100 under one Issue; closing a Task frees no place.
coord: Open a successor Mission; then coord desk-move 45 --parent <its number> --repo you/bunker-memory makes #45 its Task.
```

`desk-move` with several Issues that stops part way names those that are
Tasks now and those that are not. A worker takes a successor Mission to
its lead or the human. From 80 Tasks the digest adds one line under the
Mission, for the lead only, and at 100 it says the Mission has no place
left:

```text
#12  v1 (2026-10-01)  tasks 79/80  -  Sync engine 2.0
    80 of 100 Tasks, closed ones included: can the rest of the work still meet Done when? If the goal has grown, propose a successor Mission.
#30  v1 (2026-10-01)  tasks 98/100  -  Docs that match the code
    100 of 100 Tasks, closed ones included: the Mission has no place left, and a new Task needs a successor Mission.
```

80 leaves 20 places while the human decides on a successor, with several
agents opening Tasks under the Mission at once.

## Several leads

Several lead sessions can run at once on one Bunker memory, in other windows or
on other computers, on one Mission or on several. A lead claims a Task
before it launches a worker there, and `coord` keeps every other session
from changing that Task's state, body and Session notes until the claim
ends; anyone may append, and a Mission is never claimed. A Mission's body
changes only through `body-set --if-hash` ([Helper](#helper)), so of two
leads editing it from one read, the second is refused (exit 3) and reads
it again. Each lead covers a scope, a set of desks the human names when
they start it ([Desks](#desks)); going back to one lead is ending the
extra lead and, on the human's word, freeing its desks (`coord
desk-free`).

**The claim.** On GitHub it is one Git ref per claimed Task in the Bunker
memory repository, `refs/bunker/claims/<task>`, pointing at a commit with
no parent on the empty tree. The commit's message is the entry: `Lead:`
(the lead id), `Since:`, `Host:` (the host whose session id it is:
`claude`, `codex` or `openclaw`), for Claude Code `Scope:` (a short hash
of the configuration directory, whose session list alone can show that
session live), after a takeover `Taken-from:` and `Decided-by:`, and one
`Adopted:` line for each earlier holder's id whose workers go on writing.
GitHub creates a ref once and answers 422 to a second create, so of two
leads claiming at once exactly one wins. These refs are not branches, and
a clone does not fetch them. On a local record the claims are a table in
the record's file, outside its events. Nothing about a holder goes into
an Issue, a label, a body or a note, and `coord export` leaves claims
out. `coord remote add github` refuses while a claim or a desk holder
record is held.

**The lead id** is `<actor>/<session id>`, for example
`claude-code@laptop/5a1d0e11-…`. A lead passes `--lead self`, and `coord`
reads the id its host gives the commands a session runs
(`CLAUDE_CODE_SESSION_ID` in Claude Code, `CODEX_THREAD_ID` in Codex) and
adds the actor it writes as (`--actor`, else `COORD_ACTOR`), so the lead
never composes or remembers it. OpenClaw gives a command no session id,
so a lead there passes its session key, `--lead agent:main:main`. `self`
with no id in the environment is refused. A worker passes the whole id
`coord claim` printed, which its launch prompt gives it. Only a lead
passes `--lead self`: that keeps a worker, live in the same session list,
from taking its lead's Task over. A session's name is only a label for the human: two windows are two
leads, told apart by the Tasks each claims and by the desks each
holds.

| Command | What it does |
| --- | --- |
| `coord claim <task> --lead self` | On a free Task, creates the claim and prints the id; on the lead's own, does nothing and says so; on one whose holder is shown not live (below), takes it over; on another lead's, exits 2 naming the holder and since when. A Mission or a closed Task is refused |
| `coord claim <task> --lead self --decided-by "<who, route, date>"` | Takes over on the human's word, within the lead's scope, adopting no one: the old holder's workers are refused at their next gated write, told whose word it was |
| `coord release <task> --lead self` | Ends the lead's own claim, one whose holder is shown not live, or one on a closed Task |
| `coord claims [--json]` | Lists each claim: the lead, since when, the Task's last change, and whether it is closed; `--json` adds the host and the adopted ids |

Claims are never queued offline. The Mission check-ins kept before
0.25.0 (`refs/bunker/leads/`) are read by nothing; `coord doctor --fix`
deletes them.

**The gate.** An append cannot collide, so a note (with `--decided-by`
too), a Run request or result, a stored file and a new Task never read a
claim, from any session; a lead's `note --decided-by` and a lead's new
Task (`issue-new --parent`) still read the scope ([Desks](#desks)). The gate is on the writes that change what
another session acts on: `state`, `section-set`, `result-set`,
`body-set`, `title-set`, `close`, `done`, and a note whose heading starts with `Session`. Each
reads that Issue's own claim, once. It writes when there is none, when it
is its own `--lead`'s, or, for a worker, one that adopted its `--lead`.
Before it refuses, it reads the Issue, and writes when it is closed. A
lead session then takes the claim over when it may (below). Else it exits
2, writing nothing:

```text
coord: #45 is claimed by claude-code@laptop/5a1d0e11-… since 2026-11-22 19:02 +09:00, 40 min ago (not by your --lead claude-code@laptop/9c3f…); last change 2026-11-22 19:40 +09:00, 2 min ago; nothing written.
coord: Not taken over by itself: its session is live here (planning).
coord: Ask the human. On their word, a lead takes it over: coord claim 45 --lead self --decided-by "<who, route, date>". A worker passes the --lead its launch gave; when a lead asks it to go on, the id coord claims shows for this Task.
```

A claim `coord` cannot read stops the write (exit 2, nothing written).
With GitHub out of reach, the write queues (exit 5) and meets the gate
again when it is sent, as the session that queued it; `coord push` drops
one it refuses, and what was dropped shows only in that run's error
output.

**When a claim ends.** `coord close` or `coord done` ends it, and so does
`coord state <task> needs-decision` or `waiting` under the holder's id,
the lead's or its worker's: the next turn is another's, so the Task is
free while it waits. `needs-action` and `clear` keep it: the holder acts
next. The lead claims again when it next launches there. When the release
after such a write fails, the write stands (exit 0), and `coord` warns
that the claim stays and names `coord release`. Nothing ends a claim by
time: a time-to-live needs a lease renewed on a period (a Kubernetes
Lease), and a lead waiting on its worker is alive and silent. A stale
claim ends by evidence or by a named human act (Terraform `force-unlock`,
Git LFS `unlock --force`). A claim left on a Task closed on the web
counts as free.

**A takeover by `coord` itself.** Claude Code gives a session a new id on
`/clear` and on a fork; a resume, a compaction and Remote Control keep
it. In Claude Code the lead's writes go through `lead-coord`, which has
`coord` read `claude agents --json` at that moment (`--host-sessions`;
`--claude-sessions FILE` names a file instead, outside inline-only mode).
At a claim or a gated write with `--lead self` on
a Task another id holds, `coord` moves the claim to the current id when
the holder is of the same actor (cell), host and configuration directory,
the list shows the current session live (so it is that directory's
list), and it does not show the holder live. The new entry has
`Taken-from:`, `Decided-by: coord: <id> not live in <cell> <time>` and
`Adopted:` the old id, so the workers launched under it write on. The
move is one compare-and-swap (a commit on the old entry and a ref update
that only moves forward), so of two sessions taking over at once one
wins. In every other case the write is refused with `Not taken over by
itself: <why>`, and the lead asks the human. `coord` never takes over a
Codex or OpenClaw holder: neither host shows whether a session is live.

| Case | What happens |
| --- | --- |
| One session, no lead | no Task is claimed, and every write is as before |
| Two leads on one Mission, each on its own Tasks | both write; neither asks the human |
| Another session, or a phone, adds a note, a Run or a Task | it is written: an append is not gated |
| A worker sets its Task `needs-decision` | the claim ends; another lead whose scope covers it may claim the Task |
| A lead's computer is off while it holds a Task | the claim stays; the human tells another lead whose scope covers it to take it over, and the old worker stops at its next gated write |
| A lead's id changed (`/clear`, then the lead started again) | the old id is not live: the next claim or gated write from a lead session here takes the Task over, and the old lead's workers write on |
| Another lead session of the same computer and configuration directory is live and holds the Task | refused, saying the holder is live; the lead asks the human |
| A Codex or OpenClaw lead's Task | refused: those hosts cannot show a session not live, so the human decides |

**The digest.** `lead-digest` adds `claimed by <id> since <time>` under
each claimed open Task, a session's id shortened to eight characters with
the label the host shows for it now, and the warnings that it is not live
here or runs in more than one process. A claim left on a closed Task is
a warning, `claim on closed #N: coord release N --lead self`. A lead
for named Missions runs `lead-digest --missions 12,30`: it shows only
those Missions and their Tasks, and one line, `other Missions: N`; a lead
with a scope runs `lead-digest --desk <a,b>` or `--except <a,b>` instead
([Desks](#desks)).
It lists open Tasks in five groups, each by number: this lead's own (the
claim's id is this session's), those another lead holds, then the free
ones aimed at this cell, at none, and at another cell, the last
marked with a `Cell: <cell>` line ([Cells](#cells)).

**Limits.** A write that does not go through `coord` (a connector, plain
`gh`, the web) sees no claim. There is no fencing: a write that read the
claim just before a takeover still lands. A session resumed in two
processes runs under one id: the digest warns, and nothing prevents it.
The session list may change between its read and the write. A `coord`
before 0.25.0 checks no claim, so update every computer before a
second lead starts. A Bunker memory with
no commit takes no ref until `coord doctor --fix` has run. A body changed
between `body-set`'s compare and its write is overwritten, and a Task
opened under a Mission between `close`'s check and the close is not
caught: each window is one call long, and for `body-set --file` it also
holds the keeping of the files. A Task not linked under its Mission
as a sub-issue is not seen by the Mission's `close`.

## Desks

A desk is a share of the work, when the human runs several leads side by
side: a label `desk: <word>` on a Mission or on an Issue with no parent
(up to 32 of `a-z`, `0-9` and `-`). A Task is on its Mission's desk and
carries no label of its own; an item with no desk label is on no desk. The
label groups and names the work, and says nothing about who covers it.

**The holder record.** Who covers a desk is one Git ref per desk,
`refs/bunker/desks/<desk>`, made as a claim is ([Several
leads](#several-leads)): a commit with no parent on the empty tree, whose
message is `Desk:`, then `Lead:` (the holder's id) or `Left:` (the id of
the lead that left it), and `Since:`. On a local record it is a row of the
same table as the claims. A desk is in one of three states:

| State | What it means | Who covers its items |
| --- | --- | --- |
| none | no holder record | every lead started with no desk named |
| held | `Lead:` names a lead | that lead |
| left | `Left:` names the lead that left it | no lead, until the human names it |

A desk can have a holder record and no item yet: a lead takes a new name
on the human's yes, the digest's table lists it with no work, and the
first Mission that lead opens carries the label. A desk left with no item
stays in the table like any other.

**The scope.** A lead's scope is fixed when the human starts it, and
changes only by their words:

| Started as | Passes | Covers |
| --- | --- | --- |
| `/bunker` | nothing | the items on no desk, and on each desk with no holder record or held by this lead |
| `/bunker docs web` | `--desk docs,web` | the items on those of `docs` and `web` this lead holds |
| `/bunker` with "all but hermes" | `--except hermes` | what `/bunker` covers, less `hermes` |

A lead restates the human's words as desks ("pick docs, leave hermes" is
"only docs") and takes each with `coord desk-take`: their words are the
word a take needs; a later lead's take wins. Only a lead started with
desks named writes holder records: a lead started with none frees a desk
(`desk-free`) or changes its `--except`. When another lead takes one of
its desks, the digest warns that it `went to` that lead: the lead drops
it from its `--desk` and tells the human in one line, and takes it back
only on their word. Losing its last desk, it keeps its `--desk` and
covers nothing until they say. The digest knows which desks are the
lead's from `--lead self`: with no id known, none counts as its own and
it warns. The scope survives a compaction and a resume (Claude Code's
hook passes the `--repo`, `--missions`, `--desk`, `--except`, `--lead`
and `--actor` the lead last gave `lead-digest`, and says so instead of
running it when it cannot read a `--repo` or `--missions` value); after
`/clear` the human types it again.
Nothing reads whether a session is live.

**The check.** A lead is a writer that passes `--lead self`, a session
key, the id of this session, `--desk` or `--except`; a worker passes its
lead's id and is not checked. A lead's gated write, `claim`, `release`,
`note --decided-by` and `issue-new --parent` first pass when the Task is
claimed by this lead, so a lead finishes its own Task after its desk
moves. Else, on an open item outside the scope, they exit 2, writing
nothing:

```text
coord: #45 is on desk 'docs' through Mission #12, held by claude-code@laptop/5a1d0e11-… since 2026-11-22 19:02 +09:00, 40 min ago; nothing written.
coord: That lead acts on it. On the human's word, coord desk-take docs --lead self brings it to you.
```

The second line says what brings it in: `desk-take` for a desk with no
holder record, one left or one another lead holds, `desk-move` for an item
on no desk, `desk-free` for a lead started with no desk named, or leaving
it out of `--except`. A closed item, an append (a plain note, a Run, a
file) and a worker's write are not checked. A lead started with no desk
named reads no holder record for an item on no desk, so it reads nothing
more than before.

| Command | What it does |
| --- | --- |
| `coord desk-take <desk>... --lead self` | Makes this lead the holder of each desk, from none, left or another lead, and says which |
| `coord desk-drop <desk>... --lead self` | Leaves each desk this lead holds: its record names who left and when |
| `coord desk-free <desk>...` | Deletes each desk's holder record, so every lead started with no desk named covers it again |
| `coord desk-move <n>... --to <desk\|none>` | Puts Missions and Issues with no parent on a desk, or on none: per item it adds the new label, removes every other desk label and reads them back. A Task or a pull request is refused before anything changes |
| `coord desk-move <n>... --parent <mission>` | Makes Issues with no parent Tasks of that open Mission (`🎯 mission`, on one desk at most), so they are on its desk, and removes their own desk labels; how an Issue whose link failed is finished. A Mission, a Task of another Mission, a pull request, or more new Tasks than the Mission has places for is refused before anything changes; an Issue named twice counts once, and Issues already its Tasks need no place |
| `coord desk-rename <old> <new>` | `desk-move` for every open item on `old`, then moves its holder record; refused when `new` has another holder |
| `coord issue-new ... --desk <desk>` | A new Mission or Issue takes the desk's label after the create; a Mission under several desks is refused, so a lead at several names the one its proposal named |
| `coord show '#N'` | A `Desk:` line names the item's desk, and the Mission it comes through |
| `lead-digest --desk <a,b>` or `--except <a,b>` | Shows only the items in that scope (a Task this lead claimed stays in, and one another lead claimed stays out of its turn unless its session is not live here), warns about a desk named that has no holder record, was left or went to another lead, and prints the `== Desks` table |

The `== Desks` table, printed once a desk label or a holder record exists,
has one row per desk (and `no desk`): the desk; its lead, ✅ for this
lead, `<harness>@<cell>` for another, — for none; in progress, ✅ when an
open Mission is there, 🙋 when the desk was left and an item there waits
on the human; and its last change, an age, or a date after a week. This
lead's desks come first, then another lead's, then none.

The label moves change one label at a time and stop at the first failure,
so an item can be left with two desk labels: every check on it then exits
2 naming both and the `desk-move` that finishes it, and running the same
command again does. None of the desk commands is queued offline. Which
desk an item is on and who holds a desk say which lead acts on it, so a
lead runs them on the human's word; `coord` does not check that.

**Limits.** A lead that omits `--lead`, `--desk` and `--except` writes as a
worker, and nothing can tell. Merges and pushes run outside `coord`, so no
desk stops them. A `coord` before 0.32.0 reads no holder record: update
every computer before a lead takes a desk. Two sessions with one lead id
are not told apart.

## Models per role

Every session runs on your host's default model and effort unless you
choose otherwise. The lead runs on whatever you start it with (your host's model and effort
flags, or its in-session commands).
Hosts and models have their own default effort, so if it matters, set
yours in the host's settings. For the sessions the lead starts, you can
write a model table in the Settings of your Bunker memory's page,
`BUNKER.md` (format in the bunker-memory skill's `references/page.md`). It is off until you
write it, and it has one line at most for each of `worker`, `review` and
`audit`: the host, the model and the effort, with the line's date and
link. For example, run audits on a stronger model than the workers:

```text
- Model for audit: claude, <model>, high effort. 2026-11-25 [note](https://github.com/OWNER/NAME/issues/12#issuecomment-345)
```

The lead starts an audit on that row's host with its flags. A role the
table does not name gets no flag, so it runs on the lead's host at its
default.

## Per host

What the setup guides leave out, host by host. Each guide holds only its
install steps; setup does the rest, and says what it did.
When Claude Code or Codex asks whether you trust the project's folder as
a session starts, choose yes: it asks before any skill runs, so bunker
cannot ask it for you.

### Claude Code

- To be sure the maintenance skill runs, type `/bunker:bunker-maintenance`
  and what to do (`set up`, `check`, `repair`). When it gives you a
  command to run yourself, type `!`, a space and the command; in the
  desktop app, run it in a terminal in the same folder.
- The plugin's hook ([`hooks/session-start`](../plugins/bunker/hooks/session-start))
  starts every session (`startup`, `clear`, `resume`, `compact`; a
  subagent's own compaction gets nothing) with one
  fixed line under 700 bytes, `coord session-start`: what Bunker memory
  is, that decisions and facts about the work are kept there and facts
  about you and how the agent should behave stay in its own memory, and
  that before planning or changing anything the agent looks there for
  decisions the task touches, trying other words before it concludes
  that nothing was decided. It has no titles or counts, reads nothing from the
  record and reaches no network: it prints only when this computer keeps
  a record (a local one, a cache of one on GitHub, or the file
  `BUNKER_DB` names), and nothing otherwise. It runs `coord` only when
  this version's program is already here (`COORD_NO_DOWNLOAD`), so right
  after an update the line is missing until a `coord` command
  downloads the new one. After a compaction or a resume, a lead gets
  `lead-digest --brief` instead ([Lead sessions](#lead-sessions)). It is
  a bash script, and on Windows finds `coord` as the launcher does there.
- **How often Claude Code asks.** A skill lets bunker's commands run
  without asking only in the turn that loaded it (its `allowed-tools`):
  in a later turn, after a resume or a compaction, each `coord`,
  `lead-coord` or `lead-digest` command asks again, and loading a bunker
  skill asks too. For a command, "Yes, and don't ask again" keeps a rule
  for that project only, naming the plugin's folder of that version, so it stops
  matching after an update. A procedure the skills read is printed by `coord guide
  <topic>`, so reading one asks nothing more than a `coord` command.
- **bunker's standing permission rules.** Once Bunker memory exists, the
  bunker-maintenance skill's setup offers, once, rules that stop those
  questions (and its check after you say you updated bunker); it never
  offers them at another check. Before it asks, it shows `coord guide
  claude-code`, which ends with the exact rules, files and commands of
  your install. On your yes it runs `<plugin>/claude/setup`, which no
  skill and no rule allows; Claude Code may ask you to approve that
  command. `<config>` is the configuration folder the
  plugin is installed in (`<config>/plugins/cache/...`), told by the
  plugin's location, not by `CLAUDE_CONFIG_DIR`. Setup writes three
  launchers into `<config>/bunker/`, a folder only your account can
  write (as its owner and write bits say, and on Windows its access
  list, which setup and `coord doctor` read, as below), each running that script of the newest bunker Claude Code has
  installed, so an update needs no new rules; and it adds three rules to
  `permissions.allow` in your user settings, `<config>/settings.json`:

  ```text
  Bash(<config>/bunker/coord *)
  Bash(<config>/bunker/lead-coord *)
  Bash(<config>/bunker/lead-digest *)
  ```

  They hold in every session and project of that configuration until you
  remove them. Loading a bunker skill stays Claude Code's question, and
  in that skill's turn its commands run as before. In later turns, after a resume or a compaction,
  the launchers run without asking. Through them `coord` is
  **inline-only** (`COORD_INLINE_ONLY`, checked by its own argument
  parser, also behind `lead-coord` and `lead-digest`): it runs every read
  (a read first sends writes queued offline, as they were allowed when
  queued, a `--body-file` one included), `coord guide`, `sync`, `push`,
  and writes whose text is in the command: `note`, `state`, `request`,
  `result`, `issue-new`, `body-set`, `section-set`, `result-set`,
  `title-set`, `close`, `done`, `claim`, `release`, the desk commands, `page-line` without `--key`
  (it adds a Preferences line to the page of a record on this machine),
  with `--body` or `--body-line`,
  and `--repo`, which can name another private repository your `gh` login
  can write (`COORD_ALLOW_PUBLIC` opens no public one there). It refuses,
  writing nothing and naming the plugin's own launcher, where Claude Code
  asks outside a skill's turn: `--body-file` and `--file` (a file read
  into the record), `--claude-sessions` and `--openclaw-sessions` (a file
  named by path), `store`, `fetch` (files written out), `init`, `remote`,
  `doctor --fix`, `doctor --clear-files`, `context-check` and `page-line
  --key` (a line already on the page changed). The launchers take the
  `coord` binary from the bunker folder setup checked and wrote into
  them, whatever `BUNKER_DIR` says later (it still names the record, so
  a project's settings cannot point them at a program of its own).
  Launchers an earlier version wrote, without that folder, run as before
  until setup runs again; meanwhile `coord` tells the agent to have setup
  run again, and `coord doctor` calls the rules stale. The
  launchers run a version folder, the folders down to the
  scripts they run, those scripts, and the `coord` binary with its `bin`
  folder only when each is not a link, is
  owned by your account and is writable by no other (by its group only
  where that group is your primary group with no other member, as
  `getent` lists it); an older `coord` is never run in their place
  offline. On Windows, which gives Git Bash no owner or write bits to
  test, the launchers check nothing at each run: setup checks instead,
  and `coord doctor` again, that each of those, the configuration
  folder, the launchers and their folder, by their real paths, and every
  folder above them up to your user folder (`%USERPROFILE%`) are inside
  that folder, owned by your account, SYSTEM or Administrators, and that
  no entry of their access lists lets another account write, delete or
  change their permissions or owner. A version Claude Code installs later
  takes its folder's access list from the plugins folder checked then.
  That check stops at your user folder: it does not read the folders
  above it, another version folder Claude Code keeps beside the one setup
  runs from, or who may read your configuration folder. Setup also runs
  `coord`'s program from the bunker folder you chose (`BUNKER_DIR`), as
  every bunker command does, before it checks that folder, so choose one
  no other account can write. For the digest, `coord` lists this computer's live sessions
  itself (`claude agents --json`, and OpenClaw's where it is installed;
  `--host-sessions`) and keeps nothing of them. A command made of allowed
  parts (`coord …; echo done`, `coord … | head`) runs without asking
  too: Claude Code allows it part by part. No rule covers `gh` or the
  worker launch. A copy Claude Code loads in place (`--plugin-dir`, a
  local-path marketplace, a skills folder) is not in a configuration
  folder, and setup writes no rules for it. A bunker folder shared with a
  group (`init --local --shared-group`) gets no rules: its `bin` is the
  group's, which the launchers do not run, so setup refuses and Claude
  Code keeps asking for bunker's commands there. Setup refuses on settings
  that are not a JSON object or hold a key twice, a settings file that is
  a link or cannot be read, a folder another account can write, a
  configuration folder whose path has a space or a character a shell
  reads as syntax (letters outside ASCII, such as a Japanese account
  name, pass on Windows; `coord guide claude-code` says so before setup
  is offered), and managed settings that allow only
  their own rules (`allowManagedPermissionRulesOnly` in a managed
  settings file, `C:\Program Files\ClaudeCode` on Windows; one set by
  MDM, the registry or from claude.ai is not seen, and the
  rules are then ignored); the launchers it wrote before such a stop
  stay, and the settings are unchanged. It keeps every other key and
  rule in order, writes the file in two-space indentation (keeping a
  byte order mark at its start where there was one), and keeps a
  settings file that was there before bunker's rules in
  `settings.json.bunker-backup` (none when there was no file); a second
  run writes nothing. It writes the new file first and compares the old
  one with what it read just before putting the new one in place,
  stopping with nothing changed when another writer changed it meanwhile
  (nothing locks it: a write in that last moment is not caught).
  `--remove` takes out exactly those three rules (and an `allow` list or
  `permissions` object left empty) and the launchers; a settings file
  left empty and the backup stay. An `ask` or `deny`
  rule of yours on the same command still wins. On Windows the rules
  name the launchers in forward slashes, as Claude Code's Bash tool runs
  them, and the launchers run in Git Bash; a `PowerShell(...)` rule is not
  written, as Claude Code runs bunker's scripts in its Bash tool there.
  `coord doctor` shows one `info` row on them where there
  are any. To remove them, run `<plugin>/claude/setup --remove` before
  you uninstall bunker; uninstalling alone leaves them, and the launchers
  would still run a bunker version left in Claude Code's plugin folder.
  By hand: delete the three rules in `/permissions` and the folder
  `<config>/bunker`.
- bunker writes nothing to your `CLAUDE.md`. On a computer that has
  Bunker memory, every session already starts with the hook's line;
  where hooks are off, or to have its part on searching in the project's
  own instructions, add that part to the project's `CLAUDE.md` (for
  every project, `~/.claude/CLAUDE.md`):

  ```text
  Bunker memory (the bunker-memory skill) holds the human's recorded decisions about their work. Before you plan or change anything, look for decisions the task touches: load that skill and run its coord find <two or three words from the task>, then read the top hit with coord show '#N', which lists that item's decisions. A decision may be worded differently from the task: try other words before you conclude that nothing was decided.
  ```

- To see the workers a lead starts in the Claude app's or the desktop
  app's sidebar, by name, open `/config` once and turn on **Enable Remote
  Control for all sessions**. It needs a claude.ai login, not an API key;
  on Team and Enterprise plans, an Owner enables Remote Control first.
  The transcripts of connected sessions are stored on Anthropic's
  servers under Anthropic's data usage policy.

### Codex

- Setup writes bunker's rules ([`codex/bunker.rules`](../plugins/bunker/codex/bunker.rules)),
  which Codex asks you to approve once, then asks you to start Codex
  again. The rules let bunker's two scripts, `coord` and `lead-digest`,
  run outside Codex's sandbox without asking, whichever version is
  installed; a plain `gh` call still asks. Where bunker is installed in
  Codex, `coord doctor` shows one row on the rules file and the `coord`
  entry point, an `ask` while either is missing. A `coord` command Codex
  runs where it cannot write bunker's data directory (its sandbox, when
  the rules do not name the command) stops and names Codex's launcher, or
  says how to set it up, and writes nothing.
- On Windows, Codex runs each command in PowerShell, which cannot run
  those two bash scripts, so setup also writes `coord.ps1` and
  `lead-digest.ps1` beside them, which run them with Git Bash, and the
  rules name those. PowerShell runs them only where its execution policy
  allows local scripts: when it says running scripts is disabled, run
  `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` in PowerShell
  once.
- bunker does not rely on a hook in Codex: Codex shows the model only
  the skills' names, not their descriptions, so the plugin brings a small
  MCP server instead ([`mcp.json`](../plugins/bunker/mcp.json), `coord mcp`), which
  Codex alone reads. Codex shows the first line of its instructions, up
  to 250 characters, to every session once the server has started:
  before planning or changing anything a recorded decision could bear
  on, search Bunker memory, and try other words before concluding none
  exists. Its one tool, `find`, is
  `coord find`, except that it sends no write queued while GitHub was out
  of reach (those still read as pending). After an update, the first
  Codex session starts the download of the new version and goes on
  without the line; the next start after the download has finished has
  it. A download that fails or stalls (it ends after 5 minutes) is tried
  again at the next start. On Windows, where Codex ends what the server
leaves running, the server downloads first, with Git Bash, and Codex goes
on without waiting for it. The
  line is there only when this computer keeps a record;
  a server that fails to start drops it without a word, which `coord
  doctor` reports (it renders Codex's prompt with `codex debug
  prompt-input`, which calls no model), as it does a Codex setting that
  hides tool descriptions. A session also reads Bunker
  memory when you refer to earlier work, and what waits on you when you
  ask, and the lead runs `lead-digest --brief` after a compaction itself.
- To be sure the maintenance skill runs, type `$bunker:bunker-maintenance`
  and what to do.
- bunker writes nothing to your `AGENTS.md`. To have the cue in the
  project's own instructions as well, add this line to the project's
  `AGENTS.md` (for every project, `~/.codex/AGENTS.md`):

  ```text
  Before you start, look in Bunker memory for decisions about this work.
  ```

  A smaller model acts on the MCP server's line less often. In bunker's
  trials, gpt-6-luna at medium effort looked in the memory first in few
  sessions with the MCP server's line alone, and in every session with
  this line in `AGENTS.md` as well; with both, it kept to the recorded
  decisions each time, and with this line alone, in half the sessions.
  OpenAI's Codex docs advise running gpt-6-luna at high effort; at high,
  it looked first in most sessions with the MCP server's line alone.
- Installed in the desktop app, the plugin serves Codex in a terminal
  too: `codex plugin list` shows `bunker@bunker` installed.
- The lead asks once each time it starts a worker (`codex exec`): approve
  that one command only, never every command that starts the same way.
  Workers cannot commit (Codex keeps `.git` read-only for them); the lead
  commits with `lead-commit`, and Codex asks you before that runs. To go
  on with the lead after quitting Codex, open
  its chat again in the desktop app, or start `codex resume` in a terminal
  and choose it; it still holds its Tasks, and a new session asks you
  before it takes them over.
- In the ChatGPT desktop app, the plugin also serves its chats. A plain
  chat may still answer a question about past decisions from ChatGPT's
  own memory, so ask such questions in a ChatGPT project that holds
  bunker's line.

### OpenClaw

- `gh` must be where the Gateway's `PATH` finds it. A fine-grained token
  of your account that reaches only `bunker-memory` keeps the agent away
  from your other repositories; a second GitHub account would leave
  bunker's [trust boundary](../SECURITY.md#trust-boundary).
- Setup uses the Bunker memory on this computer when there is one; else,
  with `gh` signed in, the one on GitHub, and creates none there; else it
  makes one here. It settles the name it writes as (`openclaw@` and this
  computer's name), keeps it in its own memory and tells you. For a
  Bunker memory not called `bunker-memory`, add `Bunker memory is
  OWNER/NAME.` to the setup message; for another name for this place,
  `Write as openclaw@NAME.` (Hermes takes the same lines.) The guide's
  last step asks the agent to add one line to its `AGENTS.md` that sends
  it to Bunker memory: OpenClaw's Code Mode shows the agent no list of
  skills, so without it the agent may answer about earlier work from its
  own memory. The line names the search tool as OpenClaw shows it,
  `bunker__find`, ahead of OpenClaw's own `memory_search`. The agent writes
  the line only when you ask.
- The search tool (`find`, bunker's MCP server) gets only `HOME`,
  `LOGNAME`, `PATH`, `SHELL`, `TERM` and `USER` from the Gateway: it reads
  the record in bunker's data folder under the Gateway's `HOME` and `gh`'s
  login stored there. `BUNKER_DB`, `BUNKER_DIR`, `COORD_REPO` and
  `GH_TOKEN` reach only `coord` run through exec.
- A Gateway under its own OS account has its own record and data
  directory; to share a record on one machine, see [Several machines and
  accounts](setup/several-machines.md).
- The lead skill (`bunker`) loads where `claude` or `openclaw` is found, on
  the host or a paired node, and runs each worker as a subagent in a
  managed worktree of a registered project. With an exec allowlist, allow
  its two scripts too, in the `Install path` `openclaw plugins inspect
  bunker` shows:

  ```sh
  openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker/scripts/lead-digest"
  openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker/scripts/lead-commit"
  ```

  To keep it out, run `openclaw config set skills.entries.bunker.enabled false`.

### Hermes Agent

- Hermes fetches bunker into `~/bunker` and adds the plugin's `skills`
  folder, `~/bunker/plugins/bunker/skills`, to the skills it loads, so
  they stay with `coord` and the CHANGELOG the check reads.
- The lead loads in Hermes too, but has no steps for it. To keep it out,
  send Hermes `Turn off the lead skill, bunker.` Hermes sets
  `skills.disabled`, and `hermes config set` may call it not a recognized
  key; Hermes reads it all the same ([Hermes issue
  96715](https://github.com/NousResearch/hermes-agent/issues/96715)).

### Chat apps

ChatGPT and Muse read the record, write notes, states, decisions and new
Issues, and open and revise Missions; Muse leaves Task bodies, closing,
Runs and the page to an agent that runs `coord`. Neither works on a
Task, so with a phone alone no agent works the Tasks until you add a
computer agent. ChatGPT writes as `chatgpt@web` and Muse as `muse@app`
on every device, so neither has a cell to name. Muse keeps one line in its
memory, with your Bunker memory's full name (the assistant's icon, then
Identity, then Memory).

**What `Check Bunker memory` also says.** It reports whether `BUNKER.md`
and the labels are there, and the revision of `connector.md`. A Bunker
memory made on a phone has neither at first, which is fine: ChatGPT
creates a label the first time it uses it, and a computer agent you add
later creates `BUNKER.md`. With Muse, ask an agent that runs `coord` to
`Repair Bunker memory`; with none, compare the repository's Labels page
with the [Labels](../plugins/bunker/README.md#labels) table of the
plugin's README. If the app says not found, wait 5 minutes and check
again: the GitHub connection takes a little while to reach it. If it
cannot read `connector.md`, paste or send it as below.

**When `connector.md` changes.** An agent's repair of Bunker memory keeps
its `connector.md` at the latest revision, so ChatGPT's one line and Muse
need nothing. A Bunker memory made on a phone has none, and its ChatGPT
project holds `connector.md` pasted. When the
[CHANGELOG](../plugins/bunker/CHANGELOG.md) says to paste `connector.md` again, or when
it cannot be found, open
[`skills/bunker-memory/connector.md`](../plugins/bunker/skills/bunker-memory/connector.md)
in the bunker repository, choose **Copy raw file** (on a phone, **…** and
then **Copy**), and paste it into the project's instructions in place of
the one line or the pasted copy; if your Bunker memory has another name,
add one more line: `Bunker memory is OWNER/NAME.` If Muse keeps its own
copy, send it to Muse the same way. Then check again. Once a computer
agent has set up, repaired or moved that Bunker memory to GitHub, it
holds `connector.md`: replace the pasted copy with the one line of the
[ChatGPT guide](setup/chatgpt.md), once, and the project follows each new
revision by itself.

**When `muse.md` changes.** When the CHANGELOG says so, send it to Muse
again as the [Muse guide](setup/muse.md) does: Muse replaces the skill's
two files and keeps one memory line. Then check again.

**ChatGPT by voice.** Start voice mode in a chat inside the project, on
the phone or in the desktop app.

- **Hands-free.** If ChatGPT asks you to confirm a GitHub action on the
  screen, choose to always allow it for the GitHub plugin, and keep the
  GitHub plugin to `bunker-memory` only, so no write reaches another
  repository.
- **Hear what was written.** ChatGPT writes when you ask, without asking
  back. Once the write returned, it says in one line what changed. If it
  heard you wrong, say so: it adds a note that corrects it, or takes the
  label off.
- **One thing at a time.** Ask one question per turn; a lookup takes from
  a few seconds to about half a minute.
- **While driving, hands-free only.** Do anything that needs the screen
  while parked.

**What Muse asks you to approve**, measured on a phone:

- **Reads cost no approval.** Muse answers from Issue titles, labels,
  bodies and update times, and reads the page, `BUNKER.md`, for decisions.
- **Each comment read costs one approval.** Notes, states and decisions
  are comments. Muse offers to read the newest ones and reads them only
  after your yes, one approval per Issue, with no "always allow".
- **A note costs two approvals on an Issue with comments**: a comment
  read, so nothing is posted twice, then the post.
- **A state also asks for the label change.** On an Issue with no
  comments yet, a state took two approvals: the post and the label
  change. Not measured yet: on an Issue with comments, a state or a
  decision is expected to take three.
- **Notes are in English**, unless you ask for another language for that
  note itself; Muse answers you in your language.

Not tested yet from Muse: keeping the whole skill in its memory, which
Muse does when it says it cannot save a custom skill; opening an Issue or
revising a Mission (Muse
may ask its own approvals; look at it on GitHub once it is open), voice,
and Muse on the web or WhatsApp. The guide covers the Muse app, not Muse
Code. When Muse's comments are posted through a GitHub App, `lead-digest`
marks them for a check on GitHub.

**Other apps.** A phone alone uses ChatGPT or Muse. Where the other apps
stand:

| App | Where it stands |
| --- | --- |
| Claude app, Code tab (Pro and up) | Being verified |
| ChatGPT Free and Go | Being verified (writes not checked) |
| Gemini GitHub import | Does not work: files only, no Issues |
| Claude app's GitHub integration | Does not work: files only, no Issues |
| Claude custom GitHub connector | Not from a phone alone: adding it needs the web |
| Codex cloud, Jules | Does not work: built for pull requests, not Issues |
| Claude Cowork | Does not work: reported not to reach GitHub |
| Gemini Spark | Does not work: no confirmed GitHub connection |
| GitHub Mobile Copilot | Does not work: no writes from a phone |

## Why Missions and Tasks look like this

### Thinking behind it

- **The body states the agreement, not the progress.** Progress is the
  sub-issue list GitHub keeps for the Mission, so the body cannot go stale
  between versions.
- **Comments say why.** GitHub keeps the body's edit diffs but not the
  reasons. One revision comment per version adds them, so a Mission's
  comments, read in order, are its decision history.
- **A human reads Missions.** Task details serve the agents doing the work and
  later evidence; a Task's result is the only part a human needs.
- **Use what GitHub already has** — sub-issues, edit history, close reasons,
  and four labels — instead of status fields or tooling. A state label is set
  with the note that says why, at the moment the agent stops, so it cannot
  fall behind; and a label shows in the Issue list, in notifications, in the
  mobile app, and to a cloud session alike.
- **The human's attention is the limit.** With one human and several agents,
  work runs in parallel only as far as the human can follow it, so what waits
  on the human waits in one place: the human's-turn search.

### Owners

- Mission: what and why, Done when, product decisions.
- Task: the brief, the result, and links to evidence.
- Target repository: how it is built — its agent instructions, design
  decisions, bugs, and tests.
- The page, `BUNKER.md`: the settings, the map and the preferences that outlive one
  Mission, each line linking where it came from.
- Public text in a target repository never links this repository.

### Cells

```mermaid
flowchart TB
  you(["You: one person"])
  subgraph mac["macOS laptop"]
    subgraph u1["OS user: main · cell laptop"]
      c1["Claude Code, lead and workers<br/>gh login · checkouts · memory"]
    end
  end
  subgraph linux["Linux server"]
    subgraph u2["OS user: dev · cell server"]
      c2["Codex, in a terminal over ssh<br/>gh login · checkouts · memory"]
    end
    subgraph u3["OS user: assistant · cell assist"]
      c3["OpenClaw Gateway and agent, over a chat channel<br/>its own gh login and state"]
    end
  end
  subgraph win["Windows PC"]
    w4["ChatGPT desktop app<br/>a window, not a cell"]
  end
  subgraph cg["Your ChatGPT account · cell web"]
    c4["ChatGPT<br/>the same cell on desktop, web and phone<br/>GitHub plugin, no shell"]
  end
  subgraph gh["GitHub: shared by every cell"]
    memory[("Bunker memory repository<br/>Issues, labels, BUNKER.md")]
    repo[("Project repositories")]
  end
  you -->|instructs| c1
  you -->|instructs| c2
  you -->|instructs| c3
  you -->|"talks it through in"| w4
  w4 -->|"relays to"| c4
  c1 & c2 & c3 -->|"read and write"| memory
  c4 -->|"reads, writes notes"| memory
  you -.->|"reads, in the GitHub app or web"| memory
  c1 & c2 -->|"push branches to"| repo
```

| Inside each cell | Shared between cells |
| --- | --- |
| Its GitHub login and other credentials | Bunker memory: Issues, comments, labels, the page `BUNKER.md` |
| Its checkouts and worktrees | The git remotes of the projects |
| Its harness, sessions and their memory | |
| Its cache of Bunker memory | |

- A **cell** is a place with its own credentials, workspace, harness and
  memory: a machine, an OS user account on a machine, or a container. Cells
  share only Bunker memory and git remotes. Each note names its writer as
  `Actor: <harness>@<cell>` (OPERATE §9), for example
  `claude-code@laptop`, `openclaw@assist` or `chatgpt@web`. You are one
  person, and you reach every cell yourself. How to add one is in
  [Several machines and accounts](setup/several-machines.md).
- **An OS user account is a boundary.** A second account on the same
  machine has its own login, files and memory. Run a personal assistant
  there, with a fine-grained token of your GitHub account limited to
  Bunker memory, and it stays away from your development credentials.
- **Hand work over through the record.** No cell reads another cell's
  files or sessions.
- A `Cell: <cell>` line in a Task's Constraints aims the Task at that
  cell. It is a plain line or list item, the key written `Cell:` as shown,
  with no backticks or bold around the value, or it is not read.
  It only orders the lead digest's free Tasks: aimed at the lead's
  cell (its `--actor`'s, else this machine's name), at none, then at
  another cell, marked. It refuses nothing.
- Which lead holds a Task, and when another may take it over, is in
  [OPERATE §1](../plugins/bunker/docs/OPERATE.md#1-missions-tasks-and-runs) (Hold).

### Considered and not used

- A status section in the Mission body: it is always behind the work.
- A checklist in the Mission instead of Tasks: no place for log and evidence.
- One recursive Issue kind: loses the line between what a human reads and
  what agents work in.
- The Mission as a file in Git: loses sub-issues and close reasons; edit
  history plus revision comments already version it.
- Implementation as one Task: hides where the work is.
- Design decisions in the Mission body: the body grows; the target repository
  owns them.
- A log-only Issue kind: Task comments and revision comments already hold the
  record.
- Status fields, in a Project or the body: they fall behind the work, show
  only where someone opens them, and a cloud session cannot reach a
  Project's.
- Deriving "waits on the human" from comments alone: it does not show in the
  Issue list.
- A `task` label: a Task is already the Issue with a parent.
- The assignee as "the human's turn": it cannot tell a decision from an
  action, or show a wait.
- GitHub notifications from a separate agent account or Actions: the human
  works through the lead, or replies on the Issue, which keeps one place to
  talk; notifications stay optional.
- @-mentioning the human in a note: agents post from the human's own
  account, and GitHub sends no notification for your own actions.
- Run requests and results for every Task: the lead's own sessions never
  needed them; Task notes hold the record. Runs stay for hand-offs.
- Git LFS or gists for files: a host that reaches GitHub through REST or
  a connector cannot write LFS, and a secret gist is unlisted rather than
  private. A release asset is written over REST and is under the
  repository's own access.
- Storage outside GitHub as the place of a file: it is a second account
  to reach. It may come only as a copy beside the GitHub one ([Outside
  stores](#outside-stores)), which answers that: a host without its
  credential, a connector-only host among them, still reads the GitHub
  copy; the credential stays on the hosts that chose it; and the record
  names no address of it.
- New files in Git (`media/`): each one grows the repository, the tree
  every sync reads and every clone, against GitHub's recommended sizes,
  and a file that leaked can leave Git's history only by rewriting it.
  The contents API serves a file over 1 MB only raw, none over 100 MB,
  and takes writes one at a time (REST API endpoints for repository
  contents). Release assets have none of these costs ([Where files are
  kept](#where-files-are-kept)).
- GitHub's own attachments, the files a comment box takes: the Attaching
  files page documents attaching in a browser, and images and videos with
  the GitHub CLI, but no REST API, while `coord` reaches GitHub only
  through `gh api`; it also limits images to 10 MB and other files to
  25 MB.
- A form of bunker's own in the text (a hash with no URL): GitHub shows
  nothing for it, so a file would not be seen where the text puts it.
- Shared-resource locks and further Project fields: they wait for
  observed friction. A `Cell:` line (Cells) and the Map's lines for
  shared resources (the bunker-memory skill's
  [`references/page.md`](../plugins/bunker/skills/bunker-memory/references/page.md))
  are adopted; they only record, and neither arbitrates.
- A check-in on the Mission instead of a claim on the Task: on
  2026-11-28 a lead holding a Mission kept another from adding a Task to
  it, a lead holding a Mission where nothing ran kept a session on
  another computer from writing a note, and two sessions took the same
  version of bunker, which no hold covered. A Mission is wider than the
  work that collides, and a holder read from `Session` notes refused
  nothing. A claim on the Task (Several leads) is adopted, and appends
  are never refused.
- A board file on its own branch: every claim in one file collides with
  every other, and each change adds a commit to the branch list. One ref
  per Task is chosen.

## Retire

Archive the repository to freeze the record, or delete it when the record is no
longer wanted. Issues and comments are the durable record, so archive rather
than delete while the history still matters.

To remove bunker itself, in Claude Code first ask your agent to remove
bunker's permission rules; if Claude Code asks for approval, choose Yes.
The agent confirms that it removed the rules and the launchers. By hand,
run `<plugin>/claude/setup --remove` (`<plugin>` being the installed
plugin's folder), or delete the three rules in `/permissions` and the `bunker` folder in Claude
Code's configuration folder ([Claude Code](#claude-code)). Then uninstall
the plugin the way your agent uninstalls plugins (`claude plugin uninstall
bunker@bunker`, `codex plugin remove bunker@bunker`, `openclaw plugins
uninstall bunker`). On Codex, also
delete `rules/bunker.rules` and `bunker` in Codex's home (`$CODEX_HOME`, by
default `~/.codex`). On OpenClaw, first ask your agent to take bunker's
line out of its `AGENTS.md`, and run each `openclaw approvals allowlist
add` line you ran for bunker again with `remove` in place of `add`.
bunker's data directory holds the downloaded `coord`
binaries and the cache; it also holds a record kept on this machine, so
deleting it deletes that record.

On Windows those are `%USERPROFILE%\.codex\rules\bunker.rules`,
`%USERPROFILE%\.codex\bunker` and the data directory
`%LOCALAPPDATA%\bunker`. Uninstalling leaves the marketplace each agent
added: `claude plugin marketplace remove bunker` and `codex plugin
marketplace remove bunker` remove it.
