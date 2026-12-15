#!/usr/bin/env bash
# CI parity (CLAUDE.md): every CI job calls exactly one make target, and the
# set of those targets is CHECK_TARGETS, the list `make check` runs.
#
# An allow-list, so CI can't do anything `make check` doesn't:
#   - every run: in the workflows is one line, `make <target>` or
#     `make tools <target>` (tools is setup, not a check); a run: block
#     (| or >), any other command, or a second make call fails, naming the
#     line;
#   - the Makefile's check: rule is exactly $(CHECK_TARGETS) (a ## comment
#     may follow);
#   - `make release` appears only in release-charts.yml, and isn't a check;
#   - every other target the workflows call, together, equals CHECK_TARGETS.
#     A call to `make check` counts as all of CHECK_TARGETS, which holds only
#     because of the check: rule above.
#
#   parity-check.sh [makefile [workflow...]]
# Defaults: Makefile, and the charts' workflows in the repository root's
# .github/workflows/: deploy.yml (which the root ci.yml calls) and
# release-charts.yml. Exit 0 when all hold, 1 otherwise (for a set mismatch,
# printing both sets and the difference).
set -euo pipefail

makefile=${1:-Makefile}
shift || true
if [ $# -eq 0 ]; then
	top=$(git rev-parse --show-toplevel)
	set -- "$top/.github/workflows/deploy.yml" "$top/.github/workflows/release-charts.yml"
fi

if [ ! -f "$makefile" ]; then
	echo "parity-check: makefile not found: $makefile" >&2
	exit 1
fi
for workflow in "$@"; do
	if [ ! -f "$workflow" ]; then
		echo "parity-check: workflow not found: $workflow" >&2
		exit 1
	fi
done

# Each run: as "<file>\t<line>\t<value>"; any value that isn't one make call
# is an error.
bad=0
ci=''
calls_check=0
while IFS=$'\t' read -r file n value; do
	if [[ $value =~ ^make([[:space:]]+tools)?[[:space:]]+([A-Za-z0-9_.-]+)$ ]]; then
		target=${BASH_REMATCH[2]}
		if [ "$target" = release ]; then
			if [ "$(basename "$file")" != release-charts.yml ]; then
				echo "parity-check: $file:$n: make release is only for release-charts.yml" >&2
				bad=1
			fi
			continue
		fi
		if [ "$target" = check ]; then
			calls_check=1
			continue
		fi
		ci+="$target"$'\n'
	else
		echo "parity-check: $file:$n: a run: must be one line, make [tools] <target>: run: $value" >&2
		bad=1
	fi
done < <(awk '
	# `defaults:` has a `run:` key too (a map: working-directory, shell). An
	# empty `run:` followed by one of those is that, not a step.
	function flush() {
		if (pending != "" && $0 !~ /^[ \t]*(working-directory|shell):/) print pending
		pending = ""
	}
	FNR == 1 && pending != "" { print pending; pending = "" }
	{
		flush()
		if (match($0, /^[ \t]*(- )?[ \t]*run:/)) {
			v = substr($0, RLENGTH + 1); sub(/^[ \t]+/, "", v); sub(/[ \t]+$/, "", v)
			line = sprintf("%s\t%d\t%s", FILENAME, FNR, v)
			if (v == "") pending = line; else print line
		}
	}
	END { if (pending != "") print pending }
' "$@")
check=$(sed -nE 's/^CHECK_TARGETS[[:space:]]*:?=[[:space:]]*//p' "$makefile" |
	tr -s '[:space:]' '\n' | grep -v '^$' | sort -u || true)
if [ -z "$check" ]; then
	echo "parity-check: no CHECK_TARGETS in $makefile" >&2
	exit 1
fi
if [ "$calls_check" -eq 1 ]; then
	ci+="$check"$'\n'
fi
ci=$(printf '%s' "$ci" | sort -u)
# The whole rule, not a mention: check: $(filter-out x,$(CHECK_TARGETS)) or a
# $(CHECK_TARGETS) in its ## comment would let CI's make check skip a target.
if ! grep -qE '^check:[[:space:]]*[$][(]CHECK_TARGETS[)][[:space:]]*(##.*)?$' "$makefile"; then
	echo "parity-check: $makefile: check: does not run \$(CHECK_TARGETS)" >&2
	bad=1
fi
[ "$bad" -eq 0 ] || exit 1

if [ "$ci" = "$check" ]; then
	echo "parity-check: ok ($(printf '%s' "$check" | tr '\n' ' '))"
	exit 0
fi

echo "parity-check: the CI workflows and make check run different targets" >&2
echo "  CI ($*): $(printf '%s' "$ci" | tr '\n' ' ')" >&2
echo "  make check ($makefile): $(printf '%s' "$check" | tr '\n' ' ')" >&2
only_ci=$(comm -23 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
only_check=$(comm -13 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
[ -n "$only_ci" ] && echo "only in CI: ${only_ci% }" >&2
[ -n "$only_check" ] && echo "only in make check: ${only_check% }" >&2
exit 1
