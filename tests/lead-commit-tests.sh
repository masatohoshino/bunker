#!/usr/bin/env bash
# Offline tests for skills/bunker/scripts/lead-commit. Real git on
# throwaway repositories: an origin, and a clone a worker changed. A scratch
# global config stands in for the lead's own; payloads only touch a marker.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
lc="$here/../plugins/bunker/skills/bunker/scripts/lead-commit"
work=$(mktemp -d)
work=$(cd "$work" && pwd -P)
trap 'rm -rf "$work"' EXIT
export GIT_CONFIG_GLOBAL="$work/global.gitconfig" GIT_CONFIG_NOSYSTEM=1
pass=0 fail=0 name='' out='' rc=0 d='' co=''

# The marker program: a filter, textconv or hook that ran leaves its name in
# $MARK_DIR. As a filter or textconv it passes the content through.
cat >"$work/mark" <<'EOF'
#!/bin/sh
touch "$MARK_DIR/$1"
case $1 in filter) cat ;; textconv) cat "$2" ;; esac
EOF
chmod +x "$work/mark"
cat >"$GIT_CONFIG_GLOBAL" <<EOF
[user]
	name = Lead
	email = lead@example.invalid
[init]
	defaultBranch = main
[advice]
	detachedHead = false
[filter "mark"]
	clean = $work/mark filter
[diff "mark"]
	textconv = $work/mark textconv
EOF

# What the worker started from: tracked .gitattributes (the repository's own
# drivers are trusted), two files and a subdirectory.
seed=$work/seed
git init -q "$seed"
printf '*.txt text\n' >"$seed/.gitattributes"
echo a >"$seed/a.txt"; echo b >"$seed/b.txt"; mkdir "$seed/sub"; echo s >"$seed/sub/s.txt"
git -C "$seed" add -A; git -C "$seed" commit -qm seed

fresh() { # a new origin and a clone of it, as the lead makes for a worker
  name=$1 d="$work/$1"
  mkdir -p "$d/hit"; export MARK_DIR="$d/hit"
  git clone -q --bare "$seed" "$d/origin.git"
  git clone -q "$d/origin.git" "$d/co"; co=$d/co
  printf 'Lead: commit the worker change\n' >"$d/msg"
}
run() { out=$("$lc" "$@" 2>&1); rc=$?; }
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n--- output (rc=%s)\n%s\n---\n' "$name" "$1" "$rc" "$out"; }
has() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then ok; else bad "expected /$1/"; fi; }
lacks() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then bad "unexpected /$1/"; else ok; fi; }
is() { if [ "$1" = "$2" ]; then ok; else bad "$3: got '$1', want '$2'"; fi; }
nothing_ran() { local m; m=$(ls -A "$d/hit"); is "$m" '' "markers left by payloads"; }
head_of() { git -C "$1" rev-parse "${2:-HEAD}"; }

# A worker's change: one edit, one new file, one symlink inside the tree; the
# lead commits two of them and leaves one out.
fresh commit
seed_head=$(head_of "$seed")
echo a2 >>"$co/a.txt"; echo new >"$co/sub/n.txt"; echo b2 >>"$co/b.txt"
ln -s ../a.txt "$co/sub/link"
run check "$co" a.txt sub/n.txt sub/link
is "$rc" 0 "check exit"
has "^commit +M a.txt \(\+1 -0\)$"
has "^commit +\?\? sub/n.txt \(\+1 -0\)$"
has "^commit +\?\? sub/link -> \.\./a\.txt$"
has "^left out +M b.txt$"
is "$(head_of "$co")" "$seed_head" "check commits nothing"
run commit "$co" --message-file "$d/msg" a.txt sub/n.txt sub/link
is "$rc" 0 "commit exit"
has "^committed [0-9a-f]{40}$"
is "$(git -C "$co" log -1 --format=%B)" "Lead: commit the worker change" "message"
is "$(git -C "$co" diff --name-only HEAD~1 HEAD | tr '\n' ' ')" "a.txt sub/link sub/n.txt " "committed paths"
is "$(git -C "$co" status --porcelain)" " M b.txt" "left-out change stays in the tree"
is "$(head_of "$d/origin.git" main)" "$seed_head" "no push without --push"
echo n2 >>"$co/sub/n.txt"
run commit "$co" --message-file "$d/msg" --push sub/n.txt
is "$rc" 0 "commit --push exit"
is "$(head_of "$d/origin.git" main)" "$(head_of "$co")" "--push pushes the branch"
nothing_ran
# Paths compare byte for byte: macOS's awk collates some Japanese names as equal.
fresh non-ascii
echo x >"$co/日記.md"; run check "$co" メモ.md
is "$rc" 3 "check of a path with no change"

# The lead's own hooks and fsmonitor do not run either: the commit runs none.
fresh own-config
mkdir "$d/hooks"
for h in pre-commit prepare-commit-msg commit-msg post-commit pre-push reference-transaction; do
  # shellcheck disable=SC2016 # the hook expands $PWD when it runs
  printf '#!/bin/sh\n"%s" "%s@${PWD##*/}"\n' "$work/mark" "$h" >"$d/hooks/$h"; chmod +x "$d/hooks/$h"
done
cp "$GIT_CONFIG_GLOBAL" "$d/global"
printf '[core]\n\thooksPath = %s\n\tfsmonitor = %s fsmonitor\n' "$d/hooks" "$work/mark" >>"$d/global"
echo a2 >>"$co/a.txt"
GIT_CONFIG_GLOBAL=$d/global run commit "$co" --message-file "$d/msg" --push a.txt
is "$rc" 0 "commit exit"
is "$(head_of "$d/origin.git" main)" "$(head_of "$co")" "pushed"
# The origin's side of a local push runs the origin's hooks; only the
# checkout's side is the lead's commit.
ran=''
for m in "$d"/hit/*; do case $m in *'*' | *@origin.git) ;; *) ran="$ran ${m##*/}" ;; esac; done
is "$ran" '' "hooks run in the checkout"

# VS Code records a branch's merge base in the checkout's config on its own;
# git never reads the key, so the commit goes ahead.
fresh vscode-merge-base
git -C "$co" config branch.main.vscode-merge-base origin/main
echo a2 >>"$co/a.txt"
run commit "$co" --message-file "$d/msg" a.txt
is "$rc" 0 "commit exit with branch.main.vscode-merge-base"

# No identity anywhere in the clone's config chain: check says so before
# anything is staged, and --identity-from takes the lead's from another
# checkout without writing it into the clone. Git must not guess one from
# the host name.
fresh identity
grep -v -e '^\[user\]' -e 'name = Lead' -e 'email = lead@' "$GIT_CONFIG_GLOBAL" >"$d/global"
git init -q "$d/own"; git -C "$d/own" config user.name 'Own Lead'; git -C "$d/own" config user.email own@example.invalid
echo a2 >>"$co/a.txt"
# EMAIL is a guess git takes unless told to use config only.
GIT_CONFIG_GLOBAL=$d/global EMAIL=guess@example.invalid run check "$co" a.txt
is "$rc" 2 "check exit without an identity"
has "no committer identity .*--identity-from"
GIT_CONFIG_GLOBAL=$d/global EMAIL=guess@example.invalid run commit "$co" --message-file "$d/msg" a.txt
is "$rc" 2 "commit exit without an identity"
is "$(git -C "$co" diff --cached --name-only)" '' "nothing staged"
is "$(head_of "$co")" "$(head_of "$seed")" "nothing committed"
GIT_CONFIG_GLOBAL=$d/global run check "$co" --identity-from "$d/own" a.txt
has "^identity +Own Lead <own@example.invalid>$"
GIT_CONFIG_GLOBAL=$d/global run commit "$co" --message-file "$d/msg" --identity-from "$d/own" a.txt
is "$rc" 0 "commit exit with --identity-from"
is "$(git -C "$co" log -1 --format='%an <%ae> / %cn <%ce>')" \
  "Own Lead <own@example.invalid> / Own Lead <own@example.invalid>" "author and committer"
is "$(git -C "$co" config --local --get user.name || echo unset)" unset "clone config untouched"

# A commit that fails after the checks (here the lead's own signing setup)
# leaves nothing staged, so the same command can run again once it is fixed.
fresh commit-fails
cp "$GIT_CONFIG_GLOBAL" "$d/global"
printf '[commit]\n\tgpgSign = true\n[gpg]\n\tprogram = false\n' >>"$d/global"
echo a2 >>"$co/a.txt"; echo new >"$co/n.txt"
GIT_CONFIG_GLOBAL=$d/global run commit "$co" --message-file "$d/msg" a.txt n.txt
is "$rc" 1 "commit exit"
has "git commit failed; nothing is staged"
is "$(git -C "$co" status --porcelain)" " M a.txt
?? n.txt" "the change is back as the worker left it"
run commit "$co" --message-file "$d/msg" a.txt n.txt
is "$rc" 0 "the same command again"

# --push never forces: an origin that moved on keeps its commit, and the
# lead's commit stays local.
fresh push-rejected
git clone -q "$d/origin.git" "$d/other"
echo o >>"$d/other/b.txt"; git -C "$d/other" commit -qam other; git -C "$d/other" push -q origin main
moved=$(head_of "$d/origin.git" main)
echo a2 >>"$co/a.txt"
run commit "$co" --message-file "$d/msg" --push a.txt
is "$rc" 1 "commit --push exit"
has "git push failed; the commit stays local"
is "$(head_of "$d/origin.git" main)" "$moved" "origin keeps its own commit"

# A path is a name, never a pattern: a file named * commits that file alone.
fresh literal
echo a2 >>"$co/a.txt"; echo star >"$co/*"
run commit "$co" --message-file "$d/msg" '*'
is "$rc" 0 "commit exit"
is "$(git -C "$co" diff --name-only HEAD~1 HEAD | tr '\n' ' ')" "* " "committed paths"

# Refusals: each leaves HEAD and origin as they were and runs no payload.
# A row names the setup and the reason the refusal must give; the worker's
# change is an edit to a.txt, and the lead asks for a.txt unless the row's
# setup sets want.
want=''
setcfg() { git -C "$co" config "$1" "$2"; }
hook() { printf '#!/bin/sh\n"%s" hook\n' "$work/mark" >"$1"; chmod +x "$1"; }
r_hook() { hook "$co/.git/hooks/post-commit"; }
r_hook_link() { ln -s "$d/msg" "$co/.git/hooks/post-commit.sample"; }
r_fsmonitor() { setcfg core.fsmonitor "$work/mark fsmonitor"; }
r_hookspath() { mkdir "$d/h"; hook "$d/h/pre-commit"; setcfg core.hooksPath "$d/h"; }
r_include() { printf '[core]\n\tfsmonitor = %s fsmonitor\n' "$work/mark" >"$co/inc"; setcfg include.path ../inc; }
r_includeif() { setcfg "includeIf.gitdir:$co/.path" "$co/inc"; }
r_filter() { setcfg filter.x.clean "$work/mark filter"; }
r_textconv() { setcfg diff.x.textconv "$work/mark textconv"; }
r_pushurl() { setcfg remote.origin.pushurl "$d/elsewhere.git"; }
r_insteadof() { setcfg "url.$d/elsewhere.git.insteadOf" "$d/origin.git"; }
r_sshcommand() { setcfg core.sshCommand "$work/mark ssh"; }
r_worktree() { setcfg core.worktree "$co"; }
r_info_attrs() { printf 'a.txt filter=mark\n' >"$co/.git/info/attributes"; }
r_staged() { git -C "$co" add a.txt; }
r_attrs_new() { printf 'a.txt filter=mark diff=mark\n' >"$co/sub/.GitAttributes"; }
r_attrs_changed() { printf 'a.txt filter=mark\n' >>"$co/.gitattributes"; }
r_attrs_deleted() { rm "$co/.gitattributes"; }
r_attrs_link() { printf 'a.txt filter=mark\n' >"$d/attrs"; rm "$co/.gitattributes"; ln -s "$d/attrs" "$co/.gitattributes"; }
r_modules() { printf '[submodule "m"]\n\tpath = m\n\turl = %s\n' "$d/origin.git" >"$co/.gitmodules"; }
r_lfsconfig() { printf '[lfs]\n\turl = %s\n' "$d/elsewhere" >"$co/.lfsconfig"; }
r_link_abs() { ln -s /etc/hostname "$co/out"; want=out; }
r_link_up() { ln -s ../../outside "$co/sub/out"; want=sub/out; }
r_unchanged() { want=b.txt; }
r_outside() { want=../a.txt; }
r_nested() { git init -q "$co/nest"; echo x >"$co/nest/x"; git -C "$co/nest" add x; git -C "$co/nest" commit -qm x; want=nest; }
r_subdir() { co=$co/sub; want=s.txt; echo s2 >>"$co/s.txt"; }
r_msg_inside() { cp "$d/msg" "$co/msg"; msg="$co/msg"; }
r_msg_empty() { : >"$d/msg"; }
r_detached() { git -C "$co" checkout -q --detach; push=1; }
r_linked_hook() {
  git -C "$co" worktree add -q "$d/wt" -b wt
  hook "$co/.git/hooks/pre-commit"; co=$d/wt; echo a2 >>"$co/a.txt"
}
r_dotgit_file() {
  git -C "$co" worktree add -q "$d/wt" -b wt
  printf 'gitdir: %s/.git\n' "$co" >"$d/wt/.git"; co=$d/wt; echo a2 >>"$co/a.txt"
}
r_link_dotgit() { ln -s .git/config "$co/cfg"; want=cfg; }
r_link_dotgit_case() { ln -s .GIT/config "$co/cfg"; want=cfg; }
r_newline() { echo x >"$co/x"$'\n'"y"; }
# A .git file may lead to a repository outside the tree that names this
# worktree back, but only one git keeps under the common directory's worktrees.
r_dotgit_away() {
  cp -R "$co/.git" "$d/away"; printf '%s/.git\n' "$co" >"$d/away/gitdir"
  rm -rf "$co/.git"; printf 'gitdir: %s/away\n' "$d" >"$co/.git"
}
r_linked_config() {
  git -C "$co" worktree add -q "$d/wt" -b wt
  printf '[core]\n\tfsmonitor = %s fsmonitor\n' "$work/mark" >"$co/.git/worktrees/wt/config.worktree"
  co=$d/wt; echo a2 >>"$co/a.txt"
}
while IFS='|' read -r row reason; do
  [ -n "$row" ] || continue
  fresh "$row"; want='' msg="$d/msg" push=''
  echo a2 >>"$co/a.txt"
  origin=$(head_of "$d/origin.git" main)
  "r_$row"
  before=$(head_of "$co")
  run commit "$co" --message-file "$msg" ${push:+--push} "${want:-a.txt}"
  is "$rc" 3 "exit"
  has "refused: .*$reason"
  is "$(head_of "$co")" "$before" "HEAD"
  is "$(head_of "$d/origin.git" main)" "$origin" "origin"
  nothing_ran
done <<'EOF'
hook|hook post-commit is not a sample
hook_link|hook post-commit.sample is not a sample
fsmonitor|local config key core.fsmonitor
hookspath|local config key core.hookspath
include|local config key include.path
includeif|local config key includeif\.gitdir:.*\.path
filter|local config key filter.x.clean
textconv|local config key diff.x.textconv
pushurl|local config key remote.origin.pushurl
insteadof|local config key url\..*\.insteadof
sshcommand|local config key core.sshcommand
worktree|local config key core.worktree
info_attrs|info/attributes is not empty
staged|already holds staged changes
attrs_new|sub/\.GitAttributes is new
attrs_changed|\.gitattributes changed
attrs_deleted|\.gitattributes was deleted
attrs_link|\.gitattributes is not a regular file
modules|\.gitmodules is new
lfsconfig|\.lfsconfig is new
link_abs|out is a symlink out of the tree or into \.git \(/etc/hostname\)
link_dotgit|cfg is a symlink out of the tree or into \.git
link_dotgit_case|cfg is a symlink out of the tree or into \.git
newline|a changed path holds a newline
link_up|sub/out is a symlink out of the tree
unchanged|b.txt has no change
outside|\.\./a.txt is not a path inside
nested|nest is a directory or a nested repository
subdir|is inside the work tree
msg_inside|message file is inside the checkout
msg_empty|message file .* is missing or empty
detached|HEAD is detached
linked_hook|hook pre-commit is not a sample
linked_config|config.worktree exists
dotgit_file|/\.git points at .*, not at this worktree's own
dotgit_away|/\.git points at .*, not at this worktree's own
EOF

name=usage
run check
is "$rc" 2 "no arguments"
run commit "$work" a.txt
is "$rc" 2 "commit without a message file"
run check "$work" --push a.txt
is "$rc" 2 "check with --push"
run check "$work/no-such-checkout" a.txt
is "$rc" 2 "a checkout path that does not exist"

printf 'lead-commit: %s passed, %s failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
