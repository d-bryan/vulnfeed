#!/usr/bin/env bash
# CI parity (CLAUDE.md): the make targets the CI workflow runs must be exactly
# CHECK_TARGETS, the list `make check` runs. `tools` is setup, not a check.
#
#   parity-check.sh [workflow] [makefile]
# Defaults: .github/workflows/ci.yml and Makefile. Exit 0 when the sets match,
# 1 otherwise (printing both sets and the difference).
set -euo pipefail

workflow=${1:-.github/workflows/ci.yml}
makefile=${2:-Makefile}

if [ ! -f "$workflow" ]; then
	echo "parity-check: workflow not found: $workflow" >&2
	exit 1
fi
if [ ! -f "$makefile" ]; then
	echo "parity-check: makefile not found: $makefile" >&2
	exit 1
fi

# The targets after each `make` in a run: line, one per line, sorted.
ci=$(sed -nE 's/^[[:space:]]*(-[[:space:]]+)?run:[[:space:]]*//p' "$workflow" |
	grep -oE '(^|[;&|[:space:]])make([[:space:]]+[A-Za-z0-9_.-]+)+' |
	sed -E 's/^[;&|[:space:]]*make[[:space:]]+//' | tr -s '[:space:]' '\n' |
	grep -v -e '^tools$' -e '^$' | sort -u || true)

check=$(sed -nE 's/^CHECK_TARGETS[[:space:]]*:?=[[:space:]]*//p' "$makefile" |
	tr -s '[:space:]' '\n' | grep -v '^$' | sort -u || true)
if [ -z "$check" ]; then
	echo "parity-check: no CHECK_TARGETS in $makefile" >&2
	exit 1
fi

if [ "$ci" = "$check" ]; then
	echo "parity-check: ok ($(printf '%s' "$check" | tr '\n' ' '))"
	exit 0
fi

echo "parity-check: the CI workflow and make check run different targets" >&2
echo "  CI ($workflow): $(printf '%s' "$ci" | tr '\n' ' ')" >&2
echo "  make check ($makefile): $(printf '%s' "$check" | tr '\n' ' ')" >&2
only_ci=$(comm -23 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
only_check=$(comm -13 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
[ -n "$only_ci" ] && echo "only in CI: ${only_ci% }" >&2
[ -n "$only_check" ] && echo "only in make check: ${only_check% }" >&2
exit 1
