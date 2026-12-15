#!/usr/bin/env bash
# Builds everything a release contains into dist/, from VERSION, and publishes
# nothing by itself:
#
#   scripts/package.sh                          a GoReleaser snapshot: nothing is
#                                               published, no image digests
#   scripts/package.sh --release --digests FILE the release stage's run: GoReleaser
#                                               creates the GitHub Release (it
#                                               needs GITHUB_TOKEN, which no other
#                                               command gets: release-token.sh),
#                                               and the charts name the image
#                                               digests of FILE (stage-charts.sh).
#                                               Refused outside GitHub Actions.
#
# In order: the SDK build and the Python wheel and sdist, the staging of each
# SDK and of the web client under build/package/, the server's licence files,
# the two charts, the release notes, then GoReleaser, which compiles the server
# and writes every archive and checksums.txt. GoReleaser does not copy its
# extra files into dist/, so the charts, CHANGELOG.md and release-notes.txt are
# copied there afterwards: dist/ is then the list of the release's assets, and
# scripts/check-package.sh holds it to section 8 of the design.
#
# Staging is git-ignored (build/, dist/), because GoReleaser refuses a changed
# working tree. A snapshot gets no GitHub token: it unsets the ones in the
# environment, so a snapshot can never publish. Run it from anywhere. Tools
# come from the mise pins when mise is installed (goreleaser from the root
# mise.toml, helm from deploy/mise.toml), else from PATH. bash 3.2 compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
# shellcheck source=release-token.sh
. "$here/release-token.sh"

die() {
	echo "package: $*" >&2
	exit 1
}
usage() {
	echo "usage: package.sh [--release --digests FILE]" >&2
	exit 2
}

release=0
digests=""
while [ $# -gt 0 ]; do
	case "$1" in
	--release) release=1 ;;
	--digests)
		[ $# -ge 2 ] || usage
		digests=$2
		shift
		;;
	*) usage ;;
	esac
	shift
done
if [ "$release" -eq 1 ] && [ -z "$digests" ]; then
	echo "package: --release needs --digests FILE: a release names the digests of the images it published" >&2
	exit 2
fi
# Publishing is the release workflow's alone: a run on a machine would upload
# to the real GitHub Release with whatever token the environment has.
if [ "$release" -eq 1 ] && [ "${GITHUB_ACTIONS:-}" != true ]; then
	echo "package: --release publishes, so it runs only in GitHub Actions (GITHUB_ACTIONS=true); use make package for a local run" >&2
	exit 2
fi
if [ "$release" -eq 0 ] && [ -n "$digests" ]; then
	echo "package: --digests is for --release only; a snapshot keeps the charts' references" >&2
	exit 2
fi
if [ "$release" -eq 1 ]; then
	take_release_token || {
		echo "package: --release needs GITHUB_TOKEN, with contents: write, for GoReleaser to create the GitHub Release" >&2
		exit 2
	}
fi

cd "$root"
VERSION=$(tr -d '[:space:]' <VERSION)
[[ $VERSION =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "VERSION must be X.Y.Z, got '$VERSION'"
export VERSION

# The binary reports the release version, or a snapshot's own.
if [ "$release" -eq 1 ]; then
	BINARY_VERSION=$VERSION
else
	BINARY_VERSION=$(cd server && scripts/snapshot-version.sh)
	[ -n "$BINARY_VERSION" ] || die "server/scripts/snapshot-version.sh printed nothing"
fi
export BINARY_VERSION
# Free GoReleaser cannot ignore tags by prefix, and a release commit has two
# (vX.Y.Z and sdk/go/vX.Y.Z), so it is told which one is current.
export GORELEASER_CURRENT_TAG="v$VERSION"

stage=build/package
rm -rf "$stage" dist
mkdir -p "$stage"

echo "package: SDK build and the Python wheel and sdist"
make -C sdk build package-python

# stage_tracked <directory> <destination>: the files git tracks in the
# directory, nothing generated or installed beside them.
stage_tracked() {
	mkdir -p "$2"
	git -C "$1" ls-files -z | tar -C "$1" --null -T - -cf - | tar -C "$2" -xf -
}

# stage_files <subdirectory> <destination> <files...>: copy into <destination>/<subdirectory>/
stage_files() {
	local into=$1 dest=$2
	shift 2
	[ $# -gt 0 ] || die "nothing to stage into $dest/$into"
	mkdir -p "$dest/$into"
	cp -R "$@" "$dest/$into/"
}

for lang in go java python typescript-fetch typescript-angular; do
	stage_tracked "sdk/$lang" "$stage/sdk-$lang"
done
stage_files dist "$stage/sdk-python" sdk/build/python-dist/*
# The library jar: not the sources, javadoc or test jars beside it.
set --
for jar in sdk/java/target/vulnfeed-sdk-*.jar; do
	case "$jar" in *-sources.jar | *-javadoc.jar | *-tests.jar) ;; *) set -- "$@" "$jar" ;; esac
done
stage_files dist "$stage/sdk-java" "$@"
stage_files . "$stage/sdk-typescript-fetch" sdk/typescript-fetch/dist
stage_files . "$stage/sdk-typescript-angular" sdk/typescript-angular/dist

echo "package: web client"
make -C web install build
stage_files . "$stage/client" web/dist
stage_files nginx "$stage/client" web/nginx/vulnfeed-client.conf.template web/nginx/default.conf

echo "package: server licences"
make -C server licences

echo "package: charts"
stage_charts=("$here/stage-charts.sh")
if [ "$release" -eq 1 ]; then
	stage_charts+=(--digests "$digests")
fi
"${stage_charts[@]}" "$stage/charts"

"$here/changelog-section.sh" "$VERSION" >"$stage/release-notes.txt"

echo "package: GoReleaser"
goreleaser=(goreleaser)
if command -v mise >/dev/null 2>&1; then
	goreleaser=(mise exec -- goreleaser)
fi
if [ "$release" -eq 1 ]; then
	with_release_token "${goreleaser[@]}" release --clean --release-notes "$stage/release-notes.txt"
else
	env -u GITHUB_TOKEN -u GH_TOKEN -u GITLAB_TOKEN -u GITEA_TOKEN \
		"${goreleaser[@]}" release --snapshot --clean --release-notes "$stage/release-notes.txt"
fi

cp "$stage"/charts/*.tgz "$stage/release-notes.txt" CHANGELOG.md dist/
echo "package: dist/ holds the assets of $VERSION"
