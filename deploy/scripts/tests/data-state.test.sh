#!/usr/bin/env bash
# Tests for charts/vulnfeed/files/data-state.sh with a stub psql.
#
# The stub answers data-state.sh's two queries by STUB_MODE:
#   no-table  the status table doesn't exist
#   no-rows   it exists, with no successful load
#   loaded    it exists, with a successful load
#   error     every call fails as if the server were unreachable
#   late      no table for the first 2 checks, then loaded
#   flaky     the first call fails, then loaded
# and counts the table checks (one per "has data?" evaluation) in $tmp/checks.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
script="$root/charts/vulnfeed/files/data-state.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

stub="$tmp/psql"
cat >"$stub" <<'EOF'
#!/bin/sh
dir=$(dirname "$0")
case "$*" in
*to_regclass*)
	n=$(($(cat "$dir/checks" 2>/dev/null || echo 0) + 1))
	echo "$n" >"$dir/checks"
	case $STUB_MODE in
	no-table) echo f ;;
	no-rows | loaded) echo t ;;
	error) echo "psql: error: connection refused" >&2 && exit 2 ;;
	late) if [ "$n" -le 2 ]; then echo f; else echo t; fi ;;
	flaky) if [ "$n" -le 1 ]; then echo "psql: error: connection refused" >&2 && exit 2; else echo t; fi ;;
	esac
	;;
*last_success_at*)
	case $STUB_MODE in
	no-rows) echo f ;;
	*) echo t ;;
	esac
	;;
*) echo "unexpected query: $*" >&2 && exit 3 ;;
esac
EOF
chmod +x "$stub"

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	sed 's/^/     /' "$tmp/out"
	fail=1
}

# check_case <mode> <expected rc> <expect marker: yes|no> <expected output regex>
check_case() {
	local mode=$1 want=$2 marker=$3 pattern=$4 rc
	rm -f "$tmp/checks" "$tmp/loaded"
	STUB_MODE=$mode PSQL_BIN=$stub PGHOST=db PGDATABASE=vulnfeed sh "$script" check "$tmp/loaded" >"$tmp/out" 2>&1
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		bad "check, $mode: exit $rc, want $want"
	elif [ "$marker" = yes ] && [ ! -f "$tmp/loaded" ]; then
		bad "check, $mode: no marker"
	elif [ "$marker" = no ] && [ -f "$tmp/loaded" ]; then
		bad "check, $mode: marker written"
	elif ! grep -qE -- "$pattern" "$tmp/out"; then
		bad "check, $mode: output lacks /$pattern/"
	else
		ok "check, $mode"
	fi
}

check_case no-table 0 no '^no data yet: loading$'
check_case no-rows 0 no '^no data yet: loading$'
check_case loaded 0 yes '^data already loaded: skipping the first load$'
check_case error 2 no 'cannot query'

# wait_case <mode> <expected checks>
wait_case() {
	local mode=$1 want_checks=$2 rc checks
	rm -f "$tmp/checks"
	STUB_MODE=$mode PSQL_BIN=$stub PGHOST=db PGDATABASE=vulnfeed WAIT_INTERVAL=0 sh "$script" wait >"$tmp/out" 2>&1 &
	local pid=$!
	# Fail rather than hang if wait never returns.
	(sleep 10 && kill "$pid" 2>/dev/null) &
	local guard=$!
	wait "$pid"
	rc=$?
	kill "$guard" 2>/dev/null
	wait "$guard" 2>/dev/null
	checks=$(cat "$tmp/checks" 2>/dev/null || echo 0)
	if [ "$rc" -ne 0 ]; then
		bad "wait, $mode: exit $rc"
	elif [ "$checks" -ne "$want_checks" ]; then
		bad "wait, $mode: returned after $checks checks, want $want_checks"
	elif ! grep -qE 'waiting for data in db/vulnfeed' "$tmp/out"; then
		bad "wait, $mode: never said what it waits for"
	else
		ok "wait, $mode: returned after $checks checks"
	fi
}

wait_case late 3
wait_case flaky 2

exit $fail
