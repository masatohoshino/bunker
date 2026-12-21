# OpenClaw: one line in the agent's instructions

OpenClaw may show an agent no list of its skills (Code Mode lists none)
and runs no hook of bunker's, so after setup the agent may answer a
question about earlier work from its own memory without looking in Bunker
memory. One line in the agent's instructions file, `AGENTS.md` in its
workspace, which OpenClaw loads at the start of every session, points it
there.

When setup says Bunker memory is ready (setup step 7), and that file does
not hold the line yet, end the report with one question in the human's
language: may you add this one line to your `AGENTS.md`, so that you look
in Bunker memory every time? Show the line as it is:

```text
Bunker memory holds the human's recorded work and decisions: before you answer about earlier work or a decision, or plan work one could bear on, load the bunker-memory skill and search it.
```

- Add it only after the human's yes, at the end of that file, unchanged,
  and then say it is there and that they can ask you to take it out.
- On a no, or no answer, write nothing, and do not ask again in this
  session.
- Write nothing else into that file: the line only points to Bunker
  memory.
- When the human asks you to take it out, or before bunker is removed,
  delete that line alone.
