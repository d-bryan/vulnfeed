#!/usr/bin/env bash
# Tests for charts/vulnfeed/files/data-state.sh with a stub psql.
#
# The stub answers data-state.sh's two queries by STUB_MODE:
#   no-table  the status table doesn't exist
#   no-rows   it exists, with no successful load
#   loaded    it exists, with a successful load
#   error     every call fails as if the server were unreachable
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
case "$*" in
*to_regclass*)
	case $STUB_MODE in
	no-table) echo f ;;
	no-rows | loaded) echo t ;;
	error) echo "psql: error: connection refused" >&2 && exit 2 ;;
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

# check_case <mode> <expected rc> <expect marker: yes|no> <expected output regex>
check_case() {
	local mode=$1 want=$2 marker=$3 pattern=$4 rc desc
	desc="check, $mode"
	rm -f "$tmp/loaded"
	STUB_MODE=$mode PSQL_BIN=$stub PGHOST=db PGDATABASE=vulnfeed sh "$script" check "$tmp/loaded" >"$tmp/out" 2>&1
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ "$marker" = yes ] && [ ! -f "$tmp/loaded" ]; then
		echo "FAIL $desc: no marker"
	elif [ "$marker" = no ] && [ -f "$tmp/loaded" ]; then
		echo "FAIL $desc: marker written"
	elif ! grep -qE -- "$pattern" "$tmp/out"; then
		echo "FAIL $desc: output lacks /$pattern/"
	else
		echo "ok   $desc"
		return
	fi
	sed 's/^/     /' "$tmp/out"
	fail=1
}

check_case no-table 0 no '^no data yet: loading$'
check_case no-rows 0 no '^no data yet: loading$'
check_case loaded 0 yes '^data already loaded: skipping the first load$'
check_case error 2 no 'cannot query db/vulnfeed'

exit $fail
