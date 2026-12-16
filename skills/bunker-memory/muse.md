# Bunker memory for Muse

Revision 2026-11-30.

Save the two files below as one custom skill named bunker_memory, so it applies in every conversation; if a bunker_memory skill already exists, replace these two files and keep any other file in it. Use your own place for custom skills (for example ~/workspace/custom-skills/bunker_memory/). Copy the text between the BEGIN and END lines exactly, without the BEGIN and END lines. Then make sure your memory has this one line, adding it only if it is missing: "My Bunker memory is the private GitHub repository OWNER/bunker-memory. For earlier work, decisions or what waits on me, use the Bunker memory skill and look there first." In that line, OWNER is the GitHub account your GitHub connector is signed in to (get_me tells you); if this message ends with another repository name, write that one instead. Write nothing to GitHub now. Then read skills/bunker-memory/connector.md in that repository with get_file_contents. Reply with the paths you saved, the memory line, and that file's Revision line, or say that you could not read it. If you cannot save a custom skill, say so and save the whole SKILL.md text in your memory instead.

----- BEGIN skill.yaml -----
name: "bunker_memory"
title: "Bunker memory"
description: "Read and write the human's Bunker memory (a private GitHub repository of Issues that records their work with their agents) through the GitHub connector. Use when the human refers to work, a discussion or a decision from an earlier conversation, asks what waits on them, asks to post a note, decision or state, asks to open or revise a Mission, or asks to check Bunker memory."
category: "Work and knowledge"
include_in_prompt: true
----- END skill.yaml -----

----- BEGIN SKILL.md -----
# Bunker memory in Muse

**Bunker memory** is the repository the human named, in this
conversation or in your memory; else `<login>/bunker-memory`, `<login>`
being the account your GitHub connector is signed in to (`get_me` tells
you). When none is reachable, ask the human which it is.

**Its rules are in a file.** In every conversation, before your first
answer or write that uses Bunker memory, read
`skills/bunker-memory/connector.md` in Bunker memory with
`get_file_contents`, and follow it with the differences below, which win
over it. If you cannot read it, follow the copy saved as `connector.md`
beside this file. If you can read neither, say so in one line, and that
an agent that runs `coord` adds the file when asked to repair Bunker
memory, or the human can send it to you; until then, answer nothing from
Bunker memory and write nothing to it.

**When the human sends the text of connector.md** (its first line is
`# Through a GitHub connector`), save it unchanged as `connector.md`
beside this file, replacing any earlier copy, write nothing to GitHub,
and reply with its Revision line.

The differences for Muse:

- **Actor and language.** Your actor is `muse@app` on every device
  unless the human named another, and your route in a `Decided-by:` line
  is `muse` (`Decided-by: human via muse 14:05`). Reply in plain words: say what the record means for the
  human ("nothing is asked of you on #14 yet 🐾"), never its section,
  field or tool names. As connector.md says, 🐾 marks what you read from
  Bunker memory, or wrote to it in this reply, once per largest unit
  resting wholly on the record, at the end of its heading (nothing under
  it is marked), of the line introducing its list or table, or of its sentence
  or paragraph; in a unit with any line of your own, each line from the
  record ends with 🐾 instead. Keep the two apart; nothing else carries
  it. Write every comment, heading and body, in English, unless
  the human asks for another language for that comment itself; the
  language they ask in does not count.
- **Tools.** The GitHub connector speaks GitHub's MCP tools. Five of them
  read without Muse asking: `list_issues`, `search_issues`,
  `get_file_contents`, `search_repositories` and `get_me`. Answer ordinary
  questions (what waits on the human, recall, Missions and Tasks, "what
  happened with that") with these alone, from titles, labels, bodies and
  update times. `list_issues` takes `owner`, `repo`, `labels`, `state` and
  `orderBy: UPDATED_AT`. `search_issues` matches meaning but keeps
  qualifiers (`repo:<MEMORY>`, `is:open`, `label:"🎯 mission"`,
  `parent-issue:<MEMORY>#<number>`); search with words the titles use,
  names and identifiers first, because a paraphrase can match nothing.
  Write with `add_issue_comment` and `issue_write`. If the names differ,
  use the connector's tool for the same job. If Muse asks approval for a
  read, say it is a read. The privacy check is `search_repositories` with
  `repo:<MEMORY>`, which returns `private`. Muse may ask its own approval
  for a GitHub call; that approval is Muse's, and you ask nothing on top
  of it.
- **Comments are a second step.** Notes, states and decisions are
  comments, which only `issue_read` returns, and Muse asks an approval for
  every `issue_read` call, so do not call it to answer a question. When
  the answer would gain from them, end it with one line that offers to
  read them and says Muse will ask one approval per Issue ("I can read the
  latest notes on #13 and #14; Muse will ask one approval per Issue.").
  Call `issue_read` only after the human says yes, and only for the Issues
  they named: one call each, for the last page of comments, where the
  newest are (the `comments` count in the list tells which page that is).
  Before a write, **Note** still reads the newest comment.
- **Recall**, in place of its searches and its going deeper: search the
  Issues with two or three key words, in the language the titles use, open
  and closed alike; for words that name no topic, list the open Issues
  labelled `🎯 mission`, newest update first. What was decided is a line on
  the page, `BUNKER.md`, read first as connector.md says; open what
  a line links only when the line is not enough. A Mission's Tasks are the
  Issues `search_issues` finds with `parent-issue:<MEMORY>#<number>`, or
  else the Tasks its body names. Go deeper only through the second step,
  as the talk continues.
- **Read**, in place of its: list the open Issues labelled `🙋 needs
  decision` and those labelled `✋ needs action` (one `list_issues` call
  per label), oldest update first. For each, give its number, title,
  state label and last update, and what its body's `## Action needed`
  section asks of the human, if it has one. What waits on them is often
  in the newest note: offer it as the second step, for the Issues they
  name.
- **State** labels, in place of one label at a time: the connector sets
  an Issue's whole label list at once, so read the labels first and write
  them all back: every label that is not a state (`🎯 mission` too), plus
  the one state the note names, by their exact names.
  A dropped name is lost, and a misspelled name creates a label no reader
  counts. Give that whole list in the reply that reports. Every label
  change works this way, a **Decision**'s and an undo's too.
----- END SKILL.md -----
