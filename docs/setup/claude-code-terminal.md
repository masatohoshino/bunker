# Install bunker in Claude Code in a terminal

**English** | [日本語](claude-code-terminal.ja.md)

## What you need

- On Windows: Git for Windows (https://gitforwindows.org/), whose Git Bash
  runs bunker's helper and hook.
- Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
  (https://cli.github.com/).

## Install

1. Run `claude` in your project's folder.
2. If Claude Code asks whether you trust the folder, choose
   **Yes, I trust this folder**, the second choice.
3. Type:

   ```text
   /plugin marketplace add masatohoshino/bunker
   ```

4. Type:

   ```text
   /plugin install bunker@bunker
   ```

5. Type:

   ```text
   Set up Bunker memory
   ```

6. If the setup reply offers bunker's permission rules, answer yes or no.
   With a yes, Claude Code reads Bunker memory and writes text to it
   without asking each time ([what they cover](../REFERENCE.md#claude-code)).
   With a no, it asks before each bunker command in every session, so a
   first plan can take many approvals.
   If Claude Code asks before writing them, choose Yes.

Claude Code also asks its own questions on the way (where to install,
using bunker's skill): choose Yes, or the first choice.

## Check

The agent says Bunker memory is ready and names its full file path or
GitHub repository. It tells you how to undo anything it added.

Next: [2. Use](../../README.md#2-use) in the README.
