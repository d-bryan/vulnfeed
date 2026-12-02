#!/usr/bin/env bash
# Tests for scripts/branch-check.sh: only staging merges into master.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../branch-check.sh"
fail=0

# check_case <base> <head> <expected rc> [expected output]
check_case() {
	local base=$1 head=$2 want=$3 msg=${4:-} out rc desc
	desc="base '$base', head '$head'"
	out=$(env BASE_REF="$base" HEAD_REF="$head" bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && [[ $out != *"$msg"* ]]; then
		echo "FAIL $desc: output lacks '$msg'"
	else
		echo "ok   $desc → $want"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

check_case master feature 1 "only staging merges into master"
check_case master staging 0
check_case staging feature 0
check_case "" "" 0

exit $fail
