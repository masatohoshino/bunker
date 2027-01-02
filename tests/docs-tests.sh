#!/usr/bin/env bash
# Offline checks of the docs' shape: every line the README's quick-start
# Install and its chapter for another computer or a phone give to type or
# run is one a setup guide gives, every setup guide has the same headings, no status line and
# a last line back to the README's Use, each environment the README lists
# is a bare link to a guide that exists, the labels the README gives
# equal coord's, the launcher's version is the plugin's, each host's
# plugin icon is a file, connector.md keeps its size, it and muse.md a
# revision number (or their last dated revision, as listed below),
# every skill's SKILL.md fits Codex's limit, keeps its front matter in
# plain lines and names each file in its references/ as a coord guide topic, muse.md's pointers into connector.md resolve, and each
# place that tells a reader what 🐾 means still says it, every link into
# this repository and its anchor resolve, and tools/check-tree passes HEAD and
# refuses a tree with a file outside its rule or without one the plugin
# needs. No network.
set -u

here=$(cd "$(dirname "$0")" && pwd)
root="$here/.."
plugin="$root/plugins/bunker"
pass=0 fail=0
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n' "$name" "$1"; }

# The text under one heading of any level, up to the next heading of the
# same or a higher level.
part() { # file heading
  LC_ALL=C awk -v h="$2" 'BEGIN { n = index(h, " ") - 1 }
    $0 == h { p = 1; next }
    p && /^#+ / && index($0, " ") - 1 <= n { exit } p' "$1"
}

# A file with its line breaks read as spaces and runs of spaces as one.
flat() { tr '\n' ' ' < "$1" | tr -s ' '; }

# What a guide gives to type or run: each line of its code blocks, and each
# inline code span of its text (line breaks read as spaces), trimmed.
given() { # file
  awk '/^ *```/ { f = !f; next }
    f { sub(/^ +/, ""); sub(/ +$/, ""); if (NF) print }' "$1"
  # shellcheck disable=SC2016 # the backticks are literal, not expansions
  awk '/^ *```/ { f = !f; next } !f' "$1" | tr '\n' ' ' | tr -s ' ' |
    grep -o '`[^`]*`' | sed 's/^` *//; s/ *`$//'
}

# The quick start's Install, and the chapter for another computer or a
# phone, give lines to type or run only in code blocks, and the guides own every step: a line no guide
# gives any more sends the reader down a path nobody checks. Every line of a
# code block there is, whole, a line of a code block or an inline code span
# in a guide of the same language; a line cut short is not one. A heading
# renamed away, or a chapter with no code block, would pass vacuously, so
# both must be found; Install, a list of guides, may have none.
for row in "README.md|## Use it from another computer or a phone|en" \
  "README.ja.md|## 別のコンピューターやスマホから使う|ja" \
  "README.md|### 1. Install|en" "README.ja.md|### 1. インストール|ja"; do
  file=${row%%|*} rest=${row#*|}
  heading=${rest%%|*} lang=${rest#*|}
  name="install-lines-in-guides $file $heading"
  text=$(part "$root/$file" "$heading")
  if [ -z "$text" ]; then bad "no \"$heading\" section"; continue; fi
  lines=$(printf '%s\n' "$text" | awk '/^ *```/ { f = !f; next }
    f { sub(/^ +/, ""); sub(/ +$/, ""); if (NF) print }')
  if [ -z "$lines" ]; then case $heading in '### 1.'*) ok ;; *) bad "no line in a code block" ;; esac; continue; fi
  guides=""
  for g in "$root"/docs/setup/*.md; do
    case $g in *.ja.md) [ "$lang" = ja ] || continue ;; *) [ "$lang" = en ] || continue ;; esac
    guides="$guides
$(given "$g")"
  done
  missing=""
  while IFS= read -r line; do
    if ! printf '%s\n' "$guides" | grep -Fxq -e "$line"; then
      missing="$missing
$line"
    fi
  done <<LINES
$lines
LINES
  if [ -z "$missing" ]; then ok; else bad "lines no guide gives:$missing"; fi
done

# Every guide has these headings, in this order, What you need only when it
# has one, and ends with one line back to the README's Use, the step after
# installing. No guide has a status line, as status goes nowhere.
slot_en='What you need|Install|Check' next_en='](../../README.md#2-use)'
slot_ja='必要なもの|インストール|確かめる' next_ja='](../../README.ja.md#2-使い方)'
for guide in "$root"/docs/setup/*.md; do
  name="guide-slot ${guide#"$root"/}"
  case $guide in
    *.ja.md) slot=$slot_ja next=$next_ja ;;
    *) slot=$slot_en next=$next_en ;;
  esac
  got=$(grep -E '^## ' "$guide" | sed 's/^## //' | grep -xE "$slot" | paste -sd '|' -)
  if [ "$got" = "$slot" ] || [ "$got" = "${slot#*|}" ]; then ok; else bad "headings are [$got], want [$slot]"; fi
  name="guide-next ${guide#"$root"/}"
  if awk 'NF { l = $0 } END { print l }' "$guide" | grep -Fq -e "$next"; then ok; else bad "the last line does not link $next"; fi
  name="guide-no-status ${guide#"$root"/}"
  found=$(grep -nE '^\*\*(Status:|状態：)' "$guide" || true)
  if [ -z "$found" ]; then ok; else bad "a status line: $found"; fi
done
# The heading that last line lands on is still there.
for row in "README.md|### 2. Use" "README.ja.md|### 2. 使い方"; do
  name="guide-next-target ${row%%|*}"
  if grep -Fxq -e "${row#*|}" "$root/${row%%|*}"; then ok; else bad "no \"${row#*|}\" heading"; fi
done

# The environments the README lists are bare links, named by their link
# text, each to a guide that exists, in a list, not a table: no remark, no
# status and no steps beside them.
for row in "README.md|#### Choose your environment" "README.ja.md|#### 環境を選ぶ"; do
  file=${row%%|*} heading=${row#*|}
  name="environment-links $file"
  text=$(part "$root/$file" "$heading")
  links=$(printf '%s\n' "$text" | grep -E '^- \[[^]]*\]\(docs/setup/[^)]*\.md\)$' || true)
  if [ -z "$links" ]; then bad "no environment links a guide"; continue; fi
  other=$(printf '%s\n' "$text" | grep -E '^(\||- )' | grep -vxF -e "$links" || true)
  if [ -z "$other" ]; then ok; else bad "a row or item that is not a bare link: $other"; fi
  while IFS= read -r line; do
    guide=$(printf '%s\n' "$line" | sed -E 's/.*\]\((docs\/setup\/[^)]*\.md)\)$/\1/')
    name="environment-link $file $guide"
    if [ -f "$root/$guide" ]; then ok; else bad "the linked guide does not exist"; fi
  done <<LINKS
$links
LINKS
done

# The README's Labels table tells the human the exact labels to make by hand;
# coord doctor --fix creates them from its canonical lines. Both must name the
# same labels with the same color and description.
name="labels-table-matches-coord"
want=$(awk '/^var canonLabels = `$/ { p = 1; next } p && /^`$/ { exit } p && NF' \
  "$root/cmd/coord/doctor.go" |
  jq -r '"\(.name)|\(.color)|\(.description)"' | LC_ALL=C sort)
# Every table row under the heading, after its header and separator rows. A
# row in another shape is named, never skipped: a skipped row could hide a
# label only the README lists. Padding around a cell is allowed.
rows=$(awk '/^#+ Labels$/ { p = 1; next } p && /^#/ { exit } p' "$plugin/README.md" |
  grep -E '^\|' | sed 1,2d)
# shellcheck disable=SC2016 # the backticks are Markdown, not a substitution
row_re='^\| *`([^`]+)` *\| *`([^`]+)` *\| *(.*[^ ]) *\|$'
unread=$(printf '%s\n' "$rows" | grep -vE "$row_re" || true)
got=$(printf '%s\n' "$rows" | sed -nE "s/$row_re/\\1|\\2|\\3/p" | LC_ALL=C sort)
if [ -n "$unread" ]; then bad "README Labels rows not read:$(printf '\n%s' "$unread")"
elif [ -z "$want" ] || [ -z "$got" ]; then bad "no labels read: coord [$want], README [$got]"
elif [ "$got" = "$want" ]; then ok
else bad "README and coord differ:$(printf '\n%s' "$(diff <(printf '%s\n' "$want") <(printf '%s\n' "$got"))")"
fi

# The launcher fetches the coord binary from the release tagged with its
# VERSION, and a harness updates the plugin when the manifests' version
# changes. A bump in one and not the other runs an older coord, or asks a
# release for a binary it does not carry.
name="launcher-version-matches-manifests"
lv=$(sed -n 's/^VERSION=//p' "$plugin/skills/bunker-memory/scripts/coord")
mv=$(sed -n 's/^ *"version": "\(.*\)",*$/\1/p' "$plugin/plugin.json")
if [ -n "$lv" ] && [ "$lv" = "$mv" ]; then ok; else bad "launcher VERSION [$lv], plugin.json version [$mv]"; fi

# Each host shows the icon from a file it names: Codex reads the root
# plugin.json only while it has the Agent Plugins $schema, and takes the logo
# and composer icon from paths under extensions["com.openai"].interface, which
# it does not check, and each skill's icons from its agents/openai.yaml, a path
# from the skill's directory that must stay under the plugin's assets/;
# Anthropic's directory reads the icon field of .claude-plugin/plugin.json,
# a ./PATH inside the plugin. A moved or renamed icon leaves a broken or
# generic icon and no error.
name="plugin-icons-resolve"
missing=""
schema=$(jq -r '."$schema" // ""' "$plugin/plugin.json")
[ "$schema" = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" ] ||
  missing="$missing plugin.json \$schema [$schema];"
for key in logo composerIcon; do
  p=$(jq -r --arg k "$key" '.extensions["com.openai"].interface[$k] // ""' "$plugin/plugin.json")
  case $p in
    ./?*) [ -f "$plugin/${p#./}" ] || missing="$missing $key [$p] is not a file;" ;;
    *) missing="$missing $key [$p] is not ./PATH;" ;;
  esac
done
for y in "$plugin"/skills/*/agents/openai.yaml; do while read -r p; do
  case $p in ../../assets/?*) [ -f "${y%/agents/openai.yaml}/$p" ] || missing="$missing ${y#"$root"/} [$p] is not a file;" ;; *) missing="$missing ${y#"$root"/} [$p] is not under assets/;" ;; esac; done < <(sed -n 's/^ *icon_[a-z]*: "\(.*\)"$/\1/p' "$y"); done
p=$(jq -r '.icon // ""' "$plugin/.claude-plugin/plugin.json")
case $p in
  ./?*) [ -f "$plugin/${p#./}" ] || missing="$missing .claude-plugin/plugin.json icon [$p] is not a file;" ;;
  *) missing="$missing .claude-plugin/plugin.json icon [$p] is not ./PATH;" ;;
esac
if [ -z "$missing" ]; then ok; else bad "$missing"; fi

# connector.md is pasted whole into a chat app's project instructions, whose
# room is limited: it stays within the budget it had when it was last
# measured, so whatever is added is paid for by a trim. Characters are counted
# without a locale: every UTF-8 byte that is not a continuation byte.
connector="$plugin/skills/bunker-memory/connector.md"
name="connector-size"
bytes=$(wc -c <"$connector" | tr -d ' ')
chars=$(LC_ALL=C tr -d '\200-\277' <"$connector" | wc -c | tr -d ' ')
if [ "$bytes" -le 7750 ] && [ "$chars" -le 7711 ]; then ok; else bad "$bytes bytes and $chars characters, over 7750 and 7711"; fi
# The top Revision line is a number raised by each change, never a date (dates
# ran ahead of the calendar). connector.md keeps its last dated line, which
# bunker 0.26 and older compare, in an HTML comment that says it is not the
# revision; muse.md's stays on top until its next change.
for row in 'connector.md|2026-12-02|kept' 'muse.md|2026-11-30|'; do
  IFS='|' read -r f last kept <<<"$row"
  name="revision $f" p="$plugin/skills/bunker-memory/$f" want="Revision $last."
  top=$(sed -n '1,5p' "$p" | grep -m1 '^Revision ')
  dated=$(grep -E '^Revision [0-9]{4}-' "$p" | sort -u)
  [ -z "$kept" ] || { dated=$(grep -B1 -A1 -xF "$dated" "$p" | sed '1s/^<!--.*/<!--/'); want=$'<!--\n'"$want"$'\n-->'; }
  if [ -n "$dated$kept" ] && [ "$dated" != "$want" ]; then
    bad "dated Revision lines \"$dated\": only \"Revision $last.\" may stay${kept:+, alone in an HTML comment}"
  elif [ "$top" = "Revision $last." ] && [ -z "$kept" ] || printf '%s\n' "$top" | grep -qE '^Revision [1-9][0-9]*\.$'; then ok
  else bad "first Revision line \"$top\" is not \"Revision N.\" in the first five lines"; fi
done

# 🐾 ends what the agent read from Bunker memory, or wrote to it in that
# reply, once on the largest unit wholly so: a heading marks all under it,
# not each line. Each kind of agent learns where it goes from its own file
# (a host that runs coord from the skill, a connector-only app from
# connector.md, Muse from its loader, the lead from its skill, the brief
# digest and report-format.md), and the human from the README. connector.md and
# SKILL.md are trimmed to fit, so a trim could drop a part: each states
# the placement, the mixed unit's line-by-line mark and nothing else.
for row in \
  "plugins/bunker/skills/bunker-memory/SKILL.md|🐾 (U+1F43E) marks what you read from Bunker memory, or wrote to it in this reply, once per largest unit resting wholly on the record, at the end of its heading (nothing under it is marked), of the line introducing its list or table, or of its sentence or paragraph. In a unit with any line of your own (a guess, proposal, work report or tool output), each line from the record ends with 🐾 instead; keep the two apart where you can. Nothing else carries it" \
  "plugins/bunker/skills/bunker-memory/connector.md|end with 🐾 what you read from Bunker memory or wrote to it in this reply, once per largest unit wholly so: its heading, the line introducing its list or table, or its sentence or paragraph; in a unit with any line of yours (a guess, a proposal), each line from the record. Keep the two apart. Nothing else carries it" \
  "plugins/bunker/skills/bunker-memory/muse.md|🐾 marks what you read from Bunker memory, or wrote to it in this reply, once per largest unit resting wholly on the record, at the end of its heading (nothing under it is marked), of the line introducing its list or table, or of its sentence or paragraph; in a unit with any line of your own, each line from the record ends with 🐾 instead. Keep the two apart; nothing else carries it" \
  "plugins/bunker/skills/bunker/SKILL.md|🐾 ends what a reply read from or wrote to Bunker memory, never your words" \
  "plugins/bunker/skills/bunker/references/report-format.md|or a list, wholly from the record carries it once, at the end of its title, heading or lead-in line, and no row or item under it does; a line standing alone ends with it, after its link. A table or list with any line of your own carries it at the end of each line from the record instead. Nothing else carries it" \
  "README.md|🐾, ends what the agent read from the memory or wrote to it; on a heading or the line before a list, it covers all under it. Text no 🐾 covers is the agent's own" \
  "README.ja.md|書き込んだことの終わりには、bunker の猫の足あと 🐾 が付きます。見出しや箇条書きの前の行に付いた 🐾 は、その下のすべてに当てはまります。🐾 のない文は、エージェント自身の"; do
  file=${row%%|*} phrase=${row#*|}
  name="paw-mark-rule $file"
  if flat "$root/$file" | grep -Fq -e "$phrase"; then ok; else bad "no longer says: $phrase"; fi
done

# A worker reads the page's Preferences where its launch prompt says. A
# checkout can hold a file named BUNKER.md of its own, so each host's prompt
# names the read through coord, not the path alone: Claude Code's is the prompt itself, Codex's and OpenClaw's are
# that prompt with the changes their steps list, and a local record's
# drops --repo. A prompt that names only the path sends a worker to the
# checkout's file, where it finds no Preferences.
launch="$plugin/skills/bunker/references/launch.md"
prompt=$(grep '^ *"You are the session for Task' "$launch")
name="launch-prompt-reads-the-page claude-code"
case $prompt in
  *"Preferences section of the page with coord show BUNKER.md --repo OWNER/NAME,"*) ok ;;
  *) bad "the prompt does not read the page with coord show: $prompt" ;;
esac
for row in \
  "local|$launch|the prompt says \`coord show BUNKER.md\` instead of \`coord show BUNKER.md --repo OWNER/NAME\`" \
  "codex|$launch|in place of \`coord\` in the prompt's read of the page" \
  "openclaw|$plugin/skills/bunker/references/openclaw.md|The launch prompt is launch.md's, which names the page's Preferences for the worker and how to read them (\`coord show BUNKER.md\`)"; do
  host=${row%%|*} rest=${row#*|}
  file=${rest%%|*} phrase=${rest#*|}
  name="launch-prompt-reads-the-page $host"
  if flat "$file" | grep -Fq -e "$phrase"; then ok; else bad "${file#"$plugin"/} no longer says: $phrase"; fi
done

# The launch command parses as shell with its placeholders filled: a double
# quote inside the prompt would end it there.
name="launch-command-parses"
cmd=$(awk '/^ *```sh/ { f = 1; b = ""; next } f && /^ *```/ { f = 0; if (b ~ /claude --bg/) { print b; exit } next } f { b = b $0 "\n" }' "$launch" | sed 's/<[a-z-]*>/x/g')
if [ -n "$cmd" ] && printf '%s' "$cmd" | bash -n 2>/dev/null; then ok; else bad "the launch block in launch.md is not valid shell"; fi

# A lead records before a Mission exists only while step 5 says the record
# does not wait for the yes and sends it to the section that says how, and
# that section names the command that finds a topic Issue again after a
# compaction (the brief digest lists none).
for row in "SKILL.md|The record never waits for the yes" "SKILL.md|\"Before a Mission\"" \
  "references/decisions.md|## Before a Mission Talk that belongs to no Mission is still recorded, without asking" \
  "references/decisions.md|\`coord items --kind other"; do
  name="record-before-a-mission ${row%%|*}"
  if flat "$plugin/skills/bunker/${row%%|*}" | grep -Fq -e "${row#*|}"; then ok; else bad "no longer says: ${row#*|}"; fi
done

# Codex truncates a plugin skill's SKILL.md past 8000 bytes
# (MAX_SKILL_PROMPT_BYTES), so the rules after that point never reach it:
# whatever does not fit goes to references/ beside the skill.
for skill in bunker-memory bunker bunker-maintenance; do
  name="skill-size $skill"
  bytes=$(wc -c <"$plugin/skills/$skill/SKILL.md" | tr -d ' ')
  if [ "$bytes" -le 8000 ]; then ok; else bad "$bytes bytes, over Codex's 8000"; fi
done

# A strict YAML reader skips a skill whose front matter it cannot parse,
# without a word: Codex and the ChatGPT desktop app on a plain value with
# ": " or " #", the Agent Skills reference library on { } or [ ] flow. So
# each skill's front matter is plain lines: a key or a "- " entry per line,
# indented two spaces per level, one level deeper right after a key with no
# value and never deeper elsewhere; and a value holding a colon, a #, a bracket or a quote is
# in double quotes, whose only escapes are \" and \\ and whose last
# character is the one closing quote.
for f in "$plugin"/skills/*/SKILL.md; do
  skill=${f%/SKILL.md}; skill=${skill##*/}
  name="skill-frontmatter-plain $skill"
  [ -f "$f" ] || { bad "no SKILL.md under $plugin/skills"; continue; }
  out=$(awk -v marks="[]{}:#'\"" '
    NR == 1 { if ($0 != "---") { print "no front matter"; exit } next }
    $0 == "---" { closed = 1; exit }
    {
      line = $0; sub(/^ +/, "", line); ind = length($0) - length(line)
      if (ind % 2 || (open && ind != pind + 2) || (!open && ind > pind)) print NR ": indented " ind " after " pind
      pind = ind; open = 0
      if (substr(line, 1, 2) == "- ") v = substr(line, 3)
      else if (match(line, /^[A-Za-z0-9_-]+:( |$)/)) { v = substr(line, RLENGTH + 1); open = (v == "") }
      else { print NR ": not a key or an entry"; next }
      if (v == "") next
      if (substr(v, 1, 1) == "\"") {
        r = substr(v, 2); gsub(/\\\\/, "", r); gsub(/\\"/, "", r)
        if (index(r, "\\")) print NR ": an escape other than \\\" or \\\\"
        else if (r == "" || index(r, "\"") != length(r)) print NR ": unclosed or unescaped quote"
        next
      }
      for (i = 1; i <= length(marks); i++)
        if (index(v, substr(marks, i, 1))) { print NR ": " substr(marks, i, 1) " outside double quotes"; next }
    }
    END { if (NR > 1 && !closed) print "front matter not closed" }' "$f")
  if [ -z "$out" ]; then ok; else bad "$(printf '%s' "$out" | tr '\n' ';')"; fi
done

# The lead runs its scripts by the paths its allowed-tools name.
name=lead-script-paths
# shellcheck disable=SC2016 # literal backquotes
if flat "$plugin/skills/bunker/SKILL.md" | grep -q 'run `scripts/lead-digest`.*through `scripts/lead-coord`\|through `scripts/lead-coord`.*run `scripts/lead-digest`'; then ok; else bad "names lead-digest or lead-coord without scripts/"; fi

# A rule moved to references/ reaches an agent only when SKILL.md sends it
# there, as a topic coord guide prints from the closed list in
# cmd/coord/claude.go: every file in references/ is a topic of that list
# that its SKILL.md names (`coord guide <topic>`), and every topic is a file.
topics=$(sed -n 's/^\t{"\([a-z-]*\)", "\(skills\/[^"]*\)"},$/\1 \2/p' "$root/cmd/coord/claude.go")
name="guide-topics"
out=''
[ -n "$topics" ] || out=" no-topic-list"
while read -r t f; do
  [ -z "$t" ] || [ -f "$plugin/$f" ] || out="$out missing:$f"
  [ -z "$t" ] || [ "$(basename "$f" .md)" = "$t" ] || out="$out misnamed:$t"
done <<<"$topics"
if [ -z "$out" ]; then ok; else bad "${out# }"; fi
for dir in "$plugin"/skills/*/; do
  [ -d "${dir}references" ] || continue
  name="skill-references $(basename "$dir")"
  out=''
  for f in "${dir}"references/*.md; do
    t=$(basename "$f" .md)
    printf '%s\n' "$topics" | grep -qx "$t skills/$(basename "$dir")/references/$t.md" || out="$out not-a-topic:$t"
    tr '\n' ' ' <"${dir}SKILL.md" | tr -s ' ' | grep -qF "\`coord guide $t\`" || out="$out unnamed:$t"
  done
  if [ -z "$out" ]; then ok; else bad "${out# }"; fi
done

# A rule split into guide topics reaches an agent only in what it reads
# for that use: its SKILL.md and the topics SKILL.md sends it to before
# that step, which coord guide prints from the closed list above. Each
# "rule-read" row is a rule that binds a lead or a worker making that kind
# of write, by a phrase of that rule's own sentence, and the use it must be
# read in; a "rule-send" row is SKILL.md's sentence that sends the agent to
# those topics. The bytes are what each use reads, a topic's file and the
# two closing lines coord guide adds (at most 230 bytes): within 8000
# (about 2,000 tokens) before a lead's note or state, 4800 before a
# worker's, and 20000 for what a lead reads at start (SKILL.md, then the
# topics step 1 names), so a guide grows only by a trim elsewhere.
uses() { # use: the skill, then its topics
  case $1 in
    lead-note) echo "bunker write record" ;;
    lead-decision | lead-outside) echo "bunker write record decisions" ;;
    lead-mission) echo "bunker write record missions issues" ;;
    lead-claim) echo "bunker write record claim" ;;
    lead-start) echo "bunker desks digest" ;;
    lead-question) echo "bunker report-format" ;;
    worker-note) echo "bunker-memory write" ;;
    worker-body) echo "bunker-memory write issues" ;;
  esac
}
use_files() { # use: SKILL.md and each topic's file
  # shellcheck disable=SC2046 # the skill and its topics, one word each
  set -- $(uses "$1")
  printf '%s\n' "$plugin/skills/$1/SKILL.md"
  shift
  for t in "$@"; do printf '%s\n' "$plugin/$(printf '%s\n' "$topics" | sed -n "s/^$t //p")"; done
}
reads() { # use
  use_files "$1" | while read -r f; do flat "$f"; printf ' '; done
}
while IFS='|' read -r use key; do
  [ -n "$use" ] || continue
  name="rule-read $use: $key"
  if reads "$use" | grep -Fq -e "$key"; then ok; else bad "what a $use reads no longer says: $key"; fi
done <<'ROWS'
lead-note|Every write goes through `coord`, safe to run twice.
lead-note|Run each bunker command (`coord`, the scripts here) alone, starting with its path
lead-note|Pass the repository to every `coord` command as `--repo`
lead-note|On every write pass your actor: the one the human named for this place
lead-note|Write to the human, and every note, in the human's language
lead-note|Pass `--lead self`, and your scope (`--desk` or `--except`), on every write and digest.
lead-note|In Claude Code, write through `scripts/lead-coord`
lead-note|A body of more than one line goes as one `--body-line '<line>'` per line
lead-note|Only a body over 8000 characters, which `coord` refuses inline, goes in a file
lead-note|The same heading with another body exits 3 without posting
lead-note|A heading another writer (another Actor) posted first: read theirs before writing yours.
lead-note|Set it only with `coord state
lead-note|An Issue closes only through `coord close
lead-note|in a separate command after the edit succeeded
lead-note|it refuses a missing or placeholder Result
lead-note|One write per turn. A batch that is cut off or replayed then leaves at most one item to check.
lead-note|Exit 5 means GitHub could not be reached and the write is queued: do not run it again
lead-note|In the working directory, run `git` without `-C`
lead-note|`needs-decision` is for what a reply settles.
lead-note|Give its choices numbers that start at 1 on each Task
lead-note|goes in a `- [ ]` checklist in the Task body, under an "Action needed" heading
lead-note|never `body-set`, which could undo a tick made meanwhile
lead-note|When a decision leads to such a step, the state changes from `needs-decision` to `needs-action`.
lead-note|`waiting`, with what and the date to look again in the heading
lead-note|A Mission whose Tasks are all closed carries its own state this way
lead-note|Before you ask the human to decide or to act, in a question card or in prose, read the item's state again
lead-note|Before closing a Task, read its body's Result.
lead-note|One that names a desk means the item is outside your scope
lead-note|run `coord guide claim` before anything else on that Task
lead-note|a lead follows `coord guide claim` instead
lead-note|The claim ends at `coord close` or `done`, and at `needs-decision` or `waiting`
lead-note|A Task may close by `coord done` (`coord guide issues`).
lead-note|When the human says not to record a topic, write nothing more on it
lead-note|Task comments are notes
lead-note|What a Task meets outside its scope is recorded as a new Task or a new Mission
lead-note|🐾 ends what a reply read from or wrote to Bunker memory, never your words
lead-note|never quote one in a body
lead-note|with its offset and without its age
lead-decision|The human's decision opens the body in their own words, quoted as given (no secret), then says what they picked
lead-decision|never write as decided what they did not say
lead-decision|A decision brings its follow-ups in the record
lead-decision|one note on the Task stating the human's decision, with `--decided-by "human via <route> <time>"`
lead-decision|The note takes `🙋 needs decision` off.
lead-decision|an action the auto mode classifier refuses goes to a terminal
lead-decision|written with `--decided-by lead`
lead-decision|each recorded as a note with `--decided-by lead` that links the line
lead-decision|Only the lead honours it.
lead-decision|A lead that writes its own authorization has none.
lead-outside|Talk that belongs to no Mission is still recorded, without asking, when it happens
lead-outside|Say what, where and, when it can be undone, how.
lead-outside|else one Issue per topic, no label, on your desk
lead-outside|Opening the Issue and posting its first note count as one write here.
lead-outside|Not written: talk on the way to a decision, your proposals, tool output, progress, secrets.
lead-outside|When the human says not to record a topic, write nothing more on it in this session, nor the request itself
lead-outside|How the human wants work done, said in conversation
lead-outside|A line on how you lead (who launches workers, say) goes in the page's Preferences
lead-outside|`coord items --kind other`
lead-outside|On their yes, open it at `v1` linking the topic Issue.
lead-outside|"became Mission #N" and `coord close` it
lead-outside|a topic Issue that also holds other facts or decisions stays open for them, with a note naming Mission #N
lead-outside|at several desks, or started plain or with `--except`, as `coord guide missions` says
lead-mission|Never open them with a raw `gh` call.
lead-mission|A Task's Constraints come from its Mission and the target repository's own instruction file
lead-mission|A new Mission or topic Issue goes on your desk
lead-mission|A Mission drafted from a topic Issue: open it and settle that Issue as `coord guide decisions` says
lead-mission|at several, pass `--desk <the one your proposal named>` on that write. Plain and `--except`, it goes on no desk.
lead-mission|bump the version only after the human agrees
lead-mission|From 80 the digest asks
lead-mission|A worker brings a full Mission to you as a needs-decision.
lead-mission|use it only for a new version of a body nobody else edits
lead-mission|A Mission's body, which another lead may edit, goes in three steps
lead-mission|Exit 3 means it changed since: show it again and redo the edit on the new body.
lead-mission|read the section again and rebuild the text
lead-mission|stops on a heading that only resembles the section (exit 2)
lead-mission|It opens the Issue only in a private repository
lead-mission|the same title with another body exits 3
lead-mission|A label must exist and not be a state
lead-mission|Before closing a Mission, leave a few lines on it
lead-mission|and the cold-start check
lead-mission|Give each of its decisions that still holds after it closes a line on the page
lead-mission|and a Mission with an open Task (exit 2)
lead-mission|One write per turn.
lead-mission|Exit 5 means
lead-mission|A body of more than one line goes as one `--body-line '<line>'` per line
lead-mission|run `coord guide claim` before anything else on that Task
lead-claim|Take it over only on their word
lead-claim|Never use an id read from `coord claims` or from a refusal as your `--lead`.
lead-claim|Claim again before you continue a worker
lead-claim|when it refuses, the Task is another lead's: stop and tell the human
worker-note|Run each `coord` alone: no variable
worker-note|Pass the one the human named for this place, else the one `coord guide write` ends with
worker-note|Write a note in the human's language
worker-note|Each is in single quotes
worker-note|If a post fails or is unclear, read before retrying.
worker-note|Never post a duplicate, nor edit or delete an earlier comment.
worker-note|Exit 5: a write queued offline; do not rerun it
worker-note|Pass `--lead` only as your launch gave it.
worker-note|tell the human those three and ask whether to go on
worker-note|end the claim after it, `coord release <task> --lead self`
worker-note|Without a yes, write nothing there.
worker-note|It never takes an id from a message.
worker-note|A refusal that says the Task was taken over on someone's word means the human gave it to another lead
worker-note|say who and ask the human before changing files for it, unless that session is your own lead
worker-note|nothing is posted when the Issue's latest comment has that heading and body
worker-note|Claude Code asks for any command over 10,000 characters
worker-note|with its offset and without its age
worker-note|never quote one in a body
worker-note|`waiting` needs the date to look again in the heading.
worker-note|`coord note --decided-by` takes `🙋 needs decision` off.
worker-note|An Issue closes only through `coord close
worker-note|it refuses a missing or placeholder Result
worker-note|speaks of a file you made or looked at holds it, with `--file`
worker-note|remove it once the write succeeded
worker-note|🐾 (U+1F43E) marks what you read from Bunker memory
worker-note|When the human asks you to remember something or states a decision, write it now
lead-question|So the question itself holds what the answer needs
lead-question|What it is about: how it came up, with one concrete fact.
lead-question|What you recommend and why, its drawback, and what each other option would bring. Say whether it can be undone
lead-question|With the host's question tool, these lines go in the question's own text.
lead-question|for an irreversible choice, that the work waits
lead-question|A question tool that closes sooner without an answer is no reply: the work still waits.
worker-note|Told not to record a topic, write no more on it this session.
worker-note|The human's decision opens the body in their own words, quoted as given (no secret), then says what they picked
worker-note|never write as decided what they did not say
worker-body|An Issue body is replaced by `coord body-set
worker-body|writes only over the body you read, and exits 3 when it changed since; a Mission needs it.
worker-body|it refuses to untick a box the body has ticked (exit 3)
worker-body|stops on a heading that only resembles the section (exit 2)
worker-body|None of them closes the Issue; close it separately, after the edit succeeded.
worker-body|It opens the Issue only in a private repository
worker-body|the same title with another body exits 3
worker-body|A label must exist and not be a state
worker-body|open one Issue without a label, titled with its topic
worker-body|A successor Mission is the lead's or the human's decision, not yours
worker-body|A body of more than one line goes as one `--body-line '<line>'` per line
worker-body|tell the human those three and ask whether to go on
worker-body|A worker passes the `--lead` its launch gave on every write.
ROWS
while IFS='|' read -r use key; do
  name="rule-send $use"
  if flat "$plugin/skills/$(uses "$use" | cut -d' ' -f1)/SKILL.md" | grep -Fq -e "$key"; then ok; else bad "SKILL.md no longer says: $key"; fi
done <<'ROWS'
lead-note|Before any write, run `coord guide write` and `coord guide record`;
lead-decision|before a decision, a preference, or something made or said outside a Mission, also `coord guide decisions`;
lead-outside|before a decision, a preference, or something made or said outside a Mission, also `coord guide decisions`;
lead-mission|before you open a Mission or Task, edit a body or close a Mission, also `coord guide missions` and `coord guide issues`;
lead-claim|before a claim, `coord guide claim`.
lead-question|then the one thing to decide. Before you ask, run `coord guide report-format`.
lead-start|1. Take your scope (`coord guide desks`), then run `scripts/lead-digest` (with your `--actor`). `coord guide digest`
worker-note|Before your first note, state or close in a session or since a compaction, run `coord guide write`;
worker-body|before a body or a new Issue, `coord guide write` and `coord guide issues`.
ROWS
for row in lead-note:8000 worker-note:4800 lead-start:20000; do
  use=${row%:*} most=${row#*:}
  name="read-bytes $use"
  # shellcheck disable=SC2046 # the skill and its topics, one word each
  set -- $(uses "$use")
  bytes=$(( $(use_files "$use" | sed '1d' | while read -r f; do wc -c <"$f"; done | awk '{ n += $1 } END { print n }') + 230 * ($# - 1) ))
  case $use in lead-start) bytes=$((bytes + $(wc -c <"$plugin/skills/bunker/SKILL.md"))) ;; esac
  if [ "$bytes" -le "$most" ]; then ok; else bad "$bytes bytes, over $most"; fi
done

# muse.md is a loader: Muse reads connector.md from Bunker memory at the
# path coord doctor writes it, knows a pasted copy by its first line, and
# changes connector.md's rules named in bold (one word, no period, such as
# **Recall**). A path, first line or rule renamed in connector.md or coord
# alone would leave Muse reading nothing or overriding nothing, so each
# must still resolve.
name="muse-loader-resolves"
loader="$plugin/skills/bunker-memory/muse.md"
path=$(sed -n 's/^const connectorPath = "\(.*\)"$/\1/p' "$root/cmd/coord/doctor.go")
out=''
if [ -z "$path" ] || [ ! -f "$plugin/$path" ]; then out="$out no-connector-file:$path"
elif ! grep -qF "\`$path\`" "$loader"; then out="$out path-not-named:$path"
fi
grep -qF "\`$(head -n 1 "$connector")\`" "$loader" || out="$out first-line-not-quoted"
rules=$(grep -oE '\*\*[A-Z][a-z]+\*\*' "$loader" | sort -u)
[ -n "$rules" ] || out="$out no-rule-named"
for r in $rules; do
  grep -qF -- "- ${r%\*\*}.**" "$connector" || out="$out not-a-rule:$r"
done
if [ -z "$out" ]; then ok; else bad "${out# }"; fi

# Every link and picture in the Markdown files, and every page of this
# repository a coord message names (docsURL), points at a file that
# exists, and its anchor at a heading of that file: a moved file or a
# renamed heading leaves a link that GitHub shows as a 404 or as the top
# of the page, and no other check notices. A link into the public
# repository's main (blob/main or tree/main) is read against the same
# path here; other web links and mail are not followed.
pub=https://github.com/masatohoshino/bunker
# GitHub's anchor of each heading of a Markdown file: its text, links as
# their text and tags dropped, in lower case, without punctuation, with
# a hyphen for each space, and -1, -2 after a repeated one.
anchors() { # file
  perl -CSD -ne 'if (/^ *```/) { $f = !$f; next } next if $f;
    next unless /^#{1,6}[ \t]+(.*?)[ \t]*$/;
    $t = $1; $t =~ s/[ \t]+#+$//;
    $t =~ s/!?\[([^\]]*)\]\([^)]*\)/$1/g; $t =~ s/<[^>]+>//g;
    $t = lc $t; $t =~ s/[^\p{L}\p{M}\p{N}\p{Pc} -]//g; $t =~ s/ /-/g;
    $n = $seen{$t}++; print $n ? "$t-$n\n" : "$t\n";' "$1"
}
# The links of a Markdown file, or the pages a coord message names.
# shellcheck disable=SC2016 # the backticks are literal, not expansions
link_targets() { # file
  case $1 in
    *.go) grep -oE 'docsURL ?\+ ?"[^"), ]*' "$1" | sed -E "s|^docsURL ?\\+ ?\"|$pub/blob/main/|" ;;
    *) awk '/^ *```/ { f = !f; next } !f' "$1" | tr '\n' ' ' | sed 's/`[^`]*`//g' |
      grep -oE '\]\([^) ]+\)|(src|href)="[^"]+"' | sed -E 's/^\]\(//; s/\)$//; s/^(src|href)="//; s/"$//' ;;
  esac
}
# The links of one file, whose public URLs are read against root, that
# do not resolve.
broken_links() { # root file
  local t a p f
  while IFS= read -r t; do
    a='' p=${t%%#*} p=${p%%\?*}
    case $t in *'#'*) a=${t#*#} ;; esac
    case $p in
      "$pub"/blob/main/* | "$pub"/tree/main/*) f=$1/${p#"$pub"/*/main/} ;;
      *://* | mailto:*) continue ;;
      '') f=$2 ;;
      /*) f=$1$p ;;
      *) f=${2%/*}/$p ;;
    esac
    if [ ! -e "$f" ]; then printf ' %s' "$t"; continue; fi
    case $f in *.md) ;; *) continue ;; esac
    [ -z "$a" ] || anchors "$f" | grep -qxF -- "$(printf '%b' "${a//%/\\x}")" || printf ' %s' "$t"
  done < <(link_targets "$2")
}
name="links-resolve"
out=''
while IFS= read -r f; do
  b=$(broken_links "$root" "$f")
  [ -z "$b" ] || out="$out ${f#"$root"/}:${b# }"
done < <({ find "$root" \( -name .git -o -name .proof -o -name dist -o -name node_modules \) -prune -o -name '*.md' -type f -print
  ls "$root"/cmd/coord/*.go; } | sort)
if [ -z "$out" ]; then ok; else bad "${out# }"; fi
# Each row: a link in a file b.md beside a.md, whose headings are below,
# and whether the check takes it.
name="links-resolve-rows"
lt=$(mktemp -d)
# shellcheck disable=SC2016 # the backticks are literal, not expansions
printf '# Top\n\n## Two words\n\n## Two words\n\n## GitHub:記憶の `coord`\n\n```sh\n# not a heading\n```\n' >"$lt/a.md"
while IFS='|' read -r link want; do
  printf '# B\n\n%s\n' "$link" >"$lt/b.md"
  if [ -z "$(broken_links "$lt" "$lt/b.md")" ]; then got=ok; else got=broken; fi
  if [ "$got" = "$want" ]; then ok; else bad "$link: $got, want $want"; fi
done <<'ROWS'
[x](a.md)|ok
[x](gone.md)|broken
[x](a.md#two-words)|ok
[x](a.md#two-words-1)|ok
[x](a.md#two-words-2)|broken
[x](a.md#github記憶の-coord)|ok
[x](a.md#github%E8%A8%98%E6%86%B6%E3%81%AE-coord)|ok
[x](a.md#not-a-heading)|broken
[x](a.md#labels)|broken
[x](#b)|ok
[x](#labels)|broken
<img src="a.md#top">|ok
[x](https://github.com/masatohoshino/bunker/blob/main/a.md#top)|ok
[x](https://github.com/masatohoshino/bunker/blob/main/a.md#labels)|broken
[x](https://github.com/masatohoshino/bunker/blob/main/gone.md)|broken
[x](https://github.com/masatohoshino/bunker/tree/main/)|ok
[x](https://github.com/masatohoshino/bunker-memory/blob/main/gone.md)|ok
[x](https://example.com/gone.md#labels)|ok
ROWS
printf 'const docsURL = "%s/blob/main/"\nx := docsURL + "a.md#labels"\n' "$pub" >"$lt/c.go"
if [ -n "$(broken_links "$lt" "$lt/c.go")" ]; then ok; else bad 'a coord message naming a missing heading passes'; fi
rm -rf "$lt"

# The tree: tools/check-tree passes the commit checked out; a tree with a
# file kept out of the repository, a file the rule does not name, a file
# in the plugin folder that is not a run-time file, or without a file the
# plugin needs fails it. Each row: what is done to the commit's tree.
name=tree
snap=$(mktemp -d)
if "$root/tools/check-tree" >"$snap/log" 2>&1; then ok; else bad "tools/check-tree fails on HEAD: $(tail -n 3 "$snap/log")"; fi
t=$snap/t
mkdir "$t" && git -C "$root" archive --format=tar HEAD | tar -x -C "$t"
while IFS='|' read -r what act undo; do
  (cd "$t" && eval "$act")
  if "$root/tools/check-tree" --dir "$t" >/dev/null 2>&1; then bad "a tree with $what passes the check"; else ok; fi
  (cd "$t" && eval "$undo")
done <<'ROWS'
a picture source|mkdir -p assets/art/x && : >assets/art/x/a.svg|rm -r assets/art
a note in the plugin folder|: >plugins/bunker/notes.txt|rm plugins/bunker/notes.txt
no guide topic file|mv plugins/bunker/skills/bunker/references/digest.md ../digest.md|mv ../digest.md plugins/bunker/skills/bunker/references/digest.md
no icon Codex shows|mv plugins/bunker/assets/icon.svg ../icon.svg|mv ../icon.svg plugins/bunker/assets/icon.svg
no hook script|mv plugins/bunker/hooks/session-start ../ss|mv ../ss plugins/bunker/hooks/session-start
a note in docs the rule does not name|: >docs/notes.md|rm docs/notes.md
a marketplace naming another folder|cp .claude-plugin/marketplace.json ../mk && jq '.plugins[0].source = "./plugin"' ../mk >.claude-plugin/marketplace.json|mv ../mk .claude-plugin/marketplace.json
no muse.md|mv plugins/bunker/skills/bunker-memory/muse.md ../muse|mv ../muse plugins/bunker/skills/bunker-memory/muse.md
a plugin LICENSE of its own|cp plugins/bunker/LICENSE ../lic && echo x >>plugins/bunker/LICENSE|mv ../lic plugins/bunker/LICENSE
ROWS
if "$root/tools/check-tree" --dir "$t" >/dev/null 2>&1; then ok; else bad 'the tree fails the check after the rows'; fi
# A commit is checked as git archive gives it: a picture source committed
# fails, with the reason.
if git clone -q "file://$(cd "$root" && pwd)" "$snap/c" 2>/dev/null; then
  cp "$root/tools/check-tree" "$snap/c/tools/check-tree"
  mkdir -p "$snap/c/assets/art/x" && : >"$snap/c/assets/art/x/a.svg"
  git -C "$snap/c" add assets/art && git -C "$snap/c" -c user.name=t -c user.email=t@example.invalid commit -qm art
  if "$snap/c/tools/check-tree" HEAD >"$snap/clog" 2>&1; then bad 'a commit with a picture source passes the check'
  elif grep -q 'assets/art/x/a.svg is kept out of this repository: the pictures' "$snap/clog"; then ok; else bad "a commit with a picture source failed for another reason: $(tail -n 1 "$snap/clog")"; fi
  # A file export-ignore keeps out of the archive is still one the commit
  # holds.
  git -C "$snap/c" rm -rq assets/art && : >"$snap/c/docs/notes.md" && echo 'docs/notes.md export-ignore' >>"$snap/c/.gitattributes"
  git -C "$snap/c" add -A && git -C "$snap/c" -c user.name=t -c user.email=t@example.invalid commit -qm hidden
  if "$snap/c/tools/check-tree" HEAD >"$snap/clog" 2>&1; then bad 'a commit with an export-ignored file outside the rule passes the check'
  elif grep -q 'docs/notes.md is not in the rule' "$snap/clog"; then ok; else bad "an export-ignored file failed for another reason: $(tail -n 1 "$snap/clog")"; fi
else
  bad 'cannot clone the repository for the commit row'
fi
rm -rf "$snap"

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
