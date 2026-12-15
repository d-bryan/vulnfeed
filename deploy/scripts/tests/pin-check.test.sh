#!/usr/bin/env bash
# Tests for scripts/pin-check.sh against the fixtures in fixtures/pin/.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../pin-check.sh"
fx="$here/fixtures/pin"
fail=0

# check_case <fixture> <expected rc> [expected output]
check_case() {
	local file=$1 want=$2 msg=${3:-} out rc
	out=$(cd "$fx" && bash "$script" "$file" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $file: exit $rc, want $want"
	elif [ -n "$msg" ] && [[ $out != *"$msg"* ]]; then
		echo "FAIL $file: output lacks '$msg'"
	else
		echo "ok   $file → $want"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

check_case action-tag.yml 1 "action-tag.yml:5:"
check_case action-sha.yml 0
check_case runs-on-latest.yml 1 "runs-on-latest.yml:3:"
check_case image-tag.yaml 1 "image-tag.yaml:3:"
check_case image-ok.yaml 0
check_case kind-node-tag.yaml 1 "kind-node-tag.yaml:3:"
check_case latest-tag.yaml 1 "latest-tag.yaml:2:"
# Compose files write images as variables (see the script's header).
check_case compose-default-pinned.yaml 0
check_case compose-default-unpinned.yaml 1 "compose-default-unpinned.yaml:3:"
check_case compose-default-unpinned-nocolon.yaml 1 "compose-default-unpinned-nocolon.yaml:3:"
check_case compose-default-local.yaml 0
check_case compose-default-latest.yaml 1 "compose-default-latest.yaml:3: latest tag"
check_case compose-required.yaml 0
check_case compose-bare.yaml 1 "compose-bare.yaml:3:"

# A variable mixed with other text or another variable is not "one
# variable": the whole text is checked, so each of these is reported.
check_case compose-mixed-required-tag.yaml 1 "compose-mixed-required-tag.yaml:3:"
check_case compose-mixed-required-path.yaml 1 "compose-mixed-required-path.yaml:3:"
check_case compose-mixed-required-suffix.yaml 1 "compose-mixed-required-suffix.yaml:3:"
check_case compose-mixed-two-defaults.yaml 1 "compose-mixed-two-defaults.yaml:3:"
check_case compose-mixed-default-prefix.yaml 1 "compose-mixed-default-prefix.yaml:3:"
# The exemption is a flag, not a magic word.
check_case compose-literal-required-word.yaml 1 "compose-literal-required-word.yaml:3:"
# ... unless the text itself carries the digest.
check_case compose-var-with-digest.yaml 0

check_case no-such-file.yml 2 "no-such-file.yml"

# The default files, read from the component directory: the root ci.yml, which
# holds the charts' job, and release-charts.yml.
layout=$(mktemp -d)
trap 'rm -rf "$layout"' EXIT
mkdir -p "$layout/.github/workflows" "$layout/deploy"
git init -q "$layout"
cp "$fx/action-sha.yml" "$layout/.github/workflows/ci.yml"
cp "$fx/action-sha.yml" "$layout/.github/workflows/release-charts.yml"
# default_case <description> <expected rc> <expected output>
default_case() {
	local desc=$1 want=$2 msg=$3 out rc
	out=$(cd "$layout/deploy" && bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -eq "$want" ] && [[ $out == *"$msg"* ]]; then
		echo "ok   $desc"
	else
		echo "FAIL $desc: exit $rc, want $want with '$msg'"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}
default_case "by default the root ci.yml and release-charts.yml are read" 0 "ok (2 files)"
cp "$fx/action-tag.yml" "$layout/.github/workflows/ci.yml"
default_case "  ... so an unpinned action in ci.yml is reported" 1 "ci.yml:5:"

exit $fail
