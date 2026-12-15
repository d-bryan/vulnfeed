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

# The one exception to "images by digest": the three images this repository
# publishes, at exactly the root VERSION and with no digest (design section 6).
# The rule is scripts/version-files.sh's; the script finds VERSION from its own
# location, so these run from another directory.
# shellcheck source=../../../scripts/version-files.sh
. "$here/../../../scripts/version-files.sh"
v=$(version_read) || {
	echo "FAIL the repository's VERSION is not X.Y.Z"
	exit 1
}
ex=$(mktemp -d)
sha=sha256:$(printf '0%.0s' $(seq 1 64))
trap 'rm -rf "$layout" "$ex"' EXIT
# exception_case <description> <expected rc> <image reference>
exception_case() {
	local desc=$1 want=$2 ref=$3 out rc
	printf 'services:\n  a:\n    image: %s\n' "$ref" >"$ex/compose.yaml"
	out=$(cd / && bash "$script" "$ex/compose.yaml" 2>&1)
	rc=$?
	if [ "$rc" -eq "$want" ]; then
		echo "ok   $desc"
	else
		echo "FAIL $desc: exit $rc, want $want"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}
r=$version_registry
for name in $version_images; do
	exception_case "$name:$v without a digest is allowed" 0 "$r/$name:$v"
	exception_case "$name:$v quoted is allowed" 0 "\"$r/$name:$v\""
	exception_case "$name:$v with a digest is allowed" 0 "$r/$name:$v@$sha"
	exception_case "$name at another tag is refused" 1 "$r/$name:9.9.9"
	exception_case "$name:$v-rc1 is refused" 1 "$r/$name:$v-rc1"
	exception_case "$name:${v}1 is refused" 1 "$r/$name:${v}1"
	exception_case "$name:latest is refused" 1 "$r/$name:latest"
	exception_case "$name without a tag is refused" 1 "$r/$name"
	exception_case "$name:$v of another owner is refused" 1 "ghcr.io/other/$name:$v"
	exception_case "$name:$v on another registry is refused" 1 "docker.io/d-bryan/$name:$v"
	exception_case "$name:$v behind a prefix is refused" 1 "x$r/$name:$v"
	exception_case "$name:$v under another path is refused" 1 "$r/x/$name:$v"
done
exception_case "vulnfeed-data:$v is refused without a digest" 1 "$r/vulnfeed-data:$v"
exception_case "vulnfeed-data:$v-demo is refused without a digest" 1 "$r/vulnfeed-data:$v-demo"
exception_case "vulnfeed-data:$v-demo with a digest is allowed" 0 "$r/vulnfeed-data:$v-demo@$sha"
exception_case "a name that only starts like vulnfeed is refused" 1 "$r/vulnfeedx:$v"
exception_case "a name that only starts like vulnfeed-client is refused" 1 "$r/vulnfeed-clients:$v"
# Two references in one value are not "one of the allowed references".
exception_case "two allowed references in one value are refused" 1 "$r/vulnfeed:$v $r/vulnfeed-client:$v"
exception_case "an allowed reference and more text are refused" 1 "$r/vulnfeed:$v extra"
exception_case "two allowed references, quoted, are refused" 1 "\"$r/vulnfeed:$v $r/vulnfeed-ingest:$v\""
exception_case "an allowed reference with a tab and more text is refused" 1 "$r/vulnfeed:$v$(printf '\t')$r/vulnfeed-client:$v"
exception_case "a variable default of an allowed image is allowed" 0 "\${VULNFEED_IMAGE:-$r/vulnfeed:$v}"
exception_case "a variable default of another tag is refused" 1 "\${VULNFEED_IMAGE:-$r/vulnfeed:9.9.9}"
exception_case "an allowed image beside other text in a variable is refused" 1 "\${A:?}$r/vulnfeed:$v"

# Without scripts/version-files.sh next to it, the script allows no exception.
mkdir -p "$ex/lone/deploy/scripts"
cp "$script" "$ex/lone/deploy/scripts/pin-check.sh"
printf 'services:\n  a:\n    image: %s\n' "$r/vulnfeed:$v" >"$ex/compose.yaml"
out=$(cd / && bash "$ex/lone/deploy/scripts/pin-check.sh" "$ex/compose.yaml" 2>&1)
rc=$?
if [ "$rc" -eq 1 ]; then echo "ok   a copy without the repository's scripts allows no exception"; else
	echo "FAIL a copy without the repository's scripts: exit $rc, want 1"
	fail=1
fi

# The default files, read from the component directory: the root ci.yml, which
# holds the charts' job, and release-charts.yml.
layout=$(mktemp -d)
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
