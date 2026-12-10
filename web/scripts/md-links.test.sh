#!/usr/bin/env bash
# Tests for scripts/md-links.sh, run by `make links` before the check itself.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
check="$root/scripts/md-links.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# expect <pass|fail> <name> <markdown>
expect() {
	local want=$1 name=$2 got
	printf '%s\n' "$3" >"$tmp/$name.md"
	if "$check" "$tmp/$name.md" >/dev/null 2>&1; then got=pass; else got=fail; fi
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
expect pass inline-code 'A `](../` link 404s, and so does `[x](../vulnfeed)`.'
# shellcheck disable=SC2016 # the backticks are markdown, not a command substitution
expect fail link-after-inline-code 'Run `make links`, see [vulnfeed](../vulnfeed).'
expect pass fenced-block $'```md\n[sibling](../vulnfeed)\n```'
expect pass tilde-fence $'~~~\n[sibling](../vulnfeed)\n~~~'
expect fail inline-parent-link 'A demo for [vulnfeed](../vulnfeed).'
expect fail dot-slash-parent-link '[sdk](./../vulnfeed-sdk)'
expect fail reference-definition '[vulnfeed]: ../vulnfeed'
expect fail image '![shot](../vulnfeed/docs/shot.png)'
expect fail after-a-fence $'```\ncode\n```\n[sibling](../vulnfeed)'

# No arguments is a usage error, not a pass.
if "$check" >/dev/null 2>&1; then
	echo "FAIL no-args: want an error"
	fail=1
else
	echo "ok   no-args"
fi

# A missing file is an error, not a pass.
if "$check" "$tmp/does-not-exist.md" >/dev/null 2>&1; then
	echo "FAIL missing-file: want an error"
	fail=1
else
	echo "ok   missing-file"
fi

exit "$fail"
