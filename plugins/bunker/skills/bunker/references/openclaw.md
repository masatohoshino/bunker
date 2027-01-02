# A lead in OpenClaw

How a lead running in OpenClaw launches, watches, messages and stops its
workers, runs an audit, and hands over (SKILL.md, the core's paragraph on
`references/`). Read it first there, and again after each compaction. Its steps
replace the Claude Code steps of `coord guide launch`,
`coord guide workers` and `coord guide handover`, except for
Claude Code workers (below); what those files
say that names no host (v1 only, one Task per session, the claim,
the model table, the record right after launch, how many at once, when to
reach the human) applies here as written. OpenClaw's own docs are in its
repository under `docs/`; each step names the page it relies on.

The page's Settings name the agent that runs workers (an agent
`subagents.allowAgents` lets you spawn, whose skills include bunker-memory;
`coder`, say) and, for each checkout a Task works in, the id of its
registered OpenClaw project. Where it names Claude Code as the cell's
worker host instead, follow "Claude Code workers" below.

OpenClaw gives the commands you run no session id, so where `coord guide claim`
says `--lead self`, pass your own session key whole (`--lead
agent:main:main`, say): `coord` makes your id `<actor>/<key>`. The key
stays through a reset, so the Tasks you claimed stay yours. `coord`
never takes over a Task from an OpenClaw holder by itself: it cannot
see whether that session is live, so another session's write there is
refused for the human to decide.

## Launch

One Task, one hidden native child, one managed worktree. Call
`sessions_spawn` (`docs/tools/subagents/tool-reference.md`) with:

| Parameter | Value |
|---|---|
| `agentId` | the worker agent the page's Settings name |
| `projectId` | the registered project of the Task's checkout; never with `cwd` |
| `worktree` | `true` |
| `worktreeName` | `<task>-<slug>`, lowercase (OpenClaw adds the `openclaw/` branch prefix) |
| `label` | `#<task>-<slug>`, so the digest maps the session to its Task |
| `task` | the launch prompt (below) |
| `model`, `thinking` | only from the model table's row for the role |

Leave out `visible` (a worker is an ordinary hidden child: an isolated
worktree or a pull request does not call for a sidebar session), `runtime`
(the native `subagent` runtime is the one with managed worktrees) and
`cleanup` (`keep`, the default, keeps the worktree for your review, though
idle and archive cleanup can still remove it: the worker keeps its work on
a pushed branch).
`worktreeBaseRef` is needed only when the Task names another base than
origin's default branch.

The `projectId` and `worktree: true` pair is what binds the child's file
tools to its managed worktree: a repository path in `task`, or an `exec`
working directory, does not (tool-reference.md, `cwd`). A child cannot
rebind itself: if its edits fail with a root escape, cancel it and spawn
again with the project. Work the child runs in the worktree (a test, say)
runs there because its file tools and commands start there.

The launch prompt is launch.md's, which names the page's Preferences for
the worker and how to read them (`coord show BUNKER.md`), with three
changes: the sentence on Claude Code is left out; `<proof>` is
`<worktree>/.proof` even when the page names a proof drop, since there
is no `--add-dir`; and the sentence on the auto mode classifier becomes "If a
tool is refused or needs an approval, do not retry it: set the Task to
needs-action with a note naming it (coord state), and stop." Give the
helper by its absolute path, as launch.md says.

The call returns `{status: "accepted", runId, childSessionKey}` before the
checkout is ready; the child's first turn waits for it. Right after, record
the session as launch.md says, with the whole session key as its id, as
OpenClaw returns it (`agent:<agentId>:subagent:<uuid>`), never shortened:
`coord note <task> --key "Session <childSessionKey>"` with body
`Session: <childSessionKey> (<runId>)`. Tools that match a Task to its
session compare the key whole. Your own work on a Task, with no worker,
is headed the same way with your own session key (`Session
agent:main:main`, say), not `Session lead-<id>`.

## Watch

Nothing to subscribe to: a child's completion is announced to you, the
session that spawned it, with its status (`ok`, `error`, `timeout` or
`unknown`) and its last reply (`docs/tools/subagents/announce.md`). While
children run, each turn carries an `Active Subagents` block with their
labels, run ids and statuses. When this turn needs a result, end it with
`sessions_yield`; `subagents` with `action: "list"` shows status, and
`action: "wait"` with the run ids waits up to 60 seconds. Do not poll with
`subagents`, `sessions_list`, `sleep` or the labels
(tool-reference.md, `sessions_yield`).

On each announce, read the Task's state note (SKILL.md, Start step 2), not
the announce text: the record is the Task. Then follow workers.md's "Reach
the human". A hidden child has no `ask_user` (`docs/tools/ask-user.md`):
what it cannot do within its tools it leaves on the Task as needs-action,
and you bring it to the human.

In the digest, an OpenClaw session shows how its last run ended (`last
run done`, say), or `no run ended` while its first or a new run goes on,
and also after a crash, which records no status: it does not prove a run
goes on, so read the Task's latest note.

## Message, continue, stop

- Put a decision on the Task first, then `sessions_send` to the child's
  session key: `mode: "followup"` starts another turn of a child that
  finished; `mode: "steer"` adds guidance to a run still going and is
  refused for an idle one (tool-reference.md, `subagents`). A queued
  `notify` neither wakes it nor survives a Gateway restart.
- To stop a run, `subagents` with `action: "cancel"` and its run id; it
  stops that child and its own children.
- The worker commits in its worktree, on the branch OpenClaw made for it,
  as the Task says.
- A question that is the human's to decide: in your own session, ask it
  with `ask_user` where the chat surface supports it, and in plain text
  elsewhere; never for a confirmation. Its background goes in the
  question itself (`coord guide report-format`), also where the tool says
  to send that before the call: a chat can remove that message.
  `no_answer` is no decision. Record the answer on the Task with
  `--decided-by`.

## Audit

Launch the audit as a fresh hidden child of the worker agent, with its own
`label` and `Review session <key>` note, and `model` set explicitly: the
model table's `audit` row, or, without one, a model the human named for
audits. Without it, a child of another agent runs on that agent's
configured model, the one that did the work (tool-reference.md, Defaults).
Claude Code over ACP (`runtime: "acp"`, `agentId: "claude"`) may run the
audit only where the spawn is accepted: ACP takes no managed worktree, so
it reads the worker's worktree through `cwd`, and ACP's own session
controls, not `subagents`, stop it. When the spawn is refused (ACP cannot
enforce the inherited restrictions), use the native child.

## Hand over

A child's result goes back to the session that spawned it
(`docs/tools/subagents/announce.md`): a new lead gets none of the old
lead's announces and reads the Tasks instead. So:

- Before a reset (`/reset`, `sessions.reset`), record every worker's state
  on its Task: a full reset cancels the session's unfinished native
  children (`docs/tools/subagents/nesting.md`). Started with words, first
  tell the human to start you again with the same `/bunker <words>`
  after the reset: it empties your context.
  After it, read the digest and, for each open Task whose session no
  longer runs, `sessions_send` a `followup` to a child that survived, or
  relaunch with a new `worktreeName`.
- A graceful Gateway restart cancels running children too, quietly, with
  no announce, and resumes none of them (`docs/tools/subagents/operations.md`).
  After a restart, read the digest and do the same; check what a worker
  already changed before repeating its work.
- Two sessions never act under one lead id: a lead under another session
  key takes over the old one's Tasks only on the human's word, and
  the page's Settings say how the lead is started and stopped.

## Claude Code workers

When the page's Settings name Claude Code as the cell's worker host, each worker
is a Claude Code background session that you start through `exec`. This
section then replaces Launch, Watch and "Message, continue, stop" above;
launch.md's Claude Code steps apply as written, its prompt included (the
worktree made before launch, `--add-dir` for a proof drop, the model
table's flags, the record right after launch), except for what this
section replaces.

- **Launch.** `claude --bg` starts Claude Code's supervisor, which hosts
  every background session, as a process of its own and returns. On
  Linux, managed `exec` kills what a command leaves behind once it
  returns, so a bare `claude --bg` through `exec` loses the supervisor and
  every session in it, whether in the foreground or with `background:
  true`. Launch only the way the page's Settings name:
  - through a launcher that starts launch.md's command outside OpenClaw's
    process tree (under the host's user service manager, say), with the
    worktree as its working directory, and that returns only once
    `claude agents --json` lists the session. Run it through `exec` in the
    foreground without `pty`. The allowlist cannot admit a dispatch
    wrapper such as `systemd-run` or `setsid` (OpenClaw cannot bind the
    command it runs, so each use waits for a person), so the launcher is a
    fixed program that the allowlist admits by its path, with its
    arguments anchored;
  - or with `durable: true`, where the release and the host support it.

  Where they name neither, do not launch: set the Task to
  needs-action saying so. A launcher that exits non-zero sets the Task to
  needs-action with its output; never launch the same Task another way.
  The launcher keeps launch.md's word order in the command it runs, and
  so does a durable launch: `--add-dir` first and the prompt last, with
  another option between them (`-n`, say). `--add-dir` takes every word
  up to the next option, and a prompt taken as a directory leaves a
  session that you have no way to start.
- **Session id.** Read it from `claude agents --json`, by the name
  launch.md gives the session, and record it as launch.md says.
- **Watch.** No idle notice reaches OpenClaw. Watch with one automation
  created with `--session main`, whose condition trigger
  (`docs/automation/cron-jobs/schedules.md`, "Event triggers") wakes your
  main session only on a change, so a quiet check costs no model turn. An
  evaluation has 30 seconds and 5 tool calls, so the script makes two
  reads, whatever the number of Tasks: one listing of the open Tasks with
  their labels, and one `claude agents --json`. Its `trigger.state` keeps,
  per Task, the last state and when it changed and the session's last
  status; it fires when a Task's state changes, when a session waits on a
  permission prompt, when a session failed (in any Task state), when one
  is done or no longer live (no `status`) or is gone from `claude agents
  --json` while its Task is open, and when nothing changed for the time
  the page's Settings name. The script only reads; a failed read throws (never
  `fire: false`). Test it with `openclaw
  automations run <id> --due` when it is due, since a forced run skips it.
  An automation's approval goes to a connected approval surface and is
  denied when none is connected, so tell the human which commands it or
  your woken turn runs: the exec allowlist is theirs to set.
- **On a wake,** read the Task's state note as Watch says, check that the
  Task does not already have the state you would set, then:
  - a state change: follow workers.md's "Reach the human". Under a
    Mission that names your cell as opening and deciding its Tasks
    (`coord guide decisions`, "A Mission that names your cell"), take the next step
    first: decide a needs-decision it lets you decide (`Decided-by: lead`)
    and launch the Task's next session, or act on its result; a
    needs-action, and what it does not let you decide, still reach the
    human;
  - a permission prompt: it is the human's to attach; set the Task to
    needs-action with the heading `In a terminal: claude attach <id>`
    (workers.md, step 2);
  - a session done while its Task has no state label: read the Task. A
    note the session left after its `Session` or `Review session` note (a
    review's findings, say) is its report: act on it. With none, its
    worker stopped without reporting: set the Task to needs-action with a
    note naming the session. A Task that is waiting needs nothing: its
    waiting note is the worker's report;
  - a session failed, no longer live or gone, or one silent for the
    configured time (a usage limit, an expired login and a dead session
    look the same): set the Task to needs-action with a note saying which.
    Do not relaunch or retry on your own. A Task already at
    needs-decision or waiting keeps its label: add a note naming the
    session instead, and for waiting look again at its date. A closed
    Task needs only its session stopped.
- **Message, continue, stop.** You cannot message the session. Put the
  decision on the Task; to continue, stop the old session if it still
  runs (`claude stop <id>`) and launch a new one for the Task. Stop a
  session when its Task closes.
- **Audit** launches the same way, with the model table's `audit` row and
  a `Review session <id>` note.
- **Hand over.** The automation is kept across a Gateway restart. The
  sessions survive it when their supervisor runs outside OpenClaw (the
  launcher above) or was launched `durable: true`. After a restart or a
  reset, read `claude agents --json` and give each open Task whose
  session is gone the handling above (needs-action, no relaunch on your
  own). A new lead reads the digest and the Tasks.

## Publish

A public write follows the host's rules and the publish gate the page's
Settings name, when there is one; `coord guide publish` has the
hand-off for one the host refuses to a worker.
