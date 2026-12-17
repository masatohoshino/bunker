# Desks

How the lead takes its scope at start and keeps it while it leads
(SKILL.md, "Start or take over", step 1). Claiming a Task is `coord guide
claim`.

Several leads can run at once on one Bunker memory. A desk is a share of
the work: a `desk: <name>` label on a Mission or on an Issue with no
parent, and a Task is on its Mission's desk ([Desks](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#desks)).
Your scope is the desks you cover, fixed when the human starts you; you
pass it with `--lead self` on every write and digest (SKILL.md): without
it no desk counts as yours, and the digest says so.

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
  it yet: its first Mission opens there (`coord guide missions`). On a no, ask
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
  a no, the work is yours: take it over as `coord guide claim` says.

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
- Move or rename a desk (`coord desk-move`, `coord desk-rename`) only on
  the human's word; a rename moves the holder record, and you pass the new
  name from then on.
