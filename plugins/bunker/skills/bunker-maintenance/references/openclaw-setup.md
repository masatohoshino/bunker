# OpenClaw: one line in the agent's instructions

OpenClaw may show an agent no list of its skills (Code Mode lists none)
and runs no hook of bunker's, so after setup the agent may answer a
question about earlier work from its own memory without looking in Bunker
memory. One line in the agent's instructions file, `AGENTS.md` in its
workspace, which OpenClaw loads at the start of every session, points it
there. `coord doctor`, run there, has an `OpenClaw` row: `ok` when that
file holds the line.

The human asks for it: the OpenClaw guide's last step sends you a request
to add the line.

- On that request, add it at the end of that file, unchanged, unless it
  is there already; then say it is there and that they can ask you to
  take it out.
- Without that request, do not add it and do not offer it: write
  nothing into that file.
- Write nothing else into that file: the line only points to Bunker
  memory.
- When the human asks you to take it out, or before bunker is removed,
  delete that line alone.

The line, which this guide ends with:
