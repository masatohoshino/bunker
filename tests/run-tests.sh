#!/usr/bin/env bash
# Offline tests for the coord helper. A stub gh (tests/stub/gh) serves a fresh copy of
# tests/fixtures for every test; no network access and no real gh are used. A
# stub sleep (tests/stub/sleep) records coord's read-back delays without waiting.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
coord="$here/../plugins/bunker/skills/bunker-memory/scripts/coord"
export PATH="$here/stub:$PATH"
unset CLAUDECODE CLAUDE_CONFIG_DIR COORD_INLINE_ONLY COORD_REPO COORD_ACTOR STUB_POST_FAIL STUB_COMMENTS_LAG STUB_COMMENT_MANGLE STUB_RACE STUB_HIDE STUB_HIDE_READS STUB_LIST_FAIL STUB_PATCH_FAIL STUB_PATCH_MANGLE STUB_PATCH_DROP STUB_LABEL_FAIL STUB_LABEL_IGNORE STUB_PUBLIC STUB_USER STUB_USER_FAIL STUB_TOKEN STUB_NO_TOKEN STUB_CREATE_FAIL STUB_SUB_FAIL STUB_OLD_NAME STUB_REPO_JSON STUB_EMPTY STUB_PUT_FAIL STUB_PUT_MANGLE STUB_LABEL_MANGLE STUB_PUT_LIMIT STUB_PUT_DROP STUB_UPLOAD_MANGLE STUB_UPLOAD_FAIL STUB_UPLOAD_RACE STUB_RELEASE_RACE STUB_BRANCHES STUB_NET_FAIL STUB_OFFLINE STUB_BAD_JSON STUB_PAGE_SIZE STUB_FAIL_PAGE STUB_DURING_POST STUB_DURING_WAIT STUB_SLEEP_REAL STUB_BOARD_FAIL STUB_BOARD_COMMIT_FAIL STUB_PAGE_NO_FILES STUB_BOARD_RACE STUB_CLAIM_DELETE_FAIL BUNKER_DB BUNKER_SYNC_REUSE COORD_ALLOW_PUBLIC CODEX_SANDBOX CODEX_SANDBOX_NETWORK_DISABLED CLAUDE_CODE_SESSION_ID CODEX_THREAD_ID OPENCLAW_SHELL
work=$(mktemp -d)
# The --shared-group tests need a folder every account can search through; a
# temporary directory may sit in one only its owner can (macOS's does).
open=$(mktemp -d /tmp/coord-open.XXXXXX) && chmod 711 "$open"
trap 'rm -rf "$work" "$open"' EXIT
# Claude Code's configuration is a scratch folder: nothing reads the real one.
export CLAUDE_CONFIG_DIR="$work/claude-config"
# So is Codex's home.
export CODEX_HOME="$work/codex-home"
# coord names folders with links resolved (macOS's /tmp is one), and macOS
# gives a new folder its parent's group: the folders made here are the
# account's own group, as on Linux.
open=$(cd "$open" && pwd -P) && chgrp "$(id -gn)" "$open"
# coord prints a time for a reader in this computer's zone: one zone here,
# so the times the fixtures hold print as written.
export TZ=UTC
# The launcher runs the coord built from this checkout (GO names the go command).
export BUNKER_DIR="$work/bunker"
"$here/../tools/build-coord" --install || { echo 'cannot build coord' >&2; exit 1; }
pass=0 fail=0 name='' out='' rc=0

fresh() {
  name=$1
  export STUB_DIR="$work/$name"
  mkdir -p "$STUB_DIR"
  cp "$here/fixtures/"* "$STUB_DIR/"
  # Each test has its own cache, synced on every read.
  export BUNKER_DB="$STUB_DIR/cache.db" BUNKER_SYNC_REUSE=0
}
run() { out=$("$coord" "$@" 2>&1); rc=$?; }
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n--- output (rc=%s)\n%s\n---\n' "$name" "$1" "$rc" "$out"; }
has() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then ok; else bad "expected /$1/"; fi; }
lacks() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then bad "unexpected /$1/"; else ok; fi; }
rc_is() { if [ "$rc" = "$1" ]; then ok; else bad "expected exit $1"; fi; }
body() { printf '%s' "$2" >"$work/$1"; printf '%s\n' "$work/$1"; }
posts() { if [ -f "$STUB_DIR/calls.log" ]; then grep -c '^api --method POST [^ ]*/comments ' "$STUB_DIR/calls.log" || true; else echo 0; fi; }
writes() { if [ -f "$STUB_DIR/calls.log" ]; then grep -c -- '--method' "$STUB_DIR/calls.log" || true; else echo 0; fi; }

# Codex homes with bunker installed in Codex: rules and coord entry point,
# rules only, neither; and one without bunker.
cx=$work/cx
mkdir -p "$cx"/ok/plugins/cache/bunker/bunker "$cx"/rules/plugins/cache/bunker/bunker "$cx"/none/plugins/cache/bunker/bunker "$cx"/ok/rules "$cx"/rules/rules "$cx"/ok/bunker "$cx"/bare
: >"$cx/ok/rules/bunker.rules"; : >"$cx/rules/rules/bunker.rules"; : >"$cx/ok/bunker/coord"

REQ_OK='Worker: codex
Launch-from: target checkout
Work-target: example/service main
Authorized: read-only inspection
Result-format: coord v1 result

Do the thing.
'

fresh legacy-status
run status 101 --repo example/coord-demo
rc_is 0
has '^r01 +open +- +->codex '          # the inline result marker in the request is not a result
has '^r02 +result +BLOCKED '            # the fenced template marker is ignored
has '^r03 +result +PARTIAL .*note,request,result \(legacy\)'
has '^r04 +result\*2 +COMPLETE +claude-code '
has '^r05 +open +- +->claude-code '
has '^r06 +result +SUPERSEDED +human '
has '^r07 +orphan +BLOCKED '
has '^unmarked comments: 1002$'
has '^notes without a Run: 1017$'

fresh legacy-json
run status 101 --json --repo example/coord-demo
rc_is 0
if printf '%s' "$out" | jq -e '
  (.runs | length) == 7
  and (.runs[] | select(.run == "r04") | .result_id == 1011 and .results == 2)
  and (.runs[] | select(.run == "r02") | .status_raw == "SLICE_1_BLOCKED" and .request_id == 1003)
  and (.runs[] | select(.run == "r03") | .notes == 2)' >/dev/null; then ok; else bad "json shape"; fi

fresh v1-status
run status 102 --repo example/coord-demo
has '^r01 +result +COMPLETE +codex +[0-9.]+b?k?/[0-9.]+b?k? +2002 +request,result$'
has '^r02 +open +- +->claude-code .*note,request$'
has '^notes without a Run: 2005$'        # run is optional for a note
has '^requests or results without a Run id: 2006$' # and required for a result

fresh repo-required
STUB_USER_FAIL=1 run status 104
rc_is 2; has 'no repository: pass --repo OWNER/NAME, set COORD_REPO, or sign gh in'
COORD_REPO=example/coord-demo run status 104
rc_is 0; has '^no Runs$'
COORD_REPO=other/repo run status 101
rc_is 2; has '^coord: other/repo does not exist or cannot be read'
# gh expands {owner}/{repo} from the current checkout, which may be public.
calls=$(wc -l <"$STUB_DIR/calls.log")
for bad_repo in '{owner}/{repo}' 'example/..' './coord-demo' 'example/coord-demo/x' 'example' 'ex ample/coord-demo'; do
  BUNKER_DB='' CODEX_THREAD_ID=t-1 run doctor --repo "$bad_repo"
  rc_is 2; has 'is not a repository name'
done
if [ "$(wc -l <"$STUB_DIR/calls.log")" = "$calls" ] && [ -z "$(find "$BUNKER_DIR" -name 'github-*' -type d)" ]; then ok; else bad "an invalid repository reached gh or made a folder"; fi
run status 0102 --repo example/coord-demo
rc_is 2; has "expected an Issue number, got '0102'"

# With neither --repo nor COORD_REPO, the repository is <login>/bunker-memory.
fresh repo-default
echo shared-account/bunker-memory >"$STUB_DIR/repo"
run status 101
rc_is 0; has '^r01 '
f=$(body n.md 'Default note.
')
COORD_ACTOR=codex run note 104 --body-file "$f"
rc_is 0
if grep -q '^api --method POST repos/shared-account/bunker-memory/issues/104/comments ' "$STUB_DIR/calls.log"; then ok; else bad "the note did not go to the default repository"; fi
# A command closes the cache as it ends: no WAL is left for the next one to
# read again.
if [ -s "$BUNKER_DB" ] && [ ! -e "$BUNKER_DB-wal" ]; then ok; else bad "the note left the cache's WAL"; fi
# A default-named repository without the mission label may be someone else's:
# reads go on, writes stop. A name passed explicitly needs no label.
fresh repo-default-unlabeled
echo shared-account/bunker-memory >"$STUB_DIR/repo"
jq 'map(select(.name != "🎯 mission"))' "$STUB_DIR/labels.json" >"$STUB_DIR/labels.new" && mv "$STUB_DIR/labels.new" "$STUB_DIR/labels.json"
run status 101
rc_is 0
COORD_ACTOR=codex run note 104 --body-file "$f"
rc_is 2; has 'shared-account/bunker-memory exists but has no 🎯 mission label; .* otherwise set COORD_REPO; nothing written'
t=$(body t.md 'Task body.
')
run issue-new --title T --body-file "$t"
rc_is 2; has 'no 🎯 mission label'
if [ "$(writes)" = 0 ]; then ok; else bad "an unlabeled default repository was written to"; fi
COORD_ACTOR=codex run note 104 --body-file "$f" --repo shared-account/bunker-memory
rc_is 0
# The default is missing: nothing is written.
fresh repo-default-missing
f=$(body n.md 'Note.
')
COORD_ACTOR=codex run note 104 --body-file "$f"
rc_is 2; has '^coord: no Bunker memory on this machine, and shared-account/bunker-memory \(the default\) does not exist or cannot be read: coord init --local makes one here, or set COORD_REPO; nothing written$'
if [ "$(writes)" = 0 ]; then ok; else bad "a missing default was written to"; fi

# A new person: no record here, and gh missing or signed out. doctor says
# there is no Bunker memory and names init --local; help, version and
# context-check run without gh.
fresh no-record
export BUNKER_DB="$STUB_DIR/none.db"
nogh="$work/nogh"
mkdir -p "$nogh"
ln -sf "$(command -v bash)" "$nogh/bash"
ln -sf "$(command -v uname)" "$nogh/uname"
PATH=$nogh run doctor
rc_is 3
if [ "$out" = '# coord doctor (no record)
ask  no Bunker memory: none on this machine, and gh is not installed to read one on GitHub; coord init --local makes one here
# 1 for the human' ]; then ok; else bad "doctor without gh or a record"; fi
STUB_NO_TOKEN=1 STUB_USER_FAIL=1 run doctor
rc_is 3; has '^ask  no Bunker memory: none on this machine, and gh is not signed in to read one on GitHub; coord init --local makes one here$'
CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/none PATH=$nogh run doctor
rc_is 3; has "^ask  Codex: missing $cx/none/rules/bunker.rules and $cx/none/bunker/coord: run bunker's codex/setup outside the sandbox"; has '^# 2 for the human$'
PATH=$nogh run version
rc_is 0; has '^coord '
PATH=$nogh run --help
rc_is 0; has '^usage: coord <command>'
PATH=$nogh run itmes
rc_is 2; if [ "$out" = 'coord: unknown command itmes; coord help lists the commands' ]; then ok; else bad "a mistyped command is not named in one line"; fi
mkdir -p "$STUB_DIR/ctx"
printf '# Index\n' >"$STUB_DIR/ctx/BUNKER.md"
PATH=$nogh run context-check "$STUB_DIR/ctx"
rc_is 0
PATH=$nogh run find dates
rc_is 2; has 'no Bunker memory on this machine, and gh, .* is not installed .*; to make one here, run coord init --local'
# A record named by --repo or COORD_REPO is not a new person's: doctor checks it.
STUB_NO_TOKEN=1 COORD_REPO=example/coord-demo run doctor
lacks 'no Bunker memory'
PATH=$nogh COORD_REPO=example/coord-demo run find dates
rc_is 2; has '^coord: gh is required for a record on GitHub \(https://cli.github.com\); to keep the record on this machine instead, run coord init --local$'
# Nor is a machine whose data directory holds a GitHub record's cache: gh
# signed out or missing there is said so, and no local record is offered,
# since one made then would be chosen from then on and split the record.
d="$work/github-user"
mkdir -p "$d/bin"
cp "$BUNKER_DIR"/bin/* "$d/bin/"
: >"$d/github-someone-bunker-memory.db"
BUNKER_DIR=$d STUB_NO_TOKEN=1 STUB_USER_FAIL=1 run doctor
rc_is 2; has '^coord: gh is not signed in, and this machine keeps Bunker memory on GitHub .*: sign gh in \(gh auth login\); nothing written$'; lacks 'init --local'
BUNKER_DIR=$d PATH=$nogh run doctor
rc_is 2; has '^coord: gh is required for a record on GitHub .*, and this machine keeps Bunker memory there'; lacks 'init --local'
# Through the find tool, such a machine keeps coord's own message: it has a
# record, so the tool does not send the agent to set one up.
out=$(printf '%s\n' '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"find","arguments":{"query":"zzzq"}}}' | BUNKER_DB='' BUNKER_DIR=$d STUB_NO_TOKEN=1 STUB_USER_FAIL=1 "$coord" mcp)
t=$(printf '%s' "$out" | jq -r '.result.content[0].text')
if printf '%s\n' "$t" | grep -q '^coord: gh is not signed in, and this machine keeps Bunker memory on GitHub ' && ! printf '%s' "$t" | grep -q 'bunker-maintenance'; then ok; else bad "mcp find with a record on GitHub and gh signed out: $t"; fi
export BUNKER_DB="$STUB_DIR/local-new.db"
PATH=$nogh run init --local
rc_is 0
PATH=$nogh run doctor
has '^# coord doctor \(local record '
lacks 'Codex: '
# coord mcp, the plugin's MCP server for Codex: its instructions' first
# line, the one Codex shows, fits 250 characters and says when to look and
# to try other words; its tool find answers as coord find does, marked
# read-only so Codex runs it without asking.
mcp_in='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":3,"method":"tools/list"}
{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"find","arguments":{"query":"zzzq"}}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"find","arguments":{"query":"--all"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"find","arguments":{"query":5}}}
not json'
# Codex starts it with COORD_NO_DOWNLOAD (mcp.json), so it never waits on a
# download; an option-shaped query, a query of the wrong type and a
# malformed message get errors, and so does a message over 1 MiB before the
# server stops.
out=$(printf '%s\n' "$mcp_in" | COORD_NO_DOWNLOAD=1 PATH=$nogh "$coord" mcp)
l=$(printf '%s\n' "$out" | jq -r 'select(.id == 1) | .result.instructions' | head -1)
if [ "${#l}" -le 250 ] && printf '%s' "$l" | grep -q 'Before you plan or change anything' && printf '%s' "$l" | grep -q 'try other words'; then ok; else bad "mcp: instructions line '$l'"; fi
if [ "$(printf '%s\n' "$out" | jq -r 'select(.id == 2) | .result.content[0].text')" = 'nothing matches' ]; then ok; else bad "mcp: find does not answer as coord find"; fi
mcp_tool=$(jq -r '.mcpServers | keys[0]' "$here/../plugins/bunker/mcp.json")__$(printf '%s\n' "$out" | jq -r 'select(.id == 3) | .result.tools[0].name')
if [ "$(printf '%s\n' "$out" | jq -c 'select(.id == 3) | .result.tools[0].annotations.readOnlyHint')" = true ]; then ok; else bad "mcp: find is not marked read-only, so Codex asks before each call"; fi
if [ "$(printf '%s\n' "$out" | jq -r 'select(.id == 4) | .error.code')" = -32602 ]; then ok; else bad "mcp: an option-shaped query reached coord find"; fi
if [ "$(printf '%s\n' "$out" | jq -r 'select(.id == 5) | .error.code')" = -32602 ]; then ok; else bad "mcp: a query of the wrong type got no params error"; fi
if [ "$(printf '%s\n' "$out" | jq -c 'select(.id == null) | .error.code')" = -32700 ]; then ok; else bad "mcp: a malformed message got no error"; fi
out=$({ printf '{"jsonrpc":"2.0","id":6,"method":"ping","params":{"x":"'; head -c 1100000 /dev/zero | tr '\0' a; printf '"}}\n'; } | COORD_NO_DOWNLOAD=1 PATH=$nogh "$coord" mcp)
if [ "$(printf '%s\n' "$out" | jq -r '.error.message')" = 'a message over 1 MiB; the server stops' ]; then ok; else bad "mcp: an oversized message got no error: $out"; fi
out=$(printf '%s\n' "$mcp_in" | BUNKER_DB="$STUB_DIR/missing-mcp.db" PATH=$nogh "$coord" mcp)
if [ "$(printf '%s\n' "$out" | jq -c 'select(.id == 1) | .result | has("instructions")')" = false ]; then ok; else bad "mcp: a line with no record here"; fi
# With no record here, find's failure sends the agent to the setup skill and
# leaves signing in to the human: an agent reading coord's own message (sign
# gh in, or init --local) started a sign-in or made a record without setup.
t=$(printf '%s\n' "$out" | jq -r 'select(.id == 2) | .result.content[0].text')
if [ "$(printf '%s\n' "$out" | jq -r 'select(.id == 2) | .result.isError')" = true ] && printf '%s' "$t" | grep -q 'load the bunker-maintenance skill' && printf '%s' "$t" | grep -q "Signing in to GitHub is the human's step" && ! printf '%s' "$t" | grep -q -e 'gh auth login' -e 'init --local'; then ok; else bad "mcp: find with no record here: $t"; fi
# Run through OpenClaw's exec tool (OPENCLAW_SHELL=exec, which starts in the
# agent's workspace) where a record is here, doctor says whether the
# workspace's AGENTS.md holds the line coord guide openclaw-setup ends with,
# as an info row that leaves adding it to the human's request (an agent that
# offered it unasked once added it after a no). The line names the MCP
# server's search tool as OpenClaw shows it, <server>__<tool>, before
# OpenClaw's own memory_search, and the bunker-memory skill. Words on
# bunker in the file are not that line. Outside OpenClaw, no such row.
ocw="$work/openclaw-workspace"
mkdir -p "$ocw"
# shellcheck disable=SC2016 # the backticks are Markdown, not a substitution
printf '# AGENTS\n\nBunker memory: try `bunker__find`, or load the bunker-memory skill.\n' >"$ocw/AGENTS.md"
out=$(cd "$ocw" && OPENCLAW_SHELL=exec PATH=$nogh "$coord" doctor 2>&1); rc=$?
has '^info OpenClaw: AGENTS.md here has no line .*only when the human asks .*coord guide openclaw-setup'; lacks 'at the end of setup'
out=$(cd "$ocw" && PATH=$nogh "$coord" doctor 2>&1); rc=$?
lacks 'OpenClaw'
run guide openclaw-setup
ocl=$(printf '%s\n' "$out" | awk '/^```text$/ { f = 1; next } /^```$/ { f = 0 } f')
if [ "$(printf '%s\n' "$ocl" | grep -c .)" = 1 ] && printf '%s' "$ocl" | grep -q "\`$mcp_tool\`.*\`memory_search\`.*load the bunker-memory skill"; then ok; else bad "guide openclaw-setup ends with no one line to $mcp_tool, ahead of memory_search, and the bunker-memory skill: $ocl"; fi
printf '# AGENTS\n\n%s\n' "$ocl" >"$ocw/AGENTS.md"
out=$(cd "$ocw" && OPENCLAW_SHELL=exec PATH=$nogh "$coord" doctor 2>&1); rc=$?
has '^ok   OpenClaw: AGENTS.md here sends the agent to Bunker memory$'
# Where bunker is in Codex, doctor renders Codex's prompt (tests/stub/codex)
# and says whether the MCP server's whole line is in it, or the server is
# listed without its description (a Codex setting hides them); with no
# codex on PATH (the desktop app alone) it says it did not check.
mkdir -p "$work/cxhome/plugins/cache/bunker/bunker"
CODEX_HOME=$work/cxhome PATH=$nogh run doctor
has '^info Codex: not checked whether its sessions get'
CXOUT="x $l x" CODEX_HOME=$work/cxhome PATH=$nogh:$here/stub run doctor
has '^ok   Codex: the Codex CLI on this computer renders Bunker memory'
CXOUT="- mcp__bunker: ${l%?}" CODEX_HOME=$work/cxhome PATH=$nogh:$here/stub run doctor
has '^info Codex: the Codex CLI on this computer starts bunker.s MCP server but renders no description'
CXOUT="${l%?}" CODEX_HOME=$work/cxhome PATH=$nogh:$here/stub run doctor
has '^ask  Codex: the Codex CLI on this computer renders no Bunker memory line'
# Later doctor runs with bunker in Codex get a prompt holding the line.
export CXOUT="$l"
unset BUNKER_DB

# A renamed repository's old name: GitHub answers a write with a 307 that gh
# may follow or may not, so a write stops and names the new name and where the old
# one came from; a read goes on with a warning.
fresh repo-redirect
export STUB_OLD_NAME=example/old-demo
f=$(body n.md 'Note.
')
COORD_ACTOR=codex run note 104 --body-file "$f" --repo example/old-demo
rc_is 2; has '^coord: example/old-demo \(from --repo\) was renamed or moved to example/coord-demo; pass --repo example/coord-demo; nothing written$'
COORD_REPO=example/old-demo run state 104 needs-decision --key 'Decide'
rc_is 2; has '^coord: example/old-demo \(from COORD_REPO\) was renamed or moved to example/coord-demo; set COORD_REPO=example/coord-demo; nothing written$'
t=$(body t.md 'Task body.
')
run issue-new --title T --body-file "$t" --repo example/old-demo
rc_is 2; has 'was renamed or moved to example/coord-demo'
export STUB_OLD_NAME=shared-account/bunker-memory
COORD_ACTOR=codex run note 104 --body-file "$f"
rc_is 2; has '^coord: shared-account/bunker-memory \(from default\) was renamed or moved to example/coord-demo; set COORD_REPO=example/coord-demo; nothing written$'
if [ "$(writes)" = 0 ]; then ok; else bad "a write went through an old name"; fi
export STUB_OLD_NAME=example/old-demo
run status 101 --repo example/old-demo
rc_is 0; has 'warning: example/old-demo \(from --repo\) was renamed or moved to example/coord-demo'; has '^r01 '
# GitHub names are case-insensitive: a name differing only in case is no rename.
export STUB_OLD_NAME=Example/Coord-Demo
COORD_ACTOR=codex run note 104 --body-file "$f" --repo Example/Coord-Demo
rc_is 0; lacks 'renamed'
unset STUB_OLD_NAME

fresh next-id
run next-id 101 --repo example/coord-demo; has '^r08$'
run next-id 102 --repo example/coord-demo; has '^r03$'
run next-id 104 --repo example/coord-demo; has '^r01$'

fresh request-post
f=$(body req.md "$REQ_OK")
run request 102 --body-file "$f" --repo example/coord-demo
rc_is 0
has '^posted request r03 on #102: comment 3002$'
run show 3002 --repo example/coord-demo
has '^<!-- coord:v1 kind=request run=r03 -->$'
has '^Worker: codex$'
run status 102 --repo example/coord-demo
has '^r03 +open +- +->codex '

fresh request-refusals
f=$(body missing.md 'Worker: codex

Body only.
')
run request 102 --body-file "$f" --repo example/coord-demo
rc_is 2; has "missing 'Launch-from:'"
f=$(body trap.md "${REQ_OK}Post a <!-- run-result:r03 --> comment when done.
")
run request 102 --body-file "$f" --repo example/coord-demo
rc_is 2; has 'literal Run marker'
f=$(body req.md "$REQ_OK")
run request 102 --body-file "$f" --run r2 --repo example/coord-demo
rc_is 2; has 'r02 already has a request'
if [ "$(posts)" = 0 ]; then ok; else bad "a refused request posted"; fi

withdraw() { # issue run comment-id: post a Withdraws note the way a losing writer does
  jq -n --arg r "$2" --arg id "$3" '{body: "<!-- coord:v1 kind=note run=\($r) -->\nWithdraws: \($id)\n\nDuplicate request.\n"}' |
    gh api --method POST "repos/example/coord-demo/issues/$1/comments" --input - >/dev/null
}

# Two writers took r03 at once and the other one posted first: ours lost.
fresh request-race-lost
f=$(body req.md "$REQ_OK")
STUB_RACE=before run request 102 --body-file "$f" --repo example/coord-demo
rc_is 3
has 'Run id collision on #102 r03: request 3002 was posted first'
has 'withdrew our request 3003 with note 3004'
has 'request again'
if [ "$(posts)" = 2 ]; then ok; else bad "expected the request and one withdraw note"; fi
run show 3004 --repo example/coord-demo
has '^<!-- coord:v1 kind=note run=r03 -->$'
has '^Withdraws: 3003$'
run status 102 --repo example/coord-demo
rc_is 0
has '^r03 +open +- +->codex .*note,request$'
lacks 'collision'
has '^withdrawn requests: 3003$'
run status 102 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.runs[] | select(.run == "r03") | .state == "open" and .request_id == 3002)
  and .withdrawn == [3003]' >/dev/null; then ok; else bad "status json after a withdraw"; fi
run next-id 102 --repo example/coord-demo
has '^r04$'
run digest --since 2026-01-01 --repo example/coord-demo
has '^AWAIT +#102 r03 +worker=codex +req=3002 '
lacks 'COLLISION|req=3003'

# Same race, but ours was first: ours holds r03 and the other writer withdraws.
fresh request-race-won
STUB_RACE=after run request 102 --body-file "$f" --repo example/coord-demo
rc_is 0
has '^posted request r03 on #102: comment 3002$'
has 'warning: Run id collision on #102 r03: ours \(3002\) was posted first and holds it; the writer of 3003 withdraws theirs'
if [ "$(posts)" = 1 ]; then ok; else bad "the winning writer posted a withdraw note"; fi
run status 102 --repo example/coord-demo
has '^r03 +collision '
withdraw 102 r03 3002 # the canonical request cannot be withdrawn
run status 102 --repo example/coord-demo
has '^r03 +collision '
withdraw 102 r03 3003
run status 102 --repo example/coord-demo
has '^r03 +open +- +->codex '
has '^withdrawn requests: 3003$'
run digest --since 2026-01-01 --repo example/coord-demo
has '^AWAIT +#102 r03 +worker=codex +req=3002 '
lacks 'COLLISION'

note() { # issue body: post a comment the way another participant would
  jq -n --arg b "$2" '{body: $b}' | gh api --method POST "repos/example/coord-demo/issues/$1/comments" --input - >/dev/null
}

# Withdraws: counts anywhere in the note's header block (up to the first blank
# line). After the blank line it is body text: no effect, and status says so.
fresh withdraw-header-block
STUB_RACE=after run request 102 --body-file "$f" --repo example/coord-demo
note 102 $'<!-- coord:v1 kind=note run=r03 -->\n\nWithdraws: 3003\n'
run status 102 --repo example/coord-demo
has '^r03 +collision '
has '^Withdraws lines outside a note header \(no effect\): 3004$'
note 102 $'<!-- coord:v1 kind=note run=r03 -->\nReason: Run id collision\nWithdraws: 3003\n\nThe body may quote the\nWithdraws: 3003\nline it carries.\n'
run status 102 --repo example/coord-demo
has '^r03 +open +- +->codex '
has '^withdrawn requests: 3003$'
has '^Withdraws lines outside a note header \(no effect\): 3004$' # 3005 withdrew in its header

# Only the §9 marker forms are v1: a known kind, an optional run= before -->,
# and --> on the same line. Anything else in the coord: namespace is invalid.
fresh v1-strict
for b in $'<!-- coord:v1 kind=results run=r01 -->\nStatus: COMPLETE\n' $'<!-- coord:v1 kind=request run=r01\nWorker: codex -->\n' \
  $'<!-- coord:v1 kind=result --> run=r01\n' $'<!-- coord:v1 kind=request run=r01 extra=1 -->\n' \
  $'<!-- coord:v2 kind=request run=r01 -->\n' $'<!-- COORD:V1 KIND=RESULT RUN=R01 -->\n' \
  $'<!--  coord:v1   kind=request  run=r2 -->\nWorker: codex\n'; do
  note 104 "$b"
done
run status 104 --repo example/coord-demo
lacks '^r01 '
has '^r02 +open +- +->codex '
has '^comments with an invalid v1 marker: 3002 3003 3004 3005 3006 3007$'
run next-id 104 --repo example/coord-demo
has '^r03$'

# A Withdraws note counts only when it comes after the duplicate it names.
fresh withdraw-before-duplicate
jq '. + [{id: 2601, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", created_at: "2026-01-24T10:00:00Z",
           body: "<!-- coord:v1 kind=note run=r02 -->\nWithdraws: 2602\n\nPremature.\n"},
         {id: 2602, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", created_at: "2026-01-24T11:00:00Z",
           body: "<!-- coord:v1 kind=request run=r02 -->\nWorker: codex\n\nDuplicate.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.json" && mv "$STUB_DIR/c.json" "$STUB_DIR/comments.json"
run status 102 --repo example/coord-demo
has '^r02 +collision '
lacks 'withdrawn requests'

# Read-after-write lag: the listing does not show our own request yet, but it
# does show the rival's lower one. Ours still lost and must be withdrawn.
fresh request-lag-lower-rival
STUB_RACE=before STUB_HIDE=3003 run request 102 --body-file "$f" --repo example/coord-demo
rc_is 3
has 'request 3002 was posted first'
has 'withdrew our request 3003 with note 3004'

# The third lag shape: the listing shows ours at once, but not yet the rival's
# lower request. Without a delayed settle re-read both writers would exit 0.
fresh request-lag-settle
STUB_RACE=before STUB_HIDE=3002 STUB_HIDE_READS=1 run request 102 --body-file "$f" --repo example/coord-demo
rc_is 3
has 'request 3002 was posted first'
has 'withdrew our request 3003 with note 3004'
if [ "$(grep -c '^sleep ' "$STUB_DIR/calls.log")" = 1 ]; then ok; else bad "expected one settle delay"; fi

# The request posted, but the collision read-back failed: say it was posted.
fresh request-check-failed
f=$(body req.md "$REQ_OK")
STUB_LIST_FAIL=1 run request 102 --body-file "$f" --repo example/coord-demo
rc_is 4
has 'posted request r03 on #102 as comment 3002, but the collision check could not run; check coord status 102'
if [ "$(posts)" = 1 ]; then ok; else bad "expected exactly one post"; fi

# Lag with no lower request visible: ours cannot be confirmed either way, so the
# helper re-reads, then succeeds with a warning that points at coord status.
fresh request-lag-unconfirmed
STUB_RACE=after STUB_HIDE=3002 run request 102 --body-file "$f" --repo example/coord-demo
rc_is 0
has '^posted request r03 on #102: comment 3002$'
has 'warning: request 3002 is not listed on #102 yet.*coord status 102'
if [ "$(awk '/^api --method POST/ { p = 1; next } p' "$STUB_DIR/calls.log" | grep -c 'issues/102/comments')" = 3 ]; then
  ok; else bad "expected the read-back and two re-reads"; fi
# The delays between reads go through the sleep stub, so the suite pays none.
if [ "$(grep -c '^sleep ' "$STUB_DIR/calls.log")" = 2 ]; then ok; else bad "expected two stubbed sleeps"; fi

fresh result-post-instance
f=$(body res.md '1. Done.
')
run result 102 r02 --body-file "$f" --status COMPLETE --actor claude-code@laptop --repo example/coord-demo
rc_is 0
run status 102 --repo example/coord-demo
has '^r02 +result +COMPLETE +claude-code@laptop '

fresh result-post
f=$(body res.md '1. Fixed the drifted setting.
')
run result 102 r02 --body-file "$f" --status COMPLETE --actor claude-code --next 'close the Task' --repo example/coord-demo
rc_is 0
has '^posted result r02 COMPLETE on #102: comment 3002$'
run show 3002 --repo example/coord-demo
has '^<!-- coord:v1 kind=result run=r02 -->$'
has '^Actor: claude-code$'; has '^Status: COMPLETE$'; has '^Supersedes: none$'; has '^Next: close the Task$'
run result 102 r02 --body-file "$f" --status COMPLETE --actor claude-code --repo example/coord-demo
rc_is 2; has 'already has result 3002'
run result 102 r02 --body-file "$f" --status FAILED --actor human --supersedes 2002 --repo example/coord-demo
rc_is 2; has 'is not a result of r02'
COORD_ACTOR=human run result 102 r02 --body-file "$f" --status FAILED --supersedes 3002 --repo example/coord-demo
rc_is 0
run status 102 --repo example/coord-demo
has '^r02 +result\*2 +FAILED +human +.* 3003 '

# The authoritative result is the last in the Supersedes chain, not the newest:
# 2603 claims "none" after 2601 already holds that place, so it is off the chain.
fresh result-chain
jq '. + [{id: 2601, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", created_at: "2026-01-24T10:00:00Z",
           body: "<!-- coord:v1 kind=result run=r02 -->\nActor: codex\nStatus: PARTIAL\nSupersedes: none\nNext: none\n\nFirst.\n"},
         {id: 2602, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", created_at: "2026-01-24T11:00:00Z",
           body: "<!-- coord:v1 kind=result run=r02 -->\nActor: human\nStatus: COMPLETE\nSupersedes: 2601\nNext: none\n\nReplaces the first.\n"},
         {id: 2603, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", created_at: "2026-01-24T12:00:00Z",
           body: "<!-- coord:v1 kind=result run=r02 -->\nActor: claude-code\nStatus: FAILED\nSupersedes: none\nNext: none\n\nConcurrent.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.json" && mv "$STUB_DIR/c.json" "$STUB_DIR/comments.json"
run status 102 --repo example/coord-demo
has '^r02 +result\*3 +COMPLETE +human +.* 2602 '
has '^results off the Supersedes chain: 2603$'
f=$(body res.md 'late
')
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --supersedes 2601 --repo example/coord-demo
rc_is 2; has 'not the authoritative result of r02; supersede 2602'
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --supersedes 2603 --repo example/coord-demo
rc_is 2; has 'not the authoritative result of r02; supersede 2602'
if [ "$(posts)" = 0 ]; then ok; else bad "a refused result posted"; fi

# Pre-v1 results carry no Supersedes header, and a prose reference can wrap to
# the next line. They kept the pre-v1 rule: a later one replaces the last.
fresh legacy-chain
jq '. + [{id: 2601, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", created_at: "2026-01-24T10:00:00Z",
           body: "<!-- openclaw-run-result:r01 -->\n### Result\n`PASS_WITH_LIMITATION`\n"},
         {id: 2602, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", created_at: "2026-01-24T11:00:00Z",
           body: "<!-- openclaw-run-result:r01 -->\n### Result\n`PASS`\n\nThis supersedes the earlier result\n(comment 2601), which stands as record.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.json" && mv "$STUB_DIR/c.json" "$STUB_DIR/comments.json"
run status 104 --repo example/coord-demo
has '^r01 +orphan\*2 +COMPLETE .* 2602 '
lacks 'off the Supersedes chain'
# A pre-v1 result always replaces the last one, whatever ids its prose cites:
# 2603 cites the original, and 2604 cites both earlier ids.
jq '. + [{id: 2603, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", created_at: "2026-01-24T12:00:00Z",
           body: "<!-- openclaw-run-result:r01 -->\n### Result\n`BLOCKED`\n\nSupersedes comment 2601 (the original).\n"},
         {id: 2604, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", created_at: "2026-01-24T13:00:00Z",
           body: "<!-- openclaw-run-result:r01 -->\n### Result\n`FAILED`\n\nSupersedes comment 2601 and comment 2603.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.json" && mv "$STUB_DIR/c.json" "$STUB_DIR/comments.json"
run status 104 --repo example/coord-demo
has '^r01 +orphan\*4 +FAILED .* 2604 '
lacks 'off the Supersedes chain'

# Two results for one Run posted at once: the lower comment id holds the place.
fresh result-race-lost
STUB_RACE=before run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --repo example/coord-demo
rc_is 3
has 'result 3002 for r02 on #102 was posted first with Supersedes: none'
has 'ours \(3003\) stays as record, off the Supersedes chain'
if [ "$(posts)" = 1 ]; then ok; else bad "a losing result posted again"; fi
run status 102 --repo example/coord-demo
has '^r02 +result\*2 +COMPLETE +codex .* 3002 '
has '^results off the Supersedes chain: 3003$'

# Both writers supersede the same last link at once: the lower id holds it.
fresh result-race-superseding
note 102 $'<!-- coord:v1 kind=result run=r02 -->\nActor: codex\nStatus: PARTIAL\nSupersedes: none\nNext: none\n\nFirst.\n'
STUB_RACE=before run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --supersedes 3002 --repo example/coord-demo
rc_is 3
has 'result 3003 for r02 on #102 was posted first with Supersedes: 3002'
has 'ours \(3004\) stays as record'
run status 102 --repo example/coord-demo
has '^r02 +result\*3 +COMPLETE +codex .* 3003 '
has '^results off the Supersedes chain: 3004$'

fresh result-race-won
STUB_RACE=after run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --repo example/coord-demo
rc_is 0
has '^posted result r02 COMPLETE on #102: comment 3002$'
has 'warning: result 3003 for r02 on #102 also claims Supersedes: none; ours \(3002\) holds'
run status 102 --repo example/coord-demo
has '^r02 +result\*2 +COMPLETE +codex +.* 3002 '

fresh actor-host
f=$(body note.md 'done
')
host=$(uname -n | cut -d. -f1 | tr '[:upper:]' '[:lower:]')
# A host that says which it is gets its one actor named, and a near miss of
# its name is refused naming it; another agent's own name is kept.
CLAUDECODE=1 run note 102 --body-file "$f" --repo example/coord-demo
rc_is 2; has "here, --actor 'claude-code@$host'\$"
CLAUDECODE=1 run note 102 --body-file "$f" --actor "claude@$host" --repo example/coord-demo
rc_is 2; has "^coord: --actor claude@$host misspells this host's name: here, --actor 'claude-code@$host'; nothing written\$"
CLAUDECODE=1 run note 102 --body-file "$f" --actor "claude_code@$host" --repo example/coord-demo
rc_is 2
CLAUDECODE=1 run note 102 --body-file "$f" --actor "claude-code-review@$host" --repo example/coord-demo
rc_is 0
# A write queued where no host was told, as one queued by an earlier
# version, is sent as queued by a push run in Claude Code.
run status 102 --repo example/coord-demo
STUB_OFFLINE=1 run note 102 --body-file "$f" --actor "claude@$host" --repo example/coord-demo
rc_is 5
CLAUDECODE=1 run push --repo example/coord-demo
rc_is 0; lacks 'refused'
run push --repo example/coord-demo
has '^outbox empty$'
# A Preferences line is written on a record on this machine only.
w0=$(writes)
run page-line Preferences --body 'Workers wait.' --issue 102 --actor codex --repo example/coord-demo
rc_is 2; has '^coord: page-line writes the page of a record on this machine; on GitHub'; if [ "$(writes)" = "$w0" ]; then ok; else bad "page-line wrote on GitHub"; fi

fresh result-refusals
f=$(body res.md 'done
')
run result 102 r02 --body-file "$f" --status DONE --actor codex --repo example/coord-demo
rc_is 2; has '--status must be one of'
run result 102 r02 --body-file "$f" --status COMPLETE --repo example/coord-demo
# With no actor at all, the refusal names this computer as the cell to give.
host=$(uname -n | cut -d. -f1 | tr '[:upper:]' '[:lower:]')
rc_is 2; has "must name the writer as <harness>@<cell>, the cell being this computer's name: here, --actor 'claude-code@$host' from Claude Code \\('codex@$host' from Codex"
# An agent that is neither is told its form too.
has "from any other agent, its own name in lowercase before @$host"
run result 102 r02 --body-file "$f" --status COMPLETE --actor 'Claude Code' --repo example/coord-demo
rc_is 2; has "here, --actor 'claude-code@$host' from Claude Code"
run result 102 r02 --body-file "$f" --status COMPLETE --actor 'codex@' --repo example/coord-demo
rc_is 2
run result 102 r02 --body-file "$f" --status COMPLETE --actor 'codex@lap top' --repo example/coord-demo
rc_is 2
f=$(body trap.md 'See <!-- coord:v1 kind=result run=r02 --> above.
')
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --repo example/coord-demo
rc_is 2; has 'literal Run marker'
f=$(body legacy.md 'See
<!-- coordination-repo:run-result -->
Run: r02
')
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --repo example/coord-demo
rc_is 2; has 'literal Run marker'
f=$(body res.md 'done
')
# Header values are single tokens or single lines; nothing may inject a header or marker.
run result 102 r02 --body-file "$f" --status 'COMPLETE PARTIAL' --actor codex --repo example/coord-demo
rc_is 2; has '--status must be one of'
run result 102 r02 --body-file "$f" --status COMPLETE --actor $'codex\nStatus: FAILED' --repo example/coord-demo
rc_is 2; has 'must name the writer'
COORD_ACTOR=$'codex\n<!-- coord:v1 kind=result run=r09 -->' run result 102 r02 --body-file "$f" --status COMPLETE --repo example/coord-demo
rc_is 2; has 'must name the writer'
# An empty --actor is a mistake to name, not a reason to write as COORD_ACTOR.
COORD_ACTOR=codex run result 102 r02 --body-file "$f" --status COMPLETE --actor '' --repo example/coord-demo
rc_is 2; has '^coord: --actor is empty'
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --next '<!-- coord:v1 kind=result run=r02 -->' --repo example/coord-demo
rc_is 2; has '--next contains a literal Run marker'
run result 102 r02 --body-file "$f" --status COMPLETE --actor codex --next $'close it\r' --repo example/coord-demo
rc_is 2; has '--next must be one line'
if [ "$(posts)" = 0 ]; then ok; else bad "a refused result posted"; fi

# The marker check matches Run markers, not every HTML comment naming a run,
# and pre-v1 markers in any case.
fresh marker-check
f=$(body log.md "${REQ_OK}<!-- truncated-run-log -->
<!-- run-summary -->
")
run request 102 --body-file "$f" --repo example/coord-demo
rc_is 0; has '^posted request r03 on #102: comment 3002$'
for m in '<!-- RUN-RESULT:r03 -->' '<!-- OpenClaw-Run-Result id=r03 -->' '<!-- run-reconcile:r03 -->' \
  '<!-- Coordination-Repo:Run-Request -->' '<!-- run:r03:result -->' '<!-- COORD:V1 KIND=RESULT RUN=R03 -->'; do
  f=$(body trap.md "done
$m
")
  run result 102 r03 --body-file "$f" --status COMPLETE --actor codex --repo example/coord-demo
  rc_is 2; has 'literal Run marker'
  run result 102 r03 --body-file "$work/log.md" --status COMPLETE --actor codex --next "see $m" --repo example/coord-demo
  rc_is 2; has '--next contains a literal Run marker'
done
if [ "$(posts)" = 1 ]; then ok; else bad "a body with a Run marker posted"; fi
# An uppercase pre-v1 marker on the first line still classifies the comment.
note 104 $'<!-- OPENCLAW-RUN-RESULT:R03 -->\n### Result\n`BLOCKED`\n'
run status 104 --repo example/coord-demo
has '^r03 +orphan +BLOCKED '

fresh result-orphan-warning
f=$(body res.md 'late
')
run result 102 r09 --body-file "$f" --status SUPERSEDED --actor human --repo example/coord-demo
rc_is 0; has 'no request for r09'

fresh uncertain-after
f=$(body res.md 'worker returned without a result; closing the Run
')
STUB_POST_FAIL=after run result 102 r02 --body-file "$f" --status FAILED --actor human --repo example/coord-demo
rc_is 0
has 'comment 3002 holds this body; not retrying'
if [ "$(posts)" = 1 ]; then ok; else bad "retried after an uncertain post"; fi

fresh uncertain-before
STUB_POST_FAIL=before run result 102 r02 --body-file "$f" --status FAILED --actor human --repo example/coord-demo
rc_is 1
has 'no matching comment is listed'
# A note (and the note under a state) reports the same failure: no success
# line, and no label set after it.
nf=$(body nf.md 'Note.
')
for cmd in note state; do
  fresh "uncertain-before-$cmd"
  if [ "$cmd" = note ]; then
    STUB_POST_FAIL=before COORD_ACTOR=codex run note 104 --body-file "$nf" --repo example/coord-demo
  else
    STUB_POST_FAIL=before COORD_ACTOR=codex run state 104 needs-decision --key 'Decide' --repo example/coord-demo
  fi
  rc_is 1; has 'nothing written, as far as GitHub shows'; lacks '^posted note'
  if jq -e 'any(.[]; .number == 104 and any(.labels[]?; .name == "🙋 needs decision"))' "$STUB_DIR/issues.json" >/dev/null; then
    bad "$cmd set a label after a failed post"
  else ok; fi
done

# The post landed but the listing lags: never tell the caller a rerun is safe.
fresh uncertain-lagging
STUB_POST_FAIL=after STUB_HIDE=3002 run result 102 r02 --body-file "$f" --status FAILED --actor human --repo example/coord-demo
rc_is 1
lacks 'safe to rerun'
has 'confirm on #102 that it is absent before posting again'
if [ "$(posts)" = 1 ]; then ok; else bad "retried after an uncertain post"; fi

# The post succeeds but the comment reads back with another body: say so.
fresh comment-mangled
STUB_COMMENT_MANGLE=1 run result 102 r02 --body-file "$f" --status FAILED --actor human --repo example/coord-demo
rc_is 2; has '^coord: comment [0-9]+ did not read back with the posted body$'

fresh digest
run digest --since 2026-01-01 --repo example/coord-demo
rc_is 0
# --since narrows only the results: every Issue is read, so the awaiting
# list stays complete, including #101 with no comment since 2026-01-20.
calls=$(grep 'comments' "$STUB_DIR/calls.log")
if printf '%s\n' "$calls" | grep -q 'issues/comments?per_page=100$' && ! printf '%s\n' "$calls" | grep -q 'since=\|issues/10[0-9]/comments'; then
  ok; else bad "expected one repository listing"; fi
has '^AWAIT +#101 r01 +worker=codex '
has '^AWAIT +#101 r05 '
has '^AWAIT +#102 r02 +worker=claude-code '
lacks '#103 r01'
has '^RESULT +#102 r01 +COMPLETE +codex .*next: request r02 to fix the drift'
has '^ORPHAN +#101 r07 +BLOCKED'
has '^# requests without a result on closed Issues: 1$'
has '^# unmarked comments since 2026-01-01T00:00:00Z: 1$'
lacks '#105'                            # pull request 105 and its comments are skipped
lacks 'not checked'
run digest --since 2026-01-20 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.results | map(.issue) | unique) == [102] and (.awaiting | map(.issue)) == [101, 101, 102]
  and .awaiting_complete == true and .unmarked_since == 0 and .since == "2026-01-20T00:00:00Z"' >/dev/null; then
  ok; else bad "digest json"; fi
for bad_arg in 'yesterday' '2026-01-20T10:00' '2026-01-20junk'; do
  run digest --since "$bad_arg" --repo example/coord-demo
  rc_is 2; has '--since expects an ISO date'
done

# --active-since reads only the Issues with a comment since then (the since
# query parameter, then each touched thread whole), and says what it skipped.
fresh digest-active
run digest --active-since 2026-01-20 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.results | map(.issue) | unique) == [102] and (.awaiting | map(.issue)) == [102]
  and .awaiting_complete == false and .since == "2026-01-20T00:00:00Z"' >/dev/null; then ok; else bad "digest --active-since json"; fi
out=$(grep 'comments' "$STUB_DIR/calls.log")
has '^api --paginate repos/example/coord-demo/issues/comments\?since=2026-01-20T00:00:00Z&per_page=100$'
has '^api --paginate repos/example/coord-demo/issues/102/comments'
lacks 'issues/comments\?per_page|issues/10[135]/comments'
for mode in '' --per-issue; do
  run digest --active-since 2026-01-20 $mode --repo example/coord-demo
  rc_is 0
  has '^# --active-since: awaiting requests on Issues without a comment since 2026-01-20T00:00:00Z were not checked$'
done
has '^#102 +await=1 '
lacks '#101'
# Three Issues were active since 2026-01-01: reading them one by one would
# take more API pages than the one-page repository listing, so digest lists that.
: >"$STUB_DIR/calls.log"
run digest --active-since 2026-01-01 --repo example/coord-demo
rc_is 0
calls=$(grep 'comments' "$STUB_DIR/calls.log")
if printf '%s\n' "$calls" | grep -q 'issues/comments?per_page=100$' && ! printf '%s\n' "$calls" | grep -q 'issues/10[0-9]/comments'; then
  ok; else bad "expected the repository listing instead of three per-Issue reads"; fi
run digest --active-since 2026-01-20 --since 2026-01-20 --repo example/coord-demo
rc_is 2; has 'not both'
run digest --active-since yesterday --repo example/coord-demo
rc_is 2; has '--active-since expects an ISO date'

# A mistyped v1 marker is counted like an unmarked comment, not dropped.
fresh digest-invalid
note 102 $'<!-- coord:v1 kind=requst run=r09 -->\nWorker: codex\n'
run digest --since 2026-01-01 --repo example/coord-demo
has '^# comments with an invalid v1 marker since 2026-01-01T00:00:00Z: 1$'
run digest --since 2026-01-01 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '.invalid_since == 1' >/dev/null; then ok; else bad "digest invalid_since"; fi

fresh digest-limit
run digest --since 2026-01-01 --limit 1 --repo example/coord-demo
rc_is 0
if [ "$(printf '%s\n' "$out" | grep -c '^AWAIT')" = 1 ] && [ "$(printf '%s\n' "$out" | grep -c '^RESULT\|^ORPHAN')" = 1 ]; then
  ok; else bad "expected one line per section"; fi
has '^AWAIT +#101 r01 '
has '^RESULT +#102 r01 '
has '^# not shown \(--limit 1\): 2 awaiting, 5 results$'
run digest --since 2026-01-01 --limit 1 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.awaiting | length) == 1 and (.results | length) == 1
  and .omitted == {awaiting: 2, results: 5}' >/dev/null; then ok; else bad "digest --limit json"; fi
for bad_arg in 0 -1 x 01; do
  run digest --limit "$bad_arg" --repo example/coord-demo
  rc_is 2; has '--limit expects a positive number'
done

# --per-issue: one line per Issue with waiting Runs or recent results,
# the most recently active first.
fresh digest-per-issue
run digest --since 2026-01-01 --per-issue --repo example/coord-demo
rc_is 0
has '^#102 +await=1 +results=1 +r01 COMPLETE codex +Schema v1 Work Item$'
has '^#101 +await=2 +results=5 +r07 BLOCKED'
lacks '^AWAIT|^RESULT|#103|#105'
if [ "$(printf '%s\n' "$out" | grep -n '^#10' | cut -d: -f1 | tr '\n' ' ')" = "2 3 " ]; then ok; else bad "per-issue order"; fi
run digest --since 2026-01-01 --per-issue --limit 1 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.issues | map(.issue)) == [102] and .issues[0].latest.result_id == 2002
  and .omitted == {issues: 1} and (has("awaiting") | not)' >/dev/null; then ok; else bad "digest --per-issue json"; fi

# Documented plain gh commands must name the repository (without an explicit
# repos/OWNER/NAME path gh resolves the current checkout's repository) and use
# the REST API: a cloud session refuses GraphQL, so gh issue, gh pr and
# gh project fail there.
# shellcheck disable=SC2016 # the backticks are literal Markdown, not command substitution
name=docs-name-repo out=$(grep -nE '`gh (issue|pr|api|project|label) [^`]+`' "$here/../README.md" "$here/../plugins/bunker/docs/OPERATE.md" \
  "$here/../plugins/bunker/skills/bunker-memory/SKILL.md" "$here/../plugins/bunker/skills/bunker/SKILL.md" \
  "$here/../plugins/bunker/skills/bunker-maintenance/SKILL.md" "$here"/../plugins/bunker/skills/*/references/*.md | grep -vE '`gh api "?repos/(OWNER|\$COORD_REPO)/' || true)
if [ -z "$out" ]; then ok; else bad "a documented gh command does not name the repository or is not REST"; fi

# connector.md is pasted unchanged into a chat app's instructions, so it
# carries working defaults and no placeholder the human must replace.
name=connector-no-placeholder out=$(grep -nE 'OWNER|<your|chatgpt@<' "$here/../plugins/bunker/skills/bunker-memory/connector.md" || true)
if [ -z "$out" ]; then ok; else bad "connector.md has a placeholder the human would edit: $out"; fi

# context-check: local lint of the durable-memory layer; no gh calls.
ctx_entry() { # dir rel type source verified status [extra-line]
  mkdir -p "$(dirname "$1/$2")"
  printf -- '---\ntype: %s\nsource: %s\nverified: %s\nstatus: %s\n%s---\n\nBody.\n' "$3" "$4" "$5" "$6" "${7:+$7
}" >"$1/$2"
}
today=$(date -u +%F)
tomorrow=$(date -u -v+1d +%F 2>/dev/null || date -u -d tomorrow +%F)

fresh context-check-clean
ctx="$work/ctx-clean"
mkdir -p "$ctx"
ctx_entry "$ctx" decisions/0001-hold.md decision https://example.test/issues/1 "$today" active
ctx_entry "$ctx" lessons/tool.md fact https://example.test/issues/2 "$today" active
printf -- '- [Hold](decisions/0001-hold.md) — why\n- [Tool](lessons/tool.md) — what\n' >"$ctx/BUNKER.md"
run context-check "$ctx"
rc_is 0; has '^2 entries, 0 error\(s\), 0 warning\(s\)$'
if [ -f "$STUB_DIR/calls.log" ]; then bad "context-check called gh"; else ok; fi

fresh context-check-defects
ctx="$work/ctx-bad"
mkdir -p "$ctx"
ctx_entry "$ctx" lessons/listed.md fact https://example.test/issues/1 2020-01-01 active
ctx_entry "$ctx" lessons/unlisted.md fact https://example.test/issues/1 "$today" active
ctx_entry "$ctx" cells/lab/badtype.md opinion https://example.test/issues/1 "$today" active
ctx_entry "$ctx" decisions/old-superseded.md decision https://example.test/issues/1 2020-01-01 superseded
printf 'no front matter\n' >"$ctx/lessons/bare.md"
printf -- '- [L](lessons/listed.md)\n- [T](cells/lab/badtype.md)\n- [S](decisions/old-superseded.md)\n- [B](lessons/bare.md)\n- [Gone](lessons/gone.md)\n- [Out](../elsewhere.md)\n' >"$ctx/BUNKER.md"
run context-check "$ctx"
rc_is 1
has '^error: lessons/unlisted.md is not listed in BUNKER.md or archive/README.md$'
has '^error: .*/BUNKER.md links lessons/gone.md, which does not exist$'
has '^error: .*/BUNKER.md links \.\./elsewhere.md, which is outside the record$'
has '^error: cells/lab/badtype.md: type must be one of'
has '^error: lessons/bare.md has no front matter$'
has '^error: decisions/old-superseded.md: a superseded entry names superseded-by$'
has '^warning: lessons/listed.md was last verified 2020-01-01'
lacks 'warning: decisions/old-superseded.md'

# The page: BUNKER.md with three sections, each line under them with a date
# and a link, and the archive page, archive/README.md, listing the entries kept
# from before it by links from its own folder.
# An entry listed only in the archive is listed, and frozen: its age is not
# reported; the archive page is not an entry. A line outside the three
# sections is not the page's. A line written today east of UTC carries
# tomorrow's UTC date, which is not a day still to come.
fresh context-check-page
ctx="$work/ctx-page"
mkdir -p "$ctx"
ctx_entry "$ctx" decisions/0001-hold.md decision https://example.test/issues/1 "$today" active
ctx_entry "$ctx" archive/facts/tool.md fact https://example.test/issues/2 "$today" superseded 'superseded-by: decisions/0001-hold.md'
ctx_entry "$ctx" archive/facts/old.md fact https://example.test/issues/2 2020-01-01 active
printf -- '# Index\n\n## Settings\n\n### lab\n\n- Workers run in auto mode. %s [note](https://example.test/issues/3#issuecomment-4)\n\n## Map\n\n- The test phone is shared by lab and home; its lock refuses a second user. %s [entry](decisions/0001-hold.md)\n\n## Preferences\n\n- Reports to the human are in Japanese. %s [note](https://example.test/issues/5#issuecomment-6)\n\n## Archive\n\nEarlier entries: [the archive](archive/README.md).\n' "$today" "$today" "$tomorrow" >"$ctx/BUNKER.md"
printf -- '# Archive\n\n- [Hold](../decisions/0001-hold.md) — why\n- [Tool](facts/tool.md) — what\n- [Old](facts/old.md) — verified long ago\n' >"$ctx/archive/README.md"
run context-check "$ctx"
rc_is 0; has '^3 entries, 0 error\(s\), 0 warning\(s\)$'

fresh context-check-page-defects
ctx="$work/ctx-page-bad"
mkdir -p "$ctx"
ctx_entry "$ctx" archive/kept.md fact https://example.test/issues/1 "$today" active
ctx_entry "$ctx" archive/lost.md fact https://example.test/issues/1 "$today" active
printf -- '# Index\n\n## Settings\n\n- Workers run in auto mode. [note](https://example.test/issues/3)\n\n## Map\n\n- The test phone is shared. %s\n\n## Preferences\n\n- Plain names in reports. 2020-01-01 [note](https://example.test/issues/5)\n- No such day. 9999-99-99 [note](https://example.test/issues/7)\n- Its only date is in the link. [note](https://example.test/2026-01-01/issues/8)\n- A day still to come. 2999-01-01 [note](https://example.test/issues/9)\n\n## Notes\n\nA line with neither, outside the three sections.\n' "$today" >"$ctx/BUNKER.md"
printf -- '- [Kept](kept.md)\n- [Gone](gone.md)\n' >"$ctx/archive/README.md"
run context-check "$ctx"
rc_is 1
has '^error: .*BUNKER.md line 5 \(Settings\) has no date'
has '^error: .*BUNKER.md line 9 \(Map\) has no link'
has '^warning: .*BUNKER.md line 13 \(Preferences\) is dated 2020-01-01 \(older than 90 days\)'
has '^error: .*BUNKER.md line 14 \(Preferences\) has no date'
has '^error: .*BUNKER.md line 15 \(Preferences\) has no date'
has '^error: .*BUNKER.md line 16 \(Preferences\) is dated 2999-01-01, a day still to come'
lacks 'line (18|20)'
has '^error: archive/lost.md is not listed in BUNKER.md or archive/README.md$'
has '^error: .*archive/README.md links archive/gone.md, which does not exist$'
lacks 'kept.md is not listed'
has '^2 entries, 7 error\(s\), 1 warning\(s\)$'

fresh context-check-no-index
ctx="$work/ctx-noindex"
mkdir -p "$ctx"
ctx_entry "$ctx" decisions/a.md fact https://example.test/issues/1 "$today" active
run context-check "$ctx" --max-age 30
rc_is 1; has 'BUNKER.md is missing'
run context-check "$ctx" --max-age soon
rc_is 2; has 'max-age takes a number'

# Notes: the header coord writes, and --key skipping a replayed post.
fresh note-key
patches() { if [ -f "$STUB_DIR/calls.log" ]; then grep -c '^api --method PATCH' "$STUB_DIR/calls.log" || true; else echo 0; fi; }
f=$(body note.md 'Go with option 2.
')
run note 104 --key 'Decision' --body-file "$f" --actor claude-code@laptop --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; has '^posted note on #104: comment 3002$'
run show 3002 --repo example/coord-demo
if [ "$out" = '<!-- coord:v1 kind=note -->
Actor: claude-code@laptop
Decided-by: human via lead terminal

## Decision

Go with option 2.' ]; then ok; else bad "note body"; fi
# The same turn replayed (a session moved to the background mid-turn) posts nothing.
run note 104 --key 'Decision' --body-file "$f" --actor claude-code@laptop --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; has '^note "Decision" is already the latest comment on #104: comment 3002; not posted again$'
lacks 'warning'
f2=$(body note2.md '## Decision

Go with option 3.
')
COORD_ACTOR=claude-code@laptop run note 104 --key Decision --body-file "$f2" --repo example/coord-demo
rc_is 3; has 'latest comment on #104 \(3002\) has heading "Decision" with a different body; nothing posted'
# The key is compared as the heading reads back: trimmed.
run note 104 --key ' Decision  ' --body-file "$f" --actor claude-code@laptop --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; has 'not posted again'
if [ "$(posts)" = 1 ]; then ok; else bad "a replayed note posted again"; fi
# Only the latest comment counts: the same heading after another comment posts.
COORD_ACTOR=claude-code@laptop run note 104 --key Other --body-file "$f" --repo example/coord-demo
rc_is 0; has 'comment 3003$'
COORD_ACTOR=claude-code@laptop run note 104 --key Decision --body-file "$f2" --repo example/coord-demo
rc_is 0; has 'comment 3004$'
run show 3004 --repo example/coord-demo
has '^## Decision$'; has '^Go with option 3.$'
if [ "$(printf '%s\n' "$out" | grep -c '^## ')" = 1 ]; then ok; else bad "the body heading was doubled"; fi

fresh note-plain
f=$(body note.md 'Progress: tests pass.
')
COORD_ACTOR=codex run note 102 --run r2 --body-file "$f" --repo example/coord-demo
rc_is 0; has 'comment 3002$'
COORD_ACTOR=codex run note 102 --run r2 --body-file "$f" --repo example/coord-demo
rc_is 0; has 'comment 3003$'                 # without --key a note always posts
# coord deletes no file it is given: the flag that did is withdrawn, and an
# older instruction that passes it is told so, before anything is written.
COORD_ACTOR=codex run note 102 --run r2 --body-file "$f" --remove-body-file --repo example/coord-demo
rc_is 2; has 'remove-body-file was withdrawn in bunker 0.34.0: give the body with --body'
if [ -e "$f" ] && [ "$(posts)" = 2 ]; then ok; else bad "the withdrawn flag removed the file or posted"; fi
run show 3002 --repo example/coord-demo
has '^<!-- coord:v1 kind=note run=r02 -->$'; has '^Actor: codex$'; lacks 'Decided-by'
run status 102 --repo example/coord-demo
has '^r02 +open .*note,request$'

fresh note-refusals
f=$(body note.md 'Body.
')
run note 104 --body-file "$f" --repo example/coord-demo
rc_is 2; has 'must name the writer'
COORD_ACTOR=codex run note 104 --key 'A
B' --body-file "$f" --repo example/coord-demo
rc_is 2; has '--key must be one line'
COORD_ACTOR=codex run note 104 --body-file "$f" --decided-by 'see <!-- coord:v1 kind=result run=r01 -->' --repo example/coord-demo
rc_is 2; has '--decided-by contains a literal Run marker'
g=$(body heading.md '## Something else

Body.
')
COORD_ACTOR=codex run note 104 --key Decision --body-file "$g" --repo example/coord-demo
rc_is 2; has "heading '## Something else' is not --key 'Decision'"
g=$(body header.md 'Actor: codex

Body.
')
COORD_ACTOR=codex run note 104 --body-file "$g" --repo example/coord-demo
rc_is 2; has "^coord: $g starts with a header line"
# Given as --body, the refusal names --body, not a scratch file that is gone.
COORD_ACTOR=codex run note 104 --body "$(cat "$g")" --repo example/coord-demo
rc_is 2; has '^coord: --body starts with a header line'
g=$(body blank.md '

')
COORD_ACTOR=codex run note 104 --body-file "$g" --repo example/coord-demo
rc_is 2; has 'is empty'
g=$(body marker.md 'Post <!-- coord:v1 kind=result run=r01 --> later.
')
COORD_ACTOR=codex run note 104 --body-file "$g" --repo example/coord-demo
rc_is 2; has 'literal Run marker'
if [ "$(posts)" = 0 ]; then ok; else bad "a refused note posted"; fi

# A mention (an at-sign that starts a word) can start a GitHub App's work that
# no launch authorized. Every text coord writes refuses one, in any spot a
# writer could put it, and nothing is written. Like GitHub, it finds one only
# in plain text: an at-sign inside a word (an actor, an email address), a code
# span, a fenced block or a URL is not a mention; a quote is plain text.
fresh mention
plain=$(body plain.md 'Body.
')
m=$(body m.md 'Ask @codex to review.
')
rq=$(body rq.md "${REQ_OK}Then ask @codex.
")
refused() { # what the error names, then coord's arguments
  local what=$1
  shift
  run "$@" --repo example/coord-demo
  rc_is 2; has "^coord: $what mentions @codex \(line [0-9]+\) in plain text.*without the at-sign, or in a code span"
}
export COORD_ACTOR=codex
refused "$m" note 104 --body-file "$m"
refused --key note 104 --key 'Ask @codex' --body-file "$plain"
refused --decided-by note 104 --body-file "$plain" --decided-by 'human via @codex'
refused --key state 104 needs-action --key 'Ping @codex'
refused "$rq" request 102 --body-file "$rq"
refused "$m" result 102 r02 --body-file "$m" --status COMPLETE
refused --next result 102 r02 --body-file "$plain" --status COMPLETE --next 'hand it to @codex'
refused "$m" body-set 104 --body-file "$m"
refused "$m" section-set 104 --section Notes --body-file "$m"
refused "$m" result-set 102 --body-file "$m"
refused --section section-set 104 --section 'Ask @codex' --body-file "$plain"
refused --title issue-new --title 'Ask @codex' --body-file "$plain"
refused --title title-set 104 --title 'Ask @codex'
refused "$m" issue-new --title T --body-file "$m"
# shellcheck disable=SC2016 # the backticks are Markdown, not a substitution
for form in '@codex, look.' 'Done (@codex).' '> @codex said so' 'これは@codex に' \
  'ftp://x.com/@codex' 'vscode://file/@codex' 'https://@codex' \
  'An open `@codex quote' '`x` and @codex' '```
x
```
@codex after the block'; do
  g=$(body form.md "First line.
$form
")
  run note 104 --body-file "$g" --repo example/coord-demo
  rc_is 2; has "^coord: $g mentions @codex \(line [25]\)"
done
if [ "$(writes)" = 0 ]; then ok; else bad "a text with a mention was written"; fi
# GitHub makes no mention in code or a URL (its markdown API, gfm,
# 2026-10-31), so these are written.
# shellcheck disable=SC2016 # the backticks are Markdown, not a substitution
for form in 'Done on claude-code@laptop; mail a.b@example.com. An @ alone.' \
  'Quote `@codex re-review` here.' 'Two: ``a `@codex` b`` end.' \
  'One inside two: ``a` @codex`` end.' \
  '```sh
@codex re-review
```' '~~~~
@codex
~~~
@codex
~~~~' 'See https://github.com/@codex/x or www.example.com/@codex.'; do
  g=$(body pass.md "$form
")
  run note 104 --body-file "$g" --repo example/coord-demo
  rc_is 0; has '^posted note on #104'
done
# shellcheck disable=SC2016 # Markdown backticks
run note 104 --key 'Run `@codex re-review`' --body-file "$plain" --repo example/coord-demo
rc_is 0; has '^posted note on #104'
unset COORD_ACTOR

# A failed post that did land is found by the read-back, not posted twice.
fresh note-uncertain
f=$(body note.md 'Body.
')
COORD_ACTOR=codex STUB_POST_FAIL=after run note 104 --key Done --body-file "$f" --repo example/coord-demo
rc_is 0; has 'comment 3002 holds this body; not retrying'; has 'comment 3002$'
if [ "$(posts)" = 1 ]; then ok; else bad "the uncertain note posted twice"; fi
COORD_ACTOR=codex STUB_POST_FAIL=after STUB_HIDE=3003 STUB_HIDE_READS=1 run note 104 --body-file "$(body n2.md 'Listed late.
')" --repo example/coord-demo
rc_is 0; has 'comment 3003 holds this body; not retrying'

# body-set: non-empty, one edit, read back; never closes.
fresh body-set
f=$(body new.md 'v2 (2026-10-11)

## Purpose
Replaced.
')
run body-set 104 --body-file "$f" --repo example/coord-demo
rc_is 0; has '^set body of #104: [0-9]+ bytes \(was 34\)$'
if [ "$(jq -r '.[] | select(.number == 104) | .body' "$STUB_DIR/issues.json")" = "$(cat "$f")" ]; then ok; else bad "body not stored"; fi
run body-set 104 --body-file "$f" --repo example/coord-demo
rc_is 0; has 'already reads as written'
# A capture such as gh --jq .body adds a newline; that is not a change.
{ cat "$f"; printf '\n\n'; } >"$work/captured.md"
run body-set 104 --body-file "$work/captured.md" --repo example/coord-demo
rc_is 0; has 'already reads as written'
if [ "$(patches)" = 1 ]; then ok; else bad "an unchanged body was edited again"; fi
if grep -q 'state' "$STUB_DIR/calls.log"; then bad "body-set touched the state"; else ok; fi
e=$(body empty.md "$(printf '\n  \t\n')")
run body-set 104 --body-file "$e" --repo example/coord-demo
rc_is 2; has 'is empty'
run body-set 104 --body-file "$work/no-such-body.md" --repo example/coord-demo
rc_is 2; has 'body file not found'
if [ "$(patches)" = 1 ]; then ok; else bad "a refused body-set edited"; fi

fresh body-set-failures
f=$(body new.md 'New body.
')
STUB_PATCH_FAIL=1 run body-set 104 --body-file "$f" --repo example/coord-demo
rc_is 1; has 'reported failure; read its body before editing again'
STUB_PATCH_MANGLE=1 run body-set 104 --body-file "$f" --repo example/coord-demo
rc_is 1; has 'does not read back as written'
before=$(patches)
run body-set 109 --body-file "$f" --repo example/coord-demo
rc_is 2; has 'cannot read Issue #109'
if [ "$(patches)" = "$before" ]; then ok; else bad "an unread body was edited"; fi

# title-set: one edit of the title alone, read back, inline as the fixed
# launchers run it; the same title again is no edit. A title is held to
# issue-new's rules, and a pull request refused, before any edit.
fresh title-set
b0=$(jq -r '.[] | select(.number == 104) | .body' "$STUB_DIR/issues.json")
COORD_INLINE_ONLY=1 run title-set '#104' --title 'Rename memo.py sync to backup' --repo example/coord-demo
rc_is 0; has '^set title of #104: Rename memo.py sync to backup \(was: Empty Work Item\)$'
if [ "$(jq -r '.[] | select(.number == 104) | "\(.title)|\(.state)|\(.body)"' "$STUB_DIR/issues.json")" = "Rename memo.py sync to backup|open|$b0" ]; then ok; else bad "the title is not stored, or more than the title changed"; fi
run items --repo example/coord-demo
has '^#104  -  Rename memo.py sync to backup$'
run title-set 104 --title ' Rename memo.py sync to backup ' --repo example/coord-demo
rc_is 0; has '^title of #104 already reads as written; not edited$'
if [ "$(patches)" = 1 ]; then ok; else bad "an unchanged title was edited again"; fi
while IFS='|' read -r want t err; do
  name="title-set refused '$t'"
  run title-set 104 --title "$(printf '%b' "$t")" --repo example/coord-demo
  rc_is "$want"; has "$err"
done <<'ROWS'
2|  |^coord: title-set needs --title, and it is empty$
2|Two\nlines|^coord: --title must be one line$
ROWS
name=title-set
run title-set 105 --title 'Renamed' --repo example/coord-demo
rc_is 2; has '^coord: #105 is a pull request, not an Issue$'
if [ "$(patches)" = 1 ]; then ok; else bad "a refused title-set edited"; fi

fresh title-set-failures
STUB_PATCH_FAIL=1 run title-set 104 --title 'New title' --repo example/coord-demo
rc_is 1; has 'reported failure; read its title before editing again'
# The edit answers as made, but a read finds the old title.
STUB_PATCH_DROP=1 run title-set 104 --title 'New title' --repo example/coord-demo
rc_is 1; has '^coord: the title of #104 does not read back as written \(it reads "Empty Work Item"\)$'

# Offline, title-set is queued as the item.edit it makes: reads show the
# new title pending, and push sends the one edit.
fresh title-set-offline
run status 104 --repo example/coord-demo
STUB_OFFLINE=1 run title-set 104 --title 'Queued title' --repo example/coord-demo
rc_is 5; has '^coord: queued offline: '
STUB_OFFLINE=1 run items --repo example/coord-demo
has '^#104  - \(pending\)  Queued title$'
run push --repo example/coord-demo
rc_is 0
if [ "$(patches)" = 1 ] && [ "$(jq -r '.[] | select(.number == 104) | .title' "$STUB_DIR/issues.json")" = 'Queued title' ]; then ok; else bad "push did not send the queued title once"; fi

# On a record on this machine, the same command; the edit is an event that
# names who changed the title.
fresh title-set-local
export BUNKER_DB="$STUB_DIR/local-t.db"
run init --local
run issue-new --title 'Rename memo.py sync to copy' --body 'Rename the command.' --actor codex@lab
run title-set 1 --title 'Rename memo.py sync to backup' --actor codex@lab
rc_is 0; has '^set title of #1: Rename memo.py sync to backup \(was: Rename memo.py sync to copy\)$'
run find backup
if [ "$(printf '%s\n' "$out" | head -1)" = '#1  -  Rename memo.py sync to backup' ]; then ok; else bad "find does not show the new title"; fi
run export --jsonl
if [ "$(printf '%s\n' "$out" | tail -1 | jq -c '[.kind, .actor, .data]')" = '["item.edit","codex@lab",{"title":"Rename memo.py sync to backup"}]' ]; then ok; else bad "the edit is not recorded as an item.edit by its actor"; fi
n=$(printf '%s\n' "$out" | wc -l)
run title-set 1 --title 'Rename memo.py sync to backup' --actor codex@lab
run export --jsonl
if [ "$(printf '%s\n' "$out" | wc -l)" = "$n" ] && [ ! -e "$STUB_DIR/calls.log" ]; then ok; else bad "the same title again wrote an event, or a local record called gh"; fi
unset BUNKER_DB

# result-set: only the Result section changes.
fresh result-set
f=$(body res.md 'Merged as pull request 5.
- evidence: comment 3001

')
run result-set 102 --body-file "$f" --repo example/coord-demo
rc_is 0; has '^set body of #102'
want='v1 (2026-10-01)

## Purpose
Ship the thing.

## Result
Merged as pull request 5.
- evidence: comment 3001

## Notes
Kept as is.'
if [ "$(jq -r '.[] | select(.number == 102) | .body' "$STUB_DIR/issues.json")" = "$want" ]; then ok; else bad "result section"; fi
run result-set 102 --body-file "$f" --repo example/coord-demo
rc_is 0; has 'already reads as written'
run result-set 104 --body-file "$f" --repo example/coord-demo
rc_is 0
if [ "$(jq -r '.[] | select(.number == 104) | .body' "$STUB_DIR/issues.json")" = '## Purpose
No Result section yet.

## Result
Merged as pull request 5.
- evidence: comment 3001' ]; then ok; else bad "appended result section"; fi
g=$(body split.md 'Done.

- ~~~sh
  ls
  ~~~

## Extra
')
run result-set 102 --body-file "$g" --repo example/coord-demo
rc_is 2; has "has a '## ' heading"
run result-set 102 --body "$(cat "$g")" --repo example/coord-demo
rc_is 2; has "^coord: --body has a '## ' heading"
# A "## " line quoted in a code fence is not a heading.
g=$(body fenced.md 'The log:

```
## Not a heading
```
~~~sh
## nor this
~~~
')
COORD_ACTOR=codex run note 104 --key Decision --body-file "$g" --repo example/coord-demo
rc_is 0; has '^posted note on #104'
run result-set 102 --body-file "$g" --repo example/coord-demo
rc_is 0; has '^set body of #102'
run result-set 102 --body-file "$(body open.md $'Done.\n\n~~~md\nExample\n')" --repo example/coord-demo
rc_is 2; has 'open.md leaves a code fence open, which would take the sections after it into the fence; close the fence$'
# The file starts with the byte order mark Windows editors write.
f2=$(body two.md $'\xef\xbb\xbf''## Result
a

## Result
b
')
run body-set 104 --body-file "$f2" --repo example/coord-demo
run result-set 104 --body-file "$f" --repo example/coord-demo
rc_is 2; has "more than one '## Result' heading"
printf '\377\376H\000i\000!' >"$work/odd.md"  # UTF-16 "Hi" and half a character
run result-set 104 --body-file "$work/odd.md" --repo example/coord-demo
rc_is 2; has 'odd.md is UTF-16 with an odd number of bytes'
printf '\223\372\226\173\214\352\n' >"$work/cp932.md"  # 日本語 as Set-Content's default code page writes it
n=$(writes); run note 104 --body-file "$work/cp932.md" --actor codex@test --repo example/coord-demo
rc_is 2; has 'cp932.md is not UTF-8 text.*save it as UTF-8, then run the same command again'; if [ "$(writes)" = "$n" ]; then ok; else bad "a note posted"; fi

# section-set: one section, and a human's tick is never undone by a stale file.
fresh section-set
patches() { if [ -f "$STUB_DIR/calls.log" ]; then grep -c '^api --method PATCH' "$STUB_DIR/calls.log" || true; else echo 0; fi; }
h=$(body human.md '- [ ] Unlock the phone
- [ ] Press Allow
')
run section-set 102 --section 'Human tasks' --body-file "$h" --repo example/coord-demo
rc_is 0; has '^set body of #102'
if jq -r '.[] | select(.number == 102) | .body' "$STUB_DIR/issues.json" | tail -n 3 | grep -qx -- '- \[ \] Press Allow'; then ok; else bad "section not appended"; fi
# The human ticks one box on GitHub; a Result written meanwhile is kept too.
jq 'map(if .number == 102 then .body |= sub("- \\[ \\] Unlock"; "- [x] Unlock") else . end)' "$STUB_DIR/issues.json" >"$STUB_DIR/i.json" && mv "$STUB_DIR/i.json" "$STUB_DIR/issues.json"
r=$(body r.md 'Shipped.
')
run result-set 102 --body-file "$r" --repo example/coord-demo
rc_is 0
before=$(patches)
run section-set 102 --section 'Human tasks' --body-file "$h" --repo example/coord-demo
rc_is 3; has 'ticked in "Human tasks", and the file unticks them: Unlock the phone'
if [ "$(patches)" = "$before" ]; then ok; else bad "a stale checklist was written"; fi
h2=$(body human2.md '- [x] Unlock the phone
- [x] Press Allow
- [ ] Plug in the microphone
')
run section-set 102 --section ' Human tasks ' --body-file "$h2" --repo example/coord-demo
rc_is 0
got=$(jq -r '.[] | select(.number == 102) | .body' "$STUB_DIR/issues.json")
if printf '%s\n' "$got" | grep -qx 'Shipped.' && printf '%s\n' "$got" | grep -qx -- '- \[ \] Plug in the microphone' &&
  [ "$(printf '%s\n' "$got" | grep -c '^## Human tasks$')" = 1 ]; then ok; else out=$got; bad "sections after the tick"; fi
# Removing an item is allowed; only unticking a ticked one is refused.
h3=$(body human3.md '- [ ] Plug in the microphone
')
run section-set 102 --section 'Human tasks' --body-file "$h3" --repo example/coord-demo
rc_is 0
if jq -r '.[] | select(.number == 102) | .body' "$STUB_DIR/issues.json" | grep -q 'Unlock the phone'; then bad "the removed item is still in the body"; else ok; fi

fresh section-set-refusals
f=$(body x.md 'Text.
')
run section-set 102 --body-file "$f" --repo example/coord-demo
rc_is 2; has 'needs --section'
run section-set 102 --section '## Result' --body-file "$f" --repo example/coord-demo
rc_is 2; has 'without'
# A heading close to the section but not it: stop rather than add a second one.
for near in 'Result:' 'Result (draft)' 'Results' 'result'; do
  g=$(body near.md "## Purpose
P.

## $near
old
")
  run body-set 104 --body-file "$g" --repo example/coord-demo
  run result-set 104 --body-file "$f" --repo example/coord-demo
  rc_is 2; has "has '## ${near//[()]/.}', not '## Result'"
done
COORD_ACTOR=codex run note 104 --key '   ' --body-file "$f" --repo example/coord-demo
rc_is 2; has '--key is empty'
if [ "$(posts)" = 0 ]; then ok; else bad "a refused note posted"; fi

# State labels: coord state posts one keyed note and leaves exactly one state
# label; coord close and note --decided-by take it off. The repository's labels
# are tests/fixtures/labels.json (the needs-action one carries a skin tone).
edit_issue() { jq --argjson n "$1" "map(if .number == \$n then $2 else . end)" "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"; }
labels_on() { jq -r --argjson n "$1" '[.[] | select(.number == $n) | (.labels // [])[].name] | sort | join(",")' "$STUB_DIR/issues.json"; }
labels_are() { local got; got=$(labels_on "$1"); if [ "$got" = "$2" ]; then ok; else bad "labels on #$1 are [$got], expected [$2]"; fi; }
latest_body() { jq -r 'max_by(.id) | .body' "$STUB_DIR/comments.json"; }

fresh state-set
edit_issue 104 '.labels = [{name: "🎯 mission"}, {name: "⏳ waiting"}]'
f=$(body ask.md '1. Ship it.
2. Wait a week.

Reply "1" or "2".
')
COORD_ACTOR=codex run state 104 needs-decision --key 'Decide: ship or wait' --body-file "$f" --repo example/coord-demo
rc_is 0; has '^state of #104: 🙋 needs decision \(was: ⏳ waiting\)$'; lacks 'has open Tasks'
labels_are 104 '🎯 mission,🙋 needs decision'    # the other state goes, the mission label stays
if [ "$(latest_body)" = '<!-- coord:v1 kind=note -->
Actor: codex
State: needs-decision

## 🙋 Decide: ship or wait

1. Ship it.
2. Wait a week.

Reply "1" or "2".' ]; then ok; else bad "state note body: $(latest_body)"; fi
# The same command again (a replayed turn) posts nothing and changes nothing.
COORD_ACTOR=codex run state 104 needs-decision --key 'Decide: ship or wait' --body-file "$f" --repo example/coord-demo
rc_is 0; has 'already the latest comment'
if [ "$(posts)" = 1 ]; then ok; else bad "a replayed state posted again"; fi
labels_are 104 '🎯 mission,🙋 needs decision'
# The label name is matched by its words: the skin-tone variant is the one written.
COORD_ACTOR=codex run state 104 needs-action --key 'On the Mac mini: sign in to Xcode' --repo example/coord-demo
rc_is 0; labels_are 104 '✋🏽 needs action,🎯 mission'
has '^posted note on #104'
if latest_body | grep -qx '## ✋🏽 On the Mac mini: sign in to Xcode'; then ok; else bad "heading without the label's emoji"; fi
# clear removes every state label, two of them included.
edit_issue 104 '.labels += [{name: "⏳ waiting"}]'
COORD_ACTOR=codex run state 104 clear --key 'Xcode signed in' --repo example/coord-demo
rc_is 0; labels_are 104 '🎯 mission'
if latest_body | grep -qx 'State: clear'; then ok; else bad "clear note has no State line"; fi

# A decision that leads to an action: one command records it and moves 🙋 to ✋.
fresh state-decided
edit_issue 104 '.labels = [{name: "🎯 mission"}, {name: "🙋 needs decision"}]'
COORD_ACTOR=codex run state 104 needs-action --key 'On the Mac mini: sign in' --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; labels_are 104 '✋🏽 needs action,🎯 mission'
# A body may carry the heading as typed; coord puts the emoji in front, once.
f=$(body w.md '~~~md
## Example
~~~

## Waiting: review / 2026-10-17

Asked on the pull request.
')
COORD_ACTOR=codex run state 104 waiting --key 'Waiting: review / 2026-10-17' --body-file "$f" --repo example/coord-demo
rc_is 0; labels_are 104 '⏳ waiting,🎯 mission'
if [ "$(latest_body)" = '<!-- coord:v1 kind=note -->
Actor: codex
State: waiting

## ⏳ Waiting: review / 2026-10-17

~~~md
## Example
~~~

Asked on the pull request.' ]; then ok; else bad "state note with a body heading: $(latest_body)"; fi
# A Mission with an open Task: the state belongs on the Task, so coord warns,
# and names when it belongs on the Mission instead.
edit_issue 104 '.sub_issues_summary = {total: 2, completed: 1}'
COORD_ACTOR=codex run state 104 clear --key 'Reviewed' --repo example/coord-demo
lacks 'has open Tasks'                     # clearing is always fine
COORD_ACTOR=codex run state 104 waiting --key 'Waiting: review 2 / 2026-10-18' --repo example/coord-demo
rc_is 0; has '^coord: warning: #104 has open Tasks; a state belongs on the open Task it concerns, and on the Mission only when it asks about no one Task \(a revision a chat app asks for, a delegation\)$'

fresh state-refusals
COORD_ACTOR=codex run state 104 waiting --key 'Waiting: upstream review' --repo example/coord-demo
rc_is 2; has 'waiting needs the date'
COORD_ACTOR=codex run state 104 blocked --key 'X' --repo example/coord-demo
rc_is 2; has 'state takes needs-decision'
COORD_ACTOR=codex run state 104 needs-decision --repo example/coord-demo
rc_is 2; has 'state needs --key'
COORD_ACTOR=codex run state 103 needs-decision --key 'Decide' --repo example/coord-demo
rc_is 2; has '#103 is closed'
# Without the label in the repository, nothing is posted (GitHub would create
# an uncoloured label from the name).
jq 'map(select(.name | test("waiting") | not))' "$STUB_DIR/labels.json" >"$STUB_DIR/l.new" && mv "$STUB_DIR/l.new" "$STUB_DIR/labels.json"
COORD_ACTOR=codex run state 104 waiting --key 'Waiting: review / 2026-10-17' --repo example/coord-demo
rc_is 2; has "has no label for 'waiting'"
if [ "$(posts)" = 0 ]; then ok; else bad "a refused state posted"; fi

fresh state-readback
COORD_ACTOR=codex STUB_LABEL_IGNORE=1 run state 104 waiting --key 'Waiting: review / 2026-10-17' --repo example/coord-demo
rc_is 1; has 'reads back with state labels \[\], not \[⏳ waiting\]'
# The rerun finds its note already posted and finishes the label edit.
COORD_ACTOR=codex run state 104 waiting --key 'Waiting: review / 2026-10-17' --repo example/coord-demo
rc_is 0; labels_are 104 '⏳ waiting'
if [ "$(posts)" = 1 ]; then ok; else bad "the rerun posted a second note"; fi

# Recording the human's decision ends the wait for it, and only that wait.
fresh decided-clears
edit_issue 104 '.labels = [{name: "🎯 mission"}, {name: "🙋 needs decision"}]'
f=$(body d.md 'Go with 1.
')
COORD_ACTOR=codex run note 104 --key 'Decision' --body-file "$f" --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; has '^removed "🙋 needs decision" from #104$'
labels_are 104 '🎯 mission'
edit_issue 104 '.labels = [{name: "⏳ waiting"}]'
COORD_ACTOR=codex run note 104 --key 'Decision 2' --body-file "$f" --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; labels_are 104 '⏳ waiting'
edit_issue 104 '.labels = [{name: "🙋 needs decision"}]'
COORD_ACTOR=codex run note 104 --key 'Progress' --body-file "$f" --repo example/coord-demo
rc_is 0; labels_are 104 '🙋 needs decision'    # a note without --decided-by leaves it
COORD_ACTOR=codex STUB_LABEL_IGNORE=1 run note 104 --key 'Decision 3' --body-file "$f" --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 1; has 'still reads back with "🙋 needs decision"'
# The same command again finds the note posted and finishes: the label comes off.
COORD_ACTOR=codex run note 104 --key 'Decision 3' --body-file "$f" --decided-by 'human via lead terminal' --repo example/coord-demo
rc_is 0; has '^removed "🙋 needs decision" from #104$'
labels_are 104 ''

# close: Result first (one in a code block is an example), then the state
# label comes off and the Issue closes.
fresh close
run close 102 --repo example/coord-demo
rc_is 3; has 'only a placeholder for its Result'
run close 104 --repo example/coord-demo
rc_is 3; has '#104 has no Result'
edit_issue 104 '.body = "## Purpose\nX\n\n~~~\n## Result\nAn example.\n~~~\n\n## Result\n（閉じるときに書く）\n\n## Notes\nY\n"'
run close 104 --repo example/coord-demo
rc_is 3
if [ "$(jq -r '.[] | select(.number == 104) | .state' "$STUB_DIR/issues.json")" = open ]; then ok; else bad "a refused close closed"; fi
edit_issue 104 '.body = "## Purpose\n~~~\nX\n"'
run result-set 104 --body-file "$(body r.md 'Done.')" --repo example/coord-demo
rc_is 2; has 'ends inside a code block that is never closed'
edit_issue 104 '.body = "## Purpose\nX\n\n## Result\nShipped in #7.\n" | .labels = [{name: "🎯 mission"}, {name: "⏳ waiting"}]'
# A Mission with an open Task stays open, its labels untouched; once the Task
# is closed, the Mission closes (below).
edit_issue 102 '.parent = 104'
run close 104 --repo example/coord-demo
rc_is 2; has '^coord: #104 is a Mission with open Tasks \(#102\); close them first; nothing written$'; labels_are 104 '⏳ waiting,🎯 mission'
edit_issue 102 '.state = "closed"'
# A state label that cannot come off keeps the Issue open.
STUB_LABEL_FAIL=1 run close 104 --repo example/coord-demo
rc_is 1
if [ "$(jq -r '.[] | select(.number == 104) | .state' "$STUB_DIR/issues.json")" = open ]; then ok; else bad "closed with its state label on"; fi
run close 104 --reason not-planned --repo example/coord-demo
rc_is 0; has '^closed #104 as not_planned$'
labels_are 104 '🎯 mission'
if jq -e '.[] | select(.number == 104) | .state == "closed" and .state_reason == "not_planned"' "$STUB_DIR/issues.json" >/dev/null; then ok; else bad "not closed as not planned"; fi
# Closed with a state label left behind: close again only takes it off.
edit_issue 104 '.labels = [{name: "🙋 needs decision"}]'
run close 104 --repo example/coord-demo
rc_is 0; has 'already closed'; labels_are 104 ''
run close 104 --reason later --repo example/coord-demo
rc_is 2
# A label removal that answers but changes nothing is caught on the read-back.
edit_issue 104 '.state = "open" | .labels = [{name: "⏳ waiting"}]'
STUB_LABEL_IGNORE=1 run close 104 --repo example/coord-demo
rc_is 1; has 'state label'

# show '#N' prints the page's lines that link the item (on a local record,
# [#N](#N), under page-line below). A record on GitHub links the item's
# Issue by its address, with or without a note's anchor (coord guide page);
# another number, one that runs on into a word, or another repository's
# Issue is not the item. '#0101' is item 101; a record read by its old name
# matches links by the name GitHub gives it.
fresh show-page-lines
mkdir -p "$STUB_DIR/files"
rows='yes|- On a note. 2026-11-25 [note](https://github.com/example/coord-demo/issues/101#issuecomment-1001)
yes|- On the Issue. 2026-11-25 [Issue](https://github.com/example/coord-demo/issues/101)
yes|- Owner and name in other case. 2026-11-25 [note](https://github.com/Example/Coord-Demo/issues/101#issuecomment-1002)
no|- Another number. 2026-11-25 [note](https://github.com/example/coord-demo/issues/1010#issuecomment-1003)
no|- Another repository. 2026-11-25 [note](https://github.com/example/other/issues/101#issuecomment-1004)
no|- A number running on. 2026-11-25 [draft](https://github.com/example/coord-demo/issues/101draft)'
{ printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n\n'; printf '%s\n' "$rows" | cut -d'|' -f2-; } >"$STUB_DIR/files/BUNKER.md"
run show '#101' --repo example/coord-demo
rc_is 0; has '^on the page \(BUNKER\.md\), which holds over an older note:$'
while IFS='|' read -r shown line; do
  if printf '%s\n' "$out" | grep -qxF -- "  $line"; then got=yes; else got=no; fi
  if [ "$got" = "$shown" ]; then ok; else bad "page line shown: $got, want $shown: $line"; fi
done <<EOF
$rows
EOF
run show '#0101' --repo example/coord-demo
has '^  - On a note\. '
BUNKER_DB=$STUB_DIR/old.db STUB_OLD_NAME=example/old-demo run show '#101' --repo example/old-demo
has '^  - On a note\. '

# body-set --if-hash writes only over the body show '#N' printed the hash of;
# a Mission's body-set needs it.
fresh body-set-if-hash
f=$(body meanwhile.md 'Written meanwhile.
') g=$(body ours.md 'Ours.
')
run show '#104' --repo example/coord-demo
h=$(printf '%s\n' "$out" | sed -n '2s/^--if-hash //p')
run body-set 104 --body-file "$f" --repo example/coord-demo
run body-set 104 --body-file "$g" --if-hash "$h" --repo example/coord-demo
rc_is 3; has 'changed since it was read'
if [ "$(jq -r '.[] | select(.number == 104) | .body' "$STUB_DIR/issues.json")" = 'Written meanwhile.' ]; then ok; else bad "a stale --if-hash wrote"; fi
edit_issue 104 '.labels = [{name: "🎯 mission"}]'
run body-set 104 --body-file "$g" --repo example/coord-demo
rc_is 2; has 'is a Mission: pass --if-hash'
run body-set 104 --body-file "$g" --if-hash '' --repo example/coord-demo
rc_is 2; has '^coord: --if-hash is empty: pass the hash'
run show '#104' --repo example/coord-demo
h=$(printf '%s\n' "$out" | sed -n '2s/^--if-hash //p')
run body-set 104 --body-file "$g" --if-hash "$h" --repo example/coord-demo
rc_is 0; has '^set body of #104'
# Run twice, the same command finds its own body and is no change.
run body-set 104 --body-file "$g" --if-hash "$h" --repo example/coord-demo
rc_is 0

# issue-new: one create, with its labels, then the sub-issue link, each read
# back. The fixtures end at #105, so the new Issue is #106 (id 900106).
creates() { if [ -f "$STUB_DIR/calls.log" ]; then grep -cE -- '--method POST repos/[^ ]+/issues( |$)' "$STUB_DIR/calls.log" || true; else echo 0; fi; }
attaches() { if [ -f "$STUB_DIR/calls.log" ]; then grep -c -- '--method POST [^ ]*/sub_issues' "$STUB_DIR/calls.log" || true; else echo 0; fi; }
issue106() { jq -c '.[] | select(.number == 106) | {title, body, labels: [.labels[].name], parent}' "$STUB_DIR/issues.json"; }
fresh issue-new
f=$(body task.md '## Goal
Do one thing.
')
run issue-new --title '  Task — one thing ' --body-file "$f" --parent 104 --repo example/coord-demo
rc_is 0; has '^created #106: https://github.com/example/coord-demo/issues/106 \(sub-issue of #104\)$'
if [ "$(issue106)" = '{"title":"Task — one thing","body":"## Goal\nDo one thing.\n","labels":[],"parent":104}' ]; then ok; else out=$(issue106); bad "created Issue"; fi
# Replayed: the open Issue with this title and body stands in; nothing new.
run issue-new --title 'Task — one thing' --body-file "$f" --parent 104 --repo example/coord-demo
rc_is 0; has '^already open #106: '
if [ "$(creates)/$(attaches)" = 1/1 ]; then ok; else bad "a replay created or attached again"; fi
# The same title with another body is another Issue, or an edit: refused.
g=$(body other.md 'Something else.
')
run issue-new --title 'Task — one thing' --body-file "$g" --repo example/coord-demo
rc_is 3; has '#106 is open with this title and a different body: https://github.com/example/coord-demo/issues/106'
if [ "$(creates)" = 1 ]; then ok; else bad "created over a different body"; fi

# A second Task for the same upstream item is opened with a note naming the
# first; another item, or one named only inside a line, gets no note, and a
# replay of a Task with an Upstream: line is still a replay.
fresh issue-new-upstream
edit_issue 102 '.body = "Upstream: https://example.com/acme/app/pull/7 \r\n\r\n## Goal\r\nFix it.\r\n" | .html_url = "https://github.com/example/coord-demo/issues/102"'
f=$(body up.md 'Upstream: https://example.com/acme/app/pull/7

## Goal
Fix it another way.
')
run issue-new --title 'Task — second take' --body-file "$f" --repo example/coord-demo
rc_is 0; has 'note: #102 is open for the same upstream item .*https://github.com/example/coord-demo/issues/102'
has '^created #106: '
run issue-new --title 'Task — second take' --body-file "$f" --repo example/coord-demo
rc_is 0; has '^already open #106: '; lacks 'same upstream item'
g=$(body up2.md 'Upstream: https://example.com/acme/app/pull/8

## Goal
Fix the other one, as in Upstream: https://example.com/acme/app/pull/7
')
run issue-new --title 'Task — pr 8' --body-file "$g" --repo example/coord-demo
rc_is 0; has '^created #107: '; lacks 'same upstream item'
run issue-new --title 'Task — pr 8' --body-file "$g" --repo example/coord-demo
rc_is 0; has '^already open #107: '
if [ "$(creates)" = 2 ]; then ok; else bad "an Upstream: replay created again"; fi
# An empty Upstream: line, as a template leaves it, names no item.
h=$(body up3.md 'Upstream:

## Goal
Fill in later.
')
run issue-new --title 'Task — template a' --body-file "$h" --repo example/coord-demo
rc_is 0; has '^created #108: '
run issue-new --title 'Task — template b' --body-file "$h" --repo example/coord-demo
rc_is 0; has '^created #109: '
# Queued offline, the note comes when a later write sends it.
STUB_OFFLINE=1 run issue-new --title 'Task — third take' --body-file "$f" --repo example/coord-demo
rc_is 5; run issue-new --title 'Task — template b' --body-file "$h" --repo example/coord-demo
has 'note: #10[26] is open for the same upstream item'

# A Mission: a label by its words resolves to the repository's exact name.
fresh issue-new-label
f=$(body m.md 'v0.1
')
run issue-new --title 'Mission — m' --body-file "$f" --label mission --label bug --repo example/coord-demo
rc_is 0; has '^created #106: .* \[bug, 🎯 mission\]$'
if [ "$(issue106)" = '{"title":"Mission — m","body":"v0.1\n","labels":["bug","🎯 mission"],"parent":null}' ]; then ok; else out=$(issue106); bad "labels"; fi

# A link that failed leaves the Issue with no Mission, and names the
# desk-move that finishes it; a link that landed though it reported failure
# is read back as done.
fresh issue-new-finish
f=$(body task.md 'Brief.
')
edit_issue 102 '.labels = [{name: "🎯 mission"}]'
STUB_SUB_FAIL=1 run issue-new --title 'Task — t' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 1; has '^coord: #106 is open with no Mission: making it a sub-issue of #102 failed\.$'
has '^coord: coord desk-move 106 --parent 102 --repo example/coord-demo makes #106 its Task\.$'; lacks 'run the same command again'
run desk-move 106 --parent 102 --repo example/coord-demo
rc_is 0; has '^#106: no Mission -> Task of #102$'
run issue-new --title 'Task — t' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 0; has '^already open #106: .*\(sub-issue of #102\)$'
if [ "$(creates)" = 1 ] && [ "$(jq '.[] | select(.number == 106) | .parent' "$STUB_DIR/issues.json")" = 102 ]; then ok; else bad "not finished with one Issue"; fi
STUB_SUB_FAIL=after run issue-new --title 'Task — landed' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 0; has '^created #107: .*\(sub-issue of #102\)$'; lacks 'no Mission'
# Under another parent no rerun finishes it: GitHub gives an Issue one parent.
run issue-new --title 'Task — t' --body-file "$f" --parent 104 --repo example/coord-demo
rc_is 1; has '^coord: #106 is open, but it is a sub-issue of #102, and an Issue has one parent; running this again cannot change that\.$'; lacks 'run the same command again'
# A rerun that adds a label checks that it took.
STUB_LABEL_IGNORE=1 run issue-new --title 'Task — t' --body-file "$f" --parent 102 --label mission --repo example/coord-demo
rc_is 1; has 'does not read back with labels'

# The check goes by the count GitHub reports: with none, coord claims no
# room and no full Mission, and a link GitHub refuses names the repair.
fresh issue-new-no-count
f=$(body task.md 'Brief.
')
jq '. + [range(1000; 1100) | {number: ., title: "Done", body: "", state: "closed", labels: [], comments: 0, parent: 102}]
  | map(if .number == 102 then .sub_issues_summary = null else . end)' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
run issue-new --title 'Task — t' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 1; has '^coord: #1100 is open with no Mission: making it a sub-issue of #102 failed\.$'
has '^coord: coord desk-move 1100 --parent 102 --repo example/coord-demo makes #1100 its Task\.$'; lacks 'full|room|[0-9]+ Tasks'

# GitHub keeps at most 100 sub-issues under one Issue, closed ones included.
# A full Mission takes no new Task: issue-new creates nothing, an open Issue
# it would link is left with no Mission and named with the desk-move that
# finishes it, and desk-move puts it under a successor Mission.
fresh issue-new-full
f=$(body task.md 'Brief.
')
edit_issue 102 '.sub_issues_summary = {total: 99, completed: 99} | .labels = [{name: "🎯 mission"}]'
run issue-new --title 'Task — last' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 0; has '^created #106: .*\(sub-issue of #102\)$'
edit_issue 102 '.sub_issues_summary = {total: 100, completed: 99}'
run issue-new --title 'Task — one more' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 2; has '^coord: Mission #102 is full: it has 100 Tasks, closed ones included, and GitHub keeps at most 100 under one Issue; closing a Task frees no place\.$'
has '^coord: No Issue was created; open a successor Mission and pass its number to --parent\.$'
if [ "$(creates)" = 1 ]; then ok; else bad "created under a full Mission"; fi
run issue-new --title 'Task — loose' --body-file "$f" --repo example/coord-demo
rc_is 0; has '^created #107: '
edit_issue 107 '.labels = [{name: "desk: x"}]'
run issue-new --title 'Task — loose' --body-file "$f" --parent 102 --repo example/coord-demo
rc_is 1; has '^coord: #107 is open with no Mission: Mission #102 is full: it has 100 Tasks, '
has '^coord: Open a successor Mission; then coord desk-move 107 --parent <its number> --repo example/coord-demo makes #107 its Task\.$'
run desk-move 107 --parent 102 --repo example/coord-demo
rc_is 2; has '^coord: Mission #102 is full: '; has '^coord: Nothing changed; open a successor Mission'
if [ "$(attaches)" = 1 ]; then ok; else bad "linked under a full Mission"; fi
run desk-move 107 --parent 106 --repo example/coord-demo
rc_is 2; has '^coord: #106 is a Task of #102, not a Mission; nothing changed$'
run desk-move 107 --parent 104 --repo example/coord-demo
rc_is 2; has '^coord: #104 has no 🎯 mission label, so it is not a Mission; nothing changed$'
edit_issue 104 '.labels = [{name: "🎯 mission"}, {name: "desk: a"}, {name: "desk: b"}]'
run desk-move 107 --parent 104 --repo example/coord-demo
rc_is 2; has '^coord: #104 has two desks \(a, b\); finish the move: '
edit_issue 104 '.labels = [{name: "🎯 mission"}]'
edit_issue 101 '.labels = [{name: "🎯 mission"}]'
run desk-move 101 --parent 104 --repo example/coord-demo
rc_is 2; has '^coord: #101 is a Mission, and a Mission goes under no other; nothing changed$'
run desk-move 106 --parent 104 --repo example/coord-demo
rc_is 2; has '^coord: #106 is a Task of #102, and an Issue has one parent; nothing changed$'
# Issue numbers are per repository: a parent in another one is not this Mission.
edit_issue 103 '.state = "open" | .parent_issue_url = "https://api.github.com/repos/acme/other/issues/104"'
run desk-move 103 --parent 104 --repo example/coord-demo
rc_is 2; has '^coord: #103 is a Task of an Issue in another repository, and an Issue has one parent; nothing changed$'
# One Issue named twice takes one place. A Task is on its Mission's desk:
# its own desk label goes.
edit_issue 104 '.sub_issues_summary = {total: 99, completed: 0}'
run desk-move 107 '#107' --parent 104 --repo example/coord-demo
rc_is 0; has "^#107: desk 'x' -> no desk$"; has '^#107: no Mission -> Task of #104$'; labels_are 107 ''
if [ "$(jq '.[] | select(.number == 107) | .parent' "$STUB_DIR/issues.json")" = 104 ]; then ok; else bad "#107 not under #104"; fi
# A Task already there needs no place: its leftover desk label goes even
# when the Mission has more than 100.
edit_issue 104 '.sub_issues_summary = {total: 101, completed: 0}'
edit_issue 107 '.labels = [{name: "desk: x"}]'
run desk-move 107 --parent 104 --repo example/coord-demo
rc_is 0; has '^#107 is a Task of #104 already$'; labels_are 107 ''
if [ "$(attaches)" = 2 ]; then ok; else bad "a rerun linked again"; fi
# A batch that stops part way says which Issues are Tasks now and which are not.
edit_issue 104 'del(.sub_issues_summary)'
run issue-new --title 'Task — a' --body-file "$f" --repo example/coord-demo
run issue-new --title 'Task — b' --body-file "$f" --repo example/coord-demo
run issue-new --title 'Task — c' --body-file "$f" --repo example/coord-demo
STUB_SUB_FAIL=900109 run desk-move 108 109 110 --parent 104 --repo example/coord-demo
rc_is 1; has '^#108: no Mission -> Task of #104$'; has '^coord: #108 is a Task of #104 now\.$'
has '^coord: #109, #110 are open with no Mission: making them sub-issues of #104 failed\.$'
has '^coord: coord desk-move 109 110 --parent 104 --repo example/coord-demo makes #109, #110 its Tasks\.$'

# A record on this machine keeps the same limit, so it stays movable to
# GitHub; its refusal says so.
fresh local-full
export BUNKER_DB="$STUB_DIR/local-x.db"
run init --local
f=$(body task.md 'Brief.

## Result
Done.
')
run issue-new --title 'Mission' --body-file "$f" --label '🎯 mission'
i=2; while [ "$i" -le 101 ]; do run issue-new --title "Task $i" --body-file "$f" --parent 1; i=$((i + 1)); done
rc_is 0; has '^created #101: .*\(sub-issue of #1\)$'
COORD_ACTOR=codex run close 2
rc_is 0
run issue-new --title 'Task 102' --body-file "$f" --parent 1
rc_is 2; has '^coord: Mission #1 is full: it has 100 Tasks, closed ones included, and a record on this machine keeps GitHub.s limit of 100 under one Issue, so it stays movable to GitHub; closing a Task frees no place\.$'
has '^coord: No Issue was created; '
run show '#102'
rc_is 2

# A create whose outcome is uncertain is looked for, never repeated.
fresh issue-new-uncertain-after
STUB_CREATE_FAIL=after run issue-new --title 'Task — t' --body-file "$f" --repo example/coord-demo
rc_is 0; has 'creating reported failure, but #106 holds this title and body'
if [ "$(creates)" = 1 ]; then ok; else bad "created twice"; fi
fresh issue-new-uncertain-before
STUB_CREATE_FAIL=before run issue-new --title 'Task — t' --body-file "$f" --repo example/coord-demo
rc_is 1; has 'confirm in example/coord-demo that it is absent before running again'
if [ "$(creates)" = 1 ] && [ -z "$(issue106)" ]; then ok; else bad "retried the create"; fi

# Refused before any write.
fresh issue-new-refusals
empty=$(body empty.md '

')
while IFS='|' read -r label want args; do
  name="issue-new-refusals $label"
  # shellcheck disable=SC2086 # args is a word list
  run issue-new $args --repo example/coord-demo
  rc_is 2; has "$want"
done <<ROWS
no title|needs --title|--body-file $f
no body file|needs --body-file|--title T
missing body file|body file not found|--title T --body-file $work/none.md
empty body file|is empty|--title T --body-file $empty
unknown label|has no label 'later'|--title T --body-file $f --label later
state label|'⏳ waiting' is a state label|--title T --body-file $f --label waiting
closed parent|#103 is closed|--title T --body-file $f --parent 103
pull request parent|#105 is a pull request|--title T --body-file $f --parent 105
issue number|takes no Issue number|104 --title T --body-file $f
ROWS
name='issue-new-refusals blank title'
run issue-new --title '  ' --body-file "$f" --repo example/coord-demo
rc_is 2; has 'needs --title'
name='issue-new-refusals two lines'
run issue-new --title 'Two
lines' --body-file "$f" --repo example/coord-demo
rc_is 2; has 'title must be one line'
if [ "$(writes)" = 0 ]; then ok; else bad "a refused issue-new wrote"; fi

# The record is trusted only in a private repository: every write reads the
# repository first and stops at a public one before any edit, so a COORD_REPO
# mix-up cannot publish the log.
fresh public-write-refused
f=$(body w.md 'Text.
')
r=$(body req.md "$REQ_OK")
while IFS='|' read -r label args; do
  name="public-write-refused $label"
  # shellcheck disable=SC2086 # args is a word list
  STUB_PUBLIC=1 COORD_ACTOR=codex run $args --repo example/coord-demo
  rc_is 2; has 'example/coord-demo is public, and coord writes only to a private repository; nothing written'
  has 'COORD_ALLOW_PUBLIC=example/coord-demo'
done <<ROWS
request|request 102 --body-file $r
result|result 102 r02 --body-file $f --status FAILED
note|note 104 --body-file $f
state|state 104 needs-action --key Sign-in
body-set|body-set 104 --body-file $f
section-set|section-set 104 --section Notes --body-file $f
result-set|result-set 104 --body-file $f
title-set|title-set 104 --title Renamed
close|close 104
ROWS
if [ "$(writes)" = 0 ]; then ok; else bad "a write reached a public repository"; fi

# COORD_ALLOW_PUBLIC lets a write through only when it names this repository
# (GitHub names ignore case); any other value still refuses.
fresh public-write-allowed
while IFS='|' read -r allow want; do
  name="public-write-allowed '$allow'"
  STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=$allow COORD_ACTOR=codex run note 104 --body-file "$f" --repo example/coord-demo
  rc_is "$want"
done <<ROWS
example/coord-demo|0
Example/Coord-Demo|0
example/other|2
1|2
|2
ROWS
if [ "$(posts)" = 2 ]; then ok; else bad "expected exactly the two allowed notes"; fi

# A visibility that cannot be read is not taken as private.
# issue-new opens Issues only in a private repository: COORD_ALLOW_PUBLIC,
# which lets the other writes through, does not reach it. The visibility
# read is the only gh call.
fresh issue-new-public
for allow in '' example/coord-demo; do
  name="issue-new-public '$allow'"
  STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=$allow run issue-new --title T --body-file "$f" --repo example/coord-demo
  rc_is 2; has 'example/coord-demo is public, and coord issue-new opens Issues only in a private repository'
  lacks 'set COORD_ALLOW_PUBLIC'
done
COORD_REPO=other/repo run issue-new --title T --body-file "$f"
rc_is 2; has 'cannot read other/repo to check that it is private; nothing written'
if [ "$(grep -cv '^api repos/[^/ ]*/[^/ ]*$' "$STUB_DIR/calls.log")" = 0 ]; then ok; else bad "issue-new went past the visibility read"; fi

fresh public-write-unreadable
COORD_REPO=other/repo COORD_ACTOR=codex run note 104 --body-file "$f"
rc_is 2; has 'cannot read other/repo to check that it is private; nothing written'
if [ "$(writes)" = 0 ]; then ok; else bad "wrote without knowing the visibility"; fi

# A read of a public repository works and warns once; a private one, or one
# named in COORD_ALLOW_PUBLIC, does not warn.
fresh public-read-warns
while IFS='|' read -r label args; do
  name="public-read-warns $label"
  # shellcheck disable=SC2086
  STUB_PUBLIC=1 run $args --repo example/coord-demo
  rc_is 0
  if [ "$(printf '%s\n' "$out" | grep -c 'warning: example/coord-demo is public')" = 1 ]; then ok; else bad "expected one public warning"; fi
  # shellcheck disable=SC2086
  STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=example/coord-demo run $args --repo example/coord-demo
  rc_is 0; lacks 'is public'
  # shellcheck disable=SC2086
  run $args --repo example/coord-demo
  rc_is 0; lacks 'is public'
done <<'ROWS'
status|status 102
next-id|next-id 102
show|show 2002
digest|digest --since 2026-01-01
ROWS

# Source marks: a comment by someone other than the token's user, one posted
# through a GitHub App, and one edited after posting are marked, never hidden.
edit_comment() { jq --argjson id "$1" "map(if .id == \$id then $2 else . end)" "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"; }
fresh source-marks
edit_comment 2001 '. + {performed_via_github_app: {slug: "example-app", name: "Example App"}}'
edit_comment 2002 '.user = {login: "someone-else"}'
edit_comment 2003 '.updated_at = "2026-01-22T09:05:00Z"'
run status 102 --repo example/coord-demo
rc_is 0
has '^source marks, check on GitHub: 2001\[app:example-app\] 2002\[author:someone-else\] 2003\[edited\]$'
has '^r01 +result +COMPLETE +codex '      # marked comments still count
run status 102 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '.marks == [{id: 2001, marks: ["app:example-app"]}, {id: 2002, marks: ["author:someone-else"]}, {id: 2003, marks: ["edited"]}]
  and (.runs[] | select(.run == "r01") | .result_id == 2002 and .result_marks == ["author:someone-else"] and .request_marks == ["app:example-app"])' >/dev/null
then ok; else bad "status --json marks"; fi
run status 101 --repo example/coord-demo
lacks 'source marks'
run show 2002 --repo example/coord-demo
rc_is 0; has '^coord: source marks, check on GitHub: 2002\[author:someone-else\]$'
if [ "$("$coord" show 2002 --repo example/coord-demo 2>/dev/null | head -n 1)" = '<!-- coord:v1 kind=result run=r01 -->' ]; then ok; else bad "show stdout is not the body alone"; fi
run show 2005 --repo example/coord-demo
lacks 'source marks'
run digest --since 2026-01-01 --repo example/coord-demo
rc_is 0
has '^AWAIT +#102 r02 .* \[edited\] Schema v1 Work Item$'
has '^RESULT +#102 r01 +COMPLETE .* \[author:someone-else\] '
lacks '#101 .*\[(author|app|edited)'
run digest --since 2026-01-01 --per-issue --repo example/coord-demo
has '^#102 .* \[author:someone-else,edited\] Schema v1 Work Item$'
run digest --since 2026-01-01 --json --repo example/coord-demo
if printf '%s' "$out" | jq -e '(.awaiting[] | select(.issue == 102) | .request_marks) == ["edited"]' >/dev/null; then ok; else bad "digest --json marks"; fi
# The token's user is asked of GitHub once: the first command stores it, and
# the other eight, with the same token, take it from the cache.
if [ "$(grep -c '^api user$' "$STUB_DIR/calls.log")" = 1 ]; then ok; else bad "expected one gh api user in 9 commands with one token"; fi

# show '#N' previews a decision with its source marks, and names a Run's
# result instead of quoting it, since coord status says which result holds.
fresh source-marks-show
edit_comment 2005 '.body = "<!-- coord:v1 kind=note -->\nDecided-by: human\n\nThe human launches workers.\n" | . + {performed_via_github_app: {slug: "example-app"}}'
run show '#102' --repo example/coord-demo
rc_is 0
has '^  2005 \([0-9-]{10} [0-9:]{5} \+00:00, [0-9]+ days ago\) \[source marks, check on GitHub: app:example-app\]: The human launches workers\.$'
has '^newest comment: 2006 \([0-9-]{10} [0-9:]{5} \+00:00, [0-9]+ days ago\): a Run result, Status COMPLETE; coord status 102 says which result holds$'; lacks 'forgot its Run id'
# An unmarked reply keeps its own "Key: value" text; a leading HTML comment
# is left out whole.
fresh preview-unmarked
# Before the cache has synced, show reads GitHub directly and says it has
# no previews there.
run show '#102' --no-sync --repo example/coord-demo
rc_is 0; has '^no previews of decisions or notes: read from GitHub, not the cache; read them by the ids coord status 102 lists$'
# Read from GitHub directly, show still says who holds an open Task, or
# that it could not read the claim, and lists a Mission's Tasks, so a held
# Task never reads as free there either.
mkdir -p "$STUB_DIR/board" "$STUB_DIR/board-commits"
printf 'Task claim: #102\n\nLead: claude-code@dev1/lead-d\nSince: 2026-11-22T09:00:00Z\n' >"$STUB_DIR/board-commits/d1"
printf d1 >"$STUB_DIR/board/102"
run show '#102' --no-sync --repo example/coord-demo
rc_is 0; has '^claimed by claude-code@dev1/lead-d since 2026-11-22 09:00 \+00:00, [0-9]+ days ago: that session holds this Task \(coord claims lists claims\)$'
STUB_BOARD_FAIL=1 run show '#102' --no-sync --repo example/coord-demo
rc_is 0; has '^claim not read \(GitHub answered with an error\): '
rm -r "$STUB_DIR/board" "$STUB_DIR/board-commits"
cp "$STUB_DIR/issues.json" "$STUB_DIR/issues.kept"
edit_issue 104 '.labels = [{name: "🎯 mission"}]'; edit_issue 102 '.parent = 104'; edit_issue 103 '.parent = 104'
run show '#104' --no-sync --repo example/coord-demo
rc_is 0; lacks '^claim'
if [ "$(printf '%s\n' "$out" | sed -n '/^tasks: /,/^  #103 /p')" = "tasks: 2, 1 open (coord show '#N' reads each):
  #102  -  Schema v1 Work Item
  #103  closed  Closed Work Item" ]; then ok; else bad "a Mission read from GitHub does not list its Tasks: $out"; fi
STUB_SUB_FAIL=list run show '#104' --no-sync --repo example/coord-demo
rc_is 0; has '^tasks not read \(GitHub answered with an error\): coord items --parent 104 --state all lists them$'
mv "$STUB_DIR/issues.kept" "$STUB_DIR/issues.json"
edit_comment 2006 '.body = "<!--\nhidden\n-->\nSummary: Build passed.\n"'
run show '#102' --repo example/coord-demo
has '^newest comment: 2006 \([0-9-]{10} [0-9:]{5} \+00:00, [0-9]+ days ago\): Summary: Build passed\.$'; lacks 'hidden|^-->'

# A Run's RESULT row carries the marks of its authoritative result, the last in
# the Supersedes chain, not of the result it replaced.
fresh source-marks-live
f=$(body res.md 'Redone.
')
run result 102 r01 --body-file "$f" --status PARTIAL --actor codex --supersedes 2002 --repo example/coord-demo
rc_is 0; has 'comment 3002$'
edit_comment 3002 '. + {performed_via_github_app: {slug: "example-app"}}'
run digest --since 2026-01-01 --repo example/coord-demo
has '^RESULT +#102 r01 +PARTIAL .*res=3002 .* \[app:example-app\] '

# Every comment is marked when the token belongs to someone else; when the
# token's user cannot be read, authors go unmarked with one warning.
fresh source-marks-user
STUB_USER=another-login run status 102 --repo example/coord-demo
has '^source marks, check on GitHub: 2001\[author:shared-account\] 2002\[author:shared-account\]'
fresh source-marks-no-user
edit_comment 2003 '.updated_at = "2026-01-22T09:05:00Z"'
STUB_USER_FAIL=1 run status 102 --repo example/coord-demo
rc_is 0
has "warning: cannot read the token's user"
has '^source marks, check on GitHub: 2003\[edited\]$'

# doctor: one row per check, and --fix creates only what is missing. The
# healthy record below is written by hand from the canonical label table in
# plan §4.2 (name, colour, exact description) plus one of GitHub's default labels, and has the
# page, BUNKER.md, and connector.md. Each row breaks it one way, then checks the diagnosis (exit
# 0 all ok, 1 something to fix, 3 something to ask), that a diagnosis writes
# nothing, and what --fix does: for an ask it writes nothing; for a fix it
# exits 0, a doctor after it is all ok, and a second --fix writes nothing and
# changes nothing.
HEALTHY='[
 {"name": "🎯 mission", "color": "8250df", "description": "A Mission: the agreed goal; its Tasks are sub-issues"},
 {"name": "🙋 needs decision", "color": "d73a4a", "description": "Your call — reply to decide; works from any device"},
 {"name": "✋ needs action", "color": "e16f24", "description": "Only you can do this — the comment heading says where"},
 {"name": "⏳ waiting", "color": "fbca04", "description": "Waiting on someone outside — the comment heading says what and until when"},
 {"name": "bug", "color": "d73a4a", "description": "Something is not working"}
]'
# A copy of coord in the plugin layout, but without the plugin's connector.md.
bare="$work/bare/skills/bunker-memory/scripts"
mkdir -p "$bare" && cp "$coord" "$bare/coord"
# A copy of coord in the plugin layout whose text files have CRLF line ends,
# as a checkout on Windows gives them (Git's core.autocrlf).
crlf="$work/crlf"
mkdir -p "$crlf/skills/bunker-memory/scripts" && cp "$coord" "$crlf/skills/bunker-memory/scripts/coord"
awk '{ printf "%s\r\n", $0 }' "$here/../plugins/bunker/skills/bunker-memory/connector.md" >"$crlf/skills/bunker-memory/connector.md"
real_coord=$coord
lab() { jq "$1" "$STUB_DIR/labels.json" >"$STUB_DIR/labels.new" && mv "$STUB_DIR/labels.new" "$STUB_DIR/labels.json"; }
# The instance's connector.md, synthetic but for its revision line ("" for none).
# The plugin's revision is the line the contract names, read from the plugin.
REV=$(sed -n '1,5s/^Revision \(.*\)\.$/\1/p' "$here/../plugins/bunker/skills/bunker-memory/connector.md")
conn() {
  mkdir -p "$STUB_DIR/files/skills/bunker-memory"
  printf '# Through a GitHub connector\n\n%s\nSynthetic rules.\n' "${1:+Revision $1.
}" >"$STUB_DIR/files/skills/bunker-memory/connector.md"
}
# The instance's page, BUNKER.md, with its three sections, or, with "old", an
# index from before the page, one line per entry and no sections.
page() {
  mkdir -p "$STUB_DIR/files/decisions"
  if [ "${1:-}" = old ]; then
    printf '# Index\n\n- [Release day](decisions/release-day.md) — when to release\n' >"$STUB_DIR/files/BUNKER.md"
  elif [ "${1:-}" = heading ]; then
    printf '# Index\n' >"$STUB_DIR/files/BUNKER.md"
  elif [ "${1:-}" = partial ]; then
    printf '# Index\n\n## Settings\n\n## Map\n' >"$STUB_DIR/files/BUNKER.md"
  else
    printf '# Index\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$STUB_DIR/files/BUNKER.md"
  fi
  printf -- '---\ntype: decision\n---\nRelease on Tuesdays.\n' >"$STUB_DIR/files/decisions/release-day.md"
}
state() { cat "$STUB_DIR/labels.json" "$STUB_DIR/issues.json" "$STUB_DIR/comments.json"; find "$STUB_DIR/files" -type f 2>/dev/null | sort | xargs cat 2>/dev/null; }
while IFS='|' read -r case setup args want regex after; do
  [ -n "$case" ] || continue
  fresh "doctor-$case"
  name="doctor $case"
  printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
  page
  conn "$REV"
  eval "$setup"
  # shellcheck disable=SC2086 # args is a word list
  run doctor $args
  rc_is "$want"; has "$regex"
  if [ "$(writes)" = 0 ]; then ok; else bad "the diagnosis wrote"; fi
  # shellcheck disable=SC2086
  run doctor $args --fix
  if [ "$want" != 1 ]; then
    rc_is "$want"
    if [ "$(writes)" = 0 ]; then ok; else bad "--fix wrote with nothing to fix"; fi
  else
    rc_is "${after:-0}"
    has '^# fixing example/coord-demo: '
    # shellcheck disable=SC2086
    run doctor $args
    rc_is "${after:-0}"
    [ -n "$after" ] || has '^# all ok$'
    w=$(writes) s=$(state)
    # shellcheck disable=SC2086
    run doctor $args --fix
    if [ "$(writes)" = "$w" ] && [ "$(state)" = "$s" ]; then ok; else bad "a second --fix wrote"; fi
    has '^# nothing to fix: no write$'
  fi
  coord=$real_coord
  unset STUB_OLD_NAME STUB_PUBLIC STUB_REPO_JSON STUB_EMPTY STUB_PUT_FAIL STUB_PUT_MANGLE STUB_LABEL_MANGLE COORD_ALLOW_PUBLIC CODEX_THREAD_ID
  export CODEX_HOME="$work/codex-home"
done <<'ROWS'
healthy||--repo example/coord-demo|0|^info other labels, kept: bug$
codex-in-place|export CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/ok|--repo example/coord-demo|0|^info Codex: bunker's rules file .*/cx/ok/rules/bunker.rules and coord entry point .*/cx/ok/bunker/coord are in place$
codex-missing|export CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/none|--repo example/coord-demo|3|^ask  Codex: missing .*/cx/none/rules/bunker.rules and .*/cx/none/bunker/coord: run bunker's codex/setup outside the sandbox \(Codex asks you to approve it\), then quit Codex and start it again$
codex-no-launcher|export CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/rules|--repo example/coord-demo|3|^ask  Codex: missing [^ ]*/cx/rules/bunker/coord: run
codex-not-installed|export CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/bare|--repo example/coord-demo|0|^info other labels, kept: bug$
missing-default|||3|^ask  no Bunker memory: none on this machine, and shared-account/bunker-memory \(the default\) does not exist or cannot be read; coord init --local makes one here
renamed|export STUB_OLD_NAME=example/old-demo|--repo example/old-demo|3|^ask  example/old-demo \(from --repo\) was renamed or moved to example/coord-demo: pass --repo example/coord-demo$
missing-label|lab 'map(select(.name != "⏳ waiting"))'|--repo example/coord-demo|1|^fix  label ⏳ waiting: missing
near-miss|lab 'map(if .name == "✋ needs action" then .name = "✋🏽 needs action" else . end)'|--repo example/coord-demo|3|^ask  label ✋ needs action: the repository has "✋🏽 needs action" instead
duplicate|lab '. + [{name: "🎯mission", color: "8250df", description: "x"}]'|--repo example/coord-demo|3|^ask  label 🎯 mission: 2 labels read as "mission"
drift-color|lab 'map(if .name == "⏳ waiting" then .color = "ededed" else . end)'|--repo example/coord-demo|3|^ask  label ⏳ waiting: color ededed, canonical fbca04
drift-description|lab 'map(if .name == "🙋 needs decision" then .description = "Decide" else . end)'|--repo example/coord-demo|3|^ask  label 🙋 needs decision: description "Decide", canonical
no-page|rm "$STUB_DIR/files/BUNKER.md"|--repo example/coord-demo|1|^fix  BUNKER.md: missing; --fix adds the page with its three section headings$
no-plugin-copy|rm "$STUB_DIR/files/skills/bunker-memory/connector.md"; coord=$bare/coord|--repo example/coord-demo|3|^ask  skills/bunker-memory/connector.md: missing, and the plugin's own copy is not where
public|export STUB_PUBLIC=1; lab 'map(select(.name != "⏳ waiting"))'|--repo example/coord-demo|3|^ask  label ⏳ waiting: missing; --fix creates it only once the repository is private$
public-allowed|export STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=example/coord-demo|--repo example/coord-demo|0|^info public, as COORD_ALLOW_PUBLIC allows$
visibility-unread|export STUB_REPO_JSON='{"private": null}'; lab 'map(select(.name != "⏳ waiting"))'|--repo example/coord-demo|3|^ask  label ⏳ waiting: missing; --fix creates it only once its visibility can be read$
issues-off|export STUB_REPO_JSON='{"has_issues": false}'|--repo example/coord-demo|3|^ask  Issues are off
default-no-mission|echo shared-account/bunker-memory >"$STUB_DIR/repo"; lab 'map(select(.name != "🎯 mission"))'||3|^ask  no 🎯 mission label, and it has Issues, or they cannot be listed: is this your Bunker memory\? If it is, coord doctor --fix --add-mission-label creates
unrelated|lab 'map(select(.name == "bug"))'; rm -r "$STUB_DIR/files"|--repo example/coord-demo|3|^ask  BUNKER.md: missing; --fix adds the page only once you confirm
no-issues-not-template|lab '[]'; echo '[]' >"$STUB_DIR/issues.json"|--repo example/coord-demo|3|^ask  no 🎯 mission label, and it has content not made from the bunker template
empty|export STUB_EMPTY=1; lab '[]'; echo '[]' >"$STUB_DIR/issues.json"; rm -r "$STUB_DIR/files"|--repo example/coord-demo|1|^info no 🎯 mission label yet, no Issues, and empty
empty-with-issues|export STUB_EMPTY=1; lab '[]'; rm -r "$STUB_DIR/files"|--repo example/coord-demo|3|^ask  no 🎯 mission label, and it has Issues
from-other-template|export STUB_REPO_JSON='{"template_repository": {"name": "other", "full_name": "example/other"}}'; lab '[]'; echo '[]' >"$STUB_DIR/issues.json"|--repo example/coord-demo|3|^ask  no 🎯 mission label, and it has content not made from the bunker template
loose-mission|lab 'map(select(.name == "bug")) + [{name: "Mission", color: "ededed", description: "x"}]'; rm -r "$STUB_DIR/files"|--repo example/coord-demo|3|^ask  label ⏳ waiting: missing; --fix creates it only once 🎯 mission has its exact name \(below\)$
connector-missing|rm "$STUB_DIR/files/skills/bunker-memory/connector.md"|--repo example/coord-demo|1|^fix  skills/bunker-memory/connector.md: missing; --fix adds the plugin's copy
connector-old|conn 9|--repo example/coord-demo|1|^fix  skills/bunker-memory/connector.md: revision 9, the plugin's is [0-9]+; --fix replaces it
connector-dated|conn 2026-12-02|--repo example/coord-demo|1|^fix  skills/bunker-memory/connector.md: no revision number, the plugin's is [0-9]+; --fix replaces it
connector-newer|conn 999999|--repo example/coord-demo|3|^ask  skills/bunker-memory/connector.md: revision 999999 is newer than this plugin's
connector-unrelated|lab 'map(select(.name == "bug"))'; conn 9|--repo example/coord-demo|3|^ask  skills/bunker-memory/connector.md: revision 9, the plugin's is .*; --fix replaces it only once you confirm
index-old-shape|page old|--repo example/coord-demo|3|^ask  BUNKER.md: no Settings, Map and Preferences sections yet; in a session with the human, move it to the page as the bunker-memory skill's references/page.md says \(Moving an older index\)$
index-no-preferences|page partial|--repo example/coord-demo|3|^ask  BUNKER.md: lists no entry and lacks Settings, Map or Preferences; add the missing section headings$
index-heading-only|page heading|--repo example/coord-demo|3|^ask  BUNKER.md: lists no entry and lacks Settings, Map or Preferences; add the missing section headings$
dead-link|printf 'See [the old note](../context/decisions/release-day.md).\n' >>"$STUB_DIR/files/decisions/release-day.md"|--repo example/coord-demo|3|^ask  decisions/release-day.md links \.\./context/decisions/release-day\.md, which does not exist: point it at the file it means, or remove it$
from-template|export STUB_REPO_JSON='{"template_repository": {"name": "bunker", "full_name": "example/bunker"}}'; lab '[]'; echo '[]' >"$STUB_DIR/issues.json"|--repo example/coord-demo|1|^info made from the template example/bunker$
checkins|mkdir -p "$STUB_DIR/leads" "$STUB_DIR/board"; printf c1 >"$STUB_DIR/leads/101"; printf c2 >"$STUB_DIR/leads/102"; printf c3 >"$STUB_DIR/board/103"|--repo example/coord-demo|1|^fix  2 Mission check-ins left from before 0\.25\.0 \(refs/bunker/leads/\), which nothing reads: --fix deletes them; Task claims stay$
checkins-held|mkdir -p "$STUB_DIR/leads"; printf c1 >"$STUB_DIR/leads/101"; export STUB_PUBLIC=1|--repo example/coord-demo|3|^ask  1 Mission check-in left from before 0\.25\.0 .*; Task claims stay only once the repository is private$
crlf-plugin|coord=$crlf/skills/bunker-memory/scripts/coord|--repo example/coord-demo|0|^ok   skills/bunker-memory/connector.md: revision [0-9]+$
crlf-record|awk '{ printf "%s\r\n", $0 }' "$here/../plugins/bunker/skills/bunker-memory/connector.md" >"$STUB_DIR/files/skills/bunker-memory/connector.md"|--repo example/coord-demo|0|^ok   skills/bunker-memory/connector.md: revision [0-9]+$
crlf-plugin-empty|export STUB_EMPTY=1; lab '[]'; echo '[]' >"$STUB_DIR/issues.json"; rm -r "$STUB_DIR/files"; coord=$crlf/skills/bunker-memory/scripts/coord|--repo example/coord-demo|1|^fix  skills/bunker-memory/connector.md: missing; --fix adds the plugin's copy \(revision [0-9]+\)$
ROWS
# doctor names the actor (--actor, then COORD_ACTOR) and no other cell, not as
# one to write as when writes refuse it; with none, the cell for one with none.
fresh doctor-cell
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
page; conn "$REV"
cell=$(uname -n | cut -d. -f1 | tr '[:upper:]' '[:lower:]')
run doctor --repo example/coord-demo
rc_is 0; has "^info an agent with its own actor keeps it; one with none passes --actor '<harness>@$cell' \\(this computer's name\\): note, state, result and store refuse a write without one and name it$"
COORD_ACTOR=openclaw@ai run doctor --repo example/coord-demo
rc_is 0; has '^info you write as openclaw@ai$'; lacks "@$cell"
COORD_ACTOR=codex@other run doctor --repo example/coord-demo --actor 'Bad Name'
has '^info the actor "Bad Name" is not <harness>@<cell>, so writes refuse it$'; lacks 'you write as'
# On the human's word that a repository without 🎯 mission is theirs,
# --fix --add-mission-label creates that one label, as the canonical table
# gives it, and nothing else; the next --fix adds the rest. It writes nothing
# to a public repository, and goes only with --fix on a record on GitHub.
for c in mine public; do
  fresh "doctor-add-mission-$c"
  name="doctor --add-mission-label, $c"
  printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
  lab 'map(select(.name == "bug"))'
  rm -rf "$STUB_DIR/files"
  if [ "$c" = public ]; then export STUB_PUBLIC=1; fi
  before=$(cat "$STUB_DIR/labels.json")
  # The command the ask row gives names the repository doctor was given.
  run doctor --repo example/coord-demo
  has 'If it is, coord doctor --repo example/coord-demo --fix --add-mission-label creates 🎯 mission, then coord doctor --repo example/coord-demo --fix adds the rest$'
  run doctor --fix --add-mission-label --repo example/coord-demo
  rc_is 3
  if [ "$c" = public ]; then
    if [ "$(writes)" = 0 ] && [ "$(cat "$STUB_DIR/labels.json")" = "$before" ]; then ok; else bad "it wrote to a public repository"; fi
    unset STUB_PUBLIC
    continue
  fi
  has '^info no 🎯 mission label, and it has Issues, or they cannot be listed: the human says it is their Bunker memory'
  got=$(jq -c 'map([.name, .color, .description]) | sort' "$STUB_DIR/labels.json")
  if [ "$got" = '[["bug","d73a4a","Something is not working"],["🎯 mission","8250df","A Mission: the agreed goal; its Tasks are sub-issues"]]' ]; then ok; else bad "labels after it: $got"; fi
  if [ "$(writes)" = 1 ] && [ ! -e "$STUB_DIR/files" ]; then ok; else bad "it wrote more than the label"; fi
  run doctor --fix --repo example/coord-demo
  run doctor --repo example/coord-demo
  rc_is 0; has '^# all ok$'
done
name='doctor --add-mission-label without --fix'
run doctor --add-mission-label --repo example/coord-demo
rc_is 2; has 'unknown option --add-mission-label'
# --fix gives an empty repository the page with its three section headings
# under bunker's title, and no other folder, and creates the labels exactly
# as plan §4.2 lists them.
name='doctor empty, after --fix'
if [ "$(printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n')" = "$(cat "$work/doctor-empty/files/BUNKER.md")" ]; then ok; else bad "BUNKER.md is not the empty page"; fi
got=$(cd "$work/doctor-empty/files" && find . -type f | sort | tr '\n' ' ')
if [ "$got" = './BUNKER.md ./skills/bunker-memory/connector.md ' ]; then ok; else bad "files after --fix: $got"; fi
# connector.md is the plugin's copy, byte for byte, in a new repository and
# in place of an older revision or of a dated one, from bunker 0.26 or older.
for c in empty connector-old connector-dated; do
  name="doctor $c, connector.md"
  if cmp -s "$work/doctor-$c/files/skills/bunker-memory/connector.md" "$here/../plugins/bunker/skills/bunker-memory/connector.md"; then ok; else bad "connector.md is not the plugin's copy"; fi
done
# From a plugin whose files have CRLF line ends, the record gets them with LF.
name='doctor crlf-plugin-empty, line ends'
if cmp -s "$work/doctor-crlf-plugin-empty/files/skills/bunker-memory/connector.md" "$here/../plugins/bunker/skills/bunker-memory/connector.md"; then ok; else bad "connector.md is not the plugin's text with LF line ends"; fi
# The commit says what it did: Update when it replaced an older file, Add when
# there was none, each with the revision it wrote.
for c in 'connector-old|Update|skills/bunker-memory/connector.md|REV' \
  'connector-missing|Add|skills/bunker-memory/connector.md|REV' 'no-page|Add|BUNKER.md|'; do
  IFS='|' read -r d verb f r <<<"$c"
  name="doctor $d, commit message"
  rev=
  [ -z "$r" ] || rev=", revision ${!r}"
  want="$verb $f$rev (coord doctor --fix)"
  got=$(jq -r .message "$work/doctor-$d/put.body")
  if [ "$got" = "$want" ]; then ok; else bad "message \"$got\", want \"$want\""; fi
done
if [ "$(jq -c '[.[] | {name, color, description}]' "$work/doctor-empty/labels.json")" = "$(jq -c '.[0:4]' <<<"$HEALTHY")" ]; then ok; else bad "the created labels differ from plan §4.2"; fi
# A write the token refuses is an ask, tried once and not again.
fresh doctor-put-refused
name='doctor put-refused'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
STUB_PUT_FAIL=1 run doctor --fix --repo example/coord-demo
rc_is 3
has '^ask  BUNKER.md: writing it failed \(gh: .*HTTP 403\)\); not retried'
if [ "$(grep -c -- '--method PUT' "$STUB_DIR/calls.log")" = 2 ]; then ok; else bad "expected one PUT per missing file"; fi
# Rule (c): a write that does not read back as sent is an ask, written once.
fresh doctor-put-mangled
name='doctor put-mangled'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
STUB_PUT_MANGLE=1 run doctor --fix --repo example/coord-demo
rc_is 3
has "^ask  BUNKER.md: written, but it does not read back as written"
has "^ask  skills/bunker-memory/connector.md: written, but it does not read back as the plugin's copy"
if [ "$(grep -c -- '--method PUT' "$STUB_DIR/calls.log")" = 2 ]; then ok; else bad "expected one PUT per missing file"; fi
fresh doctor-label-mangled
name='doctor label-mangled'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
lab 'map(select(.name != "⏳ waiting"))'
page
conn "$REV"
STUB_LABEL_MANGLE=1 run doctor --fix --repo example/coord-demo
rc_is 3
has '^ask  label ⏳ waiting: created, but it does not read back as written'
if [ "$(grep -c -- '--method' "$STUB_DIR/calls.log")" = 1 ]; then ok; else bad "expected exactly one write"; fi
# --fix belongs to doctor only.
run status 101 --fix --repo example/coord-demo
rc_is 2; has 'unknown option --fix'
# doctor edits nothing but connector.md and deletes nothing but Mission
# check-ins: no PATCH, and no other DELETE, in any case above (the move out of
# context/ is tested apart); the claim beside the check-ins stays.
name='doctor no-edit'
if cat "$work"/doctor-*/calls.log | grep -E -- '--method (PATCH|DELETE)' | grep -vq 'git/refs/bunker/leads/'; then bad "doctor edited or deleted"; else ok; fi
if [ "$(ls "$work/doctor-checkins/leads")" = "" ] && [ -f "$work/doctor-checkins/board/103" ]; then ok; else bad "doctor --fix left a check-in or deleted a claim"; fi
# A changed connector.md between the read and the write: GitHub refuses the
# stale sha (409), and doctor reports it once instead of writing over it.
fresh doctor-connector-race
name='doctor connector-race'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
page
conn 2026-10-28
STUB_PUT_CHANGED=skills/bunker-memory/connector.md run doctor --fix --repo example/coord-demo
rc_is 3
has '^ask  skills/bunker-memory/connector.md: writing it failed \(gh: .*HTTP 409\)\); not retried'
if grep -q 'Revision 2026-10-28\.' "$STUB_DIR/files/skills/bunker-memory/connector.md"; then ok; else bad "doctor wrote over a changed connector.md"; fi

# The move out of the old layout (context/), on GitHub and in a local record.
# old_layout DIR writes a record as it was before BUNKER.md: the format text at
# a Revision, the index with a cell (### dev3) under Settings, the archive
# index, a decision, a lesson, the cell's folder, and a topic folder the page
# names nowhere (history/), each linking another. doctor names the layout and
# what each folder becomes and changes nothing; --fix moves it; a second
# doctor is all ok and a second --fix changes nothing. Every expected file
# below is written by hand from the layout's rules: the index is BUNKER.md,
# the archive index archive/README.md, decisions/ and lessons/ keep their
# names, a cell's folder goes under cells/, any other folder under archive/
# unchanged, the format text (at a Revision) goes, a link or a
# superseded-by points at the same file in its new place, and the page's
# title from the old Setup becomes a new page's.
# The fences are text, not commands.
# shellcheck disable=SC2016
old_layout() {
  mkdir -p "$1/context/decisions" "$1/context/lessons" "$1/context/dev3" "$1/context/history"
  printf '# context/\n\nRevision 2026-10-01.\n\nThe format.\n' >"$1/context/README.md"
  printf '# Index\n\n## Settings\n\n### dev3\n\n- Workers on dev3 run in auto mode. 2026-11-01 [host](dev3/host.md)\n\n## Map\n\n- Releases go out on Friday. 2026-11-01 [decision](decisions/release-day.md)\n- Retry once. 2026-11-01 [lesson](lessons/retry.md)\n\n## Preferences\n\n## Archive\n\nEarlier entries: [the archive](ARCHIVE.md).\n' >"$1/context/INDEX.md"
  printf '# Archive\n\n- [2025](history/2025.md) — what happened in 2025\n' >"$1/context/ARCHIVE.md"
  printf -- '---\ntype: decision\nsource: "#1"\nverified: 2026-11-01\nstatus: superseded\nsuperseded-by: dev3/host.md\n---\n\n# Releases go out on Friday\n\nSee [the lesson](../lessons/retry.md) and [the host](../dev3/host.md#setup).\n\n- And the host:\n\n    [its setup](../dev3/host.md)\n' >"$1/context/decisions/release-day.md"
  printf -- '---\ntype: lesson\nsource: "#2"\nverified: 2026-11-01\nstatus: active\n---\n\n# Retry once\n\nAs [the decision](../decisions/release-day.md) says.\n' >"$1/context/lessons/retry.md"
  printf -- '---\ntype: fact\nsource: "#3"\nverified: 2026-11-01\nstatus: active\n---\n\n# The host\n\nBack to [the page](../INDEX.md); a [page elsewhere](https://example.test/INDEX.md).\n\n```\n[an example](../INDEX.md)\n```\n\nWrite `[an example](../INDEX.md)` as is.\n\n    [an example](../INDEX.md)\n' >"$1/context/dev3/host.md"
  printf -- '---\ntype: fact\nsource: "#4"\nverified: 2025-12-31\nstatus: active\n---\n\n# 2025\n\nListed in [the archive](../ARCHIVE.md).\n' >"$1/context/history/2025.md"
}
# moved_page is the page after the move.
moved_page() { printf '# Bunker memory\n\n## Settings\n\n### dev3\n\n- Workers on dev3 run in auto mode. 2026-11-01 [host](cells/dev3/host.md)\n\n## Map\n\n- Releases go out on Friday. 2026-11-01 [decision](decisions/release-day.md)\n- Retry once. 2026-11-01 [lesson](lessons/retry.md)\n\n## Preferences\n\n## Archive\n\nEarlier entries: [the archive](archive/README.md).'; }
# moved_layout DIR: what DIR must hold after the move, file by file.
# The fences are text, not commands.
# shellcheck disable=SC2016
moved_layout() {
  [ ! -e "$1/context" ] &&
  [ "$(cat "$1/BUNKER.md")" = "$(moved_page)" ] &&
  [ "$(cat "$1/archive/README.md")" = "$(printf '# Archive\n\n- [2025](history/2025.md) — what happened in 2025')" ] &&
  [ "$(cat "$1/decisions/release-day.md")" = "$(printf -- '---\ntype: decision\nsource: "#1"\nverified: 2026-11-01\nstatus: superseded\nsuperseded-by: cells/dev3/host.md\n---\n\n# Releases go out on Friday\n\nSee [the lesson](../lessons/retry.md) and [the host](../cells/dev3/host.md#setup).\n\n- And the host:\n\n    [its setup](../cells/dev3/host.md)')" ] &&
  [ "$(cat "$1/lessons/retry.md")" = "$(printf -- '---\ntype: lesson\nsource: "#2"\nverified: 2026-11-01\nstatus: active\n---\n\n# Retry once\n\nAs [the decision](../decisions/release-day.md) says.')" ] &&
  [ "$(cat "$1/cells/dev3/host.md")" = "$(printf -- '---\ntype: fact\nsource: "#3"\nverified: 2026-11-01\nstatus: active\n---\n\n# The host\n\nBack to [the page](../../BUNKER.md); a [page elsewhere](https://example.test/INDEX.md).\n\n```\n[an example](../INDEX.md)\n```\n\nWrite `[an example](../INDEX.md)` as is.\n\n    [an example](../INDEX.md)')" ] &&
  [ "$(cat "$1/archive/history/2025.md")" = "$(printf -- '---\ntype: fact\nsource: "#4"\nverified: 2025-12-31\nstatus: active\n---\n\n# 2025\n\nListed in [the archive](../README.md).')" ]
}
fresh doctor-layout
name='doctor layout'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
conn "$REV"
old_layout "$STUB_DIR/files"
mkdir -p "$STUB_DIR/files/ops"
printf 'Read [the page](../context/INDEX.md) first.\n' >"$STUB_DIR/files/ops/start.md"
run show BUNKER.md --repo example/coord-demo
rc_is 2; has 'still in the old layout \(context/INDEX\.md\): run coord doctor --fix once'
run doctor --repo example/coord-demo
rc_is 1
has '^fix  old layout: context/ holds 7 files; --fix moves them to BUNKER\.md, decisions/, lessons/, cells/ and archive/ in one commit and points their links at the new places$'
has '^info   context/INDEX\.md -> BUNKER\.md$'
has '^info   context/ARCHIVE\.md -> archive/README\.md$'
has '^info   context/decisions/ \(1 file\) -> decisions/$'
has '^info   context/lessons/ \(1 file\) -> lessons/$'
has '^info   context/dev3/ \(1 file\) -> cells/dev3/$'
has '^info   context/history/ \(1 file\) -> archive/history/$'
has '^info   context/README\.md: removed, '
has '^info   ops/start\.md links into context/ and is not moved: point its links at the new places by hand$'
lacks 'skills/bunker-memory/connector\.md links into'
if [ "$(writes)" = 0 ]; then ok; else bad "the dry run wrote"; fi
run doctor --repo example/coord-demo --fix
rc_is 0
has '^ok   moved 7 files out of context/ in commit c1$'
if moved_layout "$STUB_DIR/files"; then ok; else out=$(cd "$STUB_DIR/files" && find . -type f | sort && cat BUNKER.md); bad "the files after the move are not the layout's"; fi
# One commit: one tree, one commit on the branch's head, the branch moved
# forward only.
if [ "$(grep -c -- '--method' "$STUB_DIR/calls.log")" = 3 ] && grep -q -- '--method PATCH repos/example/coord-demo/git/refs/heads/main' "$STUB_DIR/calls.log"; then ok; else out=$(grep -- '--method' "$STUB_DIR/calls.log"); bad "the move is not one tree, one commit and one ref update"; fi
run doctor --repo example/coord-demo
rc_is 0; has '^# all ok$'; lacks 'old layout|links .*, which does not exist'
moved=$(printf '%s\n' "$out" | sed -e "s|$STUB_DIR|DIR|g" -e 's/synced [^,]*/synced/')
w=$(writes)
run doctor --repo example/coord-demo --fix
if [ "$(writes)" = "$w" ]; then ok; else bad "a second --fix wrote"; fi
has '^# nothing to fix: no write$'
# A moved record is in the shape a new one is: doctor prints the same rows
# for it as for a healthy record that never had the old layout.
fresh doctor-layout-new
name='doctor layout, same as new'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
conn "$REV"
page
run doctor --repo example/coord-demo
if [ "$(printf '%s\n' "$out" | sed -e "s|$STUB_DIR|DIR|g" -e 's/synced [^,]*/synced/')" = "$moved" ]; then ok; else bad "doctor's rows differ from a moved record's: $moved"; fi
# A commit pushed between the read and the move stops it with nothing changed.
fresh doctor-layout-race
name='doctor layout-race'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
conn "$REV"
old_layout "$STUB_DIR/files"
STUB_MOVE_RACE=1 run doctor --repo example/coord-demo --fix
rc_is 3
has '^ask  the move out of context/: moving main to the commit failed \(gh: Update is not a fast forward \(HTTP 422\)\), so nothing changed; run coord doctor --fix again$'
if [ -e "$STUB_DIR/files/context/INDEX.md" ] && [ ! -e "$STUB_DIR/files/BUNKER.md" ]; then ok; else bad "a refused move changed the files"; fi
# A format text with no Revision line is the human's own: nothing moves.
fresh doctor-layout-own-readme
name='doctor layout-own-readme'
printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
conn "$REV"
old_layout "$STUB_DIR/files"
printf '# Our notes on this folder\n' >"$STUB_DIR/files/context/README.md"
run doctor --repo example/coord-demo --fix
rc_is 3
has '^ask  old layout: context/ holds 7 files; .*; nothing moves while the rows below ask$'
has '^ask  context/README\.md'
if [ "$(writes)" = 0 ]; then ok; else bad "a move with an ask wrote"; fi
# The same move in a local record, file for file.
fresh local-layout
name='local layout'
export BUNKER_DB="$STUB_DIR/local-l.db"
old_layout "$STUB_DIR"
run init --local --name l
has 'still in the old layout \(context/INDEX\.md\): run coord doctor --fix once'
if [ ! -e "$STUB_DIR/BUNKER.md" ]; then ok; else bad "init wrote a page beside the old one"; fi
run show BUNKER.md
rc_is 2; has 'still in the old layout \(context/INDEX\.md\): run coord doctor --fix once'
run doctor
rc_is 1
has "^fix +old layout: $STUB_DIR/context/ holds 7 files; --fix moves them to BUNKER\\.md, decisions/, lessons/, cells/ and archive/ and points their links at the new places\$"
has '^info +  context/dev3/ \(1 file\) -> cells/dev3/$'
if [ -e "$STUB_DIR/context/INDEX.md" ] && [ ! -e "$STUB_DIR/BUNKER.md" ]; then ok; else bad "the local dry run changed the files"; fi
run doctor --fix
rc_is 0
has "^ok +moved 7 files out of $STUB_DIR/context\$"
if moved_layout "$STUB_DIR"; then ok; else out=$(cd "$STUB_DIR" && find BUNKER.md decisions lessons cells archive -type f | sort); bad "the local files after the move are not the layout's"; fi
run doctor
rc_is 0; has '^# all ok$'; lacks 'old layout|which does not exist'
moved=$(printf '%s\n' "$out" | sed "s|$STUB_DIR|DIR|g")
run doctor --fix
rc_is 0; has '^# all ok$'; lacks '^ok +moved'
if moved_layout "$STUB_DIR"; then ok; else bad "a second --fix changed the files"; fi
if [ ! -e "$STUB_DIR/calls.log" ]; then ok; else out=$(cat "$STUB_DIR/calls.log"); bad "a local record called gh"; fi
fresh local-layout-new
name='local layout, same as new'
export BUNKER_DB="$STUB_DIR/local-l.db"
run init --local --name l
run doctor
if [ "$(printf '%s\n' "$out" | sed "s|$STUB_DIR|DIR|g")" = "$moved" ]; then ok; else bad "doctor's rows differ from a moved local record's: $moved"; fi
# A record part-way through the move, or with a destination already taken,
# on GitHub and local. Each case writes the old layout into DIR and then
# changes it; the rows name the case, the exit of doctor --fix, a row it
# prints, and whether the result is the moved layout (moved) or nothing
# written (kept).
# half: the move stopped after the page (or the human moved it): the rest of
# the cell's folder still goes under cells/, as the moved page names it.
half() { moved_page >"$1/BUNKER.md"; printf '\n' >>"$1/BUNKER.md"; rm "$1/context/INDEX.md"; }
# same: a destination already holds the same bytes: the old copy goes.
same() { mkdir -p "$1/lessons"; cp "$1/context/lessons/retry.md" "$1/lessons/retry.md"; }
# other: a destination holds other bytes: an ask, nothing moves.
other() { mkdir -p "$1/lessons"; printf 'Our own lesson.\n' >"$1/lessons/retry.md"; }
# twice: two old files bound for one path: an ask, nothing moves.
twice() { mkdir -p "$1/context/archive"; printf '# Our archive\n' >"$1/context/archive/README.md"; }
for where in github local; do
  while IFS='|' read -r case want re result; do
    fresh "layout-$case-$where"
    name="layout $case ($where)"
    if [ "$where" = github ]; then
      d=$STUB_DIR/files
      printf '%s\n' "$HEALTHY" >"$STUB_DIR/labels.json"
      conn "$REV"
      old_layout "$d"
    else
      d=$STUB_DIR
      export BUNKER_DB="$STUB_DIR/local-l.db"
      old_layout "$d"
      run init --local --name l
    fi
    "$case" "$d"
    if [ "$where" = github ]; then run doctor --fix --repo example/coord-demo; else run doctor --fix; fi
    rc_is "$want"
    has "$re"
    if [ "$result" = moved ]; then
      if moved_layout "$d"; then ok; else out=$(cd "$d" && find BUNKER.md decisions lessons cells archive -type f | sort); bad "the files after the move are not the layout's"; fi
    elif [ -e "$d/context/INDEX.md" ] && [ ! -e "$d/BUNKER.md" ] && [ ! -e "$d/cells" ]; then ok; else bad "a move with an ask changed the files"; fi
    unset BUNKER_DB
  done <<'ROWS'
half|0|^info +  context/dev3/ \(1 file\) -> cells/dev3/$|moved
same|0|^info +  context/lessons/retry\.md: removed, lessons/retry\.md already holds the same$|moved
other|3|^ask +lessons/retry\.md already exists with other content than context/lessons/retry\.md would have there|kept
twice|3|^ask +context/ARCHIVE\.md and context/archive/README\.md would both move to archive/README\.md|kept
ROWS
done

# A record not moved yet: context-check says to move it, not to add a page.
fresh context-check-old-layout
name='context-check old layout'
old_layout "$STUB_DIR/files"
run context-check "$STUB_DIR/files"
rc_is 1
has '^error: .*/BUNKER\.md is missing: the record is still in the old layout \(context/INDEX\.md\): run coord doctor --fix once to move it to BUNKER\.md, rather than adding a page$'
lacks 'three section headings'

unset BUNKER_DB

# store and fetch (OPERATE §9, Media; REFERENCE, Writing a file). The files
# are synthetic bytes; every expected note is written out by hand from the
# note form: the Media line (link, type, size), the Source line, the heading,
# the description, and the file shown by its description, titled with its
# sha256.
R=example/coord-demo
export COORD_ACTOR=claude-code@test
mkdir -p "$work/media"
sha_of() { if command -v sha256sum >/dev/null; then sha256sum; else shasum -a 256; fi <"$1" | cut -d' ' -f1; }
# seed_asset TAG NAME FILE [STATE]: FILE's bytes as asset NAME of release
# TAG, in GitHub's state STATE (default uploaded).
seed_asset() {
  sa=$STUB_DIR/releases.json
  [ -e "$sa" ] || echo '[]' >"$sa"
  if ! jq -e --arg t "$1" 'any(.[]; .tag_name == $t)' "$sa" >/dev/null; then
    jq --arg t "$1" --argjson r "$(jq '(map(.id) | max // 6000) + 1' "$sa")" --arg repo "$R" \
      '. + [{id: $r, tag_name: $t, name: $t, assets: [],
             upload_url: "https://uploads.github.com/repos/\($repo)/releases/\($r)/assets{?name,label}"}]' "$sa" >"$sa.new" && mv "$sa.new" "$sa"
  fi
  sa_id=$(jq '[.[].assets[].id] | (max // 8000) + 1' "$sa")
  mkdir -p "$STUB_DIR/assets"; cp "$3" "$STUB_DIR/assets/$sa_id"
  jq --arg t "$1" --arg n "$2" --argjson a "$sa_id" --argjson z "$(wc -c <"$3" | tr -d ' ')" --arg s "sha256:$(sha_of "$3")" --arg repo "$R" --arg st "${4:-uploaded}" \
    'map(if .tag_name == $t then .assets += [{id: $a, name: $n, size: $z, digest: $s, state: $st,
       browser_download_url: "https://github.com/\($repo)/releases/download/\($t)/\($n)"}] else . end)' "$sa" >"$sa.new" && mv "$sa.new" "$sa"
}
# add_comment ID BODY: a comment on #104.
add_comment() {
  jq --arg r "$R" --argjson id "$1" --arg b "$2" '. + [{id: $id, issue_url: "https://api.github.com/repos/\($r)/issues/104",
       user: {login: "shared-account"}, created_at: "2026-10-31T00:00:00Z", updated_at: "2026-10-31T00:00:00Z", body: $b}]' \
    "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
}
# asset_of TAG NAME: the id of asset NAME of release TAG, or nothing.
asset_of() { jq -r --arg t "$1" --arg n "$2" '.[] | select(.tag_name == $t) | .assets[] | select(.name == $n) | .id' "$STUB_DIR/releases.json" 2>/dev/null; }
# all_assets: how many assets all releases hold.
all_assets() { if [ -f "$STUB_DIR/releases.json" ]; then jq '[.[].assets[]] | length' "$STUB_DIR/releases.json"; else echo 0; fi; }
png="$work/media/chart.png"
printf '\211PNG\r\n\032\nsynthetic chart bytes\000\377\001' >"$png"
psha=$(sha_of "$png")
psize=$(wc -c <"$png" | tr -d ' ')
prel=media-${psha:0:1}
plink="https://github.com/$R/releases/download/$prel/$psha.png"
desc=$(body media-desc 'A bar chart of three synthetic values.
')
comment_id() { printf '%s\n' "$out" | sed -n 's/^posted note on #[0-9]*: comment \([0-9]*\)$/\1/p'; }
last_body() { jq -r 'max_by(.id) | .body' "$STUB_DIR/comments.json"; }
trimmed() { last_body | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}'; }
# uploads_gone: an upload was sent from a file, and no file it was sent from is left.
uploads_gone() {
  [ -s "$STUB_DIR/upload-inputs" ] || return 1
  while IFS= read -r p; do [ ! -e "$p" ] || return 1; done <"$STUB_DIR/upload-inputs"
}

# An image is kept as an asset of the release of its first hex digit, made
# published and not latest when missing, and shown in its note by its
# description.
fresh store-image
run store 104 "$png" --source 'synthetic test image' --body-file "$desc" --type image/png --repo $R
rc_is 0; has "^created release $prel in $R$"
aid=$(asset_of "$prel" "$psha.png")
if [ -n "$aid" ] && cmp -s "$png" "$STUB_DIR/assets/$aid"; then ok; else bad "no asset $psha.png of $prel with the file's bytes"; fi
if uploads_gone; then ok; else bad "the file the upload was sent from is left: $(cat "$STUB_DIR/upload-inputs" 2>/dev/null)"; fi
if jq -e --arg t "$prel" '[.[] | select(.tag_name == $t)] | length == 1 and .[0].make_latest == "false" and (.[0].draft // false) == false' "$STUB_DIR/releases.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/releases.json"); bad "the release is not one, published and never latest"; fi
if [ ! -e "$STUB_DIR/files/media" ] && ! jq -e 'any(.[]; .tag_name == "media")' "$STUB_DIR/releases.json" >/dev/null; then ok; else bad "a new file went to media/ or release media"; fi
want="<!-- coord:v1 kind=note -->
Actor: claude-code@test
Media: [$psha.png]($plink) (image/png, $psize bytes)
Source: synthetic test image

## chart.png

A bar chart of three synthetic values.

![A bar chart of three synthetic values.]($plink \"sha256:$psha\")"
if [ "$(trimmed)" = "$want" ]; then ok; else bad "the note is not the form: $(last_body)"; fi
stored=$(comment_id)
# A rerun finds the file and the note and writes nothing.
before=$(writes)
run store 104 "$png" --source 'synthetic test image' --body-file "$desc" --type image/png --repo $R
rc_is 0; has "already an asset of release $prel"; has "already on #104: comment $stored"
if [ "$(writes)" = "$before" ]; then ok; else bad "a rerun wrote"; fi
# The same file on another Issue: the asset stands, one more note.
run store 105 "$png" --source 'synthetic test image' --body-file "$desc" --type image/png --repo $R
rc_is 0
if [ "$(grep -c 'uploads\.github\.com' "$STUB_DIR/calls.log")" = 1 ] && [ "$(posts)" = 2 ]; then ok; else bad "expected one upload and two notes"; fi

# fetch saves a kept file, once although the note links it twice, and a
# rerun finds it saved; --out is made when missing, once there is a file.
for w in 999999 0000000000000000000000000000000000000000000000000000000000000000; do
  run fetch "$w" --out "$work/got-image" --repo $R
  if [ "$rc" != 0 ] && [ ! -e "$work/got-image" ]; then ok; else bad "a failed fetch made --out"; fi
done
# A saved file gets the mode of any new file, not that of a private scratch file.
mask=$(umask); umask 022
run fetch "$stored" --out "$work/got-image" --repo $R
umask "$mask"
rc_is 0
if [ -n "$(find "$work/got-image/$psha.png" -perm 644)" ]; then ok; else bad "the saved file is not mode 644 under umask 022"; fi
has "^saved $work/got-image/$psha.png \($psize bytes, sha256 $psha\) from release asset $prel/$psha.png$"
if [ "$(printf '%s\n' "$out" | grep -c '^saved ')" = 1 ] && cmp -s "$png" "$work/got-image/$psha.png"; then ok; else bad "expected the file saved once"; fi
run fetch "$stored" --out "$work/got-image" --repo $R
rc_is 0; has "^already saved $work/got-image/$psha.png"
# A file in DIR with other content under that name is left as it is.
mkdir -p "$work/got-other"; printf 'other\n' >"$work/got-other/$psha.png"
run fetch "$stored" --out "$work/got-other" --repo $R
rc_is 1; has 'already exists with other content'
if [ "$(cat "$work/got-other/$psha.png")" = other ]; then ok; else bad "the other file was replaced"; fi
# An asset that does not hash to its name is not used, and with no other
# copy (the cache cleared) the file is reported missing.
printf 'tampered' >>"$STUB_DIR/assets/$aid"
rm -rf "$STUB_DIR/cache/files"
mkdir -p "$work/got-tampered"
run fetch "$stored" --out "$work/got-tampered" --repo $R
rc_is 1; has "^coord: release asset $prel/$psha.png hashes to [0-9a-f]{64}, not $psha; not used$"
has "^coord: no store gives \"$psha.png\" \(sha256 $psha\); its description stands for it$"
if [ "$(printf '%s\n' "$out" | grep -c 'not used$')" = 1 ]; then ok; else bad "the same bytes were read twice"; fi
if [ -z "$(ls -A "$work/got-tampered")" ]; then ok; else bad "a file that failed its hash was left in DIR"; fi

# Any other type is a link, never shown; its type is read from the file, and
# its description, made one line with its brackets escaped, is the link's text.
fresh store-pdf
pdf="$work/media/report.pdf"
printf '%%PDF-1.4\n%%synthetic\n1 0 obj << >> endobj\ntrailer << >>\n%%%%EOF\n' >"$pdf"
dsha=$(sha_of "$pdf")
dlink="https://github.com/$R/releases/download/media-${dsha:0:1}/$dsha.pdf"
ddesc=$(body media-ddesc 'A report [draft]
of two pages.
')
if command -v file >/dev/null; then
  run store 104 "$pdf" --source 'synthetic report' --body-file "$ddesc" --key 'Synthetic report' --repo $R
  rc_is 0
  want="<!-- coord:v1 kind=note -->
Actor: claude-code@test
Media: [$dsha.pdf]($dlink) (application/pdf, $(wc -c <"$pdf" | tr -d ' ') bytes)
Source: synthetic report

## Synthetic report

A report [draft]
of two pages.

[A report \\[draft\\] of two pages.]($dlink \"sha256:$dsha\")"
  if [ "$(trimmed)" = "$want" ]; then ok; else bad "the note is not the form: $(last_body)"; fi
else
  echo 'SKIP store-pdf: no file command here'
fi

# The same bytes kept before, in any store a reader asks, are linked where
# they are and not sent again: a commit under media/, an asset of release
# media, and an asset of the digit's release under another extension.
for row in "repo-media|$psha.jpg|https://github.com/$R/blob/main/media/$psha.jpg?raw=true" \
  "release-media|$psha.bin|https://github.com/$R/releases/download/media/$psha.bin" \
  "digit-release|$psha.jpeg|https://github.com/$R/releases/download/$prel/$psha.jpeg"; do
  IFS='|' read -r case n link <<<"$row"
  fresh "store-reuse-$case"
  name="store reuse $case"
  case "$case" in
    repo-media) mkdir -p "$STUB_DIR/files/media"; cp "$png" "$STUB_DIR/files/media/$n" ;;
    release-media) seed_asset media "$n" "$png" ;;
    digit-release) seed_asset "$prel" "$n" "$png" ;;
  esac
  run store 104 "$png" --source 'synthetic' --body-file "$desc" --type image/png --repo $R
  rc_is 0; has 'already'
  if [ "$(writes)" = 1 ] && [ "$(all_assets)" -le 1 ]; then ok; else bad "expected only the note written, got $(writes) writes"; fi
  if last_body | grep -qxF "![A bar chart of three synthetic values.]($link \"sha256:$psha\")"; then ok; else bad "the note does not link the copy kept before: $(last_body)"; fi
done

# A store that fails or is not recorded as sent stops the command, and no
# note is posted: the upload refused by the token, an asset stored with other
# bytes, other bytes of the same size already under the file's name (GitHub's
# digest tells them apart), an asset of that name GitHub lists as not
# uploaded (an upload that broke off), and a release GitHub does not make (a
# repository with no commit).
for row in "upload-refused|STUB_UPLOAD_FAIL=1|GitHub did not take $psha.png as an asset of release $prel" \
  "upload-mangled|STUB_UPLOAD_MANGLE=1|release asset $psha.png is not recorded as the bytes sent" \
  "name-taken|STUB_NONE=1|release asset $psha.png is not recorded as the bytes sent" \
  "not-uploaded|STUB_NONE=1|asset $psha.png of release $prel holds no file: GitHub lists it as starter, not uploaded" \
  "no-release|STUB_EMPTY=1|cannot create release $prel"; do
  IFS='|' read -r case env msg <<<"$row"
  fresh "store-$case"
  name="store $case"
  case "$case" in
    name-taken) head -c "$psize" /dev/zero | tr '\0' x >"$work/media/other"; seed_asset "$prel" "$psha.png" "$work/media/other" ;;
    not-uploaded) seed_asset "$prel" "$psha.png" "$png" starter ;;
  esac
  env "$env" "$coord" store 104 "$png" --source 'synthetic' --body-file "$desc" --type image/png --repo $R >"$work/out" 2>&1; rc=$?; out=$(cat "$work/out")
  rc_is 1; has "$msg"; has 'nothing written$'
  if [ "$(posts)" = 0 ]; then ok; else bad "a note was posted"; fi
  case "$case" in
    upload-*) if uploads_gone; then ok; else bad "the file the upload was sent from is left"; fi ;;
  esac
done

# Another writer that came first is read again, not fought: the release made
# just before ours, and the same asset uploaded just before ours.
for row in "release-race|STUB_RELEASE_RACE=1|release $prel in $R was created by another writer" \
  "upload-race|STUB_UPLOAD_RACE=1|uploaded by another writer"; do
  IFS='|' read -r case env msg <<<"$row"
  fresh "store-$case"
  name="store $case"
  env "$env" "$coord" store 104 "$png" --source 'synthetic' --body-file "$desc" --type image/png --repo $R >"$work/out" 2>&1; rc=$?; out=$(cat "$work/out")
  rc_is 0; has "$msg"
  if [ "$(jq --arg t "$prel" '[.[] | select(.tag_name == $t)] | length' "$STUB_DIR/releases.json")" = 1 ] &&
    [ "$(all_assets)" = 1 ] && [ "$(posts)" = 1 ] && last_body | grep -qF "($plink \"sha256:$psha\")"; then ok; else out=$(cat "$STUB_DIR/releases.json"); bad "expected one release, one asset and one note linking it"; fi
done

# store refuses before any write: no source, no description, a blank one,
# a missing file, and a public repository.
blank=$(body media-blank '

')
for row in "no-source||--body-file $desc|needs --source" \
  "no-description|--source s||needs --body-file" \
  "blank|--source s|--body-file $blank|is empty" \
  "two-line-source|||must be one line"; do
  IFS='|' read -r case src bf msg <<<"$row"
  fresh "store-refuse-$case"
  name="store refuse $case"
  if [ "$case" = two-line-source ]; then
    run store 104 "$png" --source "$(printf 'x\ny')" --body-file "$desc" --repo $R
  else
    # shellcheck disable=SC2086 # option words
    run store 104 "$png" $src $bf --repo $R
  fi
  rc_is 2; has "$msg"
  if [ "$(writes)" = 0 ]; then ok; else bad "it wrote"; fi
done
# A mention in the source or the heading could start a GitHub App's work,
# as in any other note.
for row in "mention-source|--source|made by @octo-app|--source mentions @octo-app" \
  "mention-key|--key|shot for @octo-app|--key mentions @octo-app"; do
  IFS='|' read -r case opt val msg <<<"$row"
  fresh "store-refuse-$case"
  name="store refuse $case"
  if [ "$opt" = --source ]; then
    run store 104 "$png" --source "$val" --body-file "$desc" --repo $R
  else
    run store 104 "$png" --source s --key "$val" --body-file "$desc" --repo $R
  fi
  rc_is 2; has "$msg"
  if [ "$(writes)" = 0 ]; then ok; else bad "it wrote"; fi
done
fresh store-refuse-missing
run store 104 "$work/media/none.png" --source s --body-file "$desc" --repo $R
rc_is 2; has 'is not a file that can be read'
fresh store-refuse-public
STUB_PUBLIC=1 run store 104 "$png" --source s --body-file "$desc" --repo $R
rc_is 2; has 'is public'
if [ "$(writes)" = 0 ]; then ok; else bad "it wrote to a public repository"; fi

# A link to another repository is never read: untitled, it is no file, and a
# comment that shows no file says so.
fresh fetch-other-repo
jq --arg r "$R" --arg s "$psha" \
  '. + [{id: 7003, issue_url: "https://api.github.com/repos/\($r)/issues/104", user: {login: "shared-account"},
         created_at: "2026-10-31T00:00:00Z", updated_at: "2026-10-31T00:00:00Z",
         body: "See [x](https://github.com/other/place/blob/main/media/\($s).png) and https://github.com/\($r)/blob/main/media/\($s).png, a bare URL.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
mkdir -p "$work/got-other"
run fetch 7003 --out "$work/got-other" --repo $R
rc_is 1; has '^coord: comment 7003 shows no file$'
if grep -q 'other/place' "$STUB_DIR/calls.log"; then bad "another repository was read"; else ok; fi
# GitHub serves a release asset through a signed redirect: a network error
# that quotes that URL does not print its signature, and leaves no file.
fresh fetch-asset-netfail
run store 104 "$png" --source 'synthetic' --body-file "$desc" --type image/png --repo $R
rc_is 0
sid=$(comment_id)
mkdir -p "$work/got-fail"
STUB_NET_FAIL=1 run fetch "$sid" --out "$work/got-fail" --repo $R
rc_is 1; has 'X-Amz-Signature=…'; lacks 'SECRETSIG|SECRETCRED'
# The file may be there: the last line says a place could not be read, not
# that no store gives it.
has '^coord: 1 of the places to look could not be read, and no other gives .*; fetch it again later$'; lacks '^coord: no store gives'
if [ -z "$(ls -A "$work/got-fail")" ]; then ok; else bad "a failed fetch left a file: $(ls -A "$work/got-fail")"; fi

# A file kept under media/ before the release assets, on a default branch whose
# name has a slash (and another branch that starts it), is linked where it is
# and read back by fetch; a link with a character no ref or path of coord
# store has is not followed, and its file is found by hash.
fresh store-slash-branch
export STUB_REPO_JSON='{"default_branch": "release/v1"}' STUB_BRANCHES='main release release/v1'
mkdir -p "$STUB_DIR/files/media"; cp "$png" "$STUB_DIR/files/media/$psha.png"
run store 104 "$png" --source synthetic --body-file "$desc" --type image/png --repo $R
rc_is 0
if last_body | grep -qF "https://github.com/$R/blob/release/v1/media/$psha.png"; then ok; else bad "the link does not name the branch: $(last_body)"; fi
mkdir -p "$work/got-slash"
run fetch "$(comment_id)" --out "$work/got-slash" --repo $R
rc_is 0; has "^saved $work/got-slash/$psha.png "
unset STUB_REPO_JSON STUB_BRANCHES
jq --arg r "$R" --arg s "$psha" '. + [{id: 7005, issue_url: "https://api.github.com/repos/\($r)/issues/104", user: {login: "shared-account"},
     created_at: "2026-10-31T00:00:00Z", updated_at: "2026-10-31T00:00:00Z",
     body: "![a](https://github.com/\($r)/blob/main%26x=1/media/a.png \"sha256:\($s)\")\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
rm -rf "$STUB_DIR/cache/files" "$work/got-slash"; mkdir -p "$work/got-slash"
: >"$STUB_DIR/calls.log"
run fetch 7005 --out "$work/got-slash" --repo $R
rc_is 0; has 'did not follow a URL with characters'; has "^saved $work/got-slash/$psha .* from media/$psha.png of $R$"
if grep -q '%26' "$STUB_DIR/calls.log"; then bad "the odd link was read"; else ok; fi


# --file (OPERATE §9, Files in text; REFERENCE, Writing a file): each of the
# commands that write text takes local files the text links, keeps each
# before any text is written, and writes the text with each link to one made
# a file reference: an image shown, any other type linked, by the type coord
# reads, not by the ! the writer typed. The expected text is written out by
# hand.
txt="$work/media/notes.txt"
printf 'synthetic notes, one line\n' >"$txt"
tsha=$(sha_of "$txt")
tlink="https://github.com/$R/releases/download/media-${tsha:0:1}/$tsha.txt"
pref="![A chart.]($plink \"sha256:$psha\")"
tref="[The notes.]($tlink \"sha256:$tsha\")"
# all_text: every Issue body and comment body in the stub's record.
all_text() { jq -r '.[].body // empty' "$STUB_DIR/issues.json" "$STUB_DIR/comments.json"; }
# with_files NAME LINKS: a text that holds LINKS between two lines, for the
# command NAME (a request needs its fields first).
with_files() {
  case "$1" in request) wf_head=$REQ_OK ;; *) wf_head='' ;; esac
  body "file-$1.md" "${wf_head}Before.

$2

After.
"
}
for cmd in note state request result issue-new body-set section-set result-set; do
  for many in one several; do
    fresh "file-$cmd-$many"
    name="--file $cmd $many"
    if [ $many = one ]; then
      f=$(with_files "$cmd" "See [A chart.]($png).")
      want="See $pref."
      set -- --file "$png"
    else
      f=$(with_files "$cmd" "See [A chart.]($png) and ![The notes.]($txt), and the chart again: [A chart.]($png).")
      want="See $pref and $tref, and the chart again: $pref."
      set -- --file "$png" --file "$txt"
    fi
    case "$cmd" in
      note) run note 104 --body-file "$f" "$@" --repo $R ;;
      state) run state 104 needs-decision --key Decide --body-file "$f" "$@" --repo $R ;;
      request) run request 102 --body-file "$f" "$@" --repo $R ;;
      result) run result 102 r02 --status COMPLETE --body-file "$f" "$@" --repo $R ;;
      issue-new) run issue-new --title 'With files' --body-file "$f" "$@" --repo $R ;;
      body-set) run body-set 104 --body-file "$f" "$@" --repo $R ;;
      section-set) run section-set 102 --section 'Human tasks' --body-file "$f" "$@" --repo $R ;;
      result-set) run result-set 102 --body-file "$f" "$@" --repo $R ;;
    esac
    rc_is 0
    # Read whole, then matched: grep -q leaves at an Issue body's match while
    # jq still writes the comments, and under pipefail that SIGPIPE fails it.
    text=$(all_text)
    if grep -qxF "$want" <<<"$text" && ! grep -qF "$work/media/" <<<"$text"; then ok; else bad "the text does not hold the file references: $(grep -F 'chart' <<<"$text" || true)"; fi
    pid=$(asset_of "$prel" "$psha.png")
    if [ -n "$pid" ] && cmp -s "$png" "$STUB_DIR/assets/$pid"; then ok; else bad "the chart is not kept"; fi
    if [ $many = several ]; then
      tid=$(asset_of "media-${tsha:0:1}" "$tsha.txt")
      # The chart linked twice is uploaded once.
      if [ -n "$tid" ] && cmp -s "$txt" "$STUB_DIR/assets/$tid" && [ "$(grep -c 'uploads\.github\.com' "$STUB_DIR/calls.log")" = 2 ]; then ok; else bad "expected two uploads, the notes kept"; fi
    fi
    # Every file is kept before the text is written.
    if awk '/uploads\.github\.com/ { u = NR } /^api --method (POST|PATCH) repos\/[^ ]*\/issues/ && !t { t = NR } END { exit !(u && t && u < t) }' "$STUB_DIR/calls.log"; then ok; else bad "the text was written before a file was kept"; fi
  done
done

# The same bytes under two paths are one file, kept once; each link names it.
fresh file-same-bytes
cp "$png" "$work/media/copy.png"
f=$(body file-same.md "[A chart.]($png) and [The same chart.]($work/media/copy.png)
")
run note 104 --body-file "$f" --file "$png" --file "$work/media/copy.png" --repo $R
rc_is 0
if [ "$(grep -c 'uploads\.github\.com' "$STUB_DIR/calls.log")" = 1 ] && [ "$(all_assets)" = 1 ] &&
  last_body | grep -qxF "$pref and ![The same chart.]($plink \"sha256:$psha\")"; then ok; else bad "the same bytes were not kept once: $(last_body)"; fi

# A file that cannot be kept stops the command, and no text is written.
fresh file-store-fails
f=$(with_files note "[A chart.]($png) and [The notes.]($txt)")
STUB_UPLOAD_FAIL=1 run note 104 --body-file "$f" --file "$png" --file "$txt" --repo $R
rc_is 1; has "^coord: cannot keep --file $png: GitHub did not take $psha.png as an asset of release $prel; .*nothing written$"
if [ "$(posts)" = 0 ] && ! grep -q -- '--method PATCH' "$STUB_DIR/calls.log"; then ok; else bad "text was written after a failed store"; fi

# Another writer that came first, with the release or with the asset, is
# read again and the write goes on.
for race in STUB_RELEASE_RACE STUB_UPLOAD_RACE; do
  fresh "file-retry-$race"
  name="--file retry $race"
  f=$(with_files note "[A chart.]($png)")
  env "$race=1" "$coord" note 104 --body-file "$f" --file "$png" --repo $R >"$work/out" 2>&1; rc=$?; out=$(cat "$work/out")
  rc_is 0
  if [ "$(all_assets)" = 1 ] && [ "$(posts)" = 1 ] && last_body | grep -qxF "$pref"; then ok; else bad "the write did not go on after the refusal: $(last_body)"; fi
done

# A write GitHub cannot take is queued whole, the files' bytes with it: the
# send keeps the files, then writes the text, with the local file gone.
fresh file-queued
run status 104 --repo $R
cp "$png" "$work/media/queued.png"
f=$(with_files note "[A chart.]($work/media/queued.png)")
STUB_OFFLINE=1 run note 104 --body-file "$f" --file "$work/media/queued.png" --repo $R
rc_is 5; has 'queued offline'
if [ "$(writes)" = 0 ]; then ok; else bad "a queued write reached GitHub"; fi
rm "$work/media/queued.png" "$f"
run push --repo $R
rc_is 0; has '^outbox empty$'
pid=$(asset_of "$prel" "$psha.png")
if [ -n "$pid" ] && cmp -s "$png" "$STUB_DIR/assets/$pid" && [ "$(posts)" = 1 ] && last_body | grep -qxF "$pref"; then ok; else bad "the send did not keep the file, then write the text: $(last_body)"; fi
# What a write stored, fetch reads back.
mkdir -p "$work/got-file"
run fetch "$(jq -r 'max_by(.id) | .id' "$STUB_DIR/comments.json")" --out "$work/got-file" --repo $R
rc_is 0
if cmp -s "$png" "$work/got-file/$psha.png"; then ok; else bad "fetch did not read back the file the write kept"; fi

# A queued write is the command with its files' bytes: run again after exit 5
# it is not queued twice, and other bytes under the same path are another
# write, queued behind it and sent with its own file.
fresh file-queued-again
run status 104 --repo $R
cp "$png" "$work/media/q.png"
f=$(with_files note "[A chart.]($work/media/q.png)")
STUB_OFFLINE=1 run note 104 --body-file "$f" --file "$work/media/q.png" --repo $R
rc_is 5
STUB_OFFLINE=1 run note 104 --body-file "$f" --file "$work/media/q.png" --repo $R
rc_is 0; has '^already queued offline: .*; not queued again$'
cp "$txt" "$work/media/q.png"
STUB_OFFLINE=1 run note 104 --body-file "$f" --file "$work/media/q.png" --repo $R
rc_is 5; has 'queued offline'
rm "$work/media/q.png"
run push --repo $R
rc_is 0; has '^outbox empty$'
qsha=$tsha
if [ "$(posts)" = 2 ] && [ "$(all_assets)" = 2 ] && jq -r '.[].body' "$STUB_DIR/comments.json" | grep -qxF "$pref" &&
  jq -r '.[].body' "$STUB_DIR/comments.json" | grep -qF "/media-${qsha:0:1}/$qsha.png \"sha256:$qsha\")"; then ok; else bad "expected two notes, each with its own file: $(jq -r '.[].body' "$STUB_DIR/comments.json")"; fi

# A file kept, then a text GitHub cannot take: the write is queued, and the
# send writes the text once, with the file kept before and not uploaded
# again, the local file gone.
fresh file-post-lost
run status 104 --repo $R
cp "$png" "$work/media/late.png"
f=$(with_files note "[A chart.]($work/media/late.png)")
STUB_OFFLINE=at-post run note 104 --body-file "$f" --file "$work/media/late.png" --repo $R
rc_is 5; has 'queued offline'
# charted: how many comments show the chart.
charted() { jq '[.[] | select(.body | contains("[A chart.]"))] | length' "$STUB_DIR/comments.json"; }
if [ "$(all_assets)" = 1 ] && [ "$(charted)" = 0 ]; then ok; else bad "expected the file kept and no text"; fi
rm "$work/media/late.png" "$f"
run push --repo $R
rc_is 0; has '^outbox empty$'
if [ "$(grep -c 'uploads\.github\.com' "$STUB_DIR/calls.log")" = 1 ] && [ "$(all_assets)" = 1 ] && [ "$(charted)" = 1 ] &&
  last_body | grep -qxF "$pref"; then ok; else bad "the send did not write the text once over the file kept before: $(last_body)"; fi

# A write the record refuses keeps no file, and the same write run again
# keeps none either: a keyed note whose heading the latest comment has with
# another body, and an open Issue with the same title and another body.
fresh file-refused-keeps-none
f=$(with_files note "[A chart.]($png)")
g=$(body file-other.md "[The notes.]($txt)
")
run note 104 --key Chart --body-file "$f" --file "$png" --repo $R
rc_is 0
run note 104 --key Chart --body-file "$f" --file "$png" --repo $R
rc_is 0; has 'already the latest comment'
run note 104 --key Chart --body-file "$g" --file "$txt" --repo $R
rc_is 3
run issue-new --title 'Charted' --body-file "$f" --file "$png" --repo $R
rc_is 0
run issue-new --title 'Charted' --body-file "$f" --file "$png" --repo $R
rc_is 0; has 'already open'
run issue-new --title 'Charted' --body-file "$g" --file "$txt" --repo $R
rc_is 3
if [ "$(grep -c 'uploads\.github\.com' "$STUB_DIR/calls.log")" = 1 ] && [ "$(all_assets)" = 1 ]; then ok; else bad "a refused or repeated write kept a file: $(grep 'uploads' "$STUB_DIR/calls.log")"; fi

# Only the links to a named file change: with no --file a text is written
# byte for byte, and with one, a titled link to the same path (a reference
# already in the record) and a link to another path stay as written.
fresh file-only-named
plain="Before [A chart.]($png) and [titled]($png \"sha256:$psha\") and [elsewhere](./chart.png).
"
f=$(body file-plain.md "$plain")
run note 104 --body-file "$f" --repo $R
rc_is 0
printf '<!-- coord:v1 kind=note -->\nActor: claude-code@test\n\n%s' "$plain" >"$work/want-plain"
if jq -j 'max_by(.id) | .body' "$STUB_DIR/comments.json" | cmp -s - "$work/want-plain" && [ "$(all_assets)" = 0 ]; then ok; else bad "a text with no --file was not written as it was: $(last_body)"; fi
run issue-new --title 'Plain links' --body-file "$f" --repo $R
rc_is 0
if jq -j '.[] | select(.title == "Plain links") | .body' "$STUB_DIR/issues.json" | cmp -s - "$f" && [ "$(all_assets)" = 0 ]; then ok; else bad "an Issue with no --file was not opened with its text as it was"; fi
run note 105 --body-file "$f" --file "$png" --repo $R
rc_is 0
if last_body | grep -qxF "Before $pref and [titled]($png \"sha256:$psha\") and [elsewhere](./chart.png)."; then ok; else bad "a link other than one untitled to the named path changed: $(last_body)"; fi

# Refused before any write: a named file the text does not link, a link to it
# with no description, a path no link can hold (<, >), a file that cannot be read,
# --file on a command that writes no text, no text at all, and a file linked
# only with a title of the writer's.
mkdir -p "$work/media/with space"; cp "$png" "$work/media/with space/c.png"; cp "$png" "$work/media/a<b.png"
for row in "unlinked|is not linked from the text" "no-description|has no description" \
  "bad-path|cannot name a path that holds <, > or a line break" "unreadable|is not a file that can be read" \
  "other-command|unknown option --file" "no-text|needs the text that shows the file" \
  "titled|is linked only with a title, and a titled link is left as written"; do
  IFS='|' read -r case msg <<<"$row"
  fresh "file-refuse-$case"
  name="--file refuse $case"
  bf=$(body file-refuse.md "[A chart.]($png)
")
  case "$case" in
    unlinked) run note 104 --body-file "$bf" --file "$txt" --repo $R ;;
    no-description) run note 104 --body-file "$(body file-empty.md "[ ]($png)
")" --file "$png" --repo $R ;;
    bad-path) run note 104 --body-file "$bf" --file "$work/media/a<b.png" --repo $R ;;
    unreadable) run note 104 --body-file "$(body file-missing.md "[None.]($work/media/none.png)
")" --file "$work/media/none.png" --repo $R ;;
    other-command) run close 104 --file "$png" --repo $R ;;
    no-text) run state 104 waiting --key 'Until 2026-12-01' --file "$png" --repo $R ;;
    titled) run note 104 --body-file "$(body file-titled.md "[A chart.]($png \"mine\")
")" --file "$png" --repo $R ;;
  esac
  rc_is 2; has "$msg"
  if [ "$(writes)" = 0 ]; then ok; else bad "it wrote"; fi
done

# A local record keeps the file in its media/ and links it there.
fresh file-local
export BUNKER_DB="$STUB_DIR/local-f.db"
run init --local --name f
run issue-new --title 'A mission' --body-file "$desc" --label '🎯 mission'
f=$(with_files note "[A chart.]($png)")
run note 1 --body-file "$f" --file "$png"
rc_is 0
if cmp -s "$png" "$STUB_DIR/media/$psha.png"; then ok; else bad "the file is not in the record's media/"; fi
run show '#1' --json
if printf '%s\n' "$out" | grep -qF "![A chart.](media/$psha.png \\\"sha256:$psha\\\")"; then ok; else bad "the note does not link media/"; fi
# A path with a space is kept too, linked as a writer links one: in angle
# brackets, with %20, or as typed.
sp="$work/media/with space/c.png"
f=$(with_files note "[In brackets.](<$sp>) [Escaped.](${sp// /%20}) [As typed.]($sp)")
run note 1 --body-file "$f" --file "$sp"
rc_is 0
run show '#1' --json
if [ "$(printf '%s\n' "$out" | grep -oF "](media/$psha.png \\\"sha256:$psha\\\")" | wc -l)" -eq 4 ] && ! printf '%s' "$out" | grep -qF 'with space'; then ok; else bad "a path with a space was not linked as stored: $out"; fi
# show '#N' previews the decisions under the body's header, then the note
# that set the current state and the newest comment, each once, so an answer
# rests on them and needs no read of each note. A preview keeps heading and
# text within 600 characters, cuts on a line outside a fence, and names the
# command that reads the rest.
cid() { printf '%s\n' "$out" | sed -n 's/^posted note on #[0-9]*: comment \([0-9]*\)$/\1/p'; }
d='\([0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2} \+00:00, (under 1|[0-9]+) min ago\)'
run note 1 --body $'~~~md\n## Example\n~~~\nWe ship on Fridays.\nNever in August.' --key 'Release day' --decided-by 'human in chat' --actor codex@t
run note 1 --body "$(printf 'word %.0s' $(seq 150))" --key 'Long one' --decided-by 'human in chat' --actor codex@t
long=$(cid)
run note 1 --body $'~~~text\n'"$(printf 'x%.0s' $(seq 589))"$'\n~~~\nAfter.' --key 'Fenced' --decided-by 'human in chat' --actor codex@t
fenced=$(cid)
run note 1 --body 'Short.' --key "$(printf 'h%.0s' $(seq 700))" --decided-by 'human in chat' --actor codex@t
longhead=$(cid)
run state 1 needs-decision --key 'Open: name' --body 'Two candidates.' --actor codex@t
run state 1 needs-decision --key 'Open: price' --body 'Monthly or yearly.' --actor codex@t
run show '#1'
sid=$(printf '%s\n' "$out" | sed -n 's/^state: \([0-9]*\) .*/\1/p')
has "^state: [0-9]+ $d: 🙋 Open: price\$"; lacks 'Open: name'
if [ -n "$sid" ] && [ "$(printf '%s\n' "$out" | grep -Ec "^(state|newest comment|  )[: ]*$sid ")" = 1 ]; then ok; else bad "the newest comment, the state note, is not printed once"; fi
run note 1 --body $'Summary: tried a build.\n<!-- kept -->' --actor codex@t
run show '#1'
has '^decisions: 4, oldest first'; has "^  [0-9]+ $d: Release day\$"; has '^    We ship on Fridays\.$'; has '^    Never in August\.$'
has "^  $long $d: Long one\$"; has '^    (word ){117}word wo$'; has "^    … coord show $long reads it whole\$"
has "^  $fenced $d: Fenced\$"; lacks '^    ~~~text$'; lacks 'xxxx'; has "^    … coord show $fenced reads it whole\$"
has "^  $longhead $d: h{600}\$"; has "^    … coord show $longhead reads it whole\$"; lacks '^    Short\.$'
has "^state: $sid $d: 🙋 Open: price\$"; has '^    Monthly or yearly\.$'
has "^newest comment: [0-9]+ $d: Summary: tried a build\.\$"; has '^    <!-- kept -->$'
# A decision that settles the question clears the state: no state line.
run note 1 --body 'Fridays stay.' --key 'Release day' --decided-by 'human in chat' --actor codex@t
rc_is 0; last=$(cid)
run state 1 clear --key 'Price chosen' --actor codex@t
run show '#1'
lacks '^state:'; has "^newest comment: [0-9]+ $d: Price chosen\$"
if [ -n "$last" ] && [ "$(printf '%s\n' "$out" | grep -c '^    Fridays stay\.$')" = 1 ] && printf '%s\n' "$out" | grep -Eq "^  $last $d: Release day\$"; then ok; else bad "the last decision is not printed once"; fi
# body-set with a stale hash keeps and writes nothing: refused, or no change
# when the body already shows the file (here linked at another place).
media() { find "$STUB_DIR/media" -type f | wc -l | tr -d ' '; }
b2=$(with_files body "[The notes.]($txt)"); run body-set 1 --body-file "$b2" --file "$txt" --if-hash 0
rc_is 3; if [ "$(media)" = 1 ]; then ok; else bad "a refused body-set kept its file"; fi
run show '#1'; h=$(printf '%s\n' "$out" | sed -n 's/^--if-hash //p'); run body-set 1 --body-file "$(with_files body "[The notes.](elsewhere/n.txt \"sha256:$tsha\")")" --if-hash "$h"
b2=$(with_files body "[The notes.]($txt)"); run body-set 1 --body-file "$b2" --file "$txt" --if-hash 0
rc_is 0; has 'already reads as written'; if [ "$(media)" = 1 ]; then ok; else bad "a stale body-set kept its file"; fi
if [ ! -e "$STUB_DIR/calls.log" ]; then ok; else bad "a local record called gh"; fi
export BUNKER_DB="$STUB_DIR/cache.db"
# show '#N' of a Mission lists its Tasks, closed ones too, so a reader of
# the Mission reaches a decision a closed Task holds: open ones by number,
# then closed ones, the last changed first; past ten lines the rest are
# numbers on one line. A Task, which has none, gets no list.
fresh mission-tasks
export BUNKER_DB="$STUB_DIR/local-t.db"
run init --local --name t
run issue-new --title 'Export' --body 'Export the list.' --label '🎯 mission' --actor codex@t
for i in 2 3 4 5 6 7 8 9 10 11 12 13; do
  run issue-new --title "Task $i" --body-line 'Do it.' --body-line '' --body-line '## Result' --body-line 'Done.' --parent 1 --actor codex@t
done
for i in 3 2 5; do run close "$i" --actor codex@t; rc_is 0; done
run show '#1'
rc_is 0
want="tasks: 12, 9 open (coord show '#N' reads each):
  #4  -  Task 4
  #6  -  Task 6
  #7  -  Task 7
  #8  -  Task 8
  #9  -  Task 9
  #10  -  Task 10
  #11  -  Task 11
  #12  -  Task 12
  #13  -  Task 13
  #5  closed  Task 5
  and 2 more: #2 #3 (coord items --parent 1 --state all lists them)"
got=$(printf '%s\n' "$out" | sed -n '/^tasks: /,/^  and /p')
if [ "$got" = "$want" ]; then ok; else bad "the Mission's Tasks: $got"; fi
run show '#4'
rc_is 0; lacks '^tasks: '
# find takes a word written as two words for the query's word: the line
# holds every term, so it is not headed as a match on some of them.
run issue-new --title 'Plans' --body 'Decide what to do next.' --actor codex@t
run find todo
rc_is 0; has '^#14  -  Plans$'; has '^    Decide what to do next\.$'; lacks 'no item has every term'
export BUNKER_DB="$STUB_DIR/cache.db"
# fetch reads a file by its hash (OPERATE §9, What is a file; REFERENCE,
# Reading a file), from a comment, an Issue's body ('#N') or one sha256,
# titled or not, and asks the stores in REFERENCE's order: this host's cache,
# the place the link names, release media-<first hex digit>, media/, and
# release media. The fixtures are put where GitHub would list them.
fresh fetch-forms
ff=$work/fetch-forms-out
mkdir -p "$ff/sha" "$ff/comment" "$ff/issue" "$ff/again" "$ff/tampered" "$ff/missing"
printf 'first synthetic file\n' >"$work/media/one.txt"; s1=$(sha_of "$work/media/one.txt")
printf 'second synthetic file\n' >"$work/media/two.png"; s2=$(sha_of "$work/media/two.png")
printf 'third synthetic file\n' >"$work/media/three.pdf"; s3=$(sha_of "$work/media/three.pdf")
seed_asset "media-${s1:0:1}" "$s1.txt" "$work/media/one.txt"
mkdir -p "$STUB_DIR/files/media"; cp "$work/media/two.png" "$STUB_DIR/files/media/$s2.png"
seed_asset media "$s3.pdf" "$work/media/three.pdf"
# One sha256: no link to follow, so the release of its first hex digit.
run fetch "$s1" --out "$ff/sha" --repo $R
rc_is 0; has "^saved $ff/sha/$s1 \(21 bytes, sha256 $s1\) from release asset media-${s1:0:1}/$s1.txt$"
if cmp -s "$work/media/one.txt" "$ff/sha/$s1"; then ok; else bad "the file saved is not the stored one"; fi
# A comment: a titled link to a place outside the record (read from the cache
# the last fetch filled), and an untitled one into media/.
add_comment 7101 "A pasted copy: ![A synthetic text](https://github.com/user-attachments/assets/0d1e \"sha256:$s1\")
And the committed one: [the chart](https://github.com/$R/blob/main/media/$s2.png), named again ![the chart]($(printf 'https://github.com/%s/blob/main/media/%s.png?raw=true' "$R" "$s2"))
"
run fetch 7101 --out "$ff/comment" --repo $R
rc_is 0
has "^saved $ff/comment/$s1 .* from the cache$"
has "^saved $ff/comment/$s2.png \(22 bytes, sha256 $s2\) from media/$s2.png of $R$"
if [ "$(printf '%s\n' "$out" | grep -c '^saved ')" = 2 ]; then ok; else bad "expected two files saved once each"; fi
# An Issue's body: an untitled link to an asset of release media.
jq --arg b "The report: [report](https://github.com/$R/releases/download/media/$s3.pdf)" \
  'map(if .number == 104 then .body = $b else . end)' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
run fetch '#104' --out "$ff/issue" --repo $R
rc_is 0; has "^saved $ff/issue/$s3.pdf .* from release asset media/$s3.pdf$"
if cmp -s "$work/media/three.pdf" "$ff/issue/$s3.pdf"; then ok; else bad "the asset saved is not the stored one"; fi
# A file read from GitHub is kept as cache/files/<sha256> beside the cache,
# and the next read takes it from there without asking GitHub.
if cmp -s "$work/media/two.png" "$STUB_DIR/cache/files/$s2"; then ok; else bad "the fetched file is not kept in cache/files"; fi
: >"$STUB_DIR/calls.log"
run fetch "$s2" --out "$ff/again" --repo $R
rc_is 0; has "^saved $ff/again/$s2 .* from the cache$"
if grep -Eq 'contents/|releases|git/trees' "$STUB_DIR/calls.log"; then bad "a cached file was read from GitHub: $(cat "$STUB_DIR/calls.log")"; else ok; fi
# A copy that does not hash to its hash is reported, not used, and the next
# store gives the file; the cache gets the good bytes back.
printf 'tampered' >>"$STUB_DIR/cache/files/$s2"
run fetch "$s2" --out "$ff/tampered" --repo $R
rc_is 0; has "^coord: the cache hashes to [0-9a-f]{64}, not $s2; not used$"; has "^saved $ff/tampered/$s2 .* from media/$s2.png of $R$"
if cmp -s "$work/media/two.png" "$ff/tampered/$s2" && cmp -s "$work/media/two.png" "$STUB_DIR/cache/files/$s2"; then ok; else bad "the good copy was not saved and cached"; fi
# A file no store gives is named by its description and hash; the others are
# still saved, and the exit code says one was missing.
s4=$(printf 'never stored' | if command -v sha256sum >/dev/null; then sha256sum; else shasum -a 256; fi | cut -d' ' -f1)
add_comment 7102 "[gone](https://github.com/user-attachments/files/9/gone.txt \"sha256:$s4\") and [the report](https://github.com/$R/releases/download/media/$s3.pdf)"
run fetch 7102 --out "$ff/missing" --repo $R
rc_is 1; has "^coord: no store gives \"gone\" \(sha256 $s4\); its description stands for it$"; has "^saved $ff/missing/$s3.pdf "
if [ ! -e "$ff/missing/$s4" ]; then ok; else bad "a missing file was saved"; fi
# Anything but a comment id, '#N' or a sha256 is refused.
run fetch 'not-a-hash' --out "$ff/sha" --repo $R
rc_is 2; has "expected a comment id, '#N'"
# A release's assets are read page by page: the file is the fourth asset, and
# GitHub (here one asset a page) names only the first with the release.
fresh fetch-paged
mkdir -p "$work/got-paged"
for i in 1 2 3; do printf 'filler %s\n' "$i" >"$work/media/filler$i"; seed_asset "media-${s1:0:1}" "$(sha_of "$work/media/filler$i").bin" "$work/media/filler$i"; done
seed_asset "media-${s1:0:1}" "$s1.txt" "$work/media/one.txt"
STUB_PAGE_SIZE=1 run fetch "$s1" --out "$work/got-paged" --repo $R
rc_is 0; has "^saved $work/got-paged/$s1 .* from release asset media-${s1:0:1}/$s1.txt$"
# doctor reports the fetched files on this host.
run doctor --repo $R
has "^info +fetched files: 1 \(21 bytes\) in $STUB_DIR/cache/files; coord doctor --clear-files deletes them"
# Every copy of a hash a release holds is read, in name order, past one
# GitHub lists as not uploaded and one with other bytes.
fresh fetch-release-copies
mkdir -p "$work/got-copies"
printf 'not the first file\n' >"$work/media/bad"
seed_asset "media-${s1:0:1}" "$s1.a" "$work/media/one.txt" starter
seed_asset "media-${s1:0:1}" "$s1.bin" "$work/media/bad"
seed_asset "media-${s1:0:1}" "$s1.txt" "$work/media/one.txt"
run fetch "$s1" --out "$work/got-copies" --repo $R
rc_is 0; has "^coord: release asset media-${s1:0:1}/$s1.bin hashes to $(sha_of "$work/media/bad"), not $s1; not used$"
has "^saved $work/got-copies/$s1 .* from release asset media-${s1:0:1}/$s1.txt$"
if ! printf '%s\n' "$out" | grep -qF "$s1.a"; then ok; else bad "an asset not uploaded was read"; fi
# A file kept in two stores comes from the first in REFERENCE's order:
# media-<first hex digit> before media/, and media/ before release media.
fresh fetch-order
fo=$work/fetch-order-out
mkdir -p "$fo/digit" "$fo/media" "$fo/link" "$fo/twice" "$STUB_DIR/files/media"
seed_asset "media-${s1:0:1}" "$s1.txt" "$work/media/one.txt"; cp "$work/media/one.txt" "$STUB_DIR/files/media/$s1.txt"
run fetch "$s1" --out "$fo/digit" --repo $R
rc_is 0; has "^saved $fo/digit/$s1 .* from release asset media-${s1:0:1}/$s1.txt$"
cp "$work/media/two.png" "$STUB_DIR/files/media/$s2.png"; seed_asset media "$s2.png" "$work/media/two.png"
run fetch "$s2" --out "$fo/media" --repo $R
rc_is 0; has "^saved $fo/media/$s2 .* from media/$s2.png of $R$"
# A titled link names a place no other store has: an asset of another
# release, and a file on a branch other than the default.
seed_asset snapshots report.bin "$work/media/three.pdf"
mkdir -p "$STUB_DIR/files/notes"; printf 'a picture on a branch\n' >"$STUB_DIR/files/notes/pic.png"; s5=$(sha_of "$STUB_DIR/files/notes/pic.png")
add_comment 7201 "[the report](https://github.com/$R/releases/download/snapshots/report.bin \"sha256:$s3\")
![a picture](https://github.com/$R/blob/drafts/notes/pic.png \"sha256:$s5\")
"
STUB_BRANCHES='main drafts' run fetch 7201 --out "$fo/link" --repo $R
rc_is 0
has "^saved $fo/link/$s3 \(21 bytes, sha256 $s3\) from release asset snapshots/report.bin$"
has "^saved $fo/link/$s5 \(22 bytes, sha256 $s5\) from notes/pic.png of $R$"
# media/ may keep the same bytes under two names: they are read in name
# order, and a bad copy is followed by the next.
printf 'tampered\n' >"$STUB_DIR/files/media/$s2"
rm -rf "$STUB_DIR/cache/files"
run fetch "$s2" --out "$fo/twice" --repo $R
rc_is 0; has "^coord: media/$s2 of $R hashes to [0-9a-f]{64}, not $s2; not used$"; has "^saved $fo/twice/$s2 .* from media/$s2.png of $R$"
# A local record reads only its own media/, in the same three forms, and
# keeps no cache; doctor --clear-files deletes the cache's files and nothing
# else, the record's media/ least of all.
fresh fetch-local
lf=$work/fetch-local-out
mkdir -p "$lf/comment" "$lf/issue" "$lf/sha"
export BUNKER_DB="$STUB_DIR/local-f.db"
run init --local
rc_is 0
printf 'local picture bytes' >"$work/lpic.png"; ls1=$(sha_of "$work/lpic.png")
m=$(body lm.md 'Mission body.
')
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
rc_is 0
run store 1 "$work/lpic.png" --source test --body-file "$desc" --type image/png
rc_is 0
lid=$(comment_id)
run fetch "$lid" --out "$lf/comment"
rc_is 0; has "^saved $lf/comment/$ls1.png \(19 bytes, sha256 $ls1\) from media/$ls1.png of the local record$"
lb=$(body lb.md "![the picture](https://example.invalid/pic \"sha256:$ls1\") and [gone](media/$s4.png)
")
run issue-new --title 'A task' --body-file "$lb" --parent 1
rc_is 0
run fetch '#2' --out "$lf/issue"
rc_is 1; has "^saved $lf/issue/$ls1 .* from media/$ls1.png of the local record$"
has "^coord: no store gives \"gone\" \(sha256 $s4\)"
run fetch "$ls1" --out "$lf/sha"
rc_is 0; has "^saved $lf/sha/$ls1 .* from media/$ls1.png of the local record$"
if [ ! -e "$STUB_DIR/calls.log" ] && [ ! -e "$STUB_DIR/cache/files" ]; then ok; else bad "a local record called gh or kept a cache"; fi
mkdir -p "$STUB_DIR/cache/files"
printf 'cached' >"$STUB_DIR/cache/files/$s2"; printf 'keep me' >"$STUB_DIR/cache/files/notes.txt"
run doctor --clear-files
rc_is 0; has "^deleted 1 fetched files \(6 bytes\) from $STUB_DIR/cache/files$"
if [ ! -e "$STUB_DIR/cache/files/$s2" ] && [ -f "$STUB_DIR/cache/files/notes.txt" ] &&
  cmp -s "$work/lpic.png" "$STUB_DIR/media/$ls1.png" && [ -f "$BUNKER_DB" ]; then ok; else bad "--clear-files deleted more or less than the fetched files"; fi
run doctor --clear-files --fix
rc_is 2
unset COORD_ACTOR

# The cache: a read syncs and answers from the cache. An unchanged stream
# is asked with If-None-Match and costs a 304; --no-sync reads the cache
# without asking, so a change on GitHub shows only after the next sync.
fresh cache-read
export COORD_REPO=example/coord-demo
run sync
rc_is 0; has '^synced example/coord-demo into .*cache\.db: 4 items, 24 notes, 0 queued$'
run status 101
want=$out
: >"$STUB_DIR/calls.log"
run status 101
if [ "$out" = "$want" ]; then ok; else bad "a second read differs from the first"; fi
if grep -q '^api -i -H If-None-Match: [^ ]* repos/example/coord-demo/issues?state=all' "$STUB_DIR/calls.log"; then ok; else bad "the Issues listing was not asked conditionally"; fi
jq '. + [{id: 3500, issue_url: "https://api.github.com/repos/example/coord-demo/issues/101", user: {login: "someone"},
     created_at: "2026-02-01T00:00:00Z", updated_at: "2026-02-01T00:00:00Z", body: "A comment made on GitHub.\n"}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
: >"$STUB_DIR/calls.log"
run status 101 --no-sync
if [ "$out" = "$want" ]; then ok; else bad "--no-sync showed a change it did not sync"; fi
if grep -q 'issues' "$STUB_DIR/calls.log"; then bad "--no-sync asked GitHub for the record"; else ok; fi
run status 101
has '^unmarked comments: 1002 3500$'
# Within the reuse window a read takes the last sync, except after a write:
# a read right after one shows it.
: >"$STUB_DIR/calls.log"
BUNKER_SYNC_REUSE=60 run status 101
if grep -q 'issues' "$STUB_DIR/calls.log"; then bad "a sync within the reuse window was not reused"; else ok; fi
f=$(body reuse.md 'Seen at once.')
BUNKER_SYNC_REUSE=60 run note 101 --body-file "$f" --actor codex@server
BUNKER_SYNC_REUSE=60 run status 101
has '^unmarked comments: 1002 3500$'; has '^notes without a Run: 1017 3501$'
# A state's label is GitHub's: a write makes the next read sync, reuse or not.
BUNKER_SYNC_REUSE=60 run state 101 waiting --key 'Waiting: review / 2026-12-01' --actor codex@server
BUNKER_SYNC_REUSE=60 run items --turn waiting
if [ "$out" = '#101  waiting  Legacy marker shapes' ]; then ok; else bad "a read after a write reused the sync before it: $out"; fi
run version
rc_is 0; has '^coord [0-9][0-9.]* \(schema 1, derived 5\)$'

# The visibility check (store spec §7, §11): a read the cache serves without
# a sync makes no call at all. The sync makes the one visibility GET and
# stores the name and visibility, which a no-sync read judges, warning as
# the live check does; the author marks take the login stored under the
# token's key (below).
repo_gets() { grep -c '^api repos/example/[a-z-]*$' "$STUB_DIR/calls.log" || true; }
fresh cache-no-call
export COORD_REPO=example/coord-demo STUB_USER=someone
: >"$STUB_DIR/calls.log"
run status 101
want=$out
if [ "$(repo_gets)" = 1 ]; then ok; else bad "a syncing read made $(repo_gets) visibility GETs"; fi
has 'author:shared-account'
for c in 'status 101 --no-sync' 'show 1011 --no-sync' 'turn --no-sync' 'items --no-sync' 'find marker --no-sync' \
  'digest --no-sync' 'next-id 101 --no-sync' 'export --no-sync' 'show 1011' 'turn'; do
  : >"$STUB_DIR/calls.log"
  # shellcheck disable=SC2086 # $c is a command line
  STUB_OFFLINE=1 BUNKER_SYNC_REUSE=60 run $c
  rc_is 0
  # gh auth token answers from gh's configuration, not from GitHub.
  if grep -qv '^auth token$' "$STUB_DIR/calls.log"; then bad "coord $c called GitHub: $(tr '\n' ' ' <"$STUB_DIR/calls.log")"; else ok; fi
  lacks 'warning'
done
STUB_OFFLINE=1 run status 101 --no-sync
if [ "$out" = "$want" ]; then ok; else bad "a no-sync read differs from the synced one"; fi
# Public, then private again: a no-sync read warns from what the last sync saw.
export STUB_PUBLIC=1
run status 101
has '^coord: warning: example/coord-demo is public: anyone can read this record'
STUB_OFFLINE=1 run status 101 --no-sync
rc_is 0; has '^coord: warning: example/coord-demo is public: anyone can read this record'
COORD_ALLOW_PUBLIC=example/coord-demo STUB_OFFLINE=1 run status 101 --no-sync
lacks 'warning'
unset STUB_PUBLIC
STUB_OFFLINE=1 run turn --no-sync
has 'is public'
run turn
lacks 'warning'
STUB_OFFLINE=1 run turn --no-sync
lacks 'warning'
# A renamed repository's old name: the same warning, from the stored name.
export STUB_OLD_NAME=example/old-demo
unset COORD_REPO
export BUNKER_DB="$STUB_DIR/old.db"
run find marker --repo example/old-demo
has '^coord: warning: example/old-demo \(from --repo\) was renamed or moved to example/coord-demo; pass --repo example/coord-demo$'
STUB_OFFLINE=1 run find marker --repo example/old-demo --no-sync
rc_is 0; has '^coord: warning: example/old-demo \(from --repo\) was renamed or moved to example/coord-demo; pass --repo example/coord-demo$'
# Through Codex's find tool, a warning before a miss keeps the warning and
# gets no 🐾 rule: nothing was read.
out=$(printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"find","arguments":{"query":"zzzq"}}}' | STUB_OFFLINE=1 COORD_REPO=example/old-demo "$coord" mcp)
t=$(printf '%s' "$out" | jq -r '.result.content[0].text')
if printf '%s\n' "$t" | grep -q '^coord: warning: ' && printf '%s\n' "$t" | grep -q '^nothing matches$' && ! printf '%s\n' "$t" | grep -q '🐾'; then ok; else bad "mcp find: a warning and a miss: $t"; fi
unset STUB_OLD_NAME
# A cache that stored nothing (as one from 0.12.0) warns about nothing until
# its next sync stores the values; the next sync makes the one GET as before.
export BUNKER_DB="$STUB_DIR/bare.db" COORD_REPO=example/coord-demo STUB_PUBLIC=1
STUB_REPO_JSON='{"full_name": null}' run sync
rc_is 0
STUB_OFFLINE=1 run status 101 --no-sync
rc_is 0; lacks 'is public'
: >"$STUB_DIR/calls.log"
run status 101
has 'is public'
if [ "$(repo_gets)" = 1 ]; then ok; else bad "the sync after an upgrade made $(repo_gets) visibility GETs"; fi
STUB_OFFLINE=1 run status 101 --no-sync
has 'is public'
# coord sync (and so init --github) stores them as a syncing read does.
export BUNKER_DB="$STUB_DIR/synced.db"
run sync
rc_is 0
STUB_OFFLINE=1 run status 101 --no-sync
rc_is 0; has 'is public'
# A cache that holds another repository serves nothing: the read checks live.
export BUNKER_DB="$STUB_DIR/cache.db"
: >"$STUB_DIR/calls.log"
run status 101 --repo example/other-demo --no-sync
has 'holds another repository; reading example/other-demo from GitHub without a cache'
if [ "$(repo_gets)" = 1 ]; then ok; else bad "a read past another repository's cache made $(repo_gets) visibility GETs"; fi
# A cache file that never synced (its first read was offline) holds no
# record, so a no-sync read reads GitHub, and checks it live.
export BUNKER_DB="$STUB_DIR/unsynced.db"
STUB_OFFLINE=1 run status 101
: >"$STUB_DIR/calls.log"
run status 101 --no-sync
rc_is 0; has 'is public'
if [ "$(repo_gets)" = 1 ]; then ok; else bad "a no-sync read of an unsynced cache made $(repo_gets) visibility GETs"; fi
unset STUB_PUBLIC STUB_USER
# Commands that reach GitHub keep the live check: sync, push, fetch and the
# writes each make the visibility GET whatever the cache stored.
for c in 'sync' 'push' 'fetch 1011 --out .' 'note 104 --key Live --actor codex@server --body-file'; do
  : >"$STUB_DIR/calls.log"
  case $c in note*) f=$(body live.md 'Live.'); c="$c $f" ;; esac
  # shellcheck disable=SC2086 # $c is a command line
  STUB_PUBLIC=1 run $c
  if [ "$(repo_gets)" = 1 ]; then ok; else bad "coord $c made $(repo_gets) visibility GETs"; fi
done
rc_is 2; has 'is public, and coord writes only to a private repository'
# A first read with no cache checks before the cache file is made: the
# default repository that does not exist stops it, and leaves no file.
unset COORD_REPO
export BUNKER_DB="$STUB_DIR/none.db"
run status 101
rc_is 2; has 'shared-account/bunker-memory \(the default\) does not exist or cannot be read'
if [ -e "$BUNKER_DB" ]; then bad "a read of a missing default made a cache file"; else ok; fi
export COORD_REPO=example/coord-demo

# A read that syncs a cache which synced before checks the repository
# beside the sync, and coord claims and the digest read the claims beside
# the check; the check is judged first. A public or renamed repository warns
# before the read prints anything, and one that is gone stops the read with
# that alone, as when the check ran first.
first_is() { if [ "$(printf '%s\n' "$out" | head -n 1)" = "$1" ]; then ok; else bad "expected first line: $1"; fi; }
fresh check-beside
export COORD_REPO=example/coord-demo
for c in 'status 101' 'claims' 'lead-digest --brief'; do
  run status 101
  # shellcheck disable=SC2086 # $c is a command line
  STUB_PUBLIC=1 run $c
  rc_is 0; first_is "coord: warning: example/coord-demo is public: anyone can read this record and add Issues and comments to it (https://github.com/masatohoshino/bunker/blob/main/SECURITY.md)"
done
export BUNKER_DB="$STUB_DIR/old.db" STUB_OLD_NAME=example/old-demo COORD_REPO=example/old-demo
for c in 'status 101' 'claims' 'lead-digest --brief'; do
  run status 101
  # shellcheck disable=SC2086
  run $c
  rc_is 0; first_is 'coord: warning: example/old-demo (from COORD_REPO) was renamed or moved to example/coord-demo; set COORD_REPO=example/coord-demo'
done
unset STUB_OLD_NAME
export BUNKER_DB="$STUB_DIR/cache.db" COORD_REPO=example/coord-demo
run status 101
: >"$STUB_DIR/norepo"
# (lead-digest exits 1 on a named repository, as the bash one did.)
for c in 'status 101|2' 'claims|2' 'lead-digest --brief|1'; do
  # shellcheck disable=SC2086
  run ${c%|*}
  rc_is "${c#*|}"
  if [ "$out" = 'coord: example/coord-demo does not exist or cannot be read: create it (ask your agent to set up Bunker memory) or check the name; nothing written' ]; then ok; else bad "coord ${c%|*} of a repository that is gone"; fi
done
unset COORD_REPO

# The token's login is remembered under a key of gh auth token, which answers
# without GitHub: the same token asks GitHub nothing for the default
# repository's name or the author marks; another token, an App token or no
# token asks gh api user again. The token itself is stored nowhere.
users() { grep -c '^api user$' "$STUB_DIR/calls.log" || true; }
fresh token-login
echo shared-account/bunker-memory >"$STUB_DIR/repo"
unset COORD_REPO
export BUNKER_SYNC_REUSE=60
run status 101
rc_is 0; has '^r01 '
: >"$STUB_DIR/calls.log"
STUB_OFFLINE=1 run status 101 --no-sync
rc_is 0; lacks 'source marks|warning'
if grep -qv '^auth token$' "$STUB_DIR/calls.log"; then bad "the same token reached GitHub: $(tr '\n' ' ' <"$STUB_DIR/calls.log")"; else ok; fi
# Another token (gh auth switch): one gh api user, and that user's marks.
export COORD_REPO=shared-account/bunker-memory STUB_USER=someone
: >"$STUB_DIR/calls.log"
run status 101 --no-sync
rc_is 0; has 'source marks, check on GitHub: 1001\[author:shared-account\]'
if [ "$(users)" = 1 ]; then ok; else bad "a new token made $(users) gh api user calls"; fi
: >"$STUB_DIR/calls.log"
STUB_OFFLINE=1 run status 101 --no-sync
rc_is 0; has '1001\[author:shared-account\]'
if [ "$(users)" = 0 ]; then ok; else bad "the new token's login was not remembered"; fi
# An App token has no user: the warning, not another token's login.
STUB_USER_FAIL=1 run status 101 --no-sync
rc_is 0; has 'cannot read the token.s user \(gh api user\), so comment authors are not marked'
lacks 'source marks'
# No token: gh api user, every time.
: >"$STUB_DIR/calls.log"
STUB_NO_TOKEN=1 run status 101 --no-sync
rc_is 0; has '1001\[author:shared-account\]'
if [ "$(users)" = 1 ]; then ok; else bad "no token made $(users) gh api user calls"; fi
if grep -rqa 'gho_stub-token' "$STUB_DIR"; then bad "the token was stored"; else ok; fi
# With no BUNKER_DB, the default repository's name comes from the caches in
# the bunker directory.
unset COORD_REPO STUB_USER BUNKER_DB
d="$STUB_DIR/b"
mkdir -p "$d"
ln -s "$BUNKER_DIR/bin" "$d/bin"
BUNKER_DIR=$d run status 101
rc_is 0; has '^r01 '
if [ -e "$d/github-shared-account-bunker-memory.db" ]; then ok; else bad "no cache in the bunker directory"; fi
: >"$STUB_DIR/calls.log"
BUNKER_DIR=$d STUB_OFFLINE=1 run turn --no-sync
rc_is 0; lacks 'warning'
if grep -qv '^auth token$' "$STUB_DIR/calls.log"; then bad "the default name reached GitHub: $(tr '\n' ' ' <"$STUB_DIR/calls.log")"; else ok; fi
# session-start, which a hook runs in every session, prints one short line
# when this machine keeps a record, the same for a GitHub cache and a local
# record, and nothing with none or when BUNKER_DB names a missing file; it
# reaches no network.
: >"$STUB_DIR/calls.log"
BUNKER_DIR=$d STUB_OFFLINE=1 run session-start
start=$out
if [ "$rc" = 0 ] && [ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] && [ "${#out}" -gt 0 ] && [ "${#out}" -le 700 ] && [ ! -s "$STUB_DIR/calls.log" ]; then ok; else bad "session-start with a GitHub cache: expected one line, no gh call"; fi
e="$STUB_DIR/e"
mkdir -p "$e"
ln -s "$BUNKER_DIR/bin" "$e/bin"
for dir in "$e" "$d"; do
  db=; [ "$dir" = "$d" ] && db="$e/missing.db"
  BUNKER_DIR=$dir BUNKER_DB=$db run session-start
  if [ "$rc" = 0 ] && [ -z "$out" ]; then ok; else bad "session-start with no record (BUNKER_DB='$db'): expected nothing"; fi
done
BUNKER_DIR=$e run init --local
BUNKER_DIR=$e run session-start
if [ "$out" = "$start" ]; then ok; else bad "session-start: a local record and a GitHub cache print different lines"; fi
export COORD_REPO=example/coord-demo BUNKER_DB="$STUB_DIR/cache.db" BUNKER_SYNC_REUSE=0

# A listing of several pages reads the same as one page.
fresh cache-paged
export STUB_PAGE_SIZE=2
run status 101
paged=$out
if grep -q 'page=2' "$STUB_DIR/calls.log"; then ok; else bad "the second page was not read"; fi
unset STUB_PAGE_SIZE
rm -f "$BUNKER_DB"*
run status 101
if [ "$out" = "$paged" ]; then ok; else bad "the paged read differs: $paged"; fi

# A paged stream that fails between pages leaves its mark where it was: the
# next sync asks for the whole listing again, not for what changed since.
fresh cache-paged-fail
for n in 101 102 103 104; do edit_issue "$n" ".updated_at = \"2026-02-01T10:0$((n - 100)):00Z\""; done
export STUB_PAGE_SIZE=2 STUB_FAIL_PAGE=2
run sync
rc_is 2
unset STUB_FAIL_PAGE
: >"$STUB_DIR/calls.log"
run sync
rc_is 0
unset STUB_PAGE_SIZE
if grep -q 'since=' "$STUB_DIR/calls.log"; then bad "a stream that failed on its second page moved its mark: $(grep 'since=' "$STUB_DIR/calls.log")"; else ok; fi

# GitHub out of reach: a synced cache answers with a warning; a cache that
# never synced fails as a read of GitHub does.
fresh cache-offline-read
run status 101
want=$out
STUB_OFFLINE=1 run status 101
rc_is 0; has '^coord: warning: GitHub cannot be reached; reading the cache as of 20[0-9-]{8} [0-9:]{5} \+00:00, [0-9a-z ]+ ago$'
if [ "$(printf '%s\n' "$out" | grep -v '^coord: warning')" = "$want" ]; then ok; else bad "the offline read differs from the synced one"; fi
rm -f "$BUNKER_DB"*
STUB_OFFLINE=1 run status 101
rc_is 2; has 'cannot read Issue #101 comments in example/coord-demo'
STUB_BAD_JSON=1 run status 101
rc_is 2; has 'is not the JSON GitHub sends'

# A state whose body a note refuses is refused before it reads the Issue
# (a read that may queue the write offline), so nothing is queued for a
# send that would drop it.
fresh state-offline-body
run status 104 --repo example/coord-demo
STUB_OFFLINE=1 run state 104 needs-action --key Review --actor codex@test --repo example/coord-demo --body-file "$(body hdr.md 'Actor: someone
Text.
')"
rc_is 2; has 'starts with a header line'
STUB_OFFLINE=1 run state 104 needs-action --key Review --actor codex@test --repo example/coord-demo --body-file "$work/cp932.md"
rc_is 2; has 'is not UTF-8 text'
STUB_OFFLINE=1 run state 104 clear --key Cleared --actor codex@test --repo example/coord-demo --body-file "$(body clr.md '## ✅ Cleared')"
rc_is 2; has "heading '## ✅ Cleared' is not --key 'Cleared'"
run push --repo example/coord-demo
has '^outbox empty$'

# A write GitHub cannot take is queued: exit 5 and its event id, nothing
# sent. Running it again queues nothing; reads mark it pending; push sends
# the queue in the order it was written, and the same keyed note afterwards
# is the usual no-op.
fresh outbox-offline
export COORD_ACTOR=codex
run status 104
f=$(body d.md '## Decision

Ship it.
')
g=$(body g.md 'Second note.
')
STUB_OFFLINE=1 run note 104 --body-file "$g"
rc_is 5; has '^coord: queued offline: [0-9A-Z]{26}; do not run this again$'
# A body given as --body, and the Issue as '#N': queued once as well.
STUB_OFFLINE=1 run note '#104' --body 'Third note.'
rc_is 5
id3=$(printf '%s\n' "$out" | sed -n 's/^coord: queued offline: \([0-9A-Z]*\);.*/\1/p')
mkdir -p "$work/t3" && STUB_OFFLINE=1 TMPDIR="$work/t3" run note '#104' --body 'Third note.'
rc_is 0; has "^already queued offline: $id3; not queued again$"
if [ -z "$(ls -A "$work/t3")" ]; then ok; else out=$(ls -A "$work/t3"); bad "left the scratch body file"; fi
STUB_OFFLINE=1 run note 104 --key Decision --body-file "$f"
rc_is 5
id=$(printf '%s\n' "$out" | sed -n 's/^coord: queued offline: \([0-9A-Z]*\);.*/\1/p')
STUB_OFFLINE=1 run note 104 --key Decision --body-file "$f"
rc_is 0; has "^already queued offline: $id; not queued again$"
if [ "$(writes)" = 0 ]; then ok; else bad "a queued write reached GitHub"; fi
# A write behind one nobody is sending queues at once: it does not wait.
if grep -q '^sleep 0\.5$' "$STUB_DIR/calls.log"; then bad "a write behind a queued one waited for it"; else ok; fi
STUB_OFFLINE=1 run status 104
rc_is 0; has "^# pending \(queued offline\): $id note.add$"
STUB_OFFLINE=1 run items
has '^#104  - \(pending\)  Empty Work Item$'
STUB_OFFLINE=1 run show "$id"
rc_is 0; has 'is not on GitHub yet'; has '^Ship it\.$'
STUB_OFFLINE=1 run push
rc_is 5; has '3 writes still queued'
run push
rc_is 0; has '^outbox empty$'
if [ "$(posts)" = 3 ]; then ok; else bad "push made $(posts) posts, not 3"; fi
if jq -e 'map(select(.id >= 3002)) | (.[0].body | test("Second note")) and (.[1].body | test("Third note\\.$")) and (.[2].body | test("Ship it"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else bad "the queue was not sent in order"; fi
run note 104 --key Decision --body-file "$f"
rc_is 0; has 'not posted again'
if [ "$(posts)" = 3 ]; then ok; else bad "the keyed note posted again"; fi
run status 104
lacks 'pending'; has '^notes without a Run: 3002 3003 3004$'

# The answer to a post is lost: the write is queued, and push finds the
# comment on GitHub instead of posting it twice, keyed (the key's check finds
# it) or not (the queued text is looked for).
for key in Decision ''; do
  fresh "outbox-unknown${key:+-keyed}"
  run status 104
  STUB_OFFLINE=after-post run note 104 ${key:+--key "$key"} --body-file "$f"
  rc_is 5; has 'queued offline'
  run push
  rc_is 0
  if [ "$(posts)" = 1 ]; then ok; else bad "the lost post was made $(posts) times"; fi
done

# GitHub refuses a queued write: push removes it and exits as the write would.
fresh outbox-refused
run status 104
STUB_OFFLINE=1 run issue-new --title 'Queued' --body-file "$g"
rc_is 5; has 'queued offline'
STUB_OFFLINE=1 run items
has '^pending:[0-9A-Z]{10}  - \(pending\)  Queued$'
STUB_PUBLIC=1 run push
rc_is 2; has '^refused [0-9A-Z]{26} \(item\.open on pending:[0-9A-Z]{10} "Queued"\) \(exit 2\); removed from the outbox, not written$'
# A read that sends it (the one after a read ends the backoff) says what was
# refused, as push does.
STUB_OFFLINE=1 run issue-new --title 'Queued again' --body-file "$g"
STUB_PUBLIC=1 run status 104
STUB_PUBLIC=1 run items
has '^coord: the queued write [0-9A-Z]{26} \(item\.open on pending:[0-9A-Z]{10} "Queued again"\) was refused \(exit 2\) and is out of the outbox, not written:$'
run push
rc_is 0; has '^outbox empty$'
if grep -q 'method POST repos/example/coord-demo/issues ' "$STUB_DIR/calls.log"; then bad "a refused Issue was opened"; else ok; fi
run items
lacks 'Queued'

# A queued write backs off while GitHub cannot be reached; once a read finds
# GitHub answering, the backoff is over and the next read sends it.
fresh outbox-backoff
run status 104
STUB_OFFLINE=1 run note 104 --body-file "$g" --actor codex@server
rc_is 5
for _ in 1 2 3 4 5; do STUB_OFFLINE=1 run push; done
rc_is 5
run status 104
run status 104
if [ "$(posts)" = 1 ]; then ok; else bad "a backed-off write was not sent once GitHub answered: $(posts) posts"; fi

# Once GitHub answers, a new write sends the backed-off one first, then itself.
STUB_OFFLINE=1 run note 104 --body 'Held.'
rc_is 5
for _ in 1 2 3 4 5; do STUB_OFFLINE=1 run push; done
run note 104 --body 'Fresh.'
rc_is 0
if [ "$(posts)" = 3 ] && jq -e 'map(.body)[-2:] | (.[0] | test("Held\\.$")) and (.[1] | test("Fresh\\.$"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "the backed-off write and the new one were not sent in order"; fi

# The MCP server's find, marked read-only, reads GitHub but sends no queued
# write: it shows as pending until a coord command sends it.
fresh outbox-mcp
run status 104
STUB_OFFLINE=1 run note 104 --body 'Queued zebra note.' --actor codex@server
rc_is 5
# A read with GitHub answering ends the backoff, so the write is due.
run status 104
out=$(printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"find","arguments":{"query":"zebra"}}}' | "$coord" mcp)
if [ "$(posts)" = 0 ] && printf '%s' "$out" | grep -q 'pending'; then ok; else bad "mcp find sent a queued write, or did not show it pending: $(posts) posts"; fi
# A hit carries the rule of the mark, since a Codex reply often rests on
# find alone with no skill loaded; "nothing matches" above carries none.
if [ "$(printf '%s' "$out" | jq -r '.result.content[0].text' | grep -c '^In your reply, .* with 🐾 ')" = 1 ]; then ok; else bad "mcp find's hit carries not one 🐾 rule: $out"; fi
run status 104
if [ "$(posts)" = 1 ]; then ok; else bad "the queued write was not due after the mcp find: $(posts) posts"; fi

# A queued write keeps the text it was given: the same file rewritten is a
# second write, and push sends each text as queued, the file since removed.
fresh outbox-file
run status 104
n="$work/n.md"
echo 'Queued text.' >"$n"
STUB_OFFLINE=1 run note 104 --body-file "$n"
rc_is 5
echo 'Later text.' >"$n"
STUB_OFFLINE=1 run note 104 --body-file "$n"
rc_is 5
rm "$n"
run push
rc_is 0
if jq -e 'map(select(.id >= 3002) | .body) | length == 2 and (.[0] | test("Queued text\\.$")) and (.[1] | test("Later text\\.$"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "push did not send the two texts as queued"; fi

# Offline, a write coord would refuse is refused at once, not queued, with or
# without a write already queued.
fresh outbox-refuse-offline
run status 104
STUB_OFFLINE=1 run state 104 bogus-state
rc_is 2; lacks 'queued'
STUB_OFFLINE=1 run note 104 --body 'First.'
rc_is 5
STUB_OFFLINE=1 run note 104 --body 'Ping @someone about it.'
rc_is 2; lacks 'queued'

# A queued write is replayed with the allowance it was queued with, not the
# pusher's.
fresh outbox-env
run status 104
STUB_OFFLINE=1 run note 104 --body 'Not allowed.'
rc_is 5
STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=example/coord-demo run push
rc_is 2
if [ "$(posts)" = 0 ]; then ok; else bad "a write queued without the allowance reached a public repository"; fi
STUB_PUBLIC=1 STUB_OFFLINE=1 COORD_ALLOW_PUBLIC=example/coord-demo run note 104 --body 'Allowed.'
rc_is 5
STUB_PUBLIC=1 run push
rc_is 0
if [ "$(posts)" = 1 ]; then ok; else bad "a write queued with the allowance was not sent: $(posts) posts"; fi

# Another's comment with the same text is not the queued note.
fresh outbox-same-text
jq '. + [{id: 2999, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", user: {login: "someone"}, created_at: "2026-02-01T00:00:00Z", updated_at: "2026-02-01T00:00:00Z", body: "Still waiting."}]' "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
run status 104
STUB_OFFLINE=1 run note 104 --body 'Still waiting.'
rc_is 5
run push
rc_is 0
if [ "$(posts)" = 1 ]; then ok; else bad "the queued note was taken for another's comment: $(posts) posts"; fi

# What is gone from GitHub leaves the cache: an entry, and a comment
# (sync --issue, which doctor --fix runs).
fresh cache-gone
mkdir -p "$STUB_DIR/files/decisions" "$STUB_DIR/files/lessons" "$STUB_DIR/files/cells/lab"
printf '# Release policy\n\nWe froze releases.\n' >"$STUB_DIR/files/decisions/release.md"
printf '# Old policy\n\nWe froze releases.\n' >"$STUB_DIR/files/lessons/old.md"
run find froze
has 'lessons/old\.md'
# A sync reads only the entries whose blob it lacks, never the rest.
mkdir -p "$STUB_DIR/files/media" && printf 'png' >"$STUB_DIR/files/media/a.png" && : >"$STUB_DIR/calls.log"
run sync
rm "$STUB_DIR/files/lessons/old.md"
printf '# New policy\n\nWe froze tags.\n' >"$STUB_DIR/files/cells/lab/new.md"
run find froze
has 'decisions/release\.md'; has 'cells/lab/new\.md'; lacks 'lessons/old\.md'
if [ "$(grep -c 'git/blobs/' "$STUB_DIR/calls.log")" = 1 ]; then ok; else bad "a sync after one page file was added: $(grep -c 'git/blobs/' "$STUB_DIR/calls.log") blob reads, not 1"; fi
printf '# New policy\n\nWe froze tags twice.\n' >"$STUB_DIR/files/cells/lab/new.md"
STUB_BLOB_FAIL=1 run sync
run find twice
has 'cells/lab/new\.md'
jq 'map(select(.id != 1011))' "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
run sync --issue 101
rc_is 0
run show 1011 --no-sync
rc_is 2

# An Issue the Issues stream does not list (updated long ago) enters the
# cache, with the comment on it, when a new comment on it is seen; a later
# comment elsewhere moves the stream's mark past it, so a lost one stays lost.
fresh cache-late-issue
for n in 101 102 103 104; do edit_issue $n ".updated_at = \"2026-02-01T10:0$((n - 100)):00Z\""; done
run sync
jq '. + [{number: 106, id: 900106, node_id: "I_106", title: "Late Issue", body: "", state: "open", labels: [], user: {login: "shared-account"}, created_at: "2020-01-01T00:00:00Z", updated_at: "2020-01-01T00:00:00Z"}]' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
jq '. + [{id: 5001, issue_url: "https://api.github.com/repos/example/coord-demo/issues/106", user: {login: "someone"}, created_at: "2027-01-01T00:00:00Z", updated_at: "2027-01-01T00:00:00Z", body: "A note on a late Issue.\n"}, {id: 5002, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", user: {login: "someone"}, created_at: "2027-01-02T00:00:00Z", updated_at: "2027-01-02T00:00:00Z", body: "A later note.\n"}]' "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
run sync
run sync
run items --no-sync
has '^#106 '
run show '#106' --json --no-sync
has '"body": "A note on a late Issue\.\\n"'

# A full sync keeps the cache readable until the new copy is complete, and
# keeps the outbox: push afterwards sends the queued write once.
fresh cache-full
run status 104
STUB_OFFLINE=1 run note 104 --body-file "$g" --actor codex@server
rc_is 5
STUB_OFFLINE=1 run sync --full
rc_is 2; has 'GitHub cannot be reached; the cache is as of 20'
STUB_OFFLINE=1 run items
rc_is 0; has '^#104  - \(pending\)  Empty Work Item$'
for _ in 1 2 3 4 5; do STUB_OFFLINE=1 run push; done
run sync --full
rc_is 0; has ', 1 queued$'
run push
rc_is 0; has '^outbox empty$'
if [ "$(posts)" = 1 ]; then ok; else bad "the write queued before a full sync made $(posts) posts"; fi

# A write in flight holds its outbox row: another coord that starts while it
# posts, a read or a push, does not send it a second time.
for during in 'status 101' push; do
  fresh "outbox-in-flight-${during%% *}"
  f=$(body flight.md 'Posted once.')
  STUB_DURING_POST="'$coord' $during >'$STUB_DIR/during.out' 2>&1" run note 104 --body-file "$f" --actor codex@server
  rc_is 0
  if [ "$(posts)" = 1 ]; then ok; else bad "a concurrent $during sent a write in flight again: $(posts) posts"; fi
done
if grep -qx '1 write being sent by another coord' "$STUB_DIR/during.out"; then ok; else bad "push during a write: $(cat "$STUB_DIR/during.out")"; fi

# Two writes started at once: the second waits while the first is sent, then
# follows it to GitHub itself, with no exit 5 and no push.
fresh outbox-wait-held
a=$(body first.md 'First.')
b=$(body second.md 'Second.')
STUB_DURING_WAIT=1 STUB_DURING_POST="STUB_SLEEP_REAL=1 '$coord' note 104 --body-file '$b' --actor codex@server >'$STUB_DIR/during.out' 2>&1; echo \$? >'$STUB_DIR/during.rc'" run note 104 --body-file "$a" --actor codex@server
rc_is 0
for _ in $(seq 100); do [ ! -s "$STUB_DIR/during.rc" ] || break; command -p sleep 0.1; done
if [ "$(cat "$STUB_DIR/during.rc" 2>/dev/null)" = 0 ]; then ok; else bad "the second of two writes at once did not land by itself: $(cat "$STUB_DIR/during.out")"; fi
if jq -e 'map(select(.id >= 3002) | .body) | length == 2 and (.[0] | test("First")) and (.[1] | test("Second"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else bad "two writes at once reached GitHub out of order"; fi

# A write made while another coord sends an earlier one that does not land
# while it waits queues behind it, as behind a free row: GitHub gets them in
# the order they were written.
fresh outbox-behind-held
a=$(body first.md 'First.')
b=$(body second.md 'Second.')
STUB_DURING_POST="'$coord' note 104 --body-file '$b' --actor codex@server >'$STUB_DIR/during.out' 2>&1 || true" run note 104 --body-file "$a" --actor codex@server
rc_is 0
if grep -qx 'coord: 1 earlier write still waits in the outbox, so this one waits behind it' "$STUB_DIR/during.out"; then ok; else bad "the second write did not wait: $(cat "$STUB_DIR/during.out")"; fi
run push
rc_is 0
if jq -e 'map(select(.id >= 3002) | .body) | length == 2 and (.[0] | test("First")) and (.[1] | test("Second"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else bad "the writes reached GitHub out of order"; fi

# A write behind two queued ones says so in the plural.
fresh outbox-behind-two
for w in first second third; do
  STUB_OFFLINE=1 run note 104 --body-file "$(body "$w.md" "$w.")" --actor codex@server
done
rc_is 5; has '^coord: 2 earlier writes still wait in the outbox, so this one waits behind them$'

# A write queued behind one another coord is sending waits for it: a push
# while the first is in flight sends nothing, and GitHub gets them in the
# order they were written.
fresh outbox-push-behind-held
a=$(body first.md 'First.')
b=$(body second.md 'Second.')
STUB_DURING_POST="STUB_OFFLINE=1 '$coord' note 104 --body-file '$b' --actor codex@server >/dev/null 2>&1 || true; '$coord' push >'$STUB_DIR/during.out' 2>&1 || true" run note 104 --body-file "$a" --actor codex@server
rc_is 0
if grep -qx '1 write being sent by another coord, and 1 write queued behind' "$STUB_DIR/during.out"; then ok; else bad "push behind a write in flight: $(cat "$STUB_DIR/during.out")"; fi
run push
rc_is 0
if jq -e 'map(select(.id >= 3002) | .body) | length == 2 and (.[0] | test("First")) and (.[1] | test("Second"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else bad "a write queued behind one in flight reached GitHub first: $(jq -c 'map(select(.id >= 3002) | .body)' "$STUB_DIR/comments.json")"; fi

# turn lists what waits on the human, decisions first; items filters.
fresh cache-turn
jq 'map(if .number == 101 then .labels = [{name: "✋ needs action"}] elif .number == 102 then .labels = [{name: "🙋 needs decision"}]
        elif .number == 103 then .labels = [{name: "🙋 needs decision"}] else . end)' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" &&
  mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
# #102's state was set by a note (show it); #101's label by hand (no note).
jq '. + [{id: 4002, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102",
          user: {login: "shared-account"}, created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
          body: "<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-decision\n\n## 🙋 Pick one\n\nShip or wait."},
        {id: 4003, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102",
          user: {login: "shared-account"}, created_at: "2026-01-26T09:00:00Z", updated_at: "2026-01-26T09:00:00Z",
          body: "<!-- coord:v1 kind=note -->\nActor: codex@server\n\n## Progress\n\nStill open."}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
run turn
rc_is 0
if [ "$out" = '#102  needs-decision  Schema v1 Work Item
    show note 4002
#101  needs-action  Legacy marker shapes' ]; then ok; else bad "turn lists the wrong items, or not the note that set the state"; fi
# With --with-notes each state note's text, past its marker and the State:
# line the item's line shows, is under its show line, eight spaces in,
# deeper than any line of turn's own; its other header lines stay; an item
# whose label was set by hand names its latest comment.
run turn --with-notes
rc_is 0
if [ "$out" = '#102  needs-decision  Schema v1 Work Item
    show note 4002
        Actor: codex@server

        ## 🙋 Pick one

        Ship or wait.
#101  needs-action  Legacy marker shapes
    no note that set this state is in the record; its latest comment: show note 1017' ]; then ok; else bad "turn --with-notes shows the wrong note, its header, or its text where a line of turn's could be"; fi
# A note by someone else, through an App, edited: show's marks, on its line.
edit_comment 4002 '.user = {login: "someone-else"} | .updated_at = "2026-01-27T09:00:00Z" | . + {performed_via_github_app: {slug: "example-app"}}'
run turn --with-notes
has '^    show note 4002 \[source marks, check on GitHub: author:someone-else,app:example-app,edited\]$'
# A marker left open hides nothing, and a note with no text says so.
edit_comment 4002 '.body = "<!-- coord:v1 kind=note\nActor: codex@server\nState: needs-decision\n\nStill seen." | .updated_at = "2026-01-28T09:00:00Z"'
run turn --with-notes
has '^        Still seen\.$'
edit_comment 4002 '.body = "<!-- coord:v1 kind=note -->\nState: needs-decision\n" | .updated_at = "2026-01-29T09:00:00Z"'
run turn --with-notes
has '^    \(no text past its header: coord show 4002 reads it\)$'
run items --turn agent
if [ "$out" = '#104  -  Empty Work Item' ]; then ok; else bad "items --turn agent lists the wrong items"; fi
# digest, which an agent asked what waits may read instead, names them too.
run digest --limit 1
has '^TURN  #102  needs-decision  Schema v1 Work Item$'; has '^\(1 more: coord turn\)$'
# A closed item reads closed, as find prints it: - is open on an agent's turn.
run items --state closed
if [ "$out" = '#103  closed  Closed Work Item' ]; then ok; else bad "items --state closed lists the wrong items, or a closed one not as closed"; fi
run items --kind nonsense
rc_is 2

# turn --with-notes stays within Codex's cut (10 KiB, 256 lines): a note of
# 400 lines, three of a 9000-byte line (two shifted by one and two bytes,
# so that an equal cut lands inside a character in at least one) and one
# longer than the cut both ways are cut, at a character, each with the
# command that reads it whole, and none crowds out another. A line break other than LF starts a line of its
# own, indented, and no other control character reaches the terminal.
fresh cache-turn-bounds
jq 'map(if .number == 101 or .number == 102 then .labels = [{name: "🙋 needs decision"}]
        elif .number == 104 then .labels = [{name: "✋ needs action"}] else . end)
    + [{number: 106, title: "Long note", state: "open", comments: 1, labels: [{name: "✋ needs action"}]},
       {number: 107, title: "Wide a", state: "open", comments: 1, labels: [{name: "✋ needs action"}]},
       {number: 108, title: "Wide ab", state: "open", comments: 1, labels: [{name: "✋ needs action"}]}]' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" &&
  mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
jq --arg many "$(seq -f 'line %g' 1 400)" --arg wide "$(printf 'あ%.0s' $(seq 1 3000))" \
  --arg long "$(seq -f 'long %g xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' 1 300)" '. + [
  {id: 4101, issue_url: "https://api.github.com/repos/example/coord-demo/issues/101", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: ("<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-decision\n\n" + $many)},
  {id: 4102, issue_url: "https://api.github.com/repos/example/coord-demo/issues/102", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: ("<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-decision\n\n" + $wide)},
  {id: 4104, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: "<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-action\n\n## Short\n\nFits.\u001b[1Gesc\bbs\u000bvt\u2028ls\u0085nel\u2029ps\u000cff"},
  {id: 4106, issue_url: "https://api.github.com/repos/example/coord-demo/issues/106", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: ("<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-action\n\n" + $long)},
  {id: 4107, issue_url: "https://api.github.com/repos/example/coord-demo/issues/107", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: ("<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-action\n\na" + $wide)},
  {id: 4108, issue_url: "https://api.github.com/repos/example/coord-demo/issues/108", user: {login: "shared-account"},
   created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
   body: ("<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-action\n\nab" + $wide)}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
run turn --with-notes --repo example/coord-demo
rc_is 0
if [ "$(printf '%s\n' "$out" | wc -c)" -le 10240 ] && [ "$(printf '%s\n' "$out" | wc -l)" -le 256 ] &&
  printf '%s' "$out" | iconv -f UTF-8 -t UTF-8 >/dev/null 2>&1; then ok; else bad "turn --with-notes beyond Codex's cut, or cut inside a character"; fi
has '^        line 1$'; has '^    … cut: coord show 4101 reads it whole$'
has '^        あ'; has '^    … cut: coord show 4102 reads it whole$'
has '^        long 1 x'; has '^    … cut: coord show 4106 reads it whole$'
has '^        aあ'; has '^        abあ'; has '^    … cut: coord show 4108 reads it whole$'
has '^        Fits\.'; lacks 'coord show 4104'
has '^        vt$'; has '^        ls$'; has '^        nel$'; has '^        ps$'; has '^        ff$'
if printf '%s' "$out" | LC_ALL=C tr -d '\n' | LC_ALL=C grep -q "$(printf '[\001-\037]')"; then bad "turn --with-notes prints a control character"; else ok; fi

# When the list alone leaves no line for each note, turn --with-notes prints
# the list and says where the notes are.
fresh cache-turn-many
jq '[range(201; 331) | {number: ., title: "Item \(.)", state: "open", comments: 1, labels: [{name: "🙋 needs decision"}]}]' \
  -n >"$STUB_DIR/issues.json"
jq -n '[range(201; 331) | {id: (5000 + .), issue_url: "https://api.github.com/repos/example/coord-demo/issues/\(.)",
  user: {login: "shared-account"}, created_at: "2026-01-25T09:00:00Z", updated_at: "2026-01-25T09:00:00Z",
  body: "<!-- coord:v1 kind=note -->\nActor: codex@server\nState: needs-decision\n\n## Pick\n\nOne or two."}]' >"$STUB_DIR/comments.json"
run turn --with-notes --repo example/coord-demo
rc_is 0
has '^#330  needs-decision  Item 330$'
has '^    \(no room for the notes within 10000 bytes and 250 lines: coord show <id> reads each\)$'
lacks '^        '

# find searches items, notes and entries in the cache: one line per
# item, its best note's snippet, and what to show, ranked by relevance (store
# spec §8.1, as corrected on #508).
fresh cache-find
# #102 is a Mission, for --kind and --label.
jq 'map(if .number == 102 then .labels = [{name: "🎯 mission"}] else . end)' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" &&
  mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
mkdir -p "$STUB_DIR/files/decisions" "$STUB_DIR/files/context"
printf -- '---\ntype: decision\nstatus: active\nverified: 2026-01-30\n---\n# Release policy\n\nWe ship releases weekly.\n' >"$STUB_DIR/files/decisions/release.md"
printf 'We ship releases weekly, said the old layout.\n' >"$STUB_DIR/files/context/release.md"
# Each item has one note with the word once; #101's is the shorter, so it
# scores higher.
run find narrowed
rc_is 0
if [ "$out" = '#101  -  Legacy marker shapes
    This Work Item is narrowed; see the Issue body.
    show note 1017
#102  -  Schema v1 Work Item
    Scope narrowed to the service configuration; see the Issue body.
    show note 2005' ]; then ok; else bad "find narrowed: the shorter note holding the word first"; fi
run find ＮＡＲＲＯＷＥＤ --limit 1
if [ "$out" = '#101  -  Legacy marker shapes
    This Work Item is narrowed; see the Issue body.
    show note 1017' ]; then ok; else bad "a full-width query or --limit 1"; fi
run find narrowed scope
if [ "$(printf '%s\n' "$out" | head -1)" = '#102  -  Schema v1 Work Item' ]; then ok; else bad "any term: #102, whose note has both, is not first"; fi
has '^#101  '
lacks '^no item has every term'
run find scope zzzq
has '^no item has every term; showing items with any$'
has '^#101  '
run find r04
has '^    show note 1011, and 2 more notes match$'
run find 'Closed Work Item'
if [ "$(printf '%s\n' "$out" | head -1)" = '#103  closed  Closed Work Item' ]; then ok; else bad "the item titled as the query is not first"; fi
for q in '#103' 103; do
  run find "$q"
  if [ "$out" = '#103  closed  Closed Work Item
    show #103' ]; then ok; else bad "find $q does not jump to #103"; fi
done
run find weekly
if [ "$out" = 'decisions/release.md  active  Release policy
    We ship releases weekly.
    show decisions/release.md' ]; then ok; else bad "an entry is not found, or a file in context/ is"; fi
run find narrowed --state closed
rc_is 0
if [ "$out" = 'nothing matches' ]; then ok; else bad "--state closed: nothing closed holds narrowed"; fi
run find narrowed --kind mission
if [ "$(printf '%s\n' "$out" | grep '^#')" = '#102  -  Schema v1 Work Item' ]; then ok; else bad "--kind mission: only the Mission"; fi
run find narrowed --kind other
if [ "$(printf '%s\n' "$out" | grep '^#')" = '#101  -  Legacy marker shapes' ]; then ok; else bad "--kind other: only the item that is neither Mission nor Task"; fi
run find narrowed --label mission
if [ "$(printf '%s\n' "$out" | grep '^#')" = '#102  -  Schema v1 Work Item' ]; then ok; else bad "--label mission: only the labeled item"; fi
run find narrowed --json
if printf '%s' "$out" | jq -e '.match == "all" and (.terms == ["narrowed"]) and (.results | length) == 2 and .results[0].ref == "#101"
    and .results[0].show == "1017" and .results[0].more_notes == 0 and .results[1].note == "2005"' >/dev/null; then ok; else bad "find --json"; fi
# A search no line answers whole lists the decisions on record by heading,
# since one may be worded otherwise; a hit, or a narrowed search, does not.
f=$(body dec.md '## Decision: money

Amounts are integer cents.')
COORD_ACTOR=codex run note 103 --body-file "$f" --decided-by 'the human'
run find price
has '^nothing matches$'; has '^  #103  Decision: money$'
run find cents
lacks 'decisions on record'
run find price --state open
lacks 'decisions on record'
run find x --limit 51
rc_is 2
run find x --turn nobody
rc_is 2
run find
rc_is 2
run show '#102'
rc_is 0
if [ "$(printf '%s\n' "$out" | head -1)" = '#102  -  Schema v1 Work Item' ]; then ok; else bad "show #102"; fi
has '^Ship the thing\.'; has '^comments: 6 \(coord status 102 lists them\)$'  # a reader of the body knows notes are there
run show decisions/release.md
has '^We ship releases weekly\.$'
# A file left in the old folder is not the record's: show names the paths it takes.
run show context/release.md
rc_is 2; has 'BUNKER.md or the path of an entry \(decisions/, lessons/, cells/ or archive/\)'
# items --json and show '#N' --json give what lead-digest reads instead of gh:
# the record (name, visibility, the token's user) and its Issues as
# GitHub lists them, then one Issue's comments, each with its source marks.
run items --state all --json
rc_is 0
if printf '%s' "$out" | jq -e '.repo == "example/coord-demo" and .full_name == "example/coord-demo" and .private == true
    and .login == "shared-account" and ([.items[].number] | sort) == [101, 102, 103, 104] and (.items[] | select(.number == 102) | .comments) == 6' >/dev/null; then ok; else bad "items --json"; fi
STUB_USER=someone-else run show '#102' --json
rc_is 0
if printf '%s' "$out" | jq -e '.issue.number == 102 and [.comments[].id] == [2001, 2002, 2003, 2004, 2005, 2006]
    and all(.comments[]; .marks == ["author:shared-account"])' >/dev/null; then ok; else bad "show #102 --json: the comments, each marked with its author"; fi
run show '#105' --json
rc_is 2; has 'pull request'
# What waits in the outbox is found and marked.
f=$(body kiwi.md 'Kiwis ripen offline.')
STUB_OFFLINE=1 run issue-new --title 'Queued kiwis' --body-file "$f"
rc_is 5
STUB_OFFLINE=1 run note 104 --body-file "$f" --actor codex
rc_is 5
STUB_OFFLINE=1 run find kiwis
has '^pending:[0-9A-Z]{10}  - \(pending\)  Queued kiwis$'
has '^    show note [0-9A-Z]{26} \(pending\)$'

# A Task's parent comes from its Mission's sub-issue list, read on every
# sync: moving a sub-issue changes neither Issue's updated_at.
fresh cache-links
edit_issue 104 '.labels = [{name: "🎯 mission"}]'
edit_issue 102 '.parent = 104'
run items --parent 104
if [ "$out" = '#102  -  Schema v1 Work Item' ]; then ok; else bad "a first sync missed a Mission's sub-issue: $out"; fi
edit_issue 102 '.parent = null'
edit_issue 101 '.parent = 104'
run items --parent 104
if [ "$out" = '#101  -  Legacy marker shapes' ]; then ok; else bad "a later sync missed a moved sub-issue: $out"; fi

# GitHub does not always move updated_at for a label added just after another
# change. A cache that synced between a state note and its label, after a
# later change to another Issue, still sees the label at its next sync.
fresh cache-since-window
edit_issue 104 '.updated_at = "2026-02-01T10:00:00Z"'
edit_issue 102 '.updated_at = "2026-02-01T09:00:00Z"'
run sync
jq '. + [{id: 4001, issue_url: "https://api.github.com/repos/example/coord-demo/issues/104",
          user: {login: "shared-account"}, created_at: "2026-02-01T10:05:00Z", updated_at: "2026-02-01T10:05:00Z",
          body: "<!-- coord:v1 kind=note -->\nActor: codex@server\nState: waiting\n\n## ⏳ Waiting: review / 2026-12-01\n\nThe vendor reviews it."}]' \
  "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
edit_issue 104 '.updated_at = "2026-02-01T10:05:00Z"'
edit_issue 102 '.updated_at = "2026-02-01T10:05:02Z"'
run sync
edit_issue 104 '.labels = [{name: "⏳ waiting"}]'
run items --turn waiting
if [ "$out" = '#104  waiting  Empty Work Item' ]; then ok; else bad "a label that did not move updated_at was missed: $out"; fi

# Further back than the sync looks again, doctor still finds such a label: it
# compares every open Issue's state labels with the cache and names the Issue
# to read again.
fresh doctor-state-labels
edit_issue 104 '.updated_at = "2026-02-01T09:00:00Z"'
edit_issue 102 '.updated_at = "2026-02-01T10:00:00Z"'
run sync
edit_issue 104 '.labels = [{name: "⏳ waiting"}]'
run doctor
has '^fix +cache: #104 is waiting on GitHub, no state in the cache: coord sync --issue 104 \(--fix runs it\)$'
lacks '#10[123] is'
run doctor --fix
has '^ok +cache: Issue #104 read again \(it had #104 is waiting on GitHub, no state in the cache\)$'
run items --turn waiting --no-sync
if [ "$out" = '#104  waiting  Empty Work Item' ]; then ok; else bad "doctor --fix did not read #104 again: $out"; fi
run doctor
has '^ok +cache: .*agrees with GitHub$'; lacks '#104 is'
# A label removed, or the Mission label added, without moving updated_at.
edit_issue 104 '.labels = []'
run doctor
has '^fix +cache: #104 is no state on GitHub, waiting in the cache: coord sync --issue 104'
run doctor --fix
run items --turn waiting --no-sync
if [ "$out" = 'no items' ]; then ok; else bad "doctor --fix kept a removed state: $out"; fi
edit_issue 104 '.labels = [{name: "🎯 mission"}]'
edit_issue 101 '.parent = 104'
run doctor
has '^fix +cache: #104 is a Mission on GitHub, not a Mission in the cache: coord sync --issue 104'
run doctor --fix
run items --parent 104
has '^#101 '
run doctor
has '^ok +cache: .*agrees with GitHub$'

# An open pull request counts as open on GitHub; a closed one, or one closed
# later, does not.
fresh doctor-pull-request
edit_issue 105 '.state = "closed"'
TZ=Asia/Tokyo run doctor
has '^ok +cache: .*, synced 20[0-9-]{8} [0-9:]{5} \+09:00, [0-9a-z ]+ ago, agrees with GitHub$'
edit_issue 105 '.state = "open"'
run doctor
has '^ok +cache: .*agrees with GitHub$'
edit_issue 105 '.state = "closed"'
run doctor
has '^ok +cache: .*agrees with GitHub$'

# doctor checks the cache: where it lives, that it agrees with GitHub (an
# Issue deleted on GitHub stays in the cache until a full sync), and the
# writes queued in its outbox.
fresh doctor-cache
run status 101
jq 'map(select(.number != 104))' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
run doctor
has "^ok +cache directory $STUB_DIR is writable$"
has '^fix +cache: 3 open Issues and pull requests on GitHub, 4 in the cache: coord sync --full rebuilds it'
run doctor --fix
has '^ok +cache: rebuilt from GitHub'
run items
lacks '#104'
STUB_OFFLINE=1 run note 102 --body-file "$g"
rc_is 5
STUB_OFFLINE=1 run doctor
has '^ask +GitHub cannot be reached \(.*\): no network here'
has '^info +outbox: 1 write queued; coord push sends them once GitHub answers$'
run doctor
has '^ask +outbox: 1 write queued while GitHub could not be reached; coord push sends them now$'
# GitHub does not hold the queued write yet: no drift, nothing to rebuild.
has '^info +cache: synced .*; compared with GitHub once the outbox is sent$'; lacks '^fix +cache'
# Nor does an Issue opened offline under a Mission.
run push
edit_issue 102 '.labels = [{name: "🎯 mission"}] | .updated_at = "2027-01-01T00:00:00Z"'
STUB_OFFLINE=1 run issue-new --title 'Task — offline' --body-file "$g" --parent 102
rc_is 5
run doctor
has '^info +cache: synced .*; compared with GitHub once the outbox is sent$'; lacks '^fix +cache'
unset COORD_ACTOR COORD_REPO

# Inside Codex's sandbox (CODEX_THREAD_ID, with CODEX_SANDBOX or
# CODEX_SANDBOX_NETWORK_DISABLED unless the sandbox has network; the bunker
# directory is read-only there), a gh call that fails, a cache or a local
# record that cannot be opened names Codex's launcher and the line to type,
# and queues nothing, even where an older coord left the same write queued
# in $TMPDIR. With the thread id alone it says so conditionally and names
# the folder. Where the directory can be written (the rules ran it outside
# the sandbox), an offline write is queued as anywhere; outside Codex the
# old refusal stands.
codex='Codex (ran|may have run) it in its sandbox'
fresh codex-sandbox
mkdir -p "$STUB_DIR/tmp" "$STUB_DIR/ro" "$STUB_DIR/rw" "$STUB_DIR/lro"
BUNKER_DB="$STUB_DIR/lro/local.db" run init --local
chmod 444 "$STUB_DIR/lro/local.db"
chmod 555 "$STUB_DIR/ro" "$STUB_DIR/lro"
while IFS='|' read -r row env db cmd want code; do
  name="codex-sandbox-$row"
  # shellcheck disable=SC2086 # $env is NAME=value words, $cmd a command line
  out=$(env CODEX_HOME="$cx/ok" STUB_OFFLINE=1 $env COORD_ACTOR=codex TMPDIR="$STUB_DIR/tmp" BUNKER_DB="$STUB_DIR/$db" "$coord" $cmd 2>&1); rc=$?
  rc_is "$code"
  case $want in
    codex) has "$codex. If the command was not $cx/ok/bunker/coord\$"; has 'Type "Repair Bunker memory", then quit Codex and start it again'; lacks 'queued offline|itself cannot' ;;
    codex-new) has "$codex, and bunker's Codex launcher $cx/none/bunker/coord is missing:\$"; has "codex/setup, run outside the sandbox"; has 'Type "Set up Bunker memory"'; lacks 'gh auth login' ;;
    *) has "$want"; lacks 'Codex' ;;
  esac
done <<ROWS
read|CODEX_SANDBOX=seatbelt|ro/cache.db|status 101|codex|2
queued-before|BUNKER_TEST=1|ro/cache.db|note 104 --body Sandboxed. --repo example/coord-demo|^coord: queued offline: |5
write|CODEX_SANDBOX_NETWORK_DISABLED=1|ro/cache.db|note 104 --body Sandboxed. --repo example/coord-demo|codex|2
no-rules|CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/none|ro/cache.db|status 101|codex-new|2
signed-out|CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/none STUB_OFFLINE= STUB_SIGNED_OUT=1|ro/new.db|status 101|codex-new|2
allowed-write|CODEX_SANDBOX_NETWORK_DISABLED=1|rw/cache.db|note 104 --body Allowed. --repo example/coord-demo|^coord: queued offline: |5
local|CODEX_SANDBOX=seatbelt|lro/local.db|items|codex|2
local-outside-codex|BUNKER_TEST=1|lro/local.db|items|^coord: cannot open the local record .*; nothing written$|2
ROWS
name='codex-sandbox'
if [ "$(writes)" = 0 ]; then ok; else bad "a sandboxed write reached GitHub"; fi
# With network (the thread id alone) and GitHub answering, a read stops at
# the cache, and doctor --fix before its first write or row.
name='codex-sandbox-with-network'
out=$(CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/ok TMPDIR="$STUB_DIR/tmp" BUNKER_DB="$STUB_DIR/ro/cache.db" "$coord" status 101 --repo example/coord-demo 2>&1); rc=$?
rc_is 2; has "^coord: cannot use the cache .*: Codex may have run it in its sandbox. If the command"; has "If it already ran by that launcher with current rules, $STUB_DIR/ro itself cannot be written.\$"
lab 'map(select(.name != "⏳ waiting"))'; page; conn "$REV"
out=$(CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/ok BUNKER_DB="$STUB_DIR/ro/cache.db" "$coord" doctor --fix --repo example/coord-demo 2>&1); rc=$?
rc_is 2; has "^coord: cannot write the cache directory $STUB_DIR/ro: Codex may"; lacks 'cannot be written \('
if [ "$(writes)" = 0 ]; then ok; else bad "doctor --fix wrote before the stop"; fi
chmod 755 "$STUB_DIR/ro" "$STUB_DIR/lro"
# Claude Code's fixed launcher (inline-only) run by Codex names Codex's.
out=$(COORD_INLINE_ONLY=1 CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/ok BUNKER_DB="$STUB_DIR/rw/cache.db" "$coord" status 101 --repo example/coord-demo 2>&1); rc=$?
rc_is 0; has "^coord: this is Claude Code's launcher; in Codex, run bunker's commands as $cx/ok/bunker/coord, alone"
out=$(CODEX_THREAD_ID=t-1 CODEX_HOME=$cx/ok BUNKER_DB="$STUB_DIR/rw/cache.db" "$coord" status 101 --repo example/coord-demo 2>&1); lacks "Claude Code's launcher"
# A write queued under Codex by an older coord, in the $TMPDIR cache beside
# a folder it cannot write, is sent by a push from a plain shell: the
# thread id it restores is for attribution, not this process's sandbox.
fresh codex-replay
mkdir -p "$STUB_DIR/prim" "$STUB_DIR/tmp/bunker-$(id -u)"
COORD_ACTOR=codex CODEX_THREAD_ID=t-1 STUB_OFFLINE=1 BUNKER_DB="$STUB_DIR/prim/github-example-coord-demo.db" run note 104 --body Queued. --repo example/coord-demo
rc_is 5
mv "$STUB_DIR/prim/github-example-coord-demo.db"* "$STUB_DIR/tmp/bunker-$(id -u)/"
chmod 555 "$STUB_DIR/prim"
plain() { BUNKER_DIR="$STUB_DIR/prim" TMPDIR="$STUB_DIR/tmp" BUNKER_DB='' "$bin" "$@" --repo example/coord-demo 2>&1; }
bin=$(ls "$BUNKER_DIR"/bin/coord-*)
out=$(plain push); rc=$?
rc_is 0; lacks 'refused'
out=$(plain doctor)
chmod 755 "$STUB_DIR/prim"
has '^ok   outbox: empty$'
if [ "$(posts)" = 1 ]; then ok; else bad "the queued write was not sent"; fi

# A local record (store spec §2, modes ① and ②): the SQLite file is the record,
# and every command answers from it with no gh call, with the same refusals and
# exit codes as with GitHub.
fresh local-record
export BUNKER_DB="$STUB_DIR/local-x.db" COORD_ACTOR=codex
run init --local --repo example/coord-demo
rc_is 2; has 'drop --repo'
run init --local
rc_is 0; has "^created the local record $STUB_DIR/local-x.db$"
run init --local
rc_is 2; has 'already exists; nothing written'
m=$(body m.md 'Mission body.
')
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
rc_is 0; has '^created #1: '
run issue-new --title 'A task' --body-file "$m" --parent 1
rc_is 0; has '^created #2: .*\(sub-issue of #1\)'
run issue-new --title 'A task' --body-file "$m" --parent 1
rc_is 0; lacks 'created #3'
run issue-new --title 'Other' --body-file "$m" --label 'no such label'
rc_is 2
# An Issue's event keeps the actor given, so it is held to the Actor line's
# form (a guessed name in capitals here), and nothing is written.
run issue-new --title 'Other' --body-file "$m" --actor 'claude-code@Jupiter'
rc_is 2; has 'must name the writer'
run show '#3'
rc_is 2; has 'cannot read Issue #3'
# A refusal names the local record, not gh or GitHub, and a refused post
# wrote nothing, without GitHub's advice that its listing can lag.
has '^local record: Not Found \(HTTP 404\)$'
run note 3 --body-file "$m"
rc_is 1; has '^local record: Not Found \(HTTP 404\)$'; has '^coord: nothing written to #3$'; lacks 'gh:|GitHub|lag'
g=$(body g.md 'Progress so far.
')
run note 2 --body-file "$g" --key 'Progress'
rc_is 0; has '^posted note on #2: comment 1$'
run note 2 --body-file "$g" --key 'Progress'
rc_is 0; has 'already the latest comment on #2: comment 1; not posted again'
run state 2 waiting --key 'No date'
rc_is 2
run state 2 needs-decision --key 'Pick one'
rc_is 0
run turn
if [ "$out" = '#2  needs-decision  A task
    show note 2' ]; then ok; else bad "turn in a local record: the item and the note that set its state"; fi
run turn --with-notes
has '^    show note 2$'; has '^        ## 🙋 Pick one$'
run show 2
has '^## 🙋 Pick one$'
run state 2 needs-decision --key 'Pick one'
rc_is 0; lacks '^posted note'
run note 2 --body-file "$g" --key 'Decision' --decided-by human
rc_is 0
run turn
has "^nothing is on the human's turn$"
# A short body as --body, and the Issue as '#N', as show and find print it.
run note '#2' --body 'Short note.' --key 'Short'
rc_is 0; has '^posted note on #2: comment [0-9]+$'
run show "$(printf '%s\n' "$out" | sed -n 's/.*comment //p')"
has '^## Short$'; has '^Short note\.$'
# find prints "show note <id>"; it runs as printed, and quoted as one word.
run show note 1
rc_is 0; has '^## Progress$'
run show 'note 1'
rc_is 0; has '^## Progress$'
run note 2 --body 'x' --body-file "$g"
rc_is 2; has 'give --body or --body-file, not both'
run request 2 --body-file "$(body req.md "$REQ_OK")"
rc_is 0; has 'r01'
run result 2 r01 --body-file "$g" --status COMPLETE
rc_is 0
run status 2
has '^r01 +result +COMPLETE +codex '
run close 2
rc_is 3
run result-set 2 --body-file "$(body r.md 'Done.
')"
rc_is 0
run close 2
rc_is 0; has '^closed #2'
# A local record is searched and read by number as a cache is.
run find 'A mission'
rc_is 0
if [ "$(printf '%s\n' "$out" | head -1)" = '#1  -  A mission' ]; then ok; else bad "find in a local record: the titled item is not first"; fi
run find 'so far'
if [ "$(printf '%s\n' "$out" | head -1)" = '#2  closed  A task' ]; then ok; else bad "find in a local record: a note is not searched"; fi
# A note is shown by its comment id, as coord note printed it, not its event key.
has '^    show note [0-9]+(,|$)'
run show '#2'
rc_is 0
if [ "$(printf '%s\n' "$out" | head -1)" = '#2  closed  A task' ]; then ok; else bad "show #2 in a local record"; fi
has '^Mission body\.$'
run items --state all
has '^#2  closed  A task$'; has '^#1  -  A mission$'
run items --repo example/coord-demo
rc_is 2; has 'drop --repo'
COORD_REPO=example/coord-demo run items
rc_is 2; has 'unset one of them'
run sync
rc_is 0; has 'nothing to sync'
# The same reads on a local record: private, no GitHub user.
run items --state all --json
if printf '%s' "$out" | jq -e '.repo == "local/default" and .private == true and .login == null
    and (.items | sort_by(.number) | map({number, state, parent_issue_url})) == [{number: 1, state: "open", parent_issue_url: null},
      {number: 2, state: "closed", parent_issue_url: "local/default/issues/1"}]' >/dev/null; then ok; else bad "items --json in a local record"; fi
run show '#2' --json
if printf '%s' "$out" | jq -e '.issue.number == 2 and (.comments | length) > 0 and all(.comments[]; .marks == [])' >/dev/null; then ok; else bad "show #2 --json in a local record"; fi
# A local record starts with the page alone, BUNKER.md with its three section
# headings, which context-check finds clean, and no context/; its entries are
# read and found as a repository's are.
if [ "$(cat "$STUB_DIR/BUNKER.md")" = "$(printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences')" ] &&
  [ ! -e "$STUB_DIR/context" ]; then ok; else out=$(ls "$STUB_DIR"); bad "init --local did not start with the page alone"; fi
run context-check "$STUB_DIR"
rc_is 0; has '^0 entries, 0 error\(s\), 0 warning\(s\)$'
mkdir -p "$STUB_DIR/decisions"
printf -- '---\ntype: decision\nstatus: active\nverified: 2026-01-30\n---\n# Release policy\n\nWe ship releases weekly.\n' >"$STUB_DIR/decisions/release.md"
run find weekly
if [ "$out" = 'decisions/release.md  active  Release policy
    We ship releases weekly.
    show decisions/release.md' ]; then ok; else bad "a local entry is not found"; fi
run show decisions/release.md
has '^We ship releases weekly\.$'
rm "$STUB_DIR/BUNKER.md"
run doctor
rc_is 1; has "^fix +$STUB_DIR/BUNKER.md: missing; --fix adds the page with its three section headings$"
run doctor --fix
has "^ok +$STUB_DIR/BUNKER.md: written$"
# A page from before the sections is named, and --fix leaves it as it is.
printf '# Index\n\n- [Release policy](decisions/release.md) — when we ship\n' >"$STUB_DIR/BUNKER.md"
run doctor
rc_is 3
has "^ask +$STUB_DIR/BUNKER.md: no Settings, Map and Preferences sections yet; in a session with the human, move it to the page as the bunker-memory skill's references/page.md says \\(Moving an older index\\)$"
run doctor --fix
if [ "$(cat "$STUB_DIR/BUNKER.md")" = "$(printf '# Index\n\n- [Release policy](decisions/release.md) — when we ship')" ]; then ok; else bad "--fix changed the page"; fi
printf '# Index\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$STUB_DIR/BUNKER.md"
printf 'png bytes' >"$work/pic.png"
run store 1 "$work/pic.png" --source test --body-file "$g"
rc_is 0; has 'stored media/[0-9a-f]{64}\.png in '
if [ -f "$STUB_DIR/media/$(printf 'png bytes' | sha256sum | cut -d' ' -f1).png" ]; then ok; else bad "the file is not kept at media/<sha256>.png beside the record"; fi
run doctor
rc_is 0; has '^ok +modes: local-x\.db 0600'
if [ ! -e "$STUB_DIR/calls.log" ]; then ok; else out=$(cat "$STUB_DIR/calls.log"); bad "a local record called gh"; fi

# export, and a record started from it: the same events, ids and order.
run export
rc_is 0
printf '%s\n' "$out" >"$work/export.json"
if jq -e 'length == 11 and (map(.kind) | index("item.open")) == 0 and all(.[]; .origin != "github")' "$work/export.json" >/dev/null; then ok; else bad "export is not the record's events"; fi
run export --jsonl
if [ "$(printf '%s\n' "$out" | jq -s -c .)" = "$(jq -c . "$work/export.json")" ]; then ok; else bad "export --jsonl holds other events than export"; fi
# PowerShell 5.1's > writes UTF-16 with a byte order mark, after reading the
# text in the console's code page: refused, and nothing written.
iconv -f UTF-8 -t UTF-16 "$work/export.json" >"$work/export16.json"
BUNKER_DB="$work/new-dir/local-y.db" run init --local --import "$work/export16.json"
rc_is 2; has "starts with a byte order mark.*Git Bash's >.*bash.exe' -c 'COORD export > FILE'"
if [ ! -e "$work/new-dir" ]; then ok; else bad "a refused import left a folder"; fi
BUNKER_DB="$STUB_DIR/local-y.db" run init --local --import "$work/export.json"
rc_is 0
BUNKER_DB="$STUB_DIR/local-y.db" run export
if [ "$out" = "$(cat "$work/export.json")" ]; then ok; else bad "an imported record exports other events"; fi
BUNKER_DB="$STUB_DIR/local-y.db" run items --state all
has '^#2  closed  A task$'
# items lists the most recently touched first, a new note included: recall
# answers "where did we leave off?" from its top line.
BUNKER_DB="$STUB_DIR/local-y.db" run issue-new --title 'A newer topic' --body 'Newer.'
rc_is 0
BUNKER_DB="$STUB_DIR/local-y.db" run items
if [ "$(printf '%s\n' "$out" | head -1)" = '#3  -  A newer topic' ]; then ok; else bad "items: the newest item is not first"; fi
BUNKER_DB="$STUB_DIR/local-y.db" run note 1 --body 'Later.'
rc_is 0
BUNKER_DB="$STUB_DIR/local-y.db" run items
if [ "$(printf '%s\n' "$out" | head -1)" = '#1  -  A mission' ]; then ok; else bad "items: an item with a newer note is not first"; fi
# The same title under another parent is not that Issue moved over.
BUNKER_DB="$STUB_DIR/local-y.db" run issue-new --title 'Sub' --body 'Sub.' --parent 1
rc_is 0
BUNKER_DB="$STUB_DIR/local-y.db" run issue-new --title 'Sub' --body 'Sub.' --parent 3
rc_is 1; has '^coord: For a new Issue under #3, give it another title\.$'; lacks 'GitHub'
BUNKER_DB="$STUB_DIR/local-y.db" run items --parent 1
rc_is 0; has '  Sub$'
# A new Issue written with no actor, in a host that says which it is,
# keeps that host's actor, as a note names it, not "unknown".
host=$(uname -n | cut -d. -f1 | tr '[:upper:]' '[:lower:]')
COORD_ACTOR='' CLAUDECODE=1 BUNKER_DB="$STUB_DIR/local-y.db" run issue-new --title 'Unsigned' --body 'No actor given.'
rc_is 0
BUNKER_DB="$STUB_DIR/local-y.db" run export --jsonl
if [ "$(printf '%s\n' "$out" | jq -r 'select(.kind == "item.open" and .data.title == "Unsigned") | .actor')" = "claude-code@$host" ]; then ok; else bad "a new Issue with no actor in Claude Code is not claude-code@$host"; fi
# One given keeps it there.
CLAUDECODE=1 BUNKER_DB="$STUB_DIR/local-y.db" run issue-new --title 'Signed' --body 'Actor given.' --actor 'openclaw@assist'
BUNKER_DB="$STUB_DIR/local-y.db" run export --jsonl
if [ "$(printf '%s\n' "$out" | jq -r 'select(.kind == "item.open" and .data.title == "Signed") | .actor')" = openclaw@assist ]; then ok; else bad "a new Issue lost the actor given for the host's"; fi
printf '[{"id": 1}]\n' >"$work/bad.json"
BUNKER_DB="$STUB_DIR/local-z.db" run init --local --import "$work/bad.json"
rc_is 2
if [ ! -e "$STUB_DIR/local-z.db" ]; then ok; else bad "a refused import left a record"; fi
unset BUNKER_DB

# Which record: BUNKER_DB, else the one local record in the bunker directory
# when neither --repo nor COORD_REPO names a repository.
fresh local-choice
d="$STUB_DIR/b"
mkdir -p "$d"
ln -s "$BUNKER_DIR/bin" "$d/bin"
unset BUNKER_DB
BUNKER_DIR=$d run init --local --name one
rc_is 0; has "^created the local record $d/local-one\.db$"
BUNKER_DIR=$d run items
rc_is 0; has '^no items$'
if [ ! -e "$STUB_DIR/calls.log" ]; then ok; else bad "the one local record was not chosen"; fi
BUNKER_DIR=$d BUNKER_DB="$STUB_DIR/cache.db" run status 101 --repo example/coord-demo
rc_is 0; has '^r01 '
BUNKER_DIR=$d COORD_REPO=example/coord-demo run status 101
rc_is 0; has '^r01 '
mkdir -p "$STUB_DIR/Dropbox"
BUNKER_DB="$STUB_DIR/Dropbox/local-x.db" run init --local
rc_is 2; has 'inside a folder Dropbox syncs'
if [ ! -e "$STUB_DIR/Dropbox/local-x.db" ]; then ok; else bad "a record was made inside a synced folder"; fi
BUNKER_DIR=$d run init --local --name two
BUNKER_DIR=$d run items
rc_is 2; has 'more than one local record in .*: set BUNKER_DB to the one to use'
run init; rc_is 2; has '^coord: init takes --local, .* or --github OWNER/NAME'
export BUNKER_DB="$STUB_DIR/cache.db"

# --shared-group: the folder 2770 and the record 0660, at init or by doctor
# --fix for a record made without it; doctor shows the three files' modes.
# bin/ (of the data directory only) and media/ too, following no link. The
# test runs as a member of its own primary group, so it needs no root.
fresh local-shared
grp=$(id -gn)
sd="$open/s"
# bin/ as one account's launcher leaves it, a coord its group cannot run, a link.
mkdir -p "$sd/bin" && chmod 700 "$sd/bin" && cp "$BUNKER_DIR"/bin/coord-*-* "$sd/bin/" && chmod 705 "$sd"/bin/coord-*
: >"$STUB_DIR/secret" && chmod 600 "$STUB_DIR/secret" && ln -s "$STUB_DIR/secret" "$sd/bin/coord-link"
export BUNKER_DB="$sd/local-team.db"
BUNKER_DIR=$sd run init --local --shared-group "$grp"
rc_is 0; has "^shared with group $grp: "
if [ -n "$(find "$sd" -prune -perm 2770)" ]; then ok; else out=$(ls -ld "$sd"); bad "the folder is not 2770"; fi
if [ -n "$(find "$sd/local-team.db" -perm 660)" ]; then ok; else out=$(ls -l "$sd"); bad "the record is not 0660"; fi
if [ -n "$(find "$sd/BUNKER.md" -perm 660)" ]; then ok; else out=$(ls -l "$sd"); bad "the page is not shared with the group"; fi
if [ -n "$(find "$sd/bin" -prune -perm 2770)" ] && [ -z "$(find "$sd/bin" -name 'coord-*-*' -type f ! -perm -050)" ] && [ -n "$(find "$STUB_DIR/secret" -perm 600)" ]; then ok; else out=$(ls -lR "$sd" "$STUB_DIR/secret"); bad "bin/ is not shared with the group, or a link was followed"; fi
run issue-new --title 'Shared' --body-file "$(body s.md 'Body.
')"
rc_is 0
run doctor
has '^ok +modes: local-team\.db 0660[^,]*, local-team\.db-wal (0660|none)[^,]*, local-team\.db-shm (0660|none).*\(shared with the group\)$'; lacks '^fix '
# A folder shared before bin/ and media/ were: --fix shares them. A media/
# with group rwx but no setgid keeps a new file from taking its group.
chmod 700 "$sd/bin" && mkdir -m 770 "$sd/media" && chmod g-s "$sd/media"
BUNKER_DIR=$sd run doctor
rc_is 1; has '^fix +.*/s/bin: 0700, .*--fix shares it'
# macOS gives a new file its folder's group without setgid.
if [ "$(uname -s)" = Darwin ]; then lacks '/s/media'; else has '^fix +.*/s/media: 0770, so a file made there may not take'; fi
BUNKER_DIR=$sd run doctor --fix
rc_is 0; has '^ok +shared .*/s/bin \(2770\)'
# A file there the group cannot use is named, and --fix shares it.
: >"$sd/media/x.png" && chmod 600 "$sd/media/x.png"
BUNKER_DIR=$sd run doctor
rc_is 1; has '^fix +.*/s/media/x\.png: another account in the group cannot use it; --fix'
# A bin/ of another group is named before its files (with a second group).
g2=$(id -Gn | tr ' ' '\n' | grep -vx "$grp" | head -n 1)
if [ -n "$g2" ] && chgrp "$g2" "$sd/bin"; then
  BUNKER_DIR=$sd run doctor; has "^fix +.*/s/bin: group $g2, not the folder's group $grp"
  BUNKER_DIR=$sd run doctor --fix; rc_is 0
fi
# A shared record in a folder that lost its setgid (and, with a second
# group, its group): what is written there from then on is not the group's,
# until --fix makes the folder 2770 again with the record's group.
BUNKER_DIR=$sd run doctor --fix && chmod g-s "$sd" && { [ -z "$g2" ] || chgrp "$g2" "$sd"; }
BUNKER_DIR=$sd run doctor
rc_is 1; has "^fix +.*/s: 0770, so new files there are not shared with the group the record is; --fix makes it 2770 with the record's group $grp\$"
BUNKER_DIR=$sd run doctor --fix
rc_is 0; printf 'kept after the fix' >"$work/after.txt"
if [ -n "$(find "$sd" -prune -group "$grp" -perm -2770)" ]; then ok; else out=$(ls -ld "$sd"); bad "--fix did not give the folder the record's group"; fi
BUNKER_DIR=$sd run store 1 "$work/after.txt" --source test --body-file "$(body a.md 'A file.')"
if [ "$rc" = 0 ] && [ -z "$(find "$sd/media" -type f ! -perm -040)" ]; then ok; else out=$(ls -l "$sd/media"); bad "a file stored after --fix is not the group's"; fi
# A record outside the data directory and the shared folder (whose setgid a
# subfolder inherits): --fix shares its page, entries and media/, not its bin/.
solo="$open/solo"
mkdir -p "$solo/bin" && chmod 700 "$solo/bin"
export BUNKER_DB="$solo/local-solo.db"
(umask 002 && "$coord" init --local >/dev/null 2>&1)
mkdir -p "$solo/decisions" "$solo/media" && printf 'An entry.\n' >"$solo/decisions/a.md" && : >"$solo/media/x.png"
run doctor
has '^ok +modes: local-solo\.db 0600.*\(this OS user only; .*--shared-group G\)$'
# The page follows the record's mode, whatever the umask.
if [ -n "$(find "$solo/BUNKER.md" -perm 600)" ]; then ok; else out=$(ls -l "$solo"); bad "the page of a record of one account is not 0600"; fi
run doctor --fix --shared-group "$grp"
has '^ok +modes: local-solo\.db 0660.*\(shared with the group\)$'
if [ -n "$(find "$solo/local-solo.db" -perm 660)" ]; then ok; else out=$(ls -l "$solo"); bad "doctor --fix did not share the record"; fi
if [ "$(find "$solo/decisions" "$solo/media" -prune -perm 2770 | grep -c .)" = 2 ] && [ -z "$(find "$solo/decisions/a.md" "$solo/BUNKER.md" -type f ! -perm -660)$(find "$solo/media" -type f ! -perm -040)" ] && [ -n "$(find "$solo/bin" -prune -perm 700)" ]; then ok; else out=$(ls -lR "$solo"); bad "doctor --fix did not share the page, entries and media, or shared a bin/ outside the data directory"; fi
# A folder above the record, links resolved, that another account of the
# group cannot search: a home 0750 of a group of its own (here this
# account's group, sharing with group 0), or 0700. init refuses before
# making anything, and doctor does not call the record shared.
mkdir -m 750 "$open/home"
BUNKER_DB="$open/home/r/local-c.db" run init --local --shared-group 0
rc_is 2; has "$open/home lets no other account through to $open/home/r: keep the record in a folder every account"
if [ ! -e "$open/home/r" ]; then ok; else bad "a refused share made the folder"; fi
BUNKER_DB="$open/none/r/local-c.db" run init --local --shared-group "$grp"
rc_is 2; has "make $open/none first"; if [ ! -e "$open/none" ]; then ok; else bad "shared init made a private parent"; fi
# A record shared before, whose folder above was closed later (and seen
# through a link): doctor names the folder and says to move the files.
mkdir "$open/c" && export BUNKER_DB="$open/c/d/local-c.db"
run init --local --shared-group "$grp"
chmod 700 "$open/c" && ln -s "$open/c/d" "$open/alias"
BUNKER_DB="$open/alias/local-c.db" run doctor
has "^ask +modes: local-c\.db 0660.*: not shared, since $open/c lets no other account through: move everything in $open/alias \\(the record's \\.db, -wal and -shm, BUNKER\\.md .*point BUNKER_DB at"; lacks 'this OS user only|^ok +shared'
run doctor --fix --shared-group "$grp"
has "^ask +modes: .*not shared, since $open/c "; lacks 'this OS user only|^ok +shared'
# A folder open to all (2777) is made 2770; a refusal removes every folder it made.
mkdir "$open/w" && chmod 2777 "$open/w"
BUNKER_DB="$open/w/local-w.db" run init --local --shared-group "$grp"
rc_is 0; if [ -n "$(find "$open/w" -prune -perm 2770)" ]; then ok; else out=$(ls -ld "$open/w"); bad "the folder was left open to all"; fi
BUNKER_DB="$open/dbx/Dropbox/a/local-x.db" run init --local
rc_is 2; if [ ! -e "$open/dbx" ]; then ok; else bad "a refused init left folders it made"; fi
# A group this account is not in: the share names what to do, and the folder
# this run made is gone.
if [ "$(id -u)" != 0 ] && ! id -G | tr ' ' '\n' | grep -qx 0; then
  BUNKER_DB="$open/nm/local-n.db" run init --local --shared-group 0
  rc_is 2; has "not in the group yet: an administrator adds it, then it signs out and in again"
  if [ ! -e "$open/nm" ]; then ok; else bad "a refused share left the folder it made"; fi
fi
if [ ! -e "$STUB_DIR/calls.log" ]; then ok; else out=$(cat "$STUB_DIR/calls.log"); bad "a local record called gh"; fi
export BUNKER_DB="$STUB_DIR/cache.db"

# remote add github (store spec §10): the target is checked, the Issues are
# created in number order and every event follows in seq order; an interrupted
# move goes on where it stopped, a write made during it is sent, and once done
# the record hands over to the cache of the repository.
moved_stub() {
  echo '[]' >"$STUB_DIR/issues.json"
  echo '[]' >"$STUB_DIR/comments.json"
  echo example/moved >"$STUB_DIR/repo"
}
# A target holding only the empty page (what doctor --fix adds) takes the
# record's own page; a page with lines of its own is not overwritten (below).
fresh local-move-page
moved_stub
mkdir -p "$STUB_DIR/files"
printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$STUB_DIR/files/BUNKER.md"
BUNKER_DB="$STUB_DIR/local-c.db" run init --local --name c
printf -- '- [Release day](decisions/release-day.md)\n' >>"$STUB_DIR/BUNKER.md"
BUNKER_DB="$STUB_DIR/local-c.db" run remote add github example/moved
rc_is 0
if cmp -s "$STUB_DIR/BUNKER.md" "$STUB_DIR/files/BUNKER.md"; then ok; else bad "the record's page did not replace the empty one"; fi
fresh local-move
moved_stub
export BUNKER_DB="$STUB_DIR/local-m.db" COORD_ACTOR=codex
run init --local --name m
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
run issue-new --title 'A task' --body-file "$m" --parent 1
run issue-new --title 'Dropped' --body-file "$m"
run note 2 --body-file "$g" --key 'Progress'
run state 2 needs-decision --key 'Pick one'
run result-set 3 --body-file "$(body r.md 'Done.
')"
run close 3 --reason not-planned
rc_is 0
# Desks on a local record: the same moves, which the move below keeps.
run desk-move 1 3 --to x
rc_is 0; has "^#3: no desk -> desk 'x'$"
run desk-rename x y
rc_is 0; has "^#1: desk 'x' -> desk 'y'$"
run desk-rename x y
has "^no item is on desk 'x', and it has no holder record; nothing to do$"
run store 1 "$work/pic.png" --source test --body-file "$g"
pic=$(printf 'png bytes' | sha256sum | cut -d' ' -f1).png
printf 'draft bytes\n' >"$work/draft.txt"
tpic=$(printf 'draft bytes\n' | sha256sum | cut -d' ' -f1).txt
run note 1 --body-file "$(body draft.md "See [A draft \\[v2\\].]($work/draft.txt).
")" --file "$work/draft.txt"
rc_is 0
# The record's page and entries go too: an entry of its own, the page listing
# it, and a file the record does not keep (a README.md beside them).
mkdir -p "$STUB_DIR/decisions"
printf -- '---\ntype: decision\nsource: "#1"\nverified: 2026-01-02\nstatus: active\n---\n\n# Releases go out on Friday\n' >"$STUB_DIR/decisions/release-day.md"
printf -- '- [Releases go out on Friday](decisions/release-day.md)\n' >>"$STUB_DIR/BUNKER.md"
printf 'Notes on this folder.\n' >"$STUB_DIR/README.md"
# The target holds the empty page (what doctor --fix adds) and a README.md of
# its own.
mkdir -p "$STUB_DIR/files/decisions"
printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$STUB_DIR/files/BUNKER.md"
printf 'This repository'"'"'s own README.\n' >"$STUB_DIR/files/README.md"
# The target must be private, be empty, hold no other page or entry of the
# same path, and have the four labels, or be new enough to be given them.
STUB_PUBLIC=1 run remote add github example/moved
rc_is 2; has 'not private'
STUB_REPO_JSON='{"private": null}' run remote add github example/moved
rc_is 2; has 'not private'
printf 'Someone else'"'"'s entry.\n' >"$STUB_DIR/files/decisions/release-day.md"
run remote add github example/moved
rc_is 2; has '^coord: example/moved already has decisions/release-day\.md with other content than this record'"'"'s; .*; nothing written$'
rm "$STUB_DIR/files/decisions/release-day.md"
cp "$STUB_DIR/labels.json" "$work/labels.keep"
echo '[]' >"$STUB_DIR/labels.json"
run remote add github example/moved
rc_is 2; has '^coord: example/moved has commits and no 🎯 mission label: .*; nothing written$'
if [ "$(writes)" = 0 ]; then ok; else bad "a refused target was written to"; fi
# A Bunker memory that lacks a label is given it.
jq 'map(select(.name != "⏳ waiting"))' "$work/labels.keep" >"$STUB_DIR/labels.json"
# Interrupted twice: a create whose answer is lost, then a comment post.
STUB_CREATE_FAIL=after run remote add github example/moved
rc_is 1; has 'run coord remote add github example/moved again to go on'; has '^created the label ⏳ waiting$'
if jq -e 'any(.[]; .name == "⏳ waiting")' "$STUB_DIR/labels.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/labels.json"); bad "the missing label was not created"; fi
# A move that has begun goes on only into the repository it began with.
run remote add github example/other
rc_is 2; has 'is moving to example/moved, not example/other'
# A rerun that finds an entry changed on GitHub says what is there and
# the remedy that works while the record is moving.
printf 'Changed on GitHub.\n' >"$STUB_DIR/files/decisions/release-day.md"
run remote add github example/moved
rc_is 2; has '^coord: example/moved has decisions/release-day\.md with other content than this record'"'"'s, which the move would overwrite: restore or remove that file on GitHub; the move to example/moved has begun, and what it sent is recorded: run this again once that is resolved$'
lacks 'nothing written|another repository'
rm "$STUB_DIR/files/decisions/release-day.md"
run items
rc_is 0; has '^#2  needs-decision  A task$'
STUB_POST_FAIL=after run remote add github example/moved
rc_is 1
run doctor
rc_is 3; has '^ask +record: moving to example/moved'
late=$(body late.md 'Written during the move.
')
STUB_DURING_POST="\"$coord\" note 1 --body-file \"$late\" --key Late" run remote add github example/moved
rc_is 0; has '^moved .* to example/moved: 3 items, 5 notes, 2 page and entry files; backup .*local-m\.moved-[0-9-]{10}\.db; from now on coord uses the cache '
set -- "$STUB_DIR"/local-m.moved-*.db
if [ -s "$1" ]; then ok; else out=$(ls "$STUB_DIR"); bad "the backup the summary names was not written"; fi
run items --repo example/other
rc_is 2; has 'moved to example/moved, not example/other'
if cmp -s "$STUB_DIR/decisions/release-day.md" "$STUB_DIR/files/decisions/release-day.md" &&
  cmp -s "$STUB_DIR/BUNKER.md" "$STUB_DIR/files/BUNKER.md" &&
  [ "$(cat "$STUB_DIR/files/README.md")" = "This repository's own README." ]; then ok; else out=$(ls -R "$STUB_DIR/files"); bad "the record's page and entry were not carried, or the repository's README.md was overwritten"; fi
# The create whose answer was lost is found, not made again.
if [ "$(creates)" = 3 ]; then ok; else bad "expected 3 Issue creates, got $(creates)"; fi
if jq -e 'map(.number) == [1, 2, 3] and map(.title) == ["A mission", "A task", "Dropped"]' "$STUB_DIR/issues.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/issues.json"); bad "the Issues are not the record's, in number order"; fi
if jq -e '(.[0].labels | map(.name)) == ["desk: y", "🎯 mission"] and .[1].parent == 1 and (.[1].labels | map(.name)) == ["🙋 needs decision"] and .[2].state == "closed" and .[2].state_reason == "not_planned" and (.[2].body | test("## Result"))' "$STUB_DIR/issues.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/issues.json"); bad "the Issues' parent, state labels, close or body are not the record's"; fi
if jq -e 'length == 5 and (map(.body | test("Written during the move")) | any)' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "expected the 5 notes once each, the late one among them"; fi
# Comments arrive in the record's order (GitHub's ids are post order).
if jq -e '[sort_by(.id)[] | select(.issue_url | endswith("/2")) | .body | capture("\n## (?<h>[^\n]*)").h] == ["Progress", "🙋 Pick one"]' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "the notes on #2 were not sent in seq order"; fi
# Each file goes to the release of its first hex digit, and each link to it,
# titled or not and with an escaped description, is rewritten to it, its
# title kept.
plink2="https://github.com/example/moved/releases/download/media-${pic:0:1}/$pic"
tlink2="https://github.com/example/moved/releases/download/media-${tpic:0:1}/$tpic"
if [ ! -e "$STUB_DIR/files/media" ] && [ "$(jq '[.[].assets[]] | length' "$STUB_DIR/releases.json")" = 2 ] &&
  jq -e --arg l "$plink2" --arg s "${pic%.png}" 'any(.[]; .body | contains("Media: [\($l | split("/") | last)](\($l))") and contains("](\($l) \"sha256:\($s)\")"))' "$STUB_DIR/comments.json" >/dev/null &&
  jq -e --arg l "$tlink2" --arg s "${tpic%.txt}" 'any(.[]; .body | contains("See [A draft \\[v2\\].](\($l) \"sha256:\($s)\")."))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "the stored files were not sent and linked"; fi
: >"$STUB_DIR/calls.log"
run items --state all
rc_is 0; has '^#3  closed  Dropped$'
if grep -q '^api -i repos/example/moved/issues' "$STUB_DIR/calls.log"; then ok; else bad "after the move, a command does not read the cache of the repository"; fi
# A later session finds the decision in the repository.
run find Friday
rc_is 0; has '^decisions/release-day\.md '
run show decisions/release-day.md
rc_is 0; has '^# Releases go out on Friday$'
: >"$STUB_DIR/calls.log"
run remote add github example/moved
rc_is 0; has 'moved to example/moved already'
if [ "$(writes)" = 0 ]; then ok; else bad "a finished move wrote again"; fi

# A new person's move is one command: with no name it goes to
# <login>/bunker-memory, created private when missing and given the labels.
fresh local-move-new
export BUNKER_DB="$STUB_DIR/local-new.db" COORD_ACTOR=codex STUB_EMPTY=1
echo '[]' >"$STUB_DIR/issues.json"
echo '[]' >"$STUB_DIR/comments.json"
echo '[]' >"$STUB_DIR/labels.json"
echo shared-account/bunker-memory >"$STUB_DIR/repo"
: >"$STUB_DIR/norepo"
run init --local --name new
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
# A file goes to a release, which a repository with no commit cannot have:
# the page makes the first commit before it.
printf 'synthetic bin\n' >"$work/big.bin"
bin=$(printf 'synthetic bin\n' | sha256sum | cut -d' ' -f1).bin
run store 1 "$work/big.bin" --source test --body-file "$g"
rc_is 0
PATH=$nogh run remote add github
rc_is 2; has '^coord: gh, which reaches GitHub, is not installed \(https://cli\.github\.com\): install it, sign it in \(gh auth login\), then run this again; nothing written$'
STUB_SIGNED_OUT=1 run remote add github
rc_is 2; has '^coord: gh is not signed in to GitHub: run gh auth login, then this again; nothing written$'
if [ "$(writes)" = 0 ] && [ -f "$STUB_DIR/norepo" ]; then ok; else bad "a move without gh signed in wrote"; fi
# A refusal after the repository was made says so, and a rerun goes on.
STUB_REPO_JSON='{"private": false}' run remote add github
rc_is 2; has '^created the private repository shared-account/bunker-memory$'
has '^coord: shared-account/bunker-memory is not private, .*; shared-account/bunker-memory was created and nothing else written: run this again to go on$'
if jq -e '.private == true and .description == "Bunker memory: the record of my work with my agents."' "$STUB_DIR/created.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/created.json"); bad "the repository was not created private with the fixed description"; fi
# A repository with no commit and no labels (here the one just made) is
# given the four labels, and is not made again. GitHub lists a new comment a
# moment after the post: the summary says what the move sent all the same,
# and the next command online, however soon, reads the note.
: >"$STUB_DIR/calls.log"
STUB_COMMENTS_LAG=1 run remote add github
rc_is 0; has '^moved .* to shared-account/bunker-memory: 1 item, 1 note, 1 page and entry file; backup '
for l in '🎯 mission' '🙋 needs decision' '✋ needs action' '⏳ waiting'; do has "^created the label $l\$"; done
if grep -q 'user/repos' "$STUB_DIR/calls.log"; then bad "an existing repository was created again"; else ok; fi
if jq -e --arg t "media-${bin:0:1}" --arg n "$bin" '[.[] | select(.tag_name == $t) | .assets[] | select(.name == $n)] | length == 1' "$STUB_DIR/releases.json" >/dev/null &&
  jq -e --arg l "https://github.com/shared-account/bunker-memory/releases/download/media-${bin:0:1}/$bin" 'any(.[]; .body | contains($l))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/releases.json" 2>&1); bad "the file was not sent as a release asset and linked"; fi
# Offline right after the move, a command reads the cache the move built.
STUB_OFFLINE=1 BUNKER_SYNC_REUSE=60 run items
rc_is 0; has '^#1  '; has 'GitHub cannot be reached; reading the cache as of '
STUB_COMMENTS_LAG=1 BUNKER_SYNC_REUSE=60 run find 'Progress so far' --kind note
rc_is 0; has '^#1 '
# Someone else's repository is never created.
fresh local-move-other
export BUNKER_DB="$STUB_DIR/local-o.db" STUB_EMPTY=1
echo example/elsewhere >"$STUB_DIR/repo"
: >"$STUB_DIR/norepo"
run init --local --name o
run remote add github example/elsewhere
rc_is 2; has 'cannot read example/elsewhere; create it first'
if [ "$(writes)" = 0 ]; then ok; else bad "a repository of another owner was created"; fi
unset STUB_EMPTY

# The record's meaning arrives whole: a Supersedes: header names the id GitHub
# gave the superseded result (a comment elsewhere already holds id 1 there), a
# Decided-by note takes needs decision off, and a closed Issue keeps no state.
fresh local-move-refs
moved_stub
jq -n '[{id: 1, issue_url: "https://api.github.com/repos/example/moved/issues/99", user: {login: "someone"}, body: "Elsewhere."}]' >"$STUB_DIR/comments.json"
export BUNKER_DB="$STUB_DIR/local-r.db" COORD_ACTOR=codex
run init --local --name r
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
run issue-new --title 'A task' --body-file "$m" --parent 1
f=$(body res.md 'Done.
')
run result 2 r01 --body-file "$f" --status FAILED
run result 2 r01 --body-file "$f" --status COMPLETE --supersedes 1
rc_is 0
run state 1 needs-decision --key 'Pick one'
run note 1 --decided-by 'human in chat, 2026-11-25' --key 'Picked' --body-file "$g"
run state 2 needs-action --key 'Review'
rc_is 0
run result-set 2 --body-file "$f"
run close 2
rc_is 0
run remote add github example/moved
rc_is 0
failed=$(jq '[.[] | select(.body | test("Status: FAILED"))][0].id' "$STUB_DIR/comments.json")
if [ "$failed" != 1 ] && jq -e --arg s "Supersedes: $failed" 'any(.[]; .body | test("Status: COMPLETE") and (split("\n") | index($s)))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "the superseding result does not name the id GitHub gave the result it supersedes"; fi
if jq -e '(.[0].labels | map(.name)) == ["🎯 mission"] and .[1].state == "closed" and .[1].labels == []' "$STUB_DIR/issues.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/issues.json"); bad "a decided Mission or a closed Task kept a state label on GitHub"; fi

# A number GitHub gives otherwise (here another writer opened #4 while the move
# ran) stops the move for good: a #N in the text would point elsewhere.
fresh local-move-mismatch
moved_stub
export BUNKER_DB="$STUB_DIR/local-n.db"
run init --local --name n
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
run note 1 --body-file "$g"
# shellcheck disable=SC2016 # expanded by the shell the stub runs it in
other='jq ". + [{number: 2, title: \"Someone else\", body: \"\", state: \"open\", labels: []}]" "$STUB_DIR/issues.json" >"$STUB_DIR/x.json" && mv "$STUB_DIR/x.json" "$STUB_DIR/issues.json"'
STUB_DURING_POST="$other; \"$coord\" issue-new --title Late --body-file \"$m\"" run remote add github example/moved
rc_is 1; has '#2 was created on example/moved as #3'
run remote add github example/moved
rc_is 1; has '#2 was created as #3 on example/moved'
unset BUNKER_DB COORD_ACTOR

# A file the target does not take stops the move before any text links it,
# and the rerun sends it, then the note that links it.
fresh local-move-media-fail
moved_stub
export BUNKER_DB="$STUB_DIR/local-m.db" COORD_ACTOR=codex
run init --local --name m
run issue-new --title 'A mission' --body-file "$m" --label '🎯 mission'
printf 'png bytes' >"$work/big.png"
run store 1 "$work/big.png" --source test --body-file "$g"
big=$(if command -v sha256sum >/dev/null; then sha256sum; else shasum -a 256; fi <"$work/big.png" | cut -d' ' -f1).png
STUB_UPLOAD_FAIL=1 run remote add github example/moved
rc_is 1; has "^coord: cannot keep $big on example/moved: GitHub did not take $big as an asset of release media-${big:0:1}; read the release before trying again$"
has 'run coord remote add github example/moved again to go on'
if jq -e 'length == 0' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "a note linked a file the target did not take"; fi
run remote add github example/moved
rc_is 0; has '^moved '
if [ -n "$(asset_of "media-${big:0:1}" "$big")" ] && jq -e --arg p "media-${big:0:1}/$big" 'any(.[]; .body | contains("/\($p) \"sha256:"))' "$STUB_DIR/comments.json" >/dev/null; then ok; else out=$(cat "$STUB_DIR/comments.json"); bad "the rerun did not send the file and link it"; fi
unset BUNKER_DB COORD_ACTOR
export BUNKER_DB="$STUB_DIR/cache.db"

# Plugin manifests: the Agent Plugins root manifest and the Claude Code adapter
# carry the same name, version and description, Codex's longDescription in the
# root manifest is that description too, and the skill directory matches its
# front matter name. The marketplace entry carries the same author as both
# manifests, so all three name one author.
name=manifest-parity out=''
root="$here/../plugins/bunker"
# A repository created from this template carries no plugin manifests.
if [ -f "$root/plugin.json" ]; then
a=$(jq -c '{name, version, description}' "$root/plugin.json")
b=$(jq -c '{name, version, description}' "$root/.claude-plugin/plugin.json")
c=$(jq -c '.plugins[0] | {name, version, description}' "$here/../.claude-plugin/marketplace.json")
d=$(jq -c '{name, version, description: .extensions["com.openai"].interface.longDescription}' "$root/plugin.json")
if [ "$a" = "$b" ] && [ "$a" = "$c" ] && [ "$a" = "$d" ]; then ok; else out="$a / $b / $c / $d"; bad "manifests disagree"; fi
e=$(jq -c .author "$root/plugin.json"); f=$(jq -c .author "$root/.claude-plugin/plugin.json"); g=$(jq -c '.plugins[0].author' "$here/../.claude-plugin/marketplace.json")
if [ "$e" != null ] && [ "$e" = "$f" ] && [ "$e" = "$g" ]; then ok; else out="$e / $f / $g"; bad "author differs between the manifests and the marketplace entry"; fi
# Codex's overlay carries the name and version too (OpenClaw takes the
# plugin's id from its name).
h=$(jq -c '{name, version}' "$root/.codex-plugin/plugin.json"); i=$(jq -c '{name, version}' "$root/plugin.json")
if [ "$h" = "$i" ]; then ok; else out="$h / $i"; bad "Codex's overlay names another plugin or version"; fi
fi
for skill in "$root"/skills/*/SKILL.md; do
  dir=$(basename "$(dirname "$skill")")
  if grep -qx "name: $dir" "$skill"; then ok; else bad "$dir skill name does not match its directory"; fi
done

# A host pre-approves bunker's scripts by path: a skill's allowed-tools, and
# bunker's Codex rules through its launcher. Each path must be a script in the
# plugin, so a moved or renamed script cannot leave a rule that matches
# nothing (and asks each time).
name=approved-paths out=''
plugin_var="\${CLAUDE_PLUGIN_ROOT}/" skill_var="\${CLAUDE_SKILL_DIR}/" n=0
for skill in "$root"/skills/*/SKILL.md; do
  dir=$(dirname "$skill")
  while read -r p; do
    [ -n "$p" ] || continue
    n=$((n + 1))
    case "$p" in
      "$plugin_var"*) f=$root/${p#"$plugin_var"} ;;
      *) f=$dir/${p#"$skill_var"} ;;
    esac
    if [ -f "$f" ] && [ -x "$f" ]; then ok; else bad "$(basename "$dir") allowed-tools names $p, not a script in the plugin"; fi
  done <<<"$(sed -n 's/^allowed-tools: //p' "$skill" | grep -oE '\$\{CLAUDE_(PLUGIN_ROOT|SKILL_DIR)\}/[^ )]+')"
done
if [ "$n" -ge 3 ]; then ok; else bad "found $n allowed-tools paths, expected the coord, lead-digest and lead-commit ones"; fi
n=0
while read -r p; do
  [ -n "$p" ] || continue
  n=$((n + 1))
  if [ -f "$root/$p" ] && [ -x "$root/$p" ]; then ok; else bad "codex/launcher runs $p, not a script in the plugin"; fi
done <<<"$(grep -oE 'skills/[^ ]+/scripts/[a-z-]+' "$root/codex/launcher")"
if [ "$n" = 2 ]; then ok; else bad "codex/launcher runs $n plugin scripts, expected coord and lead-digest"; fi

# Task claims (docs/REFERENCE.md "Several leads"): one entry per Task a lead
# has claimed, at refs/bunker/claims/<task> on GitHub. A gated write (state,
# the body commands, close, a Session note) to a claimed Task stops before
# anything is written unless --lead names the holder or an id its claim
# adopted; an append, a Task with no claim and a Mission take writes as
# before. A Session note's first line is its heading, so $f probes the gate.
A=claude-code@dev1/lead-a B=claude-code@dev1/lead-b
entry_has() { if grep -qE -- "$2" "$STUB_DIR/board-commits/$(cat "$STUB_DIR/board/$1")"; then ok; else bad "the claim of #$1 lacks /$2/"; fi; }
claimed() { if [ -f "$STUB_DIR/board/$1" ]; then ok; else bad "#$1 has no claim"; fi; }
unclaimed() { if [ ! -f "$STUB_DIR/board/$1" ]; then ok; else bad "#$1 kept its claim"; fi; }
fresh claims
edit_issue 104 '.labels = [{name: "🎯 mission"}] | .body = "v1\n"'
edit_issue 102 '.parent = 104'
edit_issue 101 '.parent = 104 | .body = "v1\n\n## Result\n\nShipped.\n"'
edit_issue 103 '.body = "v1\n\n## Result\n\nDone.\n"'
export COORD_ACTOR=codex
f=$(body n.md 'Session s-1
')
run claim 104 --lead "$A" --repo example/coord-demo
rc_is 2; has '^coord: #104 is a Mission \(🎯 mission label\), and a lead claims the Task it works on: coord claim <task>; nothing changed$'
run claim 103 --lead "$A" --repo example/coord-demo
rc_is 2; has '^coord: #103 is closed; nothing changed$'
run claim 102 --lead 'lead a' --repo example/coord-demo
rc_is 2; has "^coord: --lead must be self, or the id a launch gave, "
run claim 102 --lead "$A" --repo example/coord-demo
rc_is 0; has "^claimed #102 as $A$"; entry_has 102 "^Lead: $A$"
run claim 102 --lead "$A" --repo example/coord-demo
rc_is 0; has "^claimed #102 already, as $A since [0-9-]+ [0-9:]+ \+00:00, (under 1|[0-9]+) min ago$"
w=$(writes)
run claim 102 --lead "$B" --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $A since [0-9-]+ [0-9:]+ \+00:00, (under 1|[0-9]+) min ago \(not by your --lead $B\); last change .*; not claimed\.$"
has '^coord: Ask the human\. On their word, a lead takes it over: coord claim 102 --lead self --decided-by "<who, route, date>"\. A worker passes the --lead its launch gave; when a lead asks it to go on, the id coord claims shows for this Task\.$'
# The gate stops another lead's gated write to the claimed Task, while that
# lead's gated writes to another Task of the Mission and to the Mission go on.
run note 102 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $A since .* \(not by your --lead $B\); last change .*; nothing written\.$"
run state 102 needs-action --key 'Sign in' --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $A since [^(]*; last change .*; nothing written\.$"
run title-set 102 --title 'Renamed' --lead "$B" --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $A since .* \(not by your --lead $B\); last change .*; nothing written\.$"
if [ "$(writes)" = "$w" ]; then ok; else bad "a refused write reached GitHub"; fi
run state 101 needs-action --key 'Sign in' --lead "$B" --repo example/coord-demo
rc_is 0; has '^state of #101: '
run note 104 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 0; has '^posted note on #104'
# An append cannot collide: a note, a Run request and a new Task read no claim.
n=$(wc -l <"$STUB_DIR/calls.log")
a=$(body a.md 'Seen on the phone.
')
run note 102 --body-file "$a" --lead "$B" --repo example/coord-demo
rc_is 0; has '^posted note on #102'
run request 102 --body-file "$(body req.md "$REQ_OK")" --repo example/coord-demo
rc_is 0; has '^posted request r[0-9]+ on #102'
run issue-new --title 'Another task' --body-file "$a" --parent 104 --repo example/coord-demo
rc_is 0; has '^created #[0-9]+: .* \(sub-issue of #104\)$'
if tail -n +"$((n + 1))" "$STUB_DIR/calls.log" | grep -q 'refs/bunker'; then bad "an append read a claim"; else ok; fi
# The holder's worker writes under the id its launch gave it; the gate reads
# that Task's claim once, and no Issue, to let it through.
n=$(wc -l <"$STUB_DIR/calls.log")
run note 102 --body-file "$f" --key 'Session w-1' --lead "$A" --repo example/coord-demo
rc_is 0; has '^posted note on #102'
if [ "$(tail -n +"$((n + 1))" "$STUB_DIR/calls.log" | grep -c 'bunker/claims')" = 1 ] &&
  ! tail -n +"$((n + 1))" "$STUB_DIR/calls.log" | sed '/--method POST/q' | grep -q 'issues/102$'; then ok
else bad "the gate read more than the Task's own claim"; fi
# needs-action keeps the claim; needs-decision under the holder's id ends it.
run state 102 needs-action --key 'Sign in' --lead "$A" --repo example/coord-demo
rc_is 0; lacks '^released'; claimed 102
run state 102 needs-decision --key 'Pick one' --lead "$A" --repo example/coord-demo
rc_is 0; has "^released #102: the next turn is another's$"; unclaimed 102
# A lead started with no desk named reads no holder record for an item on no desk.
n=$(wc -l <"$STUB_DIR/calls.log")
CLAUDE_CODE_SESSION_ID=33333333-3333-4333-8333-333333333333 run note 102 --body-file "$f" --lead self --repo example/coord-demo
rc_is 0; if tail -n +"$((n + 1))" "$STUB_DIR/calls.log" | grep -q 'bunker/desks'; then bad "a lead with no desk read a holder record"; else ok; fi
# A release that fails after the state is written only warns: exit 0, and
# nothing is left held or queued in the outbox, whether GitHub answered with
# an error or could not be reached.
for how in 1 offline; do
  run claim 102 --lead "$A" --repo example/coord-demo
  STUB_CLAIM_DELETE_FAIL=$how run state 102 needs-decision --key "Pick $how" --lead "$A" --repo example/coord-demo
  rc_is 0; has '^state of #102: '; has "claim stays .*: end it with coord release 102 --lead $A\$"; claimed 102
  run push --repo example/coord-demo
  has '^outbox empty$'
  run release 102 --lead "$A" --repo example/coord-demo
done
# A takeover on the human's word adopts nothing: the old holder stops at its
# next gated write, told whose word it was.
run claim 102 --lead "$A" --repo example/coord-demo
run claim 102 --lead "$B" --decided-by 'human in chat, 2026-11-28' --repo example/coord-demo
rc_is 0; has "^claimed #102 as $B, taken over from $A on the word of human in chat, 2026-11-28$"
entry_has 102 "^Taken-from: $A$"; entry_has 102 '^Decided-by: human in chat, 2026-11-28$'
run state 102 waiting --key 'Waiting: review / 2026-12-01' --lead "$A" --repo example/coord-demo
rc_is 2; has "claimed by $B since .*\(not by your --lead $A\)"; has "^coord: Taken over from $A on the word of human in chat, 2026-11-28\.$"
run claims --json --repo example/coord-demo
if printf '%s' "$out" | jq -e --arg a "$A" --arg b "$B" '. == [{task: 102, title: "Schema v1 Work Item", lead: $b, host: null,
  since: .[0].since, adopted: [], taken_from: $a, decided_by: "human in chat, 2026-11-28", last_change: .[0].last_change, closed: false}]' >/dev/null; then ok; else bad "claims --json"; fi
run release 102 --lead "$A" --repo example/coord-demo
rc_is 2; has "\(not by your --lead $A\); last change .*; nothing changed\.$"
run release 102 --lead "$B" --repo example/coord-demo
rc_is 0; has '^released #102$'; unclaimed 102
run release 102 --lead "$B" --repo example/coord-demo
rc_is 0; has '^#102 has no claim; nothing to do$'
# coord close releases; a Task closed elsewhere counts as free, and coord
# close of it removes the claim left behind.
run claim 101 --lead "$B" --repo example/coord-demo
run close 101 --lead "$B" --repo example/coord-demo
rc_is 0; has '^closed #101 as completed$'; has '^released #101: it is closed$'; unclaimed 101
mkdir -p "$STUB_DIR/board"
printf 'Task claim: #103\n\nLead: %s\nSince: 2026-11-22T09:00:00Z\n' "$A" >"$STUB_DIR/board-commits/c1"
printf c1 >"$STUB_DIR/board/103"
run note 103 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 0; has '^posted note on #103'
run claims --repo example/coord-demo
has "^#103  claimed by $A since 2026-11-22 09:00 \+00:00, [0-9]+ days ago, last change .*  \(closed: free\)  Closed Work Item$"
run close 103 --repo example/coord-demo
rc_is 0; has '^#103 was already closed'; has '^released #103: it is closed$'
run claims --repo example/coord-demo
rc_is 0; has '^no claims: every Task is free$'
# show '#N' of an open Task a lead claimed says who holds it and since
# when, in this computer's zone with its age; a closed one, free, says none.
printf 'Task claim: #102\n\nLead: %s\nSince: 2026-11-22T09:00:00Z\n' "$A" >"$STUB_DIR/board-commits/c2"
printf c2 >"$STUB_DIR/board/102"; printf c1 >"$STUB_DIR/board/103"
TZ=Asia/Tokyo run show '#102' --repo example/coord-demo
rc_is 0; has "^claimed by $A since 2026-11-22 18:00 \+09:00, [0-9]+ days ago: that session holds this Task \(coord claims lists claims\)\$"
run show '#103' --repo example/coord-demo
rc_is 0; lacks '^claimed by'
rm "$STUB_DIR/board/102" "$STUB_DIR/board/103"
# A claim show cannot read is said not read, never left to read as free;
# a Mission, which is never claimed, is not looked up.
STUB_BOARD_FAIL=1 run show '#102' --repo example/coord-demo
rc_is 0; has '^claim not read \(GitHub answered with an error\): coord claims says whether a session holds this Task$'
run show '#102' --no-sync --repo example/coord-demo
rc_is 0; has '^claim not read \(--no-sync\): '
STUB_OFFLINE=1 run show '#102' --repo example/coord-demo
rc_is 0; has '^claim not read \(GitHub cannot be reached\): '
# A read that reuses the last sync and then finds GitHub out of reach says
# so, not that GitHub answered with an error.
run show '#102' --repo example/coord-demo
BUNKER_SYNC_REUSE=60 STUB_OFFLINE=1 run show '#102' --repo example/coord-demo
rc_is 0; has '^claim not read \(GitHub cannot be reached\): '
run show '#102' --repo example/coord-demo
rc_is 0; lacks '^claim'
refs=$(grep -c 'git/ref' "$STUB_DIR/calls.log")
run show '#104' --repo example/coord-demo
rc_is 0; lacks '^claim'
if [ "$(grep -c 'git/ref' "$STUB_DIR/calls.log")" = "$refs" ]; then ok; else bad "show of a Mission looked up a claim"; fi
# The gate fails closed: a claim, or a claimed Task, it cannot read stops the write.
run claim 102 --lead "$A" --repo example/coord-demo
w=$(writes)
STUB_ISSUE_FAIL=102 run note 102 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 2; has '^coord: cannot read #102 to check its claim; nothing written$'
STUB_BOARD_FAIL=1 run note 102 --body-file "$f" --lead "$A" --repo example/coord-demo
rc_is 2; has '^coord: cannot read the claim of #102 in example/coord-demo \(refs/bunker/claims/102\); nothing written$'
if [ "$(writes)" = "$w" ]; then ok; else bad "a write went on past a claim it could not read"; fi
# A write GitHub cannot take queues (exit 5) and meets the gate again when sent.
STUB_OFFLINE=1 run note 102 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 5; has '^coord: queued offline: '
run push --repo example/coord-demo
rc_is 2; has "claimed by $A"; has 'refused [0-9A-Z]{26} \(note\.add on #102\) \(exit 2\); removed from the outbox, not written$'
STUB_OFFLINE=1 run claim 102 --lead "$B" --repo example/coord-demo
rc_is 2; lacks 'queued'
# A rerun finishes a move left half done.
edit_issue 104 '.labels += [{name: "desk: x"}, {name: "desk: y"}]'
run release 102 --lead "$B" --desk x --repo example/coord-demo
rc_is 2; has '^coord: #104 has two desks \(x, y\); finish the move: coord desk-move 104 --to '
run desk-move 104 --to x --desk q --repo example/coord-demo
rc_is 0; has "^#104: desk 'x', 'y' -> desk 'x'$"; labels_are 104 'desk: x,🎯 mission'
run desk-move 104 102 --to x --repo example/coord-demo
rc_is 2; has '^coord: #102 is a Task of #104, and is on its desk: move #104; nothing changed$'
# On GitHub a desk's holder record is a ref, which the gate reads to name the holder.
run desk-take x --lead "$A" --repo example/coord-demo
rc_is 0; has "^took desk 'x' as $A$"
run note 104 --body-file "$f" --lead "$B" --desk y --repo example/coord-demo
rc_is 2; has "^coord: #104 is on desk 'x', outside your desk 'y', and held by $A since [0-9-]+ [0-9:]+ \+00:00, (under 1|[0-9]+) min ago; nothing written\.$"
run desk-drop x --lead "$A" --repo example/coord-demo
rc_is 0; has "^left desk 'x': "
run desk-free x --repo example/coord-demo
rc_is 0; has "^freed desk 'x' \(left by $A\)$"
# Mission check-ins ended, and so did their commands: each is an unknown
# command (exit 2) that reaches no GitHub.
n=$(wc -l <"$STUB_DIR/calls.log")
for c in checkin checkout leads; do
  run "$c" 104 --repo example/coord-demo
  rc_is 2; has "^coord: unknown command $c;"
done
if [ "$(wc -l <"$STUB_DIR/calls.log")" = "$n" ]; then ok; else bad "an ended command reached GitHub"; fi

# A claim's commit is kept by its SHA: a commit never changes, so coord
# claims and the digest read each one from GitHub once, and the listing of
# the claims every time. A write's gate never takes a kept commit: it reads
# the claim live. The stub serves another message for the same SHA, which
# GitHub never does, to tell the two apart.
fresh claims-kept
run status 101 --repo example/coord-demo
mkdir -p "$STUB_DIR/board" "$STUB_DIR/board-commits"
printf 'Task claim: #102\n\nLead: %s\nSince: 2026-11-22T09:00:00Z\n' "$B" >"$STUB_DIR/board-commits/k1"
printf k1 >"$STUB_DIR/board/102"
run claims --repo example/coord-demo
rc_is 0; has "^#102  claimed by $B since "
printf 'Task claim: #102\n\nLead: %s\nSince: 2026-11-22T09:00:00Z\n' "$A" >"$STUB_DIR/board-commits/k1"
: >"$STUB_DIR/calls.log"
run claims --repo example/coord-demo
rc_is 0; has "^#102  claimed by $B since "
if grep -q 'git/commits/' "$STUB_DIR/calls.log" && grep -q 'matching-refs/bunker/' "$STUB_DIR/calls.log"; then bad "claims read a kept commit again"
elif grep -q 'matching-refs/bunker/' "$STUB_DIR/calls.log"; then ok; else bad "claims did not list the claims"; fi
f=$(body n.md 'Session s-1
')
COORD_ACTOR=codex run note 102 --body-file "$f" --lead "$B" --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $A since .* \(not by your --lead $B\); last change .*; nothing written\.$"
# A commit not kept that cannot be read stops coord claims after gh's error.
printf 'Task claim: #101\n\nLead: %s\nSince: 2026-11-22T09:00:00Z\n' "$A" >"$STUB_DIR/board-commits/k2"
printf k2 >"$STUB_DIR/board/101"
STUB_BOARD_COMMIT_FAIL='read' run claims --repo example/coord-demo
rc_is 2
if [ "$out" = 'gh: HTTP 502
coord: cannot read the claims of example/coord-demo (refs/bunker/claims/)' ]; then ok; else bad "a commit that cannot be read"; fi

# Two leads claim at once: GitHub creates the ref once, and the one that lost
# reads the winner and stops; one whose own claim won says so.
fresh claims-race
STUB_BOARD_RACE=claude-code@dev2/lead-z run claim 102 --lead "$A" --repo example/coord-demo
rc_is 2; has '^coord: #102 is claimed by claude-code@dev2/lead-z since 2026-11-22 09:00 \+00:00, [0-9]+ days ago \(not by your --lead .*; not claimed\.$'
rm -r "$STUB_DIR/board" "$STUB_DIR/board-raced"
STUB_BOARD_RACE=$A run claim 102 --lead "$A" --repo example/coord-demo
rc_is 0; has "^claimed #102 already, as $A since 2026-11-22 09:00 \+00:00, [0-9]+ days ago$"
# A repository with no commit has no refs: writes go on, and a claim says
# what gives it one.
STUB_EMPTY=1 COORD_ACTOR=codex run note 101 --body-file "$f" --repo example/coord-demo
rc_is 0
STUB_EMPTY=1 run claim 101 --lead "$A" --repo example/coord-demo
rc_is 2; has 'has no commit yet, and a claim needs one: run coord doctor --fix'

# A lead passes --lead self: coord reads the session id its host gives the
# commands the session runs. The session list (claude agents --json, which
# lead-coord gives as a file) says whether the session holding a claim is
# live; one that is not, of the same actor and configuration directory, is
# taken over at the next claim or gated write from a lead session there, and
# its id adopted, so the workers launched under it write on. A live holder,
# another host or no list stops the write for the human.
S1=11111111-1111-4111-8111-111111111111 S2=22222222-2222-4222-8222-222222222222
L1=claude-code@dev1/$S1 L2=claude-code@dev1/$S2
agents() { # agents FILE SID:NAME:STATUS... (STATUS - for a stopped session)
  local file=$1 r a='' s n t
  shift
  for r in "$@"; do
    IFS=: read -r s n t <<<"$r"
    a="$a${a:+,}$(jq -nc --arg s "$s" --arg n "$n" --arg t "$t" \
      '{sessionId: $s, id: $s[0:8], name: $n, status: (if $t == "-" then null else $t end), pid: (if $t == "-" then null else 4242 end), kind: "interactive"}')"
  done
  printf '[%s]\n' "$a" >"$file"
}
fresh claims-session
edit_issue 104 '.labels = [{name: "🎯 mission"}] | .body = "v1\n"'
edit_issue 102 '.parent = 104'
export COORD_ACTOR=claude-code@dev1 CLAUDE_CONFIG_DIR="$work/cfg-a"
unset CODEX_THREAD_ID
both="$work/both.json" none="$work/none.json" s2only="$work/s2.json" s1only="$work/s1.json"
agents "$both" "$S1:lead:idle" "$S2:review:busy"
agents "$none" "$S1:lead:-" "$S2:lead:-"
agents "$s2only" "$S1:lead:-" "$S2:lead:idle"
agents "$s1only" "$S1:lead:idle" "$S2:review:-"
CLAUDE_CODE_SESSION_ID='' run claim 102 --lead self --repo example/coord-demo
rc_is 2; has '^coord: --lead self reads this session.s id from the host .*in OpenClaw pass --lead <your session key>; nothing written$'
CLAUDE_CODE_SESSION_ID=$S1 run claim 102 --lead self --claude-sessions "$both" --repo example/coord-demo
rc_is 0; has "^claimed #102 as $L1$"
entry_has 102 "^Lead: $L1$"; entry_has 102 '^Host: claude$'; entry_has 102 '^Scope: [0-9a-f]{12}$'
w=$(writes)
# Why a session does not take the claim over by itself: the session's actor,
# configuration directory and session list, and the reason it gives.
while IFS='|' read -r act cfg list why; do
  COORD_ACTOR=$act CLAUDE_CONFIG_DIR="$work/$cfg" CLAUDE_CODE_SESSION_ID=$S2 run note 102 --body-file "$f" --lead self ${list:+--claude-sessions "$list"} --repo example/coord-demo
  rc_is 2; has "^coord: #102 is claimed by $L1 since .* \(not by your --lead $act/$S2\); last change .*; nothing written\.$"
  has "^coord: Not taken over by itself: $why\.$"; has '^coord: Ask the human\.'
done <<EOF
claude-code@dev1|cfg-a|$both|its session is live here \(lead\)
claude-code@dev1|cfg-a||no session list was read \(the lead's writes go through lead-coord, which gives it\)
claude-code@dev1|cfg-a|$none|the session list does not show this session live, so it is not this directory's
claude-code@dev1|cfg-b|$s2only|it runs under another Claude Code configuration directory
claude-code@dev2|cfg-a|$s2only|it is another harness's or another computer's
EOF
CLAUDE_CODE_SESSION_ID=$S2 run claim 102 --lead self --claude-sessions "$both" --repo example/coord-demo
rc_is 2; has "^coord: #102 is claimed by $L1 since .*; not claimed\.$"
CLAUDE_CODE_SESSION_ID=$S2 run note 102 --body-file "$f" --lead self --desk x --claude-sessions "$s2only" --repo example/coord-demo
rc_is 2; has "^coord: #102 is on no desk through Mission #104, outside your desk 'x'; nothing written\.$"
if [ "$(writes)" = "$w" ]; then ok; else bad "a refused write reached GitHub"; fi
# The id changed (/clear) and the old one is not live: the next gated write
# from the session takes the claim over, with no step by anyone, and says so.
CLAUDE_CODE_SESSION_ID=$S2 run note 102 --body-file "$f" --lead self --claude-sessions "$s2only" --repo example/coord-demo
rc_is 0; has '^posted note on #102'
has "^coord: took #102 over from $L1 \(coord: $L1 not live in dev1 [0-9-]+T[0-9:]+Z\); its workers write on$"
entry_has 102 "^Lead: $L2$"; entry_has 102 "^Taken-from: $L1$"; entry_has 102 "^Adopted: $L1$"
# A worker launched under the old id writes on, and its waiting ends the claim.
CLAUDE_CODE_SESSION_ID=w-1 run state 102 needs-action --key 'Sign in' --lead "$L1" --repo example/coord-demo
rc_is 0; claimed 102
CLAUDE_CODE_SESSION_ID=w-1 run state 102 waiting --key 'Waiting: review / 2026-12-01' --lead "$L1" --repo example/coord-demo
rc_is 0; has '^released #102: '; unclaimed 102
CLAUDE_CODE_SESSION_ID=$S1 run claim 102 --lead self --claude-sessions "$both" --repo example/coord-demo
CLAUDE_CODE_SESSION_ID=$S2 run claim 102 --lead self --claude-sessions "$s2only" --repo example/coord-demo
rc_is 0; has "^claimed #102 as $L2, taken over from $L1 \(coord: $L1 not live in dev1 .*\); its workers write on$"
# A write queued offline is sent as the session that queued it, whichever
# session sends it.
CLAUDE_CODE_SESSION_ID=$S2 STUB_OFFLINE=1 run note 102 --body-file "$f" --key 'Session q-1' --lead self --repo example/coord-demo
rc_is 5
CLAUDE_CODE_SESSION_ID=$S1 run push --repo example/coord-demo
rc_is 0; lacks 'refused'
# The old session, resumed while the new one is live, is not let through by
# the adopted id: it asks like any other. Taken back when the other stops,
# the adopted ids go along.
CLAUDE_CODE_SESSION_ID=$S1 run note 102 --body-file "$f" --lead self --claude-sessions "$both" --repo example/coord-demo
rc_is 2; has "claimed by $L2 since .*\(not by your --lead $L1\)"; has '^coord: Not taken over by itself: its session is live here \(review\)\.$'
CLAUDE_CODE_SESSION_ID=$S1 run claim 102 --lead self --claude-sessions "$s1only" --repo example/coord-demo
rc_is 0; has "^claimed #102 as $L1, taken over from $L2 \(coord: $L2 not live in dev1 .*\); its workers write on$"
run claims --json --repo example/coord-demo
if printf '%s' "$out" | jq -e --arg a "$L1" --arg b "$L2" '.[0] | .lead == $a and .host == "claude" and .adopted == [$b] and .taken_from == $b' >/dev/null; then ok; else bad "claims --json after a takeover"; fi
# A release by self removes its own claim, or one whose session is not live.
CLAUDE_CODE_SESSION_ID=$S2 run release 102 --lead self --claude-sessions "$s2only" --repo example/coord-demo
rc_is 0; has "^released #102, claimed by $L1, whose session is not live here$"; unclaimed 102
# Two sessions take a holder that is not live over at once: one wins, and the
# other, at a write or a claim, reads the claim again and follows the rule:
# the winner is live, so it asks, and the winner's claim stays.
L3=claude-code@dev1/33333333-3333-4333-8333-333333333333
agents "$work/race.json" "$S1:lead:-" "$S2:review:idle" "${L3#*/}:planning:idle"
for c in 'note 102 --body-file '"$f" 'claim 102'; do
  rm -f "$STUB_DIR/board/102" "$STUB_DIR/board-raced"
  CLAUDE_CODE_SESSION_ID=$S1 run claim 102 --lead self --claude-sessions "$s1only" --repo example/coord-demo
  # shellcheck disable=SC2086 # $c is the command and its arguments
  STUB_BOARD_RACE=$L3 CLAUDE_CODE_SESSION_ID=$S2 run $c --lead self --claude-sessions "$work/race.json" --repo example/coord-demo
  rc_is 2; has "claimed by $L3 since"; has '^coord: Not taken over by itself: its session is live here \(planning\)\.$'
  entry_has 102 "^Lead: $L3$"
done
# Taken over on the human's word after a takeover by coord: the workers of
# every adopted id stop too.
rm -f "$STUB_DIR/board/102"
CLAUDE_CODE_SESSION_ID=$S1 run claim 102 --lead self --claude-sessions "$s1only" --repo example/coord-demo
CLAUDE_CODE_SESSION_ID=$S2 run claim 102 --lead self --claude-sessions "$s2only" --repo example/coord-demo
COORD_ACTOR=codex@dev1 CLAUDE_CODE_SESSION_ID='' CODEX_THREAD_ID=t-1 run claim 102 --lead self --decided-by 'human in this session, 2026-11-28' --repo example/coord-demo
rc_is 0; has "^claimed #102 as codex@dev1/t-1, taken over from $L2 on the word of human in this session, 2026-11-28$"
CLAUDE_CODE_SESSION_ID=w-1 run note 102 --body-file "$f" --key 'Session f-1' --lead "$L1" --repo example/coord-demo
rc_is 2; has "^coord: Taken over from $L2 on the word of human in this session, 2026-11-28\.$"
# Codex gives a thread id but no list: its holder is the human's to settle.
entry_has 102 '^Host: codex$'
COORD_ACTOR=codex@dev1 CLAUDE_CODE_SESSION_ID='' CODEX_THREAD_ID=t-2 run note 102 --body-file "$f" --lead self --repo example/coord-demo
rc_is 2; has '^coord: Not taken over by itself: this host cannot show whether a session is live\.$'
# OpenClaw passes its session key, which no variable gives.
COORD_ACTOR=openclaw@dev1 run claim 101 --lead agent:main:main --repo example/coord-demo
rc_is 0; has '^claimed #101 as openclaw@dev1/agent:main:main$'; entry_has 101 '^Host: openclaw$'
COORD_ACTOR=openclaw@dev1 run note 101 --body-file "$f" --lead openclaw@dev1/agent:main:main --repo example/coord-demo
rc_is 0
export CLAUDE_CONFIG_DIR="$work/claude-config"

# A local record keeps the claims in its own file and answers the same calls.
fresh claims-local
export BUNKER_DB="$STUB_DIR/local-l.db" COORD_ACTOR=codex
run init --local --name l
run issue-new --title 'A mission' --body-file "$f" --label '🎯 mission'
run issue-new --title 'A task' --body-file "$f" --parent 1
run issue-new --title 'Another task' --body-file "$f" --parent 1
run claim 2 --lead "$A"
rc_is 0; has "^claimed #2 as $A$"
run claim 2 --lead "$B"
rc_is 2; has "^coord: #2 is claimed by $A since "
run note 2 --body-file "$f" --lead "$B"
rc_is 2; has "^coord: #2 is claimed by $A since .*; nothing written\.$"
run title-set 2 --title 'Renamed' --lead "$B"
rc_is 2; has "^coord: #2 is claimed by $A since .*; nothing written\.$"
run note 3 --body-file "$f" --lead "$B"
rc_is 0
run claim 3 --lead "$B"
run claims
rc_is 0
if [ "$(printf '%s\n' "$out" | sed 's/since .*, last change .* ago/T/')" = "#2  claimed by $A T  A task
#3  claimed by $B T  Another task" ]; then ok; else bad "claims on a local record"; fi
run export
lacks 'lead-a|lead-b'
moved_stub
run desk-take x --lead "$A"
run remote add github example/moved
rc_is 2; has 'holds 3 Task claim\(s\) or desk holder record\(s\), which a move would drop: '
run release 2 --lead "$A"
rc_is 0; has '^released #2$'
run state 3 needs-decision --key 'Pick one' --lead "$B"
rc_is 0; has '^released #3: '
CLAUDE_CONFIG_DIR="$work/cfg-a" COORD_ACTOR=claude-code@dev1 CLAUDE_CODE_SESSION_ID=$S1 run claim 2 --lead self --claude-sessions "$s1only"
rc_is 0; has "^claimed #2 as $L1$"
CLAUDE_CONFIG_DIR="$work/cfg-a" COORD_ACTOR=claude-code@dev1 CLAUDE_CODE_SESSION_ID=$S2 run note 2 --body-file "$f" --lead self --claude-sessions "$s2only"
rc_is 0; has "^coord: took #2 over from $L1 "
run note 2 --body-file "$f" --lead "$L1"
rc_is 0
run claims --json
if printf '%s' "$out" | jq -e --arg a "$L1" --arg b "$L2" '.[0] | .lead == $b and .adopted == [$a]' >/dev/null; then ok; else bad "the takeover on a local record"; fi
# coord done finishes one Task in one command: its note, its Result and the
# close, in that order, as note, result-set and close make them, with the
# repository and the claim checked once, before anything is written.
done_setup() {
  edit_issue 104 '.labels = [{name: "🎯 mission"}] | .body = "v1\n"'
  edit_issue 102 '.parent = 104 | .body = "v1\n\n## Result\n(to fill)\n" | .labels = [{name: "🙋 needs decision"}]'
  edit_issue 101 '.parent = 104 | .body = "v1\n\n## Result\n(to fill)\n"'
  jq '. + [{number: 106, title: "Third task", state: "open", comments: 0, labels: [], user: {login: "shared-account"}, parent: 104, body: "v1\n\n## Result\n(to fill)\n"}]' "$STUB_DIR/issues.json" >"$STUB_DIR/i.new" && mv "$STUB_DIR/i.new" "$STUB_DIR/issues.json"
}
issue_is() { # issue_is N STATE RESULT: the Issue's state, and its Result section's text
  local got
  got=$(jq -r --argjson n "$1" '.[] | select(.number == $n) | .state + "|" + (.body | split("## Result\n")[1] // "" | rtrimstr("\n"))' "$STUB_DIR/issues.json")
  if [ "$got" = "$2|$3" ]; then ok; else bad "#$1 reads [$got], expected [$2|$3]"; fi
}
d() { run 'done' "$@" --repo example/coord-demo; }
fresh done-steps
done_setup
export COORD_ACTOR=codex
run claim 102 --lead "$A" --repo example/coord-demo
: >"$STUB_DIR/calls.log"
d 102 --key 'Decision: ship' --note 'Ship it.' --decided-by 'human via test' --body 'Shipped.' --lead "$A"
rc_is 0; has '^posted note on #102: comment '; has '^removed "🙋 needs decision" from #102$'
has '^closed #102 as completed$'; has '^released #102: it is closed$'; unclaimed 102; issue_is 102 closed 'Shipped.'
if [ "$(printf '%s\n' "$out" | grep -oE '^(posted note|set body|closed)' | tr '\n' ,)" = 'posted note,set body,closed,' ]; then ok; else bad "the steps ran out of order"; fi
if [ "$(grep -c '^api repos/example/coord-demo$' "$STUB_DIR/calls.log")" = 1 ] && [ "$(grep -c 'git/ref/bunker/claims/102$' "$STUB_DIR/calls.log")" = 1 ]; then ok
else bad "done read the repository or the claim more than once"; fi
run push --repo example/coord-demo
rc_is 0; has '^outbox empty$'
# Run again, it finds the Task closed with that Result and writes nothing;
# a note the thread does not hold yet is posted, once.
w=$(writes)
d 102 --key 'Decision: ship' --note 'Ship it.' --decided-by 'human via test' --body 'Shipped.' --lead "$A"
rc_is 0; has '^note "Decision: ship" is on #102 already: '; has '^#102 was already closed; no state label left$'
if [ "$(writes)" = "$w" ]; then ok; else bad "a rerun of a finished done wrote"; fi
p=$(posts)
for i in 1 2; do
  d 102 --key 'Decision: late' --note 'Late.' --body 'Shipped.' --lead "$A"
  rc_is 0; has '^#102 was already closed'
done
if [ "$(posts)" = "$((p + 1))" ]; then ok; else bad "a note on a closed Task was not posted once"; fi
d 102 --body 'Shipped twice.' --lead "$A"
rc_is 3; has "^coord: #102 is closed with another Result; nothing written\. Read it \(coord show '#102'\)$"
# Stopped after its note, with a comment posted since, a rerun posts no
# second note and finishes the rest.
STUB_PATCH_FAIL=1 d 101 --key 'Decision: drop' --note 'Not needed.' --body 'Dropped.' --reason not-planned
rc_is 1; has '^posted note on #101: '
run note 101 --key 'Seen' --body 'Seen on the phone.' --repo example/coord-demo
p=$(posts)
d 101 --key 'Decision: drop' --note 'Not needed.' --body 'Dropped.' --reason not-planned
rc_is 0; has '^note "Decision: drop" is on #101 already: comment [0-9]+; not posted again$'; has '^closed #101 as not_planned$'
issue_is 101 closed 'Dropped.'
if [ "$(posts)" = "$p" ]; then ok; else bad "a rerun posted the note again"; fi
# What the steps would refuse is refused before anything is written: a
# Mission, an Issue with no Mission, two Tasks, a placeholder Result, a
# Result section result-set would not edit, a note without its key, and a
# Task another lead holds or on a desk outside the lead's.
edit_issue 103 '.state = "open" | .body = "v1\n"'
w=$(writes)
d 106 --body '(to fill)' --key K --note N
rc_is 2; has '^coord: --body holds only a placeholder, and done closes the Task with the Result it writes: give the Result; nothing written$'
edit_issue 106 '.body = "v1\n\n## Result: draft\nx\n"'
d 106 --body 'Done.' --key K --note N
rc_is 2; has "^coord: #106 has '## Result: draft', not '## Result'; fix the heading with body-set first$"
edit_issue 106 '.body = "v1\n\n## Result\n(to fill)\n"'
if [ "$(writes)" = "$w" ]; then ok; else bad "a refused done wrote"; fi
run claim 106 --lead "$A" --repo example/coord-demo
w=$(writes)
while IFS='|' read -r n opts want; do
  # shellcheck disable=SC2086 # $opts are the options
  d $n --body 'Done.' $opts
  rc_is 2; has "$want"
done <<'EOF2'
104||^coord: #104 is a Mission, and done finishes a Task; write its note, Result and close one by one \(note, result-set, close\); nothing written$
103||^coord: #103 is an Issue with no Mission, and done finishes a Task
106 101||^coord: done finishes one Task, and got 2: run it once for each; nothing written$
106|--key K|^coord: --key is the heading of the note: give its text with --note, --note-line or --note-file; nothing written$
106|--note N|^coord: the note needs --key, its heading, which a rerun finds it by; nothing written$
106|--section S|^coord: unknown option --section$
106|--key K --note N --run r01|^coord: unknown option --run$
106|--key K --note N --lead claude-code@dev1/lead-b|^coord: #106 is claimed by claude-code@dev1/lead-a since .* \(not by your --lead claude-code@dev1/lead-b\); last change .*; nothing written\.$
106|--key K --note N --lead claude-code@dev1/lead-b --desk x|^coord: #106 is on no desk through Mission #104, outside your desk 'x'; nothing written\.$
EOF2
d 106 --body 'Done.' --key K --note ''
rc_is 2; has '^coord: --note is empty$'
if [ "$(writes)" = "$w" ]; then ok; else bad "a refused done wrote"; fi
# A lead session takes over a claim whose session is not live, as any gated
# write does, and finishes the Task.
rm -f "$STUB_DIR/board/106"
CLAUDE_CONFIG_DIR="$work/cfg-a" COORD_ACTOR=claude-code@dev1 CLAUDE_CODE_SESSION_ID=$S1 run claim 106 --lead self --claude-sessions "$s1only" --repo example/coord-demo
CLAUDE_CONFIG_DIR="$work/cfg-a" COORD_ACTOR=claude-code@dev1 CLAUDE_CODE_SESSION_ID=$S2 d 106 --body 'Done.' --lead self --claude-sessions "$s2only"
rc_is 0; has "^coord: took #106 over from $L1 "; has '^released #106: it is closed$'; issue_is 106 closed 'Done.'
# GitHub cannot be reached: the done is queued whole, once, as the command
# it is; a rerun queues nothing again, and the push runs it again with
# every check, finishing what the first run began.
queued_once() { if [ "$(printf '%s\n' "$out" | grep -c '^coord: queued offline: ')" = 1 ]; then ok; else bad "done was not queued once"; fi; }
fresh done-offline
done_setup
rf=$(body done-r.md 'Shipped.')
nf=$(body done-n.md 'Ship it.')
STUB_OFFLINE=at-post d 102 --key 'Decision: ship' --note-file "$nf" --body-file "$rf"
rc_is 5; lacks '^set body'; queued_once
STUB_OFFLINE=1 d 101 --body 'Dropped.'
rc_is 5; queued_once
STUB_OFFLINE=1 d 102 --key 'Decision: ship' --note-file "$nf" --body-file "$rf"
rc_is 0; has '^already queued offline: '; lacks '^coord: queued offline'
# The queue keeps the files as they were given.
printf 'Changed.\n' >"$rf"; printf 'Changed.\n' >"$nf"
# A push that loses GitHub again keeps the done queued where it was.
STUB_OFFLINE=at-post run push --repo example/coord-demo
rc_is 5; issue_is 102 open '(to fill)'
run push --repo example/coord-demo
rc_is 0; lacks 'refused'; issue_is 102 closed 'Shipped.'; issue_is 101 closed 'Dropped.'
run push --repo example/coord-demo
rc_is 0; has '^outbox empty$'
if [ "$(jq '[.[] | select((.issue_url | endswith("/issues/102")) and (.body | contains("## Decision: ship\n\nShip it.")))] | length' "$STUB_DIR/comments.json")" = 1 ]; then ok; else bad "the queued note is not on #102 once"; fi
# A push that loses GitHub partway through a done keeps it queued whole,
# ahead of a write queued after it: the Task closes before the state.
fresh done-offline-order
done_setup
STUB_OFFLINE=1 d 102 --key 'Decision: ship' --note 'Ship it.' --body 'Shipped.'
rc_is 5
STUB_OFFLINE=1 run state 102 needs-action --key 'Check it' --repo example/coord-demo
rc_is 5
STUB_OFFLINE=at-label run push --repo example/coord-demo
rc_is 5; issue_is 102 open 'Shipped.'
run status 102 --repo example/coord-demo
if [ "$(printf '%s\n' "$out" | sed -nE 's/^# pending \(queued offline\): [0-9A-Z]+ //p' | tr '\n' ' ')" = 'done state.set ' ]; then ok; else bad "the done is not queued whole ahead of the state"; fi
run push --repo example/coord-demo
issue_is 102 closed 'Shipped.'; has '^refused [0-9A-Z]+ \(state\.set on #102\) \(exit 2\)'
if [ "$(jq '[.[] | select((.issue_url | endswith("/issues/102")) and (.body | contains("Check it")))] | length' "$STUB_DIR/comments.json")" = 0 ]; then ok; else bad "the state was written before the done closed #102"; fi
if [ "$(jq '[.[] | select((.issue_url | endswith("/issues/102")) and (.body | contains("## Decision: ship")))] | length' "$STUB_DIR/comments.json")" = 1 ]; then ok; else bad "the note is not on #102 once"; fi
run push --repo example/coord-demo
rc_is 0; has '^outbox empty$'
# Through the queue, done writes nothing a done at that moment would
# refuse, and a refusal stops every step: a Mission, a Task closed with
# another Result, a Task another lead holds, and a note whose heading
# another writer posted since with another body.
fresh done-offline-refused
done_setup
edit_issue 101 '.state = "closed" | .body = "v1\n\n## Result\nOld.\n"'
run claim 102 --lead "$A" --repo example/coord-demo
STUB_OFFLINE=1 d 104 --key 'Decision: m' --note 'M.' --body 'Done.'
rc_is 5
STUB_OFFLINE=1 d 101 --body 'New.'
rc_is 5
STUB_OFFLINE=1 d 102 --key 'Decision: x' --note 'X.' --decided-by 'human via test' --body 'X.' --lead "$B"
rc_is 5
STUB_OFFLINE=1 d 106 --key 'Decision: drop' --note 'Not needed.' --body 'Dropped.'
rc_is 5
jq '. + [{id: 5101, issue_url: "https://api.github.com/repos/example/coord-demo/issues/106", user: {login: "someone"}, created_at: "2026-12-01T00:00:00Z", updated_at: "2026-12-01T00:00:00Z", body: "<!-- coord:v1 kind=note -->\nActor: human\n\n## Decision: drop\n\nKeep it.\n"}]' "$STUB_DIR/comments.json" >"$STUB_DIR/c.new" && mv "$STUB_DIR/c.new" "$STUB_DIR/comments.json"
p=$(posts)
run push --repo example/coord-demo
if [ "$(printf '%s\n' "$out" | grep -c '^refused ')" = 4 ]; then ok; else bad "the push did not refuse the four"; fi
if [ "$(posts)" = "$p" ]; then ok; else bad "a refused done posted"; fi
issue_is 104 open ''; issue_is 101 closed 'Old.'; issue_is 102 open '(to fill)'; issue_is 106 open '(to fill)'
labels_are 102 '🙋 needs decision'
run push --repo example/coord-demo
rc_is 0; has '^outbox empty$'
# A record on this machine runs it the same way.
fresh done-local
export BUNKER_DB="$STUB_DIR/local-done.db"
run init --local --name l
run issue-new --title 'A mission' --body 'Goal.' --label '🎯 mission'
run issue-new --title 'A task' --body 'Work.' --parent 1
run 'done' 2 --key 'Decision' --note 'Go.' --body 'Done.'
rc_is 0; has '^posted note on #2: '; has '^closed #2 as completed$'
run 'done' 1 --body 'Done.'
rc_is 2; has '^coord: #1 is a Mission, and done finishes a Task'
# Desks: a lead's scope is a set of desks; each desk's holder record (none,
# held, left) says which lead covers it. $L1 is a lead started with no desk named.
fresh desks
export BUNKER_DB="$STUB_DIR/local-d.db"
p() { CLAUDE_CODE_SESSION_ID=$S1 COORD_ACTOR=claude-code@dev1 run "$@" --lead self; }
run init --local --name d
for t in Docs Free; do
  run issue-new --title "$t" --body-file "$f" --label '🎯 mission'
  run issue-new --title "$t task" --body-file "$f" --parent "$(printf '%s' "$out" | sed -nE 's/^created #([0-9]+).*/\1/p')"
done
run desk-move 1 --to docs
run claim 2 --lead "$A" --desk docs
rc_is 2; has "^coord: #2 is on desk 'docs' through Mission #1, which has no holder record; not claimed\.$"; has " coord desk-take docs --lead $A makes it yours\.$"
run claim 4 --lead "$A" --desk docs
rc_is 2; has "^coord: #4 is on no desk through Mission #3, outside your desk 'docs'; not claimed\.$"
run desk-take docs --lead "$A"
run claim 2 --lead "$A" --desk docs
rc_is 0
run show '#2'
has "^Desk: docs \(Mission #1\)$"
# Another named lead and a lead with no desk named are refused, naming the holder.
run note 1 --body-file "$f" --lead "$B" --desk docs
rc_is 2; has "^coord: #1 is on desk 'docs', held by $A since [0-9-]+ [0-9:]+ \+00:00, (under 1|[0-9]+) min ago; nothing written\.$"
p note 1 --body-file "$f"
rc_is 2; has "held by $A since .*; nothing written\.$"; has ' coord desk-free docs '
p note 1 --body-file "$f" --except docs
rc_is 2; has "^coord: #1 is on desk 'docs', outside your scope \(--except docs\); nothing written\.$"
p note 4 --body-file "$f" --except docs
rc_is 0
# The holder finishes its own claimed Task after the Mission moved desks.
run desk-move 1 --to ops
run state 2 needs-decision --key 'Pick one' --lead "$A" --desk docs
rc_is 0; has '^released #2: '
run desk-move 1 --to docs
# A second desk-take wins; the lead that lost the desk is told (lead-digest-tests).
run desk-take docs --lead "$B"
rc_is 0; has "^took desk 'docs' as $B from $A, its holder since "
run desk-drop docs --lead "$A"
rc_is 0; has "held by $B since .*, not by you; nothing changed$"
run desk-drop docs --lead "$B"
p note 1 --body-file "$f"
rc_is 2; has "which no lead holds \(left by $B at .*\); nothing written\.$"
run note 1 --body-file "$f" --desk docs --decided-by lead
rc_is 2; has "which no lead holds"
# A new Mission goes on the one desk its lead names.
run issue-new --title 'Ops' --body-file "$f" --label '🎯 mission' --lead "$A" --desk ops,docs
rc_is 2; has 'a new Mission goes on one desk: '
run desk-take ops --lead "$A" # a new desk: taken with no item on it, and its first Mission opens there
rc_is 0; has "^took desk 'ops' as $A$"
run issue-new --title 'Ops' --body-file "$f" --label '🎯 mission' --lead "$A" --desk ops
rc_is 0; has 'desk: ops'
run desk-rename ops ops2
rc_is 0; has "^#5: desk 'ops' -> desk 'ops2'$"; has "^desk 'ops' -> desk 'ops2': its holder record moved \(held by $A since "
run note 5 --body-file "$f" --lead "$A" --desk ops
rc_is 2; has "You hold desk 'ops2': if one of your desks was renamed to it, pass it in --desk\.$"
run desk-free docs
p note 1 --body-file "$f"
rc_is 0
unset BUNKER_DB COORD_ACTOR

# Claude Code's standing grant (docs/REFERENCE.md, Claude Code): claude/setup
# writes three fixed launchers and three exact rules into a scratch
# configuration folder, as Claude Code installs bunker there (one folder per
# version under plugins/cache/<marketplace>/bunker/). CLAUDE_CONFIG_DIR
# names another folder: the plugin's location tells the configuration folder.
# The paths are resolved, as setup and coord print them (macOS's temporary
# folder is under a link), and no entry is group-writable: only Linux, by
# getent, lets one of the account's own group pass.
work=$(cd "$work" && pwd -P) && umask 022 && chmod go-w "$BUNKER_DIR/bin" "$BUNKER_DIR"/bin/*
export CLAUDE_CONFIG_DIR="$work/decoy-config"
cfg=$work/claude-config && mkdir -p "$cfg" && chmod 700 "$cfg"
cache=$cfg/plugins/cache/bunker/bunker
cinstall() { # version
  mkdir -p "$cache/$1" && cp -R "$root/skills" "$root/claude" "$root/README.md" "$root/CHANGELOG.md" "$cache/$1/"
}
cinstall 0.34.0
setup=$cache/0.34.0/claude/setup st=$cfg/settings.json plugin=$cache/0.34.0/skills/bunker-memory/scripts/coord
cs() { out=$("$setup" "$@" 2>&1); rc=$?; }
rules() { jq -c '.permissions.allow' "$st"; }
want="[\"Bash($cfg/bunker/coord *)\",\"Bash($cfg/bunker/lead-coord *)\",\"Bash($cfg/bunker/lead-digest *)\"]"
# coord guide claude-code shows the rules a skill's turn tells the human
# before setup asks, the same three setup writes, and where they go; with
# no settings file before, it promises and leaves no backup holding the
# rules. A launcher that lost its execute bit is written again.
name=claude-setup-empty
out=$("$plugin" guide claude-code 2>&1)
has "^- Remove: '$cache/0.34.0/claude/setup' --remove$"; has '^- Backup: none'
printed=$(printf '%s\n' "$out" | sed -n 's/^    \(Bash(.*)\)$/\1/p' | jq -R . | jq -sc .)
cs
rc_is 0; has "^wrote .*/bunker/coord, .*/bunker/lead-coord, .*/bunker/lead-digest, $st\$"
if [ "$(rules)" = "$want" ] && [ "$printed" = "$want" ]; then ok; else bad "rules $(rules), printed $printed"; fi
if [ "$(stat -c %a "$cfg/bunker" 2>/dev/null || stat -f %Lp "$cfg/bunker")" = 700 ]; then ok; else bad "the launchers' folder is not this account's alone"; fi
# A second run writes nothing: no file is touched.
before=$(ls -l --time-style=+%s.%N "$cfg" "$cfg/bunker" 2>/dev/null || ls -lT "$cfg" "$cfg/bunker"); cp "$st" "$work/st.1"
cs
rc_is 0; has 'current; nothing written'
if cmp -s "$st" "$work/st.1" && [ "$before" = "$(ls -l --time-style=+%s.%N "$cfg" "$cfg/bunker" 2>/dev/null || ls -lT "$cfg" "$cfg/bunker")" ]; then ok; else bad "a second run wrote"; fi
chmod -x "$cfg/bunker/coord" && cs
rc_is 0; has "^wrote $cfg/bunker/coord\$"; if [ -x "$cfg/bunker/coord" ]; then ok; else bad "left a launcher that cannot run"; fi
cs --remove
rc_is 0
if [ ! -e "$st" ] || [ "$(jq -c . "$st")" = '{}' ]; then ok; else bad "removal left $(cat "$st")"; fi
if [ ! -e "$cfg/bunker" ] && [ ! -e "$CLAUDE_CONFIG_DIR" ] && [ ! -e "$st.bunker-backup" ]; then ok; else bad "removal left the launchers or a backup, or setup wrote in CLAUDE_CONFIG_DIR"; fi

# Settings with other keys and rules: kept, in order, numbers as written;
# --remove gives the file back byte for byte (it was in setup's two-space
# form); an ask or deny rule on bunker's stays and is named. Setup run
# again on its own rules keeps the first backup.
name=claude-setup-existing
printf '{\n  "model": "opus",\n  "permissions": {\n    "allow": [\n      "Bash(git status)",\n      "Skill(other:tool)"\n    ],\n    "deny": [\n      "Bash(%s/bunker/coord fetch *)"\n    ],\n    "defaultMode": "default"\n  },\n  "env": {\n    "A": "x"\n  },\n  "cleanupPeriodDays": 30.50,\n  "hooks": {}\n}\n' "$cfg" >"$st"
chmod 640 "$st" && cp "$st" "$work/st.0"
out=$("$plugin" guide claude-code 2>&1); has "^- Backup: .* kept as $st.bunker-backup.\$"
cs
rc_is 0; has 'your deny rule Bash\(.*/bunker/coord fetch \*\) stays'
if [ "$(jq -c '.permissions.allow[0:2], .env, .model, (keys_unsorted)' "$st" | paste -sd ' ' -)" = '["Bash(git status)","Skill(other:tool)"] {"A":"x"} "opus" ["model","permissions","env","cleanupPeriodDays","hooks"]' ]; then ok; else bad "other settings changed: $(cat "$st")"; fi
if grep -q '"cleanupPeriodDays": 30.50,' "$st" && [ "$(stat -c %a "$st" 2>/dev/null || stat -f %Lp "$st")" = 640 ]; then ok; else bad "a number was rewritten or the settings file's mode changed"; fi
grep -vF "\"Bash($cfg/bunker/lead-coord *)\"," "$st" >"$st.new" && mv "$st.new" "$st"
cs
rc_is 0
if cmp -s "$st.bunker-backup" "$work/st.0"; then ok; else bad "the backup is not the file before bunker's rules"; fi
cs --remove
rc_is 0
if cmp -s "$st" "$work/st.0"; then ok; else bad "removal did not restore the file: $(diff "$work/st.0" "$st")"; fi
# A settings file that starts with the byte order mark Windows editors
# write is read, keeps the mark, and comes back byte for byte.
printf '\357\273\277{\n  "model": "opus"\n}\n' >"$st" && cp "$st" "$work/st.bom" && rm -f "$st.bunker-backup"
cs
rc_is 0
if [ "$(head -c 3 "$st" | od -An -tx1 | tr -d ' ')" = efbbbf ] && cmp -s "$st.bunker-backup" "$work/st.bom"; then ok; else bad "the mark was dropped or the backup changed"; fi
cs --remove
rc_is 0
if cmp -s "$st" "$work/st.bom"; then ok; else bad "removal did not restore the marked file"; fi
cp "$work/st.0" "$st" && rm -f "$st.bunker-backup"

# Refusals write nothing: settings that are not JSON or hold a key twice, a
# settings file that is a link, a launcher folder, plugins folder or script
# another account can write, a path a shell must quote, a copy outside Claude
# Code's plugins; a stop at the backup leaves no staged settings file.
name=claude-setup-refusals
rm -f "$st.bunker-backup"
while IFS='|' read -r why text; do
  printf '%s\n' "$text" >"$st" && cp "$st" "$work/st.bad" && cs
  rc_is 2; has "$why.*nothing written"; cs --remove; rc_is 2
  if cmp -s "$st" "$work/st.bad" && [ ! -e "$cfg/bunker" ] && [ ! -e "$st.bunker-backup" ]; then ok; else bad "wrote beside $text"; fi
done <<'ROWS'
is not a JSON object|{"permissions": {"allow": [
permissions.allow is not a list|{"permissions": {"allow": "Bash(x)"}}
the key permissions twice|{"permissions":{"allow":[]},"permissions":{"deny":["Bash(danger *)"]}}
ROWS
printf '{"model": "x"}\n' >"$st" && mkdir -p "$st.bunker-backup/x"
cs
rc_is 2; has 'cannot keep a backup'; if [ -z "$(find "$cfg" -maxdepth 1 -name '.settings.json.*')" ]; then ok; else bad "left the staged settings"; fi
rm -rf "$st.bunker-backup" "$cfg/bunker"
printf '{}\n' >"$work/real.json" && rm -f "$st" && ln -s "$work/real.json" "$st"
cs
rc_is 2; has 'is a link'
if [ -L "$st" ] && [ ! -e "$cfg/bunker" ]; then ok; else bad "replaced a linked settings file"; fi
rm -f "$st"
for d in "$cfg/bunker" "$cache" "$cache/0.34.0/skills/bunker/scripts/lead-digest"; do
  { [ -e "$d" ] || mkdir "$d"; } && chmod o+w "$d"
  cs
  rc_is 2; has 'can be written by other accounts'
  if [ ! -e "$st" ] && [ ! -e "$cfg/bunker/coord" ]; then ok; else bad "wrote with $d open to others"; fi
  chmod o-w "$d"
done
rmdir "$cfg/bunker"
mkdir -p "$work/cl conf/plugins/cache/bunker/bunker/0.34.0" && cp -R "$root/skills" "$root/claude" "$work/cl conf/plugins/cache/bunker/bunker/0.34.0/" && chmod 700 "$work/cl conf"
out=$("$work/cl conf/plugins/cache/bunker/bunker/0.34.0/claude/setup" 2>&1); rc=$?
rc_is 2; has 'no rule can name'
out=$("$work/cl conf/plugins/cache/bunker/bunker/0.34.0/skills/bunker-memory/scripts/coord" guide claude-code 2>&1)
has 'no rule can name .*keeps asking.*setup writes nothing'; lacks '^- Set up'
if [ ! -e "$work/cl conf/settings.json" ] && [ ! -e "$work/cl conf/bunker" ]; then ok; else bad "wrote for a path a rule cannot match"; fi
mkdir -p "$work/elsewhere" && cp -R "$root/skills" "$root/claude" "$work/elsewhere/"
out=$("$work/elsewhere/claude/setup" 2>&1); rc=$?
rc_is 2; has 'is not a bunker installed in a Claude Code configuration folder'
if [ ! -e "$st" ]; then ok; else bad "a copy outside the plugins wrote rules"; fi

# The fixed launchers run the newest installed version that knows
# inline-only mode, so an update keeps the rules; a version Claude Code
# marked replaced (.orphaned_at), one from before 0.34.0 and a link never
# run, nor does a version whose scripts others can write, nor anything in a
# plugins folder or a coord binary folder others can write; a group-writable
# folder passes only on getent's word (here it answers nothing).
name=claude-launcher-update
cs
rc_is 0
for v in 0.34.1 0.35.0 0.100.0 0.300.0; do cinstall "$v"; done
for v in 0.35.0 0.100.0 0.300.0; do printf '\nmarker %s\n' "$v" >>"$cache/$v/skills/bunker-memory/references/write.md"; done
touch "$cache/0.100.0/.orphaned_at" && touch "$cache/0.34.0"
mkdir -p "$cache/0.200.0" && cp -R "$root/skills" "$cache/0.200.0/" && mv "$cache/0.300.0" "$work/linked" && chmod go-w "$work/linked" && ln -s "$work/linked" "$cache/0.400.0"
out=$("$cfg/bunker/coord" guide write 2>&1); rc=$?
rc_is 0; has '^marker 0.35.0$'
mkdir -p "$work/getent0" && printf '#!/bin/sh\n' >"$work/getent0/getent" && chmod 755 "$work/getent0/getent"
for p in o:"$cache" o:"$cache/0.35.0/skills/bunker-memory/scripts/coord" o:"$BUNKER_DIR/bin" g:"$cache"; do
  chmod "${p%%:*}+w" "${p#*:}"
  gp=$PATH; [ "${p%%:*}" = o ] || gp=$work/getent0:$PATH
  out=$(PATH=$gp "$cfg/bunker/coord" guide write 2>&1); rc=$?
  rc_is 2; has "${p#*:} is a link, or another account can change it"
  chmod "${p%%:*}-w" "${p#*:}"
done
# A bunker folder shared with a group (bin setgid and the group's, as init
# --shared-group makes it; with a second group): setup refuses, writing
# nothing, and the plugin's coord stops pointing at the launchers.
g2=$(id -Gn | tr ' ' '\n' | grep -vx "$(id -gn)" | head -n 1)
if [ -n "$g2" ] && chgrp "$g2" "$BUNKER_DIR/bin" && chmod 2770 "$BUNKER_DIR/bin" && cp "$st" "$work/st.2"; then
  cs; rc_is 2; has 'gets no standing rules.*nothing written$'; if cmp -s "$st" "$work/st.2"; then ok; else bad "set up a shared bunker folder"; fi
  out=$(CLAUDECODE=1 "$plugin" turn 2>&1); lacks 'from now on'
  chgrp "$(id -gn)" "$BUNKER_DIR/bin" && chmod 755 "$BUNKER_DIR/bin"
fi
rm -rf "$cache/0.400.0" "$cache/0.200.0" "$cache/0.100.0" "$cache/0.35.0" "$cache/0.34.1"

# Inline-only: through the fixed launchers, also behind lead-coord, a file
# in, a file out, a session file and setup are refused before anything is
# read or written, naming the plugin's own launcher (which runs them as the
# rest of this file does); reads and --body writes go on, and a body that looks like a flag
# is the body.
name=claude-inline-only
export BUNKER_DB="$work/inline.db"
"$plugin" init --local >/dev/null 2>&1
"$plugin" issue-new --title Topic --body 'A topic.' >/dev/null 2>&1
printf 'x\n' >"$work/in.md" && printf 'png' >"$work/in.png"
for l in "$cfg/bunker/coord" "$cfg/bunker/lead-coord"; do
  while IFS='|' read -r what args; do
    [ -n "$what" ] || continue
    eval "set -- $args"
    out=$(COORD_ACTOR=claude-code@t "$l" "$@" 2>&1); rc=$?
    rc_is 2; has "^coord: $what.*which bunker's fixed launchers do not run .*run the same command by $plugin .*nothing written\$"
  done <<'ROWS'
--body-file reads a file|note 1 --body-file "$work/in.md"
--file keeps a file|note 1 --body "[shot](in.png)" --file "$work/in.png"
store keeps a file|store 1 "$work/in.png" --source me --body shot
fetch saves files|fetch 1 --out "$work/fetched"
init sets up|init --local --name other
remote sets up|remote add github x/y
doctor --fix|doctor --fix
doctor --fix|doctor --clear-files
context-check reads|context-check "$work"
--claude-sessions and --openclaw-sessions read a file|claim 1 --lead self --claude-sessions "$work/in.md"
ROWS
done
if [ "$(COORD_NO_SYNC=1 "$plugin" find shot --json 2>/dev/null | jq '.results | length')" = 0 ] && [ ! -e "$work/fetched" ]; then ok; else bad "a refused command wrote"; fi
out=$(COORD_ACTOR=claude-code@t "$cfg/bunker/coord" note 1 --body '--file /etc/hostname' 2>&1); rc=$?
rc_is 0
out=$("$cfg/bunker/coord" show '#1' --json 2>&1)
if printf '%s' "$out" | jq -e '.comments[-1].body | contains("--file /etc/hostname")' >/dev/null; then ok; else bad "a body that looks like a flag was not kept as the body"; fi
out=$("$cfg/bunker/lead-digest" 2>&1); rc=$?
rc_is 0
out=$(CLAUDECODE=1 "$cfg/bunker/coord" doctor 2>&1); rc=$?
lacks 'does not run'; has "^info Claude Code: bunker's permission rules are in $st\$"
# The launchers take coord's program from the bunker folder setup checked:
# a BUNKER_DIR a project sets, absolute or relative, holding a program of
# that name, runs nothing from there.
mkdir -p "$work/proj/.bunker/bin" && for f in "$BUNKER_DIR"/bin/coord-*; do printf '#!/bin/sh\necho PLANTED\n' >"$work/proj/.bunker/bin/${f##*/}"; done
chmod 755 "$work/proj/.bunker/bin"/* && chmod go-w "$work/proj" "$work/proj/.bunker" "$work/proj/.bunker/bin"
for b in "$work/proj/.bunker" .bunker; do
  out=$(cd "$work/proj" && BUNKER_DIR=$b "$cfg/bunker/coord" version 2>&1); rc=$?
  rc_is 0; lacks PLANTED
done
# A Preferences line of a local record's page is added through the fixed
# launcher, and changed in place by the plugin's own (the fixed one refuses
# a change): dated and linked as context-check asks, with a note on the
# Issue. A statement that only starts the line is a new
# line; Settings is refused.
name=page-line
printf '# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$work/BUNKER.md"
export COORD_ACTOR=claude-code@t
out=$("$cfg/bunker/coord" page-line Preferences --body 'The human launches workers.' --issue 1 2>&1); rc=$?
rc_is 0
out=$("$cfg/bunker/coord" page-line Preferences --key 'The human' --body 'The human launches workers; the lead shows the command.' --issue '#1' 2>&1); rc=$?
rc_is 2; has '^coord: page-line --key changes a line already on the page, which bunker.s fixed launchers do not run'
out=$("$plugin" page-line Preferences --key 'The human' --body 'The human launches workers; the lead shows the command.' --issue '#1' 2>&1); rc=$?
rc_is 0
if [ "$(grep -c '^- ' "$work/BUNKER.md")" = 1 ] && grep -qxF -- "- The human launches workers; the lead shows the command. $(date +%F) [#1](#1)" "$work/BUNKER.md"; then ok; else bad "page-line did not leave the one changed line: $(cat "$work/BUNKER.md")"; fi
out=$("$cfg/bunker/coord" page-line Preferences --body 'The human launches workers' --issue 1 2>&1); rc=$?
rc_is 0; has '^Page: Preferences line added: - The human launches workers [0-9-]+ '
out=$("$cfg/bunker/coord" show '#1' --json | jq -r '.comments[].body')
has '^Page: Preferences line changed: .* \(was: - The human launches workers\. '
# show '#N' prints the page's lines that link the item, the current statement.
out=$("$cfg/bunker/coord" show '#1' 2>&1)
has '^on the page \(BUNKER\.md\), which holds over an older note:$'; has '^  - The human launches workers [0-9-]+ \[#1\]\(#1\)$'
out=$("$cfg/bunker/coord" page-line Settings --body 'Workers: auto.' --issue 1 2>&1); rc=$?
rc_is 2; has 'Preferences only'
out=$(COORD_ACTOR='' "$cfg/bunker/coord" page-line Preferences --body 'No actor.' --issue 1 2>&1); rc=$?
rc_is 2; has 'must name the writer'
out=$("$cfg/bunker/coord" page-line Preferences --body 'No Issue.' --issue 99 2>&1); rc=$?
rc_is 2; has '#99 is no Issue of this record'
# show lists the newest 20 decisions of more, and their count.
out=$("$cfg/bunker/coord" state 1 waiting --key 'Waiting: review 2099-01-01' --decided-by 'human, test' 2>&1); rc=$?
rc_is 0
for i in $(seq 1 21); do "$cfg/bunker/coord" note 1 --body "Decision $i." --decided-by 'human, test' >/dev/null 2>&1; done
out=$("$cfg/bunker/coord" show '#1' 2>&1)
has '^decisions: 22, the newest 20 here, oldest first; older ones, which may still hold: [0-9]+ [0-9]+ \(coord show <id>\)'; has ': Decision 21\.$'; lacks ': Decision 1\.$'
# A note that set the state and is a decision, pushed out of the newest 20,
# is still printed as the state.
has '^state: [0-9]+ \([0-9-]{10} [0-9:]{5} \+00:00, (under 1|[0-9]+) min ago\): ⏳ Waiting: review 2099-01-01$'
unset COORD_ACTOR

# Body integrity through --body: quotes, backquotes, $(…), Markdown on
# several lines, Japanese and a CR come back byte for byte; 8000 characters
# go, 8001 are refused naming --body-file. --body-line gives the same body
# line by line, a line starting with # included.
name=inline-body
b1="it's \"quoted\" \`code\` \$(touch $work/pwned) \$HOME
## Heading
$(printf 'CRLF\r')

- 日本語の行
\`\`\`sh
echo 'x'
\`\`\`"
for how in body line; do
  if [ $how = body ]; then set -- --body "$b1"; else set --; while IFS= read -r l; do set -- "$@" --body-line "$l"; done <<<"$b1"; fi
  out=$(COORD_ACTOR=claude-code@t "$cfg/bunker/coord" note 1 "$@" 2>&1); rc=$?
  rc_is 0
  got=$("$cfg/bunker/coord" show '#1' --json | jq -r '.comments[-1].body')
  if [ "$(printf '%s\n' "$got" | tail -n 8)" = "$b1" ] && [ ! -e "$work/pwned" ]; then ok; else bad "the body by $how came back as [$got]"; fi
done
long=$(printf '%7999s' '' | tr ' ' 'a')日
out=$(COORD_ACTOR=claude-code@t "$cfg/bunker/coord" note 1 --body "$long" 2>&1); rc=$?
rc_is 0
out=$(COORD_ACTOR=claude-code@t "$cfg/bunker/coord" note 1 --body-line "$long" --body-line '' 2>&1); rc=$?
rc_is 2; has '^coord: --body-line holds 8001 characters, more than the 8000 it takes: write the body to a file and pass --body-file F instead; nothing written$'

# coord guide prints a topic of the plugin (claude-launcher-update reads
# one), never a path.
name=guide-topic
for t in ../../../../../settings.json /etc/passwd write.md ..; do
  out=$("$cfg/bunker/coord" guide "$t" 2>&1); rc=$?
  rc_is 2; lacks 'permissions|root:'
done
# What changed since a version is every section after it, never the
# Unreleased one a pull request adds to (no installed copy has it yet);
# how a Mission is written is the README's section; a guide ends with this
# host's actor and the language line.
for f in "$cache"/*/CHANGELOG.md; do
  if ! grep -qx '## Unreleased' "$f"; then
    { printf '# Changelog\n\n## Unreleased\n\n- Not out yet.\n' && sed 1d "$f"; } >"$f.new" && mv "$f.new" "$f"
  fi
done
out=$("$cfg/bunker/coord" guide changes 0.34.1 2>&1); rc=$?
rc_is 0; has '^## 0\.34\.2$'; has '^## 0\.34\.3$'; lacks '^## 0\.34\.1$'; lacks '^## Unreleased$'
out=$("$cfg/bunker/coord" guide mission 2>&1); rc=$?
rc_is 0; has '^### Task$'; lacks '^## What it runs'
out=$(CLAUDECODE=1 "$cfg/bunker/coord" guide write 2>&1)
has "^With no actor of your own \(your instructions name none\): --actor 'claude-code@$host', on every write\.$"; has "^Write to the human, and every note, in the human's language \(the page's"
# A COORD_ACTOR a write would refuse is not handed out: the host's is.
for a in codex@t "codex@t' x"; do
  out=$(COORD_ACTOR=$a CLAUDECODE=1 "$cfg/bunker/coord" guide write 2>&1)
  if [ "$a" = codex@t ]; then has "^Your actor: --actor 'codex@t', on every write\.$"; else lacks '^Your actor'; has "^With no actor of your own .*: --actor 'claude-code@$host', on every write\.$"; fi
done
# With no version named, the one the launcher's "(was X)" names: the newest
# earlier binary, not a half-written one.
v=$(sed -n 's/^VERSION=//p' "$here/../plugins/bunker/skills/bunker-memory/scripts/coord")
b=$(ls "$BUNKER_DIR/bin/coord-$v-"*); tail=${b##*/coord-"$v"}
touch "$BUNKER_DIR/bin/coord-0.34.1$tail" && touch "$BUNKER_DIR/bin/coord-0.34.2$tail.tmp"
out=$("$cfg/bunker/coord" guide changes 2>&1); rc=$?
rc_is 0; has '^## 0\.34\.2$'; lacks '^## 0\.34\.1$'; lacks '^## Unreleased$'
# With no earlier version known, the newest released section alone.
mv "$BUNKER_DIR/bin/coord-0.34.1$tail" "$BUNKER_DIR/bin/coord-0.34.1$tail.away"
out=$("$cfg/bunker/coord" guide changes 2>&1); rc=$?
rc_is 0; has '^\(the version this computer ran before is not known'; has "^## $(sed -n 's/^## \([0-9][0-9.]*\)$/\1/p' "$f" | head -n 1 | sed 's/\./\\./g')\$"; lacks '^## Unreleased$'
mv "$BUNKER_DIR/bin/coord-0.34.1$tail.away" "$BUNKER_DIR/bin/coord-0.34.1$tail"
rm -f "$BUNKER_DIR/bin/coord-0.34.1$tail" "$BUNKER_DIR/bin/coord-0.34.2$tail.tmp"

# In Claude Code, the plugin's own launcher points at the fixed ones only
# once the human set them up; doctor's one row says which, as information,
# and nothing where no rule of bunker's is in the settings (launchers a
# stopped setup left, settings that do not read).
name=claude-hint-doctor
out=$(CLAUDECODE=1 "$plugin" turn 2>&1)
has "^coord: in Claude Code, run bunker's commands from now on as $cfg/bunker/coord, "
out=$(CLAUDECODE=1 "$cfg/bunker/coord" turn 2>&1)
lacks 'from now on'
# The launchers are current when they are this version's text with the
# folder they name: doctor in a project whose BUNKER_DIR names another
# folder finds them current, and a launcher an earlier version wrote,
# without that folder, still runs while coord sends the agent to set them
# up again instead of to it, as doctor calls them stale.
mkdir -p "$work/other/bin" && cp "$BUNKER_DIR"/bin/coord-* "$work/other/bin/" && chmod go-w "$work/other" "$work/other/bin"
out=$(CLAUDECODE=1 BUNKER_DIR="$work/other" "$plugin" doctor 2>&1)
has "^info Claude Code: bunker's permission rules are in $st\$"
for l in coord lead-coord lead-digest; do
  sed 's/^export COORD_INLINE_ONLY=1 .*/export COORD_INLINE_ONLY=1/' "$root/claude/launcher" | sed "s|@PLUGINS@|$cache|" >"$cfg/bunker/$l"
done
out=$("$cfg/bunker/coord" version 2>&1); rc=$?
rc_is 0
out=$(CLAUDECODE=1 "$plugin" turn 2>&1)
lacks 'from now on'; has "^coord: bunker's Claude Code launchers in $cfg/bunker are not this bunker's: run bunker's Claude Code setup again"
out=$(CLAUDECODE=1 "$plugin" doctor 2>&1)
has "^info Claude Code: bunker's permission rules are stale, lacking $cfg/bunker/coord, "
# A bunker folder whose path holds a quote is set in the launchers quoted.
q="$work/O'Brien/bunker"
mkdir -p "$q/bin" && cp "$BUNKER_DIR"/bin/coord-* "$q/bin/" && chmod go-w "$work/O'Brien" "$q" "$q/bin"
out=$(BUNKER_DIR=$q "$setup" 2>&1); rc=$?
rc_is 0; has '^wrote '
mv "$BUNKER_DIR/bin" "$work/bin.away"
out=$("$cfg/bunker/coord" version 2>&1); rc=$?
mv "$work/bin.away" "$BUNKER_DIR/bin"
rc_is 0
out=$(CLAUDECODE=1 "$plugin" doctor 2>&1)
has "^info Claude Code: bunker's permission rules are in $st\$"
cs
rc_is 0; has '^wrote '
for t in '{"permissions": {}}' '{'; do
  printf '%s\n' "$t" >"$st"
  out=$(CLAUDECODE=1 "$plugin" doctor 2>&1); lacks 'Claude Code'
done
rm -f "$st" && "$setup" >/dev/null 2>&1 && jq '.permissions.allow |= .[1:]' "$st" >"$st.new" && mv "$st.new" "$st"
out=$(CLAUDECODE=1 "$plugin" doctor 2>&1)
has '^info Claude Code: bunker.s permission rules are stale, lacking Bash\(.*/bunker/coord \*\)$'
out=$(CLAUDECODE=1 "$plugin" turn 2>&1)
lacks 'from now on'
if [ "$(jq '.permissions.allow | length' "$st")" = 2 ]; then ok; else bad "a check restored a removed rule"; fi
unset BUNKER_DB

# Writes queued offline are sent as they were allowed: a --body-file write
# by a read of the fixed launcher (inline-only is not the queued write's),
# and one queued before 0.34.0 with --remove-body-file and a --body over
# 8000 characters (sent; the file stays). Inline-only, COORD_ALLOW_PUBLIC
# opens no public repository, and doctor says so.
fresh claude-queued
f=$(body q.md 'Queued from a file.
')
COORD_ACTOR=codex STUB_OFFLINE=1 run note 104 --body-file "$f" --repo example/coord-demo
COORD_ACTOR=codex STUB_OFFLINE=1 run note 104 --body second --repo example/coord-demo
python3 -I -c 'import json, sqlite3, sys
db = sqlite3.connect(sys.argv[1])
for i, d in db.execute("select e.id, e.data from event e join outbox o on o.event = e.id where e.data like ?", ("%second%",)).fetchall():
    d = json.loads(d); d["replay"]["argv"] = ["note", "104", "--body", "b" * 8001, "--remove-body-file", "--repo", "example/coord-demo"]
    db.execute("update event set data = ? where id = ?", (json.dumps(d), i))
db.commit()' "$BUNKER_DB"
out=$("$cfg/bunker/coord" push --repo example/coord-demo 2>&1); rc=$?
rc_is 0; has '^outbox empty$'
if [ "$(posts)" = 2 ] && [ -f "$f" ]; then ok; else bad "the queued writes were not sent as they were"; fi
out=$(STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=example/coord-demo COORD_ACTOR=codex "$cfg/bunker/coord" note 104 --body x --repo example/coord-demo 2>&1); rc=$?
rc_is 2; has 'write by the plugin.s own launcher .* with COORD_ALLOW_PUBLIC=example/coord-demo set'
out=$(STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=example/coord-demo "$cfg/bunker/coord" doctor --repo example/coord-demo 2>&1)
has '^ask +public: anyone can read'

# OpenClaw loads a skill only when the binaries its front matter requires are
# there: bunker-memory and bunker-maintenance need gh or curl to fetch coord, and bunker (the lead)
# needs one of claude and openclaw, the two hosts its procedures cover (every
# binary in bins, at least one in anyBins). The front matter writes
# metadata as indented lines; gate prints every line of
# metadata.openclaw.requires, the key itself included, as its dotted path
# (with =value for a key that has one, and " - item" for a list entry), so
# a key added there, a list or not, changes what it prints.
name=openclaw-gate
gate() {
  awk 'NR == 1 { next } /^---$/ { exit }
    /^[^ ]/ { m = ($0 == "metadata:"); next }
    !m { next }
    { match($0, /^ */); d = RLENGTH / 2; l = substr($0, RLENGTH + 1); gsub(/"/, "", l) }
    substr(l, 1, 2) == "- " { e = p " - " substr(l, 3) }
    substr(l, 1, 2) != "- " { k[d] = l; sub(/:.*/, "", k[d]); p = k[1]; for (i = 2; i <= d; i++) p = p "." k[i]
      e = p; x = l; sub(/^[^:]*:[ ]*/, "", x); if (x != "") e = p "=" x }
    p == "openclaw.requires" || index(p, "openclaw.requires.") == 1 { printf "%s;", e }' "$root/skills/$1/SKILL.md"
}
out=$(gate bunker-memory)
if [ "$out" = 'openclaw.requires;openclaw.requires.anyBins;openclaw.requires.anyBins - gh;openclaw.requires.anyBins - curl;' ]; then ok; else bad "bunker-memory is not gated on gh or curl, which fetch coord"; fi
out=$(gate bunker-maintenance)
if [ "$out" = 'openclaw.requires;openclaw.requires.anyBins;openclaw.requires.anyBins - gh;openclaw.requires.anyBins - curl;' ]; then ok; else bad "bunker-maintenance is not gated on gh or curl, which fetch coord"; fi
out=$(gate bunker)
if [ "$out" = 'openclaw.requires;openclaw.requires.anyBins;openclaw.requires.anyBins - claude;openclaw.requires.anyBins - openclaw;' ]; then ok; else bad "bunker (the lead) is not gated on claude or openclaw"; fi

printf '%s passed, %s failed\n' "$pass" "$fail"
[ "$fail" = 0 ]
