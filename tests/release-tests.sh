#!/usr/bin/env bash
# Offline tests of tools/release and tools/public-text-check: on a scratch
# copy of this repository with a bare remote, a stub go (GO) that builds a
# file naming its platform and version, and a stub gh whose releases live
# in a folder. They cover what a release relies on: prepare's commit and
# its refusals, verify's refusals (a rebuild that does not give
# coord.sha256's sums among them), pr-check, the draft and its refill,
# check-assets on a wrong file, and promote, which moves main only after a
# person published a release that downloads as a launcher downloads it.
# No network.
set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
pass=0 fail=0 name=''
ok() { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); printf 'FAIL %s: %s\n' "$name" "$1"; }
s=$(mktemp -d)
s=$(cd "$s" && pwd -P)
trap 'rm -rf "$s"' EXIT
mkdir -p "$s/bin" "$s/gh"

# go: env GOVERSION, GOOS, GOARCH; build writes to -o its platform,
# version and STUB_SALT (another compiler's bytes), and, as Go does, the
# settings that change the bytes: the folder without -trimpath, the commit
# without -buildvcs=false, and GOAMD64, GOARM64, GOFLAGS and GOEXPERIMENT.
# As Go does, a setting empty in the environment is read from the go env
# file (STUB_GOENV_FILE, as go env -w writes it) unless GOENV=off, and a
# GOTOOLCHAIN of goX.Y.Z runs that Go instead of this one (STUB_GOVERSION).
cat >"$s/bin/go" <<'EOF'
#!/bin/sh
setting() {
  v=$(printenv "$1")
  [ -n "$v" ] || [ "${GOENV-}" = off ] || [ ! -f "${STUB_GOENV_FILE-}" ] || v=$(sed -n "s/^$1=//p" "$STUB_GOENV_FILE")
  printf '%s' "$v"
}
ver=$STUB_GOVERSION
case $(setting GOTOOLCHAIN) in go1.*) ver=$(setting GOTOOLCHAIN) ;; esac
case $1 in
  env)
    case $2 in GOVERSION) echo "$ver" ;; GOOS) echo linux ;; GOARCH) echo amd64 ;; esac ;;
  build)
    out='' fl='' dir=$PWD vcs=$(git rev-parse HEAD 2>/dev/null)
    while [ $# -gt 0 ]; do
      case $1 in -o) out=$2 && shift ;; -ldflags) fl=$2 && shift ;; -trimpath) dir='' ;; -buildvcs=false) vcs='' ;; esac
      shift
    done
    printf 'coord %s %s %s [%s] %s %s %s %s %s %s %s\n' "$ver" "$GOOS" "$GOARCH" "$fl" "${STUB_SALT:-}" "$dir" "$vcs" \
      "$(setting GOAMD64)" "$(setting GOARM64)" "$(setting GOFLAGS)" "$(setting GOEXPERIMENT)" >"$out" ;;
  *) exit 2 ;;
esac
EOF
printf 'GOFLAGS=-tags=x\nGOEXPERIMENT=y\n' >"$s/goenv-flags"
printf 'GOTOOLCHAIN=go%s\n' "$(tr -d ' \n' <"$root/.go-version")" >"$s/goenv-toolchain"
# gh: releases in $GHS/releases.json, asset N of release R as $GHS/a/N
# with $GHS/a/N.meta "R name"; release download copies a published
# release's assets.
cat >"$s/bin/gh" <<'EOF'
#!/usr/bin/env bash
set -eu
d=$GHS r=$d/releases.json
[ -f "$r" ] || echo '[]' >"$r"
mkdir -p "$d/a"
echo "gh $*" >>"$d/calls.log"
next() { n=$(cat "$d/n" 2>/dev/null || echo 100); echo $((n + 1)) >"$d/n"; echo $((n + 1)); }
if [ "$1" = release ] && [ "$2" = download ]; then
  tag=$3 dir=''
  while [ $# -gt 0 ]; do case $1 in --dir) dir=$2 && shift ;; esac; shift; done
  id=$(jq -r --arg t "$tag" '.[] | select(.tag_name == $t and .draft == false) | .id' "$r")
  [ -n "$id" ] || { echo 'release not found' >&2; exit 1; }
  mkdir -p "$dir"
  for m in "$d"/a/*.meta; do
    [ -f "$m" ] || continue
    read -r rid nm <"$m"
    [ "$rid" = "$id" ] && cp "${m%.meta}" "$dir/$nm"
  done
  exit 0
fi
[ "$1" = api ] || exit 2
shift
method=GET input='' accept='' url=''
while [ $# -gt 0 ]; do
  case $1 in
    -X) method=$2 && shift ;;
    --input) input=$2 && shift ;;
    -H) case $2 in Accept:*) accept=$2 ;; esac && shift ;;
    --paginate) ;;
    *) url=$1 ;;
  esac
  shift
done
url=${url#https://uploads.github.com/}
path=${url%%\?*} q=${url#"$path"}
case "$method $path" in
  'GET repos/'*/actions/workflows/release.yml/runs)
    if [ -f "$d/runs.json" ]; then cat "$d/runs.json"; else echo '{"workflow_runs":[]}'; fi ;;
  'GET repos/'*/*/releases) cat "$r" ;;
  'POST repos/'*/*/releases)
    id=$(next) repo=${path#repos/} repo=${repo%/releases}
    o=$(jq -c --argjson id "$id" --arg repo "$repo" '. + {id: $id, prerelease: false, immutable: false,
      upload_url: "https://uploads.github.com/repos/\($repo)/releases/\($id)/assets{?name,label}",
      html_url: "https://github.com/\($repo)/releases/tag/\(.tag_name)"}' "${input/#-//dev/stdin}")
    jq --argjson o "$o" '. + [$o]' "$r" >"$r.new" && mv "$r.new" "$r"
    echo "$o" ;;
  'PATCH repos/'*/releases/*)
    # As GitHub does, an edit of a draft that does not name its tag makes
    # it untagged, and, with immutable releases on, publishing makes the
    # release immutable.
    id=${path##*/}
    jq --argjson id "$id" --slurpfile b "${input/#-//dev/stdin}" 'map(if .id == $id then . + $b[0]
      + (if .draft and ($b[0] | has("tag_name") | not) then {tag_name: "untagged-\(.id)"} else {} end)
      + (if $b[0].draft == false then {immutable: true} else {} end) else . end)' "$r" >"$r.new" && mv "$r.new" "$r" ;;
  'GET repos/'*/releases/*/assets)
    id=${path%/assets} id=${id##*/}
    for m in "$d"/a/*.meta; do
      [ -f "$m" ] || continue
      read -r rid nm <"$m"
      [ "$rid" = "$id" ] && printf '{"id":%s,"name":"%s"}\n' "$(basename "${m%.meta}")" "$nm"
    done | jq -s . ;;
  'POST repos/'*/releases/*/assets)
    id=${path%/assets} id=${id##*/} a=$(next)
    cp "$input" "$d/a/$a" && echo "$id ${q#?name=}" >"$d/a/$a.meta" && echo '{}' ;;
  'GET repos/'*/releases/assets/*)
    [ "$accept" = 'Accept: application/octet-stream' ] || exit 3
    cat "$d/a/${path##*/}" ;;
  'DELETE repos/'*/releases/assets/*) rm "$d/a/${path##*/}" "$d/a/${path##*/}.meta" ;;
  *) echo "gh stub: no $method $path" >&2; exit 4 ;;
esac
EOF
chmod +x "$s/bin/go" "$s/bin/gh"
export PATH="$s/bin:$PATH" GO="$s/bin/go" GHS="$s/gh" PUBLIC_TEXT_WORDS="$s/words"
STUB_GOVERSION=go$(tr -d ' \n' <"$root/.go-version")
export STUB_GOVERSION
: >"$s/words"
# A release commit carries the identity of whoever runs prepare.
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
G() { git -c user.name=t -c user.email=t@example.invalid -c init.defaultBranch=main "$@"; }

# The repository as checked out (each tracked or new file as it is now),
# one commit, with an Unreleased section, on main and next of a bare remote.
w=$s/w
mkdir "$w"
(cd "$root" && git ls-files -co --exclude-standard -z | xargs -0 tar -cf -) | tar -xf - -C "$w"
cl=$w/plugins/bunker/CHANGELOG.md
if ! grep -qx '## Unreleased' "$cl"; then
  { printf '# Changelog\n\n## Unreleased\n\n- A change.\n\n' && sed 1,2d "$cl"; } >"$s/cl" && mv "$s/cl" "$cl"
fi
# The launcher downloads from o/bunker, and origin is its GitHub URL, which
# git reaches in a bare repository here.
sed -i.b 's|^RELEASE_REPO=.*|RELEASE_REPO=o/bunker|' "$w/plugins/bunker/skills/bunker-memory/scripts/coord" && rm "$w/plugins/bunker/skills/bunker-memory/scripts/coord.b"
G -C "$w" init -q && G -C "$w" add -A && G -C "$w" commit -qm base
G init -q --bare "$s/remote.git"
G -C "$w" config url."$s/remote.git".insteadOf https://github.com/o/bunker.git
G -C "$w" config --add url."$s/remote.git".insteadOf https://github.com/o/other.git
G -C "$w" remote add origin https://github.com/o/bunker.git
G -C "$w" remote add other https://github.com/o/other.git
G -C "$w" push -q origin HEAD:main HEAD:next
G -C "$w" checkout -q -b next
old=$(sed -n 's/^VERSION=//p' "$w/plugins/bunker/skills/bunker-memory/scripts/coord")
new=$(echo "$old" | awk -F. '{ print $1 "." $2 "." $3 + 1 }')
R="$w/tools/release"
run() { out=$("$@" 2>&1); rc=$?; }
has() { if printf '%s\n' "$out" | grep -qE "$1"; then ok; else bad "want /$1/ in: $(printf '%s' "$out" | tail -n 3)"; fi; }
rc_is() { if [ "$rc" = "$1" ]; then ok; else bad "exit $rc, want $1: $(printf '%s' "$out" | tail -n 3)"; fi; }

# prepare refuses what a release cannot be made from, and writes nothing.
name=prepare-refuses
while IFS='|' read -r what act undo want; do
  cd "$w" || exit 1
  eval "$act"
  cd "$s" || exit 1
  run "$R" prepare "$([ "$what" = 'an older version' ] && echo 0.0.1 || echo "$new")"
  rc_is 1; has "$want"
  cd "$w" || exit 1
  eval "$undo"
  cd "$s" || exit 1
  [ "$(G -C "$w" rev-parse --abbrev-ref HEAD)" = next ] && [ -z "$(G -C "$w" status --porcelain)" ] || bad "$what left the checkout changed"
done <<'ROWS'
a change in the checkout|echo x >>README.md|git checkout -q README.md|has changes
an older version|:|:|is not newer than
another Go|export STUB_GOVERSION=go1.0.0|export STUB_GOVERSION=go$(tr -d ' \n' <.go-version)|a release is built with go
another Go, which go env -w switches to the release's|export STUB_GOVERSION=go1.0.0 STUB_GOENV_FILE=$s/goenv-toolchain|export STUB_GOVERSION=go$(tr -d ' \n' <.go-version) && unset STUB_GOENV_FILE|a release is built with go.*, and .* is go1.0.0
no Unreleased section|sed -i.b 's/^## Unreleased$/## Later/' plugins/bunker/CHANGELOG.md && rm plugins/bunker/CHANGELOG.md.b && git -c user.name=t -c user.email=t@x commit -qam x && git push -q origin HEAD:next|git reset -q --hard HEAD~1 && git push -q -f origin HEAD:next|no Unreleased section
another branch|git checkout -q main|git checkout -q next|prepared on next or on an emergency fix
a commit not on origin|git -c user.name=t -c user.email=t@x commit -q --allow-empty -m x|git reset -q --hard HEAD~1|next here is not next on origin
ROWS

# prepare: the release commit on its own branch, every version file and the
# CHANGELOG heading changed, coord.sha256 of the stub's six builds, and
# verify passes on it, with go env -w naming another Go, which a release
# does not run.
name=prepare
printf 'GOTOOLCHAIN=go1.99.0\n' >"$s/goenv-other"
run env STUB_GOENV_FILE="$s/goenv-other" "$R" prepare "$new"
rc_is 0; has "^release: v$new at [0-9a-f]+ passes"; has "the branch release-$new holds the release commit"
if [ "$(G -C "$w" rev-parse --abbrev-ref HEAD)" = "release-$new" ]; then ok; else bad 'not on the release branch'; fi
for f in .claude-plugin/marketplace.json plugins/bunker/.claude-plugin/plugin.json plugins/bunker/.codex-plugin/plugin.json plugins/bunker/plugin.json; do
  if grep -q "\"version\": \"$new\"" "$w/$f"; then ok; else bad "$f has no version $new"; fi
done
if grep -qx "VERSION=$new" "$w/plugins/bunker/skills/bunker-memory/scripts/coord"; then ok; else bad 'launcher VERSION'; fi
if [ "$(grep -m1 '^## ' "$cl")" = "## $new" ] && ! grep -qx '## Unreleased' "$cl"; then ok; else bad 'CHANGELOG heading'; fi
sha=$w/plugins/bunker/skills/bunker-memory/scripts/coord.sha256
if [ "$(sed -n 1,2p "$sha")" = "$(printf '# coord %s\n# built with %s' "$new" "$STUB_GOVERSION")" ] && [ "$(grep -c '^[0-9a-f]\{64\}  coord-' "$sha")" = 6 ]; then ok; else bad "coord.sha256: $(head -3 "$sha")"; fi
if [ -z "$(G -C "$w" status --porcelain)" ]; then ok; else bad 'prepare left changes'; fi
rel=$(G -C "$w" rev-parse HEAD)
# The release commit verifies in another folder, with other settings in the
# environment and saved by go env -w: the build leaves out the folder, the
# commit, the environment and the go env file.
G clone -q -b "release-$new" "$w" "$s/w2"
run env GOAMD64=v3 GOARM64=v9.0 GOFLAGS=-mod=mod GOEXPERIMENT=x STUB_GOENV_FILE="$s/goenv-flags" "$s/w2/tools/release" verify
rc_is 0; has "^release: v$new at [0-9a-f]+ passes"

# verify refuses a commit that is not a release, each for its reason.
name=verify-refuses
while IFS='|' read -r what act want; do
  G -C "$w" checkout -q -B probe "$rel"
  cd "$w" || exit 1
  eval "$act"
  cd "$s" || exit 1
  G -C "$w" commit -qam "$what" >/dev/null
  run "$R" verify
  rc_is 1; has "$want"
done <<'ROWS'
a rebuild with other bytes|export STUB_SALT=x|does not give the sums
a manifest of another version|sed -i.b 's/"version": "[0-9.]*"/"version": "9.9.9"/' plugins/bunker/plugin.json && rm plugins/bunker/plugin.json.b|plugins/bunker/plugin.json gives version 9.9.9
an Unreleased section left|{ printf '# Changelog\n\n## Unreleased\n\n- x\n\n' && sed 1,2d plugins/bunker/CHANGELOG.md; } >c && mv c plugins/bunker/CHANGELOG.md|still has an Unreleased section
coord.sha256 of another Go|sed -i.b '2s/.*/# built with go1.0.0/' plugins/bunker/skills/bunker-memory/scripts/coord.sha256 && rm plugins/bunker/skills/bunker-memory/scripts/coord.sha256.b|and .go-version names
notes naming a record's number|{ sed -n '1,4p' plugins/bunker/CHANGELOG.md && echo '- As decided in Task 894.' && sed '1,4d' plugins/bunker/CHANGELOG.md; } >c && mv c plugins/bunker/CHANGELOG.md|release notes .* name something private
a file the tree check does not take|echo x >notes.txt && git add notes.txt|notes.txt is not in the rule
ROWS
unset STUB_SALT
G -C "$w" checkout -q "release-$new" && G -C "$w" branch -qD probe
run "$R" verify --tag "v0.0.1"
rc_is 1; has 'the tag v0.0.1 is not'

# pr-check: a pull request keeps the version and coord.sha256 of its base.
name=pr-check
G -C "$w" checkout -q -b work main && echo x >>"$w/README.md" && G -C "$w" commit -qam work
run "$R" pr-check main; rc_is 0
run "$R" pr-check "$rel"; rc_is 1; has 'changes the version from'
G -C "$w" checkout -q -b work2 main
printf '# coord %s\n' "$old" >>"$sha" && G -C "$w" commit -qam sums
run "$R" pr-check main; rc_is 1; has 'changes .*coord.sha256'
G -C "$w" checkout -q "release-$new"

# The release: the tag on the release commit, the draft with its nine
# files as built, a refill of the same draft, a wrong file caught.
name=draft
G -C "$w" tag "v$new" && G -C "$w" push -q origin "release-$new:next" "v$new"
run "$R" verify --tag "v$new" --dist "$s/dist"; rc_is 0
run "$R" draft --repo o/bunker --dist "$s/dist"
rc_is 0; has "made the draft v$new"; has "the draft v$new of o/bunker holds the nine files"
if [ "$(find "$GHS/a" -name '*.meta' | wc -l | tr -d ' ')" = 9 ]; then ok; else bad 'not nine assets'; fi
run "$R" draft --repo o/bunker --dist "$s/dist"
rc_is 0; has 'emptied the draft'
if [ "$(jq length "$GHS/releases.json")" = 1 ] && [ "$(find "$GHS/a" -name '*.meta' | wc -l | tr -d ' ')" = 9 ]; then ok; else bad 'a refill made another release or kept old files'; fi
a=$(grep -l ' coord-linux-arm64$' "$GHS"/a/*.meta) && echo tampered >>"${a%.meta}"
run "$R" check-assets "v$new" --repo o/bunker
rc_is 1; has 'coord-linux-arm64 hashes to'
run "$R" draft --repo o/bunker --dist "$s/dist"; rc_is 0

# promote: only to the repository the remote and the launcher name, for
# the tag of its commit's version, not before the release was published;
# publish: not while a Release run of the tag may fill the draft again, nor
# a draft with a wrong file. Then main moves to the tag, and a published
# release is never filled again.
name=promote
main0=$(G -C "$s/remote.git" rev-parse main)
run "$R" promote "v$new" --repo o/other
rc_is 1; has 'the remote origin pushes to o/bunker, not o/other; main stays'
run "$R" promote "v$new" --repo o/other --remote other
rc_is 1; has 'the launcher at v'"$new"' downloads from o/bunker, not o/other; main stays'
G -C "$w" tag v9.9.9 "$rel" && G -C "$w" push -q origin v9.9.9
run "$R" promote v9.9.9 --repo o/bunker
rc_is 1; has "the tag v9.9.9 is on a commit of version $new; main stays"
run "$R" promote "v$new" --repo o/bunker
rc_is 1; has 'is a draft'
if [ "$(G -C "$s/remote.git" rev-parse main)" = "$main0" ]; then ok; else bad 'main moved before publishing'; fi
echo '{"workflow_runs":[{"status":"in_progress"}]}' >"$GHS/runs.json"
run "$R" publish "v$new" --repo o/bunker
rc_is 1; has 'a Release run of v'"$new"' is queued or running'
rm "$GHS/runs.json"
a=$(grep -l ' coord-linux-arm64$' "$GHS"/a/*.meta) && cp "${a%.meta}" "$s/arm" && echo x >>"${a%.meta}"
run "$R" publish "v$new" --repo o/bunker
rc_is 1; has 'coord-linux-arm64 hashes to'
cp "$s/arm" "${a%.meta}"
if [ "$(jq -r '.[0].draft' "$GHS/releases.json")" = true ]; then ok; else bad 'a refused publish published'; fi
run "$R" publish "v$new" --repo o/bunker
rc_is 0; has "published v$new"
if [ "$(jq -r '.[0] | "\(.draft) \(.tag_name)"' "$GHS/releases.json")" = "false v$new" ]; then ok; else bad "the release after publish: $(jq -c '.[0] | {draft, tag_name}' "$GHS/releases.json")"; fi
run "$R" publish "v$new" --repo o/bunker; rc_is 1; has 'already published'
# A release published while immutable releases were off.
jq '.[0].immutable = false' "$GHS/releases.json" >"$s/r" && cp "$GHS/releases.json" "$s/r0" && mv "$s/r" "$GHS/releases.json"
run "$R" promote "v$new" --repo o/bunker
rc_is 1; has "the release v$new is not immutable"; has 'main stays'
mv "$s/r0" "$GHS/releases.json"
if [ "$(G -C "$s/remote.git" rev-parse main)" = "$main0" ]; then ok; else bad 'main moved to a release that is not immutable'; fi
a=$(grep -l ' LICENSE$' "$GHS"/a/*.meta) && cp "${a%.meta}" "$s/lic" && echo x >>"${a%.meta}"
run "$R" promote "v$new" --repo o/bunker
rc_is 1; has 'LICENSE of the release is not'; has 'main stays'
cp "$s/lic" "${a%.meta}"
run "$R" promote "v$new" --repo o/bunker
rc_is 0; has "main of origin moved to v$new"
if [ "$(G -C "$s/remote.git" rev-parse main)" = "$rel" ]; then ok; else bad 'main did not move to the tag'; fi
run "$R" promote "v$new" --repo o/bunker; rc_is 0; has 'already at'
run "$R" draft --repo o/bunker --dist "$s/dist"; rc_is 1; has 'already published'

# An emergency fix: a release from a branch off the tag moves main, and
# promote says that main is not in next; main never moves back.
name=promote-fix
G -C "$w" checkout -q -b "fix-$new" "v$new"
{ printf '# Changelog\n\n## Unreleased\n\n- A fix.\n\n' && sed 1,2d "$cl"; } >"$s/cl" && mv "$s/cl" "$cl" && G -C "$w" commit -qam fix
G -C "$w" push -q origin "fix-$new"
fix=$(echo "$new" | awk -F. '{ print $1 "." $2 "." $3 + 1 }')
run "$R" prepare "$fix"; rc_is 0
G -C "$w" tag "v$fix" && G -C "$w" push -q origin "v$fix"
rm -rf "$s/dist2" && "$R" verify --tag "v$fix" --dist "$s/dist2" >/dev/null 2>&1
run "$R" draft --repo o/bunker --dist "$s/dist2"; rc_is 0
run "$R" publish "v$fix" --repo o/bunker; rc_is 0
run "$R" promote "v$fix" --repo o/bunker
rc_is 0; has "main of origin moved to v$fix"; has "v$fix is not in next of origin"
run "$R" promote "v$new" --repo o/bunker
rc_is 1; has 'is not behind'

# The fix's release comes back to next by a merge from main, which next's
# own Unreleased section makes conflict in the CHANGELOG, resolved as
# RELEASING.md says. CI's checks of the pull request (pr-check) and of the
# push to next (merged) take it as the tag's release, and refuse it when
# the version, coord.sha256 or the CHANGELOG are not the release's.
name=back
G -C "$w" fetch -q origin && G -C "$w" checkout -q -B next origin/next
{ printf '# Changelog\n\n## Unreleased\n\n- A later change.\n\n' && sed 1,2d "$cl"; } >"$s/cl" && mv "$s/cl" "$cl" && G -C "$w" commit -qam later
nx=$(G -C "$w" rev-parse HEAD)
run "$R" merged "$nx"; rc_is 0; has 'no release in this push'
G -C "$w" merge -q --no-ff --no-commit "v$fix" >/dev/null 2>&1
{ printf '# Changelog\n\n## Unreleased\n\n- A later change.\n\n' && G -C "$w" show "v$fix:plugins/bunker/CHANGELOG.md" | sed 1,2d; } >"$s/cl" && mv "$s/cl" "$cl"
G -C "$w" add -A && G -C "$w" commit -qm "Merge v$fix into next"
bk=$(G -C "$w" rev-parse HEAD)
run "$R" pr-check "$nx"; rc_is 0; has "v$fix comes back from its tag"
run "$R" merged "$nx"; rc_is 0; has "v$fix comes back from its tag"
while IFS='|' read -r what act want; do
  G -C "$w" checkout -q -B probe "$bk"
  cd "$w" || exit 1
  eval "$act"
  git -c user.name=t -c user.email=t@x commit -q -a --amend --no-edit
  cd "$s" || exit 1
  run "$R" merged "$nx"; rc_is 1; has "$want"
  run "$R" pr-check "$nx"; rc_is 1
done <<'ROWS'
coord.sha256 written by hand|echo '# x' >>plugins/bunker/skills/bunker-memory/scripts/coord.sha256|coord.sha256 is not the one of v
the release's section dropped|sed -i.b '/^## [0-9]/,$d' plugins/bunker/CHANGELOG.md && rm plugins/bunker/CHANGELOG.md.b|does not keep ## Unreleased first and ## .* under it
a manifest of another version|sed -i.b 's/"version": "[0-9.]*"/"version": "0.0.9"/' plugins/bunker/plugin.json && rm plugins/bunker/plugin.json.b|plugins/bunker/plugin.json gives version 0.0.9
ROWS
G -C "$w" checkout -q "release-$new" && G -C "$w" branch -qD probe
# A release's pull request merged: the push carries the release, which
# merged verifies.
run "$R" merged "$main0"; rc_is 0; has "^release: v$new at [0-9a-f]+ passes"

# public-text-check: what may go to the public repository. Each row: the
# text, 0 (clean) or 1, and --fork for a pull request from another
# person's fork.
name=public-text
echo bunkerlab >"$s/words"
while IFS='|' read -r text want fork; do
  out=$(printf '%s\n' "$text" | "$root/tools/public-text-check" ${fork:+"$fork"} 2>&1); rc=$?
  if [ "$rc" = "$want" ]; then ok; else bad "[$text] ${fork:-} exit $rc, want $want: $out"; fi
done <<'ROWS'
Fixes masatohoshino/bunker#12 and https://github.com/masatohoshino/bunker/issues/3.|0
coord show '#N' prints the page lines of `[#N](`.|0
coord show '#12' prints the page lines.|1
As `#7` says.|1
As `coord show '#894'` says.|1
Reads ~/.claude and /home/<you>/x.|0
From masatohoshino/bunker-memory.|1
See https://github.com/MasatoHoshino/Private-Thing/pull/2|1
Built in /home/alice/dev/x.|1
Built in C:\Users\alice\dev.|1
Built in /home/alice.|1
Kept in /Users/Shared/bunker and /home/$USER/x.|0
Under /home/name, or /Users/Shared, as a rule.|0
Kept in /home/Shared/bunker.|1
Built by /home/alice, then.|1
Fixes #12.|0|--fork
As Task 894 said.|1|--fork
From masatohoshino/bunker-memory.|1|--fork
As #892 said.|1
As Task 894 and Mission 893 said.|1
From pull request 228.|1
Tried in BunkerLab first.|1
ROWS

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
