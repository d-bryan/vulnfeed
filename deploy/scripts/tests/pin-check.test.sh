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

check_case no-such-file.yml 2 "no-such-file.yml"

exit $fail
