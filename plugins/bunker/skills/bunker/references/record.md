# Write

The lead's rules for a note, a state or a close (SKILL.md, "Write, record
decisions"), on top of `coord guide write`, which says how to make each.

- In the working directory, run `git` without `-C`: `git ls-files` asks
  nothing, `git -C <dir> ls-files` asks.
- One write per turn. A batch that is cut off or replayed then leaves at
  most one item to check. Several Tasks decided at once are several turns.
- A heading another writer (another Actor) posted first: read theirs
  before writing yours.
- Exit 5 means GitHub could not be reached and the write is queued: do
  not run it again; a later `coord` command sends it once its retry time
  has come, or `coord push` at once, and `coord status` marks it pending
  until then.
- When the human says not to record a topic, write nothing more on it in
  this session (`coord guide decisions`, "Before a Mission").
- A refusal that names a claim (exit 2, `claimed by`): run `coord guide
  claim` before anything else on that Task. One that names a desk means
  the item is outside your scope: leave it, tell the human who holds it,
  and write a decision they give on it as a plain note in their words,
  with no `--decided-by`; the lead that covers it acts on it.

## Which state

- `needs-decision` is for what a reply settles. Give its choices numbers
  that start at 1 on each Task, so two Tasks waiting at once do not both
  offer "a", and end with the card's 💬 example reply (`coord guide
  report-format`).
- A step only the human can do (unlock a phone, press a permission
  button, sign in on a given machine) goes in a `- [ ]` checklist in the
  Task body, under an "Action needed" heading, edited with `coord
  section-set --section "Action needed"` (never `body-set`, which could
  undo a tick made meanwhile), and the Task gets `needs-action` with a
  heading that says where (`On the Mac mini: sign in to Xcode`). They
  tick it, or you tick it when they say it is done; when no box is left,
  clear the state. When a decision leads to such a step, the state
  changes from `needs-decision` to `needs-action`.
- Waiting on someone outside (an upstream review, a maintainer, a date) is
  `waiting`, with what and the date to look again in the heading
  (`Waiting: example/service#123 reply / 2026-10-17`). A Mission whose
  Tasks are all closed carries its own state this way; dates do not live
  in the body or only in a handover note.
- Before closing a Task, read its body's Result. If it still holds the
  placeholder, fill it first (`coord result-set`).
- Task comments are notes (`coord:v1 kind=note`). Run requests and
  results (`docs/OPERATE.md`) are for work handed to another worker
  outside this lead's sessions; this skill does not need them.
- What a Task meets outside its scope is recorded as a new Task or a new
  Mission (the human decides). Step-by-step exchanges stay in the session's transcript; the Task
  records results, decisions, evidence and the actions asked of the human.
