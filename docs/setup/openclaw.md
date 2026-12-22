# Install bunker in OpenClaw

**English** | [日本語](openclaw.ja.md)

## What you need

`git` on the Gateway's computer: the plugin installs from GitHub.

Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
(https://cli.github.com/), where the Gateway's `PATH` finds it, such as
`/usr/local/bin` or `/opt/homebrew/bin`.

## Install

1. On the Gateway's computer, run:

   ```sh
   openclaw plugins install bunker --marketplace masatohoshino/bunker
   ```

2. It asks whether to install this plugin source from outside ClawHub,
   and may then ask whether to accept the plugin's capabilities. Read the
   source it names and what the plugin adds (its skills, hook and MCP
   server), and answer `y` to each. Where you cannot answer, add
   `--force --accept-capabilities` to the line once you have read both.
3. Only if you use an exec allowlist, run this, with the `Install path`
   that `openclaw plugins inspect bunker` shows instead of
   `~/.openclaw/extensions/bunker` if it differs:

   ```sh
   openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker-memory/scripts/coord"
   ```

4. Start a new session with `/new`: the plugin's skills reach the next
   session.
5. Send the agent:

   ```text
   /skill bunker-maintenance Set up Bunker memory
   ```

6. So that the agent looks in Bunker memory in every session, send it:

   ```text
   /skill bunker-maintenance Add Bunker memory's line to your AGENTS.md
   ```

## Check

After step 5 it tells you which Bunker memory it uses and the name it
writes as; after step 6, that the line is in its `AGENTS.md`.

Next: [2. Use](../../README.md#2-use) in the README.
