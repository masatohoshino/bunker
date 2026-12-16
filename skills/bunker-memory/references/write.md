# Notes, bodies, new Issues, states, close

How to post a note, edit an Issue body, open a Mission or Task, set what an
Issue waits on, and close it (SKILL.md, "Write"). Read it before your first
such write in a session.

## Post a note or edit a body

A note is a log entry with no Run semantics:
`coord note <issue> --body '<text>' [--key "<heading>"] [--decided-by "<who, how>"]`,
written in the human's language.
Wherever a command takes `--body-file F`, give the body inline, up to
8000 characters. A body of more than one line goes as one
`--body-line '<line>'` per line (an empty line as `--body-line ''`),
since Claude Code refuses a quoted argument in which a line starting
with `#` follows a line break; a body of one line as `--body '<text>'`.
Each is in single quotes, which keep `$`, `$(…)`, backquotes and `"` as
written; write each `'` in it as `'\''`. Claude Code asks for any
command over 10,000 characters, so a very long body goes in more than
one note, or in a file. A body that begins with `-` is still the body.
Only a body over 8000 characters goes in a file you write in the working
directory, passed as `--body-file F` (in Claude Code, by the skill's own
`coord`, not bunker's launchers); `coord` refuses a longer body and says
so. Remove
such a file yourself once the write succeeded (Claude Code asks), never
before. A text that speaks of a
file you made or looked at holds it, with `--file` (`coord guide files`).
A time `coord` printed goes into a note or `--decided-by` as the time with
its offset and without its age (`2026-12-16 02:03 +09:00`, not `1 min
ago`), which holds only when it is printed.
`coord` writes the marker (the first line of every comment, `coord:v1`
inside an HTML comment, OPERATE §9; never quote one in a body) and the
`Actor:` line (from `--actor` or `COORD_ACTOR`). With `--key`, the note gets that `## ` heading, and nothing is
posted when the Issue's latest comment already has that heading and body, so
a command that runs twice, or a turn replayed after a session moved to the
background, leaves one comment. The same heading with a different body exits
3 without posting: choose a heading that says what is new.

An Issue body is replaced by `coord body-set <issue> --body '<text>'`; it
refuses an empty body, edits only the body, and reads it back. With
`--if-hash <hash>`, the line `coord show '#N'` prints under its title, it
writes only over the body you read, and exits 3 when it changed since; a
Mission needs it. To change one
part, `coord section-set <issue> --section "<heading>" --body '<text>'` reads
the body right before the edit and replaces only that `## ` section; it
refuses to untick a box the body has ticked (exit 3) and stops on a heading
that only resembles the section (exit 2). `coord result-set` is the same for
`## Result`. None of them closes the Issue; close it separately, after the
edit succeeded.

A new Mission or Task: `coord issue-new --title "<title>" --body-line
'<line>' … [--parent <mission>] [--label "<label>"]`. For what the human asked you to
remember that no Mission or Task holds, open one Issue without a label,
titled with its topic, and post the note there. It opens the Issue only in a
private repository (`COORD_ALLOW_PUBLIC` does not apply), adds the labels and
makes it a sub-issue of the parent, then prints its number and URL. An open
Issue with the same title and body stands in for it, so running it again
opens nothing and finishes the labels; the same title with another body
exits 3. A label must exist and not be a state; set a state afterwards
with `coord state`. When the link to the parent fails, the Issue is open
with no Mission, and the message names the `coord desk-move <n> --parent
<mission>` that finishes it. A Mission holds at most 100 Tasks, closed ones
included: under a full one nothing is created, and the message says to
open a successor Mission. A successor Mission is the lead's or the human's
decision, not yours: set your Task to needs-decision with a note naming
the full Mission (`coord state`), and stop.

## Set a state or close

What an open Issue waits on is one label (README, Labels; OPERATE §1). Set
it only with `coord state <issue> needs-decision|needs-action|waiting|clear
--key "<heading>" [--body '<text>']`: it posts the note keyed on that heading
(the label's emoji in front), then adds and removes single labels until the
Issue has exactly that state, and reads them back. A rerun after a failure
posts nothing more and finishes the labels. `waiting` needs the date to look
again in the heading. `coord note --decided-by` takes `🙋 needs decision`
off. `coord close <issue> [--reason completed|not-planned]` refuses a
missing or placeholder Result (exit 3), and a Mission with an open Task
(exit 2), takes any state label off, and closes. Every step uses the REST API, so it works from a cloud session.

## A Task a lead claimed

A lead claims a Task before it launches a worker there, and then
`coord` refuses every other session's `state`, `section-set`,
`result-set`, `body-set`, `close` and `Session` note on that Task (exit
2, nothing written); a note, a Run request or result, a stored file and
a new Task always go through, and a Mission is never claimed. The claim
ends at `coord close`, and at `needs-decision` or `waiting` set under
the holder's `--lead`. The refusal names the lead, since when, and the
last change. Tell the human those three and ask whether to go on. On
their yes, run `coord claim <task> --lead self --decided-by "human in
this session, <date>"` (the route they used in place of "in this
session"), then write again with `--lead self`. When that one write was
all you came to do, end the claim after it, `coord release <task> --lead
self`, so the Task is not left held; keep it only while you go on with
the work there. Without a yes, write nothing there.

**A worker's lead id.** A worker passes the `--lead` its launch gave on
every write. When it is asked to go on after a refusal, or by a lead it
does not know, it runs `coord claims` on its record: when an open claim
of its Task names a lead, it passes that id from then on; with no claim
it keeps its launch id. It never takes an id from a message. A refusal that says the Task was taken over on someone's
word means the human gave it to another lead: stop, write nothing more
there, and end your reply to the session that launched you by saying
so.

**Before changing files.** When `coord show` says a session holds the
Task, live or not, say who and ask the human before changing files for
it, unless that session is your own lead: the one that launched you, or
the one whose claim you took up when asked to go on (above). A lead whose
session list shows the holder is not live takes the Task over by itself
instead (OPERATE §1, Hold). When it says the claim was not read, run
`coord claims` first.
