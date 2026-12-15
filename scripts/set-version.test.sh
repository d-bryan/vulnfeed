#!/usr/bin/env bash
# Tests for scripts/set-version.sh on a copy of the files it writes, in a
# throwaway repository with its own tags. SET_VERSION_SKIP_GENERATE=1 leaves
# out the SDK and chart README generators; a stub `make` stands in for them
# where their calls are the subject. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
# shellcheck source=version-files.sh
. "$here/version-files.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
# No file-system monitor daemon for a repository that is deleted at the end.
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.fsmonitor GIT_CONFIG_VALUE_0=false

old=$(version_read) || {
	echo "FAIL the repository's VERSION is not X.Y.Z"
	exit 1
}
new="${old%%.*}.$(($(echo "$old" | cut -d. -f2) + 1)).0"
today=$(date +%Y-%m-%d)
digest=sha256:$(printf 'ab%.0s' $(seq 1 32))

git_() { git -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false -c tag.gpgsign=false "$@"; }

# ok <description> <command...>: passes when the command succeeds.
ok() {
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc"
		fail=1
	fi
}

# same <diff args>: no difference. The redirect is here, not on the ok call,
# which would hide its message too.
# shellcheck disable=SC2329 # run through ok
same() { diff -r "$@" >/dev/null; }

# tree_sum <dir>: a checksum of every file but .git.
tree_sum() { (cd "$1" && find . -type f ! -path './.git/*' | sort | xargs shasum | shasum); }

# fixture <dir>: a repository holding the scripts and the listed files at the
# repository's version, with a digest on one image and lines that must stay
# as they are, then the tag v<old> and commits of every kind after it.
fixture() {
	local d=$1 f
	mkdir -p "$d/scripts"
	git init -q -b master "$d"
	for f in version-files.sh set-version.sh version-check.sh changelog-section.sh; do
		cp "$here/$f" "$d/scripts/$f"
	done
	for f in $version_files; do
		mkdir -p "$d/$(dirname "$f")"
		cp "$root/$f" "$d/$f"
	done
	# Digests as a release's charts carry them, and what must not change.
	sed -E "s#(${version_registry}/vulnfeed:[0-9.]+)\$#\\1@${digest}#" "$d/deploy/charts/vulnfeed/values.yaml" >"$d/values.tmp"
	mv "$d/values.tmp" "$d/deploy/charts/vulnfeed/values.yaml"
	cat >>"$d/deploy/compose/compose.published.yaml" <<EOT
# keep: localhost/vulnfeed:0.1.3
# keep: ${version_registry}/vulnfeed-data:0.1.3-demo@${digest}
# keep: ghcr.io/other/vulnfeed:0.1.3
# keep: xghcr.io/d-bryan/vulnfeed:0.1.3
# keep: ${version_registry}/vulnfeed-datafoo:0.1.3
EOT
	mkdir -p "$d/sdk"
	echo generated >"$d/sdk/generated.txt"
	echo dirty >"$d/sdk/dirty.txt"
	git_ -C "$d" add -A
	git_ -C "$d" commit -q -m 'feat: before the tag (T-0)'
	git_ -C "$d" tag "v$old"
	# Tags of other series must not count as the last release.
	git_ -C "$d" tag server/v9.9.9
	git_ -C "$d" tag sdk/go/v9.9.9
	git_ -C "$d" commit -q --allow-empty -m 'feat(sdk): add a thing (T-1)'
	git_ -C "$d" commit -q --allow-empty -m 'fix(web): repair a thing (T-2)'
	git_ -C "$d" commit -q --allow-empty -m 'docs: reword a page (T-3)'
	git_ -C "$d" commit -q --allow-empty -m 'not a conventional subject'
	git_ -C "$d" checkout -q -b side
	git_ -C "$d" commit -q --allow-empty -m 'fix: on a side branch (T-4)'
	git_ -C "$d" checkout -q master
	git_ -C "$d" merge -q --no-ff side -m 'Merge branch side'
}

repo="$tmp/repo"
fixture "$repo"
mkdir -p "$tmp/orig"
for f in $version_files; do
	mkdir -p "$tmp/orig/$(dirname "$f")"
	cp "$repo/$f" "$tmp/orig/$f"
done

run() { (cd "$repo" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh "$@" 2>&1); }

# --- input that is refused changes nothing ------------------------------------
before=$(tree_sum "$repo")
for bad in "v$new" "${new%.*}" "" "0.0.1" "01.2.3" "$new-rc1" "$new " "$old.1"; do
	out=$(run "$bad")
	rc=$?
	if [ "$rc" -eq 2 ] && [ "$(tree_sum "$repo")" = "$before" ]; then
		echo "ok   refused with exit 2 and no change: '$bad'"
	else
		echo "FAIL '$bad': exit $rc, want 2 with no change"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
done
out=$(cd "$repo" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh 2>&1)
rc=$?
ok "no argument: exit 2" test "$rc" -eq 2

# --- a missing line anywhere refuses before the first write --------------------
cp -R "$repo" "$tmp/broken"
grep -v '"version"' "$repo/web/package.json" >"$tmp/broken/web/package.json"
before=$(tree_sum "$tmp/broken")
out=$(cd "$tmp/broken" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh "$new" 2>&1)
rc=$?
if [ "$rc" -ne 0 ] && [ "$(tree_sum "$tmp/broken")" = "$before" ] && [[ $out == *web/package.json* ]]; then
	echo "ok   a file without its version line: refused before any write, naming it"
else
	echo "FAIL a file without its version line: exit $rc, tree changed or file not named"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
fi
rm -rf "$tmp/broken"

# --- the equal version is allowed ----------------------------------------------
cp -R "$repo" "$tmp/same"
out=$(cd "$tmp/same" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh "$old" 2>&1)
rc=$?
ok "the current version is allowed (exit 0)" test "$rc" -eq 0
rm -rf "$tmp/same"

# --- the change -----------------------------------------------------------------
out=$(run "$new")
rc=$?
if [ "$rc" -ne 0 ]; then
	echo "FAIL set-version $new: exit $rc"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
fi
ok "VERSION" test "$(cat "$repo/VERSION")" = "$new"
ok "sdk/VERSION" test "$(cat "$repo/sdk/VERSION")" = "$new"
ok "web/package.json" test "$(jq -r .version "$repo/web/package.json")" = "$new"
for c in $version_charts; do
	ok "$c version" grep -qx "version: $new" "$repo/$c"
	ok "$c appVersion" grep -qx "appVersion: \"$new\"" "$repo/$c"
done
for f in $version_image_files; do
	refs=$(grep -oE "$version_image_re" "$repo/$f" | sed -E 's/^[^g]//' || true)
	# Only the references of the three images: every one is at the new
	# version, without a digest (the "keep" lines are other images or owners).
	bad=$(printf '%s\n' "$refs" | grep -vE ":$new\$" | grep -v '^$' || true)
	ok "$f: every image at $new, none with a digest" test -z "$bad" -a -n "$refs"
done
ok "a digest is dropped from the server image" test -z "$(grep -F "$digest" "$repo/deploy/charts/vulnfeed/values.yaml" | grep -F "$version_registry/vulnfeed:")"
for keep in "# keep: localhost/vulnfeed:0.1.3" \
	"# keep: ${version_registry}/vulnfeed-data:0.1.3-demo@${digest}" \
	"# keep: ghcr.io/other/vulnfeed:0.1.3" \
	"# keep: xghcr.io/d-bryan/vulnfeed:0.1.3" \
	"# keep: ${version_registry}/vulnfeed-datafoo:0.1.3"; do
	ok "unchanged byte for byte: ${keep#\# keep: }" grep -qxF "$keep" "$repo/deploy/compose/compose.published.yaml"
done
ok "the demo data image keeps its digest in the chart values" grep -qF "vulnfeed-data:" "$repo/deploy/charts/vulnfeed/values.yaml"
ok "the data image line is the one it was" same <(grep -F "$version_registry/vulnfeed-data:" "$tmp/orig/deploy/charts/vulnfeed/values.yaml") <(grep -F "$version_registry/vulnfeed-data:" "$repo/deploy/charts/vulnfeed/values.yaml")

# --- the changelog ----------------------------------------------------------------
cl="$repo/CHANGELOG.md"
new_line=$(grep -n "^## $new - $today\$" "$cl" | head -1 | cut -d: -f1)
old_line=$(grep -n "^## $old - " "$cl" | head -1 | cut -d: -f1)
ok "the new section is dated today and sits above the older ones" test -n "$new_line" -a -n "$old_line" -a "${new_line:-0}" -lt "${old_line:-0}"
section=$(sed -n "${new_line},$((old_line - 1))p" "$cl")
# shellcheck disable=SC2329 # run through ok
has() { printf '%s\n' "$section" | grep -qxF -- "$1"; }
# shellcheck disable=SC2329 # run through ok
hasnot() { ! printf '%s\n' "$section" | grep -qF -- "$1"; }
ok "Features lists the feat subject without its type" has "- sdk: add a thing (T-1)"
ok "Fixes lists the fix subject without its type" has "- web: repair a thing (T-2)"
ok "Other lists a docs subject" has "- docs: reword a page (T-3)"
ok "Other lists a subject that is not conventional" has "- not a conventional subject"
ok "the merge commit is left out" hasnot "Merge branch"
ok "a commit from the side branch is listed once" test "$(printf '%s\n' "$section" | grep -cF 'on a side branch')" -eq 1
ok "a commit before the newest v* tag is left out" hasnot "before the tag"
ok "the order is Features, Fixes, Other" test "$(printf '%s\n' "$section" | grep '^### ' | tr '\n' ' ')" = "### Features ### Fixes ### Other "
ok "the older section is unchanged" same <(sed -n "/^## $old - /,\$p" "$tmp/orig/CHANGELOG.md") <(sed -n "/^## $old - /,\$p" "$cl")
ok "the text above the sections is unchanged" same <(sed '/^## /,$d' "$tmp/orig/CHANGELOG.md") <(sed '/^## /,$d' "$cl")

# --- version-check agrees, and a second run is a no-op that keeps edits -----------
ok "version-check passes after it" bash -c "cd '$repo' && scripts/version-check.sh >/dev/null"
sed "s/^### Fixes\$/### Fixes\\
\\
- an edit of the owner/" "$cl" >"$tmp/cl.edited"
cp "$tmp/cl.edited" "$cl"
before=$(tree_sum "$repo")
out=$(run "$new")
rc=$?
ok "a second run exits 0" test "$rc" -eq 0
ok "a second run changes nothing" test "$(tree_sum "$repo")" = "$before"
ok "the owner's edit is still there" grep -qxF -- "- an edit of the owner" "$cl"

# --- an edited heading is still the section ------------------------------------
for variant in suffix space date; do
	rm -rf "$tmp/edited"
	cp -R "$repo" "$tmp/edited"
	case $variant in
	suffix) expr='s/$/ (draft)/' ;;
	space) expr='s/$/ /' ;;
	date) expr='s/ - [0-9-]+/ - 2000-01-01/' ;;
	esac
	sed -E "/^## $new - /{$expr;}" "$repo/CHANGELOG.md" >"$tmp/edited/CHANGELOG.md"
	before=$(tree_sum "$tmp/edited")
	out=$(cd "$tmp/edited" && SET_VERSION_SKIP_GENERATE=1 scripts/set-version.sh "$new" 2>&1)
	rc=$?
	ok "a heading edited ($variant): a second run exits 0" test "$rc" -eq 0
	ok "a heading edited ($variant): a second run changes nothing" test "$(tree_sum "$tmp/edited")" = "$before"
	ok "a heading edited ($variant): still one section" test "$(grep -c "^## $new - " "$tmp/edited/CHANGELOG.md")" -eq 1
done
rm -rf "$tmp/edited"

# --- the generators ----------------------------------------------------------------
mkdir -p "$tmp/bin"
printf '#!/bin/sh\necho "$*" >>"%s/make.log"\n' "$tmp" >"$tmp/bin/make"
chmod +x "$tmp/bin/make"
cp -R "$repo" "$tmp/gen"
out=$(cd "$tmp/gen" && PATH="$tmp/bin:$PATH" scripts/set-version.sh "$new" 2>&1)
rc=$?
log=$(cat "$tmp/make.log" 2>/dev/null)
nl='
'
ok "the SDK and chart generators run, in this order, after the edits" test "$rc" -eq 0 -a "$log" = "-C sdk spec-intake generate docs compat${nl}-C deploy docs"
rm -f "$tmp/make.log" "$tmp/bin/make"
# A generator that fails, in a tree with uncommitted edits of the owner: in a
# file set-version writes (web/package.json) and in one only a generator
# touches (sdk/dirty.txt). The printed commands put back exactly what the run
# changed and lose none of those edits.
printf '#!/bin/sh\necho gen >>sdk/generated.txt\necho gen >>sdk/dirty.txt\necho new >sdk/new.txt\nexit 1\n' >"$tmp/bin/make"
chmod +x "$tmp/bin/make"
rm -rf "$tmp/gen" "$tmp/gen-before" "$tmp/tmpdir"
mkdir -p "$tmp/tmpdir"
fixture "$tmp/gen"
sed -i.bak 's/Apache-2.0/MIT-edited/' "$tmp/gen/web/package.json"
rm "$tmp/gen/web/package.json.bak"
echo edit >>"$tmp/gen/sdk/dirty.txt"
cp -R "$tmp/gen" "$tmp/gen-before"
out=$(cd "$tmp/gen" && TMPDIR="$tmp/tmpdir" PATH="$tmp/bin:$PATH" scripts/set-version.sh "$new" 2>&1)
rc=$?
ok "a failing generator: non-zero exit" test "$rc" -ne 0
ok "  the output says the commands discard uncommitted changes in the files they name" grep -qi 'discards every uncommitted change' <<<"$out"
ok "  it says sdk/dirty.txt already had uncommitted changes and is not touched" grep -q 'sdk/dirty.txt' <<<"$out"
ok "  no command names a whole directory" test -z "$(grep -E '^  (git|rm|cp) ' <<<"$out" | grep -E ' (sdk|deploy|deploy/charts)/?( |$)')"
ok "  no command names sdk/dirty.txt" test -z "$(grep -E '^  (git|rm|cp) ' <<<"$out" | grep -F 'sdk/dirty.txt')"
while IFS= read -r cmd; do
	(cd "$tmp/gen" && bash -c "$cmd") >/dev/null 2>&1
done < <(grep -E '^  (git|rm|cp) ' <<<"$out")
ok "  after the printed commands only the generator's change to the dirty file is left" same --exclude=.git --exclude=dirty.txt "$tmp/gen-before" "$tmp/gen"
ok "  the owner's edit in the file the script wrote is back" grep -q MIT-edited "$tmp/gen/web/package.json"
ok "  the owner's edit in the other file is not lost" grep -qx edit "$tmp/gen/sdk/dirty.txt"

exit $fail
