#!/usr/bin/env bash
# Checks the Makefile's image targets (image, image-data, image-version,
# clean-image) against a stub engine that only records its arguments, so no
# image is built or removed. Run it as make image-targets-test.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The stub: logs every call; `image ls` lists STUB_EXISTING (space-separated
# refs), and `image inspect <ref>` succeeds only for a ref listed there.
cat >"$tmp/engine" <<'EOF'
#!/usr/bin/env bash
echo "$*" >>"$STUB_LOG"
if [ "$1 $2" = "image ls" ]; then
	for r in $STUB_EXISTING; do echo "$r"; done
	exit 0
fi
if [ "$1 $2" = "image inspect" ]; then
	for r in $STUB_EXISTING; do [ "$r" = "$3" ] && exit 0; done
	exit 1
fi
# A compose run (make export) writes a status file into the bound DEST, with
# STUB_LAST_ERROR as its lastError.
if [ "$1" = compose ]; then
	mkdir -p "$VULNFEED_DATA/status"
	printf '[{"lastError":"%s"}]\n' "${STUB_LAST_ERROR:-}" >"$VULNFEED_DATA/status/stub.json"
fi
exit 0
EOF
chmod +x "$tmp/engine"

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
# run <log> <make args...>: run make with the stub; sets code to make's exit code.
code=0
run() {
	local log=$1
	shift
	: >"$log"
	code=0
	STUB_LOG=$log make -s -C "$root" ENGINE="$tmp/engine" "$@" >"$log.out" 2>&1 || code=$?
}
has() { grep -qF -- "$2" "$1"; }
is() { [ "$1" = "$2" ]; }
# removes_other <log> <ref>: some rmi call names an image other than ref.
removes_other() { grep -E '^rmi' "$1" | tr ' ' '\n' | grep -vE '^(rmi|--force|-f)?$' | grep -vxF -- "$2" >/dev/null; }
empty_label() { grep -E -- '--build-arg (CREATED|REVISION)=( |$)' "$1" >/dev/null; }

# image at a version tag removes and builds only its two tags.
log=$tmp/image.log
export STUB_EXISTING="localhost/vulnfeed:0.1.2 localhost/vulnfeed:local localhost/vulnfeed-data:0.1.2 ghcr.io/d-bryan/vulnfeed:0.1.1"
run "$log" image IMAGE_TAG=0.1.2
expect "image IMAGE_TAG=0.1.2 exits 0" is "$code" 0
expect "removes localhost/vulnfeed:0.1.2" has "$log" "rmi --force localhost/vulnfeed:0.1.2"
refuse "removes nothing else (the local tag, the data image and a GHCR image stay)" removes_other "$log" "localhost/vulnfeed:0.1.2"
expect "builds serve as :0.1.2" has "$log" "build --target serve -t localhost/vulnfeed:0.1.2"
expect "builds ingest as :0.1.2" has "$log" "build --target ingest -t localhost/vulnfeed-ingest:0.1.2"
refuse "does not build the data target" has "$log" "--target data"
refuse "CREATED and REVISION are not empty" empty_label "$log"
expect "the VERSION label is the tag" has "$log" "--build-arg VERSION=0.1.2"

# The default tag stays local, what deploy/compose.yaml runs.
log=$tmp/default.log
export STUB_EXISTING=""
run "$log" image
expect "default IMAGE_TAG is local (serve)" has "$log" "-t localhost/vulnfeed:local"
expect "default IMAGE_TAG is local (ingest)" has "$log" "-t localhost/vulnfeed-ingest:local"
refuse "skips tags that do not exist" has "$log" "rmi "

# image-data refuses a missing or empty DEST, before any build.
mkdir -p "$tmp/empty"
for dest in missing empty; do
	log=$tmp/data-$dest.log
	run "$log" image-data DEST="$tmp/$dest"
	refuse "image-data with a $dest DEST fails" is "$code" 0
	expect "its message points at make export" has "$log.out" "make export"
	refuse "nothing is built" has "$log" "build"
done

# image-data with an export builds only the data tag, from DEST.
mkdir -p "$tmp/export/status"
log=$tmp/data.log
run "$log" image-data DEST="$tmp/export" IMAGE_TAG=0.1.2
expect "image-data with an export exits 0" is "$code" 0
expect "builds vulnfeed-data as :0.1.2" has "$log" "build --target data -t localhost/vulnfeed-data:0.1.2"
expect "its context is DEST and its file the repo's Dockerfile" has "$log" "-f $root/Dockerfile $tmp/export"
refuse "image-data removes nothing" has "$log" "rmi "

# image-version tags with the latest reachable git tag, without its v.
if tag=$(git -C "$root" describe --tags --abbrev=0 2>/dev/null); then
	log=$tmp/version.log
	run "$log" image-version
	expect "image-version builds :${tag#v} (from $tag)" has "$log" "-t localhost/vulnfeed:${tag#v}"
else
	echo "skip image-version: no git tag is reachable (a shallow clone?)"
fi

# data-demo-export: a fresh DEMO_DIR under build/, one export per DEMO_SYNC
# entry, DATA-SOURCES.md beside the data; data-demo builds the -demo tag.
demo=build/image-targets-test-$$
trap 'rm -rf "$tmp" "${root:?}/$demo"' EXIT
log=$tmp/demo-outside.log
run "$log" data-demo-export DEMO_DIR="$tmp/demo"
refuse "data-demo-export refuses a DEMO_DIR outside build/" is "$code" 0
mkdir -p "$root/$demo/data/cve/stale"
log=$tmp/demo.log
run "$log" data-demo DEMO_DIR="$demo" DEMO_SYNC="msrc;oval --family alpine --release 3.24" IMAGE_TAG=0.1.3
expect "data-demo exits 0" is "$code" 0
expect "exports the first DEMO_SYNC entry" has "$log" "run --rm ingest msrc"
expect "exports the second DEMO_SYNC entry" has "$log" "run --rm ingest oval --family alpine --release 3.24"
refuse "starts from an empty DEMO_DIR (an earlier item is gone)" test -e "$root/$demo/data/cve/stale"
expect "copies DATA-SOURCES.md beside the data" cmp -s "$root/DATA-SOURCES.md" "$root/$demo/DATA-SOURCES.md"
expect "builds vulnfeed-data as :0.1.3-demo from DEMO_DIR" has "$log" "build --target data-demo -t localhost/vulnfeed-data:0.1.3-demo"
log=$tmp/demo-failed.log
STUB_LAST_ERROR="feed down" run "$log" data-demo DEMO_DIR="$demo" DEMO_SYNC="msrc"
refuse "an item with a lastError fails data-demo-export" is "$code" 0
refuse "and nothing is built" has "$log" "--target data-demo"

if [ "$fails" -ne 0 ]; then
	echo "$fails check(s) failed" >&2
	exit 1
fi
echo "image targets: all checks passed"
