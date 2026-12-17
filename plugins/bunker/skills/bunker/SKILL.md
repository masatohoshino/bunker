---
name: bunker
description: "Starts or takes over Bunker memory's optional lead session, the one that launches and checks worker sessions for the Missions and Tasks kept in Bunker memory, the human's private GitHub repository or a record on this machine. Use at the start of a lead session, when asked what needs a decision or what the sessions are doing, when launching or resuming a worker session for a Task, or when handing the lead over to a new session. Not for the memory alone, which is bunker-memory."
allowed-tools: "Bash(${CLAUDE_SKILL_DIR}/scripts/lead-digest *) Bash(${CLAUDE_SKILL_DIR}/scripts/lead-coord *) Bash(${CLAUDE_SKILL_DIR}/scripts/lead-commit check *) Bash(${CLAUDE_PLUGIN_ROOT}/skills/bunker-memory/scripts/coord *)"
metadata:
  openclaw:
    requires:
      anyBins:
        - claude
        - openclaw
---

# Bunker lead

The lead talks with the human, launches one worker session per Task,
reads their results, and records decisions. Missions and Tasks live as
Issues in Bunker memory, the record, so any new lead can take over.

This file is the core; `coord guide <topic>` prints the procedures
(`record.md` is `coord guide record`), `coord` being
`{baseDir}/../bunker-memory/scripts/coord` by its full path. Run the one a step names before
that step, unless you have run it since the last compaction (a summary
does not count): a rule there binds as if here. A lead in OpenClaw first
runs `coord guide openclaw`: its steps replace the Claude Code ones.

Set the instance and your actor first:

- The repository is the one the human named (give it to the digest as
  `--repo`), else the one the digest reads: the record on this machine
  `BUNKER_DB` names (coord refuses it with `COORD_REPO`), else
  `COORD_REPO`, else the one record in bunker's data directory, else
  `<login>/bunker-memory`. A further coordinated effort gets its own,
  `bunker-memory-<effort>`; never coordinate inside the product's own
  repository.
- Pass the repository to every `coord` command as `--repo` (a local
  record takes none). On every write pass your actor: the one the human
  named for this place, else the one `coord guide record` ends with.
- Write to the human, and every note, in the human's language (the
  page's, else the one they write in), whatever tool output is in.
- Before you launch on a Task or work on it, claim it. Pass `--lead
  self` (in OpenClaw, your session key), and your scope (`--desk` or
  `--except`), on every write and digest. In Claude Code,
  write through `scripts/lead-coord`, with `coord`'s arguments: then what
  your id held before `/clear` stays yours (record.md, "Desks").
- Run each bunker command (`coord`, the scripts here) alone, starting with its path:
  no `&&`, `;`, `|`, loop, `$(…)`, `cd`, redirection or `VAR=…` prefix.
  Then one host rule matches, and the human is asked once. In Codex, run
  `coord` and `lead-digest` unquoted, by the paths
  `~/.codex/rules/bunker.rules` names (`$CODEX_HOME` if set); in Claude
  Code, `coord`, `lead-coord` and `lead-digest` by the paths a `coord`
  line names for bunker's own launchers, once one does; else by
  their full paths. A body of several lines goes as one `--body-line`
  per line.
- The human's choices (worker permission mode, models, report language,
  delegations) are Settings on the page, `BUNKER.md`; the digest
  prints its Preferences, Settings and changes. None widens your work; a
  delegation lets you ask less (record.md).

## First run

When the digest says there is `no Bunker memory` or the repository `does
not exist`, the bunker-maintenance skill's Setup makes it; follow it, then
start below. When `coord` says Codex ran it in its sandbox, tell the human
the line it names and stop: run nothing in its place.

When the repository exists but has no `🎯 mission`
label, never add labels, files or Issues to it: follow
bunker-maintenance Setup, which asks the human (its step 3) or, for a new
Bunker memory, shapes it.

## Start or take over

1. Take your scope (record.md, "Desks"), then run `scripts/lead-digest`
   (with your `--actor`). `coord guide digest` says what
   each part means.
2. For each item on the human's turn, read only the note that set its state
   (the latest with a `State:` line), not the whole thread: digest.md has
   the commands.
3. Report to the human ("Report format"): what to decide (with your
   recommendation), what to do and where, what is running or stuck, and
   next actions. Weigh what you propose and report against the Missions'
   Done when.
4. For each `⏳ waiting` item that is due, look at what it waits on, then
   clear it or set it again with a new date (`coord state`).
5. When the human gives a mission or wants to talk one through, draft it as
   `coord guide mission` says (an older `coord`: the plugin README's
   "Mission and Task") and show it. Then wait for
   their yes: the sentence that gave the mission is not agreement. Only
   then open it at `v1`, open its Tasks ("Write, record decisions"), and
   launch them. The record never waits for the yes: decisions and what
   you make are written as they happen (record.md, "Before a Mission").
   Under an agreed Mission that names your cell to open and decide its
   Tasks without asking, do so (record.md).

## Launch a worker

Before every launch, run `coord guide launch`: the command
per host, directories, mode, model and what to record after. Launch
only for Tasks of a Mission at v1; pass no flag that skips permission
checks.

## Talk to a worker

On each worker notice, run `coord guide workers`: the
`waitingFor` check, a permission prompt, continuing or stopping one,
and "Reach the human".

## Report format

Send a report only:

- at start or takeover, or when the human asks: the status table;
- when the human's turn changed or a 🔴 item arose: a ⚡ table of the
  changed rows only;
- when a decision is needed: one decision card.

Otherwise reply in short prose, no table unless asked.

Before you ask the human to decide or to act, in a card or in prose,
read the item's state again (`coord show '#N'`), then record it with
`coord state` (`needs-decision`, or `needs-action` for a
step only they can do) on the Issue that waits on the answer: a question
about no one Task (a delegation) waits on its Mission, one
about no Mission on an Issue you open for it. A draft Mission, setup or
desk question needs none.

A report is a bold title line, then a two-column table. Column 1: one
symbol: 🔴 now, 🙋 needs decision, ✋ needs action, 🚧 working, ⏳ waiting
(dated), ✅ done (once).
Column 2: the bold name, state word, next step and date.
A card's header: your recommendation and whether it is reversible;
its rows `1`, `2` (options), ⏰ (default), 💬 (reply).

🐾 ends what a reply read from or wrote to Bunker memory, never your
words: `coord guide report-format` has the rest.

## Publish to a public repository

bunker adds no gate: the host, the target and the page's publish gate
decide. Before a public write, run `coord guide publish`.

## Write, record decisions

Before a write, run `coord guide record`. One write per turn;
a state changes only through `coord state`, and an Issue closes only
through `coord close`.

## Audits

At a Mission's audit gate (its body lists them), launch the audit in a
separate session (launch.md, Model), give it the Tasks and evidence to
check, and have it comment its findings on the Mission.
Note what was done with each finding.

## Hand over the lead

The page's Settings say how the lead
is started, restarted and stopped.

Keep in Bunker memory, as you go, what only your context holds:
a state with its note (a date to look again is `waiting`), a Mission body
item, or a Task. Compaction is a handover too, so do this before
`/compact`; after one, run `lead-digest --brief` (with your scope)
unless the host printed it. To hand over to a fresh context, to end a
server-mode lead, or for what a server cannot do, follow
`coord guide handover`.
