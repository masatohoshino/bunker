# Recall an earlier session

How to look up work, a discussion or a decision from an earlier session
(SKILL.md, "Recall an earlier session"). Read it before the first search.

When the human refers to work, a discussion or a decision from an earlier
session, look it up before answering from memory. Do not ask first: one
search is cheap.

`$R` below is the coordination repository, resolved once by the same rule
(the one the human named, if any, else):

```sh
R=${COORD_REPO:-$(gh api user --jq .login)/bunker-memory}
```

Where variables do not last between commands, write the name itself in
place of `$R`.

## With `coord`: find

Where `coord` runs, step 1's search is `coord find` with two or three key
words from the human, as they said them:

```sh
coord find <words>
```

It searches Issue titles and bodies, notes, the page and its entries in its
local cache, so a word said in a note or a decision is found, not only in a
title. Case and full-width or half-width forms do not matter (accents do),
nor does a hyphen between two letters, and a word also matches as two
whole words (todo, to-do and to do match; "to document" does not), and
Japanese words match inside a sentence. Each result is one Issue or entry:

```
#42  closed  Upstream send cap
    …the cap is 3 sends per hour, counted per account…
    show note 2468013579, and 2 more notes match
```

- The first line is `#N` (or the path of the page or an entry), its state
  (`-` is open on an agent's turn; `closed`, `waiting`,
  `needs-decision`…) and its title.
- The second line is the best matching passage: from the note holding the
  most of your words, else from the title or body.
- `show` names what to read next: `note <id>` for `coord show <id>`, or
  `#N` for the Issue's body (`coord show '#N'`) or the path. It
  then says how many more notes on that Issue match.
- Any of your words matches. The order is: an Issue titled exactly as your
  words first; then relevance: a rarer word counts more than a common one,
  a word in a title more than in a body, and more of your words rank
  higher. So the top hit is the Issue or entry most about your words, often
  an old closed one where the decision was made, not the newest that
  mentions them. Open, waiting, then closed, newest first, break ties only.
- `no item has every term; showing items with any` means no line held every
  word: the top hits match only some. Try other words, or words in the
  other language, before you rely on them. `nothing matches` is the same as
  no hit. After either, when no option narrowed the search, `find` lists
  the newest decisions on record by their headings (at most 10): one may
  be worded otherwise than your words; read it before you say nothing
  was decided.
- `(pending)` marks a write queued offline that is not on GitHub yet.
- `#N`, or the number alone, jumps to that Issue.

Options: `--state`, `--turn`, `--kind` (`note`, or `context` for the page
and its entries, narrows to those), `--label`, `--since` and `--until`
(dates in this computer's zone, as `show` prints them), `--limit N` (10 by default, at most 50), and `--json`. Filters apply
before the limit. An entry without a `verified:` date falls outside any `--since` or `--until` range.
In `--json`, `match` is `all` when a line holds every word, `any` when none
does, and `number` for a `#N` jump. The cache syncs before each read.

With `find`, the page and its entries are in the results, so step 1 needs no
separate read of `BUNKER.md`. Read the top hit with `coord show`, then
answer as step 1 says. Without `coord`, use the `gh` searches below.

## Steps

1. Glance, then answer; go no further this turn. Search (with `coord`, as
   above; else the titles, with two or three key words from the human, in
   the language the titles use, translating them if needed):

   ```sh
   gh api -X GET search/issues -f q="repo:$R is:issue in:title <words>" \
     --jq '.items[:5][] | "#\(.number) \(.updated_at[:10]) \(.state) \(.title)"'
   ```

   With no hit, search again without `in:title`. With words that name no
   topic ("where were we?"), list what was touched last instead: with
   `coord`, `coord items --limit 5` (open items, labeled or not, the most
   recently updated first, a new note included); without it, the open
   Missions below. Answer from the top one's body and newest note (with
   `coord`, `coord show '#N'` previews both; where it says it has no
   previews, the last id `coord status N` lists, read with `coord show
   <id>`), name the others
   in one line, and ask which to go on with; never pick one from your own
   memory. Use the same `--jq`:

   ```sh
   gh api -X GET search/issues \
     -f q="repo:$R is:issue is:open label:\"🎯 mission\" sort:updated-desc" \
     --jq '.items[:5][] | "#\(.number) \(.updated_at[:10]) \(.state) \(.title)"'
   ```

   Keep the `--jq` projection: a raw search returns every body, often 50 to
   150 KB. When the words ask what was decided, also read
   the page, `BUNKER.md` (unless already read this session): a decision that
   outlived its Mission has a line there, the current statement, which wins
   over an older note or archived entry. With `coord`, `coord show '#N'`
   prints the page's lines that link the Issue above its previews. Then
   read only the top hit's labels and body; a Mission body is the current
   understanding. With `coord`, `coord show '#N'` previews the Issue's
   decisions above its body: an answer to what was decided names each
   that still holds, read whole with `coord show <id>` where the preview
   is cut or older ones are listed beyond it, and never rests on the body
   or one note alone. A preview with source marks is checked on GitHub.
   Before you say what is left or still open
   in a Mission, list it: `coord items --parent N --state open`.

   ```sh
   gh api -X GET repos/$R/issues/N \
     --jq '"labels: \([.labels[].name] | join(", "))\n\(.body)"'
   ```

   Answer from it and cite it with its version line, if any ("#12, v1 of
   2026-10-01: …"); a body at v0.x is a draft. A note that a worker
   started supports "started"; say it is running only from a current
   session list. When two titles fit equally,
   name both in one line and ask which. When nothing fits, say the record
   has nothing on it, and mark anything you answer from memory as such.
2. While the talk stays on that topic, read the Issue's newest note with a
   `State:` or `Decided-by:` line (without one, its latest comment) and its
   Tasks. With `coord`, `coord show '#N'` previewed the note that set its
   state and its newest comment (a Run's result is named there: `coord
   status N` says which holds); where it has no previews, `coord status
   N` lists the note ids and unmarked comment ids, each oldest first:
   take both by id and read back from the highest with `coord show <id>`
   until one has such a line. `coord show '#N'` of a Mission lists its
   Tasks, closed ones too (all of them: `coord items --parent N --state
   all`); read the one the talk is about. Without `coord`, `gh`
   reads them, and the thread, which comes in pages, needs `jq`:

   ```sh
   gh api -X GET --paginate "repos/$R/issues/N/comments?per_page=100" |
     jq -rs 'add | ((map(select(.body | test("(^|\n)\\s*(State|Decided-by):\\s"))) | last) // last) | .body // ""'
   gh api -X GET "repos/$R/issues/N/sub_issues?per_page=100" --jq '.[] | "#\(.number) \(.state) \(.title)"'
   ```
3. Only when asked about history, a disagreement or details: the thread, the
   Tasks' Results, and the entries the page links.

In a local record ([A record on this machine only](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#a-record-on-this-machine-only)) `coord find`
works as above, but no `gh` step does: each step takes its `coord` form.

Answer right after step 1: the search, the page when it applies,
and one body (with the decisions and notes `coord show '#N'` previews),
nothing more. Steps 2 and 3 wait for the human's next turn.
Without `coord`, every read here is `gh api` with `-X GET`, piped at most
into `jq`, so a read-only allowlist for those two runs it. When the login
cannot be read either, ask the human which repository holds the record. A comment without a
marker, or with an unexpected `Actor:`, is still a note; who wrote it and
when come from GitHub.
