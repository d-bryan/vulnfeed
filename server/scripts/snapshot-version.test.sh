#!/usr/bin/env bash
# Checks latest-version.sh and snapshot-version.sh against a scratch repository
# with the repository's tags: the one version series `vX.Y.Z` (ADR-M009), the
# `sdk/go/vX.Y.Z` tag made with it, and the per-component tags of releases
# before 0.4.0 (server/v0.1.4, sdk/v0.1.4, web/v*, charts/v*), which must never
# set a version. Run it as make version-test.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fails=0
# expect <description> <command...>: the command must succeed.
expect() {
	local what=$1
	shift
	if "$@"; then echo "ok   $what"; else
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	fi
}
# refuse <description> <command...>: the command must fail.
refuse() {
	local what=$1
	shift
	if "$@"; then
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	else echo "ok   $what"; fi
}
is() { [ "$1" = "$2" ]; }
has() { grep -qF -- "$2" "$1"; }

# --- latest-version.sh: the tags of every component, one answer -------------

repo=$tmp/repo
mkdir "$repo"
g() { git -C "$repo" -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false -c tag.gpgsign=false "$@"; }
g init -q
latest() { (cd "$repo" && "$root/scripts/latest-version.sh" "$@" 2>"$tmp/latest.err"); }

g commit -q --allow-empty -m one
refuse "no tag: latest-version fails" latest
expect "and says no release tag" has "$tmp/latest.err" "no release tag"

g tag v0.1.3
expect "the server's v0.1.3, a plain tag from before 0.4.0, gives 0.1.3" is "$(latest)" "0.1.3"
g commit -q --allow-empty -m two
g tag server/v0.1.4
expect "a per-component tag does not count: server/v0.1.4 still gives 0.1.3" is "$(latest)" "0.1.3"
refuse "--exact at that commit finds no release tag" latest --exact
g commit -q --allow-empty -m three
g tag sdk/v0.1.9
g tag web/v0.3.0
g tag charts/v0.3.0
expect "newer sdk, web and charts tags do not count" is "$(latest)" "0.1.3"
g commit -q --allow-empty -m four
g tag v0.4.0
g tag sdk/go/v0.4.0
expect "v0.4.0 gives 0.4.0, and sdk/go/v0.4.0 beside it changes nothing" is "$(latest)" "0.4.0"
expect "--exact at that commit gives 0.4.0" is "$(latest --exact)" "0.4.0"
g commit -q --allow-empty -m five
g tag sdk/go/v0.9.0
expect "a Go module tag alone is never the version" is "$(latest)" "0.4.0"
refuse "--exact on a commit with only other tags fails" latest --exact
refuse "an unknown option fails" latest --nope
g tag -d v0.4.0 sdk/go/v0.4.0 sdk/go/v0.9.0 >/dev/null
expect "without v0.4.0 the server's v0.1.3 is found again" is "$(latest)" "0.1.3"

# --- snapshot-version.sh: the version of a non-release build ---------------

rev12=$(g rev-parse HEAD | cut -c1-12)
snapver() { (cd "$repo" && "$root/scripts/snapshot-version.sh" "$@" 2>"$tmp/snap.err"); }
expect "snapshot after v0.1.3 is 0.1.4-snapshot+<12-char revision>" is "$(snapver)" "0.1.4-snapshot+$rev12"
expect "the revision is 12 characters" is "$(snapver | sed 's/.*+//' | tr -d '\n' | wc -c | tr -d ' ')" 12
g tag v0.1.8
expect "a newer release is the base: v0.1.8 gives 0.1.9" is "$(snapver)" "0.1.9-snapshot+$rev12"
g tag -d v0.1.8 >/dev/null
g tag server/v0.1.9
expect "a server/ tag is not: server/v0.1.9 leaves 0.1.4" is "$(snapver)" "0.1.4-snapshot+$rev12"
g tag -d server/v0.1.9 >/dev/null
g tag v0.3.0-rc.1
refuse "a pre-release latest tag is refused" snapver
expect "and the message says to pass --base" has "$tmp/snap.err" "pre-release"
expect "--base still works then" is "$(snapver --base 0.2.9)" "0.2.10-snapshot+$rev12"
g tag -d v0.3.0-rc.1 >/dev/null
expect "a patch with a leading zero is decimal: --base 0.1.08 gives 0.1.9" is "$(snapver --base 0.1.08)" "0.1.9-snapshot+$rev12"
expect "--base 0.2.9 gives 0.2.10-snapshot" is "$(snapver --base 0.2.9)" "0.2.10-snapshot+$rev12"
expect "--base takes a v prefix" is "$(snapver --base v1.0.0)" "1.0.1-snapshot+$rev12"
refuse "--base does not take a server/ prefix any more" snapver --base server/v1.0.0
refuse "--base that is not X.Y.Z fails" snapver --base 1.0
refuse "--base without a value fails" snapver --base
refuse "an unknown option fails" snapver --nope
echo changed >"$repo/tracked.txt"
g add tracked.txt
g commit -q -m tracked
rev12=$(g rev-parse HEAD | cut -c1-12)
expect "a clean tree has no .dirty" is "$(snapver)" "0.1.4-snapshot+$rev12"
echo changed again >>"$repo/tracked.txt"
expect "a modified tracked file adds .dirty to the build metadata" is "$(snapver)" "0.1.4-snapshot+$rev12.dirty"
g checkout -q -- tracked.txt
echo new >"$repo/untracked.txt"
expect "so does an untracked file, as Go's vcs.modified counts it" is "$(snapver)" "0.1.4-snapshot+$rev12.dirty"
rm "$repo/untracked.txt"
expect "clean again" is "$(snapver)" "0.1.4-snapshot+$rev12"
# No release tag (a shallow clone) and no repository: still a valid SemVer.
mkdir "$tmp/notags" "$tmp/nogit"
git -C "$tmp/notags" init -q
git -C "$tmp/notags" -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false commit -q --allow-empty -m one
nrev=$(git -C "$tmp/notags" rev-parse HEAD | cut -c1-12)
expect "no release tag: 0.0.0-snapshot+<revision>, the fallback of a plain go build" \
	is "$(cd "$tmp/notags" && "$root/scripts/snapshot-version.sh" 2>/dev/null)" "0.0.0-snapshot+$nrev"
expect "no git repository: 0.0.0-snapshot" \
	is "$(cd "$tmp/nogit" && GIT_CEILING_DIRECTORIES="$tmp" "$root/scripts/snapshot-version.sh" 2>/dev/null)" "0.0.0-snapshot"

[ "$fails" -eq 0 ] || {
	echo "$fails failed" >&2
	exit 1
}
