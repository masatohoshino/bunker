# Contributing to bunker

**English** | [日本語](CONTRIBUTING.ja.md)

bunker is maintained by one person. Replies to Issues and pull requests
take about a week.

## Issues

- A bug or a proposal goes through the Issue forms. An Issue is public:
  leave out the name of your record's repository, file paths and anything
  from the record itself.
- A question about using bunker goes through the Bug form.
- A security issue is reported privately, as [SECURITY.md](SECURITY.md)
  says.
- [VISION.md](VISION.md) says what bunker is for. A proposal outside it is
  closed with a short reason.

## What is supported

bunker is meant for every agent you use ([VISION.md](VISION.md)). One
person builds it, so how far each is checked differs today:

| | Agents | What to expect |
| --- | --- | --- |
| Main | Claude Code | Developed and used with it every day. Bugs are fixed first. |
| Tested | Codex, ChatGPT, OpenClaw | Checked when the parts they use change. Bugs are fixed. |
| Best effort | Hermes Agent, Muse | A report is welcome; a fix may wait. |

bunker is developed on Linux and checked on macOS and Windows. A bug on
any of the three is a bug.

A report or a fix for an agent or a system not listed here is welcome:
that is how the list grows.

## Pull requests

- A small fix (a bug with a clear cause, a wrong sentence, a broken link)
  can come as a pull request directly.
- A new feature or a change in behavior starts as a Proposal Issue. Open
  the pull request once the Issue is agreed.
- Changes to the plugin (`plugins/bunker/`: the skills, hooks, manifests, `codex/` and `claude/`), `.github/` and
  `tools/` are read line by line, because they run with the credentials of
  the person who installed bunker or reach an agent as instructions. Keep
  them small and say why each line changes.
- Open the pull request against the branch `next`
  ([RELEASING.md](RELEASING.md) says why). Do not change the version or
  `CHANGELOG.md`: the maintainer adds the CHANGELOG line at merge.
- Leave out of its title, body and commits a path in your home folder and
  the name of a private repository; CI checks them with
  `tools/public-text-check`.
- Keep at most two pull requests open at a time.

## Before you open one

Run the checks in [AGENTS.md](AGENTS.md), "Commands". They need Go, bash,
jq, git, Python 3 and shellcheck. CI runs the Go checks and the tests on
every pull request, and shellcheck on part of the scripts.
`claude plugin validate .` needs Claude Code; without it, leave that one
to the maintainer. In the pull request, say what you changed, why, and how
you checked it: the command you ran or what your agent did, and what you
saw.

The maintainer writes the Japanese pages and runs the mutation check that
AGENTS.md asks for. Write the English, and say which Japanese page needs
to follow.

## Pull requests written by an agent

They are welcome. A person runs the change and reads the diff before
opening it, and the pull request says how that person checked it. A pull
request that does not say so is closed, and is reopened once it does.

## License

Contributions are under the [MIT License](LICENSE).
