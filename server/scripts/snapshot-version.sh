#!/usr/bin/env bash
# Prints the version a non-release build of this checkout reports, a SemVer:
#
#   <next patch of the latest server release>-snapshot+<12-char revision>[.dirty]
#
# for example 0.1.4-snapshot+4c21f38aaaa0 after server/v0.1.3, with .dirty
# appended to the build metadata when the working tree is modified (as Go's own
# vcs.modified counts it, untracked files included). The make targets, the
# Tilt build and release-archives.sh --snapshot pass it to the compiler as
#   -ldflags "-X github.com/d-bryan/vulnfeed/server/internal/buildinfo.version=..."
# so `vulnfeed version` never reports "(devel)". Only a release build
# (release-server.yml, release-images.sh) reports a bare X.Y.Z.
#
#   snapshot-version.sh               latest release from latest-version.sh
#   snapshot-version.sh --base V      V (X.Y.Z, a server/ or v prefix is dropped)
#                                     stands for the latest release
#
# It fails only on a usage error. With no release tag reachable (a shallow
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

if [ -n "$base" ] && [[ $base =~ ^([0-9]+)\.([0-9]+)\.([0-9]+) ]]; then
	version="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((BASH_REMATCH[3] + 1))-snapshot"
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
