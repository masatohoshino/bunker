# Install bunker in OpenClaw

**English** | [日本語](openclaw.ja.md)

## What you need

Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
(https://cli.github.com/), where the Gateway's `PATH` finds it, such as
`/usr/local/bin` or `/opt/homebrew/bin`.

## Install

1. On the Gateway's computer, run:

   ```sh
   openclaw plugins install bunker --marketplace masatohoshino/bunker
   ```

2. When it asks you to confirm the source and the skills it adds, read
   them and confirm. Where you cannot answer, add `--force
   --accept-capabilities` to the line once you have read them.
3. Only if you use an exec allowlist, run this, with your
   `OPENCLAW_STATE_DIR` instead of `~/.openclaw` if you set it:

   ```sh
   openclaw approvals allowlist add "~/.openclaw/extensions/bunker/skills/bunker-memory/scripts/coord"
   ```

4. Send the agent:

   ```text
   Set up Bunker memory
   ```

## Check

It tells you which Bunker memory it uses and the name it writes as.

Next: [2. Use](../../README.md#2-use) in the README.
