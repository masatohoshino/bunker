# Install bunker in the Claude desktop app

**English** | [日本語](claude-code-desktop.ja.md)

The screenshots show the app in December 2026. If the screen has changed,
follow the button names in the text.

## What you need

- On Windows: Git for Windows (https://gitforwindows.org/), whose Git Bash
  runs bunker's helper and hook.
- Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
  (https://cli.github.com/).

## Install

1. In the Claude desktop app, choose **Plugins** in the sidebar. The list
   of plugins opens.

   <img src="../../assets/setup/claude-code-desktop/en/01-sidebar-plugins.webp" width="860" alt="The top left of the Claude desktop app. Plugins in the sidebar is outlined in blue, with the list of plugins open on the right.">

2. Choose **Add** at the top right, then **Add marketplace** in the menu
   that opens.

   <img src="../../assets/setup/claude-code-desktop/en/02-add-marketplace.webp" width="860" alt="The top right of the plugin list. The Add menu is open, and its last item, Add marketplace, is outlined in blue.">

3. Choose **Add from a repository**. The dialog changes to ask for a URL.
4. In the **URL** field (Select a repository), type
   `masatohoshino/bunker`.

   <img src="../../assets/setup/claude-code-desktop/en/03-repository-url.webp" width="860" alt="The Add marketplace dialog. The URL field, Select a repository, is outlined in blue. Cancel and Sync are at the bottom right.">

5. In the list that opens from the field, choose `masatohoshino/bunker`.

   <img src="../../assets/setup/claude-code-desktop/en/04-choose-repository.webp" width="860" alt="masatohoshino/bunker typed in the URL field. In the list that opened, the entry with the two lines bunker and masatohoshino is outlined in blue.">

6. Choose **Sync**. The Bunker row appears.
7. On the Bunker row, choose **Add to this computer**.

   <img src="../../assets/setup/claude-code-desktop/en/05-add-to-this-computer.webp" width="860" alt="The plugin page after the sync. Add to this computer, at the right end of the Bunker row, is outlined in blue.">

8. If a warning says the plugin may contain components that run code,
   choose **Continue**. The Bunker row shows Added.
9. Choose **New** in the sidebar.
10. Below the message box, choose **Choose folder**, then **Open
    folder…**, and pick your project's folder.

    <img src="../../assets/setup/claude-code-desktop/en/06-open-folder.webp" width="860" alt="The message box of a new session. A menu is open from Choose folder below it, and its last item, Open folder…, is outlined in blue.">

11. If asked "Trust this workspace?", choose **Trust workspace**.
12. Type:

    ```text
    Set up Bunker memory
    ```

13. When the reply proposes bunker's permission rules with two buttons,
    one that adds them and one that does not, choose either. With the
    rules added, Claude Code reads Bunker memory and writes text to it
    without asking each time
    ([what they cover](../REFERENCE.md#claude-code)). Without them, it
    asks before each bunker command in every session, so a first plan can
    take many approvals. If Claude Code asks before writing them, choose
    **Yes**.

    <img src="../../assets/setup/claude-code-desktop/en/07-permission-rules.webp" width="860" alt="The end of the setup reply. Under the question whether to add the three rules are two example buttons, Yes, add them and Not now; Yes, add them is outlined in blue. Their wording changes from reply to reply.">

## Check

The agent says Bunker memory is ready and names its full file path or
GitHub repository. It tells you how to undo anything it added.

Next: [2. Use](../../README.md#2-use) in the README.
