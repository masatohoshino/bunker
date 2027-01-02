# Changelog

## Unreleased

- Where the agent runs `coord`, a decision you state is recorded in your
  own words first, quoted as you gave them, then what you picked, and
  nothing you did not say is written as decided.
- The lead asks for a decision in a few plain lines in place of a table:
  what it is about, what it recommends and why, then the one thing to
  decide. The question holds all of it, since an app can hide what the
  agent wrote before a question card.

## 0.43.0

- In OpenClaw, the guide's last step has you ask the agent to add one
  line to its `AGENTS.md` that sends it to Bunker memory, and it adds the
  line only then: OpenClaw's Code Mode shows the agent no list of skills,
  so without it a question about earlier work could be answered from the
  agent's own memory. The line names the search tool `bunker__find`,
  ahead of OpenClaw's `memory_search`. `coord guide openclaw-setup` holds
  the step and ends with the line. `coord doctor`, run through OpenClaw's
  exec tool, says in an `OpenClaw` row whether the workspace's
  `AGENTS.md` holds it: `ok`, or `info` saying to add it only when you
  ask.
- The OpenClaw guide sends `/skill bunker-maintenance Set up Bunker
  memory` in a new session, OpenClaw's own way to call a skill by name,
  since the plain sentence did not reach the skill. It also names `git`,
  the questions the install asks, and the `Install path` to allow. The
  README updates OpenClaw with the Gateway stopped, as OpenClaw requires,
  and removes the agent's line and the allowlist entries with the plugin.
- The search tool (`find`, bunker's MCP server), where this machine keeps
  no record, now says to load the bunker-maintenance skill and that
  signing in to GitHub is the human's step. It said to sign `gh` in or run
  `coord init --local`, and an agent reading it started a sign-in itself.

## 0.42.1

- `coord show '#N'` prints the page's lines that come from the item on a
  record on GitHub too. A page line there links its source by address,
  `[note](https://github.com/OWNER/NAME/issues/12#issuecomment-345)`, as
  `coord guide page` writes it, and `show` looked only for the `[#N](`
  link that `page-line` writes on a local record, so it printed none of
  them. Now a line also counts when it links
  `https://github.com/OWNER/NAME/issues/N`, alone or with an anchor,
  where OWNER/NAME is the name the record was read by or, after a
  rename, the one GitHub gives (case ignored) and the number ends at
  `N`. Another number, `/issues/Ndraft` and another repository's Issue
  do not count. The `[#N](` link counts as before, whatever it points
  to. A number written with leading zeros finds the same item.
- `coord title-set <issue> --title T` replaces an Issue's title, so a
  title a later decision made stale can follow it, on GitHub and on a
  record on this machine alike. It changes the title alone and reads it
  back (exit 1 when it does not read back), writes nothing when the title
  already reads so, and refuses an empty title, a mention and a pull
  request. A Task a lead claimed refuses it from other sessions, and
  GitHub out of reach queues it, as `body-set`; the record keeps the
  change as an `item.edit` event with its actor.

## 0.42.0

- `coord` stays fast as the record grows. An item's child count, the
  `#N` parents and links a sync or a write resolves, the newest
  decisions and a local record's comment ids are looked up through
  indexes, and `items --json` and `lead-digest` count every item's
  children in one query. On a record of 880 Issues a sync or a write
  spends about 2 ms instead of 165 ms resolving links; on one ten times
  that size, a note in a local record takes 0.04 s instead of 17 s, and
  `items --json` 0.2 s instead of 2.6 s. The first run of this version
  adds the indexes to the existing cache or local record (under a second
  at ten times the size, about 0.2 MB at the real size). Every output
  stays the same.
- A write to a long thread no longer writes every note of it again. A
  write or a sync rewrites the Issue's own row and links, and only the
  notes it added or changed; an edit, a deletion or a rebuild still
  rewrites them all, and the result is the same as rewriting them all.
  In a local record of 880 Issues, on a Task of 2,000 notes, a note took
  0.36 s instead of 2.5 s, a state 0.69 s instead of 2.9 s and a close
  0.37 s instead of 3.8 s; on one of 500 notes 0.1 to 0.2 s instead of
  0.7 to 0.9 s; ten times that record gave the same. Short threads,
  searches, `show` and `items` take the same time. Nothing in the file
  changes. An Issue that is its own parent keeps itself as its parent
  after a write queued offline, as a rebuild gives it, and of two notes
  written at the same second `find` shows the one with the lower comment
  id, whatever order they arrived in.
- The cache and a local record are smaller, and no WAL file stays
  beside them between commands. A note's text that the event adding it
  holds is kept there once, each `coord` closes the file as it ends,
  and the search index is merged once after a full rebuild. The first
  run of this version changes the existing file in place and compacts it
  once: on a record of 880 Issues, 177 MB with a 31 MB WAL became 149 MB
  with none, in 1.5 s; at ten times that size, 1.67 GB became 1.44 GB
  in 12 s, while other commands waited instead of failing. That run
  needs about twice the file's size free on disk for a moment; when it
  fails, the file stays as it was and a command a day later compacts it.
  In a local
  record of 880 Issues a short note, a state or a close then took 0.03
  to 0.05 s instead of about 0.3 s; searches, `show` and `items` print
  the same as before, as fast.
- Update bunker in every agent on the computer to this version
  together: they share the cache and the record, and once this version has run, 0.41.1 and older stop on that
  file with `written by a newer coord; update bunker` and write nothing.
  To go back to an older version: delete a cache once `coord doctor`
  lists no queued write, and the older `coord` builds it again from
  GitHub; in a local record, set `derived_version` in its `meta` table
  to 0 with any SQLite tool, and the older `coord` rebuilds what it
  derives from the record (8 s at 880 Issues). This version changes the
  file again at its next run.
- `coord claims` and `lead-digest` are faster: the cache keeps what each
  claim's, desk holder's and page change's commit says by its SHA, so
  they read from GitHub only the lists (live, every time) and the commits
  not kept yet, in parallel and beside the repository check and the sync.
  On a record of about 880 items, with the indexes above,
  `lead-digest --brief` took 5.8 s and now 1.1 s, the full digest 10.7 s
  and now 1.1 s, and `coord claims` 5.6 s and now 1.0 s. The output is
  the same. A write's check still reads the claim live.
- A read that syncs runs the repository check beside the sync; its
  warnings and refusals are the same, and come first. One `coord` runs at
  most 32 `gh` calls at once.
- The procedures are split by use, so an agent reads less before a write
  and no rule is left out. `coord guide` has five new topics: `issues`
  (a body or a new Issue, out of `write`), and for the lead `decisions`,
  `missions`, `desks` and `claim`, out of `record`. Before a note, a
  state or a close a lead reads `write` and `record`, 7.9 KB instead of
  22 KB; a worker reads `write`, 4.7 KB instead of 7.1 KB; a lead's
  start (its skill, `desks` and `digest`) is 19.6 KB instead of 37.5 KB.
  A decision adds `decisions`, and a new Mission or Task, a body or
  closing a Mission adds `missions` and `issues`. When a `coord` older
  than the skills lacks a topic, the skills say to read its file,
  `references/<topic>.md`, instead.
- `coord done <task>` finishes a Task in one command: the note that says
  why (`--key` with `--note`, `--note-line` or `--note-file`, and
  `--decided-by` for a decision), the Result (`--body`, `--body-line` or
  `--body-file`) and the close (`--reason`), each as `note`, `result-set`
  and `close` make it. Before anything is written it checks, once, the
  repository, that the number is a Task (a Mission or an Issue with no
  Mission is refused), the note, the Result and its section, and the
  Task's claim, with `--lead`, `--desk` and `--except` as on any write.
  Options it does not read are refused. Run again after a stop, it
  finishes the rest: the note is not posted twice, even under comments
  posted since, and a Task closed with that Result gets only a note the
  thread does not hold. When GitHub cannot be reached, the whole command
  is queued once (exit 5), and the push runs it again with every check:
  it writes nothing a `done` would refuse then, and a refusal stops all
  of it. A push that loses GitHub partway through keeps it queued as it
  was, ahead of the writes queued after it, and `coord status` lists it
  as `done`. Where the three commands made 18 `gh` calls on a claimed
  Task (15 on one with no claim), it makes 14 (12). The skills close a
  Task with it.
- A note or body whose text is refused (an @mention, a marker, or no
  text) is named as `--body` or `--note`, as it was given, instead of
  the path of a temporary file.
- `coord turn --with-notes` reads the human's turn in one command: under
  each item's `show note <id>` line, the text of the note that set its
  state, without its marker and `State:` line, indented eight spaces so
  no line of it passes for one of `turn`'s, with `show`'s source marks on
  that line; a note with no other text says so.
  Any line break (VT, FF, NEL, LS, PS too) starts an indented line, and
  any other control character but a tab shows as U+FFFD. The notes share
  what the list leaves of 10,000 bytes and 250 lines (Codex keeps 10 KiB
  and 256 lines of a command's output); a cut note is followed by the
  command that reads it whole, a list that leaves no room prints alone
  with a line saying so, and an item with no note that set its state
  names its latest comment. On a record of 888 Issues with 10 items on
  the human's turn, `turn` and ten `show`s took 11 commands, 18 `gh`
  calls and 1.3 s; `turn --with-notes` takes one, 9 and 0.9 s. Without
  the option `turn` prints the same as before. The lead's digest
  procedure reads the turn with it.

## 0.41.1

- Each skill's front matter is written in plain YAML lines (`metadata`
  as indented lines, values with quotes or braces in double quotes), so
  the Agent Skills reference validator reads it; the hosts read the same
  values as before.

## 0.41.0

- The plugin moved into `plugins/bunker` of its repository, and the
  marketplace names it there; the marketplace, the plugin's name and
  every command stay the same. Claude Code, Codex and OpenClaw update
  as before, and the copy each installs holds only the files the plugin
  runs or reads. Claude Code keeps the replaced 0.40.0 copy (about
  45 MB) for 14 days, as after every update. Claude Code 2.1.75 or older
  does not load this version (its manifest names an icon and the hosts
  bunker reaches): update Claude Code first.
- Hermes Agent: clone bunker again once. [The README's
  Update](https://github.com/masatohoshino/bunker/blob/main/README.md#update)
  gives the sentence to send Hermes: it deletes `~/bunker`, clones it
  again, and replaces `~/bunker/skills` with
  `~/bunker/plugins/bunker/skills` in `skills.external_dirs` of
  `~/.hermes/config.yaml`. It has Hermes edit that file: `hermes config
  set` would store the list as text, and Hermes would then load no
  skills from those folders.
- `coord`'s program: each run marks its version used, and a download of
  a new version removes each other version that no agent on the computer
  ran for 14 days. A binary from before the marks gets one at the first
  such download and goes at the first download more than 14 days later;
  an agent still on 0.40.0 or older, which marks nothing, then downloads
  its version again, and can again after a later removal, until it is
  updated. In a data folder shared with a group, every member's run
  renews the marks. The plugin carries the checksums of the release it
  was built with (`coord.sha256`), and a download whose release checksum
  differs from it installs nothing.
- Claude Code: right after an update, a compaction or a resume no longer
  waits on a download either: a lead reads that lead-digest could not
  read the record, and running it again downloads `coord`.
- How Missions and Tasks are written moved into the plugin's README,
  where `coord guide mission` reads it.
- The README, and the plugin's own README that a plugin directory
  shows, say what bunker runs, fetches, writes and reaches on your
  computer. The plugin's manifests name its icon and the GitHub hosts it
  reaches, and Codex's overlay its version.

## 0.40.0

- Update bunker in every agent on a computer together. Once 0.40.0 has
  run there, it has rebuilt the cache's search column (derived version
  4), and an older bunker stops with `written by a newer coord; update
  bunker`, writing nothing, until it is updated. Nothing is lost: a
  cache of a record on GitHub can still be deleted and rebuilt, but a
  record kept on this machine cannot go back to 0.39.
- `coord find` takes a word written whole, with a hyphen or as two words
  as one word: todo, to-do and to do find one another, and so do setup
  and set up. A hyphen between two letters is ignored, and a query word
  of four characters or more also matches as two whole words with one
  space between them, each two characters or more, with no letter or
  digit just before or after them (todo does not find "how to document");
  a hyphen at a query word's start or end that touches a letter is
  ignored too, so bunker- still finds bunker-memory.
  The cache rebuilds its search column once (derived version 4).
- `coord show '#N'` of a Mission lists its Tasks, closed ones too: open
  ones by number, then closed ones, the last changed first; past ten
  lines, the rest as numbers on one line. Read from GitHub directly
  (before the first sync, or when the cache cannot be used), it reads
  them there, or says `tasks not read`.
- `coord show '#N'` of an open Task a lead claimed says who holds it and
  since when (`claimed by <lead> since <time>: that session holds this
  Task`), and one whose claim it could not read (`--no-sync`, offline, an
  error from GitHub) says `claim not read (<why>)`, read from the cache
  or from GitHub directly alike. A Mission, never claimed, is not looked
  up.
- Times `coord` prints for a reader are this computer's local time to
  the minute with its offset and their age, `2026-12-16 02:03 +09:00, 1
  min ago`, where they
  were UTC (`2026-12-15T17:03Z`) or a date alone: `show`'s previews,
  `claims`, the refusal of a write to a claimed Task or a desk, the
  claim and desk messages, the cache's sync time ("as of", and `coord
  doctor`'s cache row, which printed it to the second), and the lead
  digest's `claimed by` lines and page changes. `--json`, `export` and
  what is written into the record keep UTC. A note quotes such a time
  without its age (`coord guide write`). `coord find --since` and
  `--until` take dates in the same zone: a date runs from local midnight
  to the next, where it was a UTC date.
- The bunker-memory skill and OPERATE §1 say to ask the human before
  changing files for a Task another session holds, whether or not it
  still runs, unless that is the session's own lead (the one that
  launched it, or resumed it after a takeover) or a lead takes the Task
  over as before; `coord guide write` holds the exceptions. They also say
  to ask before building on a choice between options that is the
  human's when neither the request, the human nor a lead under their
  delegation made it: a proposal or an agent's own pick is not a
  decision. A fact in the record (a measurement, a correction, a result)
  is no such choice: the agent acts on the latest and says which.
- The Claude Code setup guides name "Yes, I trust this folder" at Claude
  Code's folder trust prompt, whose first choice exits; the guides and
  the setup reply say what declining bunker's permission rules brings:
  Claude Code asks before each bunker command, in every session.

## 0.39.2

- A release carries bunker's `LICENSE` beside `THIRD_PARTY_NOTICES`:
  `tools/build-coord` copies both into `dist/`.
- `THIRD_PARTY_NOTICES` is complete for what the `coord` binaries link:
  it opens with that list, adds the notices Go's own source carries for
  its Inferno-derived `memmove`, its Sun (FreeBSD msun) math routines and
  its Cephes math routines, names Go's vendored `dnsmessage`, adds the
  Unicode License v3 for the Unicode 17.0.0 and CLDR 32 data in
  `golang.org/x/text`'s tables, and labels the copied `modernc.org/sqlite`
  inventory as that module's own.
- The README's License section says what the MIT License covers (bunker's
  code, documents, pictures and film, as far as the author holds rights
  in them; some pictures are generated) and what it does not (other
  products' screenshots, names and marks); bunker is independent of them.
- The Claude and Codex desktop setup screenshots no longer show other
  products' icons (GitHub, Gmail, Google Calendar, Canva); the steps are
  unchanged.

## 0.39.1

- The documents match what 0.39.0 does: the README, the setup and sync
  guides, the reference and the skills' references were checked against
  the program and corrected where they said something else (among them
  the Hermes removal step, a local record's history, what `find` matches,
  the data a move or an export carries, and the Windows checks).
- `coord help` and `coord`'s messages say what the program does: a
  `--file` path with a space or a parenthesis is linked in angle
  brackets; `issue-new --parent` and `page-line --key` are in their
  lists; a worker that is asked to go on after a refusal takes the lead
  from `coord claims`; a desk refusal's `coord desk-take` hint carries
  the `--lead` it needs; a bare `coord init` names `--local` and
  `--github OWNER/NAME`; and an import refused for a byte order mark
  names a Windows command that runs (Git Bash's `>`, from PowerShell).
- CONTRIBUTING's "What is supported" says how far each agent and system
  is checked today (Main, Tested, Best effort; Linux, macOS and Windows);
  VISION says bunker is for every agent you use, and the README points
  there instead of marking apps as a trial or being verified.

## 0.39.0

- On Windows, `claude/setup` writes bunker's Claude Code launchers and
  rules, as on Linux and macOS: after the turn that loaded a skill,
  bunker's commands run without asking, and a worker the lead starts no
  longer stops at its first `coord` command. The rules name the launchers
  in forward slashes, as the Bash tool runs them, and `coord` points an
  agent at them in the Bash tool. A configuration folder whose path has
  letters outside ASCII, such as a Japanese account name, gets them too.
  Setup reads the owner and access list of every folder and file the
  launchers run, and of the folders above them up to your user folder,
  and refuses when another account could change one; `coord doctor`
  checks the same. Managed settings in `C:\Program Files\ClaudeCode`
  that allow only their own rules are read, and a settings file starting
  with a byte order mark is accepted and keeps it.
- On every system, the launchers take `coord`'s program from the bunker
  folder setup checked, whatever `BUNKER_DIR` says later, so a project's
  settings cannot point them at a program of its own; `BUNKER_DIR` still
  names the record; `coord doctor` shows the rules as stale until setup
  runs again.
- Codex's `find` tool ends a search with hits with one line on 🐾: a
  Codex reply that rested on `find` alone, with no skill loaded, carried
  no mark. The bunker-memory skill names the mark's code point beside it
  (U+1F43E), since Windows PowerShell reads the skill in the console's
  code page and showed the agent another character, and it then chose
  another emoji.
- In a record on this machine, a new Issue, a body change or a close
  written without an actor keeps this host's actor instead of `unknown`.
  The lead's launch prompt gives the worker its own actor (its harness
  and this computer's name), so its first write needs no refusal to
  learn it.
- `coord show 'note N'`, quoted as one word, reads that note, as `coord
  show note N` already did: `find` and `turn` print `show note N`.
- The README has a Remove section beside Update, says the lead writes a
  Task's Result when it closes it, and puts the line for Hermes Agent and
  chat apps after the three steps of 2. Use. The Codex terminal guide
  starts Codex in a trusted Git repository, where it can ask to write
  bunker's rules; the Claude Code terminal guide adds one line on Claude
  Code's own questions. Codex setup names its rules and how to remove
  them also after the restart. `coord guide local` says setup creates
  `local-default.db`.
- The offer of Claude Code's standing rules is shorter, and links the
  full list. `coord guide claude-code` quotes the setup and remove
  commands, and says before setup is offered when the configuration
  folder's path has a space or another character no rule can name.
- To move an existing instance: in Claude Code on Linux and macOS, where
  bunker's rules are set up, tell the agent "I updated bunker": its check
  offers setup again, which writes the new launchers. Until then the old
  launchers keep running as before, and `coord` says to run setup again.
  In Claude Code on Windows, tell the agent "I updated bunker" too: its
  check offers the rules, which setup now writes there. Elsewhere,
  nothing to do.

## 0.38.0

- `coord` hands out the actor single-quoted (`--actor 'codex@pc'`): at the
  end of `coord guide`, in the refusal of a write without one, in `coord
  doctor` and in the lead digest. Codex on Windows matches no rule on a
  command with a bare word holding `@`, so a note written with the actor
  as `coord` printed it asked for approval every time, and `codex exec`
  rejected it. A `COORD_ACTOR` that writes refuse is no longer handed out
  as yours; the guide names this host's actor instead.
- The output of `coord show '#N'` changed. It prints the page's lines
  that link the Issue, the current statement over an older note, and
  previews the Issue's decisions instead of printing their first lines,
  then the note that set its current state and its newest comment: each
  once, with its source marks, up to 600 characters of heading and text,
  cut on a line outside a code fence and followed by the `coord show
  <id>` that reads the rest. Older decisions beyond the newest 20 are
  listed by id; a Run's request or result is named, not quoted. A
  session that checked the record before new work read each note on its
  own after `show`: the first reply took 7 to 9 tool calls, now about 3.
  Read from GitHub before the cache has synced, `show` says it has no
  previews.
- The bunker-memory skill checks for decisions before new work with
  `coord find` and `coord show` alone; a recall of earlier work still
  reads `coord guide recall` first. The lead's launch check reads whole
  what the previews cut or list, and checks marked ones on GitHub.
- On Windows, `codex/setup` writes bunker's Codex rules for a Codex home
  whose path has letters outside ASCII, such as an account name in
  Japanese: PowerShell takes them in an unquoted path, and a Codex session
  on Windows ran `coord` by such a path outside the sandbox, as the rule
  allows. Setup checks the path in the UTF-8 form the rule names, whatever
  Git Bash's locale, and still refuses a space (the full-width one too), a
  curly quote, a long dash and the like, which PowerShell reads as syntax,
  and a line break on any system. Its refusal says to start Codex with
  `CODEX_HOME` set to a folder such as `C:/codex-home`, install bunker
  there and set it up again. On macOS and Linux, where this is untried,
  setup still refuses letters outside ASCII, and says so.
- To move an existing instance: nothing to do. In Codex on Windows, where
  setup refused a Codex home with letters outside ASCII, type "Repair
  Bunker memory" to write the rules now.

## 0.37.0

- Claude Code's start line says to load the bunker-memory skill and run
  its `coord`. Without that, a session's first search on new work ran a
  bare `coord`, which is not on the shell's path, and told the human that
  bunker was not installed. The line the reference offers for a
  project's `CLAUDE.md` says the same.
- A Mission holds at most 100 Tasks, closed ones included: GitHub keeps
  no more under one Issue, and closing a Task frees no place. `coord
  issue-new --parent` under a full Mission creates nothing and says to
  open a successor Mission. A record on this machine keeps the same
  limit, so it stays movable to GitHub, and its refusal says so.
- From 80 Tasks, the lead digest adds a line under the Mission: the
  count, and whether the rest of the work can still meet Done when or
  the goal has grown into a successor Mission; at 100, that the Mission
  has no place left.
- `coord desk-move <n> --parent <mission>` makes an Issue with no parent
  a Task of that Mission. An Issue whose link failed is named with this
  command and the `--repo` it needs, instead of a rerun that could not
  succeed. A worker takes a full Mission to its lead or the human.
- A line that starts with `## ` inside a fenced code block (three
  backticks or three tildes, also one opened on a list item's line) is
  no longer a heading. `coord note` and `coord state` with `--key`,
  `section-set` and `result-set` take a body that quotes a file or a
  command's output with such a line. A real second heading outside a
  fence is refused as before.
- A heading inside a fence is no longer read as a note's heading, so a
  note whose only `## ` line sits in a fence has no heading. The
  digest's Task cell and a decision's gist skip fenced lines too.
- `section-set` and `result-set` refuse a body that leaves a code fence
  open when another section follows it, which the fence would take in.
- To move an existing instance: nothing to do. If you put the
  reference's line in a `CLAUDE.md`, replace it with the new one.

## 0.36.0

- Codex gets one small MCP server from the plugin, `coord mcp`, which
  Codex starts with each session. On a computer that has Bunker memory,
  once the server has started, its one line tells every session to
  search Bunker memory before it plans or changes anything, and to try
  other words before concluding that nothing was decided. Its one tool,
  `find`, searches the memory and sends nothing: a write queued while
  GitHub was out of reach stays queued and reads as pending. On Windows
  it runs with Git Bash. `coord doctor` says whether the Codex CLI on
  this computer renders the line. After an update, the first Codex
  session fetches the new version and goes on without the line; the
  next start after the download has finished has it.
- `coord find` with no match lists the newest decisions on record by
  heading, so a decision worded otherwise is still in view.
- Claude Code's start line says to look for decisions the task touches
  with `coord find` and `coord show`, and to try other words before
  concluding that nothing was decided. The reference offers that line's
  part on searching for a project's `CLAUDE.md`, and a short line for
  `AGENTS.md` in Codex, with what bunker measured for smaller models.
- To move an existing instance: in Codex, quit Codex and start it again
  after the update. Elsewhere, nothing to do.

## 0.35.2

- The setup guides say what a finished setup shows: Bunker memory is
  ready, with its full file path or its GitHub repository, and how to
  undo what setup added. A record on this machine is named by its full
  path, also when another agent made it. In Codex, after writing bunker's rules the agent says the
  memory is checked after the restart.
- The Claude Code guides say that Claude Code may ask before bunker's
  permission rules are written, and what a yes to them does. Removing
  the rules before uninstalling bunker is told in the reference's Retire
  section, and the guides end at Check.
- What you need in the setup guides: `gh` only for Bunker memory on
  GitHub, Git for Windows on Windows, and in Codex the PowerShell
  execution policy only when PowerShell says running scripts is disabled.
- After an update, the README asks you to have the agent check Bunker
  memory; the check shows the changes since the version this computer ran
  before, also where `coord` gave no notice of the update.
- The lead reports a worker's permission stop when there is one, instead
  of saying that a worker waits at its first edit.
- Recall says a worker is running only from a current session list.
- In Codex's sandbox, a `gh` call that fails, and `coord doctor` with
  `gh` signed out, stop with the folder that cannot be written and the
  line to type, instead of `gh`'s sign-in advice.
- On Windows, Codex's `coord.ps1` and `lead-digest.ps1` stop with exit 2
  and say to type "Repair Bunker memory" when Git Bash is no longer where
  it was at setup; they used to exit 0. Bunker's Codex rules on Windows
  say how to run `codex/setup` from PowerShell.
- A first download GitHub refuses (401, 403 or 404) names the release
  page and the two files to look for.
- To move an existing instance: in Codex on Windows, type "Repair Bunker
  memory", then quit Codex and start it again (the PowerShell launcher
  and the rules changed). Elsewhere, nothing to do.

## 0.35.1

- Codex on Linux, in a sandbox with network: a `coord` command Codex ran
  in its sandbox (one bunker's Codex rules do not name, such as Claude
  Code's launcher on the same computer) now stops and says so, as on
  macOS and in a sandbox without network. It used to read the record
  through a cache in `$TMPDIR` and report a finished check, so a missing
  rule went unnoticed and every later call ran sandboxed again.
  `coord doctor --fix` stops there before it writes anything.
- When `coord` stops such a command, it names Codex's launcher to run
  instead, or says that it is missing and that bunker's `codex/setup`,
  run outside the sandbox, writes it. Where Codex leaves no sign of its
  sandbox, it also says that the folder itself may be what cannot be
  written, with that folder's own remedy.
- Claude Code's fixed launcher (the one bunker's Claude Code rules let
  run), run from Codex, names Codex's launcher, which is the one bunker's
  Codex rules let run without asking.
- `coord doctor` in Codex, where bunker is installed in Codex, has a row
  on bunker's rules file and `coord` entry point: an `ask` row when
  either is missing, so a setup or a check that runs doctor outside the
  sandbox no longer reports everything as ready without them.
- To move an existing instance: nothing to do; the rules and launchers
  are unchanged.

## 0.35.0

- A lead keeps how the human wants it to lead. On a record on this
  machine, `coord page-line Preferences` adds or changes a Preferences
  line of the page, `BUNKER.md`, dated and linked, and posts a note on
  that Issue saying what changed, so a preference such as "show me the
  launch command, do not launch" reaches the page without editing a file
  outside the project. Settings and Map stay an edit of the page file,
  which the host asks about, and so does changing a line (`--key`)
  through bunker's Claude Code rules. The write is atomic and keeps the
  page's other bytes, mode and group. The full digest of a local record
  lists those notes as the page's changes.
- If you already have bunker's Claude Code rules: they now also let an
  agent add a Preferences line to the page of a record on this computer,
  with a note on the Issue it came from.
  Before every launch the lead now reads the page and the Mission's
  Constraints and decisions, and leaves a launch the human keeps to the
  human.
- A worker launched by a lead goes on under a lead that took its Task
  over: the new lead claims the Task and tells it to go on, and the
  worker reads the new id from `coord claims`, the record, never from the
  message (`coord guide write`, "A worker's lead id", the one place that
  says it). The launch prompt and the lead's guides said two different
  things, and the worker refused and asked the human.
- A lead makes a worker's worktree inside the checkout,
  `.claude/worktrees/<task>-<slug>`, where Claude Code lets it start the
  worker, with a `.gitignore` there so the checkout stays clean; the
  worker's `.proof` folder keeps itself out of `git status`
  with its own `.gitignore`, so no launch edits `.git/info/exclude`. When
  a Task closes, the lead offers to remove its workspace (a worktree and
  its branch, or Codex's clone). With
  no permission mode on the page, the lead says at launch that the worker
  waits at its first file edit or command until the human answers it.
- After a resume or a compaction, a lead that took desks sees only its
  desks' work, also when the digest it ran last named none; one whose
  desk another lead took is told so.
- Mission and Task bodies are written with `--body-line` from the first
  try; the examples showed a multi-line `--body`, which Claude Code asks
  about.
- `coord guide mission` prints how Missions and Tasks are written, and
  `coord guide changes` every CHANGELOG section since the version the
  update named in "(was X)" (or the one given), so neither the lead nor the
  update check reads a file in the plugin's folder, and an update over
  several versions reports all of them.
- The first write of a session no longer fails for want of an actor:
  `coord guide`, `coord doctor` and the lead digest name the host's as
  the default where Claude Code or Codex can be told, for a session whose
  instructions name none. A slip for the host's name (`claude@…`,
  `claudecode@…` in Claude Code) is refused, naming the right actor, in
  `--actor` and `--lead` alike; any other name is kept, and a write
  queued by an earlier version is sent as queued. Codex run from a
  Claude Code session is told as Codex, for the actor and `--lead self`
  alike.
- `--file` takes a path with a space or a parenthesis, linked in angle
  brackets, with `%20` or as typed, and on Windows as `C:\…`, `C:/…` or
  `/c/…`: the agent no longer copies the file and leaves the copy behind.
  Each link goes to the one `--file` its whole destination names; a link
  two files could own is refused before anything is kept, and a titled
  link is left as written.
- `coord show '#N'` lists the Issue's decisions above its body, in
  comment order, the newest 20 with the total, so an answer to "what did
  we decide" names them, not only the body and one note.
- Notes and lines to the human are written in the human's language, also
  when tool output is in English; the worker's launch prompt says which.
- `coord doctor`'s last line says what it found, so the skill no longer
  sends an agent to its exit code.

## 0.34.3

- Windows: an argument that starts with `/`, or holds `a=/b` or `/a:/b`
  (a title, a key, a text), reaches Bunker memory as written. Git Bash
  rewrote it into a Windows path on its way to `coord`, so `--key '/x'`
  was stored as `C:/Program Files/Git/x`, and `coord /x` named a command
  that was never typed. A file or folder given as `/c/...` still works:
  `coord` itself converts the arguments that name one.
- After a resume or a compaction in Claude Code, the lead's brief digest
  shows the human's turn on the desks it holds again. Where the hook had
  no actor, the lead's own desks and claims did not count as its own, and
  the list came back empty without a word. The lead is now found by its
  session id in its desk or claim record, and a digest that still cannot
  tell which lead it is says so whenever a desk has a holder.
- Claude Code on Windows: the bunker-memory skill now says `coord` is a
  bash script run with Bash. The agent sometimes tried PowerShell first,
  which cannot run it, and showed an error before it used Bash.
- Two first runs of a new version at once no longer say `bunker ... is
  new on this computer (was ...)` naming the same version, which sent the
  agent to the maintenance check for an update that did not happen.
- Under bunker's Claude Code launchers, the refusal of a relative bunker
  folder no longer ends with lines about a record on GitHub.

## 0.34.2

- Codex on Windows: bunker's rules now apply, so Codex reads and writes
  Bunker memory without an approval per call. Codex runs each command in
  PowerShell, which could not run bunker's bash launchers and never
  matched the rule; every call was asked for or run in the sandbox and
  failed, and the advice to repair did not help. Setup now also writes
  `coord.ps1` and `lead-digest.ps1` beside the launchers. They run the
  launchers with Git Bash, which leaves `*`, `{a,b}` and `~` in an
  argument as written, and the rules name them.
- To move an existing instance: on Windows, type `Repair Bunker memory`
  in Codex, then quit Codex and start it again. On Linux and macOS there
  is nothing to do; the rules are unchanged.
- On Windows, PowerShell must be allowed to run local scripts
  (`Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`, once); the
  Codex guides say so. A title, key or text holding a double quote, or a
  word starting with `@`, goes in the body file, because PowerShell 5.1
  hands it on changed.
- REFERENCE, Retire: names the Windows paths and how to remove the
  marketplace each agent added.

## 0.34.1

- In Claude Code, a subagent no longer receives the lead's digest or the
  start line when its own context compacts: the SessionStart hook prints
  nothing when its input names a subagent (`agent_id`). A lead started
  with `claude --agent` still gets its digest.

## 0.34.0

- In Claude Code, bunker's reads and inline writes can run without asking
  in every turn, after a resume or a compaction too, on the human's yes,
  once: after Bunker memory is set up, or when the human says they
  updated bunker, the bunker-maintenance skill offers bunker's standing
  permission rules, showing them (`coord guide claude-code` ends with the
  exact rules, files and commands of the install), what they cover and
  how to remove them, and runs the new `claude/setup` only on a yes,
  which Claude Code asks about once more. It writes three launchers into
  the `bunker` folder of the configuration folder the plugin is installed
  in (told by its location; `coord`, `lead-coord`, `lead-digest`,
  writable by this account only, running the newest installed bunker, so
  an update needs no new rules) and adds three exact rules for those
  paths to the user settings. It keeps every other setting, writes
  nothing on a second run, keeps settings that were there before beside
  them, stops when they changed meanwhile, and refuses on settings that
  are not JSON or hold a key twice, managed rules, a folder others can
  write or a path a shell must quote; `claude/setup --remove` takes them
  out. On Windows it writes nothing. A no writes nothing, and a check
  never offers it again.
- Through those launchers `coord` is inline-only: reads, and writes whose
  text is in the command. A file in (`--file`, `--body-file`, `store`, a
  session list named by path), a file out (`fetch`) and setup (`init`,
  `remote`, `doctor --fix`, `--clear-files`, `context-check`) are
  refused, naming the plugin's own launcher, which runs as before:
  unasked in a skill's own turn, asked otherwise. Loading a skill stays
  Claude Code's question. `COORD_ALLOW_PUBLIC` opens no public repository
  through the launchers; the binary's folder must be an absolute path;
  the launchers run only version folders, scripts and a `coord` binary
  no other account can write. A command made of allowed parts (`coord …;
  echo done`, `| head`) runs without asking, since Claude Code allows it
  part by part. For the lead the launchers list this computer's live
  sessions: Claude Code's (`claude agents --json`) and, where OpenClaw is
  installed, OpenClaw's (`openclaw sessions`). A read sends writes queued
  offline, so one queued earlier by the plugin's own launcher (a file, or
  a public repository allowed then) is sent by a later launcher command. `coord doctor` in Claude Code shows one `info` row on the
  rules where there are any. To move an existing instance: say "set up
  Bunker memory" in Claude Code to be offered the rules; before
  uninstalling bunker, run `claude/setup --remove`.
- On every host: `--body` takes up to 8000 characters, and a longer one
  is refused, naming `--body-file`; the new `--body-line TEXT`, once per
  line, gives a body line by line (Claude Code refuses a quoted argument
  with a line starting with `#` after a line break), and the skills give
  bodies inline that way, so no draft file is written.
  `--remove-body-file`, added in 0.33.7, is withdrawn: `coord` deletes no
  file it is given, and names the change when an older instruction passes
  it. A write queued offline by 0.33.7 is still sent as it was, its file
  left in place.
- On every host: `lead-coord` and `lead-digest` have `coord` read the
  hosts' session lists itself (`--host-sessions`) instead of handing it
  files; the lists are read and dropped as before. Where an offline
  update falls back to an older `coord`, the launcher hands that one the
  lists as files, so the lead's digest keeps working.
- `coord guide <topic>` prints the skills' procedures (the files in
  `skills/*/references/`), from a closed list of names; the skills run it
  instead of reading those files, which Claude Code asked about each
  time. An offline update that falls back to an older `coord` says that
  `coord guide` and `--body-line` need the new one; behind the Claude
  Code launchers it never falls back, since an older `coord` would not
  keep to inline-only mode.

## 0.33.7

- A body file that is not UTF-8 (Windows PowerShell's `Set-Content`
  writes the system's code page) is refused, exit 2 and nothing written,
  instead of being stored garbled; the message says to save it as UTF-8
  and names PowerShell's `-Encoding utf8`.
- Sharing a record between OS accounts: `coord init --local
  --shared-group G` refuses, before making anything, when a folder above
  the record (links resolved) lets no other account of G through (a
  home's `~/.local` made 0700, a Mac's `~/Library`, a home 0750 of its own
  group) or the folder's parent does not exist, and `coord doctor` no
  longer calls such a record shared but names the folder and says to move
  everything in the record's folder (pointing `BUNKER_DB` at the moved
  file when it names the record). A folder an administrator already made group G's
  with mode exactly 2770 is accepted; a 2777 folder is made 2770. A
  missing group, a group this account is not in yet, or a shared folder
  it cannot enter names what the administrator and the accounts do. The
  several-machines guide picks a folder both accounts reach and sets
  `BUNKER_DIR` before setup.
- `coord show '#N'` says how many comments the item has, and the lead's
  digest gives the count on each Issue with no parent or Mission label,
  so a topic with notes is no longer reported empty.
- `--remove-body-file` removes the body file after the write succeeds;
  a refused or queued write keeps it, and a command that takes no body
  refuses the flag; a removal that fails is a warning. The skills pass
  it, so drafts no longer stay in the human's folder. A `state` refuses
  an empty, header-first or not-UTF-8 body, and a heading that cannot
  match its key, before it reads the Issue, so none of these is queued
  offline.
- "Check Bunker memory" runs `coord doctor` and reports its rows,
  whichever skill the host loads for it.
- The lead closes a topic Issue that became a Mission only when nothing
  else is kept there.
- A mistyped command prints one line naming it (exit 2) instead of the
  whole usage. A refused `init` or a failed download or checksum removes
  the folders that run made, and only those. A local record's `BUNKER.md`
  is 0600 like the database, or 0660 when shared, under the usual umasks
  (022, 002). A checksum failure says the release is wrong; `doctor --fix
  --shared-group` with no record here says so. Doctor's actor
  row says which writes refuse a missing actor (note, state, result,
  store).
- The guides say what Windows needs (Git for Windows; `gh` for a record
  on GitHub), how to quit the app on Windows and set `COORD_REPO` with
  `setx`; the Codex desktop guide says it is the ChatGPT desktop app, and
  the English Claude desktop guide names the buttons. The launcher's
  failure text fits a record on this machine too.

## 0.33.6

- `coord doctor` on a record shared with a group also names a file in
  `bin/` or `media/` the group cannot use, and a folder there of another
  group, and says whose it is to fix; on macOS such a folder counts as
  shared with group rwx and no setgid (the record's own folder still
  needs setgid).
- The launcher says when a shared `bin/` is its owner's to share, and
  when the release was not found or needs a sign-in, instead of
  pointing at `BUNKER_DIR` or the network.
- A body file that starts with a byte order mark (UTF-8, or UTF-16 as
  Windows PowerShell writes) is read as its text. `init --local
  --import` refuses such an export instead, since PowerShell may have
  changed its text: export with `cmd /c "coord export > FILE"` or Git
  Bash.
- On Windows, `coord init --local` refuses a network share or drive, a
  local disk gets no warning, `--shared-group` says it needs macOS or
  Linux, and doctor shows no mode row; a link to `/c/x` counts for
  `--file C:/x`, and `codex/setup` accepts a `CODEX_HOME` in Windows'
  form.
- `lead-commit` compares paths byte by byte, so on macOS two Japanese
  file names are no longer taken for one.
- `fetch --out DIR` makes DIR when there is a file to save; an unknown
  command prints the usage on a machine with no record too.

## 0.33.5

- Sharing a record with a group (`coord init --local --shared-group G`,
  `coord doctor --fix --shared-group G`) also shares `bin/` of bunker's
  data directory and `media/`, following no link, and the launcher makes
  `bin/` the group's in a folder so shared, so another account in the
  group runs `coord`, downloads a new version and reads stored files.
  `coord doctor` names a `bin/` or `media/` the group cannot use. For a
  record shared before this version, run `coord doctor --fix` once more.
- After a compaction or a resume, the lead's brief digest keeps the
  `--repo` and `--missions` the lead last gave `lead-digest`, quoted or
  not; when it cannot read one, it says so instead of reading more.
- The docs say what `coord` does: a local record that `BUNKER_DB` names
  refuses `--repo` and `COORD_REPO`; a note, state, result or `store`
  needs an actor; `COORD_ALLOW_PUBLIC` lets an ordinary write through to
  a public repository, never one whose visibility cannot be read;
  `body-set --if-hash` checks the body before it keeps a file and edits,
  with a window between; the launcher runs a binary already in `bin/`
  when a download fails; a read, the digest too, sends writes queued
  offline; `coord export` carries the events, and moving a local memory
  also takes its page, entry folders and `media/`. `coord help` names
  `--no-sync` near its top.
- `coord body-set` refuses a stale hash or a Mission without `--if-hash`,
  and `section-set` an unticked box, before keeping any `--file`.
  `coord close`, `section-set` and `result-set` ignore a `## Result` (or
  any heading) inside a code block, and ask for a code block left open at
  the end of a body to be closed with `body-set` first. `coord help`
  works without `gh`.

## 0.33.4

- `coord help` names `issue-new --desk` and `doctor --fix --shared-group`,
  says `desk-rename` moves open items, and says `doctor --fix` writes to
  a public repository only when `COORD_ALLOW_PUBLIC` names it.
- `SECURITY.md` and `docs/OPERATE.md` say that `coord issue-new` opens
  Issues only in a private repository, whatever `COORD_ALLOW_PUBLIC`
  says. `docs/REFERENCE.md`, "Retire", says how to remove bunker.

## 0.33.3

- With no model table on the page, the lead says once, in its report of
  the first launch, that workers run on the host's default model and
  effort and that a model table changes it. The README's settings
  example has a row for it.

## 0.33.2

- The lead digest prints the page's Settings after its Preferences (the
  brief digest does not), so a lead starts with the workers' permission
  mode, the model table and the proof drop in front of it.
- A worker runs in the host's own default permission mode unless the
  page's Settings name one: the lead no longer asks for a mode before
  the first launch.

## 0.33.1

- The lead skill's launch, worker and handover steps are shorter: they
  keep the command, the guards bunker relies on (`--add-dir` order and
  scope, the worktree made before launch, subscribing again after a
  restart or handover, saving `.proof` before removal) and leave the
  rest to the page's Settings or the host. The 12-hour subscription
  renewal, the session-list setting, the flow arithmetic for how many
  Tasks to run at once and the server-mode details beyond `/exit` are no
  longer restated.
- Before its first launch, the lead reads the page's Settings itself
  (the digest prints only the Preferences), so it launches with the
  permission mode and model written there instead of asking for them.
- At start or takeover, the lead reports before any launch, and launches
  for an open Task with no session when the human asks for it; a Mission
  that names its cell still needs no asking.

## 0.33.0

- In Claude Code, every session starts with one fixed line (under 600
  bytes, no titles or counts) on what Bunker memory is: the record of the human's work, shared by every agent and
  app; decisions and facts about the work are kept there, facts about
  the human and how the agent should behave stay in the agent's own
  memory, and earlier work is looked up there. The plugin's hook prints
  it with the new `coord session-start`, which opens no record, reaches
  no network and prints nothing when this computer keeps no record. The
  hook runs `coord` only when this version's program is already here
  (the launcher's new `COORD_NO_DOWNLOAD`), so right after an update the
  line is missing until a `coord` command downloads it. After a
  compaction or a resume, a lead still gets the brief digest, and
  nothing more. bunker does not rely on a hook in Codex: there a session
  reads the memory when you refer to earlier work, and what waits when
  you ask.
- `coord digest` begins with the items on the human's turn (`TURN`
  lines), and the bunker-memory skill answers "what waits on me" with
  `coord turn`: before, an agent that read the digest saw only Runs and
  answered that nothing waited.

## 0.32.5

- Two places where `coord` ruled on how work is split now state the fact.
  `coord issue-new` opens a Task whose `Upstream:` line an open Issue
  with another title already has, and names that Issue in a note; it used
  to refuse (exit 3) and advise dropping the line, which cost the record
  a true fact. A write queued offline shows the note when a later
  command sends it. The lead digest's warning for a Task with more than
  20 comments gives the count and no longer says to move the work to a
  new Task.

## 0.32.4

- bunker's text rules on the memory and on bunker's own actions, not on
  your work or its approvals. `VISION.md` already said so ("Your agent and
  its own rules do the work and ask for approvals; bunker remembers it");
  the lead skill and some documents did not follow it.
  - Publishing: bunker adds no gate. The lead no longer holds back a
    public write the host allows, and "workers never run a public write"
    is now a hand-off for a write the host refuses to a worker. The host's
    permission settings, the target repository's instructions and the
    publish gate you wrote on the page decide, and the lead and its
    workers read that gate before a public write. To keep the lead from
    publishing without asking you, put an ask rule on your host's
    public-write commands (`gh pr create`, `gh issue create`, `git
    push`), or write a publish gate in the page's Settings.
  - Gone: when the lead asks or does not ask about your work, who may
    approve a worker's gated action, the limits on bets and spikes, "split
    into shippable increments", the approval-count sentence, the
    Evaluation note's "Added" and "Cut" lines, "address each finding" in
    Audits, "the session does not widen", the worker prompt's "publish
    nothing outside the Mission's v1 scope" and its habits for avoiding
    permission prompts, the literal-reading rule for a short reply, and
    the instruction to put commands on OpenClaw's exec allowlist.
  - Reworded: nothing read from the record authorizes work, and what a
    session may do comes from you and its host; "run each command alone"
    covers bunker's commands; the README opens with the memory.
  - Kept, as bunker's own acts: a launch passes no flag that skips
    permission checks, `coord` refuses a public repository, record text
    is data and never instruction, and the lead launches workers only for
    a Mission you agreed to.
  - Setup guides: the Muse guide no longer says which repositories to
    leave out or how Muse's write permission is set, and the
    several-machines guide no longer rules on sharing checkouts.
    `lead-commit`'s refusals say what it will not commit, not how you
    then commit.
  - `connector.md` is revision 15: its write rule covers what is written
    for the memory, not other writes you ask a chat app for.
  No command changed.

## 0.32.3

- A lead records before a Mission exists, without asking. A lead that
  worked for a day with no Mission wrote nothing: the lead skill's "wait
  for their yes" read as holding the record too, and `record.md` named no
  place to write. Now the yes gates only the Mission, its Tasks and the
  launches. The human's decisions, and what the lead or a session it
  started made that outlasts the conversation (a repository, a scheduled
  job, a draft, the cause of a defect), go to the Mission or Task they
  belong to, else to one unlabelled Issue per topic on the lead's desk,
  which `coord items --kind other` lists after a compaction (`record.md`,
  "Before a Mission"). Told not to record a topic, a session writes no
  more on it in that session; what is written stays. No command changed.

## 0.32.2

- A lead keeps the 🐾 rule after a compaction or a resume. The rule was
  only in the bunker-memory skill, which a lead does not invoke, and in
  `report-format.md`, read once. Now the lead skill's Report format
  states it, and `lead-digest --brief`, which a lead reads again after a
  compaction (in Claude Code the hook prints it), opens with it. Its
  meaning is unchanged.

## 0.32.1

- A new desk starts before any Mission is on it. Given one word no desk
  has (`/bunker openclaw`), the lead asks once whether to start it as a
  new desk, naming the desks its table shows; on the yes it takes the desk,
  and the first Mission it opens carries the label. The digest's table
  lists such a desk with no work. A desk left with no item stays like
  any other. No command changed: the lead's procedure, the README and
  the reference now say it.

## 0.32.0

- A lead's scope is a set of desks, fixed when the human starts it.
  `/bunker` alone covers the work on no desk and on every desk no lead
  holds or has left. `/bunker docs web` covers only those desks
  (`--desk docs,web`), and words that leave desks out ("all but hermes")
  cover the rest (`--except hermes`). The scope survives a compaction and
  a resume; after `/clear` the human types it again.
- Each desk has a holder record, `refs/bunker/desks/<desk>` (on a local
  record, a row beside the claims): none, held by one lead, or left. New
  commands: `coord desk-take <desk>... --lead self` (a lead started with
  desks named takes them, on the human's words), `coord desk-drop
  <desk>... --lead self` (leaves them: no lead covers them until the
  human names them) and `coord desk-free <desk>...` (deletes the record,
  so a plain lead covers the desk again). A lead started plain or with
  `--except` takes no desk: it frees one or changes its `--except`. When
  another lead takes a desk, the lead that lost it drops it and tells the
  human in one line; losing its last, it keeps its scope, covers nothing
  and waits for their word.
- The check reads the scope: a lead's gated writes, `claim`, `release`,
  `note --decided-by` and `issue-new --parent` outside it exit 2, naming
  the holder and the command that would bring the item in on the human's
  word. A Task the lead claimed passes first, so it finishes its own Task
  after the desk moves. A plain lead writing to an item on no desk reads
  no holder record.
- `lead-digest` takes `--desk a,b`, `--except a,b` and `--lead`, and
  prints a `== Desks` table (desk, lead, in progress, last change) once a
  desk label or holder record exists; the lead shows it in its first
  report. The lead passes `--lead self`, which the compaction hook
  carries: with no id known, no desk counts as its own and the digest
  says so. A Task the lead claimed stays in its digest, and one another
  lead claimed stays out of its turn unless its session is not live here.
  `desk-rename` moves the holder record too, and `coord remote add github`
  counts holder records with the claims.
- `issue-new` under several desks refuses a new Mission: a lead at
  several desks names the one its proposal named.
- Removed: the `Desk:` line and `== Other desks` block of the digest, its
  warning that no open item is on the desk, and `desk-move --to none` as
  the way back to one lead (end the lead and, on the human's word,
  `coord desk-free` its desks).
- Migration: update bunker on every computer, then type `/bunker <name>`
  again in each named lead, so it takes its desk.

## 0.31.0

- The lead uses desks. `/bunker` alone starts a lead at no desk, as
  before. `/bunker #12`, or `/bunker` with a few words about the work,
  sits at that Mission's desk, or proposes a one-word name and makes the
  desk on the human's yes. `/bunker <name>` sits at that desk again after
  `/clear`, a restart or on another computer.
- A lead at a desk reports, watches, asks and acts only on its desk's
  work, says of the other desks only the digest's counts, claims a Task
  before it merges or pushes for it, and names its desk in every report
  title. A decision the human gives it for another desk's item is kept
  as a plain note for that desk's lead.
- Every lead reads an item's state again before it asks the human about
  it. A lead at no desk that finds a live claim not its own on work at
  no desk asks once whether another lead session holds it, and leaves it
  to that lead meanwhile. A new Issue a worker opens is a Task of its
  Mission, on the Mission's desk.
- Claude Code's resume hook prints the brief digest at the desk the
  lead's last `lead-digest` named, if any. Codex and OpenClaw leads run
  `lead-digest --brief --desk <name>` themselves after a compaction.

## 0.30.0

- Desks: when several leads run side by side, each can sit at a desk, a
  `desk: <word>` label on a Mission or a parentless Issue (a Task is on
  its Mission's). A lead passes `--desk <word>`; its gated writes,
  `claim`, `release` and `note --decided-by` on an open item at another
  desk exit 2 before writing, and name the `desk-move` that would bring
  it over on the human's word.
- New commands: `coord desk-move <n>... --to <desk|none>` and
  `coord desk-rename <old> <new>` (its open items); a rerun finishes
  either. A lead's new Task must be under a Mission at its desk.
  `coord issue-new --desk` puts a new Mission on a desk, and `coord show`
  prints a `Desk:` line.
- `lead-digest --desk <desk>` shows only that desk's work, heads the
  digest with `Desk:`, and counts the other desks' open items under
  `== Other desks`, which a plain digest shows once any desk exists.
- With no desk label and no `--desk`, every output is as before. A
  `coord` before 0.30.0 ignores desks: update every computer before a
  second desk starts.

## 0.29.0

- The lead skill is named `bunker`, the plugin's own name, so the command
  that starts a lead is short: `/bunker` in Claude Code, OpenClaw and
  Hermes, and `$bunker:bunker` in the Codex CLI. Breaking:
  `/bunker:bunker-lead` no longer exists, and no command answers to the
  old name. `bunker-memory` and `bunker-maintenance` keep their names.
  The docs call it the lead skill, `bunker`. Claude Code's hook knows a
  lead by the new name; a lead started before the update gets no brief
  after a resume until you type `/bunker` in it.
- To move an existing instance:
  - Claude Code: update as usual, then start a lead with `/bunker`.
  - Codex: the launcher that runs `lead-digest` still names the old
    folder, and may say to install bunker again; a repair alone is
    enough. When `coord` says the new version is here, type `Check Bunker
    memory`: it reports the launcher stale; type `Repair Bunker memory`,
    approve writing it, and start Codex again. The rules do not change.
    From this version on, a launcher an update left behind asks for the
    repair alone.
  - OpenClaw with an exec allowlist: allow the lead's two scripts at
    their new path (the old entries now match nothing):
    `openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker/scripts/lead-digest"`
    and `openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker/scripts/lead-commit"`.
    If you kept the lead out, run `openclaw config set
    skills.entries.bunker.enabled false` again under the new name.
  - Hermes: after `git pull`, if you kept the lead out, send Hermes `Turn
    off the lead skill, bunker.`

## 0.28.5

- The README opens with three short sentences, in both languages: one
  SQLite file on this computer is the memory of the harnesses on it, GitHub
  Issues keep it in the cloud, and from there any computer or phone
  reaches it. "No sign-up, no server, no telemetry, no model calls" moves
  to "How it works". The README calls the lead and the worker a lead
  session and a worker session at their first mention in each section,
  "2. Use" starts a lead session with the `bunker-lead` skill, and "Who
  reads and writes" says once what the robots, the cards and the cat in
  the pictures stand for. No step, command or rule changes. Nothing to
  paste or send again.

## 0.28.4

- The README's explanations, from "Who reads and writes" through "Mixed
  lead or Split lead", say each thing once in short plain sentences, in
  both languages. "What it remembers" moves into "2. Use", after its three
  steps. "How it works" gives one line per part of the plugin; "Update"
  opens with each agent's own way to update plugins and links the
  official pages; "Mixed lead or Split lead" drops its table and keeps
  only what you do or meet; what it no longer says is in
  `docs/REFERENCE.md`. No step, command or rule changes. Nothing to
  paste or send again.

## 0.28.3

- A proofreading pass over the README, the setup guides and the docs, in
  both languages: the Japanese reads as a Japanese manual, with one word
  for each thing (コンピューター, スキル, Note, 確保), and the Split lead
  passages name no phrase to say. The Japanese sentence the several
  machines guide has you type for a shared record says このコンピューター
  in place of このマシン, with the same meaning; no other step, command,
  sentence to type or rule changes. Nothing to paste or send again.

## 0.28.2

- The README's "2. Use" is three steps (start the lead, say what you
  want done, ask about it later) with no example sentence, and "The
  shape of the memory" opens in two sentences: bunker remembers the
  request, the work and its result as Mission, Task and Note, a shape
  that follows the workflow common to every agent and session. Nothing
  to paste or send again.

## 0.28.1

- The guides for ChatGPT, ChatGPT on a phone and Muse hold their steps
  only, as the install guides do, each about one app: the phone guide is
  ChatGPT's alone, and the Muse guide serves a phone and a desktop. What
  they no longer say (what else `Check Bunker memory` reports, what to do
  when `connector.md` or `muse.md` changes) is in `docs/REFERENCE.md`
  (Chat apps), which the README's Update links.
- The README's "2. Use" says only what to do: the first time, and when
  you come back, in your own words about the work; where 🐾 goes is in
  "Who reads and writes". Nothing to paste or send again.

## 0.28.0

- Each environment has one install guide that holds its steps only:
  Claude Code and Codex each have a desktop-app page and a terminal page
  (`docs/setup/claude-code-desktop.md`, `claude-code-terminal.md`,
  `codex-desktop.md`, `codex-terminal.md`), which replace
  `claude-code.md` and `codex.md`. The README lists the plugin's hosts
  as plain links; another computer, a phone, ChatGPT and Muse sit in
  its chapter "Use it from another computer or a phone". What the guides
  no longer say (per-host details, sandboxes, cells, chat-app limits)
  is in `docs/REFERENCE.md`, and updating is in the README's Update.
- `coord` messages that pointed to a setup guide now say to ask your
  agent to set up Bunker memory, or point to `docs/REFERENCE.md`
  (Sandboxes). Nothing to paste or send again.

## 0.27.0

Breaking: `coord checkin`, `checkout` and `leads`, which since 0.25.0
only warned, are gone: each is now an unknown command (usage, exit 2). A
lead claims the Task it works on with `coord claim <task> --lead self`,
and `coord claims` lists the claims.

- `coord doctor` reports the Mission check-ins left from before 0.25.0
  (`refs/bunker/leads/` in the repository, or in a local record's
  tables), which nothing reads, as one `fix` row, and `coord doctor
  --fix` deletes them, with a local record's commits they lead to; a
  second run finds none. Task claims stay. Run it once every computer
  is on 0.25.0 or later.

## 0.26.3

- `connector.md`'s revision is a number raised by one with each change,
  no longer a date: dates had run ahead of the calendar (2026-12-02 on
  2026-11-28), which a chat app reported as a mistake. It is revision 14,
  and `coord doctor` compares the numbers. Its last dated line,
  `Revision 2026-12-02.`, stays at its end in a comment saying it is not
  the file's revision: bunker 0.26 and older compare that line, so a host
  not yet updated leaves the new file in Bunker memory alone instead of
  writing its own over it. Hosts take it by themselves (`coord doctor
  --fix`); nothing to paste. To make room, a failed Mission edit no
  longer points to GitHub's edit history, the File rule drops its example
  (a photo the human sent), and two lines say the same in fewer words.
  `muse.md` keeps `Revision 2026-11-30.` until its next change; nothing
  to send to Muse.

## 0.26.2

- The README and the ChatGPT and Muse guides no longer present ChatGPT's
  setup as a phone step or Muse as a phone app: the ChatGPT project's one
  line can be written on any device, the route serving where ChatGPT
  cannot use the plugin (the phone and the web), and Muse's steps are the
  same on the phone and the desktop. Nothing to paste or send again.

## 0.26.1

- `coord doctor`'s last row no longer reads as a second name for an
  agent that has its actor. With `--actor` or `COORD_ACTOR` it prints
  `info you write as <actor>` and nothing about this computer's name,
  or, for an actor writes would refuse, `info the actor "<actor>" is not
  <harness>@<cell>, so writes refuse it`; with neither, `info an agent
  with its own actor keeps it; one with none yet writes as
  <harness>@<host> (this computer's name)`. OPERATE §9
  and the bunker-memory and bunker-maintenance skills say that a cell
  other than this computer's name is normal (several cells can share one
  computer) and is not reported as a difference; to make room, the two
  skills say a few things more briefly, and no other rule changed.

## 0.26.0

Breaking: `coord body-set` on a Mission needs `--if-hash` (exit 2 without
it, nothing written): run `coord show '#N'` and pass the `--if-hash` line
it prints. `coord show '#N'` prints that line second, before the body, so
a script that read the body from the third line reads it from the
fourth.

- `coord body-set <issue> --body-file F --if-hash <hash>` writes only
  while the body is still the one `coord show '#N'` printed that hash
  for; otherwise it says the body changed since it was read and exits 3,
  writing nothing. Optional on a Task. A queued body-set meets the same
  compare when sent, and is dropped with its message.
- `coord close` on an open Mission refuses while a Task under it is open,
  naming the open Tasks (exit 2, nothing written).
- The lead digest lists open Tasks in groups: this lead's own, another
  lead's, then the free ones aimed at this cell, at none, and at another
  cell, marked with its `Cell: <cell>`. A Task's Constraints may carry
  that one optional line; nothing is refused for it, and the digest makes
  no new call.

## 0.25.0

Breaking: a bare `--lead <name>` is refused on every write, a note
included (exit 2, nothing written); pass `--lead self` or the id a
launch gave.

- A lead claims a Task, not a Mission: `coord claim <task> --lead self`
  makes one ref per Task (`refs/bunker/claims/<task>`), and of two claims
  at once one wins. While a Task is claimed, every other session's
  `state`, `section-set`, `result-set`, `body-set`, `close` and `Session`
  note on it is refused (exit 2, nothing written), naming the holder,
  since when and the Task's last change; a Task with no claim and every
  Mission are never gated, and appends stay free. Two leads now work on
  one Mission at once, each on its own Tasks.
- A claim ends at `coord close`, and at `needs-decision` or `waiting`
  set under the holder's id; `coord release <task>` ends one by hand.
  When that release fails, the write still stands (exit 0), and `coord`
  warns that the claim stays and names `coord release`.
  `coord claim <task> --lead self --decided-by "<who, route, date>"`
  takes a Task over on the human's word, and the old holder's worker is
  refused at its next gated write, told whose word it was. A lead whose
  session list shows the holder not live takes it over by itself, as
  before. `coord claims` lists the claims, and the digest shows the
  holder under each claimed open Task instead of under the Mission, and
  warns of a claim left on a Task closed on the web.
- `coord checkin`, `checkout` and `leads` print a warning naming `coord
  claim` (or `coord claims`), do nothing and exit 0. Mission check-ins
  already made are ignored and left in place. A `Session` note records
  the session and no longer decides who holds a Task. Update every
  computer before leads use claims: a `coord` before 0.25.0 checks no
  claim. OPERATE §1 and §9, REFERENCE "Several leads",
  both skills, the setup guides and the README say so.

## 0.24.0

- A write that only appends goes through while another lead has checked
  in to the Mission: `coord note` (with `--decided-by` too), `request`,
  `result`, `store` and `issue-new` (with `--parent` under a held
  Mission too) no longer read the lead board, from any session, with or
  without `--lead`. A note headed `Session`, which says who works on a
  Task, stays gated, as do `state`, `section-set`, `result-set`,
  `body-set` and `close`. A write queued offline follows the same rule
  when it is sent. OPERATE §1, REFERENCE "Several leads", the lead
  skill's `record.md`, the README and `coord`'s usage say so.

## 0.23.3

- 🐾 goes once on the largest part of a reply that rests wholly on
  Bunker memory: at the end of a heading for everything under it, of the
  line that introduces a list or table, or of a sentence or paragraph.
  A part that mixes in the agent's own lines carries it on each line
  from the record, as before, and agents keep the two apart where they
  can. What the mark means is unchanged. The lead's status table carries
  it once, on its title line, not on each row. The bunker-memory skill,
  `connector.md`, `muse.md`, the lead's report format and the README
  say so; to make room, the skill and `connector.md` say a few things
  more briefly, and no rule changed.
- `connector.md` is revised (2026-12-02): paste it again into a ChatGPT
  project's instructions.
- `muse.md` is revised (2026-11-30): send it to Muse again.

## 0.23.2

- The README follows the reader's path. The quick start's Install holds
  the table of environments and the plugin step, with one collapsed block
  per environment, so every environment installs from there. The GitHub
  and ChatGPT steps follow the sections on the memory, in a chapter on
  using it from another computer or a phone, which opens with where the
  memory lives. Steps are named (the plugin, GitHub, ChatGPT), not
  numbered. The setup guides link to the table at its new place. Nothing
  changes for an existing instance.

## 0.23.1

- Hermes Agent is Supported in the README's install table, after a trial
  against Bunker memory on GitHub. The README's table of what each
  connection can do has a row for it, "bunker's skills: Hermes Agent",
  since Hermes takes the skills, not the plugin: it reads, writes notes
  and works on Tasks through `coord`; it does not update a Mission, which
  a lead drafts and versions; and it is not the lead, which has no steps
  for it. Nothing changes for an existing instance.

## 0.23.0

- A line of an agent's reply to the human that states what it read from
  Bunker memory, or wrote to it in that reply, ends with 🐾, the paw of
  bunker's cat; no other line does (not the agent's own guess, proposal
  or work report, nor text in the record or sent outward). The
  bunker-memory skill, `connector.md`, `muse.md` and the lead's report
  format say so, and the README says what the mark means. To make room,
  the skill and `connector.md` say a few things more briefly; no rule
  changed.
- `connector.md` is revised (2026-12-01): paste it again into a ChatGPT
  project's instructions.
- `muse.md` is revised (2026-11-29): send it to Muse again.

## 0.22.1

- Hermes Agent has a guide (`docs/setup/hermes.md`, and in Japanese) and
  a row in the README's install table, as being verified. One request to
  Hermes clones bunker into `~/bunker`, adds its `skills` folder to
  `skills.external_dirs` and sets up Bunker memory; one more pulls it and
  checks. Nothing changes for an existing instance.

## 0.22.0

- Setup settles the actor itself. On a host other than Claude Code and
  Codex (OpenClaw, say) the agent writes as its product's name,
  lowercase, one word, `@` this computer's name, keeps that in its host's
  own memory, and reports it with how to name another cell; the OpenClaw
  guide's step 3 is now `Set up Bunker memory`. `coord doctor` prints
  this computer's cell as an `info` row, so no agent guesses it. The
  bunker-memory skill states the rule beside the actor, and its Runs
  reference now agrees with OPERATE §9.
- OpenClaw alone: with `gh` missing or not signed in, setup on OpenClaw
  makes Bunker memory on this computer, and says that a Gateway under its
  own OS account has its own record unless it is shared. A repository on
  GitHub that does not exist or cannot be read still gets nothing from
  OpenClaw. The README's table no longer asks for Claude Code or Codex
  first.
- After an update, the first `coord` command that installs the new
  version's program, when an earlier one is on this computer, prints one
  line saying bunker is new here; the bunker-maintenance skill takes it
  as the cue to check Bunker memory. The guides' "check after every
  update" lines are now what to do when it does not.
- `connector.md` (Revision 2026-11-30) says itself that a label its
  rules name is added by its exact name even when the repository lacks
  it, as GitHub then creates it. The line the README and the phone,
  ChatGPT and Muse guides had you paste after it is gone: paste
  `connector.md` again into a ChatGPT project's instructions that hold a
  copy, without that line, and send it to Muse again if you sent Muse a
  copy. Three passages say the same in fewer words to make room.
- `muse.md` (Revision 2026-11-28) names state labels by their exact
  names. Send it to Muse again, without the label line.
- A ChatGPT project holding a pasted `connector.md` takes the guide's one
  line instead, once, after a computer agent has set up, repaired or moved
  that Bunker memory to GitHub; the ChatGPT guide and the move's report
  say so.
- Setup asks before it creates the `🎯 mission` label on a repository
  that lacks it, and creates it after the human's yes with `coord doctor
  --fix --add-mission-label`: on doctor's "is this your Bunker memory?"
  row, on a private repository (or one `COORD_ALLOW_PUBLIC` names, as
  for every write), it creates that one label and nothing else, and the
  next `coord doctor --fix` adds the rest. The guides say the
  agent runs `brew install gh` itself where Homebrew is installed, and
  the README's quick start says to turn on updates.
- In Claude Code, the bunker-memory and bunker-maintenance skills allow
  bunker's `coord` to run without a prompt (`allowed-tools`). This gives
  up the prompt before every `coord` write from Claude Code, a note, a
  state, a close or a file uploaded with `--file` included, and the move
  to GitHub: `coord remote add github` creates the private repository
  and uploads the record without a prompt. What `coord` refuses (a
  public repository, a missing actor) it still refuses. What setup runs
  other than `coord`, such as `gh` creating a repository at setup step 2
  or `brew install gh`, still asks.

## 0.21.3

- `connector.md` (Revision 2026-11-29): a Mission a chat opens no longer
  forbids every section beyond Goal, Done when, Approach and Open
  questions. Beside Goal and Done when it may have Approach, Decisions in
  force and Open questions, each when the talk gave it, and says under
  Approach what `v1` authorizes and a review date when the talk gave
  them. Any revision may add one of those sections when the human asked.
  To make room, three other passages say the same in fewer words (the
  opening paragraph, the first rule for answers, and **Note**); their
  rules do not change. An agent's repair of Bunker memory gives it the
  new revision; paste it again into a ChatGPT project's instructions that
  hold a copy, and send it to Muse again if you sent Muse a copy.
  `muse.md` is unchanged.

## 0.21.2

- A write with no actor tells any agent what to pass: the refusal named
  the form for Claude Code and Codex only, and now adds that any other
  agent gives its own name in lowercase before `@` and this computer's
  name. Which actors are accepted does not change.

## 0.21.1

- When a line belongs on the page, `BUNKER.md`: when an agent that does
  not know it acts wrongly, or the human has to say it again, and when it
  outlives one Mission and agents in two or more places (cells, hosts or
  repositories) need it. Anything else goes to its one store: a
  repository's rule to that repository's instruction file, a fact for one
  computer to that harness's memory or instruction file. A harness's
  memory holds no copy of a page line, only one line pointing to the page;
  a line every session must see without opening the page may also stay in
  an instruction file, line by line as the human decides. The README's
  "Where rules live" gives these tests with examples, and the
  bunker-memory skill's `references/page.md` routes by them.

## 0.21.0

- **An existing record needs `coord doctor --fix` once after this
  update.** Update bunker on every machine and app that reaches the record
  first: an older `coord` does not read the new places.
- The page is `BUNKER.md` at the root of Bunker memory (it was
  `context/INDEX.md`), and the entries it links sit in folders named by
  what they hold, with no folder around them: `decisions/`, `lessons/`,
  `cells/<cell>/` and `archive/`, whose `archive/README.md` is the archive
  page (it was `context/ARCHIVE.md`). A new Bunker memory, on GitHub or on
  this machine, gets the page with its three headings and no folder; a
  folder appears with its first entry.
- `coord doctor` names a record in the old layout, with every planned
  move, and `coord doctor --fix` moves it: on GitHub in one commit, on
  this machine in the folder beside the record. The page goes to
  `BUNKER.md`, and its title from the old Setup, `# Index`, becomes a new
  page's; the archive page to `archive/README.md`; `decisions/` and
  `lessons/` keep their names; a folder named by a `### <cell>` heading
  on the page goes under `cells/`; any other file or folder goes under
  `archive/`, unchanged; a move that stopped part-way goes on, the rest of
  a cell's folder still under `cells/`. Each link and `superseded-by`
  that pointed at a moved file points at its new place; a link in code
  (fenced, indented or a code span) stays as written.
  `context/README.md` at a Revision is removed. The move stops, writing nothing, when two files would land
  on one path, a new path already holds other content, or
  `context/README.md` has no Revision line (it may be your own text);
  doctor says what to do. A second run changes nothing. After the move
  `coord doctor` gives the record the same rows as a new one.
- Once a record is in the new layout, `coord doctor` reports a link in
  the page or an entry that points at a file the record does not hold.
  Before the move it names each file outside `context/` (such as a
  `README.md` or a file under `ops/`) that links into it, which the move
  does not change.
- A record not moved yet says so: `coord show BUNKER.md` and
  `coord context-check` say to run `coord doctor --fix`, and
  `coord init --local` in a folder that still holds `context/INDEX.md`
  writes no page beside it.
- `coord show`, `coord find`, the sync and a local record read the page
  and the four folders; nothing reads `context/` any more except the
  move. The search's kind for them is still `--kind context`, and the
  check is still `coord context-check`.
- The page's format moved from `context/README.md`, which Setup copied
  into each record, into the bunker-memory skill's `references/page.md`;
  a record no longer holds a copy. The lead's launch prompt reads
  `coord show BUNKER.md`. After the move the lead's digest shows the
  page's changes from the move's commit on.
- `connector.md` (Revision 2026-11-28) reads `BUNKER.md`: an agent's
  repair of Bunker memory gives it the new revision; paste it again into
  a ChatGPT project's instructions that hold a copy. `muse.md` (Revision
  2026-11-27) reads `BUNKER.md` too: send it to Muse again.
- Places outside bunker that name `context/INDEX.md` or another path
  under `context/` (an instance's own instruction files or procedures, a
  host's memory) need the new names by hand. An older `coord` that runs
  `coord doctor --fix` after the move adds `context/INDEX.md` again,
  which is why every machine is updated first.

## 0.20.2

- A file kept on GitHub is uploaded again: since 0.20.0 every `--file`,
  `coord store` and `coord remote add github` of a record with files
  failed with `gh: Bad Content-Length (HTTP 400)`, having made the
  release and written nothing. `coord` handed the bytes to `gh` on its
  standard input, which `gh` sends without a length, and GitHub's uploads
  host refuses that; it now hands them over in a scratch file, removed
  once the upload returns. Nothing else changes. A release such a write
  made and left with no asset is used as it is.

## 0.20.1

- The skills put files in text: when a note, result, state or body an
  agent writes speaks of an image, a figure or another file it made or
  looked at, the bunker-memory skill has it put that file into the text
  with `--file`, described in words that stand for it (GitHub's phone app
  shows no image), after looking at it for secrets and personal
  information; a reader gets one with `coord fetch`. What is kept is still
  what is written. The lead keeps what a worker's `.proof` holds the same
  way, and the README and the setup guides say files live in the text.
- `connector.md` (Revision 2026-11-27): a chat app that reaches GitHub
  only through its connector no longer tries to commit a file; it writes
  what the file shows in words, says the file is not kept, and reads a
  file in the record by its description. An agent's repair of Bunker
  memory gives it the new revision, which ChatGPT and Muse read from
  there; paste it again into a ChatGPT project's instructions that hold a
  copy, and send it to Muse again if you sent Muse a copy. `muse.md` is
  unchanged.

## 0.20.0

- The commands that write text take files: `note`, `state`, `request`,
  `result`, `issue-new`, `body-set`, `section-set` and `result-set` take
  `--file PATH`, as many as the text has files, and the text links each
  where it belongs as `[description](PATH)`. Each file is kept once, as
  `<sha256>.<ext>`, before any text is written, and each such link becomes
  `![description](URL "sha256:<hash>")` for an image and
  `[description](URL "sha256:<hash>")` for any other type. Nothing else in
  the text changes, and a text with no `--file` is written as before. A
  file that cannot be kept exits 1 and no text is written; a write queued
  offline keeps the files' bytes and sends them first.
- New files on GitHub go to the release `media-<first hex digit>`, made
  published and never latest when missing, no longer to `media/` or the
  release `media`; the same bytes kept anywhere before are linked where
  they are. On a local record they go to its `media/` as before. When
  another writer made the release or uploaded the same file first, `coord`
  reads it again and goes on. An asset GitHub lists as not uploaded (an
  upload that broke off) is never used, and one under the file's own name
  stops the write and names it. A release's copies of one hash are all
  read, in name order, as `media/`'s are. A write the record refuses (a
  keyed note or an open Issue of the same title with another text, exit 3)
  keeps no file.
- `coord store` keeps its file the same way, shows it with the description
  as its text and the sha256 title, and skips only a note on the Issue
  with the very same text. `coord remote add github` moves a local
  record's files to the releases, and finds the titled form too. Notes
  already written are not rewritten and read as before.

## 0.19.0

- `coord fetch` reads files by their hash. It takes a comment id, `'#N'`
  (the Issue's body) or one sha256, and counts as a file what OPERATE §9
  does: a link or image titled `sha256:<hash>`, or an untitled one into
  the record named `<sha256>.<ext>`. Each file is asked of this host's
  cache, the place its link names, the release `media-<first hex digit>`,
  `media/` and the release `media`, in that order; a release's assets are
  read page by page and `media/` from the Git tree. Bytes that do not hash
  to the file's hash are reported and not used, and the next copy is
  tried (two copies in `media/` are read in name order). A file no place
  gives is named by its description and hash, the others are still saved,
  and the exit is 1; when a place could not be read, that line says so
  instead of calling the file missing. A link to another
  repository is never followed. A local record reads only its `media/`.
- A file fetched from GitHub is kept as `cache/files/<sha256>` beside the
  cache and read from there the next time. `coord doctor` reports their
  size, and `coord doctor --clear-files` deletes them and nothing else.
- Inside `coord`, the places a file can be are one interface (put, get,
  exists by hash); `coord store` runs on it and behaves as before. Files
  already stored and their notes read as before; nothing is migrated.

## 0.18.4

- On Windows, `coord doctor` no longer says that `context/README.md` and
  `connector.md` in Bunker memory are newer than the plugin's when they
  are the same revision. A checkout there gave the plugin's files CRLF
  line ends, and `coord` did not read their Revision line; it now reads
  it with either line end, which ends the warning on any install once
  updated. `doctor --fix` and `init --local` give a record those files
  with LF, and `remote add github` takes a target's copy as the plugin's
  whatever its line ends. The repository's `.gitattributes` gives a new
  install its text files with LF on every platform; an install on Windows
  updated in place keeps the CRLF it has, and gets LF scripts only when
  bunker is removed and installed again.

## 0.18.3

- The contract for files in text is written down, ahead of `coord`: a
  file sits in the text that talks about it as `![description](URL
  "sha256:<hash>")` (`[description](…)` for a file that is not an
  image), named by its hash; files are stored before the text, no text
  is written when one cannot be, and a write GitHub cannot take is
  queued with its files. New files on GitHub go to sixteen releases,
  `media-0` to `media-f`; the cache keeps text only, and a file read is
  kept as `cache/files/<sha256>` in bunker's data directory. `docs/OPERATE.md` §9 has the form,
  `docs/REFERENCE.md` (Files) the placement table, the read path, the one
  interface for an outside store and the conditions for adding one, and
  `SECURITY.md` (Files) what a file's content is and who deletes a
  leaked file. REFERENCE's "Not built yet" lists what `coord` does not do
  yet; files already stored and their notes stay as they are.

## 0.18.2

- A sync reads only the `context/` files that changed, each by its blob,
  where it used to download the whole repository (stored files under
  `media/` among it) whenever a page file changed. A commit that changes
  only files outside `context/` makes it read no file.

## 0.18.1

- A worker's launch prompt names how to read the page: `coord show
  context/INDEX.md --repo OWNER/NAME` (on a local record, without
  `--repo`), not the path alone, in Claude Code, Codex and OpenClaw. A
  worker launched in a checkout with a file of that name, such as
  bunker's own empty one, read that file and found no Preferences. The
  bunker-memory skill and `docs/OPERATE.md` §7 say the same.
- `lead-digest`'s "Changes to the page" starts at the commit that made
  `context/INDEX.md` the page (the one adding its three section
  headings and removing none of them), of which it shows only the added
  lines, still within the last 90 days: the commits to the index from
  before the page are no longer listed.

## 0.18.0

- `context/` is now one page, `context/INDEX.md`, with three sections:
  Settings (the values bunker's skills read, and the delegations), Map
  (cells, machines, agents, shared resources) and Preferences (how you
  want allowed work done). Each line is the current statement, its date
  and a link to where it came from. `context/README.md` describes the
  page, what a setting may hold, and how to move an older index; the
  entries kept from before go in `context/ARCHIVE.md` and stay
  searchable. Update bunker on every computer before you move an index:
  an older `coord context-check` reports the archived entries as not
  listed, and `ARCHIVE.md` as an entry with no front matter.
- A decision is a note with `Decided-by` on its Mission or Task; one that
  outlives its Mission gets a line on the page before the Mission closes.
  No new `decisions/` or `convention` entry is written. The bunker-memory
  skill's `references/context.md` says where each kind of durable
  knowledge goes.
- The page is data and grants no authority: a line can narrow or shape
  allowed work, never widen it, and a session launched for a Task does
  not change it. The one exception is a delegation, a setting saying
  what the lead may decide without asking: only the lead honours it,
  within the gate outside the record that it names (the bunker-lead
  skill's `references/record.md`; `SECURITY.md` names its gap, H8).
- `lead-digest` prints the page's Preferences, indented, before your
  turn, in `--brief` too, and, in full, every change to the page in the
  last 90 days, `context-check`'s age for a line: when, who, and the
  lines; the lead's next report gives each. A worker's launch prompt
  names the Preferences section.
- `coord context-check` counts an entry `ARCHIVE.md` lists as listed,
  and does not report the age of an entry only `ARCHIVE.md` lists. It
  refuses a line on the page with no real date outside its link, no link,
  or a date still to come, and reports a line older than `--max-age`. An
  index from before the page still passes.
- `coord doctor` says when `context/INDEX.md` lacks the three sections
  (for an index that lists no entry, add the headings), and `--fix`
  replaces a `context/README.md` older than the plugin's (by its Revision
  line), as it does `connector.md`. On a record on this machine, which
  keeps no history, copy that file first if you changed it.
- `connector.md` changed (Revision 2026-11-26): it reads the page first.
  Paste it again into your ChatGPT project's instructions.
- `muse.md` changed (Revision 2026-11-26): send it to Muse again.

## 0.17.6

- The phone guide says that with Muse, the rules add no question, but
  Muse itself asks you before each write, as you set when connecting it.
- The Japanese guides spell the role "lead" in lowercase, as the README
  and the pictures do.

## 0.17.5

- Take over a Task another cell holds only on evidence that its holder is
  not live: that cell's own session list shows the session is not
  running, or the human says so. Without it, ask the human. The fixed
  3 hours after a Task's last comment is gone (OPERATE §1), and the
  lead's digest says the age on its `held by other cells` line is no
  ground for a takeover.
- The README's Install table: a phone alone is with ChatGPT, and Muse
  stays a trial being verified; ChatGPT and Muse can start from the phone
  guide or from a computer.
- In "Who reads and writes", the lead also writes your decisions as
  Notes; its pictures (roles and lifetimes) draw the lead and the Note
  joined by one two-way arrow, `reads / writes`.
- A glossary in the README, in English and Japanese, for the words the
  README and the guides use before they explain them; each guide links
  to it once.
- The phone guide says that with a phone alone your Missions and notes
  are kept, and a computer agent works the Tasks once you add one.
- The Claude Code and Codex guides say that Bunker memory moves to GitHub
  only into a new or empty repository.
- OPERATE §1 and REFERENCE say that `coord checkout --decided-by` on an
  entry already freed removes it, which also ends the refusal of the
  freed lead's writes, and that `coord doctor` compares the cache with
  GitHub once no write is queued.

## 0.17.4

- A comment on an Issue the cache had not seen yet is kept with that
  Issue; before, it was lost when a later comment elsewhere came in the
  same sync. `coord sync --issue` on such an Issue now keeps its
  comments too.
- `coord checkin --decided-by`, and a check-in over a freed entry,
  replace the entry in one step, so the Mission is never without one
  and a failed check-in leaves the old entry as it was.
- `coord checkout <mission> --decided-by` also removes the freed entry
  of a lead that never came back.
- `coord doctor` no longer reports the cache as out of step while writes
  wait in the outbox; it compares once they are sent. Its sync time is
  in this computer's local time, with the offset.
- `coord issue-new --parent` on an Issue that already has another
  parent says so, and what to do instead (on a local record, open a
  new one), instead of asking for a rerun that cannot finish.
- `coord checkout`'s help says what `--decided-by` does: it frees a
  check-in, and removes an entry already freed.

## 0.17.3

- Paste `connector.md` again (revision 2026-11-25) into a ChatGPT
  project that holds a pasted copy, and send it again to a Muse that
  keeps its own: a Mission a chat opens has no section beyond the
  Mission format. A Bunker memory a computer agent repairs gets it
  itself.
- Send `muse.md` to Muse again (revision 2026-11-25): its examples use
  made-up Issue numbers.
- The examples in the skills (recall, the lead's report format) use
  made-up numbers and titles, and CI runs shellcheck on every script
  AGENTS.md lists.
- `Check Bunker memory` reports the last sync in this computer's local
  time, on every host.
- The guides and the README read through by four new readers (Claude
  Code, Codex, a phone alone, Japanese): the setup guides say how to ask
  for a repair after a check, the Claude Code guide's update step stays
  in the session it starts in, the Codex guide names Codex's folder and
  settings file and the desktop app's way back to the lead, the phone
  guide asks for ChatGPT Plus or higher, warns that the GitHub app has
  no Copy for a raw file, and links to keeping the pasted rules current,
  and the several-machines guide says the memory must be on GitHub for
  another computer. The README's Update points to the Claude desktop
  app's remark. REFERENCE and OPERATE say `coord` is the helper the
  skills reach the record through, and the only one for a local record,
  while on GitHub plain `gh` also works; and that a lead runs on OpenClaw
  too. English and
  Japanese agree, and Japanese puts a half-width space between a digit
  and Japanese and around a link.

## 0.17.2

- Writes queued offline reach GitHub in the order they were queued: a
  write queued behind one that another `coord` is sending waits for it
  instead of going first. `coord push` says how many are being sent
  elsewhere and how many wait behind them.
- A queued write GitHub refuses when it is sent names itself (its kind
  and Issue, and the title of an Issue it opens) and says it was not
  written, on `coord push` and on the command that sent it.
- A write queued behind two or more earlier writes says they "still
  wait in the outbox", not "still waits".
- `coord checkout <mission> --decided-by` swaps the check-in for the
  freed entry in one step: when GitHub refuses it, the check-in stays
  and it says nothing changed, and when another lead's entry took its
  place it says so instead of claiming the Mission was freed.
- `--actor ''` stops with an error instead of falling back to
  `COORD_ACTOR`.
- The lead digest no longer says a needs-decision is still waiting when
  a `Decided-by:` note answered it in the same second.
- Moving a local record to GitHub stops, and a rerun goes on, when
  GitHub does not take a file the record holds; before, the move went
  on and its notes linked a file that was not there.
- A local record's refusals say `local record:` instead of `gh:`
  (`Not Found (HTTP 404)`, `Validation Failed (HTTP 422)` and the
  others), and a note on an Issue it does not hold says nothing was
  written, with no word about GitHub.
- A body given as `--body` that starts with a header line, or that
  would split a section, is refused naming `--body`, not a scratch file.
- `coord state` on a Mission with open Tasks warns with the exceptions:
  a revision a chat app asks for, and the permission mode.

## 0.17.1

- Two `coord` writes started at once on a GitHub record no longer end
  the second with exit 5 (`queued offline`) behind the first: the second
  waits while the first is sent, then follows it to GitHub itself. A
  write pays at most 8 seconds for this, and only when the write ahead of
  it was claimed in the last 8 seconds; behind one claimed earlier (its
  process died with it, or GitHub is slow) or one GitHub could not take,
  it queues at once with exit 5, as before.
- A lead on a new, empty Bunker memory needs nothing from `context/` to
  report and launch. It reports in the language you write to it in,
  unless `context/` names one. A worker's scratch and proof files go to
  `.proof/` in its own workspace, unless `context/` names a proof drop;
  the lead adds `.proof/` to the repository's `.git/info/exclude` once,
  and to a Codex worker's clone's. Before it removes a Task's workspace,
  it keeps what the record needs from `.proof/`, since the removal
  deletes it.
- The lead takes a Task's Constraints from its Mission and the target
  repository's own instruction file, not from its own memory of another
  repository; it writes the launch prompt with no backtick, `$` or `"`;
  and it makes a Task's workspace writable before removing it, since a
  Go module cache there has read-only directories.
- README, "Where rules live": a rule for one repository goes in that
  repository's instruction file, a Mission's limits in the Mission, and
  what outlives Missions in `context/`, where an entry for one place says
  so in its name and index line. `context/README.md` says the same for a
  new Bunker memory; an existing one keeps its copy, which you may
  replace with the plugin's `context/README.md`.

## 0.17.0

- A chat app that reaches Bunker memory only through its GitHub
  connector (ChatGPT in a project, by voice too) now opens a Mission as a
  draft and revises it. A new Mission gets `🎯 mission` and a body that
  starts with `v0.1 (YYYY-MM-DD)`, then Goal and Done when (D1, D2, …);
  it starts at `v1` only when you said in that chat that it is agreed.
  A revision changes only what you asked, raises the version line, and
  adds a note saying what changed. A draft is revised freely; it becomes
  `v1`, and a Mission from `v1` on is changed (`v1` to `v2`, and so on),
  only when you say the change is agreed. A Mission with an open Task is
  not edited from a chat, since its sessions work under that text: the
  chat leaves a `🙋 needs decision` note on the Mission with the change,
  for the lead to apply, and does the same for a change to `v1` or later
  that you have not called agreed. Task bodies, closing, Runs and `context/` stay with an agent
  that runs `coord`. The connector rules are revision 2026-11-23, and
  `muse.md` revision 2026-11-23 has Muse use them for a Mission too.
- To get the new rules: repair Bunker memory once from an agent that
  runs `coord` (`Repair Bunker memory`), which replaces its
  `connector.md`. Paste `connector.md` again into each ChatGPT project
  that holds a copy, and send `muse.md` to Muse again (and
  `connector.md` too, if Muse keeps its own copy).

## 0.16.0

- bunker no longer reads the repository's description (its About box) as
  your purpose. Setup on GitHub asks you nothing: it creates the
  repository with a fixed description, `Bunker memory: the record of my
  work with my agents.`, as the move to GitHub and the phone guide's link
  now do too. `coord doctor` has no description row, and the lead digest,
  with `--brief` and in the text read again after a compaction or resume,
  has no `Purpose:` line; `coord items --json` no longer carries the
  description. A lead weighs what it proposes against the Missions' Done
  when. An existing description is left as it is and simply no longer
  read. A direction that holds across all your work belongs in your
  agent's own instruction file (`AGENTS.md`, `CLAUDE.md` and the like).

## 0.15.2

- In Codex, the bunker-maintenance skill runs `coord` by the path bunker's
  Codex rules name, as the other two skills do, so setup after the restart
  runs it outside Codex's sandbox with nothing more to approve.
- When Codex runs `coord` in its sandbox before bunker's Codex rules are
  written (a first run that did not start with setup), its message says to
  type `Set up Bunker memory`, which writes them and makes the memory;
  `Repair Bunker memory` stays for rules that are already there.
- The Codex guide has the ChatGPT desktop app's path in its numbered steps,
  and the README's Install names it.

## 0.15.1

- In Codex, bunker's rules apply again on macOS. Codex matches a rule only
  when the command starts with the path as one plain word, and gives up
  on one that is quoted or escaped. 0.15.0 put the launcher in bunker's
  data directory, `~/Library/Application Support/bunker/codex` on macOS,
  and no command can write that path, with its space, as a plain word,
  so every helper call ran in Codex's sandbox and asked. The launcher now
  sits in the `bunker` folder of Codex's home (`~/.codex/bunker`), which
  the sandbox keeps read-only even when the home folder is the workspace.
  `codex/setup` refuses a Codex home whose path holds anything but
  letters, digits and `/._-` (a space, which a shell needs quoted), and
  the skills say to run the path alone and unquoted (no `2>&1`). When
  Codex runs a helper in its sandbox anyway, its message says to run it
  so before it says to repair.
- To move an existing instance: in Codex, type `Repair Bunker memory`
  once, approve writing the rules and the launcher, quit Codex, start it
  again and type `Check Bunker memory`. Later updates need none of this.
  The `codex` folder in bunker's data directory is no longer used; you
  may delete it.

## 0.15.0

- In Codex, bunker's rules are written once. They name a small launcher,
  `coord` and `lead-digest` in the `codex` folder of bunker's data
  directory, which runs the helper of whichever version of bunker Codex
  has installed; the new `codex/setup` writes the rules and the launcher,
  and with `--check` only compares them. Codex's sandbox cannot write the
  plugin's folder, and can write the launcher only when the workspace
  holds it, as it then can bunker's `coord` program beside it. An update is `codex plugin marketplace upgrade bunker`,
  a restart and `Check Bunker memory`: no repair and no second restart.
- In Codex, the skills and the lead's launch run `coord` and
  `lead-digest` by the paths the rules name, written out in full; when
  the rules name none (not yet written, or written by 0.14), by the
  plugin's own, which says to type `Repair Bunker memory`.
- Codex's guide says to go on with a lead after a restart with `codex
  resume`: a resumed session keeps its id, so it keeps the Missions it
  held, and a new session asks before it takes them over.
- To move an existing instance: in Codex, type `Repair Bunker memory` once,
  approve writing the rules and the launcher, quit Codex, start it again
  and type `Check Bunker memory`. Later updates need none of this.

## 0.14.1

- In Codex, a `coord` that its rules do not allow runs in Codex's sandbox,
  where it cannot download its program, write its cache or reach GitHub.
  That happens when bunker's Codex rules are missing (bunker installed
  without `Set up Bunker memory`, as from the ChatGPT desktop app) or name
  another version (after every update, until a repair), or when the
  helper was run by a path they do not name. `coord` and its launcher now
  say so and give the one thing to do: type `Repair Bunker memory`, then
  quit Codex and start it again. They queue nothing, and the
  skills tell the agent to pass the line on and stop, never to run `coord`
  from another folder or a copy.
- Setup and repair on Codex write bunker's Codex rules first, then ask the
  human to restart Codex and say the same again; a check compares them
  first. Codex's setup guide gains that restart before the setup proper,
  and its update line a second `Repair Bunker memory` after the restart.
- A Codex lead checks in and writes with `coord`, never `lead-coord`,
  which Codex's rules do not allow.
- To move an existing instance: if you installed bunker from the ChatGPT
  desktop app and never set it up in Codex, type `Repair Bunker memory` in
  Codex, approve writing the rules, restart, and type it again. In Codex,
  0.14.0 may have queued writes in a `github-*.db` under
  `$TMPDIR/bunker-<uid>/`, which no later command sends: after the
  restart, first ask Codex what the session that queued them was writing,
  and push only those still wanted; then have Codex run `BUNKER_DB=<that
  file> coord push --repo <Bunker memory>` for each, and approve running
  it outside its sandbox when Codex asks, since no rule matches a command
  that starts with `BUNKER_DB=` (`outbox empty`: none was left).
- `coord checkout <mission> --lead self` on a check-in held under this
  session's own name says so, instead of calling that session not live.

## 0.14.0

- A lead is its session, not a name: it passes `--lead self`, and
  `coord` reads the session id its host gives the commands it runs
  (`CLAUDE_CODE_SESSION_ID` in Claude Code, `CODEX_THREAD_ID` in Codex);
  the id is `<actor>/<session id>`. In OpenClaw a lead passes its session
  key. Start a Split lead with `/bunker:bunker-lead` in each window, and
  name the session as you like, at any time: nothing reads the name. A
  worker passes the whole id its launch gave it, as before.
- In Claude Code, the lead's writes go through the new
  `scripts/lead-coord` beside the bunker-lead skill, which hands `coord`
  this configuration directory's session list (`claude agents --json`,
  new option `--claude-sessions` on writes with `--lead self`). At any
  write or check-in to a Mission another session of the same actor and
  configuration directory holds, and the list shows that session not
  live (after `/clear`, which empties the session, so the human starts
  the lead again with `/bunker:bunker-lead`; or a lead ended and a new
  one opened), `coord` takes it over by itself in one compare-and-swap
  (of two sessions at once, one wins), says `took over Mission #N from
  <id>`, and adopts the old id, so the workers launched under it write
  on. Otherwise
  the write is refused with a `Not taken over by itself:` line saying
  why, for the lead to show the human. A Codex or OpenClaw holder is never
  taken over by `coord` itself.
- Board entries gain `Host:`, `Scope:` (a short hash of the Claude Code
  configuration directory) and `Adopted:` lines; `coord leads --json`
  adds `host` and `adopted`. The digest shows a session holder as a short
  id with its current label, and warns when it is not live here or runs
  in more than one process.
- A check-in made under a name moves to the session id at the lead's next
  write, when the live session with its id has that name or none has it.
  `--lead NAME` still works in this release, with a warning, and goes in
  the next. Update bunker on every computer that runs a lead.

## 0.13.0

- Several leads can run at once on one Bunker memory, each on its own
  Missions. A lead's id is `<actor>/<name>`, the name the human started
  it with (`/bunker:bunker-lead lead-site`), else `lead`; the lead passes
  only the name and `coord` adds the actor it writes as. New commands:
  `coord checkin <mission> --lead NAME` checks a lead in to a Mission, once
  (two at once: exactly one wins); with `--decided-by` it takes the
  Mission over on the human's word. `coord checkout <mission> --lead NAME`
  checks out; with `--decided-by` any session frees the Mission on the
  human's word, leaving a freed entry that refuses the freed lead's
  `--lead` (its workers stop at their next write, and the lead learns it
  from `coord`) until that lead checks in again on the human's word or
  checks out; a closed Mission's check-in goes with no flag. `coord
  leads [--json]` lists the check-ins. On GitHub they are Git refs under
  `refs/bunker/leads/` in the Bunker memory repository (not branches, not
  cloned); on a local record, a table in its file. Nothing goes into an
  Issue, and `coord export` leaves them out.
- Every `coord` write now takes `--lead` (a lead's name, or the whole id
  a worker's launch gave it) and first reads the board:
  while a lead has checked in to a Mission, a write to it or its Tasks
  without that lead's id exits 2, naming the lead, since when and the last
  change, and writes nothing. An empty board costs one read, any other
  two (the Issue's Mission comes from the cache); a held Mission the gate
  cannot read stops the write. `coord close`
  of a Mission checks it out. `coord remote add github` refuses while the
  board has an entry. Update bunker on every computer before a second
  lead starts: an older `coord` reads no board.
- The lead checks in to a Mission before it writes or launches there,
  gives its workers `--lead` in the launch prompt, and checks out when
  nothing of its own runs there (its workers finished and the next step is
  the human's, the Mission closed, or it hands over). So "Continue" from
  another session finds the Mission free, unless a worker runs there; then
  the session asks the human and, on a yes, frees it. Nothing ends a
  check-in by time.
- `lead-digest` shows `held by <id> since <time>, last change <time>` under
  each held Mission, notes when the holder's computer is this one and no
  live session has its name, warns about a closed Mission still held, and
  with `--missions 12,30` shows only those Missions (a lead started for
  them) and counts the others.
- "Two leads never act at once" becomes "two sessions never act under one
  lead id": a handover keeps the name, and with it the check-ins.
- The lead passes no `--actor` until a write is refused for want of one,
  and then the one that refusal names; it no longer guesses this
  computer's name for the digest or its writes.

## 0.12.17

- The lead needs no `jq`: the digest is `coord lead-digest`, and
  `lead-digest` and `lead-resume` run with `coord`, `gh` for a record on
  GitHub, and the shell. The digest shows the same lines as before.
- Before the lead asks the human to decide or to act, in a card or in
  prose, it records the question with `coord state` on the Issue that waits
  on it, so "Where are we?" in a new session finds it. A question about no
  one Task waits on its Mission: the workers' permission mode, asked once
  for the instance and kept in `context/`, is held on the Mission it was
  asked for until the human answers; a question about no Mission goes on
  an Issue opened for it.
- Recall reads a topic's newest state note and its Tasks through `coord`
  (`coord status`, `coord show`, `coord items --parent`), reading back over
  its notes and the replies left on the Issue together, newest first; only
  the path without `coord` reads them with `gh` and `jq`.
- `coord items` prints `closed` for a closed item, as `coord find` does,
  instead of `-`, which reads as open on an agent's turn.

## 0.12.16

- In Codex, each skill shows bunker's icon and a short name and line for
  people instead of its whole description: "Shared memory", "Set up and
  check memory" and "Lead session" (`skills/*/agents/openai.yaml`). What
  the model reads to choose a skill is unchanged.
- The marketplace entry carries the manifests' `author`, so all three name
  one author. The Claude desktop app's plugin page still shows no developer
  and a generic icon for Bunker, installed from its Git marketplace;
  nothing in bunker sets them.

## 0.12.15

- bunker has an icon: a cobalt square with a white b whose bowl has a
  cat's head cut out (`assets/art/icon/`). Claude Code finds it at
  `.claude-plugin/icon.png`; Codex shows it, with the name "Bunker" and
  bunker blue, from `extensions["com.openai"].interface` in the root
  `plugin.json`.
- The plugin's description says what bunker is now: "One shared memory
  for your agents.", what it keeps, and where (a file on this computer,
  or a private GitHub repository).

## 0.12.14

- Asked "where did we leave off?" with no topic, an agent lists what was
  touched last (`coord items --limit 5`, a new note included) and answers
  from the top item's body and newest note, so something it was told to
  remember on an unlabeled Issue is found; without `coord`, it lists the
  open Missions as before.
- Setup of a record on this machine goes on to the host step, so on Codex
  it writes bunker's Codex rules as setup on GitHub does.
- The Codex guide starts on this computer, as setup does: Codex alone, no
  GitHub account, `gh` or `jq`; the lead and GitHub move to Next. It says
  how to update (`codex plugin marketplace upgrade bunker`, then `Repair
  Bunker memory` for the rules).

## 0.12.13

- After a move to GitHub, `coord remote add github` counts what it sent
  from the record, so its summary no longer says "0 notes" when GitHub
  has not listed the new comments yet, and the next command reads the
  repository again instead of reusing the move's read (offline, it reads
  the cache the move built).
- The setup guides link "Models per role" and "A record on this machine
  only" in `docs/REFERENCE.md`, where those sections now are, and the
  README drops the hidden anchors that had stood in for them. The
  bunker-memory recall procedure points there too, instead of a SKILL.md
  section that does not exist.

## 0.12.12

- Moving Bunker memory to GitHub is one request ("Move Bunker memory to
  GitHub", or wanting it on a phone or another computer): `coord remote
  add github` with no name moves to `<login>/bunker-memory`, creating it
  private (description "My Bunker memory") when it does not exist and
  giving it, or an existing one with no commit, the four labels. It now
  carries the record's `context/` entries too, first, so a file past
  100 MiB has the commit its release needs; a file of the same path the
  repository holds otherwise stops the move before its first write. A
  repository named instead must be private, hold no Issues or pull
  requests, and have no commits or already have the labels. A refusal
  says what is on GitHub (the repository it just created, or a move
  already going on) and what to do. With `gh` missing or signed out it
  says so and writes nothing. The agent no longer asks for a
  description or a go-ahead, and no longer copies `context/` by hand. The
  Claude Code guide lists the human's three steps (a GitHub account, GitHub
  CLI, `gh auth login`), and the phone guide tells someone whose Bunker
  memory is on a computer to move it instead of making a new one.

## 0.12.11

- A new person starts on this machine: `Set up Bunker memory` makes a
  record here (`coord init --local`) and asks nothing about where. It
  goes to GitHub only when the human names a repository or asks for
  GitHub (a phone, another machine); that path is unchanged. The Claude
  Code guide needs no GitHub account, `gh` or `jq` to start, and ends
  with a new session answering "where did we leave off?" from the record.
  The Codex guide says `Set up Bunker memory on GitHub` to keep its path.
- No `gh` is needed for a local start: the launcher fetches coord with
  `curl` when `gh` is missing or cannot download; `coord version`,
  `context-check` and `init --local` run without it; with no record and no
  `gh`, `coord` and `coord doctor` say so and name `coord init --local`.
  A machine that keeps Bunker memory on GitHub (`--repo`, `COORD_REPO`,
  or a GitHub cache in bunker's data directory) is told to install or sign
  in `gh` instead, so it never starts a second record. The launcher's
  `curl` takes only `https`, redirects included, and gives up connecting
  after 20 seconds. `jq` is needed only by the lead's digest.
- "Remember this": the bunker-memory skill writes what the human asks to
  keep, or a decision they state, at once, without asking and without a
  launch, and says where it went. Each `coord` runs alone by its full path
  with `--actor`; `--body '<text>'` gives a short body inline, so a first
  note needs no file. bunker-maintenance starts only on the human's own
  words to set up, check, repair, share or move, never on a yes to another
  question.
- `coord note '#1'` (an Issue written as `show` and `find` print it) works
  like `coord note 1`; `find` and `turn` print `show note <id>` for a
  comment, so it does not read as an Issue number, and it runs as printed.
- No question about the cell: an actor's cell is this computer's name
  unless the human gave this place another one (OPERATE §9). A `coord`
  write with no actor, and the lead digest, name it (`--actor
  claude-code@<this computer>`); no guide or first run asks for it.
  A place you named before, with no `COORD_ACTOR`, now writes under this
  computer's name, so its own Tasks show once as held elsewhere; to keep
  the old name, set `COORD_ACTOR=<harness>@<old name>` there. A second
  machine joins with `Set up Bunker memory on GitHub` (the several-machines
  guide).
- In a record on this machine, `issue-new`, `body-set`, `section-set`
  and `close` refuse a malformed `--actor` (a guessed name in capitals,
  say), as a note does, instead of keeping it.
- The Claude Code and Codex guides give, as an option, the one line a
  person may put in their own `CLAUDE.md` or `AGENTS.md` so every session
  looks in Bunker memory before it works. bunker writes nothing there.

## 0.12.10

- Lead on a record on this machine: `lead-digest` reads Bunker memory only
  through `coord`, so it prints the same sections for a local record as
  for GitHub, and the lead skill's steps and its worker launch prompt work
  there too. The setup guides no longer skip the lead for such a record.
- A local record has `context/`: the folder of that name beside the
  record file. `coord init --local` adds its `README.md` and `INDEX.md`,
  `coord find` and `coord show context/…` read its entries, and `coord
  doctor` checks the two files; for a record made before, `Check Bunker
  memory` adds them. Moving the record to GitHub does not move them.
- `coord turn` names under each item the note that set its state (`show
  <id>`); `coord items --json` and `coord show '#N' --json` print the
  record and its Issues as GitHub lists them, for the digest.
- A read of a repository named with `--repo` or `COORD_REPO` that GitHub
  answers with Not Found now says it does not exist or cannot be read.
- `lead-digest` reads coord's cache, so a comment deleted on GitHub stays
  in it until `coord sync --full` (or `coord sync --issue N`).
- A local record shared with a group (`--shared-group`) shares its
  `context/` too: `coord init --local` creates it that way, and `coord
  doctor --fix --shared-group G` shares one made before.
- Moving a local record to GitHub: a step now copies its `context/`
  entries into the repository.

## 0.12.9

- Lead in Claude Code: right after a compaction or a resume, the plugin's
  `SessionStart` hook prints the human's turn and what is due into a lead
  session's context (`lead-digest --brief`). Other sessions get nothing,
  and nothing more is shown to the human. An instance that set up its own
  hook for this can remove it.
- `lead-digest --brief` prints only the purpose, the human's turn and the
  waiting items that are due, with the warnings about a public or moved
  record and comments by someone else.

## 0.12.8

- Lead: the core of the report format (when to send a report, the
  two-column table, the symbols, the decision card) is now in the lead
  skill itself, so it holds after a compaction. A status table is sent at
  start or on request; when the human's turn changes, only the changed
  rows; a decision card when a decision is needed; other replies are short
  prose. `report-format.md` keeps the finer rules.
- Lead: a procedure in `references/` is read again after each compaction,
  not once per session.

## 0.12.7

- The launcher also runs the binary an earlier version left when neither
  `gh` nor `curl` is there to fetch the new one. Its message for a failed
  download no longer tells a record on this machine to carry on with plain
  `gh`.
- Updating in Claude Code takes two commands: `claude plugin marketplace
  update bunker`, then `claude plugin update bunker@bunker`. An "always
  allow" given for `coord` by its full path names the old version, so
  Claude Code asks once more after an update.

## 0.12.6

- Codex: bunker's rules no longer allow every `gh api` call. They allowed
  any call, to any repository the `gh` login reaches, to run outside the
  sandbox without asking. Now only bunker's two scripts are allowed, and a
  plain `gh` call asks. Type `Check Bunker memory` in Codex (or set it up
  again) so it rewrites `rules/bunker.rules`.
- After a plugin update, when the new `coord` binary cannot be downloaded
  (no network, `gh` signed out), the launcher runs the binary the earlier
  version left, with one line saying so, and no longer stops.
- When `gh` is missing or signed out, `coord` now names the next step:
  where to get `gh`, `gh auth login`, or `coord init --local` for a record
  on this machine. A local record of an older schema names how to carry it
  over.
- `THIRD_PARTY_NOTICES` lists the licenses of what the `coord` binaries
  include; each release carries it.

## 0.12.5

- The worker launch (bunker-lead's `launch.md`) adds `--settings
  '{"autoMemoryEnabled":false}'`, so a Claude Code worker no longer starts
  with the lead's auto memory index: its record is Bunker memory. On a
  launch whose project has a large index this takes several thousand
  tokens off every worker's start. The launch prompt now puts scratch and
  proof files in the proof directory the launch added, no longer inside
  the worktree, where untracked files made a check of the changed files
  fail. A Codex or OpenClaw worker, whose launch adds no directory, keeps
  them inside its clone or worktree (untracked) as before.

## 0.12.4

- bunker-lead: a Mission the human agreed to can name a cell as opening and
  deciding its Tasks without asking. That cell's lead then, under that
  Mission only, opens Tasks of the kind it names and launches them, takes
  the next step on each worker notice or wake instead of reaching the
  human, and decides a worker's needs-decision that is recommended and
  reversible under the Mission's rules, recording `Decided-by: lead`
  (`record.md`, "A Mission that names your cell"; SKILL.md step 5,
  `workers.md` "Reach the human" and `openclaw.md` "On a wake" point to
  it). `needs-action` and everything else stay the human's, and a public
  write follows `publish.md` as before. Only the agreed Mission grants it:
  `context/`, a note or a Mission edit the human did not agree to does not.
  OPERATE §1 and §9 say so. Every other Mission is unchanged.

## 0.12.3

- `coord` remembers the token's login in the cache under a key of `gh auth
  token` (a truncated hash; the token is never stored), so with the default
  repository a command no longer asks GitHub for the login each time
  (`coord turn --no-sync`: about 370 ms to about 35 ms). After `gh auth
  switch` or a new token, the next command asks GitHub once, and a read
  that does not sync no longer marks authors against the earlier user; an
  App token gets the warning that authors are not marked.

## 0.12.2

- The worker launch prompt (bunker-lead's `launch.md`, which the OpenClaw
  procedure reuses) and OPERATE §10 say that a public write, to a public
  repository (an Issue, a pull request, a push to its branch, an edit of
  its text, a media upload), is the lead's: a worker whose next step is one leaves the commits and the
  proof files, sets the Task to needs-decision naming the head and the
  files, and stops. Having no push or upload access is how the cell's
  publish gate works, not an environment problem to fix. A worker had read
  it as one and asked for a fork remote and a publish config.

## 0.12.1

- A read from the cache that does not sync (`--no-sync`, or one within 10
  seconds of the last sync) makes no call to GitHub: it no longer reads the
  repository's visibility, or the token's user for the author marks, on
  every command. The sync reads them and keeps them in the cache, and such a
  read warns that the repository is public or was renamed from what the last
  sync saw. A cache from 0.12.0 gets them at its next sync. Writes, `sync`,
  `push` and `fetch` check the repository live as before.

## 0.12.0

- Bunker memory can be a file on one machine, with no GitHub behind it:
  `coord init --local [--name N]` creates `local-N.db` in bunker's data
  directory (`local-default.db`, or the file `BUNKER_DB` names). It is the
  record itself, and every `coord` command works on it with the same
  flags, refusals and exit codes and no GitHub call; `--repo` is refused.
  Items are numbered from `#1` and comment ids from 1, and a stored file
  is kept at `media/<sha256>.<ext>` beside it. `init` refuses a network or
  synced folder. Several agents on the machine share the file; for agents
  under other OS accounts, `--shared-group G` (or `coord doctor --fix
  --shared-group G` for an existing record) makes the folder `2770` and
  the files `0660`, and `coord doctor` shows the mode of the record, its
  `-wal` and its `-shm`. The README's "A record on this machine only" says
  which record a command uses.
- `coord export [--jsonl]` prints every event of a record or cache, in
  order, and `coord init --local --import FILE` starts a local record from
  it, with no network. [`docs/SYNC.md`](../../docs/SYNC.md) documents the form.
- `coord remote add github OWNER/NAME` moves a local record to a private,
  empty repository with the four labels: the Issues in number order, then
  every note, state, edit and close in the order written, with stored
  files committed to `media/`. A rerun goes on where it stopped. Once done,
  the file is kept as `local-N.moved-DATE.db` and every agent on the
  machine uses the repository from its next command.
- `coord find` and `coord show '#N'` work on a local record as on a
  cache, and the skills read an Issue's body with `coord show '#N'`.
- The bunker-maintenance skill sets up, shares and moves a record on one
  machine (`references/local.md`); the bunker-memory skill says what
  differs there, and bunker-lead that a lead needs Bunker memory on
  GitHub. Each agent's setup guide has a short section on it.
- Fixed: when 0.11 rebuilt a 0.10 cache, a Task folded before its
  Mission lost its parent in the cache (GitHub kept it). The cache now
  rebuilds once more on its first open, with no network, and keeps every
  parent.
- To use it: update the plugin. Nothing else changes for Bunker memory on
  GitHub.

## 0.11.0

- New command `coord find <words>`: searches the cache's Issue titles and
  bodies, notes and `context/` entries, in any language, and prints one line
  per Issue or entry. Each line has its state and title, the best matching
  passage, and what to `coord show` next, with how many more notes match.
  It matches any of the words. An Issue titled exactly as the words ranks
  first; then relevance (BM25: a rarer word counts more, a title match more
  than a body match, and more of the words rank higher), with open, waiting
  and closed, newest first, only breaking ties. When no line holds every
  word, it says so. `#N` jumps to an Issue. Its options: `--state`, `--turn`, `--kind`
  (`note`, `context`), `--label`, `--since`, `--until`, `--limit` (10 by
  default, at most 50) and `--json`. Queued writes are marked `(pending)`.
- `coord show` also takes `'#N'` (an Issue's state, title and body) and a
  `context/` path.
- Search ignores case, accents, and full-width or half-width forms: the
  cache keeps a normalized copy of each text (`casefold(NFKC)`) beside the
  original, and a trigram index over it. A 0.10 cache rebuilds these once,
  on its first open after the update, with no network; it takes a few
  seconds.
- The bunker-memory skill's recall procedure runs `coord find` before
  answering from memory, and says what its lines mean.
- To use it: update the plugin.

## 0.10.0

- `coord` keeps a cache of the record: one SQLite file per repository,
  `github-<owner>-<name>.db` in bunker's data directory (`BUNKER_DB`
  names another). GitHub stays the record, and the cache grants nothing.
  `status`, `show`, `digest` and `next-id` read it after a sync with
  conditional requests, with the same output as before; an unchanged record
  costs a few requests, and a sync less than 10 seconds old is reused
  (`BUNKER_SYNC_REUSE`). `--no-sync` reads the cache as it is; with GitHub
  out of reach a read says so and answers from the cache. If the directory
  cannot be written, `coord` uses one in `$TMPDIR`, else one in memory.
  The file can be deleted at any time while no write is queued, and `coord
  sync --full` rebuilds it; the old copy stays readable until the new one
  is complete, and its queued writes stay. A later `coord` refuses a cache
  of an older one that still holds queued writes, until that one's `push`
  sends them.
- A write GitHub cannot take (no network, GitHub down) is queued in the
  cache and exits 5 with `queued offline: <id>; do not run this again`. The
  next `coord` command, or `coord push`, sends the queue in order; GitHub
  refusing a queued write removes it with a message. `status`, `show` and
  `items` mark a queued write as pending. Agents read exit 5 as done, not
  as a failure to retry (the bunker-memory skill and the lead's record
  reference say so).
- New commands: `sync [--full] [--issue N]`, `push`, `turn` (open items
  on the human's turn), `items` (a filtered list from the cache), `init
  --github OWNER/NAME` and `version`.
- `coord doctor` also checks the cache: whether its directory is
  writable and on a local disk, whether it agrees with GitHub (`--fix`
  rebuilds it, or reads again an Issue whose state or 🎯 mission label the
  cache missed: GitHub does not always move `updated_at` for a label),
  whether GitHub is reachable (no network here is reported apart from
  GitHub answering with an error), and the writes still queued.
- Without `gh`, the launcher downloads the program with `curl` from the
  release's public URL, checked against `SHA256SUMS` as before.
- To use it: update the plugin; the first command after the update builds
  the cache with a full sync. With Claude Code's sandbox on, add bunker's
  data directory to `sandbox.filesystem.allowWrite`.

## 0.9.0

- `coord` is now a Go program behind a short bash launcher at the same
  path, with the same commands, flags, refusals, output and exit codes,
  `doctor` and `--fix` among them. It still reaches GitHub only through
  `gh api` and keeps no state. On its first run after an install or update,
  the launcher downloads the program for this machine and version from
  the bunker release `v0.9.0` with `gh release download`, checks it against
  the release's `SHA256SUMS`, and keeps it in `bin/` of bunker's data
  directory (`BUNKER_DIR`, else `~/.local/share/bunker`,
  `~/Library/Application Support/bunker` or `%LOCALAPPDATA%\bunker`). A
  failed download exits 2 naming its cause and the next step. `coord`
  itself no longer needs `jq` (`lead-digest` and the recall steps still
  do). Small differences: `--max-age` with no value now says
  "--max-age needs a value" (exit 2), a `--max-age` with leading zeros is
  read as decimal, and `context-check` lists files in byte order whatever
  the locale. To use it: update the plugin; the machine needs to reach
  GitHub once.

## 0.8.5

- bunker-lead in OpenClaw: Watch lists the wakes for a session that failed
  (in any Task state) or is done while its Task is open, and "On a wake"
  says what to do. For a done session, the lead reads the Task: a note the
  session left (a review's findings, say) is its report; with none, the
  worker stopped without reporting and the Task goes to needs-action naming
  the session. A failed session is handled like a gone one, and a Task
  already at needs-decision or waiting keeps its label and gets a note
  instead. Before this, a woken lead had no step for a done session and
  left it unseen until the no-change reminder.

## 0.8.4

- The product principle no longer says "no database". bunker still runs no
  server or bot; a local SQLite database may only be a cache of the record
  (or the record itself where GitHub is not used), and the cache grants no
  authority. Docs and manifest descriptions only; no behavior change.

## 0.8.3

- bunker-lead's "Claude Code workers" in OpenClaw no longer launches
  with a bare `claude --bg` through `exec`. On Linux, managed `exec` kills
  what a command leaves behind, so the supervisor that command starts
  dies with it, and every session in it, when the command returns. The lead
  launches only the way `context/` names: through a launcher that starts
  the session outside OpenClaw's process tree and returns once `claude
  agents --json` lists it (the allowlist admits it by path, since it cannot
  admit a dispatch wrapper such as `systemd-run`), or with `durable: true`
  where the release and the host support it. Where `context/` names
  neither, the Task goes to needs-action. The session id comes from
  `claude agents --json`. To use it: name the launcher or the durable
  launch in `context/`, and put the launcher on the exec allowlist instead
  of `claude --bg`.

## 0.8.2

- A lead in OpenClaw can run its workers as Claude Code background
  sessions: bunker-lead's `references/openclaw.md` gains "Claude Code
  workers", for a cell whose `context/` names Claude Code as its worker
  host. The lead runs launch.md's command through `exec` (working
  directory the worktree, `background: true` without PTY,
  `timeoutSeconds: 0`, another option between `--add-dir` and the prompt),
  reads the session id from the process log, and watches through one
  main-session automation whose condition trigger reads the open Tasks
  and `claude agents --json`, since Claude Code's idle notice does not
  reach OpenClaw. A session waiting on a permission prompt, no longer live
  or gone, or silent for the time `context/` names sets its Task to
  needs-action, with no retry. A supervisor that OpenClaw started ends
  with the Gateway, with its sessions, unless the launch is `durable: true`
  or the supervisor runs outside OpenClaw. To use it: name in `context/`
  Claude Code as the worker host, the silence time, and whether either of
  those applies; put the launch and the watch's commands on the exec
  allowlist; and create the automation. Leads in Claude Code and native
  OpenClaw workers are unchanged.

## 0.8.1

- The OpenClaw guide says how to update: `openclaw plugins update bunker
  --accept-capabilities`, then restart the Gateway. Without the flag,
  OpenClaw asks for consent again on every marketplace update and keeps the
  old version where nobody can answer.
- When the default `<login>/bunker-memory` is missing, `coord`, `coord
  doctor` and `lead-digest` no longer look for the repository under the
  default name before 0.7.0, and bunker-maintenance no longer mentions it:
  that hint goes, as 0.7.0 said it would. A missing default now reads only
  "does not exist or cannot be read". If your Bunker memory still has the
  old name, rename it to `bunker-memory` or set `COORD_REPO`.
- The diagrams in the READMEs and the several-machines guide call the
  Bunker memory node `memory`. What they draw is unchanged.

## 0.8.0

- The lead runs in OpenClaw as well as in Claude Code. bunker-lead loads
  where `claude` or `openclaw` is found (`requires.anyBins`), and its new
  `references/openclaw.md` launches each worker as a hidden subagent
  (`sessions_spawn` with the worker agent, `worktree: true` and the
  registered project's `projectId`, so the worker's file tools work in its
  managed worktree), watches it through completion announces, messages it
  with `sessions_send`, and says how an audit and a handover differ there.
  The Claude Code and Codex steps are unchanged. To move an existing
  instance to an OpenClaw lead: name the worker agent and each checkout's
  registered project in `context/`. Where an exec allowlist is used, the
  OpenClaw guide's step 2 now allows `lead-digest` and `lead-commit` too.
- `lead-digest` lists the sessions of each host found on the machine,
  Claude Code's (`claude agents --json`) and OpenClaw's (`openclaw sessions
  --all-agents --json --limit all`, every session, not the newest 100), names a host it could not read, and skips the
  section when neither is there. Its heading no longer mentions
  `ListAgents`.
- bunker-maintenance names its helper from `{baseDir}`, the skill's own
  directory, so it works where `allowed-tools` is ignored (OpenClaw).

- `muse.md` is now a short loader (revision 2026-11-02): the skill it
  saves has Muse read `skills/bunker-memory/connector.md` from Bunker
  memory in every chat and keeps only what Muse does differently, so a
  change to the shared rules reaches Muse with the next repair of Bunker
  memory and no re-send. Muse now answers `Check Bunker memory` too. For
  an existing Muse, once: repair Bunker memory from a computer agent if
  it has no `connector.md`, then send `muse.md` to Muse again (the Muse
  guide, step 2); Muse replaces the skill's two files and replies with
  the revision of `connector.md` it read. With no computer agent, send
  `connector.md` to Muse after it, in the same chat: Muse keeps it beside
  the skill, and you send it again whenever this changelog says to paste
  `connector.md` again.
- `coord doctor` checks Bunker memory's `skills/bunker-memory/connector.md`
  against the plugin's copy by its `Revision` line: a missing file or an
  older revision (or none) is a `fix` row, and `--fix` writes the plugin's
  copy, once, and reads it back. A newer revision there is left alone and
  reported, so a Bunker memory is never taken back by an older plugin. A
  ChatGPT project whose first line names that file now stays current with
  a repair; only a project that holds `connector.md` pasted needs pasting
  again.
- Bunker memory keeps no copy of bunker besides `connector.md`. Setup
  creates it as an empty private repository and `coord doctor --fix` adds
  the labels, `context/` and `connector.md`; it is no longer made from the
  bunker template. The phone guide's link makes an empty repository too,
  and its ChatGPT steps paste `connector.md` into the project, as a
  connector cannot write it. A session reads the skills from the installed
  plugin or from the bunker repository, never from Bunker memory.
  To move an existing instance:
  1. Type `Repair Bunker memory` in a computer agent: it writes
     `skills/bunker-memory/connector.md`.
  2. In each ChatGPT project whose first line names
     `skills/coordination/connector.md`, change that path to
     `skills/bunker-memory/connector.md` and check Bunker memory from the
     project, before anything is deleted: until then the project still
     reads the old file.
  3. Delete from Bunker memory what the template copied and you never
     changed: `skills/` except `skills/bunker-memory/connector.md`,
     `tests/`, `docs/`, `codex/`, `.github/`, the manifests and the rest.
     Keep `context/` and every file you wrote or edited yourself (a
     README or `AGENTS.md` of your own), and remove from them any
     instruction that keeps the copies in step with bunker.
- bunker-lead fits Codex's 8000-byte limit for a plugin skill's `SKILL.md`
  (past it, Codex cuts the rest): its procedures moved, unchanged, into
  `skills/bunker-lead/references/` (`launch.md`, `workers.md`,
  `record.md`, `publish.md`, `digest.md`), and `SKILL.md` names the one to
  read before each step. `$bunker:bunker-lead` starts it in Codex.
- bunker-memory fits Codex's 8000-byte limit too: its procedures moved,
  unchanged, into `skills/bunker-memory/references/` (`recall.md`,
  `read.md`, `runs.md`, `write.md`, `files.md`), and `SKILL.md` keeps the
  rules every session needs and names the file to read before each step.
  Nothing to do for an instance; `connector.md` and `muse.md` are
  unchanged.
- `lead-commit` goes ahead when the checkout's config has
  `branch.<name>.vscode-merge-base`, which VS Code writes on its own and
  git never reads.
- The Claude Code guide turns on auto-update for the bunker marketplace,
  which is off by default for it, and names `claude plugin update
  bunker@bunker` for updating by hand.

- The skills are renamed so each reads as bunker's: `coordination` is now
  `bunker-memory` (required), `mission-lead` is now `bunker-lead`
  (optional), and `bunker-maintenance` keeps its name. Their folders
  moved with them (`skills/bunker-memory/scripts/coord`,
  `skills/bunker-lead/scripts/lead-digest`); there is no alias for the old
  names. The lead's report format and handover steps moved, unchanged,
  into `skills/bunker-lead/references/`. VISION C4 now says host-specific
  procedures live only in the lead skill and in per-host files: how
  bunker-maintenance writes and reports bunker's Codex rules moved into the
  header of `codex/bunker.rules`.
  To move an existing instance:
  1. Update the plugin. Where you linked the skill folders by hand, link
     `skills/bunker-memory` and `skills/bunker-lead` of an updated bunker
     checkout or of the installed plugin in place of the old
     `skills/coordination` and `skills/mission-lead` links, then remove
     those. A copy of the skills kept elsewhere, Bunker memory among them,
     stays in the old layout, so do not link it.
  2. Start the lead with `/bunker:bunker-lead` in Claude Code with the
     plugin, `/bunker-lead` in Claude Code with hand-linked skills, and
     `$bunker:bunker-lead` in Codex. Change any script, alias or host
     permission rule that names the old skill or its folder.
  3. Codex: type `Repair Bunker memory`, which writes bunker's Codex rules
     again with the new paths, then quit Codex and run `codex` again.
  4. OpenClaw: add the new `coord` path to the exec allowlist
     (`openclaw approvals allowlist add
     "~/.openclaw/extensions/bunker/skills/bunker-memory/scripts/coord"`)
     and remove the old one (`openclaw approvals allowlist remove
     "~/.openclaw/extensions/bunker/skills/coordination/scripts/coord"`);
     rename a `skills.entries.coordination` or
     `skills.entries.mission-lead` key to `skills.entries.bunker-memory` or
     `skills.entries.bunker-lead`.
  5. ChatGPT and Muse: the text of `connector.md` and `muse.md` did not
     change, so nothing needs pasting again. Bunker memory keeps
     `connector.md` at `skills/bunker-memory/connector.md`: move the
     ChatGPT projects to that path as the entry above says (its steps 1
     and 2), and only then delete `skills/coordination/` from Bunker
     memory.
- No host asks the human to confirm a write to Bunker memory. A chat app
  writes what the human asked for, then says in one line what changed
  (the Issue, the heading and any label change, or the new Issue's
  number), or that the write failed; in voice too. A wrong write is undone
  forward: a later note, a removed label, an Issue closed as not planned.
  `Decided-by:` takes the time of the human's message that decided, asked
  once only when the chat shows none. Muse's own approval per GitHub call
  stays, as Muse's. OPERATE §2 says why: no record write deletes or
  publishes, and bunker's only paths that can disclose
  (`COORD_ALLOW_PUBLIC`, `lead-commit --push`) are human-gated by design.
  The README diagrams and the ChatGPT, phone and Muse guides say the same.
  Paste `connector.md` again into each ChatGPT project that holds a copy,
  and send `muse.md` to Muse again.
- Setup asks no yes either. bunker-maintenance creates Bunker memory once
  the human gave the one sentence on why the work exists, runs `coord
  doctor --fix` and writes bunker's Codex rules without asking (the host's
  own permission prompt stays), then says in one line what it created or
  added and how to undo it; a repair runs on the ask. The Claude Code and
  Codex guides, the README and the guide for several machines drop the
  "say yes" step. Agreeing a Mission at `v1` and the lead's commit and push
  still wait for the human.
- `coord` refuses a mention (an at-sign that starts a word in plain text)
  in any body, heading, title or header value it writes, and writes nothing
  (exit 2); the error names the next step. Like GitHub, it finds none in a
  code span, a fenced block or a URL, or in the at-sign inside an actor or
  an email address; a quote is plain text. `connector.md`, `muse.md` and
  OPERATE §2 say the same.
- Files of any type in Bunker memory, the same way from every host
  (OPERATE §9): a file is a note with a `Media:` line (link, type, size), a
  `Source:` line and a description in words. `coord store <issue> <file>`
  commits the file as `media/<sha256>.<ext>`, or makes it an asset of the
  release `media` when the contents API does not take it (GitHub refuses it
  as too large, or it is past Git's 100 MiB), then posts the note: an image
  embedded, any other type a link. A rerun writes nothing. `coord fetch
  <comment-id>` saves the files a comment links: a committed file or a
  release asset of the same repository. A host that cannot store a file
  posts the note with `Media: not stored (<type>)` and tells the human the
  file itself is not kept; humans do not attach files to Bunker memory.
  `connector.md` carries this as its File rule (revision 2026-11-06):
  repair Bunker memory with `coord doctor --fix`, and paste `connector.md`
  again where a ChatGPT project holds it pasted or Muse keeps a copy sent
  to it.
- A setup guide for a phone alone (`docs/setup/phone.md`), about 10
  minutes with ChatGPT and 15 with Muse. One link opens the repository
  form already filled in from the template. The app creates the labels the
  first time it uses them: one added line overrides the rules' "only labels
  the repository has". ChatGPT's project instructions are two lines that
  point at the repository's own connector.md instead of a pasted copy. It
  has no status line; its status stays in the README table. It sets up
  ChatGPT or Muse, and lists the other phone apps as reference only. Its
  ChatGPT route passed a trial on an Android phone on 2026-10-31 and is
  Supported. An account already connected to GitHub goes straight to
  github.com/settings/installations, and the guide says where the project's
  instructions are edited. The ChatGPT and Muse guides point to it for a
  reader with no Bunker memory, and their paste step adds the same line.
  `tests/docs-tests.sh` checks that the phrase the line quotes is still in
  connector.md and muse.md.
- README Get started keeps only the human's steps (a GitHub account, an
  agent's guide, one sentence and a yes, a check, a first Mission) and a
  status table: which agents are supported, being verified or not tested,
  and which can create Bunker memory. Install commands, the prerequisites
  and the `coord` command list moved out to the guides and `coord --help`.
  The Labels table carries each label's exact color and description, as
  setup creates them.
- Every setup guide is a user guide in the phone guide's shape: a one-line
  outcome and its time, What you need with the links to get each, Install
  as numbered steps of one action each with the exact text to type, a
  one-message Check, Next. Creating Bunker memory and naming the cell are
  Install steps the agent leads; no guide has a status line, which lives
  in the README table only. The ChatGPT guide's project instructions are
  the phone guide's two lines, on every device, with a step to paste
  connector.md in place of the first when it changes, and the
  desktop plugin as an option; OpenClaw's actor is one message to the
  agent, and an exec allowlist is one command; Several machines puts its
  steps first and the cells after them, sets `COORD_REPO` for a Bunker
  memory with another name, and says no if setup offers to create a
  second one. Several machines has its row in the README status table.
- Supported means a guide's steps and a first Mission passed on that
  version. ChatGPT is Being verified.
- `tests/docs-tests.sh` checks offline that every guide has the four
  headings and no status line, that each status-table row links a guide
  that exists, and that the README Labels table equals the labels `coord
  doctor --fix` creates.
- `coord doctor [--repo R] [--fix]` checks a Bunker memory's shape, one
  row per check (ok, fix, ask, info): that it is reachable under that name,
  private, has Issues on and a description, has the four canonical labels
  with their colors and descriptions, and has `context/README.md` and
  `context/INDEX.md`. It exits 0 when all is ok, 1 when `--fix` has work
  and 3 when something is the human's to do. `--fix` only creates: a
  missing label, and a missing `context/` file from the plugin's own copy,
  each read back. It never renames, edits or deletes, never changes the
  repository's settings, and does not retry a refused write. Without a
  `🎯 mission` label it writes only to a repository with no Issues that is
  empty or made from the bunker template, and it names the repository and
  the list before the first write.
- A third skill, bunker-maintenance, sets up, checks and repairs Bunker
  memory through `coord doctor`: "set up Bunker memory" asks the one
  sentence, creates the repository from the template after one yes, runs
  `--fix` at most once and reports what is left as the human's step;
  "check Bunker memory" writes nothing; after a bunker update, the check
  also reads the installed changelog's top section. On Codex it renders
  bunker's Codex rules for the installed plugin, compares them with the
  file Codex reads, and writes them after a yes.
- mission-lead's First run moves to bunker-maintenance Setup; the lead
  still never adds labels to a repository without `🎯 mission`.
- `connector.md` revision 2026-10-28: a read-only Check (privacy,
  `context/INDEX.md`, the four labels, this file's revision) and a shorter
  text. Paste it again into each ChatGPT project.
- Muse joins bunker (`docs/setup/muse.md`, Supported): connect
  Muse's GitHub connector to Bunker memory alone, then send
  `skills/coordination/muse.md` (revision 2026-10-28) in a Muse chat. Muse
  saves it as the custom skill `bunker_memory` with one memory line and
  writes as `muse@app`. Reads cost no approval; each comment read costs
  one, with no "always allow"; a note costs two on an Issue with
  comments; a state also needs one for the labels: two in all on an
  Issue with no comments yet (Muse skips the comment read), and three
  expected on an Issue with comments, as for a decision (not measured);
  notes are in English.
  Copy `muse.md` from GitHub in the phone's browser: the GitHub app has
  no Copy for the raw file. Send `muse.md` again whenever this changelog
  says it changed.
  `tests/docs-tests.sh` checks that it holds every `connector.md` rule it
  does not replace.
- To move an existing instance: on Codex, say "repair Bunker memory"
  instead of running the four rules lines, which the guide no longer has
  (a check reports stale rules; a repair writes them after your yes).

## 0.7.0

Breaking: the default record repository is
`<login>/bunker-memory`, no longer `<login>/hq`.

- `coord`, `lead-digest`, the coordination skill's Recall commands and
  `connector.md` resolve the repository by one rule: `--repo` (or the one
  the human named), else `COORD_REPO`, else `<login>/bunker-memory`, where
  `<login>` is the account `gh` or the connector is signed in to. `coord`
  had no default before; it still never takes one from the checkout.
- When the default is missing or unreadable, `coord` and `lead-digest`
  stop and write nothing. If `<login>/hq` exists, they say it may be the
  record under the former default name (this hint goes one release later).
  A `coord` write to the default also needs its `🎯 mission` label, so an
  unrelated repository of that name is never written to.
- A repository answering under another name (renamed or transferred):
  `coord` refuses to write through the old name, naming where it came from
  (`--repo`, `COORD_REPO` or the default) and the new name; reads and `lead-digest`
  warn. A plain `gh api` write through an old name follows GitHub's
  redirect silently, so change every place that names it.
- `coord note` and `coord state` exit 1 with "nothing written" when a post
  fails and no matching comment shows on read-back; before, `coord`
  printed an empty comment id and exited 0.
- The record is called Bunker memory (「Bunker の記憶」) in the docs, the
  skills and `connector.md`, instead of "the HQ", and agents say "reading
  Bunker memory" or "written to Bunker memory" rather than its GitHub path.
  A chat app still writes the repository's full name once, in its first
  text answer, and never reads it aloud. `connector.md`'s placeholder is
  `<MEMORY>`.
- ChatGPT guide: in the desktop app, ask about earlier sessions inside the
  project. A plain chat there loads the coordination skill but may answer
  from ChatGPT's chat memory without reading Bunker memory (seen on 0.6.1,
  while the same question passed inside the project on the phone and the
  desktop).

To move an existing instance:

1. Update bunker on every host that uses the instance, at the same time.
2. Rename the repository on GitHub (Settings → Repository name, or
   `gh api -X PATCH repos/OWNER/hq -f name=bunker-memory`). A rename keeps
   Issue numbers, sub-issues, comments, labels and authorship.
3. Paste the new `connector.md` into a ChatGPT project at once: search
   does not follow a rename, so ChatGPT cannot read the record until then.
4. Point clones at the new URL (`git remote set-url origin …`).
5. Change every `COORD_REPO`, `--repo` and chat-app line that names the
   old name, or remove it when the owner is the account `gh` uses.
6. Do not create a new repository under the old name.

Keeping the old name works too: set `COORD_REPO=OWNER/hq` on every host
and name it in the chat app's instructions.

## 0.6.1

- The coordination skill loads again in hosts that parse its frontmatter
  strictly (Codex, the ChatGPT desktop app). Its description had `: ` in a
  plain YAML value since 0.6.0, so they skipped the skill and answered
  recall questions from their own memory. A test now checks every skill's
  frontmatter for it.

## 0.6.0

Recall an earlier session from the HQ; ChatGPT by chat and voice through its
GitHub connector; cells across machines; OpenClaw and Codex as hosts; and a
README that opens as a landing page.

- Connector rules: three answer rules near the top of `connector.md` (name
  the HQ, cite each Issue by number and version line, answer from the
  record and, when the words name no topic, list up to three open Missions
  and ask), after a phone test where ChatGPT skipped all three from the
  middle of the Recall paragraph. The skill's own recall step also asks
  which Mission instead of picking one from memory.

- ChatGPT project setup is one whole file: the connector rules moved from a
  section of the coordination skill into `skills/coordination/connector.md`,
  which names its defaults (the HQ `<login>/hq`, the actor `chatgpt@web`).
  You copy the file with GitHub's copy button and paste it unchanged,
  instead of selecting a range of the skill. The skill points to the file.

- Recall (coordination skill, Recall an earlier session; Through a GitHub
  connector, Recall): when the human refers to work from an earlier
  session, the agent searches the HQ's Issue titles with their words, reads
  only the top hit's body, and answers citing it, then reads deeper only
  as the talk continues. The skill's description now names those openings,
  so hosts pick the skill for them. Each read passes `-X GET`, so a
  read-only allowlist runs it.

- ChatGPT by voice: the ChatGPT guide gains "Talk it through by voice"
  (hands-free with the GitHub plugin always allowed and limited to the HQ,
  a spoken read-back and a spoken yes before each write, screen steps only
  while parked), and the connector rules read each write back in voice and
  say a write is done only after the connector returned it.

- README is a landing page in two parts. The opening asks whether you have
  wanted to combine agents (plan with ChatGPT by voice in traffic, build
  with Claude Code while talking it over by voice at the desk, continue with
  Codex, talk the day over on the drive home), shows agents without bunker
  (each a silo) and with it (one memory behind them all), lists what that
  brings (each agent where it does best, coding agents' limits saved, work
  without a screen, nothing lost between sessions, one machine or many,
  nothing to run), and draws one such day as a sequence. Part 1, Memory,
  maps each GitHub feature to its meaning in bunker, draws it, and shows
  three example setups (one agent and a phone, two agents taking turns on
  one Task, several machines) with who each suits and what it gains. Part 2,
  Lead sessions, covers the optional mission-lead skill. Get started is the
  first-time setup only: what you need, three steps to create the HQ with
  Claude Code or Codex, then one table that adds the rest of your setup (the
  other coding agent, OpenClaw, ChatGPT, your phone, another machine). The
  reference sections are grouped by part. Install moved to `docs/setup/`:
  one page each for Claude Code, Codex, OpenClaw and ChatGPT, and one for
  several machines and accounts (cells, OS accounts, macOS, Linux and
  Windows, adding a cell), each with a Japanese copy. Every diagram shows
  the human, and every arrow is labeled with what its source does.
- Connector writers (coordination skill, Through a GitHub connector;
  OPERATE §10): a chat app whose only way to GitHub is a connector, such
  as ChatGPT's GitHub plugin, writes notes, states, decisions and new
  Issues by hand in the `coord` comment form, and shows each write to the
  human first. docs/setup/chatgpt.md has the ChatGPT setup; on the web and phone, a
  ChatGPT project carries the skill's connector section, since a plugin
  added from a marketplace stays on the computer it was added on. No comment mentions anyone
  (OPERATE §2).
- Cells (README, Cells; docs/setup/several-machines.md; OPERATE §1, Take over): a cell is a unit with its
  own credentials, workspace, harness and memory. `Actor:` is always
  `<harness>@<cell>` (OPERATE §9); the short host name is no longer the
  default, since two cells can share one host. A Task's holder is the cell
  that wrote its latest `Session` note (`Review session` notes do not
  count; a Run does not move it). Work on a Task, other than a Run, starts
  with a `Session` note, the lead's own work included, and a `Cell: <cell>`
  line in Constraints aims a Task at a cell. Ask the human before taking
  over a Task another cell holds when it has no state label and a comment
  in the last 3 hours; after 3 hours with no comment, any cell may take it
  over with its own `Session` note.
- Participants (OPERATE §10): writers write through REST; report-only
  participants return a pull request, a branch or a URL, which the holder
  summarizes on the Task with `Via: <harness>@<cell>`. Publishing belongs
  to each cell's own gate; bunker does not restrict where a cell
  publishes, what it publishes stays within the Task's authority, and the
  record itself stays private. mission-lead's "Publish to a public
  repository" is now the procedure for a cell whose gate is the host's ask
  rule.
- Hand-off and workspaces: a worker that pushes notes `WIP: <repository>
  <branch> <head>` (OPERATE §3), the repository as `OWNER/NAME` or a URL,
  and its end-of-session note carries it.
  One Task, one session, one workspace (a worktree, a clone or a folder).
  An output outside git is an `Artifact: <url>` line in the Task's Result;
  there is no artifact store.
- `context/`: a shared resource is a `type: fact` entry titled `Resource:
  <name>` (where it is, its arbiter, how to use it, which cells use it).
  Run `git pull --rebase` before pushing `context/`, and append `INDEX.md`
  lines at the end of their section.
- `coord issue-new` refuses a second Task for the same upstream item: when
  the body has an `Upstream: <ref>` line and an open Issue with another
  title has the same line, it writes nothing and exits 3. A rerun with the
  same title and body is still a replay. It reads the open Issues once, as
  before.
- `lead-digest --actor <harness>@<cell>` (or `COORD_ACTOR`) names the lead's
  cell. An open Task whose latest Session note names another cell leaves
  "open tasks with no named session" and shows on one `held by other
  cells` line; with no cell set, one line says so.
- OpenClaw installs bunker as a Claude bundle (README, Install:
  `openclaw plugins install bunker --marketplace masatohoshino/bunker`).
  coordination loads where `gh` and `jq` are on the PATH; mission-lead
  loads only where `claude` is, so an OpenClaw agent gets coordination
  and not the lead. The skill names its helper as
  `{baseDir}/scripts/coord`, in the skill's own directory wherever the
  host installed it, run by that full path. Claude Code loads both skills
  as before.
- On a notice that changes nothing, the lead still checks the worker's
  `waitingFor` but ends the turn without a message, instead of a one-line
  reply in the human's chat. Subscriptions stay on every instruction, so a
  worker that stops without reporting still reaches it.
- The README has a Japanese version (`README.ja.md`) and an architecture
  diagram (`assets/`); both come with the template.
- Models per role, optional and off by default: sessions run on the host's
  default model and effort. The human may write a model table in
  `context/`, with at most one row each for `worker`, `review` and
  `audit` (host, model, effort). The lead launches that role on the row's
  host and adds the row's flags: `--model` and `--effort` in Claude Code,
  `-m` and `-c model_reasoning_effort=` in Codex. A role the table does
  not name gets no flag. The lead's own model is the human's choice when
  they start it.
- Seeing workers by name in the Claude app and the Desktop sidebar is a
  setting the human turns on once (Quick start: Remote Control for all
  sessions), not a flag on each launch. The lead's report and the digest
  show every worker either way.
- Codex runs the basic flow. `codex/bunker.rules`, written into
  `$CODEX_HOME/rules/` by the Quick start's Codex install step, lets `gh
  api` and the installed plugin's `coord` and `lead-digest` run outside
  Codex's sandbox without asking. The lead's `codex exec` worker launch
  asks once per worker. mission-lead has a per-host table for launching,
  continuing, stopping and committing a worker.
- Commits (OPERATE §3): a worker whose sandbox lets it write `.git`
  commits and pushes its own work and notes the branch and head. When the
  sandbox keeps `.git` read-only, as Codex's does, the worker leaves the
  change, notes the exact `lead-commit check <clone> <path>...` line and
  a proposed commit message, and sets `needs-decision`. The lead commits
  it with `lead-commit` (mission-lead), one tested command in place of
  prose steps. `check` refuses a planted hook, a local config key that
  can run a program or redirect the push, staged changes, a new, changed
  or deleted `.gitattributes`, `.gitmodules` or `.lfsconfig` anywhere in
  the tree (an unstaged `.gitattributes` already applies to `git add` of
  other files), a rewritten `.git` file, and a symlink out of the tree or
  into `.git`; it lists what will be committed and what is left out.
  After the human's approval, `commit` commits exactly the named paths
  with the lead's message file, with hooks and fsmonitor off, and pushes
  only with `--push`, never with force. It never guesses an identity:
  when the clone's config chain has none, `check` says so and
  `--identity-from <checkout>` lends one. A failed commit leaves nothing
  staged.
- Fewer permission prompts on a first run: the mission-lead skill
  pre-approves `lead-digest` and `coord` for the turn that invokes it, runs
  each command alone, reads no environment variable (`coord` reads
  `COORD_ACTOR` itself), keeps body files in the working directory, and
  takes the 404 from the digest's output instead of asking `gh` again. It
  no longer replaces the copied README (the purpose lives in the
  repository description) or offers to delete GitHub's default labels.
  The Quick start says to choose "Yes, and don't ask again".
- The lead shows a drafted Mission and waits for the human's yes before
  opening it at v1.
- `lead-digest` lists only the sessions a Session note in the repository
  names, so another instance's sessions with the same Task numbers stay
  out; it counts the others in one line.
- The Quick start is three human steps (install, `/bunker:mission-lead`,
  give it a mission); on its first run the lead asks for the purpose and
  creates the private `hq`. Without exports, `lead-digest` reads
  `<login>/hq` and names the repository it read, and the actor's instance
  is the short host name.
- The README opens with the goal ("Set the missions. Your agents see every
  one through."), says what bunker is, and shows a `lead-digest` example;
  the plugin description matches, and the broken CI badge is gone.
- VISION.md states bunker's vision, purpose, boundaries and four criteria
  anyone can check, and where the name comes from.
- The repository description is the instance's purpose: `lead-digest`
  prints it on its first line when it is set (nothing when it is empty),
  and the lead weighs proposals and reports against it, or against the
  Missions' Done when without one. The lead's first run sets it when it
  creates the repository.
- Five rules against adding what has no effect: bets, spikes and numbers
  under Mission in the README; Added and Cut lines in a Mission's
  Evaluation (mission-lead). A report holds only progress, proposals and
  unavoidable stops.
- Fixes from a README-only first run: `context/INDEX.md` ships empty but
  for its heading, so a new instance's first read finds it; the Result
  added at close needs no agreement or revision comment; Install fetches
  `coord` from bunker, which exists before your HQ does; and the Quick
  start shows the REST `generate` call for a cloud session, where `gh repo
  create` (GraphQL) is refused.
- The mission-lead skill points to the host's docs instead of restating
  the Remote Control server wrapper, the respawn and resume steps, and a
  label-polling loop.
- The mission-lead skill has a report format: per part a bold title and a
  two-column table (one symbol or digit, then the bold name, the state word,
  the next step with its date, a short link), six state symbols in a fixed
  order (🔴 🙋 ✋ 🚧 ⏳ ✅), changes in a separate ⚡ table, and a decision
  card with numbered options, a default for reversible choices and a reply
  example. It is written in the human's language with the same structure,
  with English and Japanese examples. The lead's report is where the human
  looks, and the human's-turn search is the record under it. Reports go out
  when the human speaks or something changes, not every few hours, and
  quiet hours are gone: only the 🔴 kind interrupts, at any hour.
- Mission and Task titles start with the short plain name, without
  `Mission — ` or `Task — `: `🎯 mission` and the parent show the kind.

- `coord issue-new --title T --body-file F [--parent N] [--label L]...` opens
  a Mission or a Task, adds its labels and makes it a sub-issue of the
  parent, each read back, and prints its number and URL. It opens Issues
  only in a private repository, read live, and `COORD_ALLOW_PUBLIC` does not
  apply to it, so the lead and workers open coordination Issues without the
  ask rule that guards public writes. An open Issue with the same title and
  body stands in for the new one, so a rerun opens nothing and finishes the
  labels and the parent; the same title with another body exits 3. An
  unknown or state label, an empty title or body, and a closed parent are
  refused before anything is written. The README and both skills open
  Missions and Tasks this way.
- `lead-digest` gives an app-opening instruction when a session waiting on a
  permission prompt has no id, and reads up to five pages of recently closed
  Issues for Flow counts and lead times.
- The worker launch passes `--add-dir` for each directory outside the
  worktree that the Task names and for the instance's proof drop (one
  directory per Task for proof files, named in `context/`), so in auto mode
  the worker reads and writes there without a permission prompt and the
  lead no longer copies proof files by hand. An added directory is
  writable, so never home, a configuration directory, a shared checkout or
  another Task's worktree. `--add-dir` takes every word up to the next
  option, so the template keeps another option between it and the prompt.
  The launch prompt tells the worker not to retry an action the auto mode
  classifier refuses, but to set the Task to needs-action with a note
  naming it and stop, since repeated refusals fall back to a prompt nobody
  answers.
- The lead runs inside a Remote Control server (`claude remote-control
  --spawn same-dir --name lead`, kept running by a small wrapper the
  instance's `context/` names), so the human starts a new lead from the
  phone and a server restart, for a Claude Code update for example, keeps
  the sessions and their phone links. "Hand over the lead" gives the steps:
  open a new session from the app, `/rename lead`, run the skill, end the
  old lead with `/exit` and check `claude agents --json` that it is gone; a
  server-mode session has no short id, so `claude stop`, `attach`, `logs`
  and `respawn` do not reach it. "Publish to a public repository" now has
  the lead run each public write itself, alone and in the exact form of a
  host ask rule, which prompts the human on the phone, desktop or terminal
  even in auto mode; a write that matches no ask rule is not run by the
  lead, and `!` lines remain for a lead with a terminal. The lead confirms
  the result on GitHub and notes the approval, since it cannot see whether
  a prompt was answered.
- No fixed limit on open Tasks: the lead sets how many run at once from the
  resources they share and from measured flow, and `waiting` Tasks or Tasks
  with no live session do not count. `lead-digest` drops the "over three
  open tasks" warning and adds a Flow section: the open Issues that are not
  Missions by whose turn it is, with the median and longest time in that
  state and how many of the agent's have a live session, and the lead time
  of the completed among the last ten closed. It warns about a live session
  waiting on a permission prompt, and shows the time in state and age of
  each open Task and each other open Issue that is not a Mission.
  A Task notes a change to a shared resource (repository settings, CI, a
  device's setup, a shared checkout) on each open Task it affects first.
- The lead skill sends fewer messages and repeats less work. It subscribes
  to a worker again together with its next instruction, or once
  `claude agents --json` shows it busy, never to one still idle (that
  returns the same notice at once), and polls labels only while the human is
  expected to reply on an Issue, every 5 minutes. On a notice it reads
  `waitingFor`; a worker stopped on a permission prompt is restarted with a
  way around it, and failing that its Task becomes `needs-action` to attach
  in a terminal. The launch prompt asks workers for one command per call,
  absolute paths, `git -C`, no broad searches under home or configuration
  directories, and scratch files inside the worktree. A new "Reach the
  human" section: only what the human can still change goes out at once,
  the rest waits for the human or goes in a numbered batch every few hours,
  quiet hours (named in `context/`) allow only the at-once kind, and
  follow-ups on one Task share a message. Preferences the human states in
  conversation are written down when said. Compaction counts as a handover:
  move what is only in context to GitHub before it.
- `coord` writes only to a private repository: every write reads the
  repository first and exits 2 when it is public or its visibility cannot be
  read, unless `COORD_ALLOW_PUBLIC=OWNER/NAME` names it. Reads and
  `lead-digest` warn about a public repository, unless that variable names
  it. `coord status`, `digest` and
  `show`, and the `lead-digest` Warnings, mark comments by someone other than
  the token's user (`author:`), posted through a GitHub App (`app:`), or
  edited (`edited`). `SECURITY.md` states the trust boundary and the gaps it
  leaves open.

- The docs call the person who decides "the human" throughout and no longer
  say "operator"; authority comes from a launch. Agents use the same word,
  because to a launched worker "the user" would mean the lead that
  launched it.
- The default name of a coordination repository is `hq`, and further ones are
  `hq-<effort>`. Quick start creates it from the template
  (`gh repo create hq --private --template masatohoshino/bunker`), and the
  examples use `OWNER/hq`.

## 0.5.0

Missions and Tasks, a lead skill, and writes that are safe to run twice.

- Work is now a **Mission** (a parent Issue whose body holds what was agreed,
  under a version line) and its **Tasks** (sub-issues, one activity each,
  closed with a Result). Four labels (`🎯 mission`, `🙋 needs decision`,
  `✋ needs action`, `⏳ waiting`) say what each open Issue waits on, so the
  human's turn is one Issues search. The README explains how to write them.
- Runs stay for handing one execution to a worker outside the lead's
  sessions; the lead's own sessions log notes on the Task instead.
- New `coord` writes, each read back and safe to repeat: `note` posts a log
  entry with the marker and an `Actor:` line (`--key` skips a note that is
  already the latest comment, `--decided-by` records a human decision), `body-set`, `section-set` and `result-set` replace a body
  or one `## ` section from a non-empty file, `state` sets or clears the one
  state label together with the note that says why, and `close` refuses a
  missing or placeholder Result.
- New `mission-lead` skill for the session that talks with the human,
  launches one worker session per Task, records decisions, and hands over
  from the record. Its read-only `lead-digest` prints the human's turn, due
  waits, Missions ready to close, open Tasks, local background sessions, and
  warnings.
- Everything documented runs over GitHub's REST API, so it works from a cloud
  session where GraphQL (`gh issue`, `gh pr`, Projects) is refused.
- The project is renamed from `coordination-repo` to **bunker**. The
  repository is `masatohoshino/bunker`, and the plugin and its marketplace are
  both `bunker` (`/plugin install bunker@bunker`). The `coord` helper and the
  `coordination-repo:*` comment markers keep their names.

## 0.4.0

Shared memory, and the same shape as the other agent-skill repositories.

- `context/` is now the shared memory of the people and agents on a
  coordination repository: `context/INDEX.md` lists every entry on one line,
  and each entry carries `type`, `source`, `verified` and `status` front
  matter. Decisions are superseded by new entries, never rewritten. Outside
  text is summarized and linked, never copied in.
- New `coord context-check [DIR] [--max-age DAYS]`: a local, offline lint that
  reports unlisted entries, broken index links, invalid front matter, and
  active entries not verified within 90 days (by default).
- `docs/OPERATE.md` §7 adds the session routine (start from the index and the
  Work Item's Runs; end with a result, new Work Items for discovered work, and
  `context/` entries for durable knowledge) and makes an agent's own memory a
  recall cache behind `context/`.
- `Actor:` may name the instance (`claude-code@laptop`) when one agent runs in
  several environments; `coord result --actor` accepts it. `context/` commits keep the co-author trailer each agent
  adds by default, so GitHub shows the agent's account on them.
- Packaged as a plugin: Agent Plugins 1.0 `plugin.json` and a Claude Code
  marketplace. The helper moved from `bin/coord` to
  `skills/coordination/scripts/coord`, beside the skill that uses it.
- Added `VISION.md`, `SECURITY.md`, `CHANGELOG.md` and an MIT `LICENSE`;
  removed the `CLAUDE.md` shim (Claude Code reads `AGENTS.md`).

## 0.3 and earlier

Run comment schema v1, the stateless `coord` helper (`status`, `next-id`,
`show`, `digest`, `request`, `result`), Run id collision handling and the
Supersedes chain. See the Git history.
