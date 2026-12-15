#!/usr/bin/env bash
# The release gate: may this tag be published?
#
#   scripts/release-gate.sh <tag> <component>...
#
# <component>... is what the calling workflow releases (server, sdk, web,
# charts); the tag's prefix must be one of them. Refuses (exit 1) when:
#   - EVENT is workflow_dispatch and REF isn't refs/heads/master: a dispatch
#     runs the workflow file of the ref it was started on, so this stops a
#     release dispatched from a branch by mistake (a branch that edits this
#     check can drop it; the tag ruleset is what limits who can release);
#   - the tag isn't <component>/vX.Y.Z (strict semver, no leading zeros);
#   - refs/tags/<tag> doesn't exist, or its commit isn't on MASTER (default
#     origin/master). Never move a pushed tag: cut the next patch version;
#   - .release-please-manifest.json on that commit doesn't give the component
#     (charts: its package path, deploy) that version;
#   - web: web/scripts/release-check.sh <tag> MASTER fails (package.json);
#   - charts: a deploy/charts/*/Chart.yaml on that commit has another version.
# On success prints key=value lines for $GITHUB_OUTPUT: component, version,
# sha (the tagged commit), latest (the highest <component>/vX.Y.Z tag on
# MASTER), latest_in_minor (the highest in its X.Y), images (JSON, the
# images the component publishes). Everything else goes to stderr. Exit 0
# ok, 1 refused, 2 usage. bash 3.2 compatible.
set -euo pipefail

usage() {
	echo "usage: release-gate.sh <tag> <server|sdk|web|charts>..." >&2
	exit 2
}
refuse() {
	echo "release-gate: $*" >&2
	exit 1
}

[ $# -ge 2 ] || usage
tag=$1
shift
for c in "$@"; do
	case "$c" in server | sdk | web | charts) ;; *) usage ;; esac
done

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
master=${MASTER:-origin/master}

if [ "${EVENT:-}" = workflow_dispatch ] && [ "${REF:-}" != refs/heads/master ]; then
	refuse "a release is dispatched from master only, not ${REF:-an unknown ref}"
fi

semver='(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'
[[ $tag =~ ^(server|sdk|web|charts)/v($semver)$ ]] || refuse "$tag isn't <server|sdk|web|charts>/vX.Y.Z"
component=${BASH_REMATCH[1]} version=${BASH_REMATCH[2]}

allowed=0
for c in "$@"; do
	if [ "$c" = "$component" ]; then allowed=1; fi
done
[ "$allowed" -eq 1 ] || refuse "$tag is a $component release; this workflow releases $*"

sha=$(git rev-parse -q --verify "refs/tags/$tag^{commit}") || refuse "no tag $tag in this repository"
git rev-parse -q --verify "$master^{commit}" >/dev/null || refuse "no $master to check $tag against"
git merge-base --is-ancestor "$sha" "$master" ||
	refuse "$tag ($sha) is not on $master. Never move a pushed tag: cut the next patch version instead."

key=$component
if [ "$component" = charts ]; then key=deploy; fi
manifest=$(git show "$sha:.release-please-manifest.json" 2>/dev/null) || refuse "no .release-please-manifest.json on $tag"
# Compact or indented JSON: release-please may rewrite the file either way.
if ! pair=$(grep -oE "\"$key\"[[:space:]]*:[[:space:]]*\"[^\"]*\"" <<<"$manifest"); then pair=; fi
got=$(sed -nE '1s/.*:[[:space:]]*"([^"]*)"$/\1/p' <<<"$pair")
[ "$got" = "$version" ] || refuse ".release-please-manifest.json on $tag gives $key '$got', not $version"

if [ "$component" = web ]; then
	# Its success line would land in $GITHUB_OUTPUT, which takes key=value only.
	web/scripts/release-check.sh "$tag" "$master" >&2 || refuse "web/scripts/release-check.sh refused $tag"
fi
if [ "$component" = charts ]; then
	n=0
	while IFS= read -r f; do
		case "$f" in deploy/charts/*/Chart.yaml) ;; *) continue ;; esac
		case "${f#deploy/charts/}" in */*/*) continue ;; esac
		n=$((n + 1))
		have=$(git show "$sha:$f" | sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p')
		[ "$have" = "$version" ] || refuse "$f on $tag has version '$have', not $version"
	done < <(git ls-tree -r --name-only "$sha" -- deploy/charts)
	[ "$n" -gt 0 ] || refuse "no deploy/charts/*/Chart.yaml on $tag"
fi

# Only tags on master count: a tag pushed off master was never published, so
# it must not stop the newest release from pinning its images. Numeric
# comparison in awk: sort -V is not on macOS.
flags=$(git tag -l --merged "$master" "$component/v*" | awk -v p="$component/v" -v v="$version" '
	BEGIN { split(v, t, "."); latest = "true"; minor = "true" }
	index($0, p) == 1 {
		s = substr($0, length(p) + 1)
		if (s !~ /^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/) next
		split(s, o, ".")
		if (o[1] + 0 > t[1] + 0 || (o[1] + 0 == t[1] + 0 && (o[2] + 0 > t[2] + 0 || (o[2] + 0 == t[2] + 0 && o[3] + 0 > t[3] + 0)))) latest = "false"
		if (o[1] + 0 == t[1] + 0 && o[2] + 0 == t[2] + 0 && o[3] + 0 > t[3] + 0) minor = "false"
	}
	END { print "latest=" latest; print "latest_in_minor=" minor }')

case "$component" in
server) images='[{"name":"vulnfeed","target":"serve","context":"server","file":"server/Dockerfile"},{"name":"vulnfeed-ingest","target":"ingest","context":"server","file":"server/Dockerfile"}]' ;;
# The repository root: web/Dockerfile copies the workspace files and the SDK.
# web is its last stage, the one a build without a target makes.
web) images='[{"name":"vulnfeed-client","target":"web","context":".","file":"web/Dockerfile"}]' ;;
*) images='[]' ;;
esac

echo "release-gate: $tag ($sha) is on $master and its versions agree" >&2
echo "component=$component"
echo "version=$version"
echo "sha=$sha"
echo "$flags"
echo "images=$images"
