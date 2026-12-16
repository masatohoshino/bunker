# Runs: request, result, a worker without a result

How to post a Run request and its result, and how to close a Run whose
worker returned without one (SKILL.md, "Runs"). Read it before you post a
request or a result.

## Post a request

Give the body as one `--body-line '<line>'` per line (an empty line as
`--body-line ''`): the five header lines, an empty line, then the task:

```text
Worker: codex
Launch-from: <environment the Run is launched in>
Work-target: <repository or environment>
Authorized: <what the Run may do, one line>
Result-format: v1 result; Status plus at most five findings
```

Then `coord request <issue> --body-line 'Worker: codex' --body-line
'Launch-from: …' … --body-line '' --body-line '<task>'`. The helper allocates the next
Run id, adds the marker, posts, and reads the comment back. When another writer
took the same id at the same moment, the request with the lower comment id
keeps it:

- ours is lower: the post succeeds with a warning, and the other writer
  withdraws its duplicate;
- ours is later: the helper posts a note withdrawing our request
  (`Withdraws: <comment-id>`) and exits 3. Nothing was launched; run the same
  `coord request` again without `--run` to get the next free id;
- GitHub has not listed our request yet: the helper re-reads, then succeeds
  with a warning. Check `coord status <issue>`.

The helper keeps a request only after a delayed re-read, but a lagging listing
can still let both writers succeed. Whoever sees `collision` in `status` or
`digest` withdraws the later request: post a note for that Run with
`Withdraws: <later request id>` in its header, and launch neither
request until the collision is gone.

Exit 4, from `request` or `result`, means the comment was posted but the check
after it could not read the Issue. Do not post again; run
`coord status <issue>` first.

With plain `gh`, do the same by hand (`docs/OPERATE.md` §5).

Never quote a marker in a body. Describe the expected result in words.

## Post a result

Exactly one result per Run. Keep it compact: outcome and material findings;
bulky evidence stays in the target environment.

```sh
coord result <issue> <rNN> --body '<result>' --status COMPLETE \
  --actor '<harness>@<cell>' \
  --next "<one next action>"
```

`--actor` (or `COORD_ACTOR`) names your harness (claude-code, codex,
chatgpt, openclaw, human, …) and your cell: `claude-code@laptop`. Always
give the cell: this computer's name, which `coord` names when no actor is
set, unless the human gave this place another name (OPERATE §9).

`--status` is one of COMPLETE, PARTIAL, BLOCKED, FAILED, SUPERSEDED. A second
result for the same Run is refused unless `--supersedes <result id>` names the
authoritative result, the one it replaces. When another writer posted a result
for the same place at the same moment, the lower comment id holds it, and the
helper exits 3: ours stays as record and is not authoritative. Read
`coord status <issue>`; if ours should still stand, post it again superseding
the authoritative result.

If a post fails or its outcome is unclear, read before retrying. The helper
looks for the comment twice; when it is not listed, confirm on the Issue that
it is absent before posting again, because the listing can lag. Never post a
duplicate, and never edit or delete an earlier comment.

## When a worker returned without a result

Confirm with `coord status <issue>` that the Run is still `open`, then close it
explicitly: `--status FAILED` if it ran and did not finish, or
`--status SUPERSEDED` if it will not run as requested, with `--next` naming the
follow-up. A retry is a new Run.
