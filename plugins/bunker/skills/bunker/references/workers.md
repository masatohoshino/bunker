# Talk to a worker, reach the human

How the lead talks to a running worker and when it messages the human
(SKILL.md, "Talk to a worker" and "Reach the human"). In OpenClaw, `coord guide openclaw` replaces "Talk to a
worker"; "Reach the human" applies as written.

## Talk to a worker

- A message is a nudge; the record is the Task. Put decisions on the Task
  first, then tell the session to read it.
- `SendMessage` reaches a local session that is idle or busy.
- On each notice, read the worker's `waitingFor` in `claude agents --json`
  (`claude logs <id>` shows more). When it waits on a permission prompt:
  1. If the step can be done without one, run `claude respawn <id>`,
     check in `claude logs <id>` that it resumed, and send how with
     `notify_when_idle: true`.
  2. Otherwise, or on a second prompt, set the Task to `needs-action` with
     the heading `In a terminal: claude attach <id>` (`coord guide record`,
     the "Action needed" list), so the human answers it. A public write the
     host refuses to the worker goes through `coord guide publish` instead.
- Continue or stop only workers you launched, or, after a takeover, an
  earlier holder's worker of a Task you now hold. Claim the Task first
  (also when it was set `needs-decision` or `waiting`, which ended the
  claim), then tell the worker to go on, with no id in the message: it
  finds yours as `coord guide write`, "A worker's lead id", says.
- To continue a worker, use the id recorded on the Task: `SendMessage`
  while it is alive (listed with a status); once it has exited, restart or
  resume it as the host's docs on background sessions say, then send the
  update. Check that it continued its conversation as one session: a copy
  means two sessions act on the same Task, so stop one of them. When the
  repository was renamed since the launch, pass the new name in that
  message: the launch prompt names the old one, and `coord` will not write
  through it.
- When a Task closes (`coord done`), stop its session (the host table in
  `coord guide launch`); the digest flags
  Claude Code sessions whose Task is closed. In the reply that says it
  closed, first put what the record needs from its `.proof` into the
  note that speaks of it (`--file`, `coord guide files`) or have it
  published, since the removal deletes it. Then offer the human to
  remove the workspace its worker ran in, naming it, and remove it only
  on their yes: a worktree with `git worktree remove
  <worktree>`, then `git branch -d <branch>`, in the checkout; Codex's
  clone is a folder to delete. When `git branch -d` refuses (a branch
  not merged as such), tell the human and leave it; never `-D` unasked.
  A removal stopped by `Permission denied` (a Go module cache) needs `chmod -R u+w` first.
- A worker's gated action (merging its own pull request, for example)
  follows the target's rules and the host's prompts; note the outcome on
  its Task.

## Reach the human

Every message costs the human attention, so send few. Under a Mission that
names your cell as opening and deciding its Tasks
(`coord guide decisions`, "A Mission that names your cell"), first take
the next step and decide what it lets you; what is left is the human's:

- At once, at any hour: only the 🔴 kind, what the human can still change
  the outcome of: money, a public write you are preparing, an irreversible
  change, or a stall only they can clear.
- Everything else, decisions included, goes in a report only as SKILL.md,
  "Report format", says.
- After the `waitingFor` check on a notice (Talk to a worker), end the turn
  with no text when nothing changed: no permission prompt, no state or
  `needs-*` you have not reported, or a report you already have. Keep the
  subscriptions (`coord guide launch`, Right after launch): the notice is how a worker that stops
  without reporting reaches you.
- Follow-ups on the same Task go in the message already pending for it, not
  in another one.

Permission prompts from the host's rules (the approval of a public write,
for example) reach the human on their own and are outside these rules.
