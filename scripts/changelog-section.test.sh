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

exit $fail
