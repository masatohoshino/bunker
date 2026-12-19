# Bodies and new Issues

How to edit an Issue body and open a Mission or Task (SKILL.md, "Write").
Read it before your first such write in a session; a note, a state and
closing are `coord guide write`, whose rules for a body and for a Task a
lead claimed hold here too.

## Edit a body

An Issue body is replaced by `coord body-set <issue> --body '<text>'`; it
refuses an empty body, edits only the body, and reads it back. With
`--if-hash <hash>`, the line `coord show '#N'` prints under its title, it
writes only over the body you read, and exits 3 when it changed since; a
Mission needs it. To change one part, `coord section-set <issue>
--section "<heading>" --body '<text>'` reads the body right before the
edit and replaces only that `## ` section; it refuses to untick a box the
body has ticked (exit 3) and stops on a heading that only resembles the
section (exit 2). `coord result-set` is the same for `## Result`. None of
them closes the Issue; close it separately, after the edit succeeded.

When a decision makes a title stale, change it: `coord title-set <issue>
--title '<title>'` replaces only the title and reads it back.

A Task's note, Result and close go in one write: `coord done <task>
--body '<Result>' [--key "<heading>" --note '<text>' [--decided-by
"…"]] [--reason not-planned]`. It checks that the number is a Task, the
Result and the claim before anything is written, then makes each as
`note`, `result-set` and `close` do. Run again after a stop, it finishes
the rest and posts no note twice; queued offline, it runs whole again
when sent. A `coord` older than 0.42.0 has no `done`: run the three.

## Open a Mission or Task

A new Mission or Task: `coord issue-new --title "<title>" --body-line
'<line>' … [--parent <mission>] [--label "<label>"]`. For what the human
asked you to remember that no Mission or Task holds, open one Issue
without a label, titled with its topic, and post the note there. It opens
the Issue only in a private repository (`COORD_ALLOW_PUBLIC` does not
apply), adds the labels and makes it a sub-issue of the parent, then
prints its number and URL. An open Issue with the same title and body
stands in for it, so running it again opens nothing and finishes the
labels; the same title with another body exits 3. A label must exist and
not be a state; set a state afterwards with `coord state`. When the link
to the parent fails, the Issue is open with no Mission, and the message
names the `coord desk-move <n> --parent <mission>` that finishes it. A
Mission holds at most 100 Tasks, closed ones included: under a full one
nothing is created, and the message says to open a successor Mission. A
successor Mission is the lead's or the human's decision, not yours: set
your Task to needs-decision with a note naming the full Mission (`coord
state`), and stop.
