#!/usr/bin/env bash
# Prints the body under the heading "## X.Y.Z - YYYY-MM-DD" of CHANGELOG.md,
# without the blank lines around it. The release notes are this text.
#
#   scripts/changelog-section.sh X.Y.Z
#   scripts/changelog-section.sh --count X.Y.Z
#
# The heading is matched by its words, not by a prefix, so 0.4.0 never finds
# 0.4.01; whatever follows the date (a note such as "(draft)", spaces) and the
# date itself do not matter, because the owner edits the heading. This is the
# one rule for what a section of a version is: set-version.sh and
# version-check.sh ask it with --count, which prints how many headings match.
# Exit 0 with the body (or the count), 1 when there is no such section or it
# is empty (with --count: only when the file is missing), 2 on a usage error.
# Env: CHANGELOG_FILE replaces the repository's CHANGELOG.md (tests). bash 3.2
# and BSD awk compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
file=${CHANGELOG_FILE:-$here/../CHANGELOG.md}

count=0
if [ "${1:-}" = --count ]; then
	count=1
	shift
fi
if [ $# -ne 1 ] || ! [[ $1 =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: changelog-section.sh [--count] X.Y.Z" >&2
	exit 2
fi
version=$1
[ -f "$file" ] || {
	echo "changelog-section: $file does not exist" >&2
	exit 1
}

# is_heading: the current line is "## <version> - <date>", then anything.
# shellcheck disable=SC2016 # awk text
heading='function is_heading() { return $0 ~ /^## / && $2 == version && $3 == "-" && $4 ~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/ }'

if [ "$count" -eq 1 ]; then
	awk -v version="$version" "$heading"'
is_heading() { n++ }
END { print n + 0 }
' "$file"
	exit 0
fi

awk -v version="$version" "$heading"'
/^## / {
	if (found) exit
	if (is_heading()) found = 1
	next
}
found { body[++n] = $0 }
END {
	if (!found) {
		print "changelog-section: no section \"## " version " - YYYY-MM-DD\"" > "/dev/stderr"
		exit 1
	}
	first = 1
	while (first <= n && body[first] ~ /^[ \t\r]*$/) first++
	last = n
	while (last >= first && body[last] ~ /^[ \t\r]*$/) last--
	if (first > last) {
		print "changelog-section: the section for " version " is empty" > "/dev/stderr"
		exit 1
	}
	for (i = first; i <= last; i++) print body[i]
}
' "$file"
