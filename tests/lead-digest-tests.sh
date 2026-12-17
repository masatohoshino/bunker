#!/usr/bin/env bash
# Offline tests for skills/bunker/scripts/lead-digest over the real coord.
# The tests write GitHub's listings (open and closed Issues, each Issue's
# comments); run turns them into the files tests/stub/gh serves to coord. Stub
# claude and openclaw serve session lists; no network and no real gh.
set -uo pipefail

here=$(cd "$(dirname "$0")" && pwd)
digest="$here/../plugins/bunker/skills/bunker/scripts/lead-digest"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unset CLAUDECODE COORD_INLINE_ONLY CLAUDE_CODE_SESSION_ID CODEX_THREAD_ID COORD_ALLOW_PUBLIC COORD_ACTOR STUB_PUBLIC STUB_USER_FAIL STUB_FULL_NAME STUB_BAD_JSON STUB_OLD_NAME STUB_TOKEN STUB_NO_TOKEN STUB_OFFLINE STUB_BOARD_FAIL STUB_PAGE_NO_FILES KEEP_CACHE BUNKER_DB
# The repository is private and the token's user is "me" unless the test says so.
export COORD_REPO=example/coord TZ=UTC LEAD_DIGEST_NOW=2026-10-10T12:00:00Z STUB_USER=me BUNKER_SYNC_REUSE=0
export BUNKER_DIR="$work/bunker"
"$here/../tools/build-coord" --install || { echo 'cannot build coord' >&2; exit 1; }
pass=0 fail=0 name='' out='' rc=0

# Each host's stub sits in its own folder. The digest runs with a PATH of the
# stub gh, the hosts the test names in HOSTS (claude unless set; empty for
# none) and the tools it, coord's launcher and the stub need, so a claude or
# openclaw on this machine is not seen. jq is not among them: the lead needs
# none, and only the stubs reach it (STUB_JQ_DIR).
mkdir -p "$work/claude" "$work/openclaw" "$work/sys" "$work/jq"
ln -s "$(type -P jq)" "$work/jq/jq"
export STUB_JQ_DIR="$work/jq"
cat >"$work/claude/claude" <<'EOF'
#!/usr/bin/env bash
echo "claude $*" >>"$STUB_DIR/calls.log"
cat "$STUB_DIR/agents.json"
EOF
cat >"$work/openclaw/openclaw" <<'EOF'
#!/usr/bin/env bash
# Like the CLI, it lists only the newest sessions (100 there, 2 here) unless
# asked for all of them.
PATH="$STUB_JQ_DIR:$PATH"
case "$*" in
  'sessions --all-agents --json --limit all') cat "$STUB_DIR/openclaw.json" ;;
  'sessions --all-agents --json') jq '.sessions |= .[:2] | .hasMore = true' "$STUB_DIR/openclaw.json" ;;
  *) echo "stub openclaw: unexpected $*" >&2; exit 64 ;;
esac
EOF
chmod +x "$work/claude/claude" "$work/openclaw/openclaw"
for t in bash tr mktemp mkdir rm cat dirname uname sed grep paste head tail wc cut cksum mv find sort tar gzip; do
  ln -s "$(type -P "$t")" "$work/sys/$t"
done

issue() { # number title parent labels(comma-separated) [created-at]
  jq -n --argjson n "$1" --arg t "$2" --arg p "$3" --arg l "$4" --arg at "${5:-2026-10-09T12:00:00Z}" '{
    number: $n, title: $t, state: "open", body: "v1 (2026-10-01)\r\nbody", created_at: $at,
    labels: ($l | split(",") | map(select(. != "") | {name: .})),
    parent_issue_url: (if $p == "" then null else "https://api.github.com/repos/example/coord/issues/\($p)" end)}'
}
note() { # created-at heading [header-line [actor]] -> a coord note by the token's user, as the API returns it
  jq -n --arg at "$1" --arg h "$2" --arg x "${3:-}" --arg a "${4:-w}" \
    '{created_at: $at, updated_at: $at, user: {login: "me"},
      body: "<!-- coord:v1 kind=note -->\nActor: \($a)\n\($x | if . == "" then "" else . + "\n" end)\n## \($h)\n\nBody.\n"}'
}
closed() { # number title created-at closed-at [reason [labels [parent]]] -> a closed Issue
  jq -n --argjson n "$1" --arg t "$2" --arg c "$3" --arg x "$4" --arg r "${5:-completed}" --arg l "${6:-}" --arg p "${7:-}" \
    '{number: $n, title: $t, state: "closed", state_reason: $r, created_at: $c, closed_at: $x, updated_at: $x,
      labels: ($l | split(",") | map(select(. != "") | {name: .})),
      parent_issue_url: (if $p == "" then null else "https://api.github.com/repos/example/coord/issues/\($p)" end)}'
}
notes() { # count heading -> that many notes, a minute apart
  local i=0
  while [ "$i" -lt "$1" ]; do note "2026-10-10T09:$(printf %02d "$i"):00Z" "$2"; i=$((i + 1)); done
}
arr() { if [ $# -eq 0 ]; then echo '[]'; else printf '%s\n' "$@" | jq -s .; fi; }
fresh() {
  name=$1; export STUB_DIR="$work/$name"; mkdir -p "$STUB_DIR"
  echo '[]' >"$STUB_DIR/open2.json"; echo '[]' >"$STUB_DIR/closed.json"; echo '[]' >"$STUB_DIR/agents.json"
  echo '{"sessions": []}' >"$STUB_DIR/openclaw.json"
  echo '[]' >"$STUB_DIR/recent.json"
  echo example/coord >"$STUB_DIR/repo"
}
# What the stub serves: every Issue listed (open1, open2, closed, recent), its
# parent as the stub keeps it, and the comments of each cN.json in order.
record() {
  local f n
  jq -s 'add | unique_by(.number)
    | map(. + {parent: ((.parent_issue_url // "" | capture("/issues/(?<n>[0-9]+)$")? | .n | tonumber) // null)})' \
    "$STUB_DIR/open1.json" "$STUB_DIR/open2.json" "$STUB_DIR/closed.json" "$STUB_DIR/recent.json" >"$STUB_DIR/issues.json"
  for f in "$STUB_DIR"/c[0-9]*.json; do
    [ -f "$f" ] || continue
    n=${f##*/c}; n=${n%.json}
    jq -c --arg n "$n" '.[] | . + {issue_url: "https://api.github.com/repos/example/coord/issues/\($n)"}' "$f" || return
  done | jq -s 'to_entries | map(.value + {id: (.key + 1)})' >"$STUB_DIR/comments.json"
}
run() {
  local p="$here/stub" h repo_json
  for h in ${HOSTS-claude}; do p="$p:$work/$h"; done
  # Each run starts from an empty cache, as the digest once read GitHub
  # alone, unless KEEP_CACHE is set.
  [ -n "${KEEP_CACHE:-}" ] || rm -f "$STUB_DIR"/cache.db*
  record
  repo_json=$(jq -cn --arg f "${STUB_FULL_NAME:-}" 'if $f == "" then {} else {full_name: $f} end')
  out=$(PATH="$p:$work/sys" BUNKER_DB="$STUB_DIR/cache.db" STUB_REPO_JSON=$repo_json \
    "$digest" "$@" 2>&1); rc=$?
}
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n--- output (rc=%s)\n%s\n---\n' "$name" "$1" "$rc" "$out"; }
has() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then ok; else bad "expected /$1/"; fi; }
lacks() { if printf '%s\n' "$out" | grep -Eq -- "$1"; then bad "unexpected /$1/"; else ok; fi; }
# The lines of one section, from its heading to the next blank line.
section() { printf '%s\n' "$out" | LC_ALL=C awk -v h="$1" 'index($0, h) == 1 { on = 1; next } on && $0 == "" { exit } on'; }
section_is() { local got; got=$(section "$1"); if [ "$got" = "$2" ]; then ok; else bad "section $1 was:
$got"; fi; }

fresh groups
arr "$(issue 10 'Mission waiting on a date' '' '🎯 mission,⏳ waiting')" \
  "$(issue 11 'Task asking' 10 '🙋 needs decision')" \
  "$(issue 12 'Task on the Mac' 10 '✋ needs action')" \
  "$(issue 13 'Task running' 10 '')" \
  "$(issue 14 'Mission done' '' '🎯 mission')" >"$STUB_DIR/open1.json"
arr "$(issue 15 'Mission waiting later' '' '🎯 mission,⏳ waiting')" \
  "$(issue 16 'Mission brand new' '' '🎯 mission')" \
  "$(issue 17 'Single issue' '' '')" \
  "$(issue 19 'Mission waiting by hand' '' '🎯 mission,⏳ waiting')" \
  "$(issue 18 'A pull request' '' '' | jq '. + {pull_request: {}}')" >"$STUB_DIR/open2.json"
arr "$(note 2026-10-09T09:00:00Z '⏳ Waiting: upstream review / 2026-10-10' 'State: waiting')" >"$STUB_DIR/c10.json"
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide: ship or wait' 'State: needs-decision')" \
  "$(note 2026-10-10T11:00:00Z 'Session a3')" >"$STUB_DIR/c11.json"
arr "$(note 2026-10-10T06:00:00Z '✋ On the Mac mini: sign in' 'State: needs-action' | jq '.body |= sub("\n\n## "; "\n\n~~~md\n## Session example\n~~~\n\n## ")')" >"$STUB_DIR/c12.json"
arr "$(note 2026-10-10T08:00:00Z 'Session a1')" "$(note 2026-10-10T09:00:00Z 'Session a2')" \
  "$(note 2026-10-10T11:30:00Z 'Progress')" >"$STUB_DIR/c13.json"
# A topic's notes show in its line, so it is not taken for empty.
arr "$(note 2026-10-10T10:00:00Z 'Deploys on Thursdays')" >"$STUB_DIR/c17.json"
arr "$(note 2026-10-09T09:00:00Z '⏳ Waiting: maintainer reply / 2026-10-17' 'State: waiting')" >"$STUB_DIR/c15.json"
# #14's three Tasks and #15's one are closed.
arr "$(closed 141 'Done a' 2026-09-01T12:00:00Z 2026-09-02T12:00:00Z completed '' 14)" \
  "$(closed 142 'Done b' 2026-09-01T12:00:00Z 2026-09-02T12:00:00Z completed '' 14)" \
  "$(closed 143 'Done c' 2026-09-01T12:00:00Z 2026-09-02T12:00:00Z completed '' 14)" \
  "$(closed 151 'Done d' 2026-09-01T12:00:00Z 2026-09-02T12:00:00Z completed '' 15)" >"$STUB_DIR/closed.json"
arr "$(closed 9 'Task done' 2026-10-08T12:00:00Z 2026-10-10T10:00:00Z)" \
  "$(closed 7 'Task done earlier' 2026-10-07T12:00:00Z 2026-10-09T10:00:00Z)" >"$STUB_DIR/recent.json"
arr "$(note 2026-10-09T09:00:00Z 'Session a4')" >"$STUB_DIR/c9.json"
arr "$(note 2026-10-08T09:00:00Z 'Session a7')" >"$STUB_DIR/c7.json"
# a5 and a6 are another instance's sessions: no Session note here names them,
# and #242 does not exist here.
echo '[{"id":"a1","name":"#13-run","state":"working","status":"busy","cwd":"/w/13-run"},{"id":"a2","name":"#13-old","state":"blocked","status":null,"pid":null},{"id":"a3","name":"#11-ask","state":"blocked","status":"waiting"},
  {"id":"a4","name":"#9-done","state":"working","status":"busy"},{"id":"a5","name":"#11-other","state":"blocked","status":"waiting","waitingFor":"permission prompt"},
  {"id":"a6","name":"#242-elsewhere","state":"working","status":"busy"},{"id":"a7","name":"#7-gone","state":"blocked","status":null}]' >"$STUB_DIR/agents.json"
run
# Oldest first by when the state was set; the state note heads each, not a later Session note.
section_is '== Your turn' '#12 (in #10)  ✋ needs action  Task on the Mac
    since 6h: ✋ On the Mac mini: sign in
#11 (in #10)  🙋 needs decision  Task asking
    since 3h: 🙋 Decide: ship or wait'
# A label set by hand has no note with a date: it shows, so the date gets written.
section_is '== Waiting, due by 2026-10-10' '#19  ⏳ waiting  no date in its note  Mission waiting by hand
#10  ⏳ waiting  2026-10-10  Mission waiting on a date
    ⏳ Waiting: upstream review / 2026-10-10'
section_is '== Close candidates' '#14  tasks 3/3  Mission done'
has '^#15  v1 \(2026-10-01\)  tasks 1/1  ⏳ waiting  Mission waiting later$'
has '^#16  v1 \(2026-10-01\)  tasks 0/0  -  Mission brand new$'
section_is '== Open tasks' '#11 (in #10)  🙋 needs decision  3h in state  open 24h  last 1h  Task asking
#12 (in #10)  ✋ needs action  6h in state  open 24h  last 6h  Task on the Mac
#13 (in #10)  -  24h in state  open 24h  last 30m  Task running'
section_is '== Other open issues' '#17  -  24h in state  open 24h  comments 1  Single issue'
lacks 'A pull request'
lacks '^== Warnings'   # nor a5's permission prompt: it is not this repository's
has '#13-run  working  id=a1  13-run$'
# A job that has exited keeps state blocked but loses its status.
has '^#13-old  exited  id=a2 *$'
# A session whose Task closed is found through that Task's thread, live or
# stopped after the close.
has '^#9-done  working  id=a4  +\(task #9 is closed\)$'
has '^#7-gone  exited  id=a7  +\(task #7 is closed\)$'
has '#11-ask  blocked  id=a3'
lacks '#11-other'
has '^2 not shown: no Session note in example/coord names them$'
lacks '^open tasks with no named session'   # only #13 has the turn, and it has a session
lacks $'\r'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi

# From 80 Tasks, closed ones included, a Mission has a line asking whether
# its goal has grown, and at 100 one saying it has no place left: GitHub
# keeps at most 100 under one Issue.
fresh mission-size
arr "$(issue 20 'Mission large' '' '🎯 mission')" "$(issue 21 'Task open' 20 '')" \
  "$(issue 30 'Mission smaller' '' '🎯 mission')" "$(issue 40 'Mission full' '' '🎯 mission')" >"$STUB_DIR/open1.json"
jq -n '[(range(0; 79) | {p: 20, n: (200 + .)}), (range(0; 79) | {p: 30, n: (300 + .)}), (range(0; 100) | {p: 40, n: (400 + .)})]
  | map({number: .n, title: "Done", state: "closed", state_reason: "completed", labels: [],
         created_at: "2026-09-01T12:00:00Z", closed_at: "2026-09-02T12:00:00Z", updated_at: "2026-09-02T12:00:00Z",
         parent_issue_url: "https://api.github.com/repos/example/coord/issues/\(.p)"})' >"$STUB_DIR/closed.json"
run
section_is '== Missions in example/coord' '#20  v1 (2026-10-01)  tasks 79/80  -  Mission large
    80 of 100 Tasks, closed ones included: can the rest of the work still meet Done when? If the goal has grown, propose a successor Mission.
#30  v1 (2026-10-01)  tasks 79/79  -  Mission smaller
#40  v1 (2026-10-01)  tasks 100/100  -  Mission full
    100 of 100 Tasks, closed ones included: the Mission has no place left, and a new Task needs a successor Mission.'
run --brief
lacks 'of 100 Tasks'

fresh warnings
arr "$(issue 40 'Mission' '' '🎯 mission')" \
  "$(issue 41 'Task a' 40 '')" \
  "$(issue 42 'Task b' 40 '')" \
  "$(issue 43 'Task c' 40 '🙋 needs decision,⏳ waiting')" \
  "$(issue 44 'Task d' 40 '')" \
  "$(issue 45 'Task e' 40 '')" \
  "$(issue 46 'Task f' 40 '')" \
  "$(issue 47 'Task g' 40 '')" >"$STUB_DIR/open1.json"
# #44 asked and its label was taken off with no decision recorded; #45's was
# decided, and #46's in the same second as the question (thread order counts);
# #47's only decision came before the question, so it answers nothing.
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide' 'State: needs-decision')" \
  "$(note 2026-10-10T10:00:00Z 'Progress')" >"$STUB_DIR/c44.json"
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide' 'State: needs-decision')" \
  "$(note 2026-10-10T10:00:00Z 'Decision' 'Decided-by: human via lead terminal')" \
  "$(note 2026-10-10T10:30:00Z 'Progress')" >"$STUB_DIR/c45.json"
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide' 'State: needs-decision')" \
  "$(note 2026-10-10T09:00:00Z 'Decision' 'Decided-by: human via lead terminal')" >"$STUB_DIR/c46.json"
arr "$(note 2026-10-10T08:00:00Z 'Decision' 'Decided-by: human via lead terminal')" \
  "$(note 2026-10-10T09:00:00Z '🙋 Decide' 'State: needs-decision')" >"$STUB_DIR/c47.json"
arr "$(closed 30 'Closed task' 2026-10-01T12:00:00Z 2026-10-02T12:00:00Z completed '✋ needs action' 40)" >"$STUB_DIR/closed.json"
notes 21 Progress | jq -s . >"$STUB_DIR/c41.json"
notes 20 Progress | jq -s . >"$STUB_DIR/c42.json"
run
# Five open Tasks: no fixed limit warns about how many run at once.
section_is '== Warnings' '#41 has 21 comments (over 20)
#43 has 2 state labels (🙋 needs decision, ⏳ waiting): keep one
#30 is closed but still has ✋ needs action
#44 asked for a decision 3h ago and none is recorded, but has no needs-decision label
#47 asked for a decision 3h ago and none is recorded, but has no needs-decision label'
if [ "$(printf '%s\n' "$out" | head -n 1)" = '== Warnings' ]; then ok; else bad 'warnings come first'; fi
has '^open tasks with no named session: #41 #42 #44 #45 #46 #47$'
host=$(uname -n | cut -d. -f1 | tr '[:upper:]' '[:lower:]')
has "^\\(actor not set: pass --actor '<harness>@$host', the name of this computer, so Tasks held elsewhere can be told apart\\)\$"

# A Task claimed by a lead of another cell is held there: it leaves the list
# of Tasks with no session and shows on one line. A Session note names no
# holder, and a claim whose actor has no cell ("bare") stays listed.
claim() { # task lead since [more lines]
  mkdir -p "$STUB_DIR/board" "$STUB_DIR/board-commits"
  printf 'Task claim: #%s\n\nLead: %s\nSince: %s\n%s' "$1" "$2" "$3" "${4:-}" >"$STUB_DIR/board-commits/e$1"
  printf 'e%s' "$1" >"$STUB_DIR/board/$1"
}
desk() { # desk Lead|Left id since: its holder record
  mkdir -p "$STUB_DIR/desks" "$STUB_DIR/board-commits"
  printf 'Desk: %s\n\n%s: %s\nSince: %s\n' "$1" "$2" "$3" "$4" >"$STUB_DIR/board-commits/d$1"
  printf 'd%s' "$1" >"$STUB_DIR/desks/$1"
}
fresh cells
arr "$(issue 100 'Mission' '' '🎯 mission')" \
  "$(issue 101 'Task here' 100 '')" \
  "$(issue 102 'Task claimed there' 100 '')" \
  "$(issue 103 'Task with a Session note there' 100 '')" \
  "$(issue 104 'Task by a bare actor' 100 '')" \
  "$(issue 105 'Task with no claim' 100 '')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T08:00:00Z 'Note t1' '' 'codex@there')" >"$STUB_DIR/c102.json"
arr "$(note 2026-10-10T08:00:00Z 'Session t2' '' 'codex@there')" >"$STUB_DIR/c103.json"
claim 101 claude-code@here/h-1 2026-10-10T07:00:00Z
claim 102 codex@there/t-1 2026-10-10T07:00:00Z
claim 104 bare/b-1 2026-10-10T07:00:00Z
for how in arg env; do
  name="cells $how"
  if [ "$how" = arg ]; then COORD_ACTOR=codex@there run --actor claude-code@here; else COORD_ACTOR=claude-code@here run; fi
  has '^open tasks with no named session: #101 #103 #104 #105$'
  has '^held by other cells: #102 \(there, last 4h\)$'
  lacks 'actor not set'
done
name=cells
run
has '^open tasks with no named session: #101 #102 #103 #104 #105$'
lacks '^held by other cells'
has '^\(actor not set: '

# Flow: open Issues that are not Missions, by whose turn it is, with the time
# since they entered it; lead times of the recently closed.
fresh flow
arr "$(issue 80 'Mission' '' '🎯 mission,⏳ waiting')" \
  "$(issue 81 'Task decided' 80 '' 2026-10-08T12:00:00Z)" \
  "$(issue 82 'Task new' 80 '' 2026-10-10T08:00:00Z)" \
  "$(issue 83 'Task cleared' 80 '' 2026-10-05T12:00:00Z)" \
  "$(issue 84 'Task on the Mac' 80 '✋ needs action')" \
  "$(issue 85 'Task labelled by hand' 80 '🙋 needs decision')" \
  "$(issue 86 'Task waiting' 80 '⏳ waiting')" \
  "$(issue 87 'Single issue' '' '' 2026-10-10T11:30:00Z)" >"$STUB_DIR/open1.json"
# A decision hands the turn back to the agent, and so does a cleared state.
arr "$(note 2026-10-09T06:00:00Z '🙋 Decide' 'State: needs-decision')" \
  "$(note 2026-10-10T09:00:00Z 'Decision' 'Decided-by: human via lead terminal')" \
  "$(note 2026-10-10T09:30:00Z 'Session z1')" >"$STUB_DIR/c81.json"
arr "$(note 2026-10-10T08:30:00Z 'Session x1')" >"$STUB_DIR/c82.json"
arr "$(note 2026-10-09T12:00:00Z 'Cleared' 'State: clear')" "$(note 2026-10-09T13:00:00Z 'Session y1')" >"$STUB_DIR/c83.json"
# A session with no id is named by its sessionId.
arr "$(note 2026-10-10T06:00:00Z '✋ On the Mac mini: sign in' 'State: needs-action')" \
  "$(note 2026-10-10T07:00:00Z 'Session (s88)')" "$(note 2026-10-10T07:00:00Z 'Session (s89)')" >"$STUB_DIR/c84.json"
arr "$(note 2026-10-08T12:00:00Z '⏳ Waiting: review / 2026-10-17' 'State: waiting')" \
  "$(note 2026-10-08T13:00:00Z 'Session w1')" >"$STUB_DIR/c86.json"
# Listed by last update; Missions and pull requests are not Tasks.
arr "$(closed 91 'Task closed yesterday' 2026-10-07T12:00:00Z 2026-10-09T12:00:00Z | jq '.updated_at = "2026-10-10T11:00:00Z"')" \
  "$(closed 90 'Task closed today' 2026-10-10T08:00:00Z 2026-10-10T10:00:00Z)" \
  "$(closed 93 'Mission closed' 2026-10-01T12:00:00Z 2026-10-10T09:00:00Z completed '🎯 mission')" \
  "$(closed 94 'A pull request' 2026-10-10T07:00:00Z 2026-10-10T08:00:00Z | jq '. + {pull_request: {}}')" \
  "$(closed 92 'Task dropped' 2026-10-01T12:00:00Z 2026-10-08T12:00:00Z not_planned)" \
  "$(closed 95 'Task old' 2026-09-29T12:00:00Z 2026-09-30T12:00:00Z)" \
  "$(closed 96 'Task duplicate' 2026-10-10T11:00:00Z 2026-10-10T11:01:00Z duplicate)" >"$STUB_DIR/recent.json"
# A live session waits on a permission prompt; an exited one keeps a stale one;
# a waitingFor that is not a string is passed over.
echo '[{"id":"x1","name":"#82-new","state":"working","status":"busy","waitingFor":null},
  {"id":"w1","name":"#86-wait","state":"working","status":"busy","waitingFor":{"kind":"other"}},
  {"id":"y1","name":"#83-old","state":"blocked","status":null,"waitingFor":"permission prompt"},
  {"id":"z1","name":"#81-ask","state":"blocked","status":"waiting","waitingFor":"permission prompt"},
  {"id":null,"sessionId":"s88","name":"#88-server","state":"blocked","status":"waiting","waitingFor":"permission prompt"},
  {"id":"","sessionId":"s89","name":"#89-empty","state":"blocked","status":"waiting","waitingFor":"permission prompt"}]' >"$STUB_DIR/agents.json"
run
section_is '== Flow' "agent's turn  4  median 3h  longest 24h #83  with a live session 2
human's turn  2  median 6h  longest 6h #84  (1 with no state note)
waiting       1  median 2d  longest 2d #86
closed        2 completed, 2 not completed in the last 7 days; lead time of the 3 completed among the last 5: median 24h  longest 2d #91
  #96  took 1m  closed 59m ago  (duplicate)  Task duplicate
  #90  took 2h  closed 2h ago  Task closed today
  #91  took 2d  closed 24h ago  Task closed yesterday
  #92  took 7d  closed 2d ago  (not planned)  Task dropped
  #95  took 24h  closed 10d ago  Task old"
section_is '== Warnings' 'session #81-ask waits on a permission prompt: answer it in a terminal (claude attach z1)
session #88-server waits on a permission prompt: open it from the Claude app (session has no id)
session #89-empty waits on a permission prompt: open it from the Claude app (session has no id)'
has '^#81-ask  blocked \(permission prompt\)  id=z1'
has '^#83-old  exited  id=y1'
has '^#88-server  .*  id=no id'
has '^#89-empty  .*  id=no id'
has '^session #88-server waits on a permission prompt: open it from the Claude app \(session has no id\)$'
lacks 'claude attach null'
lacks 'claude attach )'
lacks 'id=null'

# A large record stays out of jq's argument list; lead times show the last 10 closed.
fresh large-record
arr "$(issue 31 'Task' 30 '')" >"$STUB_DIR/open1.json"
jq -n '[range(100) | {number: (800 + .), title: "T", state: "closed", state_reason: "completed", body: ("x" * 15000),
  labels: [], created_at: "2026-09-30T12:00:00Z", closed_at: "2026-10-10T10:00:00Z", updated_at: "2026-10-10T10:00:00Z"}]' >"$STUB_DIR/recent.json"
run
if [ "$rc" = 0 ]; then ok; else bad 'expected a 1.5 MB record to be processed'; fi
has '^closed        100 completed, 0 not completed in the last 7 days;'
if [ "$(printf '%s\n' "$out" | grep -c '^  #8[0-9][0-9]  took ')" = 10 ]; then ok; else bad 'expected the last 10 closed'; fi

# A label set by hand (no state note): the latest comment that is not a Session note heads it.
fresh heading-fallback
arr "$(issue 21 'Waiting' 20 '🙋 needs decision')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T09:00:00Z 'Please decide this')" "$(note 2026-10-10T11:00:00Z 'Session b2')" >"$STUB_DIR/c21.json"
run
has '^    since -: Please decide this$'

fresh sessions-not-json
arr "$(issue 31 'Task' 30 '')" >"$STUB_DIR/open1.json"
echo 'not json' >"$STUB_DIR/agents.json"
run
has 'sessions not checked'
lacks 'open tasks with no named session'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
# A claude that fails to list gives none: the digest still runs and says so.
rm "$STUB_DIR/agents.json"
run
has 'sessions not checked'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0 when claude agents fails'; fi

# Sessions per host: an OpenClaw lead reads its session store, where the key is
# the id, the label the name, and a status shows only once a run has ended.
# Each host found is read; one that gives no list is named, and the Tasks
# with no session are listed only when every host here was read.
# #122's worker ended and asked; only a session with no ended run counts as live.
# The third OpenClaw row is past the stub's window of the newest: it counts only
# when the digest asks for every session.
fresh hosts
arr "$(issue 120 'Mission' '' '🎯 mission')" \
  "$(issue 121 'Task on a coder' 120 '')" "$(issue 122 'Task coder done' 120 '🙋 needs decision')" \
  "$(issue 123 'Task on Claude Code' 120 '')" "$(issue 124 'Task with no session' 120 '')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T09:00:00Z 'Session agent:coder:subagent:u1')" >"$STUB_DIR/c121.json"
arr "$(note 2026-10-10T09:00:00Z 'Session agent:coder:subagent:u2')" >"$STUB_DIR/c122.json"
arr "$(note 2026-10-10T09:00:00Z 'Session k1')" >"$STUB_DIR/c123.json"
echo '{"count": 3, "sessions": [{"key": "agent:coder:subagent:u1", "sessionId": "o1", "label": "#121-fix", "spawnedCwd": "/w/121-fix"},
  {"key": "agent:coder:subagent:u2", "sessionId": "o2", "label": "#122-done", "status": "done", "spawnedWorkspaceDir": "/w/oc"},
  {"key": "agent:main:main", "sessionId": "o3"}]}' >"$STUB_DIR/openclaw.json"
echo '[{"id": "k1", "name": "#123-cc", "state": "working", "status": "busy", "cwd": "/w/123-cc"}]' >"$STUB_DIR/agents.json"
HOSTS=openclaw run --actor openclaw@here
section_is '== Sessions' '#121-fix  no run ended  id=agent:coder:subagent:u1  121-fix
#122-done  last run done  id=agent:coder:subagent:u2  oc
1 not shown: no Session note in example/coord names them
open tasks with no named session: #123 #124'
has "^agent's turn  3  .*  with a live session 1$"
name='hosts both'
HOSTS='claude openclaw' run --actor openclaw@here
section_is '== Sessions' '#121-fix  no run ended  id=agent:coder:subagent:u1  121-fix
#122-done  last run done  id=agent:coder:subagent:u2  oc
#123-cc  working  id=k1  123-cc
1 not shown: no Session note in example/coord names them
open tasks with no named session: #124'
has "^agent's turn  3  .*  with a live session 2$"
name='hosts one unread'
echo 'not json' >"$STUB_DIR/openclaw.json"
HOSTS='claude openclaw' run --actor openclaw@here
section_is '== Sessions' '(openclaw sessions not checked: openclaw sessions --all-agents --json --limit all gave no list)
#123-cc  working  id=k1  123-cc'
name='hosts none'
HOSTS='' run --actor openclaw@here
section_is '== Sessions' '(sessions not checked: neither claude nor openclaw found)'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi

# A failed read stops the digest instead of printing a partial picture.
fresh read-fails
arr "$(issue 51 'Task' 50 '')" >"$STUB_DIR/open1.json"
STUB_BAD_JSON=1 run
if [ "$rc" != 0 ]; then ok; else bad 'expected a failure'; fi
lacks '^== Your turn'

# Source marks: comments by someone else, through a GitHub App, or edited are
# counted per Issue in the Warnings, and still read as usual.
fresh source-marks
arr "$(issue 61 'Task' 60 '🙋 needs decision')" "$(issue 62 'Clean task' 60 '')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide' 'State: needs-decision' | jq '.user.login = "someone-else"')" \
  "$(note 2026-10-10T09:10:00Z 'Progress' | jq '.performed_via_github_app = {slug: "example-app"}')" \
  "$(note 2026-10-10T09:20:00Z 'Progress 2' | jq '.updated_at = "2026-10-10T09:30:00Z"')" \
  "$(note 2026-10-10T09:40:00Z 'Progress 3' | jq '.user.login = "someone-else"')" >"$STUB_DIR/c61.json"
arr "$(note 2026-10-10T09:00:00Z 'Progress')" >"$STUB_DIR/c62.json"
run
section_is '== Warnings' '#61 has comments to check on GitHub: app:example-app x1, author:someone-else x2, edited x1'
# The token's user is read once per run, not once per Issue or comment.
if [ "$(grep -cx 'api user' "$STUB_DIR/calls.log")" = 1 ]; then ok; else bad 'expected one gh api user per run'; fi
has '^    since 3h: 🙋 Decide$'        # a marked state note still heads the Task
STUB_USER_FAIL=1 run
section_is '== Warnings' 'comment authors not checked: cannot read the token user (gh api user)
#61 has comments to check on GitHub: app:example-app x1, edited x1'

# A public repository is named in the Warnings unless COORD_ALLOW_PUBLIC names it.
fresh public
arr "$(issue 71 'Task' 70 '')" >"$STUB_DIR/open1.json"
STUB_PUBLIC=1 run
section_is '== Warnings' 'example/coord is public: anyone can read it and add Issues and comments, and coord will not write to it (https://github.com/masatohoshino/bunker/blob/main/SECURITY.md)'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
STUB_PUBLIC=1 COORD_ALLOW_PUBLIC=Example/Coord run
lacks 'is public'

# A renamed or moved repository answers under its new name; the digest still
# reads it and says how to name it, since coord will not write through the old name.
fresh moved
arr "$(issue 71 'Task' 70 '')" >"$STUB_DIR/open1.json"
STUB_FULL_NAME=example/renamed run
section_is '== Warnings' 'example/coord (from COORD_REPO) was renamed or moved to example/renamed: coord will not write through the old name; set COORD_REPO=example/renamed'
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
has '^== Missions in example/coord$'
STUB_FULL_NAME=example/renamed run --repo example/coord
has 'example/coord \(from --repo\) was renamed or moved to example/renamed: coord will not write through the old name; pass --repo example/renamed$'
# GitHub names are case-insensitive: a different case is the same repository.
STUB_FULL_NAME=Example/Coord run
lacks 'renamed or moved'

# Without COORD_REPO the repository is <login>/bunker-memory, so a lead needs
# no export; the digest names the repository it read, and a missing one stops it.
fresh default-repo
arr "$(issue 71 'Task' 70 '')" >"$STUB_DIR/open1.json"
run
has '^== Missions in example/coord$'
COORD_REPO='' run
if [ "$rc" = 2 ]; then ok; else bad 'expected exit 2 for the missing default me/bunker-memory'; fi
# The lead sets the repository up on this message.
has '^coord: no Bunker memory on this machine, and me/bunker-memory \(the default\) does not exist or cannot be read: coord init --local makes one here'
COORD_REPO=me/bunker-memory run
if [ "$rc" = 1 ]; then ok; else bad 'expected exit 1 for the named missing repository'; fi
has "^coord: me/bunker-memory does not exist or cannot be read"
COORD_REPO='' STUB_USER_FAIL=1 run
if [ "$rc" = 2 ]; then ok; else bad 'expected exit 2 with no repository and no login'; fi
has 'set COORD_REPO'
# --repo names it on the command line, ahead of COORD_REPO.
COORD_REPO=other/elsewhere run --repo example/coord
has '^== Missions in example/coord$'
# Any other shape is refused.
for args in '--repo' 'example/coord' '--repo example/coord --repo other/elsewhere' '--actor' '--actor a@x --actor b@y' '--brief --brief'; do
  # shellcheck disable=SC2086 # each row is a word list
  run $args
  if [ "$rc" = 2 ]; then ok; else bad "expected exit 2 for: $args"; fi
  has '^usage: lead-digest'
done

# The page: the digest shows its Preferences section as it stands, each line
# indented, before the human's turn so the brief one keeps it within a host's
# cut, and, outside --brief, who changed which lines of it in the last 90
# days (context-check's age for a line), read from every commit to
# BUNKER.md in them, its lines alone of each (newest first, as GitHub lists them) back to the
# one that made it the page by adding its three section headings: of that
# one only the added lines, and nothing of the list of entries from before the page.
# A commit that adds only one heading, or removes the three and adds them
# again (a rewrite of the page, whose removed lines are the page's), is not
# that one.
fresh page
arr "$(issue 11 'Task asking' '' '🙋 needs decision')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-09T09:00:00Z '🙋 Decide: ship or wait' 'State: needs-decision')" >"$STUB_DIR/c11.json"
mkdir -p "$STUB_DIR/files"
printf -- '# Index\n\n## Settings\n\n- Workers run in auto mode. 2026-10-01 [note](https://github.com/example/coord/issues/3#issuecomment-4)\n\n## Map\n\n## Preferences\n\n- Reports to the human are in Japanese. 2026-10-09 [note](https://github.com/example/coord/issues/12#issuecomment-1)\n- Ask before a public write. 2026-10-02 [note](https://github.com/example/coord/issues/5#issuecomment-6)\n\n## Archive\n\nEarlier entries: [the archive](archive/README.md).\n' >"$STUB_DIR/files/BUNKER.md"
cat >"$STUB_DIR/page-commits.json" <<'JSON'
[
 {"sha": "aaaaaaa1111111111111111111111111111111", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-10-09T10:30:00Z"},
             "message": "page: reports in Japanese\n\nCo-authored-by: Claude <noreply@anthropic.com>"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -11,2 +11,2 @@\n-- Reports to the human are in English. 2026-09-01 [note](https://github.com/example/coord/issues/9#issuecomment-2)\n+- Reports to the human are in Japanese. 2026-10-09 [note](https://github.com/example/coord/issues/12#issuecomment-1)\n - Ask before a public write. 2026-10-02 [note](https://github.com/example/coord/issues/5#issuecomment-6)"},
            {"filename": "decisions/reports.md", "patch": "@@ -1 +1 @@\n-English\n+Japanese"}]},
 {"sha": "ccccccc3333333333333333333333333333333", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-10-08T09:00:00Z"}, "message": "Another file"},
  "files": [{"filename": "decisions/release-day.md", "patch": "@@ -1 +1 @@\n-a\n+b"}]},
 {"sha": "bbbbbbb2222222222222222222222222222222", "author": null,
  "commit": {"author": {"name": "Someone", "date": "2026-10-08T08:00:00Z"}, "message": "page: the test phone"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -3,6 +3,7 @@\n ## Settings\n \n - Workers run in auto mode. 2026-10-01 [note](https://github.com/example/coord/issues/3#issuecomment-4)\n \n ## Map\n+- The test phone is shared by lab and home. 2026-10-08 [note](https://github.com/example/coord/issues/7#issuecomment-8)\n \n ## Preferences"}]},
 {"sha": "ggggggg7777777777777777777777777777777", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-10-01T08:00:00Z"}, "message": "page: line endings"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -1,9 +1,7 @@\n # Index\n \n-## Settings\n-\n-## Map\n-\n-## Preferences\n-\n-- Ask before each push. 2026-09-02 [note](https://github.com/example/coord/issues/4#issuecomment-5)\n+## Settings\n+\n+## Map\n+\n+## Preferences\n+"}]},
 {"sha": "hhhhhhh8888888888888888888888888888888", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-09-25T08:00:00Z"}, "message": "page: the preferences back"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -3,3 +3,5 @@\n ## Settings\n \n ## Map\n+\n+## Preferences"}]},
 {"sha": "eeeeeee5555555555555555555555555555555", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-09-20T08:00:00Z"}, "message": "page: the page"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -1,3 +1,9 @@\n # Index\n \n-- [Hold](decisions/0001-hold.md) — why\n+## Settings\n+\n+## Map\n+\n+## Preferences\n+\n+- Reports to the human are in English. 2026-09-01 [note](https://github.com/example/coord/issues/9#issuecomment-2)"}]},
 {"sha": "fffffff6666666666666666666666666666666", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-08-01T08:00:00Z"}, "message": "index: hold"},
  "files": [{"filename": "BUNKER.md",
             "patch": "@@ -2,0 +3,1 @@\n+- [Hold](decisions/0001-hold.md) — why"}]},
 {"sha": "ddddddd4444444444444444444444444444444", "author": {"login": "me"},
  "commit": {"author": {"name": "Me", "date": "2026-06-01T08:00:00Z"}, "message": "page: the page"},
  "files": [{"filename": "BUNKER.md", "patch": "@@ -0,0 +1 @@\n+# Index"}]}
]
JSON
run
section_is '== Preferences (BUNKER.md)' '    - Reports to the human are in Japanese. 2026-10-09 [note](https://github.com/example/coord/issues/12#issuecomment-1)
    - Ask before a public write. 2026-10-02 [note](https://github.com/example/coord/issues/5#issuecomment-6)'
if [ "$(printf '%s\n' "$out" | grep -n '^== ' | sed -n '1,3p' | cut -d: -f2-)" = '== Preferences (BUNKER.md)
== Settings (BUNKER.md)
== Your turn (oldest first)' ] && printf '%s\n' "$out" | grep -qxF '    - Workers run in auto mode. 2026-10-01 [note](https://github.com/example/coord/issues/3#issuecomment-4)'; then ok; else bad 'expected the Preferences first, then the Settings as they stand, then the human'"'"'s turn'; fi
section_is '== Changes to the page (last 90 days)' '2026-10-09 10:30 +00:00, 25 h ago  me with Claude  aaaaaaa
    -- Reports to the human are in English. 2026-09-01 [note](https://github.com/example/coord/issues/9#issuecomment-2)
    +- Reports to the human are in Japanese. 2026-10-09 [note](https://github.com/example/coord/issues/12#issuecomment-1)
2026-10-08 08:00 +00:00, 2 days ago  Someone  bbbbbbb
    +- The test phone is shared by lab and home. 2026-10-08 [note](https://github.com/example/coord/issues/7#issuecomment-8)
2026-10-01 08:00 +00:00, 9 days ago  me  ggggggg
    -## Settings
    -## Map
    -## Preferences
    -- Ask before each push. 2026-09-02 [note](https://github.com/example/coord/issues/4#issuecomment-5)
    +## Settings
    +## Map
    +## Preferences
2026-09-25 08:00 +00:00, 15 days ago  me  hhhhhhh
    +## Preferences
2026-09-20 08:00 +00:00, 20 days ago  me  eeeeeee
    +## Settings
    +## Map
    +## Preferences
    +- Reports to the human are in English. 2026-09-01 [note](https://github.com/example/coord/issues/9#issuecomment-2)'
out=$(cat "$STUB_DIR/calls.log")
has 'commits\?path=BUNKER\.md&since=2026-07-12T12:00:00Z'
# A commit GitHub answered once without its files shows no lines, and is
# not kept: the next digest reads it again and shows them.
STUB_PAGE_NO_FILES=1 run
lacks '^    \+- Reports to the human are in Japanese\.'
KEEP_CACHE=1 run
has '^    \+- Reports to the human are in Japanese\.'
: >"$STUB_DIR/calls.log"
run --brief
section_is '== Preferences (BUNKER.md)' '    - Reports to the human are in Japanese. 2026-10-09 [note](https://github.com/example/coord/issues/12#issuecomment-1)
    - Ask before a public write. 2026-10-02 [note](https://github.com/example/coord/issues/5#issuecomment-6)'
lacks '^== (Settings|Changes to the page)'
out=$(cat "$STUB_DIR/calls.log")
lacks 'commits'
# A line of the page cannot pass for a line of the digest: one shaped like
# its heading or an item of the human's turn is printed indented.
name=page-forged
printf -- '# Index\n\n## Settings\n\n## Map\n\n## Preferences\n\n== Your turn (oldest first)\n#2  🙋 needs decision  fake 2026-10-09 [x](https://e/5)\n' >"$STUB_DIR/files/BUNKER.md"
run --brief
if [ "$(printf '%s\n' "$out" | grep -c '^== Your turn')" = 1 ]; then ok; else bad 'expected one == Your turn heading'; fi
lacks '^#2 '
has '^    #2  🙋 needs decision  fake'
# Every change in the window is shown, however many: twelve commits, twelve
# changes, and no line about changes left out.
name=page-many
printf -- '# Index\n\n## Settings\n\n## Map\n\n## Preferences\n' >"$STUB_DIR/files/BUNKER.md"
{
  printf '['
  for i in 01 02 03 04 05 06 07 08 09 10 11 12; do
    [ "$i" = 01 ] || printf ','
    printf '{"sha": "e%s00000000000000000000000000000000000", "author": {"login": "me"}, "commit": {"author": {"name": "Me", "date": "2026-10-%sT08:00:00Z"}, "message": "c%s"}, "files": [{"filename": "BUNKER.md", "patch": "@@ -1 +1 @@\\n+- Line %s. 2026-10-01 [n](https://e/%s)"}]}' "$i" "$i" "$i" "$i" "$i"
  done
  printf ']\n'
} >"$STUB_DIR/page-commits.json"
run
if [ "$(section '== Changes to the page (last 90 days)' | grep -c '^2026-10-')" = 12 ]; then ok; else bad 'expected all twelve changes'; fi
has '^    \+- Line 01\. 2026-10-01'
lacks 'not shown: read the history'
# An index from before the page, and no page at all, name doctor.
name=page-old
printf -- '# Index\n\n- [Hold](decisions/0001-hold.md) — why\n' >"$STUB_DIR/files/BUNKER.md"
run
section_is '== Preferences (BUNKER.md)' '(BUNKER.md has no Preferences section yet: coord doctor names the next step)'
name=page-none
rm -rf "$STUB_DIR/files"
run
section_is '== Preferences (BUNKER.md)' '(no BUNKER.md: coord doctor names the next step)'
lacks '^== Changes to the page'
export STUB_DIR="$work/groups"

# --brief: only the warnings, the Preferences, the human's turn and what is due, and no
# sessions read. The installed coord is wrapped to log what the digest asks of it.
name=brief
export STUB_DIR="$work/groups"
: >"$STUB_DIR/calls.log"
for cb in "$BUNKER_DIR"/bin/coord-*; do :; done
mv "$cb" "$cb.real"
# shellcheck disable=SC2016 # the wrapper expands these when it runs
printf '#!/bin/sh\necho "coord $*" >>"$STUB_DIR/calls.log"\nexec "%s.real" "$@"\n' "$cb" >"$cb"
chmod +x "$cb"
run --brief
mv "$cb.real" "$cb"
section_is '== Your turn (oldest first)' '#12 (in #10)  ✋ needs action  Task on the Mac
    since 6h: ✋ On the Mac mini: sign in
#11 (in #10)  🙋 needs decision  Task asking
    since 3h: 🙋 Decide: ship or wait'
has '^#10  ⏳ waiting  2026-10-10  Mission waiting on a date$'
lacks '^== (Warnings|Close candidates|Flow|Missions|Open tasks|Sessions)'
out=$(cat "$STUB_DIR/calls.log")
lacks '^claude '
has '^coord lead-digest --brief$'
lacks 'sessions'
# It keeps the warnings about whom to trust and drops the upkeep ones.
export STUB_DIR="$work/source-marks"
STUB_PUBLIC=1 run --brief
section_is '== Warnings' 'example/coord is public: anyone can read it and add Issues and comments, and coord will not write to it (https://github.com/masatohoshino/bunker/blob/main/SECURITY.md)
#61 has comments to check on GitHub: app:example-app x1, author:someone-else x2, edited x1'
export STUB_DIR="$work/groups"

# A record on this machine reads the same through coord: the same sections,
# no warning about comment authors (it has no GitHub users), and no gh call.
name=local
export STUB_DIR="$work/local"
mkdir -p "$STUB_DIR"
echo '[]' >"$STUB_DIR/agents.json"
printf 'v1\n\nShip it.\n' >"$STUB_DIR/body.md"
printf '## 🙋 Decide: ship or wait\n\nBody.\n' >"$STUB_DIR/note.md"
lc() { BUNKER_DB="$STUB_DIR/local-x.db" COORD_REPO='' COORD_ACTOR=w PATH="$here/stub:$PATH" \
  "$here/../plugins/bunker/skills/bunker-memory/scripts/coord" "$@" >/dev/null; }
lc init --local
lc issue-new --title Mission --body-file "$STUB_DIR/body.md" --label '🎯 mission'
lc issue-new --title 'Task asking' --body-file "$STUB_DIR/body.md" --parent 1
lc state 2 needs-decision --key 'Decide: ship or wait' --body-file "$STUB_DIR/note.md"
# Its page is BUNKER.md beside the record.
mkdir -p "$STUB_DIR"
printf -- '# Index\n\n## Settings\n\n## Map\n\n## Preferences\n\n- Plain words in reports. 2026-10-01 [note](https://e/1)\n' >"$STUB_DIR/BUNKER.md"
lc page-line Preferences --body 'Reports stay short.' --issue 1
out=$(PATH="$here/stub:$work/claude:$work/sys" BUNKER_DB="$STUB_DIR/local-x.db" COORD_REPO='' LEAD_DIGEST_NOW='' \
  "$digest" 2>&1); rc=$?
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
section_is '== Your turn (oldest first)' '#2 (in #1)  🙋 needs decision  Task asking
    since 0m: 🙋 Decide: ship or wait'
section_is '== Missions in local/default' '#1  v1  tasks 0/1  -  Mission'
lacks '^== Warnings'
section_is '== Preferences (BUNKER.md)' "    - Plain words in reports. 2026-10-01 [note](https://e/1)
    - Reports stay short. $(date +%F) [#1](#1)"
# Its page changes are the notes page-line left.
has '^[0-9-]+ [0-9:]+ \+00:00, [0-9a-z ]+ ago  w  #1  Preferences line added: - Reports stay short\. '; has '^\(a local record keeps no history of the page file itself'
# The stub claude logs its call, so the log exists and holds only that.
if grep -q '^claude ' "$STUB_DIR/calls.log" && ! grep -qv '^claude ' "$STUB_DIR/calls.log"; then ok; else bad 'expected no gh call, and the claude call logged'; fi
# lead-coord, the lead's coord: with --lead self in Claude Code it reads
# this configuration directory's session list at that moment and hands it to
# coord, which takes over a Task claim whose holder the list shows not live;
# any other command goes to coord as it is, and claude is not run.
name=lead-coord
leadcoord="$here/../plugins/bunker/skills/bunker/scripts/lead-coord"
S1=11111111-1111-4111-8111-111111111111 S2=22222222-2222-4222-8222-222222222222
lcc() { # session-id hosts args... -> out, rc
  local sid=$1 p="$here/stub" h
  for h in $2; do p="$p:$work/$h"; done
  shift 2
  out=$(PATH="$p:$work/sys" BUNKER_DB="$STUB_DIR/local-x.db" COORD_REPO='' COORD_ACTOR=claude-code@dev1 \
    CLAUDE_CONFIG_DIR="$work/cfg-lc" CLAUDE_CODE_SESSION_ID=$sid "$leadcoord" "$@" 2>&1); rc=$?
}
calls() { grep -c '^claude agents --json$' "$STUB_DIR/calls.log" 2>/dev/null || true; }
echo "[{\"sessionId\":\"$S1\",\"name\":\"lead\",\"status\":\"idle\"}]" >"$STUB_DIR/agents.json"
c0=$(calls)
lcc "$S1" claude claim 2 --lead self
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
has "^claimed #2 as claude-code@dev1/$S1$"
if [ "$(calls)" = $((c0 + 1)) ]; then ok; else bad 'lead-coord did not read the session list once'; fi
echo "[{\"sessionId\":\"$S1\",\"name\":\"lead\",\"status\":null},{\"sessionId\":\"$S2\",\"name\":\"lead\",\"status\":\"idle\"}]" >"$STUB_DIR/agents.json"
lcc "$S2" '' note 2 --body-file "$STUB_DIR/body.md" --key "Session $S2" --lead self
if [ "$rc" = 2 ]; then ok; else bad 'expected exit 2 with no claude to list sessions'; fi
has '^coord: Not taken over by itself: no session list was read'
mv "$STUB_DIR/agents.json" "$STUB_DIR/agents.away"
lcc "$S2" claude note 2 --body-file "$STUB_DIR/body.md" --key "Session $S2" --lead self
if [ "$rc" = 2 ]; then ok; else bad 'expected exit 2 when claude agents fails'; fi
has '^coord: Not taken over by itself: no session list was read'
mv "$STUB_DIR/agents.away" "$STUB_DIR/agents.json"
lcc "$S2" claude note 2 --body-file "$STUB_DIR/body.md" --key "Session $S2" --lead self
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
has "^coord: took #2 over from claude-code@dev1/$S1 "
lcc "$S1" claude note 2 --body-file "$STUB_DIR/body.md" --key "Session $S1" --lead "claude-code@dev1/$S1"
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
if [ "$(calls)" = $((c0 + 3)) ]; then ok; else bad 'lead-coord read the session list for a write with no --lead self'; fi

# Claims in the digest: each claimed open Task says who holds it and since
# when, and a Mission line names no holder; --missions shows only those
# Missions and counts the others. Open tasks come in groups, each by number:
# this lead's, another lead's, then free ones whose Constraints aim them at
# this cell, at none, and at another cell (marked).
fresh claims
A=claude-code@dev1/lead-a
arr "$(issue 20 'Mission A' '' '🎯 mission')" \
  "$(issue 21 'Task of A' 20 '🙋 needs decision')" \
  "$(issue 22 'Other task of A' 20 '' | jq '.body = "## Aim\nCell: dev1\n\n## Constraints\n- None.\n~~~md\n## Constraints\nCell: dev1\n~~~\n"')" \
  "$(issue 24 'Task for another cell' 20 '' | jq '.body = "## Constraints\r\nCell: dev1\r\n"')" \
  "$(issue 30 'Mission B' '' '🎯 mission')" \
  "$(issue 31 'Task of B' 30 '🙋 needs decision')" \
  "$(issue 40 'Mission free' '' '🎯 mission')" \
  "$(issue 41 'Task of free' 40 '🙋 needs decision')" \
  "$(issue 42 'Task for this cell' 40 '' | jq '.body = "## Constraints\n\n- Cell: dev2\n"')" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T09:00:00Z '🙋 Decide: a' 'State: needs-decision')" >"$STUB_DIR/c21.json"
arr "$(note 2026-10-10T06:30:00Z '🙋 Decide: b' 'State: needs-decision')" >"$STUB_DIR/c31.json"
arr "$(note 2026-10-10T09:20:00Z '🙋 Decide: free' 'State: needs-decision')" >"$STUB_DIR/c41.json"
arr "$(closed 23 'Task closed on the web' 2026-10-01T12:00:00Z 2026-10-10T09:00:00Z completed '' 20)" >"$STUB_DIR/closed.json"
claim 21 "$A" 2026-10-10T08:00:00Z
claim 31 claude-code@dev2/lead-b 2026-10-10T05:00:00Z
claim 23 claude-code@dev2/lead-b 2026-10-10T05:00:00Z
CLAUDE_CODE_SESSION_ID=lead-b run --actor claude-code@dev2
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
# A claim left on a Task closed on the web is named, with the command that
# ends it; a claim on an open Task is not.
has '^claim on closed #23: coord release 23 --lead self$'
lacks '^claim on closed #(21|31)'; lacks '^== Desks'
section_is '== Missions in example/coord' '#20  v1 (2026-10-01)  tasks 1/4  -  Mission A
#30  v1 (2026-10-01)  tasks 0/1  -  Mission B
#40  v1 (2026-10-01)  tasks 0/2  -  Mission free'
section_is '== Open tasks' "#31 (in #30)  🙋 needs decision  5h in state  open 24h  last 5h  Task of B
    claimed by claude-code@dev2/lead-b since 2026-10-10 05:00 +00:00, 7 h ago
#21 (in #20)  🙋 needs decision  3h in state  open 24h  last 3h  Task of A
    claimed by $A since 2026-10-10 08:00 +00:00, 4 h ago
#42 (in #40)  -  24h in state  open 24h  last -  Task for this cell
#22 (in #20)  -  24h in state  open 24h  last -  Other task of A
#41 (in #40)  🙋 needs decision  2h in state  open 24h  last 2h  Task of free
#24 (in #20)  -  24h in state  open 24h  last -  Task for another cell
    Cell: dev1"
# A lead started for named Missions sees only them, and a count of the rest.
run --actor claude-code@dev1 --missions 20,40
section_is '== Your turn (oldest first)' '#21 (in #20)  🙋 needs decision  Task of A
    since 3h: 🙋 Decide: a
#41 (in #40)  🙋 needs decision  Task of free
    since 2h: 🙋 Decide: free'
has '^other Missions: 1$'
for o in '--missions 20,x' '--missions 20 --desk ops' '--desk ops --except web' '--desk Ops'; do
  run $o; if [ "$rc" != 0 ]; then ok; else bad "lead-digest $o was taken"; fi
done
# A named lead sees the work on the desks it holds and its own claimed Task
# on no desk, not one another lead claimed there; the Desks table, before the
# brief cut, lists each desk: its own, another lead's, then none.
jq 'map(if .number == 30 then .labels += [{name: "desk: ops"}] else . end)' "$STUB_DIR/open1.json" >"$work/o.json"
mv "$work/o.json" "$STUB_DIR/open1.json"
desk ops Lead "$A" 2026-10-10T11:00:00Z
run --brief --desk ops --lead "$A"
if [ "$(printf '%s\n' "$out" | sed -n '/^== /p' | head -n 2 | paste -sd'|' -)" = '== Desks|== Preferences (BUNKER.md)' ]; then ok; else bad 'the Desks table heads the brief digest'; fi
has '^#21 \(in #20\)'; lacks '^#31|^#41'
section_is '== Desks' '| desk | lead | in progress | last change |
| --- | --- | --- | --- |
| ops | ✅ | ✅ | 1h |
| no desk | — | ✅ | 2h |'
# A lead with no desk named leaves a desk another lead holds; one left is the human's.
run --actor claude-code@dev1
lacks '^#31 '; has '^\| ops \| claude-code@dev1 \| ✅ \| 1h \|$'
desk ops Left "$A" 2026-10-01T11:00:00Z
LEAD_DIGEST_NOW=2026-10-20T12:00:00Z run --brief --except web
lacks '^#31 '; has '^\| ops \| — \| 🙋 \| 2026-10-10 \|$'
# A session on another desk's open Task does not read as closed.
desk ops Lead "$A" 2026-10-10T11:00:00Z
arr "$(note 2026-10-10T06:30:00Z '🙋 Decide: b' 'State: needs-decision')" "$(note 2026-10-10T07:00:00Z 'Session d1')" >"$STUB_DIR/c31.json"
echo '[{"id":"d1","name":"#21-help","state":"working","status":"busy"}]' >"$STUB_DIR/agents.json"
run --actor claude-code@dev1 --desk ops --lead "$A"
has '^#21-help  .*id=d1'; lacks 'task #21 is closed'
desk fresh Lead "$A" 2026-10-10T11:00:00Z # taken before any Mission is on it: a row with no work
run --brief --desk nope,ops,fresh --lead "$A"
has "^desk 'nope' has no holder record, so its items are not yours: on the human's word, coord desk-take nope --lead $A$"; has '^\| fresh \| ✅ \|  \| 1h \|$'
run --brief --desk ops --lead claude-code@dev1/lead-b
has "^desk 'ops' went to $A at "; has '^you hold none of the desks named \(ops\)'; has '^\| ops \| claude-code@dev1 \| ✅ \| 1h \|$'
# With no id to tell which lead this is (no --lead, or --lead self and no
# actor, in a session no record names), no desk counts as its own, the digest
# says so, with or without --desk, and still runs. With no actor, as in the
# resume hook, the session a holder record names is that lead.
for sid in '' s; do
  CLAUDE_CODE_SESSION_ID=$sid run --brief --desk ops ${sid:+--lead self}
  has "^this lead's id is not known, so no desk counts as yours: pass --lead self with --actor 'claude-code@$host' "; has '^\| ops \| claude-code@dev1 \| ✅ \| 1h \|$'
done
CLAUDE_CODE_SESSION_ID=s run --brief
has "^this lead's id is not known"
cp "$STUB_DIR/open1.json" "$work/open1.keep"
jq --argjson t "$(issue 32 'Free task on ops' 30 '🙋 needs decision')" '. + [$t]' "$work/open1.keep" >"$STUB_DIR/open1.json"
arr "$(note 2026-10-10T10:00:00Z '🙋 Decide: c' 'State: needs-decision')" >"$STUB_DIR/c32.json"
CLAUDE_CODE_SESSION_ID=lead-a run --brief --lead self
lacks 'id is not known'; has '^\| ops \| ✅ \| ✅ \| 1h \|$'
# A lead that holds desks covers those, also when its digest names none (the
# resume hook reads the flags of a digest run before desk-take).
has '^#21 \(in #20\)'; has '^#32 \(in #30\)'; lacks '^#41 '
mv "$work/open1.keep" "$STUB_DIR/open1.json"
# Its desk taken by another lead, it is told so and covers nothing else.
printf 'Desk: ops\n\nLead: claude-code@dev2/lead-b\nSince: 2026-10-10T11:30:00Z\nTaken-from: %s\n' "$A" >"$STUB_DIR/board-commits/dops"
CLAUDE_CODE_SESSION_ID=lead-a run --brief --lead self
has "^desk 'ops' went to claude-code@dev2/lead-b at "; lacks '^#41 '
desk ops Lead "$A" 2026-10-10T11:00:00Z
# A session's claim shows its short id and the label the host shows for it
# now; one this configuration directory's list shows not live, or live in
# two processes, is a warning on its line.
S=5a1d0e11-2222-4333-8444-555566667777
export CLAUDE_CONFIG_DIR="$work/cfg-digest"
scope=$(printf '%s' "$CLAUDE_CONFIG_DIR" | { sha256sum 2>/dev/null || shasum -a 256; } | cut -c1-12)
claim 21 "claude-code@dev1/$S" 2026-10-10T08:00:00Z "Host: claude
Scope: $scope
"
for row in "null|; its session is not live here: the next claim or gated write from a lead session here takes it over" \
  '"idle","pid":101},{"sessionId":"'"$S"'","name":"planning","status":"busy","pid":202|; its session runs in 2 processes \(pid 101, 202\): stop all but one' \
  '"idle","pid":101|'; do
  echo "[{\"sessionId\":\"$S\",\"name\":\"planning\",\"status\":${row%%|*}}]" >"$STUB_DIR/agents.json"
  run --actor claude-code@dev1 --missions 20
  has "^    claimed by claude-code@dev1/5a1d0e11 \(planning\) since 2026-10-10 08:00 \+00:00, 4 h ago${row#*|}\$"
done
echo "[{\"sessionId\":\"$S\",\"name\":\"planning\",\"status\":null}]" >"$STUB_DIR/agents.json"
# Another lead's claim so marked stays in the turn of the lead whose desk it is on.
claim 31 "claude-code@dev1/$S" 2026-10-10T05:00:00Z "Host: claude
Scope: $scope
"
run --actor claude-code@dev1 --desk ops --lead "$A"
has '^#31 \(in #30\)  🙋 needs decision  Task of B$'
CLAUDE_CONFIG_DIR="$work/cfg-other" run --actor claude-code@dev1 --missions 20
has "^    claimed by claude-code@dev1/5a1d0e11 \(planning\) since 2026-10-10 08:00 \+00:00, 4 h ago$"
unset CLAUDE_CONFIG_DIR
STUB_BOARD_FAIL=1 run --actor claude-code@dev1
has '^cannot read the Task claims \(refs/bunker/claims/\): claims are not shown$'
lacks 'claimed by'

export STUB_DIR="$work/groups"

# lead-resume, the Claude Code hook: a lead's transcript gets the brief
# digest, at the desk its own last lead-digest named (not a subagent's);
# any other session, or a session it cannot tell, gets nothing; a record
# that cannot be read is one line; it always exits 0.
resume="$here/../plugins/bunker/skills/bunker/scripts/lead-resume"
hook() { # transcript path -> out, rc
  out=$(printf '{"session_id":"s","transcript_path":"%s","source":"compact"}' "$1" |
    PATH="$here/stub:$work/sys" "$resume" 2>&1); rc=$?
}
name=resume
printf '%s\n' '{"type":"user","message":{"content":[{"type":"tool_result","content":"Launching skill: bunker:bunker"}]}}' \
  '{"input":{"command":"/p/lead-digest --desk old"}}' '{"input":{"command":"/p/lead-digest --brief"}}' '{"content":"run \"command\":\"/p/lead-digest --desk prose\""}' \
  '{"input":{"command":"grep -rn lead-digest --desk evil README.md"}}' '{"isSidechain":true,"input":{"command":"/p/lead-digest --desk side"}}' >"$work/lead.jsonl"
printf '%s\n' '{"type":"user","message":{"content":"the listing says \"content\":\"Launching skill: bunker:bunker\" and bunker:bunker"}}' \
  '{"type":"user","message":{"content":[{"type":"tool_result","content":"Launching skill: bunker:bunker-memory"}]}}' >"$work/worker.jsonl"
printf '%s\n' '{"attachment":{"type":"invoked_skills","skills":[{"name":"bunker:bunker","path":"plugin:bunker:bunker"}]}}' >"$work/compacted.jsonl"
hook "$work/lead.jsonl"
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0'; fi
has '^## Bunker lead'; has '^In each reply, 🐾 ends what you read from Bunker memory'
has '^#11 \(in #10\)  🙋 needs decision  Task asking$'
lacks "^== Missions|desk '"
printf '%s\n' '{"type":"user","message":{"content":"<command-name>/bunker:bunker</command-name>\n <command-message>bunker:bunker</command-message>"}}' >"$work/slash.jsonl"
printf '%s\n' '{"type":"user","message":{"content":"<command-message>bunker:bunker</command-message>\n<command-name>/bunker:bunker</command-name>"}}' \
  '{"isSidechain":false,"message":{"content":[{"type":"tool_use","input":{"command":"/p/lead-digest --desk ops,web --lead self --actor claude-code@dev1","description":"d"}}]}}' '{"input":{"command":"cat /p/lead-digest"}}' >"$work/typed.jsonl"
for t in compacted slash typed; do
  hook "$work/$t.jsonl"
  has '^== Your turn'
done
has "^From lead-digest --brief --desk ops,web --lead self --actor claude-code@dev1;"; has "^desk 'web' has no holder record"; lacks "id is not known"
# Values come back bare or quoted, from the lead-digest command alone, so a
# record other than the default is read; a --repo or --missions not read
# whole, once, stops it before any digest. Each row: command|has|lacks.
while IFS='|' read -r cmd want not; do
  printf '%s\n' '{"content":"Launching skill: bunker:bunker"}' "{\"input\":{\"command\":\"/p/lead-digest $cmd\"}}" >"$work/scoped.jsonl"
  COORD_REPO=example/other hook "$work/scoped.jsonl"
  has "$want"; lacks "$not|could not read the record"
done <<'ROWS'
--repo example/coord --except ops; coord items --repo o/x|^From lead-digest --brief --repo example/coord --except ops;|o/x
--repo example/coord --missions 10|^#11 \(in #10\)  🙋 needs decision|Mission waiting by hand
--repo \"example/coord\" --missions '#10'|^#11 \(in #10\)|Mission waiting by hand
--repo $(x) --missions 10|^The lead's last lead-digest gave --repo a value this hook cannot read|^From
--repo example/coord --missions|gave --missions a value this hook cannot read|^From
--repo example/coord --missions 10 --missions 12|gave --missions a value|^From
--repo example/coord --missions 10\\,12|gave --missions a value|^From
ROWS
for t in "$work/worker.jsonl" "$work/absent.jsonl"; do
  hook "$t"
  if [ "$rc" = 0 ] && [ -z "$out" ]; then ok; else bad "expected no output and exit 0 for ${t##*/}"; fi
done
# The hook's input is JSON: a path with a backslash (a Windows path) or a
# quote arrives escaped, and the transcript is found under the path itself.
mkdir -p "$work/"'q"b\c'
cp "$work/lead.jsonl" "$work/"'q"b\c/lead.jsonl'
hook "$work/"'q\"b\\c/lead.jsonl'
has '^## Bunker lead'
COORD_REPO=me/bunker-memory hook "$work/lead.jsonl"
if [ "$rc" = 0 ]; then ok; else bad 'expected exit 0 with an unreadable record'; fi
has 'could not read the record'
lacks '^== Your turn'; lacks '^In each reply'
# hooks.json as Claude Code runs it: each SessionStart command whose matcher
# takes the source. A lead after a compaction or a resume gets the brief and
# no second line, also when started with --agent; a subagent (agent_id) gets
# nothing; every other session gets the start line, once.
starts() { # source transcript [more JSON] -> out
  out=$(jq -r --arg s "$1" '.hooks.SessionStart[] | .matcher as $m | select($s | test("^(" + $m + ")$")) | .hooks[].command' "$here/../plugins/bunker/hooks/hooks.json" |
    while IFS= read -r c; do
      printf '{"session_id":"s","transcript_path":"%s","source":"%s"%s}' "$2" "$1" "${3:-}" |
        CLAUDE_PLUGIN_ROOT="$here/../plugins/bunker" PATH="$here/stub:$work/sys" bash -c "$c" 2>&1
    done)
}
while read -r src t brief lines more; do
  starts "$src" "$work/$t.jsonl" "$more"
  n=$(printf '%s\n' "$out" | grep -c 'Bunker memory (the bunker-memory skill)')
  if [ "$n" = "$lines" ] && [ "$(printf '%s\n' "$out" | grep -c '^## Bunker lead')" = "$brief" ]; then ok; else bad "$src $t $more: expected $brief briefs and $lines start lines"; fi
done <<'ROWS'
compact lead 1 0
resume lead 1 0 ,"agent_type":"boss","agent_id":""
resume worker 0 1
clear worker 0 1
startup lead 0 1
compact lead 0 0 ,"agent_id":"a1","agent_type":"general-purpose"
resume lead 0 0 , "agent_id" : "a1"
startup worker 0 0 ,"agent_id":"a1"
ROWS
# With no coord program here (right after an update), the hook downloads
# nothing and prints nothing.
: >"$STUB_DIR/calls.log"
BUNKER_DIR="$work/no-bin" starts startup "$work/worker.jsonl"
if [ -z "$out" ] && [ ! -s "$STUB_DIR/calls.log" ]; then ok; else bad "hook without coord: expected no output and no gh call"; fi
# A lead after a compaction waits on no download either: it is told the
# record could not be read, and runs lead-digest itself.
BUNKER_DIR="$work/no-bin" starts compact "$work/lead.jsonl"
if printf '%s\n' "$out" | grep -q 'could not read the record' && [ ! -s "$STUB_DIR/calls.log" ]; then ok; else bad "lead hook without coord: expected the could-not-read line and no gh call"; fi
# A brief longer than a host keeps of a hook's output is cut at 120 lines,
# and says so: 70 Tasks waiting on the human take two lines each.
fresh long-brief
{ issue 10 'Mission' '' '🎯 mission'; i=11
  while [ "$i" -le 80 ]; do issue "$i" "Task $i" 10 '🙋 needs decision'; i=$((i + 1)); done; } | jq -s . >"$STUB_DIR/open1.json"
record
BUNKER_DB="$STUB_DIR/cache.db" hook "$work/lead.jsonl"
cut=$out
brief=$(PATH="$here/stub:$work/sys" BUNKER_DB="$STUB_DIR/cache.db" "$digest" --brief 2>&1)
if [ "$(printf '%s\n' "$brief" | wc -l)" -gt 120 ]; then ok; else bad 'expected a brief of over 120 lines'; fi
# From the brief's first line on, whatever headings come before it.
want=$(printf '%s\n' "$brief" | head -n 120; echo '(cut at 120 lines; lead-digest --brief shows all)')
got=$(printf '%s\n' "$cut" | LC_ALL=C awk -v f="$(printf '%s\n' "$brief" | head -n 1)" 'on || $0 == f { on = 1; print }')
if [ "$got" = "$want" ]; then ok; else bad 'expected the first 120 lines of the brief, then the cut line'; fi

printf 'lead-digest: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" = 0 ]
