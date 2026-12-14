#!/usr/bin/env bash
# Prints the version a non-release build of this checkout reports, a SemVer:
#
#   <next patch of the latest server release>-snapshot+<12-char revision>[.dirty]
#
# for example 0.1.4-snapshot+4c21f38aaaa0 after server/v0.1.3, with .dirty
# appended to the build metadata when the working tree is modified (as Go's own
# vcs.modified counts it, untracked files included). The make targets,
# deploy/e2e.sh (through compose.yaml's build args) and release-archives.sh
# --snapshot pass it to the compiler as
#   -ldflags "-X github.com/d-bryan/vulnfeed/server/internal/buildinfo.version=..."
# so `vulnfeed version` never reports "(devel)". Only a release build
# (release-server.yml, release-images.sh) reports a bare X.Y.Z. Tilt's
# --from-source build does not call it: its context has no .git, so it reports
# the Dockerfile's default, 0.0.0-snapshot.
#
#   snapshot-version.sh               latest release from latest-version.sh
#   snapshot-version.sh --base V      V (X.Y.Z, a server/ or v prefix is dropped)
#                                     stands for the latest release
#
# It fails on a usage error, and when the latest release tag is a pre-release
# (server/v0.2.0-rc.1): the next patch of that is not defined, so pass --base,
# as release-archives.sh --snapshot also requires. With no release tag reachable (a shallow
# clone) the base is 0.0.0 and the result is 0.0.0-snapshot+<revision>, the
# fallback a plain `go build` reports; with no git repository there is no
# metadata either: 0.0.0-snapshot. Run it from server/.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)

base=""
case "${1:-}" in
'') ;;
--base)
	[ $# -eq 2 ] || {
		echo "usage: $0 [--base X.Y.Z]" >&2
		exit 2
	}
	base=$2
	base=${base#server/}
	base=${base#v}
	if ! [[ $base =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
		echo "snapshot-version: --base must be X.Y.Z, got '$2'" >&2
		exit 2
	fi
	;;
*)
	echo "usage: $0 [--base X.Y.Z]" >&2
	exit 2
	;;
esac

if [ -z "$base" ]; then
	base=$("$here/latest-version.sh" 2>/dev/null) || base=""
fi

if [ -n "$base" ] && ! [[ $base =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "snapshot-version: the latest release '$base' is a pre-release; pass --base X.Y.Z" >&2
	exit 2
fi
if [ -n "$base" ] && [[ $base =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
	# 10#: a patch such as 08 is decimal, not an invalid octal.
	version="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((10#${BASH_REMATCH[3]} + 1))-snapshot"
else
	version="0.0.0-snapshot"
fi

# Cut, not --short=12: git lengthens --short when 12 characters are ambiguous.
if revision=$(git rev-parse HEAD 2>/dev/null); then
	version="$version+${revision:0:12}"
	# git status errors (an unreadable index) count as modified: the safe side.
	if status=$(git status --porcelain 2>/dev/null) && [ -z "$status" ]; then :; else
		version="$version.dirty"
	fi
fi
echo "$version"
