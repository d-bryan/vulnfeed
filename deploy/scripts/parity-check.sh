#!/usr/bin/env bash
# CI parity (CLAUDE.md): every CI job calls exactly one make target, and the
# set of those targets is CHECK_TARGETS, the list `make check` runs.
#
# An allow-list, so CI can't do anything `make check` doesn't:
#   - every run: in the workflows is one line, `make <target>` or
#     `make tools <target>` (tools is setup, not a check); a run: block
#     (| or >), any other command, or a second make call fails, naming the
#     line;
#   - the Makefile's check: rule runs $(CHECK_TARGETS);
#   - `make release` appears only in release.yml, and isn't a check;
#   - every other target the workflows call, together, equals CHECK_TARGETS.
#
#   parity-check.sh [makefile [workflow...]]
# Defaults: Makefile, and every workflow in .github/workflows/ (the chain
# ci.yml runs, ci.yml itself and release.yml). Exit 0 when all hold, 1
# otherwise (for a set mismatch, printing both sets and the difference).
set -euo pipefail

makefile=${1:-Makefile}
shift || true
if [ $# -eq 0 ]; then
	shopt -s nullglob
	set -- .github/workflows/*.yml .github/workflows/*.yaml
	shopt -u nullglob
	if [ $# -eq 0 ]; then
		echo "parity-check: workflow not found: .github/workflows/*.yml" >&2
		exit 1
	fi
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
while IFS=$'\t' read -r file n value; do
	if [[ $value =~ ^make([[:space:]]+tools)?[[:space:]]+([A-Za-z0-9_.-]+)$ ]]; then
		target=${BASH_REMATCH[2]}
		if [ "$target" = release ]; then
			if [ "$(basename "$file")" != release.yml ]; then
				echo "parity-check: $file:$n: make release is only for release.yml" >&2
				bad=1
			fi
			continue
		fi
		ci+="$target"$'\n'
	else
		echo "parity-check: $file:$n: a run: must be one line, make [tools] <target>: run: $value" >&2
		bad=1
	fi
done < <(awk '{
	if (match($0, /^[ \t]*(- )?[ \t]*run:/)) {
		v = substr($0, RLENGTH + 1); sub(/^[ \t]+/, "", v); sub(/[ \t]+$/, "", v)
		printf "%s\t%d\t%s\n", FILENAME, FNR, v
	}
}' "$@")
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

echo "parity-check: the CI workflows and make check run different targets" >&2
echo "  CI ($*): $(printf '%s' "$ci" | tr '\n' ' ')" >&2
echo "  make check ($makefile): $(printf '%s' "$check" | tr '\n' ' ')" >&2
only_ci=$(comm -23 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
only_check=$(comm -13 <(printf '%s\n' "$ci") <(printf '%s\n' "$check") | grep -v '^$' | tr '\n' ' ' || true)
[ -n "$only_ci" ] && echo "only in CI: ${only_ci% }" >&2
[ -n "$only_check" ] && echo "only in make check: ${only_check% }" >&2
exit 1
