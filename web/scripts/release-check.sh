#!/usr/bin/env bash
# release-check.sh <web/vX.Y.Z> [master-ref]: the release workflow's gate
# before it publishes anything. The tag must be web/vX.Y.Z (release-please's
# tag for this component; the monorepo's other components have their own
# prefixes), its commit must be on master (default origin/master, which a
# full-history checkout has), and web/package.json on that commit must say
# version X.Y.Z. A tag that fails is never moved: cut the next patch version
# instead.
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
	echo "usage: release-check.sh <web/vX.Y.Z> [master-ref]" >&2
	exit 2
fi
tag=$1
master=${2:-origin/master}

if [[ ! $tag =~ ^web/v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
	echo "release-check: $tag is not a web/vX.Y.Z release tag" >&2
	exit 1
fi
# Strip the component prefix and the v: the version the package says.
version=${tag#web/v}

if ! commit=$(git rev-parse -q --verify "refs/tags/$tag^{commit}"); then
	echo "release-check: no tag $tag in this repository" >&2
	exit 1
fi
if ! git merge-base --is-ancestor "$commit" "$master"; then
	echo "release-check: $tag ($commit) is not on $master. Push master first, then the tag." >&2
	exit 1
fi

# git show reads the path from the repository root, whatever the directory.
got=$(git show "$commit:web/package.json" | node -e '
	let s = "";
	process.stdin.on("data", (d) => (s += d)).on("end", () => console.log(JSON.parse(s).version));')
if [[ $got != "$version" ]]; then
	echo "release-check: web/package.json on $tag says version $got, not $version" >&2
	exit 1
fi
echo "release-check: $tag ($commit) is on $master and web/package.json says $version"
