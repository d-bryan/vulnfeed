#!/usr/bin/env bash
# Tests for scripts/parity-check.sh against the fixtures in fixtures/parity/.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../parity-check.sh"
fx="$here/fixtures/parity"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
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
check_case "make release is allowed in release.yml, outside CHECK_TARGETS" 0 "" \
	"$fx/Makefile" "$fx/chain-a.yml" "$fx/chain-b.yml" "$fx/release.yml"
cp "$fx/release.yml" "$tmp/release-elsewhere.yml"
check_case "make release anywhere else fails" 1 "make release is only for release.yml" \
	"$fx/Makefile" "$fx/chain-a.yml" "$fx/chain-b.yml" "$tmp/release-elsewhere.yml"

# The defaults: every workflow in .github/workflows/, orchestrators included.
layout="$tmp/repo"
mkdir -p "$layout/.github/workflows"
cp "$fx/Makefile" "$layout/Makefile"
cp "$fx/chain-a.yml" "$fx/chain-b.yml" "$fx/ci.yml" "$fx/release.yml" "$layout/.github/workflows/"
check_case_in() { # check_case_in <dir> <description> <rc> <output>
	local dir=$1 desc=$2 want=$3 msg=$4 out rc
	out=$(cd "$dir" && bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -eq "$want" ] && { [ -z "$msg" ] || grep -qE -- "$msg" <<<"$out"; }; then
		echo "ok   $desc"
	else
		echo "FAIL $desc: exit $rc, want $want"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}
check_case_in "$layout" "by default every workflow is read, and a clean set passes" 0 ""
printf '  deploy:\n    steps:\n      - run: ./deploy.sh\n' >>"$layout/.github/workflows/ci.yml"
check_case_in "$layout" "a run: in an orchestrator (ci.yml) is caught by default" 1 "ci.yml:[0-9]+:.*deploy"

check_case "a check: rule that doesn't run \$(CHECK_TARGETS) fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$fx/Makefile-no-check-rule" "$fx/workflow-match.yml"

exit $fail
