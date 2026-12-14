#!/usr/bin/env bash
# Prints the version (X.Y.Z, no prefix) of the latest server release tag
# reachable from HEAD. The monorepo has one tag series per component
# (sdk/v0.1.4, web/v0.1.0, charts/v0.3.0), so a bare `git describe --tags`
# returns the nearest tag of any of them. The server's are `server/vX.Y.Z`,
# and the `vX.Y.Z` tags from before the monorepo, which stay valid history.
#
#   latest-version.sh          latest tag reachable from HEAD
#   latest-version.sh --exact  only a tag that points at HEAD itself
#
# Exit 2 with a message when no matching tag is found.
set -euo pipefail

describe=(--tags --match 'server/v[0-9]*' --match 'v[0-9]*')
case "${1:-}" in
'') describe+=(--abbrev=0) ;;
--exact) describe+=(--exact-match) ;;
*)
	echo "usage: $0 [--exact]" >&2
	exit 2
	;;
esac

if ! tag=$(git describe "${describe[@]}" 2>/dev/null); then
	echo "latest-version: no server tag (server/vX.Y.Z or vX.Y.Z) is reachable from HEAD${1:+ at HEAD}; a shallow clone has no tags" >&2
	exit 2
fi
tag=${tag#server/}
echo "${tag#v}"
