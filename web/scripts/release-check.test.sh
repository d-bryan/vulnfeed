#!/usr/bin/env bash
# Tests for scripts/release-check.sh, run by `make scripts-test`. Each case
# builds a scratch repository with a master branch, a side branch and tags.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
check="$root/scripts/release-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

repo=$tmp/repo
git init -q -b master "$repo"
g() { git -C "$repo" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false -c tag.gpgsign=false "$@"; }
# commit <version>: a commit whose web/package.json has that version (the
# script reads web/package.json from the repository root, as in the monorepo).
commit() {
	mkdir -p "$repo/web"
	printf '{\n  "name": "vulnfeed-client",\n  "version": "%s"\n}\n' "$1" >"$repo/web/package.json"
	g add web/package.json
	g commit -q -m "version $1"
}

commit 0.0.0
commit 0.1.0
g tag -a web/v0.1.0 -m web/v0.1.0
g tag -a v0.1.0 -m legacy-unprefixed
g tag -a server/v0.1.0 -m other-component
g tag web/v0.1.1 # lightweight, on a commit that says 0.1.0
commit 0.2.0
g tag -a web/v0.2 -m bad-format
g tag -a web/0.2.0 -m no-v
g checkout -q -b side
commit 0.3.0
g tag -a web/v0.3.0 -m off-master
g checkout -q master

# expect <pass|fail> <name> <tag>: run against the local master branch.
expect() {
	local want=$1 name=$2 got
	if (cd "$repo" && "$check" "$3" master >"$tmp/out" 2>&1); then got=pass; else got=fail; fi
	if [[ $got == "$want" ]]; then
		echo "ok   $name"
	else
		echo "FAIL $name: want $want, got $got: $(cat "$tmp/out")"
		fail=1
	fi
}

expect pass on-master-matching web/v0.1.0
expect fail version-mismatch web/v0.1.1
expect fail off-master web/v0.3.0
expect fail not-semver web/v0.2
expect fail no-v-prefix web/0.2.0
expect fail prerelease web/v0.2.0-rc1
expect fail missing-tag web/v9.9.9
expect fail unprefixed-legacy-tag v0.1.0
expect fail other-component-tag server/v0.1.0

# Without a ref argument it checks origin/master, which a clone has.
git clone -q "$repo" "$tmp/clone"
if (cd "$tmp/clone" && "$check" web/v0.1.0 >/dev/null 2>&1); then echo "ok   default-origin-master"; else
	echo "FAIL default-origin-master"
	fail=1
fi
if (cd "$tmp/clone" && "$check" >/dev/null 2>&1); then
	echo "FAIL no-args: passed"
	fail=1
else echo "ok   no-args"; fi

exit "$fail"
