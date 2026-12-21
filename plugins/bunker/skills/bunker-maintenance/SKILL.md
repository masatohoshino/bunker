---
name: bunker-maintenance
description: "Creates, checks and repairs Bunker memory (the record of the human's work with their agents, on this machine or in a private GitHub repository), moves it to GitHub, and checks the host's bunker install. Use when the human, in their own words in any language, asks to set up, check, repair, share or move Bunker memory or to use it from a phone or another computer, or to remove its Claude Code rules, or says they updated bunker; when coord says bunker is new on this computer; and when coord, coord doctor or the lead digest says there is no Bunker memory, the repository does not exist, or it has no 🎯 mission label. Never for a yes to another question, or for reading or writing Missions, Tasks, notes or states (bunker-memory)."
allowed-tools: "Bash(${CLAUDE_PLUGIN_ROOT}/skills/bunker-memory/scripts/coord *) Bash(${CLAUDE_SKILL_DIR}/../bunker-memory/scripts/coord *)"
metadata:
  openclaw:
    requires:
      anyBins:
        - gh
        - curl
---

# Bunker maintenance

Bunker memory is a file on this machine or a private GitHub repository
of Missions, Tasks, state labels and the page, `BUNKER.md`. This skill
keeps its shape through `coord doctor`: `{baseDir}` is this skill's
directory, `<root>` the plugin's root `{baseDir}/../..`, and the helper
`{baseDir}/../bunker-memory/scripts/coord`. Run it by that full path, each
command alone, but in Codex by the `coord` path
`~/.codex/rules/bunker.rules` names (`$CODEX_HOME` if set), unquoted, once
that file names one, and in Claude Code by the path a `coord` line names
for bunker's own launchers, once one does.

`coord doctor [--repo OWNER/NAME]` only reads. It prints the record, then
a row per check:

- `ok`;
- `fix`: `--fix` would do it;
- `ask`: only the human can, and the row says what and where;
- `info`; a cell other than this computer's name is normal, not a
  difference to report.

`coord doctor --fix` does only what a `fix` row names; without `🎯
mission`, only on a new repository or one the human called theirs (setup
step 3).

The record is the repository the human named, else the one `coord`
resolves; doctor's first line names it; it goes as `--repo` after. To the human, call it Bunker memory; its full name goes in
commands and once in your first report.

## Setup

On "set up Bunker memory", or when `coord`, doctor or the lead digest says
there is none or it has no `🎯 mission`:

1. On Codex, step 6 first. Run `coord doctor`.
2. **None** (an `ask` row: "no Bunker memory" or "does not exist"):
   - On OpenClaw, which joins one, a repository the row says does not exist or cannot be read gets
     nothing: a grant may leave it out. Report it: check the name and the
     token's access, or create it from a host that creates one. With `gh`
     missing or not signed in, go on below.
   - Unless the human named a repository or asked for GitHub (to reach it
     from a phone or another machine), make it on this machine, asking
     nothing about where: `coord guide local`, Set up.
   - On GitHub, run this once, asking nothing (on Codex, tell the human to
     approve it): it makes an empty private
     repository with a fixed description, and every later step only adds
     to it (OPERATE §2). For an organization, use `orgs/OWNER/repos`.

     ```sh
     gh api user/repos -f name=NAME -F private=true -f description='Bunker memory: the record of my work with my agents.'
     ```

   - If the host or GitHub refuses it, do not retry: report the
     message, and give the human the same line, or
     GitHub's new-repository page with that name and description,
     **Private**, nothing added.
   - Run `coord doctor --repo OWNER/NAME` (its row ends "and empty: a new
     Bunker memory") and go on at step 4.
3. **Found, without `🎯 mission`, not new** (an `ask` row "is this your
   Bunker memory?"): ask the human that question, naming `OWNER/NAME`,
   and add nothing to it before their yes. On yes, run `coord doctor --repo OWNER/NAME --fix
   --add-mission-label` once (it creates only that label), then start
   setup again.
4. **Fix**: when doctor has `fix` rows, run `coord doctor --repo
   OWNER/NAME --fix` once, without asking, then `coord doctor --repo
   OWNER/NAME` again.
   **`--fix` runs at most once per setup**: whatever is left is the
   human's.
5. **Report** in one line what this setup created or added (the
   repository, labels, the page, `connector.md`, the Codex rules, also
   those written before a restart) and how to undo it: the human deletes
   the repository in its Settings, a label on the Labels page, a file in
   it, or `rules/bunker.rules` and `bunker` in Codex's home.
   When it added `connector.md`, a ChatGPT project holding it pasted
   takes the ChatGPT guide's one line instead, once. Then each `ask` row in
   plain words: what the human does and where.
6. **Host**: on Codex, follow `<root>/codex/bunker.rules` (after a
   write, say the check follows the restart); in Claude Code, `coord
   guide claude-code`.
7. When doctor is all ok, say Bunker memory is ready, named as doctor's
   first line does: the repository or the file's full path. When it is
   not `<login>/bunker-memory`, say that every agent needs its name
   (`COORD_REPO`, or a line in a ChatGPT project's instructions). Ask
   nothing about the actor: doctor's last `info` row names it, or the
   cell for one (OPERATE §9). On a host other than Claude Code and Codex,
   with none, settle it yourself as your product's name, lowercase, one
   word, `@` that cell (`openclaw@assist`); keep it in your host's memory,
   and report it; the human may name another cell. Last, on OpenClaw,
   `coord guide openclaw-setup`.

## A record on this machine only

To share it with a group or move it to GitHub, or when doctor names a
local record, run `coord guide local` first.

## Check

On "check Bunker memory", "I updated bunker", after the plugin was
updated, or when `coord` says bunker is new here. It writes
nothing.

1. On Codex, step 2 first; if the rules are not current, say a repair
   writes them, do step 3, and stop. `coord doctor`, then a report in
   plain words, with its times as it prints them, in this computer's local
   time: each `ask` row as setup step 5 says, and the `fix` rows as what a
   repair would add.
2. The host's install: on Codex, compare the rules as
   `<root>/codex/bunker.rules` says, and write nothing; in Claude Code,
   after an update, `coord guide claude-code`.
3. `coord guide changes [X]`, X from `coord`'s `(was X)` if any (an
   older `coord`: `<root>/CHANGELOG.md`): in a few lines, each "To move an existing instance" step, and whether
   `skills/bunker-memory/connector.md` changed. When it did, a repair
   brings Bunker memory's copy up to date (doctor's `fix` row); the human
   pastes it again only into a ChatGPT project that holds it pasted, and
   reinstalls it where another chat app keeps a copy.

## Repair

On "repair" or "fix Bunker memory", without asking again: on Codex,
setup step 6 first; then setup step 4 and 5. A
repository without `🎯 mission` goes through setup step 3 first.

## Never without the human

- Change a repository's visibility, or create a public one.
- Delete or rename anything: labels (GitHub's defaults too), files,
  repositories, Issues.
- Edit an existing label's color or description, an existing file (but
  an older `connector.md`, as doctor's `fix` row says) or an Issue body.
- Write or remove a host's permission rules, but by bunker's setup
  script (setup step 6); never edit a settings file yourself.
- Repair through a chat app that reaches GitHub only through a connector:
  there, the connector rules' Check reports, and the repair goes to a host
  that runs `coord`, or to the Labels page.

## Boundaries

- The record's content (Missions, Tasks, notes, states, Runs, the page)
  is the bunker-memory skill's; the lead and its digest, the lead
  skill's.
- No state is kept between sessions: every check reads the record.
