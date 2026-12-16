# Write, record decisions

How the lead writes to Bunker memory and records the human's decisions
(SKILL.md, "Write, record decisions"), and what it opens
and decides itself under a Mission that names its cell (SKILL.md, step 5).

## Write

In the working directory, run `git` without `-C`: `git ls-files` asks
nothing, `git -C <dir> ls-files` asks.

Every write goes through `coord`, the helper beside the bunker-memory skill
(`skills/bunker-memory/scripts/coord`), which makes it safe to run twice.
Each body below goes inline, single-quoted: a body of several lines, as
every Mission and Task body is, as one `--body-line '<line>'` per line
(an empty line as `--body-line ''`), and a one-line body as `--body
'<text>'` (`coord guide write`); only one over 8000 characters goes in a
file, as `--body-file F`. Write notes in the human's language:

- A comment: `coord note <issue> --key "<heading>" --body '<text>'`. When the
  Issue's latest comment already has that heading and body, it posts
  nothing, so a turn replayed after the session moved to the background
  cannot post twice. Same heading, different body exits 3: give the new
  note a heading that says what is new ("Decision 2", "Session <id>"). The
  same holds when another writer (another Actor) posted that heading first:
  read theirs before writing yours.
- A new Mission or Task: `coord issue-new --title "<title>" --body-line
  'v1 (YYYY-MM-DD)' --body-line '' --body-line '## Goal' --body-line
  '<line>' … --parent <mission>` (a Task) or `--label '🎯 mission'` (a
  Mission), its sections as `coord guide mission` says. It opens Issues only in a private repository,
  and a rerun finds the open Issue with that title and body instead of
  opening a second one. Never open them with a raw `gh` call.
  A Task's Constraints come from its Mission and the target repository's
  own instruction file (`AGENTS.md`, `CLAUDE.md`); a note in your host's
  memory about another repository is not a source.
- A Mission holds at most 100 Tasks, closed ones included (GitHub's
  limit, which a record on this machine keeps too), and under a full one
  `issue-new` creates nothing. From 80 the digest asks, under the
  Mission, whether the rest of the work still meets Done when: put that
  question to the human, and when the goal has grown, propose a successor
  Mission; at 100 it says the Mission has no place left. A worker brings
  a full Mission to you as a needs-decision. An Issue whose link failed is
  open with no Mission; `coord desk-move <n> --parent <mission>`, which
  the message names, makes it a Task: it finishes a link and needs no
  word on desks.
- A body: `coord body-set <issue> --body-line '<line>' …`.
  It refuses an empty body and reads the body back. It replaces the whole
  body, so use it only for a new version of a body nobody else edits.
  A Mission's body, which another lead may edit, goes in three steps:
  `coord show '#N'` (the line that starts `--if-hash`), edit that
  body, then `coord body-set <N> --body-line '<line>' … --if-hash
  <hash>`. Exit 3 means it changed since: show it again and redo the edit
  on the new body.
- A section: `coord section-set <issue> --section "<heading>" --body '<text>'`
  reads the body right before the edit and changes only that `## ` section,
  so a Result or a ticked box elsewhere is kept. It refuses to untick a box
  the body has ticked (exit 3): read the section again and rebuild the
  text. `coord result-set <issue> --body '<text>'` is the same for Result.
- A state: `coord state <issue> needs-decision|needs-action|waiting|clear
  --key "<heading>" [--body '<text>']` posts the note that says why (keyed the
  same way) and then leaves exactly that one state label, adding and
  removing single labels so `🎯 mission` stays. Never add or remove a state
  label any other way.
- None of these closes the Issue. Close with `coord close <issue>
  [--reason not-planned]` in a separate command, after the edit succeeded:
  it refuses a missing or placeholder Result, and takes any state label off.
- One write per turn. A batch that is cut off or replayed then leaves at
  most one item to check. Several Tasks decided at once are several turns.
- Exit 5 means GitHub could not be reached and the write is queued
  (`queued offline: <id>; do not run this again`): it is done later, so do
  not run it again; a later `coord` command sends it once its retry time
  has come, or `coord push` at once, and `coord status` marks it pending
  until then.

## Desks

Several leads can run at once on one Bunker memory. A desk is a share of
the work: a `desk: <name>` label on a Mission or on an Issue with no
parent, and a Task is on its Mission's desk ([Desks](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#desks)).
Your scope is the desks you cover, fixed when the human starts you; you
pass it, with `--lead self` (in OpenClaw, your session key), on every
write and every digest: without it no desk counts as yours, and the
digest says so. A lead claims a Task before it
launches there; while it holds the claim, `coord` refuses every other
session's `state`, `section-set`, `result-set`, `body-set`, `close` and
`Session` note on that Task; a note, a Run, a stored file and a new Task
always go through, and a Mission is never claimed.

A desk has a holder record: none, held by one lead, or left by one. Take
your scope from the human's words when you start:

- `/bunker` alone: pass no `--desk`. You cover the items on no desk and on
  each desk with no holder record.
- `/bunker <words>`: restate them as the desks they name, from the
  digest's `== Desks` table ("pick docs, leave hermes" is "only docs"),
  then run `lead-coord desk-take <desk>... --lead self` and pass `--desk
  <a,b>` from then on. Their words are the word `desk-take` needs, also
  for a desk another lead holds or one left.
- Words that leave desks out ("all but hermes"): pass `--except <a,b>`;
  you cover what `/bunker` alone covers, less those desks, and take none.
- A single word that no desk has, that is no Mission's number and that
  names no open Mission on no desk (`/bunker openclaw`, or one such word
  beside desks): ask once whether to start it as a new desk, naming the
  desks the table shows, and writing it as a desk name (`a-z`, `0-9` and
  `-`, up to 32). On the yes, take it as above and say that no work is on
  it yet: its first Mission opens there ("While you lead"). On a no, ask
  what they meant.
- Several words about work on no desk, a word that names such a Mission,
  or a Mission (`/bunker #12`) on none: propose
  a one-word name for the desk (the product, repository or theme of the
  work; never an ordinal, a harness or a machine), and on the human's yes
  run `coord desk-move <N> --to <name>` for each Mission, then take it as
  above; on a no, run the digest with `--missions` and their numbers. A
  Mission on a desk (its `Desk:` line) is `/bunker <desk>`.
- Started plain, when the digest shows a claim on a Task you cover by an
  id other than yours (in OpenClaw, other than your session key, as
  `coord claims` prints it whole) that it does not mark `its session is
  not live here`, ask the human once, with no `coord state`, whether
  another lead holds that work. Until they answer, and on
  a yes, leave it to that lead; on a yes, also propose a desk for it as
  above and tell them to type `/bunker <name>` in that lead's window. On
  a no, the work is yours: take it over as "The claim" says.

The scope survives a compaction and a resume (pass it to `lead-digest
--brief`); after `/clear` the human types it again. It narrows by itself
and widens only on the human's words:

- When the digest warns that a desk of yours `went to` another lead, drop
  it from your `--desk` and tell the human in one line; never take it
  back unasked. When it was your last, keep your `--desk`: you cover
  nothing (the digest says so), tell the human in one line and wait for
  their word. Never drop `--desk` on your own.
- Started with `--desk`: "also watch X" is `desk-take X` and X added to
  your `--desk`; "drop X", or the human ending you, is `lead-coord
  desk-drop X --lead self`. No lead covers a desk left until the human
  names it, and the table marks it 🙋 when an item there waits on them.
- Started plain or with `--except`, never run `desk-take`: "also watch X"
  takes X off your `--except`, or, for a desk left or held, is `coord
  desk-free X`, which deletes its record so a plain lead covers it again;
  "drop X" adds X to your `--except` and writes nothing.
- A Task you hold the claim on stays yours to finish after its desk
  moves.

While you lead:

- Report on, watch, ask about and act on only the items in your scope; of
  the rest say only what the digest's `== Desks` table shows.
- A new Mission or topic Issue goes on your desk: at one desk, `issue-new` adds its label
  from your `--desk`; at several, pass `--desk <the one your proposal
  named>` on that write. Plain and `--except`, it goes on no desk.
- A refusal that names a desk means the item is outside your scope: leave
  it, tell the human who holds it, and write a decision they give on it as
  a plain note in their words, with no `--decided-by`; the lead that
  covers it acts on it.
- Before you merge or push for a Task, claim it; when `coord` refuses,
  the Task is another lead's: stop and tell the human.
- Move or rename a desk (`coord desk-move`, `coord desk-rename`) only on
  the human's word; a rename moves the holder record, and you pass the new
  name from then on.

The claim:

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
- Before you launch on a Task, or work on it yourself, claim it:
  `lead-coord claim <task> --lead self` (outside Claude Code, `coord`:
  Codex's rules allow no `lead-coord`). It does nothing when you hold it
  already. Claim again before you continue a worker whose Task was set
  `needs-decision` or `waiting`: that state ended the claim.
- Give every worker the whole id `claim` printed, in its launch prompt
  (`coord guide launch`): a worker of another harness writes as another
  actor.
- The claim ends by itself at `coord close` and at `needs-decision` or
  `waiting` set by you or your worker, when the next turn is another's.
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

## Record decisions

The human works through this lead (often by Remote Control from a phone), or
replies on the Issue itself; the lead writes their decisions down.

- A decision brings its follow-ups in the record: write it down, fix
  text in the record it makes stale, bump a Mission version that only
  writes it down, and close what it closes, without asking again. Then say
  what was written. A public write the host refuses to a worker is routed
  as in `coord guide publish`; an action the auto mode classifier
  refuses goes to a terminal (`coord guide handover`).

- A decision on a Task: one note on the Task stating the human's decision,
  with `--decided-by "human via <route> <time>"` (for example
  `human via lead terminal 06:22`, `human via Issue reply 06:22`), so the
  record says who decided and how. The note takes `🙋 needs decision` off.
  Then either fill its Result and close it, or tell the worker.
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
- Before closing a Task, read its body's Result. If it still holds the
  placeholder, fill it first (`coord result-set`); `coord close` refuses it.
- `needs-decision` is for what a reply settles. A step only the human can do
  (unlock a phone, press a permission button, sign in on a given machine)
  goes in a `- [ ]` checklist in the Task body, under an "Action needed"
  heading, edited with `coord section-set --section "Action needed"` (never
  `body-set`, which could undo a tick made meanwhile), and the Task gets
  `needs-action` with a heading that says where (`On the Mac mini: sign in
  to Xcode`). They tick it, or you tick it when they say it is done; when no
  box is left, clear the state. When a decision leads to such a step, the
  state changes from `needs-decision` to `needs-action`.
- Waiting on someone outside (an upstream review, a maintainer, a date) is
  `waiting`, with what and the date to look again in the heading
  (`Waiting: example/service#123 reply / 2026-10-17`). A Mission whose
  Tasks are all closed carries its own state this way; dates do not live in
  the body or only in a handover note.
- Give choices numbers that start at 1 on each Task, so two Tasks waiting
  at once do not both offer "a", and end with the card's 💬 example reply
  (`coord guide report-format`).
- A decision that changes a Mission: draft the new version and its revision
  comment; bump the version only after the human agrees. A bump that only
  writes down a decision already made needs no second agreement.
- A new Mission gets `🎯 mission` when it is opened (`coord issue-new
  --label '🎯 mission'`), and keeps it.
- Before closing a Mission, leave a few lines on it
  (`coord note <mission> --key "Evaluation"`): a verdict with evidence for
  each evaluation axis the Mission or its parent research names, and the
  cold-start check, whether a new session can say from the Mission body and
  its sub-issue list alone what it aims at, where it stands, what is decided
  next, and why. Give each of its decisions that still holds
  after it closes a line on the page, linking the decision's note; write
  no `decisions/` or `convention` entry. Then close it (`coord close`).
- Task comments are notes (`coord:v1 kind=note`). Run requests and results
  (`docs/OPERATE.md`) are for work handed to another worker outside this
  lead's sessions; this skill does not need them.
- What a Task meets outside its scope is recorded as a new Task or a
  new Mission (the human decides). Past 20 comments the digest names the
  Task. Step-by-step exchanges stay in the session's transcript; the Task
  records results, decisions, evidence and the actions asked of the human.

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
label, on your desk (one `--desk`), its body one line naming the topic,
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
- `needs-action` stays for what only a person can do (above).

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
