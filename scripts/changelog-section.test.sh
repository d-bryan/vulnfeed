#!/usr/bin/env bash
# Tests for scripts/changelog-section.sh: the body under one version's
# heading, from a fixture CHANGELOG_FILE. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/changelog-section.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

cat >"$tmp/changelog.md" <<'EOF'
# Changelog

Older history is in the component changelogs.

## 0.4.1 - 2027-01-10

First section line.

- newest item

## 0.4.01 - 2027-01-05

Not 0.4.0.

## 0.4.0 - 2026-12-15

### Added

- middle item

Closing line of the middle section.

## 0.3.0 - 2026-11-01

- last item, no heading after it
EOF

cat >"$tmp/empty.md" <<'EOF'
# Changelog

## 0.5.0 - 2027-02-01

## 0.4.0 - 2026-12-15

- has a body
EOF

# Headings the owner edited: text after the date, a trailing space, another
# date. All of them are sections; a heading without a date is not one.
{
	printf '# Changelog\n\n'
	printf '## 0.5.0 - 2027-02-01 (draft)\n\n- a\n\n'
	printf '## 0.5.0 - 2026-01-01 \n\n- b\n\n'
	printf '## 0.5.01 - 2027-01-01\n\n- c\n\n'
	printf '## 0.5.0 - not a date\n\n- d\n'
} >"$tmp/edited.md"

# check_case <description> <expected rc> <expected stdout> <changelog file> <args...>
check_case() {
	local desc=$1 want_rc=$2 want_out=$3 file=$4 out rc
	shift 4
	out=$(CHANGELOG_FILE="$file" bash "$script" "$@" 2>"$tmp/err")
	rc=$?
	if [ "$rc" -ne "$want_rc" ]; then
		echo "FAIL $desc: exit $rc, want $want_rc"
	elif [ "$out" != "$want_out" ]; then
		echo "FAIL $desc: output differs"
		printf 'want:\n%s\ngot:\n%s\n' "$want_out" "$out" | sed 's/^/     /'
	else
		echo "ok   $desc"
		return
	fi
	sed 's/^/     stderr: /' "$tmp/err"
	fail=1
}

nl='
'
check_case "the first section" 0 "First section line.${nl}${nl}- newest item" "$tmp/changelog.md" 0.4.1
check_case "a middle section, with its own headings" 0 "### Added${nl}${nl}- middle item${nl}${nl}Closing line of the middle section." "$tmp/changelog.md" 0.4.0
check_case "the last section, up to the end of the file" 0 "- last item, no heading after it" "$tmp/changelog.md" 0.3.0
check_case "0.4.0 does not match 0.4.01" 0 "Not 0.4.0." "$tmp/changelog.md" 0.4.01
check_case "a missing section fails" 1 "" "$tmp/changelog.md" 0.9.9
check_case "an empty section fails" 1 "" "$tmp/empty.md" 0.5.0
check_case "a section with a body after an empty one" 0 "- has a body" "$tmp/empty.md" 0.4.0
check_case "a missing file fails" 1 "" "$tmp/none.md" 0.4.0
check_case "no argument is a usage error" 2 "" "$tmp/changelog.md"
check_case "a malformed version is a usage error" 2 "" "$tmp/changelog.md" v0.4.0

# --count: how many headings the same rule matches, so set-version.sh and
# version-check.sh need no heading rule of their own.
check_case "count: one section" 0 "1" "$tmp/changelog.md" --count 0.4.0
check_case "count: none" 0 "0" "$tmp/changelog.md" --count 0.9.9
check_case "count: 0.4.0 does not count 0.4.01" 0 "1" "$tmp/changelog.md" --count 0.4.01
check_case "count: a suffix, a trailing space and another date are all sections; a heading without a date is not" 0 "2" "$tmp/edited.md" --count 0.5.0
check_case "count: 0.5.01 is its own" 0 "1" "$tmp/edited.md" --count 0.5.01
check_case "count of an empty section is still one" 0 "1" "$tmp/empty.md" --count 0.5.0
check_case "count: a missing file fails" 1 "" "$tmp/none.md" --count 0.4.0
check_case "count: no version is a usage error" 2 "" "$tmp/changelog.md" --count
check_case "count: a malformed version is a usage error" 2 "" "$tmp/changelog.md" --count v0.4.0
check_case "the body of an edited heading" 0 "- a" "$tmp/edited.md" 0.5.0

exit $fail
