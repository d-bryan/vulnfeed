#!/usr/bin/env bash
# Chart versions. The charts share one version (they are released together),
# on every branch. And every pull request into master (every feature branch)
# must raise the `version:` of every chart whose packaged files changed since
# master (a change to the chart's unit tests, which aren't packaged, needs no
# bump; a new chart needs none). Anything else (a pull request into another
# branch, a push, a local run) is skipped.
#
# Env: BASE_REF (the pull request's base, from CI's env). Compares against
# origin/master, or master when there is no remote (local and act runs).
set -euo pipefail

# The charts are released together (one vX.Y.Z tag, scripts/release.sh), so
# they must share one version on every branch, or no tag could release them.
versions=$(for f in charts/*/Chart.yaml; do
	printf '%s: %s\n' "$(dirname "$f")" "$(sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$f")"
done)
if [ "$(printf '%s\n' "$versions" | sed 's/^[^:]*: //' | sort -u | wc -l)" -gt 1 ]; then
	echo "version-check: the charts are versioned together, but their versions differ:" >&2
	printf '%s\n' "$versions" | sed 's/^/  /' >&2
	echo "version-check: set the same version in every charts/*/Chart.yaml" >&2
	exit 1
fi

if [ "${BASE_REF:-}" != master ]; then
	echo "version-check: skipped (not a pull request into master)"
	exit 0
fi

base=origin/master
git rev-parse --verify -q "$base^{commit}" >/dev/null || base=master
git rev-parse --verify -q "$base^{commit}" >/dev/null || {
	echo "version-check: no master to compare with (fetch it: actions/checkout fetch-depth 0)" >&2
	exit 1
}

# version <rev> <chart dir>: the chart's version at rev ("" when absent).
# `rev:./path` is relative to the current directory, so it finds deploy/charts/*
# when run from deploy/ in the monorepo (`rev:path` would look at the repository
# root). The root path is the fallback for a base from before the charts moved
# under deploy/ (the standalone charts repository's layout).
version() {
	{ git show "$1:./$2/Chart.yaml" 2>/dev/null || git show "$1:$2/Chart.yaml" 2>/dev/null || true; } |
		sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p'
}

# newer <a> <b>: a > b, comparing X.Y.Z numerically (a pre-release suffix is
# ignored).
newer() {
	local IFS=.
	# shellcheck disable=SC2206 # splitting on . is the point
	local a=(${1%%-*}) b=(${2%%-*}) i
	for i in 0 1 2; do
		if [ "${a[i]:-0}" -gt "${b[i]:-0}" ]; then return 0; fi
		if [ "${a[i]:-0}" -lt "${b[i]:-0}" ]; then return 1; fi
	done
	return 1
}

bad=0
for dir in charts/*/; do
	dir=${dir%/}
	[ -f "$dir/Chart.yaml" ] || continue
	if git diff --quiet "$base"...HEAD -- "$dir" ":(exclude)$dir/tests"; then
		continue
	fi
	old=$(version "$base" "$dir")
	new=$(version HEAD "$dir")
	if [ -z "$old" ]; then
		echo "version-check: $dir is new ($new)"
		continue
	fi
	if newer "$new" "$old"; then
		echo "version-check: $dir $old -> $new"
	else
		echo "version-check: $dir changed since master but its version didn't go up ($old -> $new): bump version in $dir/Chart.yaml" >&2
		bad=1
	fi
done
[ "$bad" -eq 0 ] || exit 1
echo "version-check: ok"
