#!/usr/bin/env bash
# Tag the Go module of an SDK release:
#
#   scripts/sdk-go-tag.sh <X.Y.Z> <commit sha>
#
# Go resolves the module at sdk/go/ by tags named sdk/go/vX.Y.Z, so each
# sdk/vX.Y.Z release gets one on the same commit. The tag is created through
# the API (no git push of tags). An existing tag on that commit is fine (a
# re-run); on another commit it is an error, and the tag is never moved.
# Env: REPO (owner/repo; default GITHUB_REPOSITORY) and GH_TOKEN (a token the
# sdk/go/v* tag ruleset lets create tags) for gh; SDK_GH=<cmd> replaces gh
# (tests). Exit 0 tagged or already there, 1 failed, 2 usage. bash 3.2
# compatible.
set -euo pipefail

usage() {
	echo "usage: sdk-go-tag.sh <X.Y.Z> <40-hex commit sha>" >&2
	exit 2
}
[ $# -eq 2 ] || usage
version=$1 sha=$2
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage
[[ $sha =~ ^[0-9a-f]{40}$ ]] || usage
repo=${REPO:-${GITHUB_REPOSITORY:-}}
[ -n "$repo" ] || {
	echo "sdk-go-tag: REPO (owner/repo) is not set" >&2
	exit 2
}
gh=${SDK_GH:-gh}

go_tag="sdk/go/v$version"
if existing=$($gh api "repos/$repo/git/ref/tags/$go_tag" --jq .object.sha 2>/dev/null); then
	if [ "$existing" = "$sha" ]; then
		echo "sdk-go-tag: $go_tag already on $sha"
		exit 0
	fi
	echo "sdk-go-tag: $go_tag exists on $existing, not on $sha (the sdk release commit)" >&2
	exit 1
fi
$gh api -X POST "repos/$repo/git/refs" -f ref="refs/tags/$go_tag" -f sha="$sha"
echo "sdk-go-tag: created $go_tag on $sha"
