<p align="center"><img src="assets/readme/banner.webp" width="560" alt="bunker: One shared memory for your agents."></p>

<p align="center">
  <b>English</b> | <a href="README.ja.md">日本語</a>
</p>

bunker gives your AI agents one shared memory, and the work goes on from it.

<p align="center">
  <img src="assets/readme/demo.webp" width="880" alt="On a laptop, you talk through your app's launch plan with Claude; Claude shows a plan card with Build and Test ticked and the third step still a question mark, and when you ask it to remember the plan so far, the card folds into a tab that slips into the bunker notebook, which sits on a cloud labeled GitHub beside the computer. The next day, on a desktop computer, you ask a fresh Codex to get back to the launch plan; the tab comes out of the notebook as the same card, Codex says one step is left to decide, and the question mark becomes Launch.">
</p>

It keeps the plan, the work, the result and what you decided in a shared
memory. Work starts from the memory, and the memory grows through the
work. This is the **Memory-Driven Workflow** (MDW).

You ask your agents for work as you always do, and they look after the
memory. When you switch agents or sessions, the work goes on and you
need not explain the past again.

The memory can live in a local SQLite file, and with GitHub Issues it is
shared across computers and phones.

<p align="center">
  <img src="assets/readme/before-after.webp" width="880" alt="Before and after. Before: a person carries a backpack of context and explains the past again to ChatGPT on the phone, then to Claude Code and Codex on the computer, and every agent looks puzzled. After: bunker's cat carries the agents' shared memory from the phone to the computer, the agents hold out the past before the person speaks, and the person says only the new thing, anytime and anywhere.">
</p>

## Quick start

### 1. Install

bunker is three Agent Skills and a small helper, `coord`, packaged as one
plugin in a standard format, Agent Plugins, so an agent that takes that
format can load it.

#### Choose your environment

<img src="assets/readme/step-plugin.webp" width="220" align="right" alt="Plugin: bunker's cat pushes a small blue cartridge into a slot in the back of a seated robot, which sits calmly; the robot is your agent, and only something small is added to it.">

Open your agent's guide; for another computer, a phone or ChatGPT, see
[Use it from another computer or a phone](#use-it-from-another-computer-or-a-phone).

- [Claude Code (desktop app)](docs/setup/claude-code-desktop.md)
- [Claude Code (terminal)](docs/setup/claude-code-terminal.md)
- [Codex (desktop app)](docs/setup/codex-desktop.md)
- [Codex (terminal)](docs/setup/codex-terminal.md)
- [OpenClaw](docs/setup/openclaw.md)
- [Hermes Agent](docs/setup/hermes.md)

Each guide's last line brings you back to [2. Use](#2-use).

### 2. Use

1. Start a lead session. The lead is the session that runs the MDW with
   you ([Who reads and writes](#who-reads-and-writes)), and the `bunker`
   skill makes this session a lead. Type:

   ```text
   /bunker
   ```

   In the Codex CLI, type `$bunker:bunker` instead; in the Codex desktop
   app, type `$bunker` and choose **Lead session** in the list. Without a
   lead, the `bunker-memory` skill still reads and writes the memory
   ([How it works](#how-it-works)).

2. Tell it what you want done, as you would tell any agent. It shows you
   the work as a Mission and Tasks
   ([The shape of the memory](#the-shape-of-the-memory)); once you say
   yes, agents start on the Tasks they can start. Your agent app may ask
   you to approve an action.

3. Later, in any session of an app or computer where bunker is installed
   ([Use it from another computer or a phone](#use-it-from-another-computer-or-a-phone)),
   ask about the work. The agent finds it in the memory; in its reply, 🐾
   marks what it read from the memory or wrote to it
   ([Who reads and writes](#who-reads-and-writes)).

Hermes Agent and chat apps run no lead: there, ask about earlier work or
tell the agent what to remember.

#### What it remembers

- **Decisions and things you ask it to keep**, from any folder on this
  computer.
- **What the lead made that outlasts the conversation:** a repository, a
  scheduled job, a draft. The lead tells you in one line where it wrote it. Tell
  it when a topic should stay out of the memory.
- **Long-term work:** Missions, Tasks and Notes ([the shape of the
  memory](#the-shape-of-the-memory)).
- **What waits on you:** a question to decide, or a step only you can do.
- **Files:** a screenshot, a figure, a PDF or a recording, inside the
  Note or Task that talks about it, with what it shows in words.

The memory is the record of your work: decisions, Missions and Tasks,
what waits on you and the results, shared by every agent and app you
use. Facts about you and how you want an agent to behave stay in that
agent's own memory.

In Claude Code, every session starts with one fixed line that says so
([the hook](#how-it-works)), and a decision or a fact about the work
that you state in conversation is kept in the memory, as is what you
ask it to keep. In Codex, on a computer that has Bunker memory, every
session gets one line that says to search the memory before it plans or
changes anything, once the server has started ([the MCP
server](#how-it-works)). In other agents, a session reads the memory
when you refer to earlier work or ask what waits on you.

## The shape of the memory

In the Memory-Driven Workflow (MDW), work goes from plan to doing to
result, and bunker remembers each as a Mission, a Task and a Note. Every agent and session reads and
writes the same memory, so the work can be handed on to any of them.

| Term | MDW stage | Meaning | Example |
|---|---|---|---|
| Mission | Plan | The outcome you want and the condition that ends it, decided by you and the lead in conversation | Every page opens in 2 seconds |
| Task | Do | One concrete piece of work toward the Mission, which one agent can start and finish | Cache the product list |
| Note | Result and decisions | The progress and result of a Task: what was done, found and decided | "Cached it: 6 s → 1.4 s" |

<p align="center">
  <img src="assets/readme/shape.webp" width="880" alt="The shape of the memory on GitHub, in two cards, with bunker's cat looking over the top edge of the left one. Left, tagged Mission and Issue: the Issue Every page opens in 2 seconds, #12, with its Done when and three sub-issues, Find the slow pages, Cache the product list and Shrink the images; Cache the product list is highlighted. A dotted arrow leads from that row to the right card, tagged Task and Sub-issue: the Issue Cache the product list, #14, whose comments are tagged Note and Comment: Product list takes 6 s and Cached it: 6 s to 1.4 s, from Codex on Tuesday, and Idea on the train: load reviews later, from ChatGPT on Wednesday.">
</p>

One agent works on each Task, and Notes record its progress. Later, the
agent you ask reads the Task and its last Note and resumes where the work
stopped.

## Who reads and writes

The lead session plans the work with you, hands each Task to a worker
session, and reads what comes back.

| | lead | worker |
|---|---|---|
| Mission | Writes it, reads it, and updates it with your agreement | — |
| Task | Writes it, and its Result (what came of it) when it closes it | Reads it and does the work |
| Note | Reads it, and writes your decisions | Writes it |

<p align="center">
  <img src="assets/readme/roles.webp" width="880" alt="Who reads and writes. You, drawn as a boy, and the lead, a mint robot, talk. The memory sits in the middle, with bunker's cat looking over its top edge, and holds three cards: Mission, Every page opens in 2 seconds; Task, Cache the product list; Note, Cached it: 6 s to 1.4 s. The lead reads and updates the Mission, writes the Task, and reads the Note and writes your decisions there. On the other side, one worker per Task, an orange robot, reads the Task and writes the Note. The arrows between the lead and the Mission and between the lead and the Note point both ways. The other arrows follow the content: from the lead to the Task, from the Task to the worker, and from the worker to the Note, which the lead reads, closing the loop. No arrow joins the lead and the worker.">
</p>

In the pictures, a robot stands for a session, the Mission, Task and
Note cards for the memory, and bunker's cat for bunker, which keeps it.

With a lead session, you talk only with the lead. It runs the whole
conversation, and your decisions and the steps asked of you pass through
it (that Task gets the label `🙋 needs decision` or `✋ needs action`).

The lead and its worker sessions hand work over through the memory: the
request in a Task, the results and progress in Notes.

The paw of bunker's cat, 🐾, ends what the agent read from the memory or
wrote to it; on a heading or the line before a list, it covers all under
it. Text no 🐾 covers is the agent's own: a guess, a proposal or a report
of what it did.

## When they run

<p align="center">
  <img src="assets/readme/lifetimes.webp" width="880" alt="When they run, over Monday to Wednesday, in three rows. On top, the lead, a mint robot, stays: one long bar, with you beside it, that talks with you the whole time. In the middle, the memory keeps it, with bunker's cat at the row's start: the Mission, Every page opens in 2 seconds, going from v1 to v2, holds three Tasks, each with its Note: Find the slow pages, slowest: product list; Cache the product list, 6 s to 1.4 s; Shrink the images, halfway. At the bottom, a worker, an orange robot, comes for one Task and leaves: one short bar on Monday, Tuesday and Wednesday, under its Task. The lead reads and updates the Mission, writes each Task, and reads each Note and writes your decisions there; each worker reads its Task and writes its Note.">
</p>

The lead session works with you all along. When the conversation grows
long, the session is compacted, but the work is in the memory, so the
lead reads it again and carries on. A worker session starts with its Task
and ends with it. So conversations stay short and use fewer tokens.

Changing an agreed Mission needs your approval: when you ask for a
change, or agree to an agent's proposal, its text changes and its version
goes up. Day-to-day progress is in the Notes and each Task's Result
([Mission and Task](plugins/bunker/README.md#mission-and-task)).

## Use it from another computer or a phone

<p align="center">
  <img src="assets/readme/where.webp" width="880" alt="Where the memory lives, in two panels. Left, headed Local memory, SQLite: one laptop with Claude Code and Codex in its two windows, and bunker's cat handing each of them a card from one shelf labeled SQLite. Right, headed Cloud memory, GitHub Issues: the cat runs with cards from ChatGPT on a phone, past an archive building labeled GitHub, to the same laptop, which still has its SQLite shelf; the phone has no shelf.">
</p>

**Local memory is SQLite.** bunker keeps it in one folder on this
computer: a SQLite file, with the page `BUNKER.md` and stored files
beside it. Claude Code and Codex on this computer use the same folder.

**Cloud memory is GitHub Issues.** A private repository on GitHub lets
another computer or your phone use the same memory. To use it, ask your
agent to move your local memory to that repository. A SQLite cache stays
on this computer: it makes reads quick and holds a write while GitHub is
out of reach. The memory becomes GitHub Issues, so you can read it in a
browser or the GitHub app.

### GitHub: the memory in the cloud

<img src="assets/readme/step-github.webp" width="220" align="right" alt="GitHub: on a cloud, bunker's cat sets a blue roof onto a small brick archive whose shelves already hold blue and yellow cards; the same memory now has a home online.">

These three are yours to do, each once; the agent tells you if one is
missing:

1. Make a GitHub account, unless you have one: https://github.com/signup
2. Install GitHub CLI: https://cli.github.com (where Homebrew is
   installed, the agent runs `brew install gh` itself)
3. In a terminal, run `gh auth login` and accept its defaults.

Then, on the computer that has the memory, type:

```text
Move Bunker memory to GitHub
```

**You should see:** the agent names the backup it kept here and says that every
agent on this computer now uses the repository. Your private
`bunker-memory` repository on GitHub now holds the memory.

**On GitHub from the first day:** type `Set up Bunker memory on GitHub`
in your guide's setup step instead. OpenClaw creates none on GitHub: set
it up there from Claude Code or Codex first.

### Another computer or OS account

Follow [Several machines and accounts](docs/setup/several-machines.md).

### Apps that use instructions instead of the plugin

<img src="assets/readme/step-instructions.webp" width="220" align="right" alt="Instructions: bunker's cat slides one cream card into the blank screen of a phone; the phone gets a card of instructions, not a plugin.">

- [ChatGPT](docs/setup/chatgpt.md)
- [ChatGPT on a phone, with no computer](docs/setup/phone.md)
- [Muse](docs/setup/muse.md)

<br clear="right">

## How it works

<p align="center">
  <img src="assets/readme/structure.webp" width="880" alt="How bunker is built. A frame labeled bunker, with bunker's cat looking over its top edge, holds two boxes. Left, Plugin: three skills, bunker-memory (read and write the memory, when you mention earlier work), bunker (the lead's skill: run a lead and its workers, when you start a lead) and bunker-maintenance (set up, check and repair, when you ask, and after an update); one hook (in Claude Code, at the start of every session, say what the memory is; after a compaction or a resume, tell the lead what waits); one MCP server, search only; no commands or subagents; and one helper, coord, the only part that touches the memory, a command written in Go, one binary, starts fast. Right, Memory: Local, a SQLite file; or Cloud, GitHub Issues in your private repository plus a SQLite cache on this computer, which answers when nothing is new: fast, few GitHub calls. Outside the frame, your agents, a mint robot and an orange robot side by side, read the skills and run coord; coord reads and writes the memory.">
</p>

bunker is a plugin and a memory. Where the memory lives is in [Use it
from another computer or a phone](#use-it-from-another-computer-or-a-phone).
The plugin holds:

- **`bunker-memory`**: the skill that reads and writes the memory, read
  when you refer to earlier work, ask it to keep something or state a
  decision, and when a worker session starts its Task.
- **`bunker`**: the lead's skill, which runs a lead session and its
  workers, read when you start the lead. A session that started this
  skill is a lead.
- **`bunker-maintenance`**: the skill that sets up, checks and repairs the
  memory, read when you ask and after you update bunker.
- **The hook**: in Claude Code, it starts every session with one fixed
  line on what the memory is, when this computer has one; after a
  compaction or a resume, it tells a lead what waits on you instead.
  bunker does not rely on a hook in Codex: there and in other agents, the
  skills are read when they apply, and the lead runs the check itself.
- **The MCP server**: in Codex, `coord mcp` starts with each session. It
  gives the session one line on when to look in the memory, and one
  tool, `find`, which searches the memory and sends nothing. `coord
  doctor` says whether the Codex CLI on this computer renders the line.
- **`coord`**: the only part that reads and writes the memory, one binary
  written in Go. The first time it runs, it downloads its program from
  this repository's release and checks the release's checksums.

bunker needs no sign-up or server, sends no telemetry and calls no model
of its own. On your computer it fetches, writes, reaches, reads and runs only this:

- **Fetches** `coord`'s program, once per version, from this repository's
  GitHub release, checked against the release's checksums and the ones
  the plugin carries, and keeps it in `bin/` of bunker's data folder
  (`~/.local/share/bunker` on Linux, `~/Library/Application
  Support/bunker` on macOS, `%LOCALAPPDATA%\bunker` on Windows). When it
  fetches a new version, it removes a version no agent there ran for 14
  days. In Codex, when the MCP server starts before this version's
  program is there, it starts the download in a process of its own,
  which outlives the session and is stopped if it has not finished in 5
  minutes; on Windows the server downloads it first.
- **Writes** the memory in that folder: the memory itself, or a cache of
  the one on GitHub. On your yes, setup writes bunker's permission rules
  and the launchers they name: in Claude Code, the `bunker` folder in its
  configuration folder and a rule for each launcher in your user
  settings; in Codex, `rules/bunker.rules` and the `bunker` folder in
  Codex's home.
- **Reaches** GitHub, through `gh` signed in as you, for a memory on
  GitHub and the download (with `curl` from the release's public address
  when `gh` cannot), and the git remote of a worker's checkout when a
  lead pushes the worker's commit; nothing else on the network. In
  Codex, the plugin passes `GH_TOKEN` and `GITHUB_TOKEN`, when set, to
  its MCP server, so `gh` there can read a memory on GitHub.
- **Reads** the session lists of the agents on this computer (`claude
  agents --json`, `openclaw sessions`) when a lead checks which sessions
  are running. In Claude Code, after a compaction or a resume, the hook
  reads the session's transcript, the file Claude Code names to it, to
  tell whether the session is a lead. `coord` reads `gh`'s token, with
  `gh auth token`, which reaches no network, only to tell accounts apart:
  the cache keeps the first 16 bytes of a salted SHA-256 of it beside the
  GitHub login read with it, never the token, and sends neither the token
  nor the hash anywhere.
- **Runs** `codex debug prompt-input` when `coord doctor` checks whether
  Codex shows the memory's start line. It calls no model, but Codex starts
  every MCP server you set up in it. A lead runs `git` through
  `lead-commit` to commit a worker's change: it commits only the files the
  lead names, and pushes only when the lead asks.

ChatGPT uses no plugin: it reads and writes the memory through its GitHub
connection, so it can do less.

| | Read | Write Notes | Update a Mission | Be the lead |
|---|:-:|:-:|---|:-:|
| Claude Code, Codex, OpenClaw | ✅ | ✅ | ✅ when you agree | ✅ |
| Hermes Agent | ✅ | ✅ | ❌ ¹ | ❌ ² |
| ChatGPT | ✅ | ✅ ³ | ✅ ⁴ | ❌ |

1. A lead drafts and versions a Mission.
2. Hermes uses bunker's skills without the plugin, and the lead has no
   steps for Hermes.
3. States, decisions and new Issues too.
4. A draft freely, `v1` and later when you agree. While a Task is open, it
   leaves a Note asking for the change.

Claude Code, Codex, OpenClaw and Hermes work on Tasks.

## Update

Update the plugin the way your agent updates plugins.

- **Claude desktop app**: press **Update** on the plugin's page. When it
  keeps showing an old version, choose **Check for updates** in the
  marketplace's **⋮** menu first ([Claude Code issue
  93825](https://github.com/anthropics/claude-code/issues/93825)).
- **Claude Code in a terminal**: run `claude plugin marketplace update
  bunker`, then `claude plugin update bunker@bunker`, and start Claude
  Code again. [The official steps](https://code.claude.com/docs/en/discover-plugins#keep-plugins-updated)
  (Keep plugins updated) turn auto-update on.
- **Codex**: the desktop app updates when you start it again. In a
  terminal, run `codex plugin marketplace upgrade bunker` and start Codex
  again ([the official steps](https://developers.openai.com/codex/plugins/build)).
- **OpenClaw**: on the Gateway's computer, run `openclaw plugins update
  bunker --accept-capabilities`, then `openclaw gateway restart` ([the
  official steps](https://docs.openclaw.ai/cli/plugins/uninstall-and-update#update)).
  The flag consents to the new version's skills, so read its
  [CHANGELOG](plugins/bunker/CHANGELOG.md) first.
- **Hermes Agent**: ask Hermes to run `git pull` in `~/bunker`, then check
  Bunker memory. Once, to 0.41.0, send Hermes this instead:

  ```text
  Delete ~/bunker, clone https://github.com/masatohoshino/bunker into ~/bunker again, replace ~/bunker/skills with ~/bunker/plugins/bunker/skills in skills.external_dirs in ~/.hermes/config.yaml, keeping the other folders listed there, then check Bunker memory.
  ```
- **ChatGPT and Muse**: when the CHANGELOG says to paste `connector.md`
  or send `muse.md` again, follow [Chat apps](docs/REFERENCE.md#chat-apps).

Update bunker in every agent on a computer together: once a version that
raised the cache version, such as 0.40.0, has run there, an older one
stops with `written by a newer coord; update bunker` until it is updated.
Nothing is lost.

After an update, ask your agent to check Bunker memory. It tells you what
changed.

## Remove

Remove the plugin the way your agent removes plugins.

- **Claude Code**: ask your agent to remove bunker's permission rules,
  then run `claude plugin uninstall bunker@bunker`, adding `--scope
  project` or `--scope local` when you installed it for a project.
- **Codex**: run `codex plugin remove bunker@bunker`, then delete
  `rules/bunker.rules` and the `bunker` folder, with the launchers in
  it, in Codex's home (`$CODEX_HOME`, by default `~/.codex`).
- **OpenClaw**: run `openclaw plugins uninstall bunker`.
- **Hermes Agent**: ask Hermes to remove `~/bunker/plugins/bunker/skills` from
  `skills.external_dirs` in `~/.hermes/config.yaml`, keeping the other
  folders, then delete `~/bunker`.

The memory stays where it is: a file in bunker's data folder, or a
repository on GitHub. [Retire](docs/REFERENCE.md#retire) has the details.

## Mixed lead or Split lead

A desk is a one-word name for the Missions of one concern. Each of those
Missions carries the desk's label, such as `desk: coding`, and its Tasks
are on that desk too.

<p align="center">
  <img src="assets/readme/desk.webp" width="880" alt="Desk: one name for the Missions of one concern. Two desks stand side by side, each with a nameplate shaped like a label, desk: coding in blue and desk: blog in yellow. Two Mission cards stand on the desk: coding desk, Every page opens in 2 seconds and Add pay-at-store checkout, and one on the desk: blog desk, Publish one post a week. Each card carries a label in its desk's color and lists two Tasks under it. bunker's cat looks over the top edge of the first card. Below: a Mission carries its desk's label, and its Tasks are on that desk too.">
</p>

A Mixed lead suits you when you use one lead session as a butler you
leave all the work to; a Split lead, when you split the desks among
several lead sessions.

<p align="center">
  <img src="assets/readme/several-leads.webp" width="880" alt="Mixed lead and Split lead, side by side. Mixed lead, one lead for everything: you, drawn as a boy, are at a loss with a hand on your head, and the one lead, a mint robot, is flustered, both arms up and sweating, beside one talk box in which blue and yellow bubbles alternate; as Missions grow, they cross in one talk. Split lead, a lead for each desk: you, sure and smiling, point to a lead as when telling it what to do, and talk with two leads, an arrow to each, the same mint robot with a blue or a yellow accent, each behind its own desk with a nameplate shaped like a label, desk: coding in blue and desk: blog in yellow, and each presenting its own talk box in one color; each desk keeps its Missions together. Below both, bunker's cat, winking, holds up a stick beside a bubble marked Tip: Mixed lead, good while your Missions are few and related; Split lead, good once unrelated Missions pile up: sort them into desks.">
</p>

For many small, short chores, one lead is enough. When you run long,
complex pieces of work with little to do with each other side by side,
your own attention gives out first. In that case, split the lead into
several sessions, one for each.

### Start a Split lead

Open a window for each lead session. Start the first lead with
`/bunker`, which takes the work on no desk and on each desk no lead
holds or has left, and each of the others with the desks it takes:

```text
/bunker coding
```

A new desk starts the same way: give a name no desk has, and the lead
asks whether to start it; its first Mission opens there. For work with
no desk yet, give a Mission's number or a few words about
it, and the lead proposes a name. Words can also leave desks out, as in
"everything but blog". Each lead shows you only its own work and keeps
it until you say otherwise; after `/clear`, type the same line again.
Start a lead for a desk another lead holds, and the desk moves to the
new lead; the old one tells you in one line. A lead shows a table of
the desks when it starts: each desk's lead, whether work is in progress
and its last change. You talk to each lead as you would to a single
one.

### What keeps them apart

A lead session claims the Tasks its worker sessions are working on. Ask
another session to carry on such a Task, and it tells you which lead
holds it and asks you: say yes, and it takes the Task over; say no, and
it leaves it to the lead. A lead that does not take the Task's desk
tells you which lead does and leaves the Task to it. If a lead's
computer is off, start a lead for its desks on another computer, and
tell it to take the work over.

## Mission and Task

How Missions and Tasks are written (versions, the Done-when numbering,
closing, labels) is in the plugin's README:
[Mission and Task](plugins/bunker/README.md#mission-and-task). The agents
read it there with `coord guide mission`.

## Glossary

Words the README and the guides use before they explain them, one line
each.

- **bunker's rules** (Codex): the Codex rules bunker writes at setup; you
  approve them once, and Codex then runs `coord` and `lead-digest`
  without asking.
- **bunker's rules** (Claude Code): the permission rules bunker offers
  at setup; on your yes, Claude Code runs bunker's commands in every
  turn without asking, for reads and text writes
  ([what they cover](docs/REFERENCE.md#claude-code), and how to remove
  them).
- **`BUNKER.md`**, the page: the one page in Bunker memory, at its root,
  for what outlives a Mission: the settings, the map and the preferences
  every agent reads. The folders beside it (`decisions/`, `lessons/`,
  `cells/`, `archive/`) keep the entries it links.
- **cell**: one place where agents work, with its own sign-ins and files:
  a computer, an OS account on it, or a container. For an agent on a
  computer, it goes by that computer's name unless you give it another
  ([Cells](docs/REFERENCE.md#cells)).
- **`coord`**: bunker's helper, the plugin's only part that reads and
  writes the memory. Agents run its commands, such as `coord issue-new`, which opens
  a Mission or a Task ([How it works](#how-it-works)).
- **Gateway** (OpenClaw): the OpenClaw program that runs its agents on one
  computer.
- **harness**: the agent app that runs a model with its tools, such as
  Claude Code, Codex or OpenClaw.
- **lead**: the session that plans the work with you, writes down what you
  decide and starts a worker for each Task ([Who reads and
  writes](#who-reads-and-writes)).
- **the lead's report**: what the lead sends you: what is done, what waits
  on you and what it proposes, one row each.
- **`lead-digest`**: the lead's one-screen status of every Mission and
  Task, which it reads before it reports to you.
- **Mission, Task, Note**: the outcome you want, one piece of work toward
  it, and what a session did and found ([The shape of the
  memory](#the-shape-of-the-memory)).
- **Muse**: Meta's assistant app; it reaches Bunker memory
  through GitHub ([guide](docs/setup/muse.md)).
- **Run**: one piece of work handed to a worker by a request comment on a
  Task and answered by a result comment ([a
  Run](docs/REFERENCE.md#handing-work-off-a-run)).
- **state**: the one label that says whose turn an open Mission or Task
  is: `🙋 needs decision`, `✋ needs action` or `⏳ waiting`; with none,
  nothing is asked of you ([Labels](plugins/bunker/README.md#labels)).
- **version** (`v0.1`, `v1`, `v2`): which text of a Mission this is.
  `v0.x` is a draft, `v1` the text you agreed to, and `v2` and later a
  change you agreed to.
- **worker**: a session that does one Task, writes its Notes, and ends.

## Development

```sh
go vet ./... && go test ./...                     # the Go coord's own checks, its cache store among them
bash tests/run-tests.sh                           # coord, offline, against a stub gh (builds it first)
bash tests/launcher-tests.sh                      # coord's launcher, offline, against a stub release
bash tests/lead-digest-tests.sh                   # lead-digest, offline, stub gh and claude
bash tests/lead-commit-tests.sh                   # lead-commit, offline, real git on throwaway repositories
bash tests/docs-tests.sh                          # README Install and the setup guides' headings
cd plugins/bunker && shellcheck skills/bunker-memory/scripts/coord skills/bunker/scripts/lead-digest \
  skills/bunker/scripts/lead-resume skills/bunker/scripts/lead-commit skills/bunker/scripts/lead-coord \
  hooks/session-start codex/setup codex/launcher claude/setup claude/launcher && cd ../..
shellcheck tools/build-coord tools/snapshot tools/release-gate tests/run-tests.sh tests/launcher-tests.sh \
  tests/lead-digest-tests.sh tests/lead-commit-tests.sh tests/docs-tests.sh tests/windows-smoke.sh \
  tests/stub/gh tests/stub/sleep tests/stub/codex
claude plugin validate . && claude plugin validate plugins/bunker
```

The plugin is `plugins/bunker/`; the rest of the repository is its source,
tests and docs. `GO` names the go command when it is not on `PATH`. To
release version X, whose number the launcher's `VERSION` and the
manifests already carry:

1. Run `tools/build-coord`. It cross-compiles `coord` for Linux, macOS and
   Windows on amd64 and arm64 into `dist/`, with `CGO_ENABLED=0`, writes
   `dist/SHA256SUMS`, copies `LICENSE` and `THIRD_PARTY_NOTICES` beside
   them, and writes the same sums into the plugin as `coord.sha256`,
   with the Go it used. Commit that file, and attach these very binaries
   in step 3: one built again with another Go has other bytes.
2. Build the public tree on top of the public repository's main, and check
   it: `tools/snapshot ../bunker-public HEAD
   https://github.com/masatohoshino/bunker`, which refuses a tree whose
   `coord.sha256` is not `dist/SHA256SUMS`, then `tools/release-gate`.
3. Publish the release first: tag the new commit `vX`, push the tag
   alone, and create the release `vX` on it with every file in `dist/`
   attached:
   `git -C ../bunker-public tag vX && git -C ../bunker-public push origin vX`, then
   `gh release create vX dist/* --repo masatohoshino/bunker --title vX --verify-tag`.
4. Push `../bunker-public` to main of masatohoshino/bunker last:
   `git -C ../bunker-public push origin main`. An installed launcher of
   version X downloads its binary from the release `vX`, and an agent that
   reads the marketplace again when a session starts takes version X as
   soon as main moves.

See [AGENTS.md](AGENTS.md) for maintenance rules and [VISION.md](VISION.md) for
scope.

## More

- [docs/setup/](docs/setup/): one guide per agent, one for a phone alone, and one for several machines and accounts
- [How bunker keeps the record](docs/REFERENCE.md): the record on this machine and on GitHub, the helper `coord`, files, Runs, the lead session, several leads, models per role, and the design behind Missions and Tasks
- [VISION.md](VISION.md): who bunker is for and what it promises
- [docs/OPERATE.md](plugins/bunker/docs/OPERATE.md): the operating contract for agents
- [docs/SYNC.md](docs/SYNC.md): the record as events, the form `coord export` prints
- [SECURITY.md](SECURITY.md): credentials, trust boundary and known gaps
- [CONTRIBUTING.md](CONTRIBUTING.md): Issues, pull requests and what is supported
- [CHANGELOG.md](plugins/bunker/CHANGELOG.md): changes by version

## License

bunker's code, documents, pictures and film are under the MIT License,
see [LICENSE](LICENSE), as far as the author holds rights in them; some
pictures are generated images. The screenshots of other products in the
setup guides, and the names and marks of Claude, Codex, ChatGPT, GitHub
and the other products named, belong to their owners and are outside
this license. bunker is independent of them and not endorsed by them.
The `coord` binaries include other software; its licenses are in
[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
