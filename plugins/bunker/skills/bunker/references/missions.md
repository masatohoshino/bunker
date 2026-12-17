# Open, edit and close Missions and Tasks

The lead's rules for a new Mission or Task, a body, and closing a Mission
(SKILL.md, "Write, record decisions"), on top of `coord guide issues`,
which says how to make each, and `coord guide write` and `coord guide
record`; `coord guide mission` says how they are written.

- A new Mission or Task: `coord issue-new --title "<title>" --body-line
  'v1 (YYYY-MM-DD)' --body-line '' --body-line '## Goal' --body-line
  '<line>' … --parent <mission>` (a Task) or `--label '🎯 mission'` (a
  Mission, which keeps that label), its sections as `coord guide
  mission` says. Never open them with a raw `gh` call. A Task's
  Constraints come from its Mission and the target repository's own
  instruction file (`AGENTS.md`, `CLAUDE.md`); a note in your host's
  memory about another repository is not a source.
- A Mission drafted from a topic Issue: open it and settle that Issue
  as `coord guide decisions` says ("Before a Mission").
- A new Mission or topic Issue goes on your desk: at one desk,
  `issue-new` adds its label from your `--desk`; at several, pass `--desk
  <the one your proposal named>` on that write. Plain and `--except`, it
  goes on no desk.
- A decision that changes a Mission: draft the new version and its
  revision comment; bump the version only after the human agrees. A bump
  that only writes down a decision already made needs no second
  agreement.
- A Mission holds at most 100 Tasks, closed ones included (GitHub's
  limit, which a record on this machine keeps too). From 80 the digest
  asks, under the Mission, whether the rest of the work still meets Done
  when: put that question to the human, and when the goal has grown,
  propose a successor Mission; at 100 it says the Mission has no place
  left. A worker brings a full Mission to you as a needs-decision. `coord
  desk-move <n> --parent <mission>`, which a failed link names, finishes
  the link and needs no word on desks.
- `coord body-set` replaces the whole body, so use it only for a new
  version of a body nobody else edits. A Mission's body, which another
  lead may edit, goes in three steps: `coord show '#N'` (the line that
  starts `--if-hash`), edit that body, then `coord body-set <N>
  --body-line '<line>' … --if-hash <hash>`. Exit 3 means it changed
  since: show it again and redo the edit on the new body.
- `coord section-set` keeps a Result or a ticked box elsewhere. When it
  refuses to untick a box (exit 3), read the section again and rebuild
  the text.
- Before closing a Mission, leave a few lines on it (`coord note
  <mission> --key "Evaluation"`): a verdict with evidence for each
  evaluation axis the Mission or its parent research names, and the
  cold-start check, whether a new session can say from the Mission body
  and its sub-issue list alone what it aims at, where it stands, what is
  decided next, and why. Give each of its decisions that still holds
  after it closes a line on the page, linking the decision's note; write
  no `decisions/` or `convention` entry. Then close it (`coord close`).
