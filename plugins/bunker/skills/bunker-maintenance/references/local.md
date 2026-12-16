# A record on this machine only

Bunker memory can be one SQLite file on this machine instead of a GitHub
repository ([A record on this machine only](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#a-record-on-this-machine-only)). `coord` uses it when
`BUNKER_DB` names it, or when it is the one `local-N.db` in bunker's data
directory and neither `--repo` nor `COORD_REPO` is given; one `BUNKER_DB`
names refuses `--repo` and `COORD_REPO`. `coord doctor`'s first line says
which: `# coord doctor (local record PATH)`.

## Set up

On setup step 2, when the human named no repository and did not ask for
GitHub:

1. Run `coord init --local` once. Add `--shared-group G` only when the
   human named a group to share it with, and `--name N` only when they
   named the record. It creates `local-default.db` in the data directory
   (`local-N.db` with `--name N`, or the file `BUNKER_DB` names) and refuses a record that exists, `--repo`, and
   a network or synced folder: report its message, and never work around
   it.
2. Run `coord doctor`, and report as setup step 5 says, with these
   differences: what was created is the file at doctor's first line, named
   by its full path, and it is the record itself, so deleting it deletes Bunker memory. There is
   no label to make.
3. Tell the human that agents under this OS account use that memory in
   any folder. Agents under another
   account need the group and the same `BUNKER_DIR` (the several-machines
   guide); a phone or another machine needs it on GitHub (Move to GitHub).
   On OpenClaw, say plainly that a Gateway under its own OS account now
   has its own record, apart from the human's other agents here, until it
   is shared so or moved to GitHub.
4. Go on at setup step 6 (Host): on Codex, that writes bunker's Codex
   rules.

## Share it with a group

On "share Bunker memory with the group G": `coord doctor --fix
--shared-group G` once, then `coord doctor`. The `modes` row shows the
record, its `-wal` and its `-shm`; each must be group-writable (`0660`)
and the folder `2770`; a `fix` row names `bin/` or `media/` in it, or a
file there, that the group cannot use yet, which `coord doctor --fix`
shares. An `ask` row names one that is another account's: its owner runs
`coord doctor --fix` in that account, or removes the file. A `modes` row
that says a folder above the record lets no other account through means
the record must move to a folder every account can reach, with
everything in its folder (the `.db`, `-wal` and `-shm`, `BUNKER.md` and
the folders beside them; the `.db` alone leaves the page, the entries
and the files behind): point the
human to the several-machines guide, and for a record `BUNKER_DB` names,
to point `BUNKER_DB` at the moved file. Making the group, adding OS users
to it, and that folder are the human's.

## Check

`coord doctor` shows the record, whether its folder is writable and on a
local disk, and the modes of its three files. Check steps 2 and 3 apply
unchanged.

## Move to GitHub

On "move Bunker memory to GitHub", or when the human wants it on a phone or
another computer while it is kept on this machine:

1. Run `coord remote add github`, adding `OWNER/NAME` only when the human
   named a repository. With none it moves to `<login>/bunker-memory`,
   creating it private when it does not exist, and gives a new repository
   the four labels. It carries every item, note, state and file, the
   page and every entry, one REST write each; a large record takes a while,
   since GitHub limits how fast content is created: say so, and do not ask
   first.
2. When it says `gh` is not installed or not signed in, nothing was
   written. Tell the human only the steps missing, in this order: make a
   GitHub account (https://github.com/signup); install GitHub CLI
   (https://cli.github.com), or run `brew install gh` yourself where
   Homebrew is installed; in a terminal, run `gh auth login` and accept
   its defaults. When they say it is done, run step 1 again.
3. Any other exit 2 refuses the target (public, holding Issues, with
   commits but not the labels, or holding another page or entry file of the
   same path): report the message, which says what is on GitHub. An
   exit 2 naming Task claims or desk holder records is the leads': on the
   human's word each lead releases its claims (`coord claims` lists them)
   and `coord desk-free` frees each desk; then run step 1 again. Exit 1
   that says to run it again: run it again, since it goes on where it
   stopped. Exit 1 naming a number GitHub gave otherwise (`#N was created
   as #M`) is the human's: report it, and do not run it again.
4. Run `coord doctor --fix` once (it adds what a chat app reads), then
   `coord doctor`.
5. Report the move's last line: the backup it kept
   (`local-N.moved-DATE.db`), and that every agent on this machine now
   uses the repository from its next command. For a phone, point to the
   ChatGPT guide, whose one line reads the `connector.md` step 4 added (a
   ChatGPT project holding a pasted copy takes that line instead, once),
   or the Muse guide; another computer follows its own guide. A
   repository other than `<login>/bunker-memory` needs `COORD_REPO` in
   each.
