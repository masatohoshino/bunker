# Install bunker in Codex in a terminal

**English** | [日本語](codex-terminal.ja.md)

## What you need

- On Windows: Git for Windows (https://gitforwindows.org/), whose Git Bash
  runs bunker's helper. If PowerShell says running scripts is disabled,
  run `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` once in
  PowerShell.
- Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
  (https://cli.github.com/).

## Install

1. Run:

   ```sh
   codex plugin marketplace add masatohoshino/bunker
   ```

2. Run:

   ```sh
   codex plugin add bunker@bunker
   ```

3. Run `codex` in your project's Git repository, and trust the folder when
   Codex asks.
4. Type:

   ```text
   Set up Bunker memory
   ```

5. When Codex asks to write bunker's rules, approve it.
6. When it asks you to start Codex again, quit Codex and run `codex`
   again in the same folder.
7. After restarting, type `Set up Bunker memory` again.

## Check

The agent says Bunker memory is ready and names its full file path or
GitHub repository. It tells you how to undo anything it added.

Next: [2. Use](../../README.md#2-use) in the README.
