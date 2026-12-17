# Hand over the lead

How a lead hands over to a fresh context (SKILL.md, "Hand over the
lead"). In OpenClaw, follow `coord guide openclaw`, "Hand over".

Where the lead runs and how it starts and ends: the page's Settings.

- To hand over to a fresh context:
  1. The old lead moves anything that exists only in its context into
     Bunker memory: a state with its note (a date to look again is `waiting`), a
     Mission body item, or a Task.
  2. The human ends the old lead.
  3. The human opens a new session under the same configuration
     directory and starts this skill there with the old lead's words
     (`/bunker <words>` for its desks), so its `desk-take` moves each desk from the old id; the
     session's own name can be any. Its first claim or gated write through `lead-coord` on each
     of the old lead's Tasks takes it over, since the session list shows
     the old one not live, and adopts the old id,
     so the old lead's workers write on (`coord guide claim`). If
     the old one is still live, the write is refused: the human ends it,
     or decides. On another machine, the old lead releases each claim
     first (`coord claims` lists them). The new lead needs no briefing from the old one.
     Workers keep running; they report through their Tasks.
  4. The new lead subscribes to every busy worker with an open Task at
     its scope (`notify_when_idle` works from a server-mode session); the
     old lead's subscriptions do not carry over.
- A server-mode session (a lead inside `claude remote-control`) has no
  id for `claude stop` (`id` null): end it with `/exit`.
- On a server, a write the host refuses to the lead, or an action the
  auto mode classifier refuses, cannot be approved from the phone: the
  human runs it from a terminal on the host.
- `/clear` empties the session, so it no longer knows it is a lead, and
  gives it a new id. The human starts the lead again with `/bunker`, or
  `/bunker <words>` for its desks, as in a new window; on the same computer
  and Claude Code configuration, its next claim or gated write through
  `lead-coord` takes the Tasks over from the old id as above. A resume and a compaction keep
  the id.

Compaction is a handover within the same process: keep step 1 done as you
go, and do it before running `/compact`. Right after a compaction or a
resume, Claude Code runs the plugin's hook, which prints `lead-digest
--brief` (the Preferences, the human's turn and what is due) into a
lead's context, with the `--repo`, `--missions`, `--desk`, `--except`,
`--lead` and `--actor` the lead last gave `lead-digest`; where nothing
printed it, or it says it cannot read one, run it yourself. An instance
can set the point at which the context is compacted, a host setting; the page's Settings say
where it is.
