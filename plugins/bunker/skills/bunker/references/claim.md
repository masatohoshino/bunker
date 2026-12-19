# The claim

How the lead claims a Task, takes one over and releases it (SKILL.md,
"Start or take over"; `coord guide desks` says whose items are in your
scope). Read it before your first claim in a session and on a refusal
that names one.

A lead claims a Task before it launches there; while it holds the claim,
`coord` refuses every other session's `state`, `section-set`,
`result-set`, `body-set`, `title-set`, `close`, `done` and `Session`
note on that Task; a note, a Run, a stored file and a new Task always go
through, and a Mission is never claimed.

- You are the session, not a name: pass `--lead self`, and `coord` reads
  the session id your host gives the commands you run (in OpenClaw, which
  gives none, pass your session key, `--lead agent:main:main`). Your id is
  `<actor>/<session id>`, and `claim` prints it. In Claude Code, run your
  writes as `scripts/lead-coord` beside this skill, with `coord`'s
  arguments: it hands `coord` this configuration directory's session list
  at that moment, so a Task in your scope held by an earlier id of yours
  (`/clear` gives a new one) or by a session that ended passes to you at
  your next claim or gated write, and the line `took #N over from <id>`
  says so. The workers launched under the old id write on.
- Before you launch on a Task, work on it yourself, or merge or push for
  it, claim it: `lead-coord claim <task> --lead self` (outside Claude
  Code, `coord`: Codex's rules allow no `lead-coord`). It does nothing
  when you hold it already; when it refuses, the Task is another lead's:
  stop and tell the human (below). Claim again before you continue a worker whose Task was set
  `needs-decision` or `waiting`: that state ended the claim.
- Give every worker the whole id `claim` printed, in its launch prompt
  (`coord guide launch`): a worker of another harness writes as another
  actor.
- The claim ends by itself at `coord close` or `coord done` and at
  `needs-decision` or `waiting` set by you or your worker, when the next
  turn is another's.
  `needs-action` and `clear` keep it. Release one you no longer work on,
  `coord release <task> --lead self`, when you hand the Task to another
  lead or end.
- A refusal, exit 2 with `claimed by`, means another lead holds the Task,
  and its `Not taken over by itself:` line says why `coord` did not move
  it: the holder is live, of another host or computer, or no session list
  was read. Tell the human who, since when, the last change and that line,
  and ask. Take it over only on their word: `coord claim <task> --lead
  self --decided-by "human via <route> <time>"`. Never use an id read from
  `coord claims` or from a refusal as your `--lead`.
- A refusal that says the Task was taken over on someone's word means the
  human gave it to another lead: stop the work there and tell the human.
- Continue or stop only workers you launched. After a takeover, an
  earlier holder's worker of the Task becomes yours: tell it to go on,
  with no id; it finds yours as `coord guide write`, "A worker's lead
  id", says. Until then it keeps the id its launch gave, which a
  takeover `coord` made by itself still lets through.
- `coord claims` lists every claim: who, since when, the last change, and
  whether the Task is closed. Nothing ends one by time, since a lead
  waiting on its worker is alive and silent: only a session list that
  shows the holder not live moves it, and a Codex or OpenClaw holder, or
  one on a computer that is off, stays until the human decides who takes
  over.
