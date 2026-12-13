#!/usr/bin/env bash
# The release job (release.yml, on a pushed vX.Y.Z tag): push the packaged
# charts to an OCI registry, then attach them to a GitHub Release. It refuses
# unless
#   - TAG is vX.Y.Z and equals every chart's `version:` (the charts are
#     released together);
#   - the tagged commit is on master (RELEASE_BRANCH; origin/<branch>, or the
#     local branch when there is no remote);
#   - dist/ holds <name>-<version>.tgz for every chart (make release runs
#     make package first).
# Then: helm registry login (GH_TOKEN on stdin) and helm push of each package
# to CHART_OCI, then gh release create <tag> --verify-tag --title <tag>
# --generate-notes with the packages. The push goes first because it can be
# re-run for the same version, and gh release create can't. It runs helm and
# gh only on GitHub Actions (GITHUB_ACTIONS=true, ACT unset): anywhere else,
# under act, or with RELEASE_DRY_RUN=1 it prints those commands instead, so a
# local `make release` can never publish.
#
# Env: TAG (required; github.ref_name), GH_TOKEN (for gh and the registry
# login), GITHUB_ACTOR (the registry user), RELEASE_BRANCH (default master),
# CHART_OCI (default oci://ghcr.io/d-bryan/charts; each chart lands at
# <CHART_OCI>/<name>:<version>).
set -euo pipefail

tag=${TAG:-}
if [ -z "$tag" ]; then
	echo "usage: TAG=vX.Y.Z release.sh" >&2
	exit 2
fi
if ! [[ $tag =~ ^v([0-9]+\.[0-9]+\.[0-9]+)$ ]]; then
	echo "release: tag $tag isn't vX.Y.Z" >&2
	exit 1
fi
version=${BASH_REMATCH[1]}
branch=${RELEASE_BRANCH:-master}

bad=0
packages=()
for chart in charts/*/Chart.yaml; do
	name=$(sed -nE 's/^name:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$chart")
	have=$(sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$chart")
	if [ "$have" != "$version" ]; then
		echo "release: $chart has version $have, not $version (the tag)" >&2
		bad=1
	fi
	pkg="dist/$name-$version.tgz"
	if [ ! -f "$pkg" ]; then
		echo "release: $pkg is missing (make package)" >&2
		bad=1
	fi
	packages+=("$pkg")
done

ref=origin/$branch
git rev-parse --verify -q "$ref^{commit}" >/dev/null || ref=$branch
if ! git merge-base --is-ancestor HEAD "$ref" 2>/dev/null; then
	echo "release: the tagged commit $(git rev-parse --short HEAD) is not on $branch" >&2
	bad=1
fi
[ "$bad" -eq 0 ] || exit 1

oci=${CHART_OCI:-oci://ghcr.io/d-bryan/charts}
host=${oci#oci://}
host=${host%%/*}
cmd=(gh release create "$tag" --verify-tag --title "$tag" --generate-notes "${packages[@]}")
if [ "${GITHUB_ACTIONS:-}" != true ] || [ -n "${ACT:-}" ] || [ -n "${RELEASE_DRY_RUN:-}" ]; then
	why="RELEASE_DRY_RUN"
	if [ -n "${ACT:-}" ]; then why="under act"; fi
	if [ "${GITHUB_ACTIONS:-}" != true ]; then why="not on GitHub Actions"; fi
	echo "release: dry run ($why): helm registry login $host --username <actor> --password-stdin"
	for pkg in "${packages[@]}"; do
		echo "release: dry run ($why): helm push $pkg $oci"
	done
	echo "release: dry run ($why): ${cmd[*]}"
	exit 0
fi

if [ -z "${GH_TOKEN:-}" ] || [ -z "${GITHUB_ACTOR:-}" ]; then
	echo "release: GH_TOKEN and GITHUB_ACTOR must be set (the registry login and gh)" >&2
	exit 1
fi
# The token goes in on stdin, never as an argument.
printf '%s\n' "$GH_TOKEN" | helm registry login "$host" --username "$GITHUB_ACTOR" --password-stdin
for pkg in "${packages[@]}"; do
	helm push "$pkg" "$oci"
done
"${cmd[@]}"
echo "release: $tag released with ${packages[*]}, and pushed to $oci"
