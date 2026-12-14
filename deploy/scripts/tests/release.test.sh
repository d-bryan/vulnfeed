#!/usr/bin/env bash
# Tests for scripts/release.sh in a throwaway repo, with stub gh and helm on
# PATH (nothing is ever released or pushed). Both stubs append to one calls
# file, so the order of the push and the upload is checked too.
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
echo "gh $*" >>"$CALLS"
EOF
# helm registry login records what it read on stdin, to check the token
# arrives there and never as an argument.
cat >"$stubs/helm" <<'EOF'
#!/usr/bin/env bash
echo "helm $*" >>"$CALLS"
case "$1 $2" in
"registry login") echo "stdin: $(cat)" >>"$CALLS" ;;
esac
EOF
chmod +x "$stubs/gh" "$stubs/helm"
record="$tmp/gh-args"
calls="$tmp/calls"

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
	: >"$calls"
	(cd "$repo" && env -u ACT -u RELEASE_DRY_RUN -u RELEASE_BRANCH -u GITHUB_ACTIONS -u CHART_OCI -u GH_TOKEN -u GITHUB_ACTOR \
		PATH="$stubs:$PATH" GH_RECORD="$record" CALLS="$calls" "$@" bash "$script") >"$tmp/out" 2>&1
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
# shellcheck disable=SC2329
creates_release() { grep -q '^gh release c' "$calls"; }
# shellcheck disable=SC2329
pushed() { grep -q '^helm ' "$calls"; }
# shellcheck disable=SC2329
call() { grep -qxF -- "$1" "$calls"; }
# shellcheck disable=SC2329
call_line() { grep -nxF -- "$1" "$calls" | cut -d: -f1; }
# shellcheck disable=SC2329
before() { [ "$(call_line "$1")" -lt "$(call_line "$2")" ]; }
# shellcheck disable=SC2329
no_token_in_args() { ! grep -q '^helm .*s3cret' "$calls"; }

run master
check "no TAG: usage error (2)" [ "$rc" -eq 2 ]

run master TAG=0.1.0
check "a tag without the v: refused" [ "$rc" -eq 1 ]
check "  … nothing released" not released
run master TAG=v0.1.0
check "a plain vX.Y.Z tag (the retired format): refused" [ "$rc" -eq 1 ]
check "  … naming the format" says "isn't charts/vX.Y.Z"
run master TAG=server/v0.1.0
check "another component's tag: refused" [ "$rc" -eq 1 ]
run master TAG=charts/v0.1
check "an incomplete version: refused" [ "$rc" -eq 1 ]
check "  … nothing released" not released

run master TAG=charts/v0.1.0 RELEASE_VERSION=0.2.0
check "RELEASE_VERSION that isn't the tag's version: refused" [ "$rc" -eq 1 ]
check "  … saying so" says "RELEASE_VERSION 0.2.0 isn't the tag's version 0.1.0"
run master TAG=charts/v0.2.0
check "a tag that isn't every chart's version: refused" [ "$rc" -eq 1 ]
check "  … naming the chart and both versions" says "charts/a/Chart.yaml has version 0.1.0, not 0.2.0"

run feature TAG=charts/v0.1.0
check "a tagged commit that isn't on master: refused" [ "$rc" -eq 1 ]
check "  … saying so" says "not on master"

rm "$repo/dist/b-0.1.0.tgz"
run master TAG=charts/v0.1.0
check "a missing package: refused, naming it" [ "$rc" -eq 1 ] && check "  … dist/b-0.1.0.tgz" says "dist/b-0.1.0.tgz"
: >"$repo/dist/b-0.1.0.tgz"

run master TAG=charts/v0.1.0
check "all good, but not on GitHub Actions: a dry run only (exit 0)" [ "$rc" -eq 0 ]
check "  … gh never runs (a local make release can't publish)" not released
check "  … nor helm (nothing is pushed)" not pushed
check "  … and says why" says "not on GitHub Actions"
check "  … printing each chart's OCI push" says "helm push dist/a-0.1.0.tgz oci://ghcr.io/d-bryan/charts"
check "  … (both charts)" says "helm push dist/b-0.1.0.tgz oci://ghcr.io/d-bryan/charts"

run master TAG=charts/v0.1.0 GITHUB_ACTIONS=true GH_TOKEN=s3cret GITHUB_ACTOR=octo
check "all good on GitHub Actions: releases (exit 0)" [ "$rc" -eq 0 ]
check "  … gh release upload to the existing Release, both packages, --clobber" \
	grep -qxF "release upload charts/v0.1.0 dist/a-0.1.0.tgz dist/b-0.1.0.tgz --clobber" "$record"
check "  … never creating a Release (release-please made it)" not creates_release
check "  … logs in to ghcr.io as the actor" call "helm registry login ghcr.io --username octo --password-stdin"
check "  … with the token on stdin" call "stdin: s3cret"
check "  … never as an argument" no_token_in_args
check "  … pushes both charts to oci://ghcr.io/d-bryan/charts" call "helm push dist/a-0.1.0.tgz oci://ghcr.io/d-bryan/charts"
check "  … (b too)" call "helm push dist/b-0.1.0.tgz oci://ghcr.io/d-bryan/charts"
# The push goes first: if it fails, the Release has no assets for charts that
# aren't in the registry.
check "  … before the assets are attached" before "helm push dist/b-0.1.0.tgz oci://ghcr.io/d-bryan/charts" \
	"gh release upload charts/v0.1.0 dist/a-0.1.0.tgz dist/b-0.1.0.tgz --clobber"

run master TAG=charts/v0.1.0 GITHUB_ACTIONS=true GH_TOKEN=s3cret GITHUB_ACTOR=octo CHART_OCI=oci://registry.example/team/charts
check "CHART_OCI picks another registry: exit 0" [ "$rc" -eq 0 ]
check "  … logs in to its host" call "helm registry login registry.example --username octo --password-stdin"
check "  … and pushes there" call "helm push dist/a-0.1.0.tgz oci://registry.example/team/charts"

run master TAG=charts/v0.1.0 GITHUB_ACTIONS=true GITHUB_ACTOR=octo
check "on GitHub Actions without GH_TOKEN: refused" [ "$rc" -eq 1 ]
check "  … saying so" says "GH_TOKEN"
check "  … before anything is pushed or released" not pushed

run master TAG=charts/v0.1.0 ACT=true GITHUB_ACTIONS=true
check "under act: a dry run (exit 0)" [ "$rc" -eq 0 ]
check "  … gh never runs" not released
check "  … prints what it would run" says "dry run (under act): gh release upload charts/v0.1.0 dist/a-0.1.0.tgz dist/b-0.1.0.tgz --clobber"
check "  … helm never runs" not pushed

run feature TAG=charts/v0.1.0 RELEASE_BRANCH=feature RELEASE_DRY_RUN=1
check "RELEASE_BRANCH checks another branch (local act runs)" [ "$rc" -eq 0 ]

exit $fail
