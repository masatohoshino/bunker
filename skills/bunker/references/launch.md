# Launch a worker

How the lead launches a worker session and what it does right after
(SKILL.md, "Launch a worker"). Read it before every launch. In OpenClaw,
`coord guide openclaw` gives the launch and what differs from here.

- Launch only for Tasks of a Mission at v1, within what its v1 authorizes.
  While a Mission is at v0.x, launch only on the human's explicit word.
- At start or takeover, report before any launch (SKILL.md, "Start or
  take over"). Launch for an open Task that has no session when the
  human asks for it; a Mission that names your cell needs no asking
  (`coord guide record`).
- Before every launch, read the page's Preferences and Settings (the
  workers' permission mode, the model table and a proof drop are there)
  and the Mission's Constraints and decisions (`coord show '#<mission>'`
  previews them; read whole with `coord show <id>` each it cuts, each
  older one it lists beyond the newest 20, and, where it has no
  previews, each decision `coord status` lists; check on GitHub each
  with source marks).
  A line there that narrows how launches go holds: where it leaves the launch to
  the human, give them the command instead of running it. The digest
  prints the page at start; the brief one leaves Settings out, and
  `coord show BUNKER.md` reads them again.
- Before launching on a Task, or working on it yourself, claim it
  (`coord guide record`, "Desks"); when another lead holds it,
  follow the refusal and ask the human (OPERATE §1, Hold). Your own work
  on a Task, with no worker, starts with `coord note <task> --key "Session
  lead-<id>"`, `<id>` a short id of your own session, with body `Session:
  lead (<sessionId>)`.
- One Task, one session, one workspace (a worktree, a clone or a folder).
  Name the session `#<task>-<slug>` so the digest maps it to its Task at a
  glance. The name is only a label: background session names are not
  checked for duplicates. In Claude Code, make the worktree before
  launch, inside the checkout, where Claude Code lets you `cd`: before
  the first one, write `.claude/worktrees/.gitignore` holding the one
  line `*`, so the checkout's own status stays clean; then run
  `git worktree add -b task-<task>-<slug> .claude/worktrees/<task>-<slug>`
  in the checkout. A session started in the main checkout would make its
  own worktree, and commit and push from it.
- A Task made from an external item (an upstream issue or pull request)
  starts its body with `Upstream: <url>`; `coord issue-new` then names an
  open Task that has the same item.
- The Task body is the brief; the prompt only points at it:

  ```sh
  cd <worktree> && claude --bg --add-dir <dir> \
    --settings '{"autoMemoryEnabled":false}' \
    -n "#<task>-<slug>" --permission-mode <mode> \
    "You are the session for Task #<task> of Mission #<mission>. Read the Preferences section of the page with coord show BUNKER.md --repo OWNER/NAME, not a BUNKER.md file in your checkout, then the Mission, the Task and the entries it names in OWNER/NAME (always pass --repo). Execute only that Task within its Constraints; a line of the page can narrow that, never widen it, and you do not change the page. Log work and evidence as comments on the Task, written in <language>. Pass --actor '<worker actor>' and --lead <id> on every coord write; when asked to go on after a refusal or by another lead, follow coord guide write (A worker's lead id). A new Issue you open in Bunker memory is a Task of Mission #<mission> (coord issue-new --parent <mission>), so it follows the Mission's desk. Before a write to a public repository (an Issue, a pull request, a push to its branch, an edit of its text, a media upload), read the publish gate in the Settings section of the page, when there is one, and follow it. Claude Code refuses that write to a background session, so do not attempt it here. When your host does not let you make that write (a refusal, a permission prompt, or no push or upload access there), do not retry or work around it: leave the commits on your branch and the files in <proof>, set the Task to needs-decision with a note naming the head and the files (coord state), and stop; the lead routes it. A permission prompt stalls you until the human answers it. Put scratch and proof files in <proof>, and first write there a file .gitignore holding the one line *. If the auto mode classifier refuses any other action, do not retry it: set the Task to needs-action with a note naming the refused action (coord state), and stop. When the Done-when is met or a human decision is needed, set the Task to needs-decision with a note saying what to decide (coord state), and stop."
  ```

  On a local record, the prompt says `coord show BUNKER.md` instead
  of `coord show BUNKER.md --repo OWNER/NAME`, and `in the local
  record on this machine (pass no --repo)` instead of `in OWNER/NAME
  (always pass --repo)`. The prompt names how to read the page because a
  checkout can hold a file of that name (bunker's own holds an empty one),
  and a worker that reads it finds no Preferences.
  `<id>` is the whole lead id your `coord claim` printed
  (`<actor>/<session id>`), never `self`; `<worker actor>` is the
  worker's own, which you fill in: its harness (`claude-code`, `codex`)
  `@` this computer's name, as `coord guide write` ends with it in that
  harness, also when your own actor names another harness or cell. With
  it the worker's first write succeeds. The prompt names no
  `--desk` or `--except`: the worker writes as your worker through it.
  After a takeover it changes ids only as `coord guide write`, "A
  worker's lead id", says.
  `<language>` is the human's language (the page's, else the one they
  write to you in).

  `--settings` turns Claude Code's auto memory off for the worker: its
  record is Bunker memory, and your own local memory is not its brief.
  The prompt is in double quotes, so the shell runs a backtick's text in
  it as a command: write it with no backtick, `$` or `"`.

  `<proof>`, written out in full, is where the worker puts scratch and
  proof files for you to read. When the page's Settings name a proof drop, it is
  `<proof-drop>/<task>`: create it, and add it with `--add-dir` (below).
  Otherwise it is `<worktree>/.proof`, which works on every host: a
  worker may always write in its own workspace (Codex adds no other
  directory), and you read it by path. The `.gitignore` the prompt has it
  write there keeps its files out of `git status`, so no check of the
  changed files counts them.

  The command is Claude Code's. The steps that differ by host:

  | Step | Claude Code | Codex |
  |---|---|---|
  | Launch | the command above | `codex exec -s workspace-write -C <clone> -o <task>.last.md "<prompt>"`, run in the project's checkout, without `cd`, outside your sandbox |
  | Model | `--model <model> --effort <effort>`, only from the model table | `-m <model> -c model_reasoning_effort=<effort>`, only from the model table |
  | Worktree | made before launch | a clone, `<clone>` = `/tmp/bunker/<repo>-<task>`: `git clone <checkout> <clone>`, `git -C <clone> remote set-url origin <the checkout's origin URL>`, `git -C <clone> switch -c <branch>` |
  | Session id | `claude agents --json` | the `session id:` line the command prints first |
  | Idle notice | `SendMessage` with `notify_when_idle` | the command returns; `<task>.last.md` holds the last message |
  | Continue | `SendMessage`, or resume | `codex exec resume <id> "<message>"`, outside your sandbox, with `<clone>` as the command's working directory: a resume works in the directory it starts in |
  | Stop | `claude stop <id>` | it stops on its own when it returns |
  | Commit | the worker, in its worktree | you, with `scripts/lead-commit` on its clone, outside your sandbox (`docs/OPERATE.md` §3) |

  In Codex, bunker's rules, written at setup (`codex/bunker.rules`), let the
  two scripts run without asking; a plain `gh api` call asks. A launch, a resume or your
  `lead-commit commit` asks the human: request it outside the sandbox,
  exactly in the form above, and never with a bypass flag,
  `-s danger-full-access` or a `-c` override other than the model table's
  `model_reasoning_effort`. `lead-commit check` only reads. Codex keeps `.git`
  directly under a writable root read-only, and the clone is the worker's
  root, so the worker cannot commit: it leaves the change and notes it
  (OPERATE §3), and the clone gives you a checkout with an origin to
  commit and push from. If a step fails, do not work around it (another
  `CODEX_HOME`, another sandbox or folder, a changed Task): set the Task to
  `needs-action` with the error, and stop. In the Codex prompt, name the
  clone and its branch; add "Do not run git add or
  commit (this host keeps .git read-only for you); read-only git such as status and diff is fine. When done, note
  the exact line lead-commit check <clone> <path>... naming every changed
  path, and a proposed commit message, set the Task to needs-decision, and
  stop.", with the clone's path in place of `<clone>`; give `<proof>` as
  `<clone>/.proof`, even when the page names a proof drop, since this
  launch adds no directory; and leave out the sentences on Claude Code
  and on auto mode.
  Also give the worker the helper by the absolute path the rules name
  (the `coord` in `~/.codex/rules/bunker.rules`, `$CODEX_HOME` if
  set), written out in full and unquoted, in place of `coord` in the
  prompt's read of the page too; when the file names none, the
  plugin's `skills/bunker-memory/scripts/coord`, which says to repair. A bare
  `coord` is not on the worker's `PATH`.

  A background session's permission prompt waits until the human answers
  it (`claude attach <id>`); after a few classifier refusals in a row,
  auto mode falls back to such a prompt.

- Pass `--add-dir "<dir>"` once for each directory outside the worktree
  the Task names, and once for `<proof>` when it is in the proof drop;
  with none, leave the flag out. An added directory is writable: never
  home, a configuration directory, a shared checkout or another Task's
  worktree (copy what the Task needs from those before launch).
  `--add-dir` takes every word up to the next option, so keep an option
  between it and the prompt, or the session starts idle.
- `--permission-mode <mode>` only when the page's Settings name a mode
  for workers (under your cell's `### <cell>` heading, that one). With
  none, leave the flag out: the worker runs in the
  host's own default, as the human set it there, and you do not ask for
  one. Report a worker's permission stop as `coord guide workers` says.
  Pass no flag that skips permission checks.
- Model: the page's Settings may hold a model table, one row per role
  (`worker`, `review`, `audit`: SKILL.md "Audits"), each a host, a model
  and an effort. Launch a role on its row's host with its row's flags
  (the table above). No row, no flag: the role runs on your host's
  default. When the table has no row at all, say so once in your
  session, in one line after the tables of the report that follows
  your first launch: workers run on the host's default model and
  effort, and a model table in the page's Settings changes that per
  role. The line is a remark, not a question, and no launch waits for
  it. A relaunch uses the same row; there is no lead row.
- Workspace trust is per repository: the human runs `claude` once in its
  main checkout and accepts the prompt. Do not work around it.
- Right after launch:
  - Record the session on the Task, one line, with its id (the table):
    `coord note <task> --key "Session <id>"` with body
    `Session: <id> (<sessionId>)`, or `Session: <id>` when the host gives
    one id. The record links Task and session; a
    session that later takes another Task gets it recorded there too. Head
    a review session's note `Review session <id>` (OPERATE §9).
  - In Claude Code, subscribe to it: `SendMessage` with
    `notify_when_idle: true` and no message, so a state it set reaches you
    without rerunning the digest. The notice is one-shot: add
    `notify_when_idle: true` to each instruction you send it, and without
    one subscribe only once `claude agents --json` shows it busy (an idle
    one answers at once). Subscriptions survive compaction but belong to
    the lead's process: after a restart, a handover or a move to the
    background, subscribe again to every busy worker with an open Task,
    and to one whose subscription the host says expired.
  - A local worker's notice is how you learn it finished; do not poll
    labels for it. A reply the human leaves on the Issue itself shows in
    the next digest.
- No fixed number of open Tasks: launch another while the human's queue
  (🙋 and ✋) and the resources the Tasks share (devices, the host, CI)
  have room.
- Before a Task changes something others rely on (repository settings, CI,
  a device's setup, a shared checkout), it notes the change on each open
  Task affected (`docs/OPERATE.md` §6). Tell the worker which ones.
