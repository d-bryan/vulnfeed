#!/usr/bin/env bash
# "Pin everything" (CLAUDE.md), checked line by line:
#   - uses: an action by a 40-hex commit SHA (local ./ actions are exempt);
#   - runs-on: never a *-latest runner;
#   - image: (and kindest/node) references carry @sha256:, except local
#     images named localhost/<name>:<tag>: Tilt-built or loaded, and chart
#     defaults until published;
#   - no :latest tag anywhere.
# Comments are ignored. Each finding names file:line.
#
#   pin-check.sh [file...]
# Default files: the workflows, the kind config and every values file.
# Exit 0 when pinned, 1 with findings, 2 when a named file doesn't exist.
set -euo pipefail
shopt -s nullglob

if [ $# -eq 0 ]; then
	set -- .github/workflows/*.yml .github/workflows/*.yaml kind/*.yaml \
		charts/*/values.yaml values/*/*.yaml
fi

rc=0
for f in "$@"; do
	if [ ! -f "$f" ]; then
		echo "pin-check: $f: no such file" >&2
		exit 2
	fi
	# awk prints "file:line: reason: text" for each finding.
	out=$(awk -v file="$f" '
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
		text ~ /^uses:/ {
			ref = text; sub(/^uses:[ \t]*/, "", ref); gsub(/["\047]/, "", ref)
			sha = ref; sub(/^[^@]*@/, "", sha)
			if (ref !~ /^\.\// && (index(ref, "@") == 0 || !hexlen(sha, 40))) report("action not pinned to a 40-hex SHA")
		}
		text ~ /^runs-on:/ && text ~ /-latest[ \t"\047]*$/ { report("runner ends in -latest") }
		text ~ /^image:/ || text ~ /kindest\/node/ {
			ref = text; sub(/^image:[ \t]*/, "", ref); gsub(/["\047]/, "", ref)
			digest = ref; sub(/^[^@]*@sha256:/, "", digest)
			if (ref != "" && ref !~ /^localhost\// && (index(ref, "@sha256:") == 0 || !hexlen(digest, 64))) report("image not pinned by @sha256: digest")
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
