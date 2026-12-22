# bunker

The bunker plugin as an agent installs it: three Agent Skills
(`bunker-memory`, `bunker`, `bunker-maintenance`), the launcher of the
`coord` helper, Claude Code's SessionStart hook, the MCP server Codex and
OpenClaw start and the setup scripts for each host's permission rules. In Claude Code, type
these two lines, one at a time, to install it:

```text
/plugin marketplace add masatohoshino/bunker
/plugin install bunker@bunker
```

What bunker is, how to use it, and the guide for each other agent are in
[the repository's README](https://github.com/masatohoshino/bunker/blob/main/README.md);
the [CHANGELOG](CHANGELOG.md) says what each version changed.

## What it runs, fetches, writes and reaches

bunker needs no sign-up or server, sends no telemetry and calls no model
of its own. On your computer it does only this:

- **Runs**: the hook at the start of each Claude Code session, the MCP
  server `coord mcp` with each Codex session and in OpenClaw for its
  search tool, `coord` when an agent reads or writes the memory, `codex debug prompt-input` when `coord doctor`
  checks Codex, and `git` when a lead commits a worker's change with
  `lead-commit`, which commits only the files the lead names and pushes
  only when the lead asks.
- **Fetches** `coord`'s program once per version from the GitHub release
  of masatohoshino/bunker, checked against the release's checksums and
  the ones this plugin carries (`coord.sha256`), into `bin/` of bunker's
  data folder. A new version removes one no agent there ran for 14 days.
  In Codex, when the MCP server starts before the program is there, it
  starts the download in a process of its own, which outlives the session
  and is stopped if it has not finished in 5 minutes; on Windows the
  server downloads it first.
- **Writes** the memory in that folder: the memory itself, or a cache of
  the one on GitHub. On your yes, setup writes bunker's permission rules
  and the launchers they name into Claude Code's or Codex's
  configuration. In OpenClaw, when you ask, the agent adds one line
  pointing to the memory to its `AGENTS.md`.
- **Reaches** GitHub, through `gh` signed in as you, for a memory on
  GitHub and the download (with `curl` from the release's public address
  when `gh` cannot), and the git remote of a worker's checkout when a lead
  pushes the worker's commit; nothing else on the network. In Codex, the
  plugin passes `GH_TOKEN` and `GITHUB_TOKEN`, when set, to its MCP
  server, so `gh` there can read a memory on GitHub.
- **Reads** the agents' session lists (`claude agents --json`,
  `openclaw sessions`) when a lead checks which sessions are running, and
  in Claude Code, after a compaction or a resume, the session's
  transcript, which Claude Code names to the hook. `coord` reads
  `gh`'s token, with `gh auth token`, which reaches no network, only to
  tell accounts apart: the cache keeps the first 16 bytes of a salted
  SHA-256 of it beside the GitHub login read with it, never the token,
  and sends neither the token nor the hash anywhere.

## Mission and Task

[The shape of the memory](https://github.com/masatohoshino/bunker/blob/main/README.md#the-shape-of-the-memory) says what a Mission,
a Task and a Note are, and [Who reads and writes](https://github.com/masatohoshino/bunker/blob/main/README.md#who-reads-and-writes)
says who writes each. You never have to write these yourself:
say what you want done, and the agent writes it down. This is how they
are written, for you and for the agents; how agents work under them is
[`docs/OPERATE.md`](docs/OPERATE.md) §1, and why they look like this is
in [How bunker keeps the
record](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#why-missions-and-tasks-look-like-this).

### Mission

- The title starts with the short plain name the lead session's report
  uses, with no `Mission — ` prefix: `🎯 mission` shows the kind.
- The body holds what was agreed — Goal and Done when, plus Approach,
  Decisions in force, and Open questions as needed — under a first line
  `vN (YYYY-MM-DD)`. It has no status or progress section.
- Number the Done-when items (D1, D2, …) and open questions (Q1, …) so a Task
  can name what it serves.
- `v0.x` while shaping: the content may change a lot, and Tasks may help
  shape it. `v1` is the agreed Mission and starts execution. `v2` and later
  come only when the Mission itself changes.
- Say what `v1` authorizes to run, and how long the work is worth (an
  appetite or a review date).
- Done when is observable: shipped and in use, an effect measured, or merged
  upstream. Not planned is a normal end — for example when upstream
  maintainers decline — and the Result says why.
- When evaluating, count only what changes a decision, and count it from
  the record (`coord`, the lead digest), never from a running tally.
- Every body change bumps the version and adds one revision comment: what
  changed, why, rejected options (one line each), and its sources (Task
  numbers, discussion). Wording fixes that change no meaning keep the
  version and need no comment.
- An agent drafts; the version changes only when the human agrees.
- Discussion happens in sessions; only its conclusions land in the Mission.
- When what is to be achieved changes, open a new Mission instead, and close
  the old one as not planned with links both ways.
- To close: settle open Tasks (close them, or move them to another Mission),
  add a Result section as the final version (it needs neither the human's
  agreement nor a revision comment), then close as completed or not
  planned. Give each decision that outlives the Mission a line on the page,
  `BUNKER.md`, linking its note; for a new product, move its lasting
  intent to the product repository's README or vision.
- At close, add one comment of a few lines: the Mission's evaluation axes,
  and a cold-start check — whether a new session, from the body and the
  sub-issue list alone, can say what the Mission aimed for, where it ended,
  what is left to decide, and why it was decided so.
- After close, maintenance lives in the product repository's Issues. A new
  goal is a new Mission that links the previous Mission's Result.
- A procedure or tool born inside a Mission that deserves its own goal becomes
  a new Mission that mentions where it came from. Its Done when includes
  whether it helped the work it came from.

### Task

- Open a Task only when the work needs its own log and evidence, or runs in
  parallel. Smaller steps stay inside a session or a Task.
- A Task is a sub-issue of exactly one Mission; other relations are mentions.
- The title starts with the short plain name, with no `Task — ` prefix: the
  parent shows the kind.
- The body holds Purpose, Serves (the Mission's Done-when item or open
  question it serves), Done when, Constraints, and Result (filled at close),
  plus an "Action needed" checklist when only the human can do a step.
- A Task made from an external item starts its body with `Upstream: <url>`;
  `coord issue-new` names an open Task that has the same item.
- Write the body so an agent can start from it and the Mission alone: the
  constraints say what not to touch, shared resources, and authority.
- Constraints may hold one plain `Cell: <cell>` line, the key written as
  shown and with no formatting, to aim the Task at a cell
  ([Cells](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#cells)); a lead's digest lists it with that
  cell's free Tasks, and nothing is refused for it.
- Work inside a Task — pull requests, bugs, tests — lives in the target
  repository or its contribution tool's records; the Task links them and
  does not copy them.
- When a Task's Purpose changes, close it and open a new one, so each Task
  stays a log of how it ended.
- Revise the Mission only when a Task's result changes the Mission.
- When a Mission revision removes the item a Task serves, close the Task as
  not planned.

### Where rules live

A rule has one home, so an agent working on something else does not
take it up:

- A rule for work in one repository goes in that repository's own
  instruction file (`AGENTS.md`, `CLAUDE.md`), which every agent working
  there reads.
- A Mission's limits go in the Mission. A Task's Constraints come from its
  Mission and the target repository's instruction file, never from an
  agent's own memory of another repository.
- A line goes on the page, `BUNKER.md`, when both hold: (1) an agent
  that does not know it acts wrongly, or the human has to say it again;
  and (2) it outlives one Mission and agents in two or more places need
  it (a place is the cell, host or repository where an agent that needs
  the line works). A rule for work in one repository still goes in that
  repository's instruction file, even when it passes both tests. A page
  line sits under Settings, Map or Preferences, one line
  each with its date and a link to where it came from. Settings are the
  values bunker's skills and the lead read; a setting for one computer
  sits under that cell's heading. A line can narrow or shape what agents
  do, never widen it.
- A fact about one computer that only the agents on that computer need
  goes in that harness's memory or instruction file.
- The page's text is not copied into a harness's memory: a copy there is
  one line that points to the page. A line every session must see even
  without opening the page, such as the language of reports, may also
  stay in an instruction file; the human decides that line by line.
- The page's headings and its line that links the archive are structure,
  outside these tests.

For example:

| Line | Where it goes | Why |
| --- | --- | --- |
| Reports to the human are in Japanese | the page, Settings | without it, any lead or worker on any host answers in another language, and the human says it again |
| A permission mode for workers other than the host's own default | the page, Settings | the lead passes it at every launch, in every Mission and cell |
| A model or effort for workers, reviews or audits other than the host's own default | the page, Settings | the lead passes it at every launch of that role; without it, they run on the model and effort the host starts new sessions with |
| A test device two cells share, and what keeps two users apart | the page, Map | workers in both cells need it; one that does not know breaks the other's run |
| How to run one repository's tests | that repository's instruction file | only agents working in that repository need it, and they read that file |
| Nothing is published before the review, in one Mission | the Mission | it ends with the Mission |
| The folder a tool is installed in on one computer | that harness's memory or instruction file | only the agents on that computer need it |
| Which session fixed a bug yesterday | a note on its Task | no agent acts wrongly without it: it is what happened |

### Labels

| Label | Color | Description |
|---|---|---|
| `🎯 mission` | `8250df` | A Mission: the agreed goal; its Tasks are sub-issues |
| `🙋 needs decision` | `d73a4a` | Your call — reply to decide; works from any device |
| `✋ needs action` | `e16f24` | Only you can do this — the comment heading says where |
| `⏳ waiting` | `fbca04` | Waiting on someone outside — the comment heading says what and until when |

Setting up Bunker memory creates these four labels. Made by hand, each takes
exactly this name, emoji and space included: the human's-turn search below
matches the exact names, so a near miss leaves the queue empty without a
word.

- `🎯 mission` is set when the Mission is opened and stays
  (`gh api repos/OWNER/bunker-memory/issues/<n>/labels -f 'labels[]=🎯 mission'`).
  A Task needs no label: it is the Issue with a parent.
- The other three are **states**. An open Issue carries at most one. While
  a Mission has an open Task, the Task carries it, except a question
  about no one Task (a revision of the Mission asked from a chat app, a
  delegation); a Mission with no open Task carries its own. When two
  states apply, 🙋 wins over ✋, and ✋ over ⏳.
- No state means nothing is asked of the human: the agent has the turn, or
  the Task waits for a session. A Mission with no state and every Task closed
  is ready to close.
- 🙋 or ✋: if a reply is enough, 🙋; if the human must do it themselves, ✋.
  When a decision leads to an action, the label changes to ✋. Where and
  on which machine goes in the note's heading, never in the label
  (`✋ On the Mac mini: sign in to Xcode`). A 🙋 note ends with an example
  reply.
- A state is set or cleared only with its note, in one step
  (`coord state`, OPERATE §1), so the label's timeline in GitHub says when
  and the note says why.
- The human's turn is one Issues search, oldest first:
  `is:open label:"🙋 needs decision","✋ needs action" sort:updated-asc`.

Owners, and which computer does a Task: [Owners](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#owners)
and [Cells](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#cells).
