#!/usr/bin/env bash
# Builds the release archives and checksums.txt into dist/. Nothing is
# published: release-server.yml attaches the files to the GitHub release that
# release-please created. This replaces GoReleaser (D3: GoReleaser OSS rejects
# a `server/v*` tag, MR-SRV-P03) and keeps its output:
#
#   vulnfeed_<version>_<os>_<arch>.tar.gz   (.zip for windows)
#     LICENSE, README.md, licences/<module>/LICENSE..., vulnfeed (vulnfeed.exe)
#   checksums.txt                           SHA-256, `<sum>  <file>`, sorted
#
# for linux, darwin and windows on amd64 and arm64, built with CGO off,
# -trimpath and -s -w. `vulnfeed version` reports a SemVer set with -X (DEV-SRV-2:
# Go stamps no module version when go.mod is not at the repository root):
# exactly X.Y.Z for a release, and for a snapshot X.Y.Z-snapshot+<12-char
# revision>[.dirty] (snapshot-version.sh), where the archive name keeps
# X.Y.Z-snapshot, as GoReleaser named it.
#
#   release-archives.sh <version>               e.g. 0.1.4 (a server/v or v prefix is dropped)
#   release-archives.sh --snapshot [--base V]   <incpatch of V>-snapshot; V defaults to
#                                               the latest server tag (latest-version.sh)
#
# Options: --clean       remove DIST first (never "", "/" or ".")
#          --licences-dir DIR   use these licence files; default runs `make licences`
#                               and uses build/licences
# Environment: DIST (default dist), PLATFORMS (default: the six os/arch pairs,
# space-separated), SOURCE_DATE_EPOCH (file time; default the HEAD commit's).
# Run it from server/.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
dist=${DIST:-dist}
platforms=${PLATFORMS:-"linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"}
version_var=github.com/d-bryan/vulnfeed/server/internal/buildinfo.version
# SemVer 2.0.0 without build metadata: no leading zeros, no empty identifiers.
semver='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?$'

usage() {
	sed -n '/^#   release-archives/,/^# Run it/p' "$0" | sed 's/^# \{0,1\}//' >&2
	exit 2
}

version=""
snapshot=0
base=""
clean=0
licences=""
while [ $# -gt 0 ]; do
	case "$1" in
	--snapshot) snapshot=1 ;;
	--base)
		[ $# -ge 2 ] || usage
		base=$2
		shift
		;;
	--clean) clean=1 ;;
	--licences-dir)
		[ $# -ge 2 ] || usage
		licences=$2
		shift
		;;
	-h | --help) usage ;;
	-*)
		echo "release-archives: unknown option $1" >&2
		usage
		;;
	*)
		[ -z "$version" ] || usage
		version=$1
		;;
	esac
	shift
done

strip_prefix() {
	local v=${1#server/}
	echo "${v#v}"
}

if [ "$snapshot" -eq 1 ]; then
	[ -z "$version" ] || {
		echo "release-archives: --snapshot takes no version (use --base)" >&2
		usage
	}
	[ -n "$base" ] || base=$("$here/latest-version.sh")
	base=$(strip_prefix "$base")
	if ! [[ $base =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
		echo "release-archives: --base must be X.Y.Z, got '$base'" >&2
		exit 2
	fi
	# GoReleaser's `{{ incpatch .Version }}-snapshot`.
	version="${BASH_REMATCH[1]}.${BASH_REMATCH[2]}.$((10#${BASH_REMATCH[3]} + 1))-snapshot"
	# What the binary reports: the same, with the revision as build metadata.
	binary_version=$("$here/snapshot-version.sh" --base "$base")
else
	[ -n "$version" ] || usage
	[ -z "$base" ] || usage
	version=$(strip_prefix "$version")
	if ! [[ $version =~ $semver ]]; then
		echo "release-archives: version must be X.Y.Z, got '$version'" >&2
		exit 2
	fi
	binary_version=$version
fi

case "$dist" in
'' | / | .)
	echo "release-archives: refusing DIST='$dist'" >&2
	exit 2
	;;
esac
if [ "$clean" -eq 1 ]; then
	rm -rf "$dist"
elif [ -d "$dist" ] && [ -n "$(ls -A "$dist")" ]; then
	echo "release-archives: $dist is not empty (use --clean)" >&2
	exit 2
fi
mkdir -p "$dist"
dist=$(cd "$dist" && pwd)

if [ -z "$licences" ]; then
	make licences >&2
	licences=build/licences
fi
if [ ! -d "$licences" ]; then
	echo "release-archives: $licences is not a directory" >&2
	exit 2
fi
licences=$(cd "$licences" && pwd)

# File time inside the archives: the commit's, like GoReleaser's mod_timestamp,
# so two runs of one commit differ only in what the compiler stamps.
epoch=${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct)}
# touch -t wants [[CC]YY]MMDDhhmm[.SS] in local time, so touch runs with TZ=UTC
# like this stamp; GNU date reads @epoch, BSD date -r.
stamp=$(TZ=UTC date -d "@$epoch" +%Y%m%d%H%M.%S 2>/dev/null || TZ=UTC date -r "$epoch" +%Y%m%d%H%M.%S)

if command -v sha256sum >/dev/null 2>&1; then
	sha256() { sha256sum "$@"; }
else
	sha256() { shasum -a 256 "$@"; }
fi

# tar: GNU and bsdtar spell "owner 0" differently.
tar_version=$(tar --version 2>/dev/null) || tar_version=""
case "$tar_version" in
*"GNU tar"*) tar_owner=(--owner=0 --group=0 --numeric-owner) ;;
*) tar_owner=(--uid 0 --gid 0 --numeric-owner) ;;
esac

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

[ -n "${platforms// /}" ] || {
	echo "release-archives: PLATFORMS is empty" >&2
	exit 2
}
archives=()
for platform in $platforms; do
	os=${platform%/*}
	arch=${platform#*/}
	ext=tar.gz
	bin=vulnfeed
	if [ "$os" = windows ]; then
		ext=zip
		bin=vulnfeed.exe
	fi
	name="vulnfeed_${version}_${os}_${arch}"
	stage="$work/$name"
	mkdir -p "$stage"

	echo "==> $name.$ext" >&2
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X $version_var=$binary_version" -o "$stage/$bin" ./cmd/vulnfeed

	cp LICENSE README.md "$stage/"
	cp -R "$licences" "$stage/licences"
	chmod 0644 "$stage/LICENSE" "$stage/README.md"
	find "$stage/licences" -type d -exec chmod 0755 {} +
	find "$stage/licences" -type f -exec chmod 0444 {} +
	chmod 0755 "$stage/$bin"
	find "$stage" -exec env TZ=UTC touch -t "$stamp" {} +

	# The order GoReleaser wrote: LICENSE, README.md, licences/, the binary.
	(
		cd "$stage"
		{
			echo LICENSE
			echo README.md
			find licences -type f | LC_ALL=C sort
			echo "$bin"
		} >"$work/$name.list"
		if [ "$ext" = zip ]; then
			zip -X -q "$dist/$name.zip" -@ <"$work/$name.list"
		else
			# -T lists plain files only, so no directory entries: the same as GoReleaser.
			tar -cf - "${tar_owner[@]}" -T "$work/$name.list" | gzip -n >"$dist/$name.tar.gz"
		fi
	)
	archives+=("$name.$ext")
done

(
	cd "$dist"
	for f in $(printf '%s\n' "${archives[@]}" | LC_ALL=C sort); do
		sha256 "$f"
	done >checksums.txt
)
echo "==> $dist/checksums.txt" >&2
cat "$dist/checksums.txt"
