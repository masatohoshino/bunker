# Publish to a public repository

What the lead does around a write to a public repository (opening an
Issue or pull request, pushing to a pull request's branch, editing its
body): SKILL.md, "Publish to a public repository".

bunker adds no gate to publishing. Whether a session may run a public
write, and whether the human is asked first, is decided by the host's
permission settings, the target repository's instructions, and the
publish gate the page's Settings name, when the human wrote one (OPERATE
§10): read it before a public write, and follow it. bunker's part is the record, and the hand-off when a host refuses a
worker's write (Claude Code refuses a background session's public write
even after the human approves it):

1. A worker whose public write the host refuses does not work around it.
   It prepares everything and stops before the write: the exact head, the
   final texts in files, a passing pre-publish check.
2. The lead reads what will be written and notes it on the Task. Build any
   body from a file and check that it is not empty (`test -s`, in a call
   of its own).
3. The lead runs the write under its own host's rules. Where the host
   asks the human first (an ask rule turns the command into a permission
   prompt, also in auto mode, and the prompt reaches the human wherever
   they are; the page's Settings say which commands have one), tell the human a prompt is coming, and run the write alone,
   in the form the rule names; the lead's turn waits while the prompt is
   open. Where the host refuses the write to the lead too, give the human
   the exact command line: prefixed with `!` in a lead with a terminal,
   so it runs in the lead's session as their own action; in a server, to
   run from a terminal on the host.
4. The lead sees only what the command printed. Confirm the result on
   GitHub (head, body, numbers), note on the Task what was written, then
   tell the worker to finish the follow-up checks.
