#!/usr/bin/env bash
# Tests for scripts/parity-check.sh against the fixtures in fixtures/parity/.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../parity-check.sh"
fx="$here/fixtures/parity"
fail=0

# check_case <description> <expected rc> <expected output or ""> <args...>
check_case() {
	local desc=$1 want=$2 msg=$3 out rc
	shift 3
	out=$(bash "$script" "$@" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && ! grep -qE -- "$msg" <<<"$out"; then
		echo "FAIL $desc: output lacks /$msg/"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

check_case "a workflow matching CHECK_TARGETS passes (tools is setup)" 0 "" \
	"$fx/Makefile" "$fx/workflow-match.yml"
check_case "a workflow missing make unit fails and names unit" 1 "only in make check: unit$" \
	"$fx/Makefile" "$fx/workflow-missing-unit.yml"
check_case "a missing workflow fails with workflow not found" 1 "workflow not found" \
	"$fx/Makefile" "$fx/no-such-workflow.yml"
check_case "a run: that isn't make fails and names the line" 1 "workflow-script.yml:17:.*\./deploy\.sh" \
	"$fx/Makefile" "$fx/workflow-script.yml"
check_case "a run: | block fails (its make calls would go unseen)" 1 "workflow-block.yml:16:" \
	"$fx/Makefile" "$fx/workflow-block.yml"
check_case "two make calls in one run: fail" 1 "workflow-two-targets.yml:7:" \
	"$fx/Makefile" "$fx/workflow-two-targets.yml"
check_case "targets split across chained workflow files pass" 0 "" \
	"$fx/Makefile" "$fx/chain-a.yml" "$fx/chain-b.yml"
check_case "a check: rule that doesn't run \$(CHECK_TARGETS) fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$fx/Makefile-no-check-rule" "$fx/workflow-match.yml"

exit $fail
