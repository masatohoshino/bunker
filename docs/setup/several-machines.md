# Several machines and accounts

**English** | [日本語](several-machines.ja.md)

## What you need

- Your Bunker memory, set up once with your first agent; for another
  computer or a container, on GitHub (if it is on a computer, tell the
  agent there `Move Bunker memory to GitHub` first)
- On the new place, what its agent's guide asks for

## Install

1. On the new computer or OS account, clone the projects it will work
   on.
2. If your Bunker memory is not named `bunker-memory`, add
   `export COORD_REPO=OWNER/NAME` (its owner and name) to the shell
   profile of the new place, such as `~/.zshrc` or `~/.bashrc`, and open
   a new terminal. On Windows, run `setx COORD_REPO OWNER/NAME` instead,
   then open a new terminal, or quit the app as its guide says (closing
   its window does not quit it) and open it again. On OpenClaw or Hermes, add
   `Bunker memory is OWNER/NAME.` to the message that sets it up instead.
3. Follow its agent's guide there, with `gh` signed in to your own GitHub
   account (`gh auth login`), but where it says to type
   `Set up Bunker memory`, type `Set up Bunker memory on GitHub` (on
   OpenClaw, put `/skill bunker-maintenance` before each request on this
   page, as its guide does). The agent finds
   the Bunker memory you have and creates nothing: check that its report
   names yours (`OWNER/bunker-memory`). If it says it made Bunker memory,
   on GitHub or on this computer, it did not find yours: run
   `gh auth status`, check that it shows your account, delete what its
   report names (nothing is in it yet), and type the request again.
4. The agent writes under this computer's name. When another place you
   work in already uses that name (a second OS account on the same
   computer, say), tell the agent a name of its own for this place, short
   and stable, such as `server`.

### Several OS accounts of one machine, without GitHub

This works on macOS and Linux.

1. On macOS or Linux, make a group both accounts are in, such as
   `bunker`, with your system's tools, then sign in to both accounts
   again.
2. Make a folder both accounts can reach, which the first account can
   write in, such as `/Users/Shared/bunker` on macOS or `/srv/bunker` on
   Linux.
3. Give both accounts `BUNKER_DIR`, the path of that folder, in the
   environment their agents start with.
4. In the first account, ask its agent to `Set up Bunker memory on this
   machine only, shared with the group bunker`. For a record that already
   exists, move everything in its folder (the record's `.db`, `-wal` and
   `-shm` files, `BUNKER.md` and the folders beside them) into the new
   folder first, then
   ask `Share Bunker memory with the group bunker`. The folder becomes
   writable by the group, and the files with it.
5. In each account, ask `Check Bunker memory`: it shows the mode of the
   record and of its two companion files (`-wal`, `-shm`), which the group
   must be able to write.

## Check

On the new place, type `Check Bunker memory`.

- If it reports nothing to fix and names the same Bunker memory as your
  first agent (`OWNER/bunker-memory` on GitHub, the record's file in the
  shared folder without GitHub), you are done.
- If it names another one, set the name as step 2 says, then check
  again.

Next: [2. Use](../../README.md#2-use) in the README.
