#!/usr/bin/env bash
# Tests for scripts/md-links.sh, run by `make links` before the check itself.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
check="$root/scripts/md-links.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# A throwaway repository root, so the cases do not depend on the real tree:
#   $tmp/repo/server/README.md   a sibling component's file
#   $tmp/repo/deploy/            a sibling component's directory
#   $tmp/repo/web/               where the files under test live
#   $tmp/outside.md              exists, but sits above the root
mkdir -p "$tmp/repo/server" "$tmp/repo/deploy" "$tmp/repo/web"
: >"$tmp/repo/server/README.md"
: >"$tmp/repo/README.md"
: >"$tmp/outside.md"
export MD_LINKS_ROOT="$tmp/repo"

# expect <pass|fail> <name> <markdown>
expect() {
	local want=$1 name=$2 got
	printf '%s\n' "$3" >"$tmp/repo/web/$name.md"
	if "$check" "$tmp/repo/web/$name.md" >/dev/null 2>&1; then got=pass; else got=fail; fi
	if [[ $got == "$want" ]]; then
		echo "ok   $name"
	else
		echo "FAIL $name: want $want, got $got"
		fail=1
	fi
}

expect pass clean 'See [CONTRIBUTING.md](CONTRIBUTING.md) and <https://github.com/d-bryan/vulnfeed>.'
expect pass absolute-url '[deploy README](https://github.com/d-bryan/vulnfeed/blob/master/deploy/README.md#export-to-a-host-directory)'
# shellcheck disable=SC2016 # the backticks are markdown, not a command substitution
expect pass local-path-in-prose 'Run `make -C ../vulnfeed export` to fill ../vulnfeed/data.'
# shellcheck disable=SC2016 # the backticks are markdown, not a command substitution
expect pass inline-code 'A `](../` link 404s, and so does `[x](../missing)`.'
# shellcheck disable=SC2016 # the backticks are markdown, not a command substitution
expect fail link-after-inline-code 'Run `make links`, see [x](../missing).'
expect pass fenced-block $'```md\n[x](../missing)\n```'
expect pass tilde-fence $'~~~\n[x](../missing)\n~~~'
expect fail after-a-fence $'```\ncode\n```\n[x](../missing)'

# A ../ link stays valid while it resolves inside the root and exists.
expect pass sibling-file '[x](../server/README.md)'
expect pass sibling-file-fragment '[x](../server/README.md#install)'
expect pass sibling-file-query '[x](../server/README.md?plain=1)'
expect pass sibling-file-title '[x](../server/README.md "the server")'
expect pass sibling-directory '[deploy](../deploy)'
expect pass root-file '[x](../README.md)'
expect pass dot-slash-parent-link '[x](./../server/README.md)'
expect pass angle-brackets '[x](<../server/README.md>)'
expect pass reference-definition '[x]: ../server/README.md'
expect pass image '![x](../server/README.md)'
expect pass two-links-one-line '[a](../server/README.md) and [b](../deploy)'
expect pass up-and-down-inside-root '[x](../web/../server/README.md)'

# It fails when it climbs out of the root or points at nothing.
expect fail outside-root '[x](../../outside.md)'
expect fail outside-root-fragment '[x](../../outside.md#top)'
expect fail outside-root-reference '[x]: ../../outside.md'
expect fail outside-root-image '![x](../../outside.md)'
expect fail outside-after-inside '[a](../server/README.md) and [b](../../outside.md)'
expect fail climbs-past-root '[x](../server/../../outside.md)'
expect fail missing-file '[x](../server/NOPE.md)'
expect fail missing-directory '[x](../nowhere)'
expect fail missing-reference '[x]: ../nowhere'

# No arguments is a usage error, not a pass.
if "$check" >/dev/null 2>&1; then
	echo "FAIL no-args: want an error"
	fail=1
else
	echo "ok   no-args"
fi

# A missing file is an error, not a pass.
if "$check" "$tmp/does-not-exist.md" >/dev/null 2>&1; then
	echo "FAIL no-such-file: want an error"
	fail=1
else
	echo "ok   no-such-file"
fi

exit "$fail"
