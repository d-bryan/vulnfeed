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
# `defaults: run:` (a map, no command) is not a step; an empty `run:` that is
# a step (its command on the next line) still fails, even as the last line.
printf 'defaults:\n  run:\n    working-directory: deploy\n' >"$tmp/defaults.yml"
cat "$fx/workflow-match.yml" "$tmp/defaults.yml" >"$tmp/with-defaults.yml"
check_case "defaults: run: working-directory is not a step" 0 "" \
	"$fx/Makefile" "$tmp/with-defaults.yml"
cp "$fx/workflow-match.yml" "$tmp/empty-run.yml"
printf '  extra:\n    steps:\n      - run:\n          ./deploy.sh\n' >>"$tmp/empty-run.yml"
check_case "an empty run: whose command is on the next line fails" 1 "empty-run.yml:23:" \
	"$fx/Makefile" "$tmp/empty-run.yml"
cp "$fx/workflow-match.yml" "$tmp/empty-last.yml"
printf '  extra:\n    steps:\n      - run:\n' >>"$tmp/empty-last.yml"
check_case "an empty run: as the last line fails" 1 "empty-last.yml:23:" \
	"$fx/Makefile" "$tmp/empty-last.yml"

# The fixture is named release.yml; the rule is about the root workflow's name.
cp "$fx/release.yml" "$tmp/release-charts.yml"
check_case "make release is allowed in release-charts.yml, outside CHECK_TARGETS" 0 "" \
	"$fx/Makefile" "$fx/chain-a.yml" "$fx/chain-b.yml" "$tmp/release-charts.yml"
cp "$fx/release.yml" "$tmp/release-elsewhere.yml"
check_case "make release anywhere else fails" 1 "make release is only for release-charts.yml" \
	"$fx/Makefile" "$fx/chain-a.yml" "$fx/chain-b.yml" "$tmp/release-elsewhere.yml"

# `make check` counts as CHECK_TARGETS, because the check: rule must run
# $(CHECK_TARGETS); the rest of the allow-list still applies around it.
check_case "make tools check alone passes" 0 "" \
	"$fx/Makefile" "$fx/workflow-check.yml"
cp "$fx/workflow-check.yml" "$tmp/check-and-lint.yml"
printf '  lint:\n    steps:\n      - run: make lint\n' >>"$tmp/check-and-lint.yml"
check_case "make check beside make lint (already in CHECK_TARGETS) passes" 0 "" \
	"$fx/Makefile" "$tmp/check-and-lint.yml"
cp "$fx/workflow-check.yml" "$tmp/check-and-script.yml"
printf '  extra:\n    steps:\n      - run: ./deploy.sh\n' >>"$tmp/check-and-script.yml"
check_case "make check does not excuse a run: that isn't make" 1 "check-and-script.yml:12:.*\./deploy\.sh" \
	"$fx/Makefile" "$tmp/check-and-script.yml"
cp "$fx/workflow-check.yml" "$tmp/check-and-extra.yml"
printf '  extra:\n    steps:\n      - run: make up\n' >>"$tmp/check-and-extra.yml"
check_case "make check beside a target outside CHECK_TARGETS fails and names it" 1 "only in CI: up$" \
	"$fx/Makefile" "$tmp/check-and-extra.yml"
check_case "make check with a check: rule that doesn't run \$(CHECK_TARGETS) fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$fx/Makefile-no-check-rule" "$fx/workflow-check.yml"
# A check: rule that names $(CHECK_TARGETS) but doesn't run all of it: CI's
# make check would skip the dropped target while the sets still agree.
# with_check_rule <file> <check: line>: the fixture Makefile with that rule.
with_check_rule() {
	grep -v '^check:' "$fx/Makefile" >"$1"
	printf '%s\n' "$2" >>"$1"
}
with_check_rule "$tmp/Makefile-filter-out" "$(
	cat <<'EOF'
check: $(filter-out unit,$(CHECK_TARGETS))
EOF
)"
check_case "a check: rule that filters CHECK_TARGETS fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$tmp/Makefile-filter-out" "$fx/workflow-check.yml"
with_check_rule "$tmp/Makefile-comment-only" "$(
	cat <<'EOF'
check: version-check ## $(CHECK_TARGETS)
EOF
)"
check_case "a check: rule that names \$(CHECK_TARGETS) only in its comment fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$tmp/Makefile-comment-only" "$fx/workflow-check.yml"
with_check_rule "$tmp/Makefile-help" "$(
	cat <<'EOF'
check: $(CHECK_TARGETS) ## Run every check CI runs
EOF
)"
check_case "a check: rule of \$(CHECK_TARGETS) with a ## help comment passes" 0 "" \
	"$tmp/Makefile-help" "$fx/workflow-check.yml"

# --job NAME: of the first workflow only that job's run: lines count, so the
# root ci.yml can hold other components' jobs; the workflows after it are read
# whole. A job that is not there is an error: nothing would be checked.
cat >"$tmp/ci.yml" <<'EOF'
name: ci
on:
  push:
    branches: [master]

defaults:
  run:
    shell: bash

jobs:
  # A comment, then a job whose commands are another component's.
  web:
    runs-on: ubuntu-24.04
    steps:
      - run: |
          ./web.sh
          deploy:
      - run: make up

  deploy: # the charts
    runs-on: ubuntu-24.04
    defaults:
      run:
        working-directory: deploy
    steps:
      - name: check
        run: make tools check
  deploy-more:
    steps:
      - run: ./more.sh
EOF
check_case "--job: only that job's run: lines count" 0 "" \
	--job deploy "$fx/Makefile" "$tmp/ci.yml"
check_case "  ... without it the same workflow fails" 1 "ci.yml:15:" \
	"$fx/Makefile" "$tmp/ci.yml"
check_case "  ... and another job is held to the rules when it is the one named" 1 "ci.yml:30:.*\./more\.sh" \
	--job deploy-more "$fx/Makefile" "$tmp/ci.yml"
check_case "--job: a missing job fails and names it" 1 "no job charts in .*ci\.yml" \
	--job charts "$fx/Makefile" "$tmp/ci.yml"
check_case "--job: a key nested deeper than the jobs is not a job" 1 "no job steps in .*ci\.yml" \
	--job steps "$fx/Makefile" "$tmp/ci.yml"
check_case "--job without a name is a usage error" 2 "usage" --job
sed 's/make tools check/.\/deploy.sh/' "$tmp/ci.yml" >"$tmp/ci-script.yml"
check_case "--job: a script in that job fails and names the line" 1 "ci-script.yml:27:.*\./deploy\.sh" \
	--job deploy "$fx/Makefile" "$tmp/ci-script.yml"
check_case "--job: a later workflow is read whole" 1 "workflow-script.yml:17:.*\./deploy\.sh" \
	--job deploy "$fx/Makefile" "$tmp/ci.yml" "$fx/workflow-script.yml"

# The defaults: the job deploy of the root ci.yml, and release-charts.yml, in
# the repository root's .github/workflows/, read from the component directory
# (deploy/). Other workflows are not read.
layout="$tmp/repo"
mkdir -p "$layout/.github/workflows" "$layout/deploy"
git init -q "$layout"
cp "$fx/Makefile" "$layout/deploy/Makefile"
wf="$layout/.github/workflows"
cp "$tmp/ci.yml" "$wf/ci.yml"
cp "$fx/release.yml" "$wf/release-charts.yml"
check_case_in() { # check_case_in <dir> <description> <rc> <output>
	local dir=$1 desc=$2 want=$3 msg=$4 out rc
	out=$(cd "$dir/deploy" && bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -eq "$want" ] && { [ -z "$msg" ] || grep -qE -- "$msg" <<<"$out"; }; then
		echo "ok   $desc"
	else
		echo "FAIL $desc: exit $rc, want $want"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}
check_case_in "$layout" "by default ci.yml's deploy job and release-charts.yml are read, and a clean set passes" 0 ""
printf '  other:\n    steps:\n      - run: ./other.sh\n' >"$wf/images.yml"
check_case_in "$layout" "  ... another workflow is not read" 0 ""
cp "$tmp/ci-script.yml" "$wf/ci.yml"
check_case_in "$layout" "a script in ci.yml's deploy job is caught by default" 1 "ci.yml:27:.*\./deploy\.sh"
cp "$tmp/ci.yml" "$wf/ci.yml"
rm "$wf/release-charts.yml"
check_case_in "$layout" "a missing release-charts.yml is an error, not skipped" 1 "workflow not found"

check_case "a check: rule that doesn't run \$(CHECK_TARGETS) fails" 1 "check: does not run \\\$\(CHECK_TARGETS\)" \
	"$fx/Makefile-no-check-rule" "$fx/workflow-match.yml"

exit $fail
