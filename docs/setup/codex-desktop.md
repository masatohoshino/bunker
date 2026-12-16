# Install bunker in the Codex desktop app

**English** | [日本語](codex-desktop.ja.md)

The screenshots show the app in December 2026. If the screen has changed,
follow the button names in the text.

## What you need

- The ChatGPT desktop app, which is the Codex desktop app.
- On Windows: Git for Windows (https://gitforwindows.org/), whose Git Bash
  runs bunker's helper. If PowerShell says running scripts is disabled,
  run `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` once in
  PowerShell.
- Only for Bunker memory on GitHub: `gh`, signed in with `gh auth login`
  (https://cli.github.com/).

## Install

1. In the ChatGPT desktop app, choose **Plugins** in the sidebar. The
   list of plugins opens.

   <img src="../../assets/setup/codex-desktop/en/01-sidebar-plugins.webp" width="860" alt="The top left of the ChatGPT desktop app. Plugins in the sidebar is outlined in blue, with the list of plugins open on the right.">

2. Choose **Add** at the top right, then **Add a marketplace** in the
   menu that opens.

   <img src="../../assets/setup/codex-desktop/en/02-add-marketplace.webp" width="860" alt="The top right of the plugin list. The Add menu is open, and its second item, Add a marketplace, is outlined in blue.">

3. In the Add plugin marketplace dialog, type `masatohoshino/bunker` in
   the **Source** field.

   <img src="../../assets/setup/codex-desktop/en/03-source.webp" width="860" alt="The Add plugin marketplace dialog. The Source field, with masatohoshino/bunker typed in it, is outlined in blue. Below it are the Git ref and Sparse paths fields, and the Add marketplace button is at the bottom right.">

4. Choose the dialog's **Add marketplace**. The Bunker card appears.
5. On the Bunker card, choose **+** (Install Bunker). The app says Bunker
   plugin installed.

   <img src="../../assets/setup/codex-desktop/en/04-install-bunker.webp" width="860" alt="The page after the bunker marketplace was added. The plus to the right of the Bunker card is outlined in blue.">

6. Choose **New chat** in the sidebar.
7. Above the message box, choose the project button (the folder icon).
8. At the bottom of the list that opens, choose **New project**.

   <img src="../../assets/setup/codex-desktop/en/05-new-project.webp" width="265" alt="The last two rows of the project list. New project is outlined in blue, with Don't work in a project below it.">

9. In the Create project dialog, type a name in **Project name**.
10. Under **Source folders**, choose **Add**, and pick your project's
    folder.

    <img src="../../assets/setup/codex-desktop/en/06-add-source-folder.webp" width="524" alt="The Create project dialog. Below the Project name field, Add under Source folders is outlined in blue. The Create project button is at the bottom right.">

11. Choose **Create project**.
12. If asked "Trust this folder?", choose **Trust folder**.
13. Type:

    ```text
    Set up Bunker memory
    ```

14. When Codex asks to install bunker's rules and launchers, choose
    **Allow once**.

    <img src="../../assets/setup/codex-desktop/en/07-allow-once.webp" width="860" alt="The bottom of the approval card. Allow once, to the right of Deny, is outlined in blue.">

15. When it asks you to start Codex again, quit the app (ChatGPT, then
    Quit ChatGPT, or ⌘Q; on Windows, End task for ChatGPT in Task
    Manager; closing its window is not enough) and open it again.
16. After restarting, in a new chat in the same project, type `Set up
    Bunker memory` again.

## Check

The agent says Bunker memory is ready and names its full file path (in
this app, a link named `local-default.db`) or GitHub repository. It tells
you how to undo anything it added.

Next: [2. Use](../../README.md#2-use) in the README.
