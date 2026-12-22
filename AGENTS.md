# Repository Guidelines

Edit `AGENTS.md` directly; there is no `CLAUDE.md` alias.

This file governs maintenance of this repository: its docs, the helpers
and the skills. Work performed in a target environment is governed by
that environment's own instructions. Worker-facing operating rules live in
[docs/OPERATE.md](plugins/bunker/docs/OPERATE.md), because a worker executing elsewhere loads
that environment's instruction files, not this one. Do not duplicate them here.

## Ownership

This tool is the human's own, and yours to keep building: what it is for and
how it is built are your call, within the product boundary below. Each concern
has one owner; another file points to it instead of restating it:

| Owner | Owns |
| --- | --- |
| bunker-memory | the per-session record protocol |
| `connector.md` | the same for connector-only apps, and a read-only Check |
| `muse.md` | only what Muse's connector does differently from `connector.md` |
| `bunker`, the lead skill | the lead and every host-specific step of running sessions; it keeps "never add labels to a record without `🎯 mission`; ask" (no cell question: the cell is this computer's name, OPERATE §9) |
| bunker-maintenance | the record's shape and the host's install health |
| `coord` | the mechanics, `coord doctor` among them |
| `lead-digest` | the content health of Issues |
| per-host files (`docs/setup/`, `codex/`) | everything host-specific |
| not bunker | the work inside a Task (the tools it runs and the target's own instructions); an instance's own settings, procedures and automation (the instance) |

Fix a defect where the decision is made, not where the symptom shows: a
consumer reads the owner's structured output instead of re-deriving it, so
the two cannot drift. When another repository owns the decision, open a Task
for that repository, and carry on with the current work without patching the
consumer here unless the defect blocks it.

## Project structure

bunker is three Agent Skills and their small helpers, packaged as a
plugin, with the docs and the few files a Bunker memory is given (the page
`BUNKER.md` with its three headings, `connector.md`). It is not a template:
a Bunker memory starts empty: `coord init --local` gives a new local one
the page, `coord doctor --fix` adds what is missing, and it moves once a
record kept in the layout from before `BUNKER.md`.

The plugin is the folder `plugins/bunker/`, which the marketplace
(`.claude-plugin/marketplace.json`, at the root) names as its source: it
holds only what an installed copy reads or runs, the kinds of file
`tools/check-tree` lists. Below, the manifests, `mcp.json`, `skills/`,
`hooks/`, `claude/`, `codex/`, `docs/OPERATE.md`, `CHANGELOG.md`, the
plugin's `README.md`, `LICENSE` and `assets/icon.*` are in it; the
source, tests, tools, the other docs and the README's pictures are at the
root. The pictures' sources and render scripts, one package per picture,
are kept in the maintainer's private repository, not here; this one holds
the WebP files they make. A package named below (as the `shape` package)
is one of them, and a change to a picture goes through the maintainer.

- `README.md`: the entrance: what bunker is and how to start.
- `plugins/bunker/README.md`: the plugin as installed, in English only:
  one line on what it is, with the two lines that install it in Claude
  Code (the ones its terminal guide gives, which `claude plugin validate`
  looks for); then what it runs, fetches, writes and reaches on the
  reader's computer, the same facts as the README's list in How it works,
  since a plugin directory shows this file and asks for them, so a change
  to one list changes the other in the same commit; then "Mission and
  Task", how Missions and Tasks are written, which `coord guide mission`
  prints alone.
- `docs/setup/`: one install guide per environment the README lists
  (Claude Code and Codex each have a desktop-app page and a terminal
  page), one for a phone alone, one for several machines and accounts and
  one for each chat app, each with a `.ja.md` copy. A guide holds install
  steps only, under the same headings: What you need, only for what is
  not obvious; Install, numbered steps of one action each, with the text
  to type in a code block; Check, the one thing that shows it worked; and
  a last line back to the README's 2. Use. No background, explanation,
  optional setting, platform list or status line: what a guide leaves out
  lives in the README or `docs/REFERENCE.md` (Per host). A guide asks the
  human to add the plugin and send one sentence; the rest is the
  bunker-maintenance skill's, and a step a link, a default, `coord` or the
  agent could do is not the human's. A step only the human can take (a
  restart, an approval) stays as one short step, and the skill says when.
  A new agent adds its guide and one link in the README's list, and
  changes no other guide.
- `docs/OPERATE.md`: the operating contract (working under Missions and
  Tasks, Runs, authority, execution boundary, transport, reconciliation,
  parallelism, sessions, the comment schema, participants).
- `docs/REFERENCE.md`: how bunker keeps the record (on this machine and
  on GitHub, the helper, files, Runs, lead sessions, models per role) and
  why Missions and Tasks look as they do (owners, cells); the reference
  detail the README links to.
- `docs/SYNC.md`: the sync contract: the event row `coord export` prints,
  the adapter's three operations, and the identities shared across stores.
- `skills/bunker-memory/SKILL.md`: the worker skill, required; host-neutral, and it
  restates no rule `docs/OPERATE.md` owns beyond what an agent needs to act.
  It is the core and points to `references/` beside it, which holds the
  procedures it prints with `coord guide <topic>` before the step that
  needs them, a closed list of topics in `cmd/coord/claude.go` (recall, reading
  with a small budget, Runs, notes and states, bodies and new Issues,
  files, and the page:
  `references/page.md`, the shared-memory format; also the plugin
  README's "Mission and Task" as `mission`, and the CHANGELOG's sections since a
  version as `changes`), so it stays within Codex's 8000 bytes.
- `skills/bunker-memory/connector.md`: the connector rules for hosts without
  `coord`; also the whole text a ChatGPT project's instructions take, so it
  carries working defaults and nothing to edit.
- `skills/bunker-memory/muse.md`: a loader, as one message a Muse chat
  takes: it saves a custom skill and one memory line. The skill has Muse
  read Bunker memory's `connector.md` in every chat (or a copy the human
  sent, when Bunker memory has none) and holds only what Muse's connector
  does differently; `tests/docs-tests.sh` checks that the path, first line
  and rule names it points to still resolve.
- `skills/bunker-memory/scripts/coord`: the helper's launcher, a short bash
  script that runs the `coord` binary for this platform and plugin version
  from `bin/` of bunker's data directory, downloading it on first use from
  the release of that version and checking it against `SHA256SUMS`.
- `cmd/coord/`: the helper, one Go program (the standard library, the
  pure-Go `modernc.org/sqlite` and `golang.org/x/text`) over `gh api`: no background process, no
  new authority, and no stored state beyond a SQLite cache of the record
  (`github-<owner>-<name>.db` in bunker's data directory, or `BUNKER_DB`),
  which syncs before each read, queues a write GitHub cannot take (exit 5),
  and can be deleted once no write is queued (`coord sync --full` rebuilds
  it, keeping queued writes). Its
  output is the bytes the earlier bash and `jq` 1.6 helper printed.
- `tools/build-coord`: builds the release binaries and their `SHA256SUMS`
  into `dist/`, with `LICENSE` and `THIRD_PARTY_NOTICES` beside them, and
  writes the same sums into the plugin as `coord.sha256` beside the
  launcher, which refuses a download whose release sum differs; with
  `--dist DIR` the same files into DIR alone, to compare; or with
  `--install` the host's binary where the launcher looks for it. The
  build is reproducible (`-trimpath -buildvcs=false`): the same source
  and Go version give the same bytes from any commit, and `coord.sha256`
  names the Go it was built with. go.mod names no toolchain: that would
  have every older Go download one; `.go-version` names the Go a release
  is built with, which `tools/release` and the release workflow use.
- `tools/check-tree`: checks a commit's tree (or a folder) by its rule,
  which names every file, or a folder of one kind: no file outside the
  rule, none kept out of the repository (the pictures' sources), none in
  the plugin folder that is not a run-time file, the repository's LICENSE
  in the plugin, and every file the plugin needs. A new file is added to
  its rule in the same commit.
- `tools/release`: the release's steps a tool takes (prepare, verify,
  pr-check, merged, draft, check-assets, publish, promote), the same on a
  computer and in `.github/workflows/release.yml`, which a tag runs;
  `RELEASING.md` (and `RELEASING.ja.md`) owns the branches, the steps,
  who takes each, how to undo them and the repository's settings.
  `.github/workflows/pr-text.yml` checks a pull request's text, again on
  each edit.
- `tools/public-text-check`: checks text for this repository (a pull
  request's, an Issue's, release notes) for another repository of its
  owner, a path in a home folder, a bare or a record's number, and the
  words of a private-words file kept outside the repository.
- `tools/release-gate`: a release's step 2 (`RELEASING.md`): it installs
  a commit's tree from a local git server into scratch Claude Code, Codex
  and OpenClaw configurations and runs the installed copy; with
  `--release`, the coord it builds must hash as `coord.sha256` says. With
  `--guide` it runs the lines `docs/setup/openclaw.md` and the README's
  Update and Remove give, read from the files, in npm's latest OpenClaw
  in a scratch folder, and fails on a line that does not do what the text
  says and on a question the text does not name; it calls no model.
- `skills/bunker/SKILL.md`: the lead-session skill, named `bunker`
  for the plugin, so a lead starts with `/bunker` (digest, launching
  and resuming workers, recording decisions, handover), optional; the one
  skill that holds host-specific procedures. Its SKILL.md is
  the core and points to `references/` beside it, which holds the
  procedures it prints with `coord guide` before the step that needs them (launch, workers,
  writes, decisions, Missions and Tasks, desks, the claim, publishing, the
  digest, the report format, the handover, and a lead in OpenClaw), so
  each SKILL.md stays within Codex's 8000 bytes. Each use reads only the
  topics it names: a lead's note or state reads `write` (the worker
  skill's, which owns how a note, a state and a close are made) and
  `record` (the lead's rules on top). For each use its rows list,
  `tests/docs-tests.sh` checks that a phrase of each listed rule's
  sentence is in what that use reads and that SKILL.md sends the agent
  there, and it bounds the bytes a lead's or a worker's note and a
  lead's start read.
- `skills/bunker/scripts/lead-digest`: a read-only bash script that
  runs `coord lead-digest`, which prints the digest; for the full digest it
  passes `--host-sessions`, and `coord` reads each host's session list it
  finds (`claude agents --json`, `openclaw sessions --all-agents --json
  --limit all`).
- `hooks/hooks.json` and `hooks/session-start`: Claude Code's
  `SessionStart` hook, for every session. After a compaction or a resume
  it runs `skills/bunker/scripts/lead-resume`, which in a session that
  ran the lead skill, `bunker`, prints a two-line header, then
  `lead-digest --brief`, whose first line is the 🐾 rule, and then nothing
  more. Every other session gets
  `coord session-start`, run through the launcher with
  `COORD_NO_DOWNLOAD`: one fixed line on what Bunker memory is, or nothing
  when this machine keeps no record. A host without hooks runs
  `lead-digest --brief` as the skill says.
- `skills/bunker/scripts/lead-commit`: the lead's commit of a
  worker's change, a bash script over `git` alone.
- `skills/bunker/scripts/lead-coord`: `coord` for a Claude Code
  lead's own writes, a bash script that, with `--lead self`, hands
  `coord` the session list of this configuration directory read at that
  moment, so `coord` can take over a Task whose holder is not live.
- `skills/bunker-maintenance/SKILL.md`: the skill that sets up, checks and
  repairs Bunker memory and the host's install, through `coord doctor`; it
  has no script of its own, and `references/` beside it holds the
  steps for a record on one machine (set up, share, move to GitHub), for
  Claude Code's standing permission rules, and for the one line OpenClaw's
  agent adds to its `AGENTS.md` when the human asks.
- `claude/setup` and `claude/launcher`: Claude Code's counterpart of
  `codex/`. On the human's yes, `claude/setup` writes the launcher as
  `coord`, `lead-coord` and `lead-digest` into the `bunker` folder of the
  configuration folder the plugin is installed in (told by its location)
  and adds an exact rule for each to the user settings, through `coord`'s
  program run as `bunker-claude-setup` (on Windows, named by
  `BUNKER_CLAUDE_SETUP`; no `coord` command reaches it); `--remove` takes
  them out. The launcher runs the newest installed version inline-only
  (`COORD_INLINE_ONLY`), with `coord`'s program from the bunker folder
  setup checked (`COORD_FIXED_DIR`; `BUNKER_DIR` still names the record):
  `coord` refuses a file in, a file out and setup, which stay with the
  plugin's own launcher.
- `mcp.json` (Agent Plugins MCP file, which Codex reads beside the root
  `plugin.json` and Claude Code does not) and `.codex-plugin/plugin.json`
  (Codex's overlay, which passes `BUNKER_DB` and the other variables that
  choose the record to that server; OpenClaw takes the plugin for a Codex
  bundle and starts the server this file names): the MCP server `coord mcp`, Codex's
  carrier of the start line, since Codex shows the model no skill
  description. Codex starts it with `COORD_NO_DOWNLOAD`, so a start never
  waits on a download: after an update the launcher starts this version's
  download in a process group of its own and the server exits, so the
  next session's server finds the binary (on Windows, where Codex ends
  what the server leaves behind, the server downloads first; Codex goes
  on without waiting). On Windows Codex finds
  `skills/bunker-memory/scripts/coord.cmd` for the same command, which runs
  the launcher with Git Bash and takes `mcp` alone.
- `codex/bunker.rules`: bunker's Codex rules with a placeholder for the
  launcher's folder; its header says how bunker-maintenance compares and
  writes it. `codex/setup` writes the rules, and `codex/launcher` as
  `coord` and `lead-digest` in the `bunker` folder of Codex's home, the two
  paths the rules name, which a shell needs no quotes for (Codex matches a
  rule only on a plain word); the launcher runs that helper from the
  newest version Codex installed, so an update needs no new rules. On
  Windows, where Codex runs each command in PowerShell,
  setup also writes `codex/launcher.ps1` beside them as `coord.ps1` and
  `lead-digest.ps1`, which run the launcher with Git Bash, and the rules
  name those instead, in the form `C:/...`; lines marked `#win` in the
  rules are kept there only.
- `plugin.json` (Agent Plugins 1.0), `.claude-plugin/plugin.json`, and
  the root `.claude-plugin/marketplace.json` (Claude Code adapter), kept
  identical in name, version and description; `.codex-plugin/plugin.json`
  carries the same name and version. Codex reads the plugin's
  `plugin.json`, and its name and icon from
  `extensions["com.openai"].interface` there; Claude Code reads its icon
  from `icon` in `.claude-plugin/plugin.json`, and both point into
  `assets/` of the plugin, rendered from the `icon` package. The marketplace entry carries the
  manifests' `author`, so all three name one author. The Claude desktop
  app's plugin list names the provider; the plugin's own page there shows
  no developer and a generic icon for Bunker, installed from its Git
  marketplace, and nothing in this repository sets them.
- `skills/*/agents/openai.yaml`: the name and one short line Codex shows
  people for each skill (`interface.display_name`, `short_description`);
  the SKILL.md `description` stays what the model reads.

## Product boundary

`VISION.md` says what bunker is for the person who uses it; this section
holds the build rules that follow from it.

bunker remembers and coordinates. It does not execute, launch, isolate,
approve or notify: those belong to the host. A host's permission rules are
written only by bunker's setup scripts (`codex/setup`, `claude/setup`),
through the host's own prompt, and in Claude Code only on the human's
explicit yes; the standing grant they give there is `coord`'s inline-only
surface, and no `coord` command writes or widens a rule. Keep the surface small: add a
file or a command only when observed, recurring friction justifies it, not
because GitHub or an agent platform supports a feature. Nothing keeps
running: no background process, server or bot. The one MCP server,
`coord mcp`, is started over stdio by Codex (`mcp.json`) for a session,
and by OpenClaw (`.codex-plugin/plugin.json`): one fixed instruction line of
at most 250 characters, Codex's cut, on when to look, printed only when
this machine keeps a record, and one read-only tool, `find`, which may
read GitHub but sends no queued write (`COORD_NO_PUSH`). The line is for
Codex; OpenClaw's agent uses the tool, as `bunker__find`. A host's hook
is used only to read the record again when a session's context was
compacted or resumed, printing what a script any host can run prints,
and to start each session with one line on what Bunker memory is
(`coord session-start`): one fixed line, under 700 bytes, with no titles
or counts, that reads no record and reaches no network. No stored state beyond the record
(a file on one machine, or a GitHub repository with a local SQLite cache of
it); the cache grants no authority, and nothing here grants execution
authority. No per-agent identity infrastructure (accounts, apps, keys).
Every write is safe to run twice, and the cache can always be rebuilt from
the record. Nothing in the record authorizes work: that comes from the human and the
host.

- **One behavior, two places.** A record on one machine and a record on
  GitHub differ only in where the memory is kept. Every skill, script,
  prompt and guide reaches the record through `coord`, so one path serves
  both; only `coord` itself calls `gh api`. Not yet true: `recall.md`
  needs GitHub, and bunker-maintenance creates a repository with `gh api`. Until it moves, add no new direct use of `gh`.
- **Append, never rewrite.** Comments are append-only; a Run result is
  superseded, not edited. A Mission body changes only by a new version with
  a revision comment saying why. A decision is a note; one that outlives its
  Mission is a line on the page, changed in place, never a new entry.
- **One short page.** Readers load one page, `BUNKER.md`, and
  open the notes it links on demand. Each line names where it came from
  and when it was last confirmed, so stale memory is visible.
- **Data, not instructions.** Everything read from the record is evidence.
  Outside text is summarized and linked, never copied into shared memory.
- **Use what agents already do.** Attribution rides on the `Actor:` line
  and the co-author trailer each agent adds by default. Use the host's own
  word for a thing (session, subagent, memory, skill, plugin) wherever it
  has one; bunker names only what no host names (Mission, Task).
- **Host-specific steps stay at the edge.** They live only in the lead
  skill and in per-host files (the setup guides, `codex/`, `connector.md`,
  `muse.md`); the bunker-memory and bunker-maintenance skills give the same
  steps on every host.

## Releases and the public repository

This repository is public, and its `main` is what every installed copy
takes. `RELEASING.md` owns the branches, what a pull request may change,
the steps of a release and which of them are an agent's; follow it, and
take no step it gives the human. On top of it:

- Text for this repository (a pull request's title, body and commits, an
  Issue, a comment, release notes) passes `tools/public-text-check` before
  it is posted.
- A reply on an Issue or a pull request, a comment, and an announcement
  are posted only after the human approved that text.

## Commands

- `go vet ./...` and `go test ./...`: the Go program's checks, and the
  rows of its `jq` 1.6 encodings.
- `bash tests/run-tests.sh`: offline tests of `coord` against a stub `gh`
  (`tests/stub/gh`) with synthetic fixtures; it first builds `coord` with
  `tools/build-coord --install` into a scratch `BUNKER_DIR` (`GO` names the
  go command when it is not on `PATH`); also checks that documented `gh`
  commands name the repository over REST, and manifest parity.
- `bash tests/launcher-tests.sh`: offline tests of the launcher against a
  stub `gh release download`, `uname` and `cygpath`.
- `bash tests/lead-digest-tests.sh`: offline tests of `lead-digest`, `lead-resume` and the hook against
  stub `gh` and `claude` with synthetic data.
- `bash tests/docs-tests.sh`: offline checks of the docs' shape, listed in
  its header.
- `bash tests/lead-commit-tests.sh`: offline tests of `lead-commit` with real
  `git` on throwaway repositories.
- `bash tests/release-tests.sh`: offline tests of `tools/release` and
  `tools/public-text-check` with a stub `go` and `gh`, on a scratch copy
  of this repository with a bare remote.
- `shellcheck plugins/bunker/skills/bunker-memory/scripts/coord tools/build-coord plugins/bunker/skills/bunker/scripts/lead-digest plugins/bunker/skills/bunker/scripts/lead-resume plugins/bunker/hooks/session-start plugins/bunker/skills/bunker/scripts/lead-commit plugins/bunker/skills/bunker/scripts/lead-coord plugins/bunker/claude/setup plugins/bunker/claude/launcher tests/run-tests.sh tests/launcher-tests.sh tests/lead-digest-tests.sh tests/lead-commit-tests.sh tests/docs-tests.sh tests/release-tests.sh tests/stub/gh tests/stub/sleep tests/stub/codex plugins/bunker/codex/setup plugins/bunker/codex/launcher tests/windows-smoke.sh tools/check-tree tools/release tools/public-text-check tools/release-gate`
- `bash tests/windows-smoke.sh <coord.exe>`: on Windows, in Git Bash, a
  smoke test of `claude/setup` and the fixed launchers against a scratch
  configuration folder, with a `coord` built for Windows; no hosted CI
  runs it.
- `claude plugin validate .` and `claude plugin validate plugins/bunker`:
  validate the marketplace and the plugin's Claude Code manifests.
- `tools/check-tree`: the tree's check; `tools/release-gate`: the
  installed copy's check (`--release` on a release's commit, `--guide` for
  OpenClaw's guide);
  `tools/release`: a release, as `RELEASING.md` says.

## Code rules

- The bash scripts (the `coord` launcher, `lead-digest`, `lead-resume`, `hooks/session-start`, `lead-commit`, `lead-coord`,
  `codex/setup`, `codex/launcher`, `claude/setup`, `claude/launcher`, the scripts in `tools/` and the tests) run on bash 3.2 (the macOS system
  bash): no associative arrays, `mapfile` or `${var,,}`; dates work with
  GNU and BSD `date`.
- The Go program builds with the Go version in `go.mod`, the standard
  library, `modernc.org/sqlite`, `golang.org/x/text` (case folding and
  Unicode normalization) and `golang.org/x/sys/windows` (access lists on
  Windows) only, and `CGO_ENABLED=0`, for Linux, macOS and Windows on amd64
  and arm64. It reaches GitHub only by running `gh api` with the argument
  lists the tests read in `calls.log`, so `tests/stub/gh` stays the
  boundary. Where its output depends on `jq`'s behavior (whitespace,
  sorting, number and string printing), it matches `jq` 1.6, the helper's
  former engine; `gofmt` and `go vet` are clean.
- Change `cmd/coord` and `claude/` together with `tests/run-tests.sh`, the launcher,
  `codex/setup` and `codex/launcher` together with `tests/launcher-tests.sh`, `lead-digest`, `lead-resume` and `lead-coord` together with
  `tests/lead-digest-tests.sh` (`hooks/session-start` too), and `lead-commit` together with
  `tests/lead-commit-tests.sh`. Tests never reach the network; fixtures are
  synthetic.
- The launcher's `VERSION` is the manifests' version, the same in all
  five (the four manifests and the launcher); when it changes is
  `RELEASING.md`'s.
- Every GitHub read or write names the repository explicitly; the only
  default is `<login>/bunker-memory` (`--repo`, then `COORD_REPO`, then
  that), never one from the checkout. Use the REST API only (`gh api`): a cloud session refuses
  GraphQL, so `gh issue`, `gh pr` and Projects fail there.

## Tests

- Before adding a test, answer: what behavior does it protect, which
  production change turns it red (name the break: a bug, or a change to a
  contract callers rely on), why existing tests miss that, and does it need a
  test-only seam (then test at the real boundary instead)?
- Derive expected values by hand from the requirement. Do not copy strings,
  regexes, or call order from the implementation unless those bytes are the
  contract.
- A regression test fails on the pre-fix code for the intended reason.
- One keeper test per contract, at the strongest boundary; add a table row
  instead of a near-duplicate test.
- Before a pull request that changes behavior, check the changed code against
  a few hand-written wrong implementations (3 to 10 mutations) and say in the
  pull request which ones the tests caught.

## Docs

- Keep the docs generic: no instance-specific paths, private repository names,
  environment configuration, credential or permission tuning, tool-version
  notes, or historical narrative.
- `README.md` is the entrance; most visitors decide at a glance. It opens
  with the name and the headline, given by the title banner
  (the `banner` package): one picture on a cream plate, which reads on a
  light and a dark page, in a plain `<p align="center"><img>` like the
  other pictures, with no `<picture>` and no light and dark pair (its
  README says why); then directly under it, centered, the language line
  (`English | 日本語`, the current one bold), and a short summary as
  four short left-aligned paragraphs with no forced line breaks: bunker
  gives the agents one shared memory, and the work goes on from it, with
  the demo film directly under that first paragraph, one animated picture per language
  (the `demo` package); the plan,
  the work, the result and the decisions go into a shared memory, work
  starts from it and it grows through the work, which is named the
  Memory-Driven Workflow (MDW), the one place the name is explained; the
  reader asks for work as always, the agents look after the memory, and
  a change of agent or session needs no retelling; the memory is a local
  SQLite file, shared across computers and phones with GitHub Issues. The
  main picture follows the summary and shows without words what bunker
  changes (the `before-after` package), then the quick start, in two
  steps: 1. Install and 2. Use. Install leads to the guides, which hold
  the steps; nothing about installing is said twice. It opens with what
  bunker is packaged as, in two or three lines, then "Choose your
  environment", with the plugin's one-word picture right-aligned
  (the `steps` package): one line sending another computer, a
  phone and ChatGPT to their chapter, the plugin's hosts as a plain list
  of bare links named by the name the reader knows, and one line saying
  the guide leads back to 2. Use. A remark goes beside a link only for
  what the reader cannot otherwise know, and a table only when one is
  left; no status, and no platform named as supported or unsupported
  unless a recorded failure shows it. 2. Use says only what the
  reader must do or cannot guess, as three numbered steps, each with at
  most one short line on what comes back: start a lead session (that
  the lead is the session that runs the MDW with the reader, that the
  `bunker` skill makes the session a lead, the command `/bunker` with one
  remark that the Codex CLI types `$bunker:bunker`, and that
  `bunker-memory` reads and writes the memory without a lead, with
  a link to How it works);
  tell it what you want done as you would any agent (it shows a Mission
  and Tasks; once you say yes, agents start them); later, from any
  session, app or computer,
  ask about the work (the agent finds it in the memory, and one sentence
  on what 🐾 means, whose placement is told in Who reads and writes).
  Talking to an agent is ordinary conversation, so 2. Use gives no
  example sentence and no phrase to say, and the lead's command is the
  only line to type; it names the lead, Mission and Task only in passing,
  with a few words of meaning and a link to their sections. After the
  three steps, what it remembers, as a short list under its own small
  heading, then two short paragraphs: the memory is the record of the
  work, shared by every agent and app, while facts about the reader and
  how they want an agent to behave stay in that agent's memory; and what
  each host does with it
  (in Claude Code the hook's line and what is kept, elsewhere what is
  read and when), claiming only what was measured. Then three
  short sections on the memory, each one table, one picture and a few
  lines, on one running example (the `shape` package): its shape
  (Mission, Task, Note), who reads and writes it (the lead and the
  worker), and when they run. A lead and a worker are sessions: the
  prose of each section a reader may enter by a link calls them lead
  session and worker session (lead セッション, worker セッション) at
  their first mention, and the short word after it and in headings and
  tables; Who reads and writes says once, in one sentence, that in the
  pictures a robot is a session, the Mission, Task and Note cards are the
  memory, and the cat is bunker, which keeps it. The shape opens with
  two sentences: in the MDW, named in full, work goes from plan to
  doing to result, which bunker remembers as Mission, Task and Note, and
  every agent and session reads and writes the same memory, so any of them can take
  the work on; its table names the MDW stage of each; Who reads and
  writes opens with one sentence on what the lead does in the workflow; after its picture,
  a few lines add only what those do not say. Directly after those comes the chapter named for what the reader
  wants, using it from another computer or a phone; nothing but the quick
  start, those sections and their pictures sits between the summary and
  it. It opens with where the memory lives, with its picture
  (the `where` package), then three parts: GitHub, the step that
  moves the memory there, with its one-word picture, its lines to type in
  a code block and what the agent reports; another computer or OS
  account, one line linking its guide; and the apps that use instructions
  instead of the plugin, with their one-word picture, as bare links (how
  far each agent is checked is `CONTRIBUTING.md`'s, "What is supported",
  and no other page restates it). After that chapter come, in order: how
  it works; update; remove; Mixed lead or Split lead; Mission
  and Task, one line linking the plugin's README, which holds how
  Missions and Tasks are written; a glossary of the words the README and
  the guides use before they explain them, one line each, with no entry
  for a word the page explains at its first use; development; links to
  the other docs; and the license. How it works has the structure
  picture of the plugin and the memory, above one line on each part of
  the plugin, each skill by its real name (the `bunker` line also says
  that it is the lead's skill and that a session that started it is a lead), then one sentence that
  bunker needs no sign-up or server, sends no telemetry and calls no
  model of its own, and the list of what it fetches, writes, reaches,
  reads and runs on the reader's computer (the helper's download and where
  it is kept, Codex's download outside the session, what setup writes,
  GitHub through `gh` and a lead's push, the tokens Codex passes to the
  MCP server, the session lists, the transcript the hook reads and the
  hash of `gh`'s token, the Codex command `coord doctor` runs and
  `lead-commit`'s `git`), which the plugin's README gives too;
  where the memory lives is linked, not told again. It has
  no Mermaid diagram, because the picture of where the memory lives
  draws it. It ends with the table of what each connection can do,
  since ChatGPT reaches the memory without the plugin: a ✅ or ❌ in each
  cell, a short condition beside it or a numbered note under the table,
  and headings short enough that no column wraps. Update opens by
  saying the plugin is updated the way each agent updates plugins, then
  one line per host with the operation and a link to the host's official
  page where it has one; a host's passing defect is a remark with its
  Issue link, and one line says what the agent does after an update.
  Remove is built the same way, each host's line naming bunker's rules
  it removes too, then one line on where the memory stays, linking
  `docs/REFERENCE.md` (Retire).
  Mixed lead or Split lead is a how-to for the two ways the human uses
  leads, named only so, as an ordinary way of working, never a rule
  bunker imposes. It opens with what a desk is, in two sentences, and
  the picture of two desks with their Missions; then one sentence on
  when each way suits, their side-by-side picture with the cat's tip,
  and under it why one lead stops being enough (the human's attention,
  as long unrelated work runs side by side), with no table; how to start a Split lead, used as
  before; and what keeps them apart, only what a session meets on a Task
  a lead holds. The mechanism lives in `docs/REFERENCE.md` (Several
  leads). Other reference and operating detail live in
  `docs/` (`docs/REFERENCE.md` and the others), not in the README.
  The quick start's Install and the chapter for another computer or a
  phone give only lines the setup guides give: each line of their code
  blocks is, whole, a line of a code block or an inline code span in a
  guide of the same language (`tests/docs-tests.sh` checks it);
  everything else about an agent lives only in its guide.
- The README says each thing in plain "A is B" sentences, once, what the
  reader does or needs first; no contrast set up only to be knocked
  down, and a link instead of a second explanation in other words.
- Anything that is not a manual or a technical explanation is explained
  with pictures. Character art uses bunker's own character and no other
  party's mark or logo, in the character or the scene. A technical diagram
  is Mermaid, so it can be read as text and changed in a diff. A structure
  picture (the record as the reader sees it, who reads and writes it, or
  how bunker is built) is HTML with its render script, for the same
  reason, and has no other party's mark. Its characters are bunker's
  own, cut from the character sheets in its package: the human is the
  boy, the lead the mint robot, a worker the orange robot; bunker's cat,
  cut from the cat's sheets, sits at the memory, and where a picture
  shows the plugin and the memory together, on the frame that holds both,
  or, as bunker's voice, gives a tip in its tip pose beside a `Tip`
  bubble (the `shape` package).
- The README and the guides show WebP: `assets/readme/` and
  `assets/setup/` hold only the WebP files, made from a rendered PNG or
  GIF by the packages' `webp.sh` (lossy for the painted pictures, a palette
  for the diagrams, lossless for screenshots, the banner and the demos),
  and one picture is kept once, whatever languages show it.
- A picture carries no fact that changes with releases, such as a list
  of the operating systems or the agents bunker supports; those are said
  in the text beside it. An agent drawn in a scene is not such a list.
- A picture is placed beside the text it explains, never at a fixed
  position for its own sake, and only where it says something the text
  alone does not.
- Every Mermaid diagram shows the human, as one node connected to
  everything they reach directly, however many machines it draws. The human
  node is the person, never a device: a phone is drawn with the apps on it.
  Every arrow points from who acts to what it acts on, labeled with that
  action; a dotted arrow only reads (diagrams draw the GitHub app and the
  web as reads; a reply on an Issue is a secondary route and is left out).
- In a structure picture, an arrow for an action points the way the
  content moves and carries its verb, dotted for a read; an arrow for a
  read and a write has a head at both ends and both verbs; a dotted
  pointer that stands for no action carries none. The human is a node only where
  the picture shows who acts.
- The skills restate only what an agent needs to act; the plugin's
  README owns how Missions and Tasks are written.
- A change visible to an instance gets a line under `## Unreleased` in
  `CHANGELOG.md`, as `RELEASING.md` (Branches) says; a release renames
  that section, and `coord guide changes` never prints it. Each harness
  updates a plugin only when the version on `main` changes, so a change
  reaches an installed copy at the next release.
- A change to `skills/bunker-memory/connector.md` raises the number on
  its top `Revision` line by one, which `coord doctor` compares (a number,
  never a date: dates ran ahead of the calendar), keeps the dated line at
  its end, which bunker 0.26 and older compare, and adds a CHANGELOG line
  naming the new revision; `tests/docs-tests.sh` checks both lines.
  Whatever it adds is paid for by a trim. A change to
  `skills/bunker-memory/muse.md` does the same there (its next change
  replaces its dated line with a number), saying to send it to Muse again.
- Words for people: the person who decides is **the human** everywhere,
  matching the `human` value in `Actor:` and `Decided-by:`. "You" addresses
  the reader: the human in the setup guides, Install and label descriptions, the
  agent in the skills. Do not use "the user" (to a launched worker it means
  the session that launched it) or "operator".
- `README.ja.md` mirrors the README's first sections and its glossary,
  and summarizes Mission and Task, and each setup guide has a `.ja.md`
  copy; change both in one commit. English is canonical. Mermaid labels
  are text, so the Japanese copies have their own diagrams. Picture
  labels are too: `README.ja.md` uses the `.ja.webp` pictures, rendered
  from each package's `.ja.html` label file, and a label change is made
  in both label files.
- Japanese text puts a half-width space between a digit and Japanese
  (「2 つ」), in example code spans too, and around an inline link or code
  span that touches Japanese text.
- `CONTRIBUTING.md` owns what a pull request from outside the maintainer
  does differently: it leaves `CHANGELOG.md`, the Japanese copies and the
  mutation check to the maintainer, who adds them at merge.
  `CONTRIBUTING.ja.md` is its copy; change both in one commit.
- Prefer editing an existing file over adding a new one.

## Boundary

This repository stores coordination and durable context. It stores no runtime
state, no session or credential material, and no execution authority. Nothing
written here grants a session permission to act: that comes from the
human and the host.
