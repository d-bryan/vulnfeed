#!/usr/bin/env bash
# Tests for scripts/branch-check.sh: only feature/<name> branches (and
# Dependabot's) merge into master, and master is never the source of a pull
# request. A version pull request is a feature branch like any other.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/branch-check.sh"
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

refusal="only feature/<name> branches merge into master"
never="master is never the source of a pull request"

check_case master feature/x 0
check_case master feature/chr-04-license 0
check_case master dependabot/github_actions/actions-868c541262 0
check_case master feature/version-0.5.0 0
check_case master master 1 "$never"
check_case master master 1 "merges 'master'"
check_case master staging 1 "$refusal"
check_case master feature 1 "$refusal"
check_case master feature/ 1 "$refusal"
check_case master fix/typo 1 "$refusal"
check_case master dependabot/ 1 "$refusal"
# release-please is gone (ADR-M009): its branches are refused like any other.
check_case master release-please--branches--master--components--server 1 "$refusal"
check_case master release-please--branches--master--components--charts 1 "$refusal"
check_case master "" 1 "$refusal"
# master is never the source, whatever the base (SDK ADR-0023).
check_case feature/a master 1 "$never"
# Other pull requests into a non-master base pass (feature into feature).
check_case feature/a feature/b 0
# A push or a local run (no base) passes.
check_case "" "" 0
check_case "" master 0

exit $fail
