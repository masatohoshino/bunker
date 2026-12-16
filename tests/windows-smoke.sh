#!/usr/bin/env bash
# Smoke test of bunker's Claude Code launchers and rules on Windows, run in
# Git Bash with a coord program built for Windows (tools/build-coord):
#   bash tests/windows-smoke.sh <coord.exe>
# It sets up a scratch configuration folder inside a scratch user folder
# (USERPROFILE) under this account's own, so nothing of this account's
# Claude Code is read or written: setup, a run through a launcher, an
# inline-only refusal, a project's BUNKER_DIR that does not choose the
# program, a second setup, a folder with a space refused, a folder another
# account may change refused by setup and named by coord doctor, removal,
# and BUNKER_CLAUDE_SETUP that does not make the plugin's coord set up.
set -u
[ $# = 1 ] && [ -f "$1" ] || { echo "usage: bash tests/windows-smoke.sh <coord.exe>" >&2 && exit 2; }
root=$(cd "$(dirname "$0")/../plugins/bunker" && pwd)
v=$(sed -n 's/^VERSION=//p' "$root/skills/bunker-memory/scripts/coord")
t=$(mktemp -d "$HOME/.bunker-smoke.XXXXXX")
trap 'rm -rf "$t"' EXIT
prof=$t/prof cfg=$t/prof/.claude
plug=$cfg/plugins/cache/bunker/bunker/$v
mkdir -p "$plug" "$prof/bunker/bin" && cp -R "$root/skills" "$root/claude" "$plug/"
cp "$1" "$prof/bunker/bin/coord-$v-windows-amd64.exe"
USERPROFILE=$(cygpath -w "$prof") BUNKER_DIR=$(cygpath -m "$prof/bunker") BUNKER_DB=$(cygpath -m "$t/rec.db") COORD_NO_DOWNLOAD=1
export USERPROFILE BUNKER_DIR BUNKER_DB COORD_NO_DOWNLOAD
st=$cfg/settings.json launchers=$(cygpath -m "$cfg")/bunker
pass=0 fail=0
check() { # what, then a command that succeeds when it holds
  local what=$1
  shift
  if "$@"; then pass=$((pass + 1)); else fail=$((fail + 1)) && printf 'FAIL %s\n%s\n' "$what" "$out"; fi
}
has() { printf '%s\n' "$out" | grep -qE -- "$1"; }
run() { out=$("$@" 2>&1); rc=$?; }

run "$plug/claude/setup"
check "setup writes" test "$rc" = 0
check "rules in forward slashes" grep -qF "\"Bash($launchers/coord *)\"" "$st"
run "$cfg/bunker/coord" version
check "a launcher runs coord" has "$v"
run "$cfg/bunker/coord" store 1 "$st" --source me --body x
check "inline-only refusal" has "which bunker's fixed launchers do not run"
mkdir -p "$t/proj/bin"
run env BUNKER_DIR="$(cygpath -m "$t/proj")" "$cfg/bunker/coord" version
check "a project's BUNKER_DIR does not choose the program" has "$v"
run "$plug/claude/setup"
check "a second setup writes nothing" has 'current; nothing written'
sp="$t/sp ace/.claude/plugins/cache/bunker/bunker/$v"
mkdir -p "$sp" && cp -R "$root/skills" "$root/claude" "$sp/"
run "$sp/claude/setup"
check "a folder with a space is refused" has 'no rule can name .*nothing written'
check "the refusal writes nothing" test ! -e "$t/sp ace/.claude/settings.json" -a ! -e "$t/sp ace/.claude/bunker"
cp "$st" "$t/st.before"
MSYS2_ARG_CONV_EXCL='*' icacls "$(cygpath -w "$cfg/bunker")" /grant '*S-1-5-32-545:(M)' >/dev/null
run "$plug/claude/setup"
check "a folder Users may change is refused" has 'can be changed by .*nothing written'
printf '  setup said: %s\n' "$out"
check "the refusal leaves the settings" cmp -s "$st" "$t/st.before"
"$plug/skills/bunker-memory/scripts/coord" init --local >/dev/null 2>&1
run env CLAUDECODE=1 "$plug/skills/bunker-memory/scripts/coord" doctor
check "coord doctor names it" has "permission rules are in .*, but .*can be changed by"
printf '  coord doctor said: %s\n' "$(printf '%s\n' "$out" | grep 'permission rules')"
MSYS2_ARG_CONV_EXCL='*' icacls "$(cygpath -w "$cfg/bunker")" /remove:g '*S-1-5-32-545' >/dev/null
run "$plug/claude/setup" --remove
check "removal" has '^removed '
check "removal leaves no launcher" test ! -e "$cfg/bunker"
pm=$(cygpath -m "$plug")
run env BUNKER_CLAUDE_SETUP="$pm" "$plug/skills/bunker-memory/scripts/coord" add "$pm"
check "BUNKER_CLAUDE_SETUP set for the plugin's coord sets nothing up" test ! -e "$cfg/bunker"
norule() { ! grep -q 'Bash(' "$st"; }
check "nor writes a rule" norule
printf 'windows-smoke: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" = 0 ]
