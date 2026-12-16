# Add Muse to bunker

**English** | [日本語](muse.ja.md)

## What you need

- A GitHub account (if you have none, make one at https://github.com/signup)
- Your Bunker memory on GitHub (if it is on a computer, tell the agent
  there `Move Bunker memory to GitHub` first). If you have none yet,
  open [this link](https://github.com/new?owner=@me&name=bunker-memory&visibility=private&description=Bunker+memory%3A+the+record+of+my+work+with+my+agents%2E)
  and choose **Create repository**.

## Install

1. In the Muse app, open Settings, Connectors, GitHub, and connect it.
2. On GitHub's screen, sign in if it asks, choose **Only select
   repositories**, pick `bunker-memory`, and choose the button at
   the bottom of the screen. If it does not take you back to Muse, go
   back yourself.
3. Open Settings, Permissions, GitHub: check that neither reads nor
   writes are blocked.
4. In a browser, open [muse.md](../../plugins/bunker/skills/bunker-memory/muse.md). If
   it opens in the GitHub app, open it in the browser instead: the app
   copies only part of it.
5. Choose **Copy raw file**. On a phone, tap **…** at the right of
   Preview, Code and Blame, then **Copy** under "Raw file content".
6. In Muse, start a new chat and paste it unchanged. If your Bunker
   memory has another name, add one more line at the end:
   `My Bunker memory is OWNER/NAME.`
7. Send it. Setup writes nothing: if Muse asks you to approve a write to
   GitHub here, do not approve it.
8. If Muse says it could not read `connector.md`, ask an agent that runs
   `coord` to `Repair Bunker memory`. With no such agent, copy
   [connector.md](../../plugins/bunker/skills/bunker-memory/connector.md) the same way
   as `muse.md`.
9. If you copied `connector.md`, paste it in the same chat and send.

## Check

Open a new side chat (the menu, then the pencil icon) and send
`Check Bunker memory`. If Muse says Bunker memory is private, you are
done.

For any other answer, see [Chat apps](../REFERENCE.md#chat-apps).

Next: [2. Use](../../README.md#2-use) in the README.
