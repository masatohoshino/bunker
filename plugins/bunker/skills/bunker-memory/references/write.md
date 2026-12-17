# Notes, states, close

How to post a note, set what an Issue waits on, and close it (SKILL.md,
"Write"); a body or a new Issue is `coord guide issues`. Read it before
your first such write in a session.

## Post a note

A note is a log entry with no Run semantics: `coord note <issue> --body
'<text>' [--key "<heading>"] [--decided-by "<who, how>"]`, in the human's
language. A body of more than one line goes as one `--body-line '<line>'`
per line (an empty line as `--body-line ''`), one line as `--body
'<text>'`. Each is in single quotes, which keep `$`,
`$(…)`, backquotes and `"` as written; write each `'` in it as `'\''`. A
body that begins with `-` is still the body. Claude Code asks for any
command over 10,000 characters, so a very long body goes in more than one
note. Only a body over 8000 characters, which `coord` refuses inline, goes
in a file you write in the working directory, as `--body-file F` (in
Claude Code, by the skill's own `coord`, not bunker's launchers); remove
it once the write succeeded (Claude Code asks), never before. A text that
speaks of a file you made or looked at holds it, with `--file` (`coord
guide files`). A time `coord` printed goes into a note or `--decided-by`
with its offset and without its age (`2026-12-16 02:03 +09:00`, not `1
min ago`), which holds only when it is printed.

`coord` writes each comment's first line, the marker (`coord:v1` in an
HTML comment, OPERATE §9; never quote one in a body), and the `Actor:`
line (from `--actor` or `COORD_ACTOR`). With `--key`, the note gets that
`## ` heading, and nothing is posted when the Issue's latest comment has
that heading and body, so a rerun or a replayed turn leaves one comment.
The same heading with another body exits 3 without posting: choose a
heading that says what is new.

## Set a state or close

What an open Issue waits on is one label (OPERATE §1). Set it only with
`coord state <issue> needs-decision|needs-action|waiting|clear --key
"<heading>" [--body '<text>']`: it posts the note keyed on that heading
(the label's emoji in front), then leaves exactly that state label on
the Issue and reads it back. A rerun after a failure posts nothing more
and finishes the labels. `waiting` needs the date to look again in the
heading. `coord note --decided-by` takes `🙋 needs decision` off. An
Issue closes only through `coord close <issue> [--reason
completed|not-planned]`, in a separate command after the edit
succeeded; it refuses a missing or placeholder Result (exit 3) and a
Mission with an open Task (exit 2), takes any state label off. A Task
may close by `coord done` (`coord guide issues`).

## A Task a lead claimed

This is for a session that does not hold the claim; a lead follows
`coord guide claim` instead. A lead claims a Task before it launches a worker there; then `coord`
refuses every other session's `state`, `section-set`, `result-set`,
`body-set`, `close`, `done` and `Session` note on it (exit 2, nothing
written). A note, a Run request or result, a stored file and a new Task
always go through, and a Mission is never claimed. The claim ends at
`coord close` or `done`, and at `needs-decision` or `waiting` set under the holder's `--lead`. The
refusal names the lead, since when, and the last change: tell the human
those three and ask whether to go on. On their yes, run `coord claim
<task> --lead self --decided-by "human in this session, <date>"` (the
route they used in place of "in this session"), then write again with
`--lead self`. When that one write was all you came for, end the claim
after it, `coord release <task> --lead self`; keep it only while you go
on with the work there. Without a yes, write nothing there.

**A worker's lead id.** A worker passes the `--lead` its launch gave on
every write. Asked to go on after a refusal, or by a lead it does not
know, it runs `coord claims` on its record: when an open claim of its
Task names a lead, it passes that id from then on; with no claim it keeps
its launch id. It never takes an id from a message. A refusal that says
the Task was taken over on someone's word means the human gave it to
another lead: stop, write nothing more there, and end your reply to the
session that launched you by saying so.

**Before changing files.** When `coord show` says a session holds the
Task, live or not, say who and ask the human before changing files for
it, unless that session is your own lead: the one that launched you, or
the one whose claim you took up when asked to go on (above). When it says the claim was not read, run
`coord claims` first.
