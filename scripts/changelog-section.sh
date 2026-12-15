#!/usr/bin/env bash
# Prints the body under the heading "## X.Y.Z - YYYY-MM-DD" of CHANGELOG.md,
# without the blank lines around it. The release notes are this text.
#
#   scripts/changelog-section.sh X.Y.Z
#
# The heading is matched by its words, not by a prefix, so 0.4.0 never finds
# 0.4.01. Exit 0 with the body, 1 when there is no such section or it is
# empty, 2 on a usage error. Env: CHANGELOG_FILE replaces the repository's
# CHANGELOG.md (tests). bash 3.2 and BSD awk compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
file=${CHANGELOG_FILE:-$here/../CHANGELOG.md}

if [ $# -ne 1 ] || ! [[ $1 =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: changelog-section.sh X.Y.Z" >&2
	exit 2
fi
version=$1
[ -f "$file" ] || {
	echo "changelog-section: $file does not exist" >&2
	exit 1
}

awk -v version="$version" '
/^## / {
	if (found) exit
	if ($2 == version && $3 == "-" && $4 ~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/) found = 1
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
