# Claude Code: bunker's standing permission rules

In Claude Code, a skill lets bunker's commands run without asking only in
the turn that loaded it: later turns, a resumed or compacted session ask
the human again. bunker's setup script adds rules to the human's Claude
Code settings that let bunker's own launchers run without asking. Offer
them once, in setup step 6 after the memory exists, when the human says
they updated bunker, or when the human asks for them; never at another
check or a repair, and never again after a no. Do not ask the human
anything else about permissions.

1. Read the `Claude Code` row of `coord doctor`. When it says the rules
   are in place, say so in one line and stop. With no such row, none of
   them is in the settings.
2. This guide ends with the rules, files and commands of this install
   (for a copy loaded in place, or a configuration folder no rule can
   name, that setup writes none: say so, with its reason, and stop). Show
   the three rules as they are, then, in the human's language and in a few
   short lines, say:
   - where they go: the settings file named there, for every Claude Code
     session and project of this configuration until removed (an update
     of bunker needs no new rules), with the launchers in the folder
     named there;
   - what they do: the three launchers read Bunker memory and write text
     to it (notes, decisions, states, Missions and Tasks) without asking,
     also after a resume or a compaction, on GitHub with this computer's
     `gh` login; loading a skill, files in or out of the record, setup,
     `gh` itself and the worker launch still ask, though an allowed read
     also sends writes queued earlier, one made with a file included;
   - the full list: a link to Claude Code in [docs/REFERENCE.md](https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md)
     (https://github.com/masatohoshino/bunker/blob/main/docs/REFERENCE.md#claude-code);
   - how to undo: the remove command named there; a no changes nothing
     but how often Claude Code asks: before each bunker command in every
     session, so a first plan can take many approvals.
   Then ask whether to add them. Nothing more: the details are the link's.
3. Only on a yes, run the setup command named there alone, and say before
   it that Claude Code may ask once more. It writes the launchers and
   the rules, and applies at once.
   Say what the guide's `Backup` line says, and nothing more of a
   backup. When it refuses (settings that are not JSON, hold a key twice
   or changed meanwhile, rules an organization manages, a folder others
   can write or that is outside the user folder on Windows, a bunker
   folder shared with a group, a path no rule can name), report its
   line: the rules were not added, though the launchers may be. Claude
   Code then keeps asking, as before.
4. On a no, write nothing and go on.

When the human asks to remove the rules (before uninstalling bunker, say),
run the remove command named there alone, saying first that Claude Code
may ask once more, and report its line.

From then on, a `coord` run by the plugin's own path names the launchers:
use them. One they refuse names the plugin's own path, where the human is
asked outside a skill's turn. `coord doctor` shows one `info` row on the
rules where there are any; a check never writes or offers them. Never
edit a settings file yourself.
