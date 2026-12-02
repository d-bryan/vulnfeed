#!/usr/bin/env bash
# The release job (release.yml, on a pushed vX.Y.Z tag): attach the packaged
# charts to a GitHub Release. It refuses unless
#   - TAG is vX.Y.Z and equals every chart's `version:` (the charts are
#     released together);
#   - the tagged commit is on master (RELEASE_BRANCH; origin/<branch>, or the
#     local branch when there is no remote);
#   - dist/ holds <name>-<version>.tgz for every chart (make release runs
#     make package first).
# Then: gh release create <tag> --verify-tag --title <tag> --generate-notes
# with the packages. It runs gh only on GitHub Actions (GITHUB_ACTIONS=true,
# ACT unset): anywhere else, under act, or with RELEASE_DRY_RUN=1 it prints
# that command instead, so a local `make release` can never publish.
#
# Env: TAG (required; github.ref_name), GH_TOKEN (for gh), RELEASE_BRANCH
# (default master).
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

cmd=(gh release create "$tag" --verify-tag --title "$tag" --generate-notes "${packages[@]}")
if [ "${GITHUB_ACTIONS:-}" != true ] || [ -n "${ACT:-}" ] || [ -n "${RELEASE_DRY_RUN:-}" ]; then
	why="RELEASE_DRY_RUN"
	if [ -n "${ACT:-}" ]; then why="under act"; fi
	if [ "${GITHUB_ACTIONS:-}" != true ]; then why="not on GitHub Actions"; fi
	echo "release: dry run ($why): ${cmd[*]}"
	exit 0
fi
"${cmd[@]}"
echo "release: $tag released with ${packages[*]}"
