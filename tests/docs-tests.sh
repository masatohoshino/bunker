#!/usr/bin/env bash
# Offline checks of the docs' shape: every line the README's quick-start
# Install and its chapter for another computer or a phone give to type or
# run is one a setup guide gives, every setup guide has the same headings, no status line and
# a last line back to the README's Use, each environment the README lists
# is a bare link to a guide that exists, the labels the README gives
# equal coord's, the launcher's version is the plugin's, each host's
# plugin icon is a file, connector.md keeps its size, it and muse.md a
# revision number (or their last dated revision, as listed below),
# every skill's SKILL.md fits Codex's limit and names each file in its
# references/ as a coord guide topic, muse.md's pointers into connector.md resolve, and each
# place that tells a reader what 🐾 means still says it. No network.
set -u

here=$(cd "$(dirname "$0")" && pwd)
root="$here/.."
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
rows=$(awk '/^#+ Labels$/ { p = 1; next } p && /^#/ { exit } p' "$root/README.md" |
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
lv=$(sed -n 's/^VERSION=//p' "$root/skills/bunker-memory/scripts/coord")
mv=$(sed -n 's/^ *"version": "\(.*\)",*$/\1/p' "$root/plugin.json")
if [ -n "$lv" ] && [ "$lv" = "$mv" ]; then ok; else bad "launcher VERSION [$lv], plugin.json version [$mv]"; fi

# Each host shows the icon from a file it names: Codex reads the root
# plugin.json only while it has the Agent Plugins $schema, and takes the logo
# and composer icon from paths under extensions["com.openai"].interface, which
# it does not check, and each skill's icons from its agents/openai.yaml, a path
# from the skill's directory that must stay under the plugin's assets/; Claude
# Code reads .claude-plugin/icon.png, a copy of the source's PNG. A moved or
# renamed icon leaves a broken or generic icon and no error.
name="plugin-icons-resolve"
missing=""
schema=$(jq -r '."$schema" // ""' "$root/plugin.json")
[ "$schema" = "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json" ] ||
  missing="$missing plugin.json \$schema [$schema];"
for key in logo composerIcon; do
  p=$(jq -r --arg k "$key" '.extensions["com.openai"].interface[$k] // ""' "$root/plugin.json")
  case $p in
    ./?*) [ -f "$root/${p#./}" ] || missing="$missing $key [$p] is not a file;" ;;
    *) missing="$missing $key [$p] is not ./PATH;" ;;
  esac
done
for y in "$root"/skills/*/agents/openai.yaml; do while read -r p; do
  case $p in ../../assets/?*) [ -f "${y%/agents/openai.yaml}/$p" ] || missing="$missing ${y#"$root"/} [$p] is not a file;" ;; *) missing="$missing ${y#"$root"/} [$p] is not under assets/;" ;; esac; done < <(sed -n 's/^ *icon_[a-z]*: "\(.*\)"$/\1/p' "$y"); done
if [ ! -f "$root/.claude-plugin/icon.png" ]; then
  missing="$missing .claude-plugin/icon.png is missing;"
elif ! cmp -s "$root/.claude-plugin/icon.png" "$root/assets/art/icon/icon.png"; then
  missing="$missing .claude-plugin/icon.png differs from assets/art/icon/icon.png;"
fi
if [ -z "$missing" ]; then ok; else bad "$missing"; fi

# connector.md is pasted whole into a chat app's project instructions, whose
# room is limited: it stays within the budget it had when it was last
# measured, so whatever is added is paid for by a trim. Characters are counted
# without a locale: every UTF-8 byte that is not a continuation byte.
connector="$root/skills/bunker-memory/connector.md"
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
  name="revision $f" p="$root/skills/bunker-memory/$f" want="Revision $last."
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
  "skills/bunker-memory/SKILL.md|🐾 (U+1F43E) marks what you read from Bunker memory, or wrote to it in this reply, once per largest unit resting wholly on the record, at the end of its heading (nothing under it is marked), of the line introducing its list or table, or of its sentence or paragraph. In a unit with any line of your own (a guess, proposal, work report or tool output), each line from the record ends with 🐾 instead; keep the two apart where you can. Nothing else carries it" \
  "skills/bunker-memory/connector.md|end with 🐾 what you read from Bunker memory or wrote to it in this reply, once per largest unit wholly so: its heading, the line introducing its list or table, or its sentence or paragraph; in a unit with any line of yours (a guess, a proposal), each line from the record. Keep the two apart. Nothing else carries it" \
  "skills/bunker-memory/muse.md|🐾 marks what you read from Bunker memory, or wrote to it in this reply, once per largest unit resting wholly on the record, at the end of its heading (nothing under it is marked), of the line introducing its list or table, or of its sentence or paragraph; in a unit with any line of your own, each line from the record ends with 🐾 instead. Keep the two apart; nothing else carries it" \
  "skills/bunker/SKILL.md|🐾 ends what a reply read from or wrote to Bunker memory, never your words" \
  "skills/bunker/references/report-format.md|or a list, wholly from the record carries it once, at the end of its title, heading or lead-in line, and no row or item under it does; a line standing alone ends with it, after its link. A table or list with any line of your own carries it at the end of each line from the record instead. Nothing else carries it" \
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
launch="$root/skills/bunker/references/launch.md"
prompt=$(grep '^ *"You are the session for Task' "$launch")
name="launch-prompt-reads-the-page claude-code"
case $prompt in
  *"Preferences section of the page with coord show BUNKER.md --repo OWNER/NAME,"*) ok ;;
  *) bad "the prompt does not read the page with coord show: $prompt" ;;
esac
for row in \
  "local|$launch|the prompt says \`coord show BUNKER.md\` instead of \`coord show BUNKER.md --repo OWNER/NAME\`" \
  "codex|$launch|in place of \`coord\` in the prompt's read of the page" \
  "openclaw|$root/skills/bunker/references/openclaw.md|The launch prompt is launch.md's, which names the page's Preferences for the worker and how to read them (\`coord show BUNKER.md\`)"; do
  host=${row%%|*} rest=${row#*|}
  file=${rest%%|*} phrase=${rest#*|}
  name="launch-prompt-reads-the-page $host"
  if flat "$file" | grep -Fq -e "$phrase"; then ok; else bad "${file#"$root"/} no longer says: $phrase"; fi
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
  "references/record.md|## Before a Mission Talk that belongs to no Mission is still recorded, without asking" \
  "references/record.md|\`coord items --kind other"; do
  name="record-before-a-mission ${row%%|*}"
  if flat "$root/skills/bunker/${row%%|*}" | grep -Fq -e "${row#*|}"; then ok; else bad "no longer says: ${row#*|}"; fi
done

# Codex truncates a plugin skill's SKILL.md past 8000 bytes
# (MAX_SKILL_PROMPT_BYTES), so the rules after that point never reach it:
# whatever does not fit goes to references/ beside the skill.
for skill in bunker-memory bunker bunker-maintenance; do
  name="skill-size $skill"
  bytes=$(wc -c <"$root/skills/$skill/SKILL.md" | tr -d ' ')
  if [ "$bytes" -le 8000 ]; then ok; else bad "$bytes bytes, over Codex's 8000"; fi
done

# The lead runs its scripts by the paths its allowed-tools name.
name=lead-script-paths
# shellcheck disable=SC2016 # literal backquotes
if flat "$root/skills/bunker/SKILL.md" | grep -q 'run `scripts/lead-digest`.*through `scripts/lead-coord`\|through `scripts/lead-coord`.*run `scripts/lead-digest`'; then ok; else bad "names lead-digest or lead-coord without scripts/"; fi

# A rule moved to references/ reaches an agent only when SKILL.md sends it
# there, as a topic coord guide prints from the closed list in
# cmd/coord/claude.go: every file in references/ is a topic of that list
# that its SKILL.md names (`coord guide <topic>`), and every topic is a file.
topics=$(sed -n 's/^\t{"\([a-z-]*\)", "\(skills\/[^"]*\)"},$/\1 \2/p' "$root/cmd/coord/claude.go")
name="guide-topics"
out=''
[ -n "$topics" ] || out=" no-topic-list"
while read -r t f; do
  [ -z "$t" ] || [ -f "$root/$f" ] || out="$out missing:$f"
  [ -z "$t" ] || [ "$(basename "$f" .md)" = "$t" ] || out="$out misnamed:$t"
done <<<"$topics"
if [ -z "$out" ]; then ok; else bad "${out# }"; fi
for dir in "$root"/skills/*/; do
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

# muse.md is a loader: Muse reads connector.md from Bunker memory at the
# path coord doctor writes it, knows a pasted copy by its first line, and
# changes connector.md's rules named in bold (one word, no period, such as
# **Recall**). A path, first line or rule renamed in connector.md or coord
# alone would leave Muse reading nothing or overriding nothing, so each
# must still resolve.
name="muse-loader-resolves"
loader="$root/skills/bunker-memory/muse.md"
path=$(sed -n 's/^const connectorPath = "\(.*\)"$/\1/p' "$root/cmd/coord/doctor.go")
out=''
if [ -z "$path" ] || [ ! -f "$root/$path" ]; then out="$out no-connector-file:$path"
elif ! grep -qF "\`$path\`" "$loader"; then out="$out path-not-named:$path"
fi
grep -qF "\`$(head -n 1 "$connector")\`" "$loader" || out="$out first-line-not-quoted"
rules=$(grep -oE '\*\*[A-Z][a-z]+\*\*' "$loader" | sort -u)
[ -n "$rules" ] || out="$out no-rule-named"
for r in $rules; do
  grep -qF -- "- ${r%\*\*}.**" "$connector" || out="$out not-a-rule:$r"
done
if [ -z "$out" ]; then ok; else bad "${out# }"; fi

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
