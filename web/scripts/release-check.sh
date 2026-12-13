#!/usr/bin/env bash
# release-check.sh <tag> [master-ref]: the release workflow's gate before it
# publishes anything. The tag must be vX.Y.Z, its commit must be on master
# (default origin/master, which a full-history checkout has), and the
# package.json on that commit must say version X.Y.Z. A tag that fails is never
# moved: cut the next patch version instead.
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
	echo "usage: release-check.sh <vX.Y.Z> [master-ref]" >&2
	exit 2
fi
tag=$1
master=${2:-origin/master}

if [[ ! $tag =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
	echo "release-check: $tag is not a vX.Y.Z release tag" >&2
	exit 1
fi
version=${tag#v}

if ! commit=$(git rev-parse -q --verify "refs/tags/$tag^{commit}"); then
	echo "release-check: no tag $tag in this repository" >&2
	exit 1
fi
if ! git merge-base --is-ancestor "$commit" "$master"; then
	echo "release-check: $tag ($commit) is not on $master. Push master first, then the tag." >&2
	exit 1
fi

got=$(git show "$commit:package.json" | node -e '
	let s = "";
	process.stdin.on("data", (d) => (s += d)).on("end", () => console.log(JSON.parse(s).version));')
if [[ $got != "$version" ]]; then
	echo "release-check: package.json on $tag says version $got, not $version" >&2
	exit 1
fi
echo "release-check: $tag ($commit) is on $master and package.json says $version"
