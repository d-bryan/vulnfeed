#!/usr/bin/env bash
# Tests for scripts/release.sh in a throwaway repo, with a stub gh on PATH
# (nothing is ever released).
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../release.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

stubs="$tmp/stubs"
mkdir -p "$stubs"
cat >"$stubs/gh" <<'EOF'
#!/usr/bin/env bash
echo "$*" >"$GH_RECORD"
EOF
chmod +x "$stubs/gh"
record="$tmp/gh-args"

repo="$tmp/repo"
git init -q -b master "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
mkdir -p "$repo/charts/a" "$repo/charts/b" "$repo/dist"
printf 'apiVersion: v2\nname: a\nversion: 0.1.0\n' >"$repo/charts/a/Chart.yaml"
printf 'apiVersion: v2\nname: b\nversion: 0.1.0\n' >"$repo/charts/b/Chart.yaml"
printf 'dist/\n' >"$repo/.gitignore"
git -C "$repo" add -A
git -C "$repo" commit -qm base
git -C "$repo" switch -q -c feature
git -C "$repo" commit -qm feature --allow-empty
git -C "$repo" switch -q master
: >"$repo/dist/a-0.1.0.tgz"
: >"$repo/dist/b-0.1.0.tgz"

# run <branch> [VAR=value...]: release.sh on branch; output $tmp/out, exit $rc.
run() {
	local br=$1
	shift
	git -C "$repo" switch -q "$br"
	rm -f "$record"
	(cd "$repo" && env -u ACT -u RELEASE_DRY_RUN -u RELEASE_BRANCH -u GITHUB_ACTIONS PATH="$stubs:$PATH" GH_RECORD="$record" "$@" bash "$script") >"$tmp/out" 2>&1
	rc=$?
}
check() { # check <description> <condition...>
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc (exit $rc)"
		sed 's/^/     /' "$tmp/out"
		fail=1
	fi
}
# shellcheck disable=SC2329 # called through check
says() { grep -qF -- "$1" "$tmp/out"; }
# shellcheck disable=SC2329
released() { [ -f "$record" ]; }
# shellcheck disable=SC2329
not() { ! "$@"; }

run master
check "no TAG: usage error (2)" [ "$rc" -eq 2 ]

run master TAG=0.1.0
check "a tag without the v: refused" [ "$rc" -eq 1 ]
check "  … nothing released" not released

run master TAG=v0.2.0
check "a tag that isn't every chart's version: refused" [ "$rc" -eq 1 ]
check "  … naming the chart and both versions" says "charts/a/Chart.yaml has version 0.1.0, not 0.2.0"

run feature TAG=v0.1.0
check "a tagged commit that isn't on master: refused" [ "$rc" -eq 1 ]
check "  … saying so" says "not on master"

rm "$repo/dist/b-0.1.0.tgz"
run master TAG=v0.1.0
check "a missing package: refused, naming it" [ "$rc" -eq 1 ] && check "  … dist/b-0.1.0.tgz" says "dist/b-0.1.0.tgz"
: >"$repo/dist/b-0.1.0.tgz"

run master TAG=v0.1.0
check "all good, but not on GitHub Actions: a dry run only (exit 0)" [ "$rc" -eq 0 ]
check "  … gh never runs (a local make release can't publish)" not released
check "  … and says why" says "not on GitHub Actions"

run master TAG=v0.1.0 GITHUB_ACTIONS=true
check "all good on GitHub Actions: releases (exit 0)" [ "$rc" -eq 0 ]
check "  … gh release create with the tag, notes and both packages" \
	grep -qxF "release create v0.1.0 --verify-tag --title v0.1.0 --generate-notes dist/a-0.1.0.tgz dist/b-0.1.0.tgz" "$record"

run master TAG=v0.1.0 ACT=true GITHUB_ACTIONS=true
check "under act: a dry run (exit 0)" [ "$rc" -eq 0 ]
check "  … gh never runs" not released
check "  … prints what it would run" says "dry run (under act): gh release create v0.1.0"

run feature TAG=v0.1.0 RELEASE_BRANCH=feature RELEASE_DRY_RUN=1
check "RELEASE_BRANCH checks another branch (local act runs)" [ "$rc" -eq 0 ]

exit $fail
