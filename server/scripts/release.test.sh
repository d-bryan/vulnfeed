#!/usr/bin/env bash
# Checks the release scripts: latest-version.sh and release-images.sh (with a
# stub podman) against a scratch repository with one tag series per monorepo
# component, and release-archives.sh against this tree, for two platforms, with
# a stub licences directory so it needs no go-licenses run. Run it as make
# release-test.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fails=0
# expect <description> <command...>: the command must succeed.
expect() {
	local what=$1
	shift
	if "$@"; then echo "ok   $what"; else
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	fi
}
# refuse <description> <command...>: the command must fail.
refuse() {
	local what=$1
	shift
	if "$@"; then
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	else echo "ok   $what"; fi
}
is() { [ "$1" = "$2" ]; }
has() { grep -qF -- "$2" "$1"; }

# --- latest-version.sh: tags of every component, one answer ----------------

repo=$tmp/repo
mkdir "$repo"
g() { git -C "$repo" -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false -c tag.gpgsign=false "$@"; }
g init -q
latest() { (cd "$repo" && "$root/scripts/latest-version.sh" "$@" 2>"$tmp/latest.err"); }

g commit -q --allow-empty -m one
refuse "no tag: latest-version fails" latest
expect "and says no server tag" has "$tmp/latest.err" "no server tag"

g tag v0.1.3
expect "a pre-monorepo tag v0.1.3 gives 0.1.3" is "$(latest)" "0.1.3"
g commit -q --allow-empty -m two
g tag server/v0.1.4
expect "server/v0.1.4 gives 0.1.4" is "$(latest)" "0.1.4"
expect "--exact at that commit gives 0.1.4" is "$(latest --exact)" "0.1.4"
g commit -q --allow-empty -m three
g tag sdk/v0.1.9
g tag web/v0.3.0
g tag charts/v0.3.0
expect "newer sdk, web and charts tags do not count" is "$(latest)" "0.1.4"
refuse "--exact on a commit with only other components' tags fails" latest --exact
refuse "an unknown option fails" latest --nope
g tag -d server/v0.1.4 >/dev/null
expect "without a server/ tag the pre-monorepo v0.1.3 is still found" is "$(latest)" "0.1.3"

# --- release-images.sh: which tag it takes ---------------------------------

# A stub podman logs its arguments, so no image is built.
mkdir "$tmp/bin"
cat >"$tmp/bin/podman" <<'EOS'
#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG"
EOS
chmod +x "$tmp/bin/podman"
export STUB_LOG=$tmp/podman.log
# images <in repo?> <tag> -> runs release-images.sh for the serve target; sets code.
code=0
images() {
	: >"$STUB_LOG"
	code=0
	(cd "$repo" && PATH="$tmp/bin:$PATH" "$root/scripts/release-images.sh" "$1" serve) >"$tmp/images.out" 2>&1 || code=$?
}
images server/v0.1.4
expect "release-images takes server/v0.1.4" is "$code" 0
expect "and builds :0.1.4, without the prefix" has "$STUB_LOG" "--manifest=localhost/vulnfeed:0.1.4"
expect "and the minor tag 0.1" has "$tmp/images.out" "[0.1.4, 0.1]"
images v0.1.3
expect "release-images still takes a pre-monorepo v0.1.3" is "$code" 0
images sdk/v0.1.4
expect "release-images refuses sdk/v0.1.4" is "$([ "$code" -ne 0 ] && echo refused)" refused
images ""
expect "with no tag argument and only other components' tags at HEAD, it refuses" is "$([ "$code" -ne 0 ] && echo refused)" refused
g tag server/v0.1.6
images ""
expect "with no tag argument it takes the server tag at HEAD (server/v0.1.6)" has "$STUB_LOG" "--manifest=localhost/vulnfeed:0.1.6"
g tag -d server/v0.1.6 >/dev/null

# --- release-archives.sh ---------------------------------------------------

lic=$tmp/licences
mkdir -p "$lic/example.com/mod"
echo "test licence" >"$lic/example.com/mod/LICENSE"
export PLATFORMS="linux/amd64 windows/amd64"
cd "$root"
# archives <dist> <args...>: run the script into dist; sets code.
code=0
archives() {
	local dist=$1
	shift
	code=0
	DIST=$dist "$root/scripts/release-archives.sh" --licences-dir "$lic" "$@" >"$tmp/out.log" 2>&1 || code=$?
}
# rejects <archives args...>: the script exits non-zero.
rejects() {
	archives "$@"
	[ "$code" -ne 0 ]
}
magic() { od -An -tx1 -N4 "$1" | tr -d ' \n'; }

d=$tmp/dist
archives "$d" 0.1.4
expect "release 0.1.4 exits 0" is "$code" 0
expect "writes the linux tar.gz" test -f "$d/vulnfeed_0.1.4_linux_amd64.tar.gz"
expect "writes the windows zip" test -f "$d/vulnfeed_0.1.4_windows_amd64.zip"
expect "writes checksums.txt" test -f "$d/checksums.txt"
expect "and nothing else" is "$(find "$d" -type f | wc -l | tr -d ' ')" 3
expect "the tar.gz holds LICENSE, README.md, licences/ and vulnfeed, in that order" \
	is "$(tar -tzf "$d/vulnfeed_0.1.4_linux_amd64.tar.gz" | tr '\n' ' ')" "LICENSE README.md licences/example.com/mod/LICENSE vulnfeed "
expect "the zip holds the same, with vulnfeed.exe" \
	is "$(unzip -Z1 "$d/vulnfeed_0.1.4_windows_amd64.zip" | tr '\n' ' ')" "LICENSE README.md licences/example.com/mod/LICENSE vulnfeed.exe "
mkdir "$tmp/x" "$tmp/y"
tar -xzf "$d/vulnfeed_0.1.4_linux_amd64.tar.gz" -C "$tmp/x"
unzip -q "$d/vulnfeed_0.1.4_windows_amd64.zip" -d "$tmp/y"
# Entry modes and owners, as GoReleaser wrote them (root-owned, 0 and 0), read
# from the listing; GNU tar prints uid/gid as "0/0", bsdtar as two columns.
entries() {
	tar -tvzf "$1" --numeric-owner | awk '{ if ($2 ~ /\//) { split($2, o, "/"); print $1, o[1], o[2], $NF } else { print $1, $3, $4, $NF } }'
}
expect "entry modes and owners: 0644 and 0:0 for LICENSE and README.md, 0444 for licence files, 0755 for the binary" \
	is "$(entries "$d/vulnfeed_0.1.4_linux_amd64.tar.gz" | tr '\n' ';')" \
	"-rw-r--r-- 0 0 LICENSE;-rw-r--r-- 0 0 README.md;-r--r--r-- 0 0 licences/example.com/mod/LICENSE;-rwxr-xr-x 0 0 vulnfeed;"
expect "the zip's modes: the binary is executable, the licence read-only" \
	is "$(unzip -Z "$d/vulnfeed_0.1.4_windows_amd64.zip" | awk '$NF ~ /^(LICENSE|licences|vulnfeed)/ { print $1, $NF }' | tr '\n' ';')" \
	"-rw-r--r-- LICENSE;-r--r--r-- licences/example.com/mod/LICENSE;-rwxr-xr-x vulnfeed.exe;"
expect "the linux binary is an ELF executable" is "$(magic "$tmp/x/vulnfeed")" "7f454c46"
expect "and is executable" test -x "$tmp/x/vulnfeed"
expect "the windows binary is a PE file (MZ)" is "$(magic "$tmp/y/vulnfeed.exe" | cut -c1-4)" "4d5a"
expect "LICENSE is this tree's" cmp -s "$root/LICENSE" "$tmp/x/LICENSE"
expect "README.md is this tree's" cmp -s "$root/README.md" "$tmp/x/README.md"
expect "the licence files are copied" cmp -s "$lic/example.com/mod/LICENSE" "$tmp/x/licences/example.com/mod/LICENSE"
expect "checksums.txt has one line per archive, sorted" \
	is "$(awk '{print $2}' "$d/checksums.txt" | tr '\n' ' ')" "vulnfeed_0.1.4_linux_amd64.tar.gz vulnfeed_0.1.4_windows_amd64.zip "
expect "every line is a SHA-256 followed by two spaces" \
	is "$(grep -cE '^[0-9a-f]{64}  vulnfeed_' "$d/checksums.txt")" 2
if command -v sha256sum >/dev/null 2>&1; then
	expect "the checksums verify" bash -c "cd '$d' && sha256sum -c checksums.txt"
else
	expect "the checksums verify" bash -c "cd '$d' && shasum -a 256 -c checksums.txt"
fi

expect "a second run into a non-empty dist is refused" rejects "$d" 0.1.4
expect "and says to use --clean" has "$tmp/out.log" "--clean"
archives "$d" --clean server/v0.1.5
expect "--clean replaces dist, and a server/v prefix is dropped" test -f "$d/vulnfeed_0.1.5_linux_amd64.tar.gz"
refuse "--clean removed the old archives" test -e "$d/vulnfeed_0.1.4_linux_amd64.tar.gz"

# File times are the commit's, whatever the local time zone (touch -t reads local time).
mtime() { stat -c %Y "$1" 2>/dev/null || stat -f %m "$1"; }
mkdir "$tmp/z"
PLATFORMS="linux/amd64" TZ=Pacific/Auckland SOURCE_DATE_EPOCH=1700000000 archives "$tmp/epoch" 0.1.4
tar -xzf "$tmp/epoch/vulnfeed_0.1.4_linux_amd64.tar.gz" -C "$tmp/z"
expect "SOURCE_DATE_EPOCH is the mtime of the files, in any time zone" is "$(mtime "$tmp/z/LICENSE")" 1700000000
expect "and of the binary" is "$(mtime "$tmp/z/vulnfeed")" 1700000000

# --snapshot names the next patch, like GoReleaser's {{ incpatch .Version }}-snapshot.
PLATFORMS="linux/amd64" archives "$tmp/snap" --snapshot --base 0.1.99
expect "snapshot after 0.1.99 is 0.1.100-snapshot" test -f "$tmp/snap/vulnfeed_0.1.100-snapshot_linux_amd64.tar.gz"
PLATFORMS="linux/amd64" archives "$tmp/snap2" --snapshot --base server/v0.2.0
expect "snapshot after server/v0.2.0 is 0.2.1-snapshot" test -f "$tmp/snap2/vulnfeed_0.2.1-snapshot_linux_amd64.tar.gz"

# Refusals build nothing.
expect "a version without a patch is refused" rejects "$tmp/bad" 1.2
expect "a word is refused" rejects "$tmp/bad" latest
expect "no version is refused" rejects "$tmp/bad"
expect "--snapshot with a version is refused" rejects "$tmp/bad" --snapshot 0.1.4
expect "--base without --snapshot is refused" rejects "$tmp/bad" --base 0.1.4 0.1.5
expect "a snapshot base that is not X.Y.Z is refused" rejects "$tmp/bad" --snapshot --base 0.1
refuse "DIST=. is refused" env DIST=. "$root/scripts/release-archives.sh" --licences-dir "$lic" --clean 0.1.4
refuse "a missing licences directory is refused" env DIST="$tmp/bad" "$root/scripts/release-archives.sh" --licences-dir "$tmp/nope" 0.1.4
refuse "refusals leave no dist behind" test -e "$tmp/bad/checksums.txt"

if [ "$fails" -ne 0 ]; then
	echo "$fails check(s) failed" >&2
	exit 1
fi
echo "release scripts: all checks passed"
