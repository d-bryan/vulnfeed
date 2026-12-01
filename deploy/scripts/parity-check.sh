#!/usr/bin/env bash
# CI parity (CLAUDE.md): every CI job calls exactly one make target, and the
# set of those targets is CHECK_TARGETS, the list `make check` runs.
#
# An allow-list, so CI can't do anything `make check` doesn't:
#   - every run: in the workflow is one line, `make <target>` or
#     `make tools <target>` (tools is setup, not a check); a run: block
#     (| or >), any other command, or a second make call fails, naming the
#     line;
#   - the Makefile's check: rule runs $(CHECK_TARGETS);
#   - the targets CI calls equal CHECK_TARGETS.
#
#   parity-check.sh [workflow] [makefile]
# Defaults: .github/workflows/ci.yml and Makefile. Exit 0 when all hold, 1
# otherwise (for a set mismatch, printing both sets and the difference).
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

# Each run: as "<line>\t<value>"; any value that isn't one make call is an
# error.
bad=0
ci=''
while IFS=$'\t' read -r n value; do
	if [[ $value =~ ^make([[:space:]]+tools)?[[:space:]]+([A-Za-z0-9_.-]+)$ ]]; then
		ci+="${BASH_REMATCH[2]}"$'\n'
	else
		echo "parity-check: $workflow:$n: a run: must be one line, make [tools] <target>: run: $value" >&2
		bad=1
	fi
done < <(awk '{
	if (match($0, /^[ \t]*(- )?[ \t]*run:/)) {
		v = substr($0, RLENGTH + 1); sub(/^[ \t]+/, "", v); sub(/[ \t]+$/, "", v)
		printf "%d\t%s\n", NR, v
	}
}' "$workflow")
ci=$(printf '%s' "$ci" | sort -u)

check=$(sed -nE 's/^CHECK_TARGETS[[:space:]]*:?=[[:space:]]*//p' "$makefile" |
	tr -s '[:space:]' '\n' | grep -v '^$' | sort -u || true)
if [ -z "$check" ]; then
	echo "parity-check: no CHECK_TARGETS in $makefile" >&2
	exit 1
fi
if ! grep -qE '^check:.*[$][(]CHECK_TARGETS[)]' "$makefile"; then
	echo "parity-check: $makefile: check: does not run \$(CHECK_TARGETS)" >&2
	bad=1
fi
[ "$bad" -eq 0 ] || exit 1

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
