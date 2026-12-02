#!/usr/bin/env bash
# Tests for scripts/sync-check.sh with throwaway vulnfeed checkouts.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

check() { # check <expected rc: 0|nonzero> <expected output regex> <description>
	local want=$1 pattern=$2 desc=$3 out rc
	out=$(cd "$root" && scripts/sync-check.sh 2>&1)
	rc=$?
	if { [ "$want" = 0 ] && [ $rc -ne 0 ]; } || { [ "$want" != 0 ] && [ $rc -eq 0 ]; }; then
		echo "FAIL $desc: exit $rc"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	elif ! printf '%s\n' "$out" | grep -qE -- "$pattern"; then
		echo "FAIL $desc: output lacks /$pattern/"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	else
		echo "ok   $desc"
	fi
}

# A checkout whose deploy/ files equal the chart's copies.
mkdir -p "$tmp/same/deploy/sql" "$tmp/same/deploy/initdb"
cp "$root/charts/vulnfeed/files/roles.sql" "$tmp/same/deploy/sql/roles.sql"
cp "$root/charts/vulnfeed/files/10-roles.sh" "$tmp/same/deploy/initdb/10-roles.sh"

# A checkout where roles.sql has moved on.
cp -R "$tmp/same" "$tmp/drift"
echo "-- upstream change" >>"$tmp/drift/deploy/sql/roles.sql"

VULNFEED_SRC="$tmp/none" check 0 "sync-check: skipped \(no vulnfeed checkout at $tmp/none\)" "no checkout is skipped"
VULNFEED_SRC="$tmp/same" check 0 'sync-check: ok' "identical copies pass"
VULNFEED_SRC="$tmp/drift" check nonzero 'charts/vulnfeed/files/roles.sql differs from .*/deploy/sql/roles.sql \(run make sync\)' "a drifted copy fails and names the file"

exit $fail
