#!/usr/bin/env bash
# Checks a finished dist/ against section 8 of the release design:
#
#   scripts/check-package.sh [--release] DIST
#
# DIST must hold exactly the release's files for the version in VERSION at its
# top level (the server archives, the SDK and web archives in both formats,
# the two charts, checksums.txt, CHANGELOG.md and release-notes.txt), besides
# GoReleaser's own working output, which is ignored by exact name. Then:
# checksums.txt verifies and names every archive and chart, each server
# archive holds LICENSE, README.md, licences/ and the binary, and each other
# archive holds one top directory with what its package needs, the same in
# both formats. Each server binary is for the platform in its archive's name
# (read from the executable's header), and in a tar.gz it is executable and
# carries the commit's timestamp (.goreleaser.yaml mod_timestamp). The binary
# of the host platform is run: `vulnfeed version` must report what
# package.sh linked into it. --release says the dist is a release's, so
# exactly X.Y.Z; without it the dist is a snapshot's, so the version that
# server/scripts/snapshot-version.sh prints for this checkout, with or
# without .dirty. This is a check of a build, not a *.test.sh, so the root
# test loop skips it (scripts/check-package.test.sh tests it); `make package`
# leaves the dist/ it takes.
# Exit 0 when all hold, 1 listing every failure, 2 on a usage error. bash 3.2
# compatible; macOS and Ubuntu tools.
set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)

release=0
if [ "${1:-}" = --release ]; then
	release=1
	shift
fi
[ $# -eq 1 ] && [ -d "$1" ] || {
	echo "usage: check-package.sh [--release] DIST" >&2
	exit 2
}
dist=$1
version=$(tr -d '[:space:]' <"$root/VERSION")
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
	echo "check-package: VERSION must be X.Y.Z, got '$version'" >&2
	exit 2
}

fail=0
bad() {
	echo "FAIL $*"
	fail=1
}

# What GoReleaser leaves in dist/ beside the assets: its metadata, the
# resolved configuration and one build directory per platform.
goreleaser_output=(artifacts.json config.yaml metadata.json
	vulnfeed_linux_amd64_v1 vulnfeed_linux_arm64_v8.0
	vulnfeed_darwin_amd64_v1 vulnfeed_darwin_arm64_v8.0
	vulnfeed_windows_amd64_v1 vulnfeed_windows_arm64_v8.0)

server_archives=()
for platform in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64; do
	server_archives+=("vulnfeed_${version}_$platform.tar.gz")
done
for platform in windows_amd64 windows_arm64; do
	server_archives+=("vulnfeed_${version}_$platform.zip")
done

packages=(sdk-go sdk-java sdk-python sdk-typescript-fetch sdk-typescript-angular client)
other_archives=()
for p in "${packages[@]}"; do
	other_archives+=("vulnfeed-${p}_$version.tar.gz" "vulnfeed-${p}_$version.zip")
done
charts=("vulnfeed-$version.tgz" "vulnfeed-client-$version.tgz")
text=(checksums.txt CHANGELOG.md release-notes.txt)

expected=$(printf '%s\n' "${server_archives[@]}" "${other_archives[@]}" "${charts[@]}" "${text[@]}" | sort)
summed=$(printf '%s\n' "${server_archives[@]}" "${other_archives[@]}" "${charts[@]}" | sort)

# The files at the top of dist/, less GoReleaser's output.
actual=$(find "$dist" -mindepth 1 -maxdepth 1 | sed 's|.*/||' | sort)
for name in "${goreleaser_output[@]}"; do
	actual=$(printf '%s\n' "$actual" | grep -vxF -- "$name")
done
actual=$(printf '%s\n' "$actual" | sed '/^$/d')

missing=$(comm -23 <(printf '%s\n' "$expected") <(printf '%s\n' "$actual"))
unexpected=$(comm -13 <(printf '%s\n' "$expected") <(printf '%s\n' "$actual"))
[ -z "$missing" ] || bad "missing from $dist: $(printf '%s' "$missing" | tr '\n' ' ')"
[ -z "$unexpected" ] || bad "not part of a release, in $dist: $(printf '%s' "$unexpected" | tr '\n' ' ')"
while read -r name; do
	[ -e "$dist/$name" ] || continue
	[ -f "$dist/$name" ] && [ -s "$dist/$name" ] || bad "$name is not a non-empty file"
done <<<"$expected"

# checksums.txt: every line verifies, and the names are exactly the archives
# and the charts.
if [ -s "$dist/checksums.txt" ]; then
	if command -v sha256sum >/dev/null 2>&1; then
		verify=(sha256sum -c --quiet checksums.txt)
	else
		verify=(shasum -a 256 -c --quiet checksums.txt)
	fi
	(cd "$dist" && "${verify[@]}" >/dev/null 2>&1) || bad "checksums.txt does not verify"
	covered=$(awk '{ print $2 }' "$dist/checksums.txt" | sort)
	[ "$covered" = "$summed" ] || bad "checksums.txt names $(printf '%s' "$covered" | tr '\n' ' '), want the archives and charts"
fi

# list_archive <file>: the files in it, one per line, sorted.
list_archive() {
	case "$1" in
	*.zip) unzip -Z1 "$1" ;;
	*) tar -tzf "$1" ;;
	esac | sed '/\/$/d' | sort
}

# hex <file> <offset> <count>: that many bytes of the file as lowercase hex.
hex() { od -An -tx1 -v -j "$2" -N "$3" "$1" 2>/dev/null | tr -d ' \n'; }

# platform_of <executable>: <os>_<arch> from the file's own header, or
# "unknown". Only the two architectures a release builds are told apart.
platform_of() {
	local f=$1 h off
	case $(hex "$f" 0 4) in
	7f454c46) # ELF, e_machine at 18, little endian
		case $(hex "$f" 18 2) in 3e00) echo linux_amd64 ;; b700) echo linux_arm64 ;; *) echo unknown ;; esac
		;;
	cffaedfe) # 64-bit Mach-O, cputype at 4, little endian
		case $(hex "$f" 4 4) in 07000001) echo darwin_amd64 ;; 0c000001) echo darwin_arm64 ;; *) echo unknown ;; esac
		;;
	4d5a*) # PE: the offset of the "PE" signature is at 60, the machine follows it
		h=$(hex "$f" 60 4)
		[ ${#h} -eq 8 ] || {
			echo unknown
			return
		}
		off=$((16#${h:6:2}${h:4:2}${h:2:2}${h:0:2}))
		[ "$(hex "$f" "$off" 4)" = 50450000 ] || {
			echo unknown
			return
		}
		case $(hex "$f" $((off + 4)) 2) in 6486) echo windows_amd64 ;; 64aa) echo windows_arm64 ;; *) echo unknown ;; esac
		;;
	*) echo unknown ;;
	esac
}

# mtime <file>: seconds since the epoch; GNU stat takes -c, BSD stat does not.
mtime() { stat -c %Y "$1" 2>/dev/null || stat -f %m "$1"; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The host platform's binary is the one run. An unknown host is an error: a
# release check that quietly skips the run checks nothing.
case "$(uname -s)_$(uname -m)" in
Linux_x86_64) host=linux_amd64 ;;
Linux_aarch64 | Linux_arm64) host=linux_arm64 ;;
Darwin_x86_64) host=darwin_amd64 ;;
Darwin_arm64) host=darwin_arm64 ;;
*)
	host=""
	bad "this host ($(uname -s) $(uname -m)) is none of the platforms the server is built for, so its binary cannot be run"
	;;
esac

# What `vulnfeed version` must report, worked out from this checkout and
# VERSION, never from a binary: exactly X.Y.Z in a release, and for a
# snapshot what snapshot-version.sh prints, with or without .dirty.
want_version=$version
if [ "$release" -eq 0 ]; then
	want_version=$(cd "$root/server" && scripts/snapshot-version.sh 2>/dev/null) || want_version=""
	want_version=${want_version%.dirty}
	[ -n "$want_version" ] || bad "server/scripts/snapshot-version.sh printed no snapshot version"
fi
commit_time=$(git -C "$root" log -1 --format=%ct 2>/dev/null)
[[ $commit_time =~ ^[0-9]+$ ]] || bad "cannot read the commit timestamp of HEAD"

for name in "${server_archives[@]}"; do
	[ -f "$dist/$name" ] || continue
	files=$(list_archive "$dist/$name") || {
		bad "$name cannot be read"
		continue
	}
	case "$name" in *windows*) binary=vulnfeed.exe ;; *) binary=vulnfeed ;; esac
	for want in LICENSE README.md "$binary"; do
		grep -qxF -- "$want" <<<"$files" || bad "$name lacks $want"
	done
	grep -q '^licences/.' <<<"$files" || bad "$name lacks licences/"

	# The binary itself.
	platform=${name#vulnfeed_"${version}"_}
	platform=${platform%.tar.gz}
	platform=${platform%.zip}
	out=$work/$platform
	mkdir "$out"
	case "$name" in
	*.zip) unzip -q "$dist/$name" -d "$out" 2>/dev/null ;;
	*) tar -xzf "$dist/$name" -C "$out" 2>/dev/null ;;
	esac || {
		bad "$name cannot be unpacked"
		continue
	}
	[ -f "$out/$binary" ] || continue
	found=$(platform_of "$out/$binary")
	[ "$found" = "$platform" ] || bad "$name: the binary is for $found, not $platform"
	case "$name" in
	*.tar.gz)
		[ -x "$out/$binary" ] || bad "$name: the binary is not executable"
		[ "$(mtime "$out/$binary")" = "$commit_time" ] || bad "$name: the binary's time is not the commit's ($commit_time)"
		;;
	esac
	if [ "$platform" = "$host" ]; then
		reported=$("$out/$binary" version 2>&1) || {
			bad "$name: the binary does not run (version)"
			continue
		}
		reported=$(printf '%s\n' "$reported" | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')
		if [ "$release" -eq 1 ]; then
			[ "$reported" = "$want_version" ] || bad "$name: the binary reports '$reported', a release reports exactly $want_version"
		else
			[ "$reported" = "$want_version" ] || [ "$reported" = "$want_version.dirty" ] ||
				bad "$name: the binary reports '$reported', a snapshot reports ${want_version}[.dirty]"
		fi
	fi
done

# has <archive name> <listing> <regex> <what>
has() {
	grep -Eq -- "$3" <<<"$2" || bad "$1 lacks $4"
}
for p in "${packages[@]}"; do
	stem=vulnfeed-${p}_$version
	tgz=$dist/$stem.tar.gz
	zipfile=$dist/$stem.zip
	[ -f "$tgz" ] && [ -f "$zipfile" ] || continue
	a=$(list_archive "$tgz") || {
		bad "$stem.tar.gz cannot be read"
		continue
	}
	b=$(list_archive "$zipfile") || {
		bad "$stem.zip cannot be read"
		continue
	}
	[ "$a" = "$b" ] || bad "$stem: the tar.gz and the zip hold different files"
	[ -n "$a" ] || {
		bad "$stem is empty"
		continue
	}
	if grep -qv "^$stem/" <<<"$a"; then
		bad "$stem: files outside the one top directory $stem/"
	fi
	case "$p" in
	sdk-go) has "$stem" "$a" "^$stem/go\.mod\$" "go.mod" ;;
	sdk-java)
		has "$stem" "$a" "^$stem/pom\.xml\$" "pom.xml"
		has "$stem" "$a" "^$stem/dist/vulnfeed-sdk-[^/]*\.jar\$" "the jar in dist/"
		;;
	sdk-python)
		has "$stem" "$a" "^$stem/pyproject\.toml\$" "pyproject.toml"
		has "$stem" "$a" "^$stem/dist/[^/]*\.whl\$" "the wheel in dist/"
		has "$stem" "$a" "^$stem/dist/[^/]*\.tar\.gz\$" "the sdist in dist/"
		;;
	sdk-typescript-fetch | sdk-typescript-angular)
		has "$stem" "$a" "^$stem/package\.json\$" "package.json"
		has "$stem" "$a" "^$stem/dist/." "the built dist/"
		;;
	client)
		has "$stem" "$a" "^$stem/dist/index\.html\$" "dist/index.html"
		has "$stem" "$a" "^$stem/nginx/vulnfeed-client\.conf\.template\$" "the nginx template"
		;;
	esac
done

if [ "$fail" -eq 0 ]; then
	echo "ok   $dist holds the $(printf '%s\n' "$expected" | wc -l | tr -d ' ') files of release $version"
fi
exit $fail
