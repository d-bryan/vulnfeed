#!/usr/bin/env bash
# Chart versions, on every branch and every run (a pull request, a push, a
# local run):
#   - the charts share one version (they are released together; scripts/
#     release.sh refuses a tag that isn't every chart's version);
#   - that version is the repository's release-please version for the charts:
#     every charts/*/Chart.yaml `version:` equals the `deploy` entry of
#     .release-please-manifest.json at the repository root;
#   - every `version:` line keeps its trailing `# x-release-please-version`
#     marker, which is how release-please's generic updater finds the line:
#     without it the next release would leave the chart behind.
#
# release-please owns the `version:` lines: its release pull request raises
# the manifest and every Chart.yaml together, so a feature branch never bumps
# them, and this check fails a hand edit that moves one without the other (or
# drops the marker, in the pull request that does it).
# There is no "raise the version when a chart changed" rule any more: the
# charts release when release-please's release pull request is merged.
#
# Env: REPO_ROOT (default: git's top level; where the manifest is).
set -euo pipefail

root=${REPO_ROOT:-$(git rev-parse --show-toplevel)}

# version <Chart.yaml>: its `version:`, with or without quotes or a trailing
# comment.
version() {
	sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$1"
}

versions=$(for f in charts/*/Chart.yaml; do
	printf '%s: %s\n' "$(dirname "$f")" "$(version "$f")"
done)
if [ "$(printf '%s\n' "$versions" | sed 's/^[^:]*: //' | sort -u | wc -l)" -gt 1 ]; then
	echo "version-check: the charts are versioned together, but their versions differ:" >&2
	printf '%s\n' "$versions" | sed 's/^/  /' >&2
	echo "version-check: release-please sets the same version in every charts/*/Chart.yaml; a hand edit must too" >&2
	exit 1
fi

manifest=$root/.release-please-manifest.json
if [ ! -f "$manifest" ]; then
	echo "version-check: $manifest not found (the release-please manifest holds the charts' version)" >&2
	exit 1
fi
want=$(jq -r '.deploy // empty' "$manifest")
if [ -z "$want" ]; then
	echo "version-check: $manifest has no \"deploy\" entry (the charts' release-please package)" >&2
	exit 1
fi

bad=0
for f in charts/*/Chart.yaml; do
	if ! grep -Eq '^version:[[:space:]]*[^#]*[[:space:]]#[[:space:]]*x-release-please-version[[:space:]]*$' "$f"; then
		echo "version-check: $f: the version: line has no trailing '# x-release-please-version' marker (release-please's updater needs it)" >&2
		bad=1
	fi
	have=$(version "$f")
	if [ "$have" != "$want" ]; then
		echo "version-check: $f has version ${have:-<none>}, but .release-please-manifest.json says deploy is $want" >&2
		bad=1
	fi
done
if [ "$bad" -ne 0 ]; then
	echo "version-check: don't edit a chart's version by hand, and keep the marker: release-please's release pull request raises the manifest and every Chart.yaml together" >&2
	exit 1
fi
echo "version-check: ok (every chart is $want, the manifest's deploy version)"
