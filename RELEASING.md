# Releasing bunker

**English** | [日本語](RELEASING.ja.md)

This page owns how bunker is released: the branches and what a pull
request may change there, the steps of a release and who takes each, how
to undo a step, and the repository settings a release relies on.
`AGENTS.md` and `CONTRIBUTING.md` point here. What each step checks is in
the tools: `tools/release` (its header lists the commands),
`tools/release-gate` and `.github/workflows/release.yml`.

## Branches

- `main` is the default branch and holds published releases only. Claude
  Code, Codex and OpenClaw install from it, and an installed copy updates
  when the version there changes. Only `tools/release promote` moves it,
  after the release was published.
- `next` takes every pull request. Nobody installs from it: its version is
  the last release's, and its changes wait under the CHANGELOG's
  `## Unreleased` heading.
- A pull request to `next` adds one line under `## Unreleased` for a
  change an installed copy shows (a pull request from outside leaves that
  to the maintainer, `CONTRIBUTING.md`), and never changes the version or
  `coord.sha256`: CI refuses that (`tools/release pr-check`).
- A release's files come only from the Release workflow: no binary built
  or uploaded by hand, no `coord.sha256` written by hand, no version
  changed outside `prepare`.

## Who takes each step

A person merges a pull request, pushes a tag, runs `publish` and
`promote`, and answers or announces in public. An agent opens pull
requests to `next` and stops there; it runs `prepare`, `release-gate` and
`check-assets` when asked.

## A release

You need git, gh signed in with write access to this repository, jq, the
Go that `.go-version` names (name it with `GO` when it is not `go`), and
for `release-gate` the agents it installs into and npm, with a Node that
OpenClaw takes.

1. Check out `next`, the same commit as on GitHub, with no changes, and
   run:

   ```sh
   tools/release prepare X.Y.Z
   ```

   It ends with `passes` and the branch `release-X.Y.Z`.
2. Install that commit in each agent and check it:

   ```sh
   tools/release-gate --release
   ```

   It ends with `all N checks ok`. An agent not on this computer is named
   with `--skip` and in the pull request. Then run the lines of OpenClaw's
   guide, as they are written, in the newest OpenClaw:

   ```sh
   tools/release-gate --guide
   ```

   It names the OpenClaw it used and ends with `all N checks ok`. When it
   fails, fix the guide or the README on `next` and prepare the release
   again; a question it does not know goes into the guide and into
   `QUESTIONS` in `tools/release-gate`.
3. Push the branch and open a pull request from it to `next`. Check that
   CI passes, its `release check` job included.
4. Merge the pull request. Check that CI passes on the new commit of
   `next`, its `release check` job included.
5. Tag that commit and push the tag:

   ```sh
   git tag vX.Y.Z <commit> && git push origin vX.Y.Z
   ```

6. Wait for the Release workflow of the tag. Check that it passes: it
   ends with `the draft vX.Y.Z waits for a person to publish it`.
7. Read the draft's notes on GitHub (Releases), then publish it:

   ```sh
   tools/release publish vX.Y.Z --repo masatohoshino/bunker
   ```

   It ends with `published vX.Y.Z`. It refuses while a Release run of the
   tag is queued or running, since a run fills the draft again.
8. Move `main` to the release:

   ```sh
   tools/release promote vX.Y.Z --repo masatohoshino/bunker
   ```

   It ends with `main of origin moved to vX.Y.Z`.
9. Update bunker in one agent (README, Update) and check that
   `coord version` names X.Y.Z.

## An emergency fix

A fix that cannot wait for what is on `next`:

1. Make a branch from the last release's tag and push it:

   ```sh
   git switch -c fix-X.Y.Z vX.Y.W && git push origin fix-X.Y.Z
   ```

2. Open a pull request with the fix to `fix-X.Y.Z`, with its line under a
   new `## Unreleased` heading, and merge it.
3. Make the release from `fix-X.Y.Z`, as in A release, with
   `fix-X.Y.Z` in place of `next`.
4. `promote` ends with `vX.Y.Z is not in next of origin`: bring the
   release back to `next` in a pull request from `main`, merged with a
   merge commit (not squash or rebase, which would leave the tag's commit
   out of `next`). When the CHANGELOG conflicts, as it does while `next`
   has an Unreleased section, make a branch from `main`, merge `next`
   into it keeping `## Unreleased` first and `## X.Y.Z` under it, and
   open the pull request from that branch. CI takes such a merge as the
   tag's release (`tools/release merged`).

## When a step fails

- **The Release workflow fails.** When the commit is right and the run
  failed on its way (a runner, the network), run the workflow again: it
  empties the same draft and fills it again. When `verify` refuses the
  commit, or a run fails again the same way (the commit or the tools in
  it are wrong), the tag stays unpublished: delete the draft if there is
  one, fix `next` in a pull request that also turns the CHANGELOG's
  `## X.Y.Z` heading back into `## Unreleased`, and release the next
  version.
- **The draft holds a wrong file.** Never upload by hand: run the workflow
  again, or `tools/release check-assets vX.Y.Z --repo
  masatohoshino/bunker` to see what differs.
- **`promote` refuses.** `main` stays where it was, so no installed copy
  sees the release. A release published by mistake (a wrong file, a wrong
  commit) is left as it is; release the next version, and say in its
  notes not to use the other.
- **`main` moved to a wrong release.** Release the next version with the
  fix. `main` only moves forward.

## Repository settings

Set once by the maintainer:

- Default branch `main`; the branch `next` made from it.
- A ruleset for `main` and one for `next`: block force pushes and
  deletion, and require status checks: on `next`, `coord`,
  `release check` and `public text`; on `main`, `coord` and
  `release check` (`public text` runs on pull requests only, and
  `promote` pushes to `main` a commit CI checked on `next` or
  `fix-X.Y.Z`).
- A ruleset for the tags `v*`: block updates (a tag never moves) and
  deletion.
- Releases: immutable releases on, so a published release's files and
  tag cannot change.
- Actions: the default workflow permissions read only. The Release
  workflow asks for `contents: write` alone.

The rulesets cannot tell a published release from a draft: a push of a
checked commit to `main` passes them before publishing too. That order is
kept by `promote`, which first checks that the release is published and
immutable.

`tools/public-text-check` also refuses each word of a private-words file
kept outside the repository (`~/.config/bunker/private-words`, or the file
`PUBLIC_TEXT_WORDS` names), one word or phrase per line, for names that
are private and are not a repository of this owner.

## Not covered

What neither the tools nor the settings stop:

- A `pushInsteadOf` in the local git configuration sends a push to
  another repository than the remote's URL, which `promote` compares
  with `--repo`.
- A maintainer who pushes `next` to `main` by hand, without `promote`:
  the ruleset lets a checked commit through, and only the rule in
  Branches keeps it out.
- A Release run that starts while `publish` runs, after it found none
  queued or running: `promote` checks the published files again.
