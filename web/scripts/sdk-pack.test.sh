#!/usr/bin/env bash
# Tests for scripts/sdk-pack.sh (pnpm sdk:pack), run by `make scripts-test`.
# Each case packs a stand-in SDK package into a scratch project that already
# vendors an older tarball, so no network and no ../vulnfeed-sdk are needed.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
pack="$root/scripts/sdk-pack.sh"
pm=$(sed -n 's/^  "packageManager": "\(.*\)",*$/\1/p' "$root/package.json")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
name=@d-bryan/vulnfeed-sdk-fetch
prefix=d-bryan-vulnfeed-sdk-fetch-

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}

# sdk <dir> <version>: a minimal package with the SDK's name, no dependencies.
# packageManager keeps corepack (CI) on this repo's pnpm in the scratch dirs.
sdk() {
	mkdir -p "$1"
	printf '{\n  "name": "%s",\n  "version": "%s",\n  "main": "index.js",\n  "packageManager": "%s"\n}\n' \
		"$name" "$2" "$pm" >"$1/package.json"
	printf 'exports.SDK_VERSION = "%s";\n' "$2" >"$1/index.js"
}

# app <dir>: a project that depends on the vendored 0.0.1 tarball, installed.
app() {
	sdk "$1.sdk-old" 0.0.1
	mkdir -p "$1/vendor"
	(cd "$1.sdk-old" && pnpm pack --pack-destination "$1/vendor" >/dev/null)
	printf '{\n  "name": "app",\n  "private": true,\n  "dependencies": {\n    "%s": "file:vendor/%s0.0.1.tgz"\n  },\n  "packageManager": "%s"\n}\n' \
		"$name" "$prefix" "$pm" >"$1/package.json"
	(cd "$1" && pnpm install --silent >/dev/null)
}

# check <name> <command...>: ok when the command succeeds.
check() {
	local label=$1
	shift
	if "$@"; then ok "$label"; else bad "$label"; fi
}
# The helpers below are called through check, which shellcheck can't follow.
# shellcheck disable=SC2329
only() { [[ $(cd "$1" && ls) == "$2" ]]; }
# shellcheck disable=SC2329
lock_has_only() { grep -q "$2" "$1" && ! grep -q "$3" "$1"; }
# shellcheck disable=SC2329
installed() { [[ $(cd "$1" && node -p "require('$name').SDK_VERSION") == "$2" ]]; }
# shellcheck disable=SC2329
frozen() { (cd "$1" && pnpm install --frozen-lockfile --silent >/dev/null 2>&1); }

# A new SDK version replaces the tarball and rewrites package.json and the lockfile.
app "$tmp/bump"
sdk "$tmp/bump.sdk" 0.2.0
if (cd "$tmp/bump" && "$pack" "$tmp/bump.sdk" >/dev/null 2>&1); then
	check "bump: one tarball, the new one" only "$tmp/bump/vendor" "${prefix}0.2.0.tgz"
	check "bump: package.json names the new tarball" \
		grep -q "\"$name\": \"file:vendor/${prefix}0.2.0.tgz\"" "$tmp/bump/package.json"
	check "bump: lockfile names only the new tarball" \
		lock_has_only "$tmp/bump/pnpm-lock.yaml" "${prefix}0.2.0.tgz" "${prefix}0.0.1.tgz"
	check "bump: node_modules has the new build" installed "$tmp/bump" 0.2.0
	check "bump: frozen install passes" frozen "$tmp/bump"
else
	bad "bump: sdk-pack.sh failed"
fi

# Same version again: still exactly one tarball.
if (cd "$tmp/bump" && "$pack" "$tmp/bump.sdk" >/dev/null 2>&1); then
	check "repack: one tarball" only "$tmp/bump/vendor" "${prefix}0.2.0.tgz"
else
	bad "repack: sdk-pack.sh failed"
fi

# No SDK checkout: fail, and leave the vendored tarball and package.json alone.
app "$tmp/missing"
cp "$tmp/missing/package.json" "$tmp/missing.before"
if (cd "$tmp/missing" && "$pack" "$tmp/no-such-sdk" >/dev/null 2>&1); then
	bad "missing: sdk-pack.sh passed without an SDK"
else
	ok "missing: fails"
fi
check "missing: vendor/ untouched" only "$tmp/missing/vendor" "${prefix}0.0.1.tgz"
check "missing: package.json untouched" cmp -s "$tmp/missing.before" "$tmp/missing/package.json"

exit "$fail"
