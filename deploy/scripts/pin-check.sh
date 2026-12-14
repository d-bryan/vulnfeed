#!/usr/bin/env bash
# "Pin everything" (CLAUDE.md), checked line by line:
#   - uses: an action by a 40-hex commit SHA (local ./ actions are exempt);
#   - runs-on: never a *-latest runner;
#   - image: (and kindest/node) references carry @sha256:, except local
#     images named localhost/<name>:<tag> (Tilt-built or loaded);
#   - no :latest tag anywhere.
# Comments are ignored. Each finding names file:line.
#
# Compose files write images as variables. For ${NAME:-default} and
# ${NAME-default} the rules apply to the default. A reference that is only
# ${NAME:?message} or ${NAME?message} (required, no default) reports nothing:
# the value is supplied by the caller (for example a test script that reads
# it from a lock file) and checked there, so there is no literal to check
# here. A bare ${NAME}, or any other form, is reported: nothing guarantees a
# pin.
#
#   pin-check.sh [file...]
# Default files, from the component directory (deploy/): the charts'
# workflows in the repository root's .github/workflows (deploy.yml,
# deploy-*.yml, release-charts.yml), the kind config, every values file and
# the compose files. The repository-wide pin check passes other files too
# (other components' workflows and compose files).
# Exit 0 when pinned, 1 with findings, 2 when a named file doesn't exist.
set -euo pipefail
shopt -s nullglob

if [ $# -eq 0 ]; then
	top=$(git rev-parse --show-toplevel)
	set -- "$top/.github/workflows/deploy.yml" "$top"/.github/workflows/deploy-*.yml \
		"$top/.github/workflows/release-charts.yml" kind/*.yaml \
		charts/*/values.yaml values/*/*.yaml compose/*.yaml
fi

rc=0
for f in "$@"; do
	if [ ! -f "$f" ]; then
		echo "pin-check: $f: no such file" >&2
		exit 2
	fi
	# awk prints "file:line: reason: text" for each finding.
	out=$(awk -v file="$f" -v REQUIRED=required-no-default '
		{
			line = $0
			sub(/^[ \t]*#.*/, "", line)         # a comment line
			sub(/[ \t]+#.*$/, "", line)         # a trailing comment
			if (line ~ /^[ \t]*$/) next
			text = line
			sub(/^[ \t]*(- )?[ \t]*/, "", text)
		}
		function report(why) { printf "%s:%d: %s: %s\n", file, NR, why, text }
		# hexlen(s, n): s is exactly n lowercase hex digits. No {n} intervals:
		# mawk, the default awk on Ubuntu, does not reliably support them.
		function hexlen(s, n) { return length(s) == n && s ~ /^[0-9a-f]+$/ }
		# resolve(ref): the reference to check. ${NAME:-default} and
		# ${NAME-default} give the default; a required variable (${NAME:?msg},
		# ${NAME?msg}) gives REQUIRED; a bare ${NAME} and anything else come
		# back as they are, and so are reported. No {n} intervals (mawk).
		function resolve(ref,   body, rest) {
			if (substr(ref, 1, 2) != "${" || substr(ref, length(ref)) != "}") return ref
			body = substr(ref, 3, length(ref) - 3)
			if (!match(body, /^[A-Za-z_][A-Za-z0-9_]*/)) return ref
			rest = substr(body, RLENGTH + 1)
			if (substr(rest, 1, 2) == ":-") return substr(rest, 3)
			if (substr(rest, 1, 1) == "-") return substr(rest, 2)
			if (substr(rest, 1, 2) == ":?" || substr(rest, 1, 1) == "?") return REQUIRED
			return ref
		}
		text ~ /^uses:/ {
			ref = text; sub(/^uses:[ \t]*/, "", ref); gsub(/["\047]/, "", ref)
			sha = ref; sub(/^[^@]*@/, "", sha)
			if (ref !~ /^\.\// && (index(ref, "@") == 0 || !hexlen(sha, 40))) report("action not pinned to a 40-hex SHA")
		}
		text ~ /^runs-on:/ && text ~ /-latest[ \t"\047]*$/ { report("runner ends in -latest") }
		text ~ /^image:/ || text ~ /kindest\/node/ {
			ref = text; sub(/^image:[ \t]*/, "", ref); gsub(/["\047]/, "", ref)
			ref = resolve(ref)
			digest = ref; sub(/^[^@]*@sha256:/, "", digest)
			if (ref != REQUIRED && ref != "" && ref !~ /^localhost\// && (index(ref, "@sha256:") == 0 || !hexlen(digest, 64))) report("image not pinned by @sha256: digest")
		}
		text ~ /:latest([^A-Za-z0-9_.-]|$)/ { report("latest tag") }
	' "$f")
	if [ -n "$out" ]; then
		printf '%s\n' "$out"
		rc=1
	fi
done

if [ "$rc" -eq 0 ]; then
	echo "pin-check: ok ($# files)"
fi
exit "$rc"
