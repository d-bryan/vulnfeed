#!/usr/bin/env bash
# "Pin everything" (CLAUDE.md), checked line by line:
#   - uses: an action by a 40-hex commit SHA (local ./ actions are exempt);
#   - runs-on: never a *-latest runner;
#   - image: (and kindest/node) references carry @sha256:, except local
#     images named localhost/<name>:<tag> (Tilt-built or loaded);
#   - no :latest tag anywhere.
# One exception, from scripts/version-files.sh (design section 6): the images
# this repository publishes, vulnfeed, vulnfeed-ingest and vulnfeed-client of
# ghcr.io/d-bryan, may be named by exactly the tag in the root VERSION file and
# no digest, because the digest does not exist before the release builds the
# image. Any other tag, a suffix, another image (vulnfeed-data included),
# registry or owner still needs its digest. VERSION is found from this
# script's own location, so the check gives the same answer from any directory
# and for files of any directory; without the repository's scripts there is no
# exception.
# Comments are ignored. Each finding names file:line.
#
# Compose files write images as variables. When the whole reference is one
# variable: for ${NAME:-default} and ${NAME-default} the rules apply to the
# default; ${NAME:?message} or ${NAME?message} (required, no default) reports
# nothing: the value is supplied by the caller (for example a test script that
# reads it from a lock file) and checked there, so there is no literal to
# check here. A bare ${NAME}, a variable mixed with other text or with a
# second variable, and any other form are checked as written, so they are
# reported unless the text itself carries the @sha256: digest.
#
#   pin-check.sh [file...]
# Default files, from the component directory (deploy/): the workflows in the
# repository root's .github/workflows that hold the charts' jobs (ci.yml and
# release-charts.yml), the kind config, every values file and
# the compose files. The repository-wide pin check passes other files too
# (other components' workflows and compose files).
# Exit 0 when pinned, 1 with findings, 2 when a named file doesn't exist.
set -euo pipefail
shopt -s nullglob

# The exact references the exception allows, separated by spaces.
allowed=""
versions=$(dirname "$0")/../../scripts/version-files.sh
if [ -f "$versions" ]; then
	# shellcheck source=../../scripts/version-files.sh
	. "$versions"
	allowed=$(version_image_refs)
fi

if [ $# -eq 0 ]; then
	top=$(git rev-parse --show-toplevel)
	set -- "$top/.github/workflows/ci.yml" \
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
	out=$(awk -v file="$f" -v allowed="$allowed" '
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
		# released(ref): ref is exactly one of the references in `allowed`. A value
		# with whitespace is never one: "A B" would match two neighbours in the
		# list as a substring.
		function released(ref) { return ref != "" && ref !~ /[ \t]/ && index(" " allowed " ", " " ref " ") > 0 }
		# resolve(ref): the reference to check; sets `required` when the value is
		# supplied elsewhere. A reference that is exactly one variable,
		# ${NAME<op>...} with no other $ or } inside, gives: the default for
		# ${NAME:-default} and ${NAME-default}; nothing to check (required = 1)
		# for ${NAME:?msg} and ${NAME?msg}. A bare ${NAME}, a variable mixed
		# with other text or another variable (${A:?}:${B:-1.0},
		# ${A-localhost/}evil:1) and any other form come back as written, so
		# the digest rule applies to the whole text. No {n} intervals (mawk).
		function resolve(ref,   body, rest) {
			required = 0
			if (substr(ref, 1, 2) != "${" || substr(ref, length(ref)) != "}") return ref
			body = substr(ref, 3, length(ref) - 3)
			if (index(body, "$") > 0 || index(body, "}") > 0) return ref
			if (!match(body, /^[A-Za-z_][A-Za-z0-9_]*/)) return ref
			rest = substr(body, RLENGTH + 1)
			if (substr(rest, 1, 2) == ":-") return substr(rest, 3)
			if (substr(rest, 1, 1) == "-") return substr(rest, 2)
			if (substr(rest, 1, 2) == ":?" || substr(rest, 1, 1) == "?") {
				required = 1
				return ref
			}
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
			if (!required && ref != "" && ref !~ /^localhost\// && !released(ref) && (index(ref, "@sha256:") == 0 || !hexlen(digest, 64))) report("image not pinned by @sha256: digest")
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
