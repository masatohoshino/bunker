# Sync contract, version 1

The record `coord` keeps is a list of events. This page fixes that form, so
that another store can hold the same record: `coord export` prints it, and
`coord init --local --import FILE` reads it back. GitHub is one store; a
shared folder, a git repository or a hosted service would each be another
adapter that keeps the events as they are.

## The event row

`coord export` prints a JSON array of events; `coord export --jsonl` prints
the same events, one JSON object per line. Both are in the record's order
(its local `seq`, which the row does not carry). Each row has these fields,
in this order:

| Field | Value |
| --- | --- |
| `id` | The event's id: a ULID made by the writer (its time part is the time of the write), or an id derived from GitHub for something first seen there (`gh:issue:<node_id>:open`, `gh:issue:<node_id>@<updated_at>:<field>`, `gh:comment:<id>`, `gh:comment:<id>@<updated_at>`) |
| `item` | The item (a Mission, Task or other Issue) it belongs to: a ULID in a local record, `gh:issue:<node_id>` in a cache of GitHub |
| `kind` | One of the eight kinds below |
| `actor` | `<harness>@<cell>`, or `github:<login>` and `app:<slug>` for a write made on GitHub without an `Actor:` line, or, for a local write given none, this host's actor where `coord` can tell it (Claude Code, Codex), else `unknown` |
| `origin` | The `instance` of the record that wrote it (a ULID made by `init`), or `github` |
| `at` | UTC, RFC 3339 with `Z` and milliseconds; for display only, never for order |
| `data` | A JSON object, the payload of the kind; the only field a later encryption covers |
| `pending` | Present and `true` only for a write a cache still holds for GitHub; an import leaves such a row out |

| `kind` | `data` |
| --- | --- |
| `item.open` | `number`, `title`, `body`, `labels`, `state`, `kind` (`issue`, or `pr` for a pull request read from GitHub, which keeps only its number and state), `created_at`, `updated_at`, and `parent` (its number) for a Task; read from GitHub, also `node_id`, `state_reason` and `closed_at` |
| `item.edit` | what changed: `title`, `parent`, `number` (an Issue moved to another number), `labels` (the whole list), or `labels_add` and `labels_remove` |
| `body.revise` | `body`, and `base`, the event whose body it replaces |
| `note.add` | `id` (the comment's id in its store), `text` (the whole comment as posted, header lines included), `key` when keyed, `created_at`, `updated_at`, and GitHub's `login` and `app` when read from there |
| `note.edit` | `note` (the event id of the note), the new `text` and `updated_at`; written only when GitHub shows an edit |
| `state.set` | a `note.add` whose text has a `State:` line, plus `state`: `needs-decision`, `needs-action`, `waiting` or `clear` |
| `item.close` | `reason`: `completed` or `not_planned` |
| `item.reopen` | nothing |

Rows are never changed once written: a later event supersedes an earlier
one. The headers inside a note's `text` (`Actor:`, `State:`, `Decided-by:`,
`Supersedes:`, `Media:`) are read by `coord` when it builds its views, so a
change to how they are read rebuilds the views and leaves the events alone.

## The adapter

A store is reached through three operations:

- `Put(event)`: put if absent, by event id. Putting an event the store
  already holds changes nothing, so a retry is always safe.
- `ListSince(mark)`: the events after `mark`, and a new mark to pass next
  time. An empty mark lists everything.
- `Get(ref)`: one event by the reference the store gave it.

`init --local --import` is `Put` for every row of an export, in its order.
The GitHub adapter is the one that translates: `Put` posts an Issue or a
comment, or edits one; `ListSince` is `coord sync` with its marks per
stream (issues, comments, the page and its entries); `Get` reads one Issue or comment.

## Identity across stores

- An event a local record writes keeps its ULID in an export and in an
  import of it: the import holds the same events, ids and order. A move
  to GitHub keeps the Issue numbers, and the cache then names the events
  as it names any it reads there (below). The page, the entry folders and `media/` beside
  the record are files, copied with it.
- For GitHub, the identity shared by every cache is the comment id and the
  Issue's `node_id`, nothing else. A cache gives a change it reads on GitHub
  (an edit, a label) an id from when it looked, so two caches of one
  repository may hold different ids for it; the export of a cache is that
  cache's view, not a canonical log.
- An item's number is how people and text refer to it (`#12`). In a local
  record it is the largest number plus one, taken in the write; on GitHub it
  is the Issue number. `coord remote add github` moves a local record into
  an empty repository, where each Issue gets its local number.
