#!/usr/bin/env bash
# Prints the version (X.Y.Z, no prefix) of the latest release tag reachable
# from HEAD. There is one version and one tag, vX.Y.Z (ADR-M009). Older
# per-component tags (server/v0.1.4, sdk/v0.1.4, web/v0.1.0, charts/v0.3.0)
# and the Go module's sdk/go/vX.Y.Z tag stay in the repository, and a bare
# `git describe --tags` could return any of them, so only `v<digit>...` is
# matched. The server's own v0.1.x tags, from before the monorepo, are plain
# tags too and count until v0.4.0 exists.
#
#   latest-version.sh          latest tag reachable from HEAD
#   latest-version.sh --exact  only a tag that points at HEAD itself
#
# Exit 2 with a message when no matching tag is found.
set -euo pipefail

describe=(--tags --match 'v[0-9]*')
case "${1:-}" in
'') describe+=(--abbrev=0) ;;
--exact) describe+=(--exact-match) ;;
*)
	echo "usage: $0 [--exact]" >&2
	exit 2
	;;
esac

if ! tag=$(git describe "${describe[@]}" 2>/dev/null); then
	echo "latest-version: no release tag (vX.Y.Z) is reachable from HEAD${1:+ at HEAD}; a shallow clone has no tags" >&2
	exit 2
fi
echo "${tag#v}"
