# Read with a small budget

How to read Runs and comments without loading whole threads, and what the
marks and states in `coord`'s output mean (SKILL.md, "Read with a small
budget"). Read it before your first `coord digest`, `status` or `show`.

Run comments are often several kilobytes each. Do not load whole threads.

1. Across the repository: `coord digest` lists the items on the human's
   turn (`TURN`; `coord turn --with-notes` shows each with the note that
   set it), then
   Runs awaiting a result and recent results, one line each, with comment
   ids and sizes. It reads Issues
   only; pull requests are skipped. The awaiting list is always
   complete; `--since <date>` narrows only the results. `--per-issue` folds
   both into one line per Issue, and `--limit N` caps each list.
   `--active-since <date>` reads only the Issues with a comment since then
   and skips awaiting requests elsewhere; its last line says so.
2. One Issue: `coord status <issue>` gives one line per Run: state,
   status, actor, request/result sizes, and the authoritative result id.
3. Fetch only the comment you need: `coord show <comment-id>`. Read the header
   first; read the body only when the task needs its detail.
4. Read the Issue body (`coord show '#<issue>'`) when you need its goal and
   scope.
5. A file a comment or body shows is its description until you need the
   file itself: then `coord fetch` it (`coord guide files`).

## Marks

`status`, `digest` and `show` mark a comment written by someone other than
the token's user (`author:LOGIN`), posted through a GitHub App (`app:SLUG`),
or edited after posting (`edited`). `digest` marks only the request and
result rows it shows; `status` lists every marked comment on the Issue,
notes included. Check a marked comment on GitHub before you rely on it.

## States

States in `status`: `open` (request without result), `result`, `orphan`
(result without request), `note-only` (notes but no request or result),
`collision` (two requests share an id and the later one is not withdrawn yet),
and `result*N` (N results). With several results, the authoritative one is
the last in the `Supersedes:` chain, not the newest; `status` shows it, and
lists results off the chain separately. A status such as `~NAME` comes from
a pre-v1 comment the helper read best-effort; an actor such as `->codex` is
the worker the request names, shown while the Run has no result actor.
`status` also lists comments whose first line is in the `coord:` namespace but
is not a valid v1 marker; they belong to no Run.
