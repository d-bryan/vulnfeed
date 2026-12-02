#!/usr/bin/env bash
# Tests for scripts/docs-check.sh against the fixture chart in fixtures/docs/.
# Needs helm-docs on PATH (run through make, or mise exec).
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../docs-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# check_case <description> <expected rc> <expected output or ""> <charts dir>
check_case() {
	local desc=$1 want=$2 msg=$3 dir=$4 out rc
	out=$(CHARTS_DIR="$dir" bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && [[ $out != *"$msg"* ]]; then
		echo "FAIL $desc: output lacks '$msg'"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

cp -R "$here/fixtures/docs" "$tmp/charts"
(cd "$tmp/charts" && helm-docs --chart-search-root . --sort-values-order file >/dev/null 2>&1)
before=$(cat "$tmp/charts/demo/README.md")

check_case "a README generated from the current values passes" 0 "docs-check: ok" "$tmp/charts"

printf '# -- How many pods to run.\nreplicas: 2\n' >"$tmp/charts/demo/values.yaml"
check_case "a values change without make docs fails and names the chart" 1 "demo/README.md" "$tmp/charts"
check_case "  … and says how to fix it" 1 "make docs" "$tmp/charts"

if [ "$(cat "$tmp/charts/demo/README.md")" = "$before" ]; then
	echo "ok   docs-check never rewrites the README itself"
else
	echo "FAIL docs-check rewrote the README"
	fail=1
fi

rm "$tmp/charts/demo/README.md"
check_case "a missing README fails" 1 "demo/README.md" "$tmp/charts"

exit $fail
