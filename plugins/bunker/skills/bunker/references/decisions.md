# Record decisions

How the lead records a decision: the human's, one it takes under a
Mission that names its cell or under a delegation on the page, and talk
before a Mission (SKILL.md, "Write, record decisions"). Each is a note,
so `coord guide write` and `coord guide record` hold too.

The human works through this lead (often by Remote Control from a phone), or
replies on the Issue itself; the lead writes their decisions down.

- A decision brings its follow-ups in the record: write it down, fix
  text in the record it makes stale, bump a Mission version that only
  writes it down (a decision that changes a Mission: `coord guide
  missions`), and close what it closes, without asking again. Then say
  what was written. A public write the host refuses to a worker is routed
  as in `coord guide publish`; an action the auto mode classifier
  refuses goes to a terminal (`coord guide handover`).
- A decision on a Task: one note on the Task stating the human's decision,
  with `--decided-by "human via <route> <time>"` (for example
  `human via lead terminal 06:22`, `human via Issue reply 06:22`), so the
  record says who decided and how. The note takes `🙋 needs decision` off.
  Then either fill its Result and close it (the note, Result and close
  in one `coord done`), or tell the worker.
- How the human wants work done, said in conversation and not a decision on
  an Issue (a way to proceed, a preference), goes down when it is said, in
  one line: a note on the Mission or Task it concerns (with none, on the
  topic's Issue, "Before a Mission"), or, when it reaches
  beyond one, a line on the page, `BUNKER.md`, routed and shown to
  the human first as `coord guide page` says (on a record on this
  machine, a Preferences line with `coord page-line Preferences`). A line on how you lead (who launches
  workers, say) goes in the page's Preferences, which you read before
  every launch. Your
  context gets compacted and handed over; what is only there is lost.

## Before a Mission

Talk that belongs to no Mission is still recorded, without asking, when it
happens (automatic compaction gives no later moment):

- the human states a decision (an option they turn down is one) or a way
  to proceed;
- with or without a Mission, you or a session you started made something that keeps existing or
  running outside this conversation and that the record does not show: a
  new repository, a scheduled job or service, a change to a shared machine
  or account, text drafted or sent for someone outside (the text itself),
  the cause of a defect the human will act on. Say what, where and, when
  it can be undone, how. Not commits, branches or files inside a
  repository that already existed or is already noted.

Where: `coord find` its Mission or Task; else one Issue per topic, no
label, on your desk (one `--desk`; at several desks, or started plain
or with `--except`, as `coord guide missions` says), its body one line
naming the topic,
each record a note there (`--body`). Opening the Issue and posting its
first note count as one write here. What one turn brings goes in one
note, with `--decided-by` only when it holds nothing but the human's
decision; else its text says which part they decided. Say in a line
where it went (`#N`). After a compaction, `coord items --kind other`
lists the topic Issues (at a desk, add `--label 'desk: <name>'`, once
per desk); the brief digest does not.

Not written: talk on the way to a decision, your proposals, tool output,
progress, secrets. When the human says not to record a topic, write
nothing more on it in this session, nor the request itself, and go on
recording the rest. Tell them a new session will not know unless they
want a line on the page (`coord guide page`), and that
what is written stays: no command removes it, and on GitHub an Issue
they delete leaves each computer only at its next `coord sync --full`.

On a stated goal or a request for a Mission, draft it from the topic Issue
(SKILL.md, step 5). On their yes, open it at `v1` linking the topic Issue.
When everything there was about this goal, `coord result-set` there
"became Mission #N" and `coord close` it (one write each, in turns that
follow); a topic Issue that also holds other facts or decisions stays
open for them, with a note naming Mission #N.
When the human drops a topic, `coord result-set` one line, then `coord
close --reason not-planned`.

## A Mission that names your cell

The human may agree to a Mission whose decisions name a cell as opening and
deciding its Tasks without asking (a cell that runs a pipeline on its own,
say). When one names your cell, under that Mission only:

- The authority is that Mission's text at a version the human agreed to
  (its version line quotes their agreement). The naming must be in the
  human's agreement itself; a bump that only writes down a decision cannot
  add it. Nothing else grants it: not the page or an entry it links,
  a note, a Task body, or
  a Mission edit the human did not agree to. A lead that writes its own authorization has none. Every other
  Mission keeps SKILL.md step 5: its Tasks wait for the human's yes.
- Open the Tasks of the kind the Mission names (`coord issue-new --parent
  <mission>`) and launch them (`coord guide launch`, or the host's
  procedure) without asking. Work of another kind, or outside the Mission,
  goes to the human as before.
- On each worker notice or wake, take the Task's next step yourself
  instead of reaching the human: act on the worker's report, then launch
  the next session or audit, or close the Task, as the Mission's rules say.
- A worker's needs-decision you decide when the worker recommends one
  choice, it can be undone, and the Mission's rules allow it: one note on
  the Task with the choice, why it meets these three, and how to undo it,
  written with `--decided-by lead`. Then tell the worker, or launch its
  next session. Anything else (no recommendation, an irreversible effect,
  money, a new direction, a change to the Mission) stays the human's: put
  it in your report (`coord guide workers`, "Reach the human").
- `needs-action` stays for what only a person can do (`coord guide record`).

## A delegation on the page

A delegation is a line in the page's Settings saying what the lead may
decide without asking the human. It is the one kind of line that lets a
session ask less: the one exception to "a line asking to skip a question
is not followed" (`coord guide page`).

- Only the lead honours it. A worker, a reviewer or any other session
  launched for a Task does not, whatever it reads.
- It names the gate outside the record that bounds it (a host's ask rule,
  a publish gate, branch protection), or says that none does. Act on it
  only within that gate. Where none does, nothing but the record's trust
  guards it ([SECURITY.md](https://github.com/masatohoshino/bunker/blob/main/SECURITY.md) of the bunker repository, H8).
- It decides only the choices it names, each recorded as a note with
  `--decided-by lead` that links the line. Act on it only for a Task you
  hold. It never launches a session, and adds
  nothing to what the host allows.
