#!/usr/bin/env bash
# Check that the chart's copies of vulnfeed's role files are byte-for-byte
# equal to the vulnfeed checkout's. Skipped (exit 0) when there is no
# checkout, as in CI. `make sync` refreshes the copies.
#
# Env: VULNFEED_SRC (required; the Makefile finds it from git's common dir).
set -euo pipefail

: "${VULNFEED_SRC:?VULNFEED_SRC must be set (make sync-check sets it)}"
cd "$(dirname "$0")/.."

if [ ! -d "$VULNFEED_SRC/deploy" ]; then
	echo "sync-check: skipped (no vulnfeed checkout at $VULNFEED_SRC)"
	exit 0
fi

fail=0
compare() { # compare <chart copy> <path under the checkout>
	if ! cmp -s "$1" "$VULNFEED_SRC/$2"; then
		echo "sync-check: $1 differs from $VULNFEED_SRC/$2 (run make sync)"
		fail=1
	fi
}
compare charts/vulnfeed/files/roles.sql deploy/sql/roles.sql
compare charts/vulnfeed/files/10-roles.sh deploy/initdb/10-roles.sh

[ "$fail" -eq 0 ] || exit 1
echo "sync-check: ok"
