#!/usr/bin/env bash
# Offline tests of the coord launcher (skills/bunker-memory/scripts/coord): it
# runs the binary for this platform and plugin version from <dir>/bin/, and on
# first use downloads it with gh (else, or when gh cannot, with curl) from the
# release of that version, checked against the release's SHA256SUMS. Stub gh
# and curl serve the release from a directory; stub uname and cygpath name the
# platform. No network.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# A copy of the launcher, without the plugin's coord.sha256 beside it, which
# a release commit carries with the real release's sums: the stub release
# has its own (the plugin-sums rows below give the copy one).
mkdir -p "$work/scripts"
cp "$here/../plugins/bunker/skills/bunker-memory/scripts/coord" "$work/scripts/coord"
launcher=$work/scripts/coord
version=$(sed -n 's/^VERSION=//p' "$launcher")
pass=0 fail=0 name='' out='' rc=0
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n--- output (rc=%s)\n%s\n---\n' "$name" "$1" "$rc" "$out"; }
has() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then ok; else bad "expected /$1/"; fi; }
rc_is() { if [ "$rc" = "$1" ]; then ok; else bad "expected exit $1"; fi; }
lacks() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then bad "unexpected /$1/"; else ok; fi; }

# The stubs. gh logs its arguments and copies each --pattern file that the
# release directory holds into --dir, or fails as STUB_GH_FAIL says; with
# STUB_GH_RACE another first run installs the binary there meanwhile.
mkdir -p "$work/stub"
cat >"$work/stub/gh" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$STUB/gh.log"
if [ -n "${STUB_GH_FAIL:-}" ]; then printf 'release download failed\n%s\n' "$STUB_GH_FAIL" >&2; exit 1; fi
dir='' pats=()
while [ $# -gt 0 ]; do
  case "$1" in
    --dir) dir=$2; shift ;;
    --pattern) pats+=("$2"); shift ;;
  esac
  shift
done
for p in "${pats[@]}"; do [ ! -f "$STUB/release/$p" ] || cp "$STUB/release/$p" "$dir/"; done
[ -z "${STUB_GH_RACE:-}" ] || install -m 755 "$STUB/release/${pats[0]}" "$STUB_GH_RACE"
EOF
# This curl is offline: it logs and fails, so a test whose gh fails never
# reaches the network.
cat >"$work/stub/curl" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$STUB/curl.log"
echo "curl: (6) Could not resolve host: github.com" >&2
exit 6
EOF
# shellcheck disable=SC2016 # the stubs expand their own variables
printf '#!/bin/sh\ncase "$1" in -s) echo "$STUB_OS" ;; -m) echo "$STUB_ARCH" ;; esac\n' >"$work/stub/uname"
# shellcheck disable=SC2016 # the stub expands its own variable
printf '#!/bin/sh\necho "$STUB/localappdata"\n' >"$work/stub/cygpath"
chmod 755 "$work/stub/"*
export PATH="$work/stub:$PATH"
unset BUNKER_DIR XDG_DATA_HOME LOCALAPPDATA STUB_GH_FAIL CODEX_SANDBOX CODEX_SANDBOX_NETWORK_DISABLED CODEX_THREAD_ID COORD_INLINE_ONLY

# A release: one asset, a script that says it ran, and SHA256SUMS naming it.
release() { # asset [sum]
  rm -rf "$STUB/release" && mkdir -p "$STUB/release"
  # shellcheck disable=SC2016 # the asset expands its own variables
  printf '#!/bin/sh\necho "ran %s launcher=$COORD_LAUNCHER args=$*"\n' "$1" >"$STUB/release/$1"
  sum=${2:-$(sha256sum <"$STUB/release/$1" | cut -d' ' -f1)}
  printf '%s  %s\n' "$sum" "$1" >"$STUB/release/SHA256SUMS"
}
fresh() { # name os arch
  name=$1
  export STUB="$work/$name" STUB_OS=$2 STUB_ARCH=$3 BUNKER_DIR="$work/$name/data"
  mkdir -p "$STUB"
}
run() { out=$("$launcher" "$@" 2>&1); rc=$?; }
calls() { if [ -f "$STUB/gh.log" ]; then wc -l <"$STUB/gh.log" | tr -d ' '; else echo 0; fi; }

# First use downloads, checks and installs the binary, then runs it with the
# arguments and its own path; a second use runs it without a download.
while IFS='|' read -r os arch asset installed; do
  fresh "first-use-$os-$arch" "$os" "$arch"
  release "$asset"
  run status 5 --repo o/n
  rc_is 0; has "^ran $asset launcher=$launcher args=status 5 --repo o/n$"
  if grep -qx "release download v$version --repo github.com/masatohoshino/bunker --pattern $asset --pattern SHA256SUMS --dir $BUNKER_DIR/bin/.*" "$STUB/gh.log"; then ok; else bad "gh call: $(cat "$STUB/gh.log")"; fi
  if [ -x "$BUNKER_DIR/bin/$installed" ]; then ok; else bad "not installed as $installed"; fi
  run next-id 5
  rc_is 0; has "^ran $asset .*args=next-id 5$"
  if [ "$(calls)" = 1 ]; then ok; else bad "downloaded again"; fi
  if [ -z "$(find "$BUNKER_DIR/bin" -name '.fetch.*')" ]; then ok; else bad "left a download directory"; fi
done <<ROWS
Linux|x86_64|coord-linux-amd64|coord-$version-linux-amd64
Linux|aarch64|coord-linux-arm64|coord-$version-linux-arm64
Darwin|arm64|coord-darwin-arm64|coord-$version-darwin-arm64
Darwin|x86_64|coord-darwin-amd64|coord-$version-darwin-amd64
MINGW64_NT-10.0|x86_64|coord-windows-amd64.exe|coord-$version-windows-amd64.exe
ROWS

# Installing a version's binary where an earlier version's is says bunker was
# updated, once, naming both versions: the agent's cue to run the maintenance
# check. A first install anywhere, one that another first run made meanwhile,
# and every run after, say nothing of it.
notice="coord: bunker $version is new on this computer"
fresh first-install Linux x86_64
release coord-linux-amd64
run status 1
rc_is 0; if printf '%s\n' "$out" | grep -qF "$notice"; then bad "a first install said updated"; else ok; fi
fresh first-install-race Linux x86_64
release coord-linux-amd64
STUB_GH_RACE="$BUNKER_DIR/bin/coord-$version-linux-amd64" run status 1
rc_is 0; if printf '%s\n' "$out" | grep -qF "$notice"; then bad "another first run's install said updated"; else ok; fi
# bin/ (group bits by ls) is this account's, or the group's too in a data
# directory shared with it (setgid and group rwx), where the group runs coord.
# There each run's mark of its version is the group's to renew too (another
# member's run touches it), under any umask; elsewhere it is the umask's.
um=$(umask)
umask 022
while read -r mode bits mark; do
  fresh "data-dir-$mode" Linux x86_64
  release coord-linux-amd64
  mkdir -p "$BUNKER_DIR" && chmod "$mode" "$BUNKER_DIR" && run status 1
  # shellcheck disable=SC2254,SC2012 # the row's bits are a pattern; ls -ld of one fixed path
  if [ "$rc" = 0 ] && [ -n "$(find "$BUNKER_DIR/bin/coord-$version-linux-amd64" -perm -055)" ] && case $(ls -ld "$BUNKER_DIR/bin" | cut -c5-7) in $bits) true ;; *) false ;; esac; then ok; else out=$(ls -lR "$BUNKER_DIR"); bad "bin/ group bits are not $bits, or coord did not run"; fi
  # shellcheck disable=SC2012 # ls -l of one fixed path
  if [ "$(ls -l "$BUNKER_DIR/bin/.used-$version-linux-amd64" | cut -c6)" = "$mark" ]; then ok; else out=$(ls -la "$BUNKER_DIR/bin"); bad "the mark's group write bit is not $mark"; fi
done <<ROWS
700 --- -
2770 rw[xs] w
2755 --[-S] -
ROWS
umask "$um"
fresh updated Linux x86_64
release coord-linux-amd64
mkdir -p "$BUNKER_DIR/bin"
for v in 0.0.1-linux-amd64 0.0.2-linux-amd64 0.0.3-darwin-arm64; do
  printf '#!/bin/sh\necho "ran %s"\n' "$v" >"$BUNKER_DIR/bin/coord-$v"
  chmod 755 "$BUNKER_DIR/bin/coord-$v"
done
touch -t 202001010000 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
touch -t 202101010000 "$BUNKER_DIR/bin/coord-0.0.2-linux-amd64"
# The notice goes to stderr: callers read coord's stdout as its output.
out=$("$launcher" status 1 2>"$STUB/err"); rc=$?
rc_is 0; has '^ran coord-linux-amd64 .*args=status 1$'
if printf '%s\n' "$out" | grep -qF "$notice"; then bad "the notice went to stdout"; else ok; fi
out=$(cat "$STUB/err")
has "^$notice \(was 0\.0\.2\); check Bunker memory once \(the bunker-maintenance skill's Check\)"
run status 1
rc_is 0; if printf '%s\n' "$out" | grep -qF "$notice"; then bad "said updated again"; else ok; fi

# COORD_NO_DOWNLOAD, the session-start hook's mode, runs this version's binary
# when it is here; else it downloads nothing, runs no earlier version's, and
# exits 2.
fresh no-download Linux x86_64
release coord-linux-amd64
mkdir -p "$BUNKER_DIR/bin"
printf '#!/bin/sh\necho "ran old"\n' >"$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
chmod 755 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
COORD_NO_DOWNLOAD=1 run session-start
rc_is 2
if [ "$(calls)" = 0 ] && [ ! -e "$STUB/curl.log" ] && ! printf '%s\n' "$out" | grep -q '^ran'; then ok; else bad "downloaded or ran a binary"; fi
run status 1
COORD_NO_DOWNLOAD=1 run session-start
rc_is 0; has '^ran coord-linux-amd64 .*args=session-start$'

# Codex starts the MCP server in that mode (mcp.json). After an update the
# server exits at once and leaves this version's download running in a
# process group of its own, so the next start finds the binary with no coord
# command run; on Windows, where Codex ends what the server leaves behind,
# it downloads first and then serves.
fresh no-download-mcp Linux x86_64
release coord-linux-amd64
COORD_NO_DOWNLOAD=1 run mcp
rc_is 2
for _ in $(seq 100); do [ ! -x "$BUNKER_DIR/bin/coord-$version-linux-amd64" ] || break; sleep 0.1; done
if [ -x "$BUNKER_DIR/bin/coord-$version-linux-amd64" ]; then ok; else bad "the MCP server's start left no download for the next start"; fi
fresh no-download-mcp-windows MINGW64_NT-10.0 x86_64
release coord-windows-amd64.exe
COORD_NO_DOWNLOAD=1 run mcp
rc_is 0; has '^ran coord-windows-amd64.exe .*args=mcp$'

# A record on a GitHub Enterprise host sets GH_HOST; bunker's own release
# still comes from github.com.
fresh gh-host Linux x86_64
release coord-linux-amd64
GH_HOST=ghe.example.com run status 1
rc_is 0
if grep -q -- "--repo github.com/masatohoshino/bunker " "$STUB/gh.log"; then ok; else bad "gh call: $(cat "$STUB/gh.log")"; fi

# Without BUNKER_DIR the binary lives in the platform's bunker data directory.
fresh default-dir-linux Linux x86_64
release coord-linux-amd64
unset BUNKER_DIR
XDG_DATA_HOME="$STUB/xdg" run status 1
rc_is 0
if [ -x "$STUB/xdg/bunker/bin/coord-$version-linux-amd64" ]; then ok; else bad "not in XDG_DATA_HOME/bunker/bin"; fi
fresh default-dir-darwin Darwin arm64
release coord-darwin-arm64
unset BUNKER_DIR
HOME="$STUB/home" run status 1
rc_is 0
if [ -x "$STUB/home/Library/Application Support/bunker/bin/coord-$version-darwin-arm64" ]; then ok; else bad "not in Application Support/bunker/bin"; fi

# Every failure exits 2 naming its cause and the next step, and installs
# nothing, so the next run downloads again.
next='Run the same command again once that is fixed'
fresh bad-sum Linux x86_64
release coord-linux-amd64 0000000000000000000000000000000000000000000000000000000000000000
run status 1
rc_is 2; has 'coord-linux-amd64 of release v.* hashes to [0-9a-f]{64}, not 0{64}'; has "$next"
if [ ! -e "$BUNKER_DIR" ]; then ok; else bad "installed or left: $(ls -AR "$BUNKER_DIR")"; fi

fresh not-listed Linux x86_64
release coord-linux-amd64
printf '%s  %s\n' "$(sha256sum <"$STUB/release/coord-linux-amd64" | cut -d' ' -f1)" coord-darwin-arm64 >"$STUB/release/SHA256SUMS"
run status 1
rc_is 2; has 'SHA256SUMS of release v.* lists no coord-linux-amd64'; has "$next"
if [ ! -e "$BUNKER_DIR/bin/coord-$version-linux-amd64" ]; then ok; else bad "installed"; fi

# gh fails only when no --pattern matches, so a release that lacks one of the
# two files downloads the other and returns 0.
for missing in SHA256SUMS coord-linux-amd64; do
  fresh "release-lacks-$missing" Linux x86_64
  release coord-linux-amd64
  rm "$STUB/release/$missing"
  run status 1
  rc_is 2; has "release v.* has no $missing; the release is incomplete"; has "$next"
  if [ ! -e "$BUNKER_DIR" ]; then ok; else bad "installed or left: $(ls -AR "$BUNKER_DIR")"; fi
done

# On Windows without BUNKER_DIR, the data directory comes from LOCALAPPDATA.
fresh windows-no-localappdata MINGW64_NT-10.0 x86_64
release coord-windows-amd64.exe
unset BUNKER_DIR
run status 1
rc_is 2; has 'LOCALAPPDATA is not set; set BUNKER_DIR'; has "$next"
if [ "$(calls)" = 0 ]; then ok; else bad "downloaded without a directory"; fi
fresh windows-localappdata MINGW64_NT-10.0 x86_64
release coord-windows-amd64.exe
unset BUNKER_DIR
LOCALAPPDATA='C:\Users\h\AppData\Local' run status 1
rc_is 0
if [ -x "$STUB/localappdata/bunker/bin/coord-$version-windows-amd64.exe" ]; then ok; else bad "not in LOCALAPPDATA/bunker/bin"; fi
# BUNKER_CLAUDE_SETUP, by which claude/setup runs coord's program as its
# settings writer on Windows, never reaches the program by this path, an
# earlier version's run when a download fails included.
fresh setup-name MINGW64_NT-10.0 x86_64
mkdir -p "$BUNKER_DIR/bin"
for b in "coord-$version-windows-amd64.exe" coord-0.0.1-windows-amd64.exe; do
  # shellcheck disable=SC2016 # the stub expands its own variable
  printf '#!/bin/sh\necho "setup=${BUNKER_CLAUDE_SETUP-unset}"\n' >"$BUNKER_DIR/bin/$b" && chmod 755 "$BUNKER_DIR/bin/$b"
done
BUNKER_CLAUDE_SETUP=/c/p run add /c/p
rc_is 0; has '^setup=unset$'
rm "$BUNKER_DIR/bin/coord-$version-windows-amd64.exe"
BUNKER_CLAUDE_SETUP=/c/p STUB_GH_FAIL='HTTP 404: Not Found' run add /c/p
rc_is 0; has '^setup=unset$'
# A BUNKER_DIR in the form C:/x is an absolute path there too, read in
# Git Bash's form as claude/setup reads it, also inline-only.
fresh windows-drive-slash MINGW64_NT-10.0 x86_64
release coord-windows-amd64.exe
BUNKER_DIR='C:/Users/h/AppData/Local/bunker' COORD_INLINE_ONLY=1 run status 1
rc_is 0; has '^ran coord-windows-amd64.exe'
# On Windows, Git Bash hands the helper every argument as written (the
# helper converts the paths among them); elsewhere its environment is as it was.
while read -r os bin excl; do
  fresh "args-$os" "$os" x86_64
  mkdir -p "$BUNKER_DIR/bin"
  # shellcheck disable=SC2016 # the stub expands its own variables
  printf '#!/bin/sh\necho "excl=${MSYS2_ARG_CONV_EXCL-unset}"\nfor a; do echo "<$a>"; done\n' >"$BUNKER_DIR/bin/$bin" && chmod 755 "$BUNKER_DIR/bin/$bin"
  run store 1 /c/f --key '/k x' --source a=/s ''
  if [ "$out" = "$(printf '%s\n' "excl=$excl" '<store>' '<1>' '</c/f>' '<--key>' '</k x>' '<--source>' '<a=/s>' '<>')" ]; then ok; else bad "arguments or environment changed"; fi
done <<ROWS
MINGW64_NT-10.0 coord-$version-windows-amd64.exe *
Linux coord-$version-linux-amd64 unset
ROWS

fresh download-fails Linux x86_64
release coord-linux-amd64
STUB_GH_FAIL='HTTP 404: Not Found' run status 1
rc_is 2; has "cannot download coord-linux-amd64 of release v.* from masatohoshino/bunker \(HTTP 404: Not Found; https://github.com/masatohoshino/bunker/releases/download/v$version/coord-linux-amd64: curl: \(6\) Could not resolve host: github.com\); check the network and gh auth status"; has "$next"; has 'connector.md'
run status 1
rc_is 0; has '^ran coord-linux-amd64'

# A failed download removes only the folders it made: an existing folder
# reached through a new one (new/../existing) stays.
fresh dotdot Linux x86_64
mkdir -p "$STUB/existing"
BUNKER_DIR="$STUB/new/../existing" STUB_GH_FAIL='HTTP 404: Not Found' run status 1
rc_is 2; if [ -d "$STUB/existing" ] && [ ! -e "$STUB/new" ]; then ok; else out="$out$(ls -A "$STUB")"; bad "removed a folder it did not make, or left one it did"; fi

# Two first runs at once on a new data folder: both succeed.
fresh two-at-once Linux x86_64
release coord-linux-amd64
BUNKER_DIR="$STUB/a/b/c" "$launcher" status 1 >"$STUB/other" 2>&1 &
BUNKER_DIR="$STUB/a/b/c" run status 1; rc_is 0
wait $!; rc=$?; out=$(cat "$STUB/other"); rc_is 0

# A failed download with a binary of an earlier version in place runs that
# one and says so; the next run, with the network back, installs the new one.
fresh download-fails-with-older Linux x86_64
release coord-linux-amd64
mkdir -p "$BUNKER_DIR/bin"
printf '#!/bin/sh\necho "ran the older coord args=$*"\n' >"$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
chmod 755 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
STUB_GH_FAIL='HTTP 404: Not Found' run status 1
rc_is 0; has 'cannot download coord-linux-amd64 of release v.*; running coord-0.0.1-linux-amd64 until then'; has '^ran the older coord args=status 1$'
if [ -z "$(find "$BUNKER_DIR/bin" -name '.fetch.*')" ]; then ok; else bad "left a download directory"; fi
# An older coord takes the hosts' session lists only as files; the lead
# scripts' last --host-sessions is handed over so (after an option that
# takes no value too), free text never.
mkdir -p "$STUB/hb" && printf '#!/bin/sh\necho "[]"\n' >"$STUB/hb/claude" && chmod 755 "$STUB/hb/claude"
PATH="$STUB/hb:$PATH" STUB_GH_FAIL='HTTP 404: Not Found' run claim 1 --lead self --no-sync --host-sessions
rc_is 0; has '^ran the older coord args=claim 1 --lead self --no-sync --claude-sessions [^ ]*/claude$'
PATH="$STUB/hb:$PATH" STUB_GH_FAIL='HTTP 404: Not Found' run note 1 --body --host-sessions
rc_is 0; has '^ran the older coord args=note 1 --body --host-sessions$'
# Behind bunker's Claude Code launchers (inline-only), an older binary,
# which would not keep to that mode, never runs: the failure stands.
COORD_INLINE_ONLY=1 STUB_GH_FAIL='HTTP 404: Not Found' run status 1
rc_is 2; has 'cannot download coord-linux-amd64'; lacks 'ran the older'
run status 1
rc_is 0; has '^ran coord-linux-amd64'
# Of two earlier binaries the newer runs, and one of another platform never.
fresh download-fails-newest Linux x86_64
release coord-linux-amd64
mkdir -p "$BUNKER_DIR/bin"
for v in 0.0.1-linux-amd64 0.0.2-linux-amd64 0.0.3-darwin-arm64; do
  printf '#!/bin/sh\necho "ran %s"\n' "$v" >"$BUNKER_DIR/bin/coord-$v"
  chmod 755 "$BUNKER_DIR/bin/coord-$v"
done
touch -t 202001010000 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
touch -t 202101010000 "$BUNKER_DIR/bin/coord-0.0.2-linux-amd64"
STUB_GH_FAIL='HTTP 404: Not Found' run status 1
rc_is 0; has '^ran 0.0.2-linux-amd64$'
# A binary that fails its checksum is never replaced by an earlier one.
fresh bad-sum-with-older Linux x86_64
release coord-linux-amd64 0000000000000000000000000000000000000000000000000000000000000000
mkdir -p "$BUNKER_DIR/bin"
printf '#!/bin/sh\necho "ran the older coord"\n' >"$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
chmod 755 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
run status 1
rc_is 2; has 'hashes to [0-9a-f]{64}, not 0{64}'

fresh no-gh Linux x86_64
mkdir -p "$work/stub-none" && cp "$work/stub/uname" "$work/stub-none/"
out=$(PATH="$work/stub-none" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 2; has 'gh or curl is required to fetch coord'; has "$next"
# With neither, a binary of an earlier version still runs.
mkdir -p "$BUNKER_DIR/bin"
printf '#!/bin/sh\necho "ran the older coord args=$*"\n' >"$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
chmod 755 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
out=$(PATH="$work/stub-none" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 0; has 'gh or curl is required to fetch coord .*; running coord-0.0.1-linux-amd64 until then'; has '^ran the older coord args=status 1$'

# Without gh, curl fetches the release from its public URL, checked the same
# way; a failed download names the URL.
mkdir -p "$work/stub-curl" && cp "$work/stub/uname" "$work/stub-curl/"
for t in bash cp mkdir mktemp awk sha256sum shasum perl chmod mv rm rmdir; do p=$(command -v "$t") && ln -sf "$p" "$work/stub-curl/$t"; done
cat >"$work/stub-curl/curl" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$STUB/curl.log"
o='' url=''
while [ $# -gt 0 ]; do case "$1" in -o) o=$2; shift ;; -*) ;; *) url=$1 ;; esac; shift; done
f=$STUB/release/${url##*/}
[ -f "$f" ] || { echo "curl: (22) The requested URL returned error: 404" >&2; exit 22; }
cp "$f" "$o"
EOF
chmod 755 "$work/stub-curl/curl"
fresh curl-only Linux x86_64
release coord-linux-amd64
out=$(PATH="$work/stub-curl" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 0; has '^ran coord-linux-amd64 .*args=status 1$'
if grep -qx -- "-fsSL --proto =https --proto-redir =https --connect-timeout 20 -o $BUNKER_DIR/bin/.fetch.[^ ]*/coord-linux-amd64 https://github.com/masatohoshino/bunker/releases/download/v$version/coord-linux-amd64" "$STUB/curl.log"; then ok; else bad "curl call: $(cat "$STUB/curl.log")"; fi
fresh curl-fails-with-older Linux x86_64
rm -rf "$STUB/release"
mkdir -p "$BUNKER_DIR/bin"
printf '#!/bin/sh\necho "ran the older coord"\n' >"$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
chmod 755 "$BUNKER_DIR/bin/coord-0.0.1-linux-amd64"
out=$(PATH="$work/stub-curl" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 0; has 'running coord-0.0.1-linux-amd64 until then'; has '^ran the older coord$'
fresh curl-bad-sum Linux x86_64
release coord-linux-amd64 0000000000000000000000000000000000000000000000000000000000000000
out=$(PATH="$work/stub-curl" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 2; has 'hashes to [0-9a-f]{64}, not 0{64}'
if [ ! -e "$BUNKER_DIR/bin/coord-$version-linux-amd64" ]; then ok; else bad "installed"; fi
fresh curl-404 Linux x86_64
release coord-linux-amd64
rm "$STUB/release/SHA256SUMS"
BUNKER_DIR="$STUB/data/new/"  # two folders this run makes, named with a trailing slash
out=$(PATH="$work/stub-curl" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 2; has "cannot download coord-linux-amd64 of release v.* \(https://github.com/masatohoshino/bunker/releases/download/v$version/SHA256SUMS: curl: \(22\) .*404\); check that https://github.com/masatohoshino/bunker/releases/tag/v$version lists coord-linux-amd64 and SHA256SUMS"; has "$next"
if [ ! -e "$STUB/data" ]; then ok; else bad "left the folders it made"; fi
# A gh that cannot download (signed out) leaves it to curl.
mkdir -p "$work/stub-both" && cp -P "$work/stub-curl/"* "$work/stub/gh" "$work/stub-both/"
fresh gh-signed-out Linux x86_64
release coord-linux-amd64
out=$(STUB_GH_FAIL='To get started with GitHub CLI, please run:  gh auth login' PATH="$work/stub-both" "$BASH" "$launcher" status 1 2>&1); rc=$?
rc_is 0; has '^ran coord-linux-amd64 .*args=status 1$'
if [ "$(calls)" = 1 ] && [ "$(wc -l <"$STUB/curl.log" | tr -d ' ')" = 2 ]; then ok; else bad "not gh once, then curl for both files"; fi

# Inside Codex's sandbox (CODEX_THREAD_ID, with CODEX_SANDBOX or
# CODEX_SANDBOX_NETWORK_DISABLED unless it has network), a directory it
# cannot write names Codex's launcher (or that it is missing) and the one
# line to type, and offers no way around it. With the thread id alone it
# cannot tell the sandbox from the folder, so it also keeps the folder's
# own remedy, a shared bin/ the owner's. Outside Codex, or where the
# directory can be written, a failure keeps its advice. With no rules yet
# (a first run) the line is setup, which makes the record; with rules,
# repair.
codex='Codex (ran|may have run) it in its sandbox'
while IFS='|' read -r row env bin fails want; do
  fresh "sandbox-$row" Linux x86_64
  release coord-linux-amd64
  mkdir -p "$BUNKER_DIR/bin" "$STUB/codex-home/rules" "$STUB/codex-home/bunker"
  case $want in Repair* | Launcher) : >"$STUB/codex-home/rules/bunker.rules" ;; esac
  [ "$want" != Launcher ] || : >"$STUB/codex-home/bunker/coord"
  [ "$bin" != shared ] || chmod 2770 "$BUNKER_DIR"
  [ "$bin" = writable ] || chmod 555 "$BUNKER_DIR/bin"
  # shellcheck disable=SC2086 # one NAME=value word
  out=$(env $env CODEX_HOME="$STUB/codex-home" STUB_GH_FAIL="$fails" "$launcher" status 1 2>&1); rc=$?
  chmod 755 "$BUNKER_DIR/bin"
  rc_is 2
  case $want in
    'Set up' | Repair*)
      has "$codex, and bunker's Codex launcher $STUB/codex-home/bunker/coord is missing:$"; has "codex/setup, run outside the sandbox"
      has "Type \"${want% maybe} Bunker memory\", then quit Codex and start it again"
      case $want in *maybe) has 'may have run'; has "that is not the sandbox: set BUNKER_DIR" ;; *) lacks 'BUNKER_DIR' ;; esac ;;
    Launcher) has "$codex. If the command was not $STUB/codex-home/bunker/coord$"; has 'Type "Repair Bunker memory"' ;;
    Shared) has 'may have run'; has "that is not the sandbox: the owner of .*/bin runs coord doctor --fix, which shares it with the group" ;;
    *) has "$want"; has "$next"; lacks 'Codex' ;;
  esac
done <<ROWS
seatbelt-read-only|CODEX_SANDBOX=seatbelt|read-only||Set up
no-network-read-only|CODEX_SANDBOX_NETWORK_DISABLED=1|read-only||Set up
rules-written|CODEX_SANDBOX=seatbelt|read-only||Repair
with-network-read-only|CODEX_THREAD_ID=t-1|read-only||Repair maybe
launcher-named|CODEX_SANDBOX=seatbelt|read-only||Launcher
shared-thread-only|CODEX_THREAD_ID=t-1|shared||Shared
no-network-writable|CODEX_SANDBOX_NETWORK_DISABLED=1|writable|error connecting to api.github.com|cannot download coord-linux-amd64 .*; check the network
outside-codex|BUNKER_TEST=1|read-only||cannot write in .*/bin; set BUNKER_DIR to a directory you can write
ROWS

# In a data directory shared with a group, a bin/ this account cannot write
# is its owner's to share, not a reason to keep another record.
fresh shared-bin-read-only Linux x86_64
release coord-linux-amd64
mkdir -p "$BUNKER_DIR/bin" && chmod 2770 "$BUNKER_DIR" && chmod 555 "$BUNKER_DIR/bin"
run status 1; chmod 755 "$BUNKER_DIR/bin"
rc_is 2; has "cannot write in .*/bin of a folder shared with a group: the owner of .*/bin runs coord doctor --fix, which shares it with the group"; lacks 'mktemp|BUNKER_DIR'

# Codex: setup writes the rules and the launcher once; the launcher runs the
# helper of whichever version Codex installed, so an update keeps the rules
# current. Codex keeps one folder per version under the plugin's folder.
install() { # version
  v=$CODEX_HOME/plugins/cache/bunker/bunker/$1
  mkdir -p "$v/codex" "$v/skills/bunker-memory/scripts" "$v/skills/bunker/scripts"
  cp "$here/../plugins/bunker/codex/"* "$v/codex/"
  for s in bunker-memory/scripts/coord bunker/scripts/lead-digest; do
    printf '#!/bin/sh\necho "%s %s $*"\n' "${s##*/}" "$1" >"$v/skills/$s" && chmod 755 "$v/skills/$s"
  done
}
fresh codex Linux x86_64
export CODEX_HOME="$STUB/codex-home"
c=$CODEX_HOME/plugins/cache/bunker/bunker
install 0.9.0
setup=$c/0.9.0/codex/setup
out=$("$setup" --check 2>&1); rc=$?
rc_is 2; has 'missing:'
out=$("$setup" 2>&1); rc=$?
rc_is 0
if grep -qF "\"$CODEX_HOME/bunker/coord\"," "$CODEX_HOME/rules/bunker.rules" && grep -qF "\"$CODEX_HOME/bunker/lead-digest\"," "$CODEX_HOME/rules/bunker.rules"; then ok; else bad "rules do not name the launcher: $(grep -F bunker/ "$CODEX_HOME/rules/bunker.rules")"; fi
lacks '@[A-Z_]+@'; out=$(cat "$CODEX_HOME/rules/bunker.rules" "$CODEX_HOME/bunker/coord"); lacks '@[A-Z_]+@|ps1|Windows'
out=$("$CODEX_HOME/bunker/coord" status 1 2>&1); rc=$?
rc_is 0; has '^coord 0.9.0 status 1$'
# An update: Codex puts the new version in and removes the old ones, kept
# here so the newest wins whatever their names' order.
install 0.10.0 && touch -t 202001010000 "$c/0.9.0" "$c/0.10.0"
install 0.11.0
out=$("$CODEX_HOME/bunker/coord" status 1 2>&1); rc=$?
rc_is 0; has '^coord 0.11.0 status 1$'
rm -rf "$c/0.9.0" "$c/0.10.0"
out=$("$CODEX_HOME/bunker/lead-digest" --brief 2>&1); rc=$?
rc_is 0; has '^lead-digest 0.11.0 --brief$'
out=$("$c/0.11.0/codex/setup" --check 2>&1); rc=$?
rc_is 0; has 'current; nothing written'
# A CODEX_HOME set in Windows' form is read in Git Bash's (cygpath).
printf '#!/bin/sh\necho "%s"\n' "$CODEX_HOME" >"$STUB/cygpath" && chmod 755 "$STUB/cygpath"
out=$(CODEX_HOME='C:\Users\h\.codex' PATH="$STUB:$PATH" "$c/0.11.0/codex/setup" --check 2>&1); rc=$?
rc_is 0; has 'current; nothing written'
# Rules an older bunker wrote are stale.
printf 'prefix_rule(pattern = [["/old/skills/bunker-memory/scripts/coord"]], decision = "allow")\n' >"$CODEX_HOME/rules/bunker.rules"
out=$("$c/0.11.0/codex/setup" --check 2>&1); rc=$?
rc_is 1; has 'stale: .*/rules/bunker.rules$'
for n in coord lead-digest; do
  mv "$CODEX_HOME/bunker/$n" "$STUB/$n"
  out=$("$c/0.11.0/codex/setup" --check 2>&1); rc=$?
  rc_is 2; has "missing: .*/rules/bunker.rules .*/bunker/$n\$"
  mv "$STUB/$n" "$CODEX_HOME/bunker/$n"
done
# A version that moved the script (an update) asks for a repair alone.
rm "$c/0.11.0/skills/bunker/scripts/lead-digest"
out=$("$CODEX_HOME/bunker/lead-digest" --brief 2>&1); rc=$?
rc_is 2; has 'older bunker: type "Repair Bunker memory"$'; lacks 'install'
rm -rf "$c/0.11.0"
out=$("$CODEX_HOME/bunker/coord" status 1 2>&1); rc=$?
rc_is 2; has 'bunker is not installed in .*Repair Bunker memory'
# A copy outside Codex's plugins, which the sandbox may write, is no root.
mkdir -p "$STUB/w/bunker/codex" && cp "$here/../plugins/bunker/codex/"* "$STUB/w/bunker/codex/"
rm -rf "$CODEX_HOME/rules"
out=$("$STUB/w/bunker/codex/setup" 2>&1); rc=$?
rc_is 2; has 'is not a plugin Codex installed'
if [ ! -e "$CODEX_HOME/rules" ]; then ok; else bad "wrote rules"; fi
# Codex matches no rule on a path a shell needs quoted, as a space does;
# off Windows, where it is untried, a letter outside ASCII is refused too,
# and a line break anywhere before anything is rendered.
for h in 'codex home' '山田/.codex' $'山田\n太郎/.codex'; do
  export CODEX_HOME="$STUB/$h" && install 0.11.0
  out=$("$CODEX_HOME/plugins/cache/bunker/bunker/0.11.0/codex/setup" 2>&1); rc=$?
  rc_is 2; has 'other than ASCII letters, digits and /\._-.*start Codex with CODEX_HOME set to a folder of those \(~/codex-home, say\), install bunker there and set it up again; nothing written$'; lacks 'sed:'
  if [ ! -e "$CODEX_HOME/rules" ] && [ ! -e "$CODEX_HOME/bunker" ]; then ok; else bad "wrote rules or launcher"; fi
done
# On Windows, where Codex runs each command in PowerShell, the rules name
# PowerShell launchers (C:/...), which run the launcher with Git Bash. The
# stub converts only as setup must ask, to UTF-8 (-m -C UTF8), and answers
# STUB_M when set, whatever the path, as Git Bash does from another locale
# or its own root; STUB_M_FAIL makes it fail.
export STUB_OS=MINGW64_NT-10.0 CODEX_HOME="$STUB/win-home" && install 0.11.0
cat >"$STUB/cygpath" <<'EOF'
#!/bin/sh
for a; do p=$a; done
case $1:$2:$3 in
  -m:-C:UTF8) [ -z "${STUB_M_FAIL:-}" ] || exit 1; if [ -n "${STUB_M:-}" ]; then printf '%s\n' "$STUB_M"; else printf 'C:%s\n' "$p"; fi ;;
  -m:*) echo 'not UTF-8' ;;
  -w:*) echo 'C:\Git\' ;;
esac
EOF
chmod 755 "$STUB/cygpath"
setup=$CODEX_HOME/plugins/cache/bunker/bunker/0.11.0/codex/setup
out=$(PATH="$STUB:$PATH" "$setup" >/dev/null && cat "$CODEX_HOME/rules/bunker.rules" "$CODEX_HOME/bunker/"*.ps1); rc=$?
rc_is 0; has "^ +\"C:$CODEX_HOME/bunker/(coord|lead-digest).ps1\",\$"; has '^# On Windows'; lacks '#win|@[A-Z_]+@'; has "^& 'C:\\\\Git\\\\bin\\\\bash.exe' "; has "^if \(-not \(Test-Path -LiteralPath 'C:\\\\Git\\\\bin\\\\bash.exe'\)\) \{ .*: Git Bash is not at C:\\\\Git\\\\bin\\\\bash.exe.*Repair Bunker memory.*exit 2 \}\$"
rm "$CODEX_HOME/bunker/lead-digest.ps1" && out=$(PATH="$STUB:$PATH" "$setup" --check 2>&1); rc=$?
rc_is 2; has 'missing: .*/bunker/lead-digest.ps1$'
# PowerShell takes letters outside ASCII in a plain word, so a rule names a
# home in Japanese byte for byte in UTF-8, as the converter gives it, also
# from a CP932 locale's bytes (山田, and 表 with its second byte \x5c), and
# keeps emoji, combining marks and full-width punctuation as they are.
while IFS='|' read -r h m; do
  export CODEX_HOME="$STUB/$h/.codex" && install 0.11.0
  out=$(PATH="$STUB:$PATH" STUB_M=$m "$CODEX_HOME/plugins/cache/bunker/bunker/0.11.0/codex/setup" >/dev/null && cat "$CODEX_HOME/rules/bunker.rules"); rc=$?
  rc_is 0
  for n in coord lead-digest; do
    if printf '%s\n' "$out" | grep -qxF "        \"$m/$n.ps1\","; then ok; else bad "no exact rule for $m/$n.ps1"; fi
  done
done <<EOF
山田太郎|C:/Users/山田太郎/.codex/bunker
$(printf '\216R\223c')|C:/Users/山田/.codex/bunker
$(printf '\225\134')|C:/Users/表/.codex/bunker
plain|D:/u/😀é（山田）ｶﾞ/.codex/bunker
EOF
# A space, the full-width one and the narrow no-break one too, a curly
# quote, a long dash, a backtick, a $ or a line break it reads as syntax; a
# conversion that adds one (Git in C:/Program Files) or fails is refused.
# shellcheck disable=SC1112,SC2016 # the curly quote and the literal $ are characters under test
for h in '山田 太郎' '山田　太郎' $'山田\xe2\x80\xaf太郎' '山田’s' '山田—太郎' '山田`太郎' '山田$x' $'山田\n太郎' 'conv-space' 'conv-fail'; do
  export CODEX_HOME="$STUB/$h/.codex" && install 0.11.0
  m='' f=''
  case $h in conv-space) m='C:/Program Files/Git/opt/山田/.codex/bunker' ;; conv-fail) f=1 ;; esac
  out=$(PATH="$STUB:$PATH" STUB_M=$m STUB_M_FAIL=$f "$CODEX_HOME/plugins/cache/bunker/bunker/0.11.0/codex/setup" 2>&1); rc=$?
  rc_is 2
  if [ "$h" = conv-fail ]; then has 'cygpath cannot convert .* nothing written$'; else has 'a space or a character PowerShell reads as syntax, so no rule can name it: start Codex with CODEX_HOME set to a folder without them \(C:/codex-home, say\), install bunker there and set it up again; nothing written$'; fi
  [ "$h" != conv-space ] || has '^codex/setup: C:/Program Files/Git/opt/'
  if [ ! -e "$CODEX_HOME/rules" ]; then ok; else bad "wrote rules for $h"; fi
done
unset CODEX_HOME

fresh other-platform SunOS x86_64
run status 1
rc_is 2; has 'no coord binary is built for SunOS'
fresh other-arch Linux riscv64
run status 1
rc_is 2; has 'no coord binary is built for riscv64'
if [ "$(calls)" = 0 ]; then ok; else bad "downloaded for an unknown platform"; fi

# Several hosts on one computer share bin/, each at its own version. Each
# run marks its version used; only a download removes an older binary, and
# only one whose mark is more than 14 days old (16 days goes, 13 stays). A
# binary with no mark (from a launcher before the marks) stays and gets a
# mark of now, so it goes 14 days later. No binary's time is touched: the
# fallback and the "new on this computer" line read those times.
fresh prune Linux x86_64
release coord-linux-amd64
b=$BUNKER_DIR/bin && mkdir -p "$b"
for v in 0.1.0 0.2.0 0.3.0; do printf '#!/bin/sh\necho old %s\n' "$v" >"$b/coord-$v-linux-amd64" && chmod 755 "$b/coord-$v-linux-amd64"; done
touch -t 202001010000 "$b/coord-0.1.0-linux-amd64" "$b/coord-0.2.0-linux-amd64" "$b/coord-0.3.0-linux-amd64"
ago() { # N days ago, as touch -t takes it (GNU or BSD date)
  local s=$(($(date +%s) - $1 * 86400))
  date -d "@$s" +%Y%m%d%H%M 2>/dev/null || date -r "$s" +%Y%m%d%H%M
}
touch -t "$(ago 16)" "$b/.used-0.1.0-linux-amd64" && touch -t "$(ago 13)" "$b/.used-0.2.0-linux-amd64"
# This version ran long ago and its binary is gone: the one it downloads now
# stays, whatever its old mark says.
touch -t 202001010000 "$b/.used-$version-linux-amd64"
before=$(ls -l --time-style=+%s "$b/coord-0.2.0-linux-amd64" "$b/coord-0.3.0-linux-amd64" 2>/dev/null || ls -lT "$b/coord-0.2.0-linux-amd64" "$b/coord-0.3.0-linux-amd64")
run status
rc_is 0; has "^ran coord-linux-amd64 "
if [ ! -e "$b/coord-0.1.0-linux-amd64" ] && [ ! -e "$b/.used-0.1.0-linux-amd64" ]; then ok; else bad "the binary unused for 14 days, or its mark, is still there"; fi
if [ -x "$b/coord-0.2.0-linux-amd64" ] && [ -x "$b/coord-0.3.0-linux-amd64" ]; then ok; else bad "a binary used lately, or one with no mark, was removed"; fi
after=$(ls -l --time-style=+%s "$b/coord-0.2.0-linux-amd64" "$b/coord-0.3.0-linux-amd64" 2>/dev/null || ls -lT "$b/coord-0.2.0-linux-amd64" "$b/coord-0.3.0-linux-amd64")
if [ "$before" = "$after" ]; then ok; else bad "a kept binary's time changed: $before / $after"; fi
if [ -f "$b/.used-$version-linux-amd64" ]; then ok; else bad "this version's run left no mark"; fi
if [ -n "$(find "$b/.used-0.3.0-linux-amd64" -newer "$b/.used-0.2.0-linux-amd64" 2>/dev/null)" ]; then ok; else bad "the binary with no mark got no mark of now"; fi
# Without a download nothing is removed, however old a mark is.
printf '#!/bin/sh\n' >"$b/coord-0.0.9-linux-amd64" && chmod 755 "$b/coord-0.0.9-linux-amd64" && touch -t 202001010000 "$b/.used-0.0.9-linux-amd64"
run status
rc_is 0; if [ -x "$b/coord-0.0.9-linux-amd64" ]; then ok; else bad "a run without a download removed a binary"; fi

# The plugin's own sums (coord.sha256 beside the launcher, first line
# "# coord VERSION") must agree with the release's: a release whose binary
# and SHA256SUMS were both replaced is refused. A file for another version
# is not read.
plug=$work/plug/skills/bunker-memory/scripts && mkdir -p "$plug" && cp "$launcher" "$plug/coord"
for row in "match|ok" "differ|refused" "other-version|ok"; do
  fresh "plugin-sums-${row%%|*}" Linux x86_64
  release coord-linux-amd64
  real=$(sha256sum <"$STUB/release/coord-linux-amd64" | cut -d' ' -f1)
  case ${row%%|*} in
    match) printf '# coord %s\n%s  coord-linux-amd64\n' "$version" "$real" >"$plug/coord.sha256" ;;
    differ) printf '# coord %s\n%s  coord-linux-amd64\n' "$version" "$(printf '%064d' 0)" >"$plug/coord.sha256" ;;
    other-version) printf '# coord 0.0.1\n%s  coord-linux-amd64\n' "$(printf '%064d' 0)" >"$plug/coord.sha256" ;;
  esac
  out=$("$plug/coord" status 2>&1); rc=$?
  if [ "${row#*|}" = ok ]; then
    rc_is 0; has '^ran coord-linux-amd64 '
  else
    rc_is 2; has "the plugin's coord.sha256 gives 0{64}"
    if [ ! -e "$BUNKER_DIR/bin/coord-$version-linux-amd64" ]; then ok; else bad "a refused binary was installed"; fi
  fi
done

printf 'launcher: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" = 0 ]
