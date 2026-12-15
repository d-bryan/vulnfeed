#!/usr/bin/env bash
# Tests for scripts/bump-images.sh on a copy of this repository's real chart,
# compose, Tilt and docs files, with the digest lookup stubbed (BUMP_RESOLVE)
# and --no-check (make -C deploy check runs in the bump pull request's own
# CI, the deploy job). bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
src=$(cd "$here/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

d1=sha256:1111111111111111111111111111111111111111111111111111111111111111
d2=sha256:2222222222222222222222222222222222222222222222222222222222222222
d3=sha256:3333333333333333333333333333333333333333333333333333333333333333
d4=sha256:4444444444444444444444444444444444444444444444444444444444444444

# The stub prints a digest per image; NODATA=1 makes the -demo data image
# missing, FAIL=<image> makes that image fail.
cat >"$tmp/resolve" <<EOF
#!/usr/bin/env bash
case "\$1" in
*/vulnfeed-data:*-demo) [ -z "\${NODATA:-}" ] || exit 1; d=$d3 ;;
*/vulnfeed-ingest:*) d=$d2 ;;
*/vulnfeed-client:*) d=$d4 ;;
*/vulnfeed:*) d=$d1 ;;
*) exit 1 ;;
esac
case "\$1" in *"\${FAIL:-none}"*) exit 1 ;; esac
echo "\$d"
EOF
chmod +x "$tmp/resolve"

files="deploy/charts Tiltfile deploy/Makefile deploy/CLAUDE.md deploy/CONTRIBUTING.md deploy/README.md
deploy/scripts/tests/tiltfile.test.sh deploy/values/dev deploy/compose/compose.published.yaml
server/deploy/compose.published.yaml"

# fixture <dir>: a fresh copy of the files the script edits.
fixture() {
	local d=$1 f
	mkdir -p "$d/scripts"
	cp "$here/bump-images.sh" "$d/scripts/"
	for f in $files; do
		mkdir -p "$d/$(dirname "$f")"
		cp -R "$src/$f" "$d/$f"
	done
}

# run <dir> <args...>: run the script on the fixture.
run() {
	local d=$1
	shift
	(cd "$d" && BUMP_RESOLVE="$tmp/resolve" bash scripts/bump-images.sh --no-check "$@")
}

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}
has() { if grep -qF "$3" "$2"; then ok "$1"; else bad "$1: $2 lacks '$3'"; fi; }
hasnt() { if grep -qF "$3" "$2"; then bad "$1: $2 still has '$3'"; else ok "$1"; fi; }

# --- server, data image published ---
s=$tmp/server
fixture "$s"
old=$(sed -nE 's/^appVersion:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$s/deploy/charts/vulnfeed/Chart.yaml")
chartver=$(grep '^version:' "$s/deploy/charts/vulnfeed/Chart.yaml")
if out=$(run "$s" server 9.8.7 2>&1); then ok "server: exit 0"; else
	bad "server: exit $?"
	printf '%s\n' "$out" | sed 's/^/     /'
fi
has "server: chart serve pin" "$s/deploy/charts/vulnfeed/values.yaml" "ghcr.io/d-bryan/vulnfeed:9.8.7@$d1"
has "server: chart data pin (-demo published)" "$s/deploy/charts/vulnfeed/values.yaml" "ghcr.io/d-bryan/vulnfeed-data:9.8.7-demo@$d3"
has "server: chart comment" "$s/deploy/charts/vulnfeed/values.yaml" "vulnfeed 9.8.7 from GHCR"
has "server: appVersion" "$s/deploy/charts/vulnfeed/Chart.yaml" 'appVersion: "9.8.7"'
has "server: chart version untouched (DEV-4)" "$s/deploy/charts/vulnfeed/Chart.yaml" "$chartver"
has "server: stack compose serve" "$s/deploy/compose/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed:9.8.7@$d1"
has "server: stack compose ingest" "$s/deploy/compose/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed-ingest:9.8.7@$d2"
has "server: server compose serve" "$s/server/deploy/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed:9.8.7@$d1"
has "server: server compose ingest" "$s/server/deploy/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed-ingest:9.8.7@$d2"
has "server: client pin untouched" "$s/deploy/compose/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed-client:"
hasnt "server: client not bumped" "$s/deploy/compose/compose.published.yaml" "vulnfeed-client:9.8.7"
has "server: README template" "$s/deploy/charts/vulnfeed/README.md.gotmpl" "ghcr.io/d-bryan/vulnfeed:9.8.7"
has "server: Tilt default" "$s/Tiltfile" "'VULNFEED_IMAGE_TAG', '9.8.7'"
has "server: dev values" "$s/deploy/values/dev/vulnfeed.yaml" "localhost/vulnfeed:9.8.7"
has "server: dev values data" "$s/deploy/values/dev/vulnfeed.yaml" "localhost/vulnfeed-data:9.8.7"
has "server: Tiltfile test" "$s/deploy/scripts/tests/tiltfile.test.sh" "localhost/vulnfeed:9.8.7"
for f in deploy/charts/vulnfeed/values.yaml deploy/compose/compose.published.yaml server/deploy/compose.published.yaml Tiltfile deploy/values/dev/vulnfeed.yaml; do
	hasnt "server: no 'vulnfeed:$old' left in $f" "$s/$f" "vulnfeed:$old"
done
case "$out" in *"chart version: unchanged"*) ok "server: summary" ;; *) bad "server: summary lacks the chart version note" ;; esac

# --- server, data image not published (DEV-6) ---
n=$tmp/nodata
fixture "$n"
before=$(grep 'vulnfeed-data:' "$n/deploy/charts/vulnfeed/values.yaml" | grep -v '^ *#')
if out=$(cd "$n" && NODATA=1 BUMP_RESOLVE="$tmp/resolve" bash scripts/bump-images.sh --no-check server 9.8.7 2>&1); then
	ok "nodata: exit 0"
else bad "nodata: exit $?"; fi
after=$(grep 'vulnfeed-data:' "$n/deploy/charts/vulnfeed/values.yaml" | grep -v '^ *#')
if [ "$before" = "$after" ]; then ok "nodata: data pin left alone"; else bad "nodata: data pin changed"; fi
case "$out" in *"WARNING vulnfeed-data"*) ok "nodata: warns" ;; *) bad "nodata: no warning" ;; esac

# --- web ---
w=$tmp/web
fixture "$w"
wver=$(grep '^version:' "$w/deploy/charts/vulnfeed-client/Chart.yaml")
if run "$w" web 4.5.6 >/dev/null 2>&1; then ok "web: exit 0"; else bad "web: exit $?"; fi
has "web: chart pin" "$w/deploy/charts/vulnfeed-client/values.yaml" "ghcr.io/d-bryan/vulnfeed-client:4.5.6@$d4"
has "web: compose pin" "$w/deploy/compose/compose.published.yaml" "ghcr.io/d-bryan/vulnfeed-client:4.5.6@$d4"
has "web: appVersion" "$w/deploy/charts/vulnfeed-client/Chart.yaml" 'appVersion: "4.5.6"'
has "web: chart version untouched" "$w/deploy/charts/vulnfeed-client/Chart.yaml" "$wver"
has "web: unit test default" "$w/deploy/charts/vulnfeed-client/tests/client_test.yaml" "vulnfeed-client:4.5.6@$d4"
hasnt "web: server untouched" "$w/deploy/compose/compose.published.yaml" "vulnfeed:4.5.6"

# --- failures leave every file as it was ---
f=$tmp/fail
fixture "$f"
(cd "$f" && git init -q && git add -A && git -c user.email=t@example.invalid -c user.name=t commit -qm base)
if (cd "$f" && FAIL=vulnfeed-ingest BUMP_RESOLVE="$tmp/resolve" bash scripts/bump-images.sh --no-check server 9.8.7 >/dev/null 2>&1); then
	bad "unreadable digest: want failure"
else ok "unreadable digest: fails"; fi
if [ -z "$(cd "$f" && git status --porcelain)" ]; then ok "unreadable digest: nothing changed"; else bad "unreadable digest: files changed"; fi

# --- the resolver: Podman's `docker buildx` is not Docker's (DEV-3) ---
# A fake docker answers like Podman (buildah, no imagetools --format); the
# script must fall back to oras. A fake Docker buildx must be used instead.
mkdir -p "$tmp/podman-bin" "$tmp/docker-bin"
cat >"$tmp/podman-bin/docker" <<'EOF'
#!/usr/bin/env bash
if [ "$1 $2" = "buildx version" ]; then echo "buildah 1.46.0"; exit 0; fi
echo "Error: unknown flag: --format" >&2
exit 125
EOF
cat >"$tmp/podman-bin/oras" <<EOF
#!/usr/bin/env bash
[ "\$1" = resolve ] || exit 1
echo "$d4"
EOF
cat >"$tmp/docker-bin/docker" <<EOF
#!/usr/bin/env bash
if [ "\$1 \$2" = "buildx version" ]; then echo "github.com/docker/buildx v0.30.0 abc"; exit 0; fi
if [ "\$1 \$2 \$3" = "buildx imagetools inspect" ]; then
	printf '%s' '{"schemaVersion":2,"mediaType":"application/vnd.oci.image.index.v1+json","digest":"$d4","size":855,"manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"$d1"}]}'
	exit 0
fi
exit 1
EOF
# buildx v0.39 prints the manifest indented, with a space after each colon.
mkdir -p "$tmp/docker-indented-bin" "$tmp/docker-single-bin"
cat >"$tmp/docker-indented-bin/docker" <<EOF
#!/usr/bin/env bash
if [ "\$1 \$2" = "buildx version" ]; then echo "github.com/docker/buildx v0.39.1 abc"; exit 0; fi
if [ "\$1 \$2 \$3" = "buildx imagetools inspect" ]; then
	printf '%s\n' '{' '  "schemaVersion": 2,' '  "mediaType": "application/vnd.oci.image.index.v1+json",' '  "digest": "$d4",' '  "size": 1609,' '  "manifests": [' '    {' '      "mediaType": "application/vnd.oci.image.manifest.v1+json",' '      "digest": "$d1"' '    }' '  ]' '}'
	exit 0
fi
exit 1
EOF
# One platform's manifest, not an index: must be refused.
cat >"$tmp/docker-single-bin/docker" <<EOF
#!/usr/bin/env bash
if [ "\$1 \$2" = "buildx version" ]; then echo "github.com/docker/buildx v0.39.1 abc"; exit 0; fi
if [ "\$1 \$2 \$3" = "buildx imagetools inspect" ]; then
	printf '%s\n' '{' '  "schemaVersion": 2,' '  "mediaType": "application/vnd.oci.image.manifest.v1+json",' '  "digest": "$d4",' '  "size": 900' '}'
	exit 0
fi
exit 1
EOF
chmod +x "$tmp/podman-bin/docker" "$tmp/podman-bin/oras" "$tmp/docker-bin/docker" "$tmp/docker-indented-bin/docker" "$tmp/docker-single-bin/docker"
r=$tmp/resolver-single
fixture "$r"
if (cd "$r" && PATH="$tmp/docker-single-bin:$PATH" bash scripts/bump-images.sh --no-check web 4.5.6 >/dev/null 2>&1); then
	bad "resolver docker-single-bin: a single-platform manifest was accepted"
else ok "resolver docker-single-bin: single-platform manifest refused"; fi
for kind in podman-bin docker-bin docker-indented-bin; do
	r=$tmp/resolver-$kind
	fixture "$r"
	if (cd "$r" && PATH="$tmp/$kind:$PATH" bash scripts/bump-images.sh --no-check web 4.5.6 >/dev/null 2>&1); then
		has "resolver $kind: index digest pinned" "$r/deploy/charts/vulnfeed-client/values.yaml" "vulnfeed-client:4.5.6@$d4"
	else bad "resolver $kind: exit $?"; fi
done

# usage <name> <args...>: the script exits 2.
usage() {
	local name=$1 rc=0
	shift
	(cd "$f" && BUMP_RESOLVE="$tmp/resolve" bash scripts/bump-images.sh --no-check "$@" >/dev/null 2>&1) || rc=$?
	if [ "$rc" -eq 2 ]; then ok "usage $name → 2"; else bad "usage $name: exit $rc, want 2"; fi
}
usage no-version server
usage bad-component db 1.2.3
usage v-prefix server v1.2.3
usage tag-prefix server server/v1.2.3
usage short-version web 1.2

exit $fail
