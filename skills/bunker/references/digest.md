# What the lead digest prints

What each part of `scripts/lead-digest` means (SKILL.md, "Start or take
over", steps 1 and 2).

It reads Bunker memory only through `coord`, so it runs in a cloud session
and on a local record too; it reads coord's cache, so a comment deleted on
GitHub stays until `coord sync --full` (or `--issue N`). It prints in one
screen:

- warnings: a Task with more than 20 comments, an Issue with two state
  labels, a closed Issue that still has one, an Issue that asked for a
  decision with none recorded since but has lost its `🙋 needs decision`
  label, a public repository (unless `COORD_ALLOW_PUBLIC` names it), an
  open Issue with comments by another author, through a GitHub App, or
  edited (check those on GitHub before acting on them), and a live
  session waiting on a permission prompt;
- `== Desks`, once a desk label or holder record exists: a table of
  each desk (and `no desk`), its lead (✅ you, another lead's
  `<harness>@<cell>`, — none), ✅ when an open Mission is there, or 🙋
  when the desk was left and an item there waits on the human, and its
  last change (an age, or a date after a week); yours first, then
  another lead's, then none;
- the Preferences section of the page, `BUNKER.md`, as it stands,
  each line indented by four spaces so that no line of the page can pass
  for a line of the digest, or a line saying the page is missing or has
  no such section yet (then `coord doctor` names the next step). They
  shape how you work and report; none widens what a launch allows;
- the Settings section of the page in the same form, when it has lines:
  the workers' permission mode, the model table and a proof drop are
  there (`coord guide launch`);
- the human's turn (🙋 and ✋), oldest first, each with the heading of the
  note that set it (without one, the latest comment that is not a
  `Session` note);
- `⏳ waiting` items whose date has come, or that name none;
- every change to the page in the last 90 days, read from its commits on
  GitHub: when, who (with the co-authors the commit names) and the lines
  added (`+`) and removed (`-`), back to the commit that made the file the
  page by adding its three section headings and removing none of them,
  of which only the added lines are shown (older commits changed the
  page from before its three sections). 90 days is `coord context-check`'s age
  for a line: a line not changed within them carries an older date, which
  `context-check` reports for the human to confirm, so every line on the
  page is either shown here or reported there. A session launched for a
  Task does not change the page, so show the human any change they did
  not make with you. On a local record, the lines `coord page-line`
  added or changed, from the notes it left (an edit of the page file by
  hand shows nowhere);
- Missions ready to close (no state, every Task closed);
- the flow: the open Issues that are not Missions by whose turn it is
  (the agent's, the human's, `⏳ waiting`), each count with the median
  and longest time in that state, how many of the agent's have a live
  session, and the lead time (open to close) of the completed among the
  last ten closed;
- Missions with version, Task progress and state, open Tasks, and Issues
  with neither a parent nor `🎯 mission`, each with its count of comments
  (notes among them). A Mission with 80 Tasks or more, closed ones
  included, has a second line with that count of 100 and a question for
  you: can the rest of the work still meet Done when, and if the goal has
  grown, a successor Mission (record.md); at 100 the line says the
  Mission has no place left. An open Task a lead has
  claimed has a second line, `claimed by <id> since <time>`; a session's
  id shows as `<actor>/<first 8 of the session id> (<label>)`, the label
  the host shows for it now. When it is a Claude Code session of this
  computer and configuration directory, the line adds `its session is not
  live here` if the session list does not show it live (the next claim or
  gated write through `lead-coord` from a lead here takes it over), or
  `its session runs in N processes` if it shows it more than once: tell
  the human, who stops all but one. With `--missions 12,30` it shows only
  those Missions and their Tasks, and one line `other Missions: N`. With
  `--desk <a,b>` it shows only the items on those of the desks named that
  you hold (pass `--lead self`, in OpenClaw your session key, so it
  knows which are yours), and `--except <a,b>` all but those desks'
  items. A Task claimed by you stays in, and one another lead claimed
  stays out of your turn unless its claim says `its session is not live
  here`. It warns when your id is not known, when you
  hold none of the desks named, when a desk named has no holder record,
  was left, or `went to` another lead (record.md, "Desks"), and when an
  item has two desks. Open
  Tasks come in groups, each by number: yours (claimed by this session),
  then another lead's, then the free ones, those a `Cell:` line in their
  Constraints aims at this cell first, then those with none, then those
  aimed at another cell, under a `Cell: <cell>` line: leave those to a
  lead of that cell unless the human says otherwise. A lead whose host
  gives no session id (OpenClaw) sees its own claims among another
  lead's. A
  warning names claims it could not read, and one `claim on closed #N`
  names a claim left on a Task closed on the web, with the release to
  run;
- the local sessions that a Session note in the repository names
  (`coord guide launch`, "Right after launch"; the others are only
  counted), from each host found on this machine: Claude Code's
  (`claude agents --json`) and OpenClaw's (`openclaw sessions --all-agents
  --json --limit all`, the session key as id and the label as name).
  It flags sessions whose Task is closed and open Tasks with no state (the
  agent's turn) and no named session; that list is left out when a host
  here could not be read, and the line before the sessions names it. An
  open Task claimed by a lead of another cell shows on one `held by other
  cells` line instead; the age there is no ground for a takeover
  (OPERATE §1, Hold).
  A Claude Code session with no live process shows as `exited`, whatever
  state it last had. An OpenClaw session shows how its last run ended
  (`last run done`, say), or `no run ended` while its first or a new run
  goes on, and also after a crash, which records no status: it does not
  prove a run goes on, so read the Task's latest note. Sessions on other machines are not in it; in Claude Code,
  check them with `ListAgents` and their Tasks.

With `--brief` it prints only the 🐾 rule, the warnings about whom to trust (a public
or moved record, comments by someone else), the desk warnings,
`== Desks`, the Preferences, the human's turn and the `⏳ waiting`
items that are due, and reads only what those need: what a lead reads
again after a compaction or a resume.

## Read the note that set a state

`coord turn` lists the human's turn, each item with `show note <id>`, the note
that set its state; show that note (an item without one had its label set
by hand: read its latest comment in `coord show '#N' --json`). A local
record takes no `--repo`:

```sh
coord turn --repo OWNER/NAME
coord show <id> --repo OWNER/NAME
```
