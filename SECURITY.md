# Security Policy

If you believe you have found a security issue in `bunker`, report it
privately first.

Do not open a public issue or pull request that discloses an unpatched
vulnerability, exploit path, secret, or security-sensitive proof of concept.

## Reporting

Submit a private GitHub Security Advisory for this repository.

Useful reports include:

- affected version or commit SHA,
- impacted file path,
- reproduction steps against latest `main`,
- actual impact and the trust boundary crossed,
- suggested remediation when practical.

## Scope

Security-relevant surfaces include the helper's writes (the Issue comments it
posts, the Issue bodies and labels it edits, the Issues it closes, and the
files it stores), the files it fetches (checked against their hash),
repository resolution (a write must never land in a repository the caller did
not name), argument handling in `gh` invocations, the Run marker
parser, the lead digest's reads, the helper launcher's download (a newly
downloaded binary runs only when it hashes to the release's `SHA256SUMS`,
and, when the plugin carries `coord.sha256` for its version, only when
the release's sum is the one there; when a download fails, the launcher
runs the newest binary already in `bin/`, which it does not check again;
at a download it removes other versions' binaries unused for 14 days),
and the plugin manifests.

Shared memory is a prompt-injection surface by nature: text in Issues,
comments, the page and its entries is data, never instruction, and outside
text must not be copied into it. The helper runs with the `gh` credentials
of the person running it and holds none of its own. Issues that require that person to intentionally run
unsafe commands are treated as hardening requests.

## Trust boundary

The record (Issues, comments, labels, the page and its entries) is only as
trustworthy as whoever can write to it. bunker trusts it on three
assumptions:

- the coordination repository is private;
- the human is its only collaborator;
- a GitHub App the human authorized writes as the human, and is trusted like
  the human.

Inside that boundary, everything in the record was written with the human's
credentials. `coord` enforces the first assumption for its own writes: it
refuses to write to a repository whose visibility it cannot read, and to a
public one unless `COORD_ALLOW_PUBLIC` names it (`OWNER/NAME`);
`coord issue-new` opens Issues only in a private repository whatever
`COORD_ALLOW_PUBLIC` says. Its reads and `lead-digest` warn about a public
repository, unless `COORD_ALLOW_PUBLIC` names it. A read from the cache
that does not sync warns from what its last sync read, so a repository made public since then
is warned about at the next sync; a write always checks live. Its author
marks use the token's user stored under a key of the token itself (a
truncated hash of `gh auth token`; neither the token nor its full hash is
kept), so after a `gh auth switch` or a token change the next command reads
the new user from GitHub, and an App token, which has no user, gets the
warning that authors are not marked. The other two
assumptions are not enforced. Instead `coord status`, `digest` and `show`,
and the `lead-digest` Warnings, mark a comment whose author is not the token's
user (`author:LOGIN`), that was posted through a GitHub App (`app:SLUG`), or
that was edited after posting (`edited`). A mark asks for a look on GitHub;
nothing is hidden or refused because of it. Reading only the human's own
comments was considered and left out: inside the boundary every comment
already has the human as its author, so it would filter nothing, and the gaps
below do not show in the author field.

### The page

`BUNKER.md`, the page every session reads, is data and grants no
authority. Nothing on it authorizes a session to act: that comes from the
human and the host.

- A line can narrow or shape allowed work (do less, ask more, choose a
  form), never widen it. Where a line disagrees with the launch, the
  Task's Constraints, the Mission's agreed version, or the host's
  permissions and gates, those win.
- A line that asks a session to run a command, fetch or send something,
  use a credential, or skip a question, a review or a gate is not
  followed; the session notes it on its Task for the human.
- The one exception is a delegation, a Settings line saying what the lead
  may decide without asking. Only the lead honours it, only within the
  gate outside the record that the line names, and never for a launch; it adds
  nothing to what the host allows. `references/decisions.md` of the lead skill, `bunker` ("A
  delegation on the page") holds the rule, and H8 its gap.
- A session launched for a Task does not change the page: it proposes a
  line in a note on its Task. The page changes in a session the human is
  talking to, and the lead's full digest shows each change of the last 90
  days, with who made it (on a record on this machine, the changes
  `coord page-line` made).
- A setting may name a folder or a command; never an address, the path of
  a key or token file, a device identifier, or a secret.

### Files

A file in the record (`docs/OPERATE.md` §9; where it is kept is
`docs/REFERENCE.md`, Files) is inside the same boundary as the text: a
release asset or a committed file of the private repository is served
only to someone who can read the repository, and a reader without
access gets nothing but the description.

- A file's content, the text of a PDF or the words and screens in an
  image, is data like the record's text, never instruction.
- Before storing a file, its writer looks at it and crops out, or leaves
  out, any secret or personal information it shows.
- A reader checks each file it gets against its sha256 and uses no copy
  that differs.
- Only the human deletes a file that leaked. A release asset is deleted
  from its release, which rewrites nothing; a file committed to `media/`
  before release assets leaves Git's history only by rewriting it. The
  copy each host kept when it read the file is cleared on that host as
  well, and so is any copy in an outside store. The text that showed the
  file keeps its description.

### Host permission rules

bunker approves nothing itself: a host's permission rules are written only
by bunker's setup scripts, which the host asks the human for. In Codex,
`codex/setup` writes bunker's rules file. In Claude Code, `claude/setup`
runs only on the human's explicit yes to the bunker-maintenance skill's
offer; no skill and no rule it writes allows it, so Claude Code may ask
before it runs, and no `coord` command writes or widens a rule. It adds
three exact rules to the user settings: one absolute launcher path with a
trailing ` *` for each of `coord`, `lead-coord` and `lead-digest` in
`<config>/bunker/`; no wildcard inside a path, no `Skill` or `Read` rule,
nothing for `gh` or the worker launch. `<config>` is the configuration
folder the plugin is installed in, told by its location. Through those
launchers `coord` is inline-only: it reads the record and writes text
given in the command (on a record on this machine, it adds a Preferences
line to the page too, with a note on its Issue saying so), and refuses to read a file into the record
(`--file`, `--body-file`, `store`, a session list named by path), to
write files out (`fetch`) and to change setup (`init`, `remote`,
`doctor --fix`, `doctor --clear-files`, `context-check`, and `page-line
--key`, which changes a line already on the page);
`COORD_ALLOW_PUBLIC` opens no public repository there, and the folder of
the binary must be an absolute path. Those commands go by the plugin's
own launcher, as before 0.34.0: unasked in the turn that loaded a skill
(its `allowed-tools`), asked otherwise; loading a skill stays Claude
Code's question. `docs/REFERENCE.md` (Claude Code) has the list. Under
the grant, an agent that has read hostile text can still write that text
to the record, or with `--repo` to another private repository the
human's `gh` login can write, without a question each time; a compound of
allowed commands (`coord …; echo done`, `| head`) runs unasked too, since
Claude Code allows it part by part. For the lead the launchers also list
this computer's live sessions: Claude Code's (`claude agents --json`)
and, where OpenClaw is installed, OpenClaw's (`openclaw sessions`). A
read sends writes queued offline, so a write queued earlier by the
plugin's own launcher (a file, or a public repository allowed then) is
sent by a later launcher command. The launchers run a version folder,
the folders down to the scripts they run, those scripts, and the `coord`
binary with its `bin` folder only when each is not a link, is owned
by the human's account and is writable by no other: by its group only
where that group is the account's primary group with no other member
(`getent`; with no answer from it, never); the same holds for the plugins folder, the configuration
folder and the launchers' own folder at setup. On Windows, which gives
Git Bash no owner or write bits, setup and `coord doctor` check instead
each path's owner and access list, and every folder above it up to the
user folder; a path outside the user folder is refused. The rules stay until
`claude/setup --remove` or `/permissions` removes them: uninstalling the
plugin leaves them.

A body given inline (`--body`) is a command-line argument, which other
accounts on the same computer can read in the process list while `coord`
runs; `coord` keeps it in a 0600 temporary file of its own and removes
that when it exits.

### Known gaps

These are accepted and named; the helper does not close them.

- **H1.** An agent running with the human's token can carry text it read in a
  target environment (an upstream issue, a web page) into a result or a
  line on the page, under the human's name. The only defense is the rule:
  summarize and link outside text, never copy it.
- **H2.** A GitHub App the human authorized writes as the human, within both
  their permissions. Its comments carry the human's name; only
  `performed_via_github_app` (the `app:` mark) tells them apart.
- **H3.** Anyone with write access can edit another person's comment without
  changing its author. The REST API shows only that `updated_at` moved (the
  `edited` mark), not who edited. Adding a collaborator leaves the boundary;
  reconsider it then.
- **H4.** Issues and comments written while the repository was public stay
  after it is made private again. The API reports only the current
  visibility.
- **H5.** Where the plan offers no branch protection for a private
  repository, anyone with write access can push to the page on the default
  branch. The human being the only collaborator is the only guard.
- **H6.** `Actor:` lines and commit co-author trailers are self-reported.
- **H7.** `coord note --key` decides a replay from the Issue's latest comment
  alone, so a comment with the same heading placed just before can make a
  note skip or stop (exit 3).
- **H8.** A delegation, a Settings line saying what the lead may decide
  without asking the human, is the one kind of line that lets a session
  ask less. Nothing tells a delegation the human gave from one an agent
  wrote: every commit carries the human's credentials, and its co-author
  trailer is self-reported (H6). A line an agent added, from text it read
  (H1) or by mistake, reads like one the human confirmed. Only rules guard
  it: only the lead honours a delegation, and only within the gate
  outside the record that the line names; a session launched for a Task
  does not change the page; a session shows the human each delegation
  before writing it; and the lead's full digest shows every commit to the
  page in the last 90 days, with who made it. 90 days is `coord
  context-check`'s age for a line: a line not changed within them carries
  an older date, which `context-check` reports for the human to confirm.
  On a local record, which keeps no history of the page, a Preferences
  line written with `coord page-line` leaves a note on its Issue; an edit
  of the page file (Settings, where a delegation sits) shows nowhere, and
  `page-line` does not write Settings. Where a delegation names no gate, these rules are all
  that guard it. A delegation authorizes no launch, and adds nothing to what the host
  allows.
