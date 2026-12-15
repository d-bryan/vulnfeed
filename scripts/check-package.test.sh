#!/usr/bin/env bash
# Tests for scripts/check-package.sh on a stub dist/ built here, with no
# GoReleaser: the files a release holds, the server binaries as headers only
# (one per platform) and, for the host platform, a real executable that is
# built from a one-file Go program and reports the version it is given. The
# cases are the ones that matter for the binary: the right version passes, a
# wrong one, a binary that does not run, one for another platform, one that is
# not executable, one with the wrong time and a missing archive fail, and an
# unknown host is an error. Needs go (the repo job of ci.yml has it). bash 3.2
# compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
script=${CHECK_PACKAGE:-$here/check-package.sh}
version=$(tr -d '[:space:]' <"$root/VERSION")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

command -v go >/dev/null 2>&1 || {
	echo "FAIL this test builds a host binary and needs go on PATH"
	exit 1
}
commit_time=$(git -C "$root" log -1 --format=%ct)
snapshot=$(cd "$root/server" && scripts/snapshot-version.sh)
snapshot=${snapshot%.dirty}

case "$(uname -s)_$(uname -m)" in
Linux_x86_64) host=linux_amd64 ;;
Linux_aarch64 | Linux_arm64) host=linux_arm64 ;;
Darwin_x86_64) host=darwin_amd64 ;;
Darwin_arm64) host=darwin_arm64 ;;
*)
	echo "FAIL the host $(uname -s) $(uname -m) is not one the server is built for"
	exit 1
	;;
esac

# header <platform>: the first bytes of a binary for that platform, enough for
# the check to tell the platform and for nothing to run.
header() {
	case $1 in
	linux_amd64)
		printf '\177ELF'
		head -c 14 /dev/zero
		printf '\076\000'
		;;
	linux_arm64)
		printf '\177ELF'
		head -c 14 /dev/zero
		printf '\267\000'
		;;
	darwin_amd64) printf '\317\372\355\376\007\000\000\001' ;;
	darwin_arm64) printf '\317\372\355\376\014\000\000\001' ;;
	windows_amd64)
		printf 'MZ'
		head -c 58 /dev/zero
		printf '\100\000\000\000'
		printf 'PE\000\000\144\206'
		;;
	windows_arm64)
		printf 'MZ'
		head -c 58 /dev/zero
		printf '\100\000\000\000'
		printf 'PE\000\000\144\252'
		;;
	esac
	head -c 64 /dev/zero
}

settime() { perl -e 'utime $ARGV[1], $ARGV[1], $ARGV[0]' "$1" "$2"; }

# A Go program that reports the version it was built with, as vulnfeed does.
cat >"$tmp/stub.go" <<'EOF'
package main

import "fmt"

var version = "unset"

func main() { fmt.Printf("{\"version\":%q,\"revision\":\"stub\"}\n", version) }
EOF
# host_binary <version> <out>
host_binary() {
	go build -ldflags "-X main.version=$1" -o "$2" "$tmp/stub.go" || {
		echo "FAIL go build of the stub binary"
		exit 1
	}
}

# server_archive <dist> <platform> <binary file> [time]: the archive for the
# platform around the given binary, whose time is the commit's unless given.
server_archive() {
	local dist=$1 platform=$2 bin=$3 time=${4:-$commit_time} d name exe
	d=$tmp/stage/$platform
	rm -rf "$d"
	mkdir -p "$d/licences"
	echo licence >"$d/LICENSE"
	echo readme >"$d/README.md"
	echo mod >"$d/licences/modules.txt"
	exe=vulnfeed
	case $platform in windows*) exe=vulnfeed.exe ;; esac
	cp "$bin" "$d/$exe"
	settime "$d/$exe" "$time"
	name=vulnfeed_${version}_$platform
	case $platform in
	windows*)
		rm -f "$dist/$name.zip"
		(cd "$d" && zip -q -r "$dist/$name.zip" LICENSE README.md licences "$exe")
		;;
	*)
		rm -f "$dist/$name.tar.gz"
		tar -czf "$dist/$name.tar.gz" -C "$d" LICENSE README.md licences "$exe"
		;;
	esac
}

# a package in both formats, one top directory named like the archive.
package() {
	local dist=$1 p=$2 stem d f
	stem=vulnfeed-${p}_$version
	d=$tmp/pkg/$stem
	rm -rf "$tmp/pkg"
	mkdir -p "$d"
	case $p in
	sdk-go) echo m >"$d/go.mod" ;;
	sdk-java)
		echo m >"$d/pom.xml"
		mkdir "$d/dist"
		echo j >"$d/dist/vulnfeed-sdk-1.jar"
		;;
	sdk-python)
		echo m >"$d/pyproject.toml"
		mkdir "$d/dist"
		echo w >"$d/dist/a.whl"
		echo s >"$d/dist/a.tar.gz"
		;;
	sdk-typescript-*)
		echo m >"$d/package.json"
		mkdir "$d/dist"
		echo j >"$d/dist/index.js"
		;;
	client)
		mkdir -p "$d/dist" "$d/nginx"
		echo h >"$d/dist/index.html"
		echo n >"$d/nginx/vulnfeed-client.conf.template"
		;;
	esac
	f=$(cd "$tmp/pkg" && pwd)
	tar -czf "$dist/$stem.tar.gz" -C "$f" "$stem"
	(cd "$f" && zip -q -r "$dist/$stem.zip" "$stem")
}

checksums() {
	local dist=$1
	(
		cd "$dist" || exit 1
		rm -f checksums.txt
		for f in vulnfeed_* vulnfeed-*; do
			echo "$f"
		done | sort | while read -r f; do
			if command -v sha256sum >/dev/null 2>&1; then sha256sum "$f"; else shasum -a 256 "$f"; fi
		done >checksums.txt
	)
}

# Every binary but the host's is a header; the host's is the one built here.
host_binary "$version" "$tmp/host-release"
host_binary "$snapshot" "$tmp/host-snapshot"
host_binary "$snapshot.dirty" "$tmp/host-snapshot-dirty"
host_binary "9.9.9" "$tmp/host-wrong"
for p in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64 windows_amd64 windows_arm64; do
	header "$p" >"$tmp/h-$p"
	chmod +x "$tmp/h-$p"
done

# fresh <name> <host binary>: a complete dist in $tmp/<name>.
fresh() {
	local d=$tmp/$1 p
	mkdir -p "$d"
	for p in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64 windows_amd64 windows_arm64; do
		if [ "$p" = "$host" ]; then server_archive "$d" "$p" "$2"; else server_archive "$d" "$p" "$tmp/h-$p"; fi
	done
	for p in sdk-go sdk-java sdk-python sdk-typescript-fetch sdk-typescript-angular client; do
		package "$d" "$p"
	done
	echo chart >"$d/vulnfeed-$version.tgz"
	echo chart >"$d/vulnfeed-client-$version.tgz"
	echo changes >"$d/CHANGELOG.md"
	echo notes >"$d/release-notes.txt"
	checksums "$d"
	echo "$d"
}

# run <name> <args...>: sets out and rc.
run() {
	out=$(bash "$script" "$@" 2>&1)
	rc=$?
}

# passes <description> <args...>
passes() {
	local desc=$1
	shift
	run "$@"
	if [ "$rc" -eq 0 ]; then
		echo "ok   $desc"
	else
		echo "FAIL $desc: exit $rc"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}

# fails <description> <message fragment> <args...>
fails() {
	local desc=$1 frag=$2
	shift 2
	run "$@"
	if [ "$rc" -ne 1 ]; then
		echo "FAIL $desc: exit $rc, want 1"
	elif ! grep -qF -- "$frag" <<<"$out"; then
		echo "FAIL $desc: the output lacks '$frag'"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

# A release's dist, reporting exactly X.Y.Z.
d=$(fresh release "$tmp/host-release")
passes "a release dist whose host binary reports exactly $version" --release "$d"
fails "the same dist, checked as a snapshot, fails: X.Y.Z is not a snapshot version" "a snapshot reports" "$d"

# A snapshot's dist.
d=$(fresh snapshot "$tmp/host-snapshot")
passes "a snapshot dist whose host binary reports $snapshot" "$d"
d2=$(fresh snapshot-dirty "$tmp/host-snapshot-dirty")
passes "a snapshot with .dirty on the version" "$d2"
fails "the snapshot, checked as a release, fails" "a release reports exactly $version" --release "$d"

# A wrong version.
d=$(fresh wrong "$tmp/host-wrong")
fails "a binary that reports another version fails (release)" "reports '9.9.9'" --release "$d"
fails "and (snapshot)" "reports '9.9.9'" "$d"

# A binary that does not run: the right header and nothing behind it.
d=$(fresh norun "$tmp/h-$host")
fails "a host binary that does not run fails" "does not run" --release "$d"

# A binary for another platform than its archive's name says.
other=linux_amd64
[ "$host" = linux_amd64 ] && other=darwin_arm64
d=$(fresh wrongplatform "$tmp/host-release")
server_archive "$d" "$other" "$tmp/h-$host"
checksums "$d"
fails "a binary built for another platform fails" "the binary is for $host, not $other" --release "$d"

# Not executable, and the wrong time.
chmod -x "$tmp/host-release"
d=$(fresh noexec "$tmp/host-release")
chmod +x "$tmp/host-release"
fails "a binary that is not executable fails" "is not executable" --release "$d"
d=$(fresh oldtime "$tmp/host-release")
server_archive "$d" "$host" "$tmp/host-release" 1000000000
checksums "$d"
fails "a binary with another time than the commit's fails" "not the commit's" --release "$d"

# A missing archive.
d=$(fresh missing "$tmp/host-release")
rm "$d/vulnfeed_${version}_$host.tar.gz"
fails "a missing host archive fails" "missing from" --release "$d"
d=$(fresh missing-other "$tmp/host-release")
rm "$d/vulnfeed_${version}_windows_arm64.zip"
fails "a missing archive of another platform fails" "vulnfeed_${version}_windows_arm64.zip" --release "$d"

# An unknown host is an error, not a skip: a uname that names a platform the
# server is not built for.
mkdir "$tmp/fakebin"
printf '#!/bin/sh\necho Plan9\n' >"$tmp/fakebin/uname"
chmod +x "$tmp/fakebin/uname"
d=$(fresh release "$tmp/host-release")
out=$(PATH="$tmp/fakebin:$PATH" bash "$script" --release "$d" 2>&1)
rc=$?
if [ "$rc" -eq 1 ] && grep -qF "none of the platforms" <<<"$out"; then
	echo "ok   an unknown host platform is an error"
else
	echo "FAIL an unknown host platform: exit $rc"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
fi

# Usage.
run
if [ "$rc" -eq 2 ]; then echo "ok   no argument is a usage error"; else
	echo "FAIL no argument: exit $rc, want 2"
	fail=1
fi

exit "$fail"
