#!/usr/bin/env bash
# Pin a server or web release in deploy/ (MR-ROOT-042, MR-DEP-030; 07 sections
# 3.1 and 3.3, "A server release" / "A web release"):
#
#   scripts/bump-images.sh [--no-check] <server|web> <X.Y.Z>
#
# 1. Reads each released image's multi-platform index digest, before touching
#    any file: `docker buildx imagetools inspect` where buildx has imagetools
#    (CI), else `oras resolve` (locally, where docker is Podman; DEV-3).
#    BUMP_RESOLVE=<cmd> replaces both (`<cmd> <image:tag>` prints the digest;
#    tests).
# 2. server: ghcr.io/d-bryan/vulnfeed and vulnfeed-ingest in the vulnfeed
#    chart (values, unit tests, README template) and both
#    compose.published.yaml files; the chart's appVersion; the local Tilt tag
#    (Tiltfile default, values/dev, the Tiltfile tests and the docs naming
#    localhost/vulnfeed{,-data}:<tag>). The data image vulnfeed-data is built
#    only by data-demo.yml as <version>-demo (DEV-6): when <X.Y.Z>-demo exists
#    it is pinned too; otherwise its pin is left alone and a warning says so,
#    because serve must run the version the data image was built with.
#    web: ghcr.io/d-bryan/vulnfeed-client in the vulnfeed-client chart and
#    deploy/compose/compose.published.yaml; the chart's appVersion.
# 3. Never changes a chart's `version:`: release-please's charts release
#    pull request does (DEV-4, ADR-M003). Commit the result as
#    `fix(charts): ...` so the next charts release carries it.
# 4. Regenerates the chart READMEs (make -C deploy docs) and runs
#    make -C deploy check, unless --no-check.
#
# Prints a summary for the pull request body. Exit 0 done, 1 failed (no file
# is changed when a digest can't be read), 2 usage. Opening the pull request
# is scripts/open-bump-pr.sh's job (images.yml's bump job). bash 3.2
# compatible.
set -euo pipefail
shopt -s nullglob

usage() {
	echo "usage: bump-images.sh [--no-check] <server|web> <X.Y.Z>" >&2
	exit 2
}

check=1
if [ "${1:-}" = --no-check ]; then
	check=0
	shift
fi
[ $# -eq 2 ] || usage
component=$1 version=$2
case "$component" in server | web) ;; *) usage ;; esac
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
	echo "bump-images: version '$version' isn't X.Y.Z (no v, no component prefix)" >&2
	exit 2
}

root=${REPO_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
cd "$root"
registry=ghcr.io/d-bryan

# resolve <image:tag>: print the index digest (sha256:<64 hex>), or fail.
resolve() {
	local ref=$1 out d buildx=
	# Podman answers `docker buildx` too (with buildah, which has no
	# imagetools --format), so only Docker's own buildx counts.
	if command -v docker >/dev/null 2>&1; then buildx=$(docker buildx version 2>/dev/null) || buildx=; fi
	if [ -n "${BUMP_RESOLVE:-}" ]; then
		d=$($BUMP_RESOLVE "$ref") || return 1
	elif [[ $buildx == *docker/buildx* ]]; then
		out=$(docker buildx imagetools inspect "$ref" --format '{{json .Manifest}}') || return 1
		# The first mediaType and digest are the top-level ones: it must be an
		# index (a manifest list), not one platform's manifest. Compact or
		# indented JSON (buildx v0.39 indents it: "mediaType": "...").
		case "$(grep -oE '"mediaType"[[:space:]]*:[[:space:]]*"[^"]*"' <<<"$out" | head -n 1)" in
		*image.index.v1+json* | *manifest.list.v2+json*) ;;
		*)
			echo "bump-images: $ref is not a multi-platform index" >&2
			return 1
			;;
		esac
		d=$(grep -oE '"digest"[[:space:]]*:[[:space:]]*"sha256:[0-9a-f]*"' <<<"$out" | head -n 1 | grep -oE 'sha256:[0-9a-f]*')
	elif command -v oras >/dev/null 2>&1; then
		d=$(oras resolve "$ref") || return 1
	else
		echo "bump-images: neither docker buildx imagetools nor oras is available" >&2
		return 1
	fi
	[[ $d =~ ^sha256:[0-9a-f]{64}$ ]] || {
		echo "bump-images: $ref resolved to '$d', not an index digest" >&2
		return 1
	}
	echo "$d"
}

# edit <file> <sed -E argument...>: rewrite the file in place (BSD and GNU
# sed differ on -i). A missing file is skipped.
edit() {
	local f=$1 t
	shift
	[ -f "$f" ] || return 0
	t=$(mktemp)
	sed -E "$@" "$f" >"$t"
	cat "$t" >"$f"
	rm -f "$t"
}

# re <text>: text as an extended regular expression (dots escaped).
re() { printf '%s' "$1" | sed 's/[.]/\\./g'; }

# appversion <Chart.yaml>: the chart's appVersion, quotes removed.
appversion() { sed -nE 's/^appVersion:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$1"; }

# pin <image> <tag> <digest> <old tag> <file...>: every
# <registry>/<image>:<any tag>@sha256:<hex> becomes :<tag>@<digest>, and a
# digestless :<old tag> mention becomes :<tag>.
pin() {
	local image=$1 tag=$2 digest=$3 from=$4 f
	shift 4
	for f in "$@"; do
		edit "$f" \
			-e "s#$(re "$registry/$image"):[0-9A-Za-z.+-]+@sha256:[0-9a-f]{64}#$registry/$image:$tag@$digest#g" \
			-e "s#$(re "$registry/$image"):$(re "$from")([^0-9A-Za-z.@+-]|\$)#$registry/$image:$tag\\1#g"
	done
}

# prose <image> <file...>: "<image> <old>" in comments and test names.
prose() {
	local image=$1 f
	shift
	for f in "$@"; do
		edit "$f" -e "s#(^|[^A-Za-z0-9/-])$(re "$image") $(re "$old")([^0-9A-Za-z.-]|\$)#\\1$image $version\\2#g"
	done
}

# must <file> <text>: the file contains the text after the edit (the layout
# this script knows is still the repository's).
must() {
	grep -qF "$2" "$1" || {
		echo "bump-images: $1 doesn't contain '$2' after the edit: its layout changed; update scripts/bump-images.sh" >&2
		exit 1
	}
}

notes=()

if [ "$component" = server ]; then
	chart=deploy/charts/vulnfeed
	old=$(appversion "$chart/Chart.yaml")
	tilt=$(sed -nE "s/.*os\.getenv\('VULNFEED_IMAGE_TAG', '([^']+)'\).*/\1/p" Tiltfile)
	if [ -z "$old" ] || [ -z "$tilt" ]; then
		echo "bump-images: can't read the current appVersion or Tilt tag" >&2
		exit 1
	fi
	serve=$(resolve "$registry/vulnfeed:$version") || exit 1
	ingest=$(resolve "$registry/vulnfeed-ingest:$version") || exit 1
	data=
	if d=$(resolve "$registry/vulnfeed-data:$version-demo" 2>/dev/null); then data=$d; fi

	files=("$chart/values.yaml" "$chart/README.md.gotmpl" deploy/compose/compose.published.yaml
		server/deploy/compose.published.yaml "$chart"/tests/*.yaml)
	pin vulnfeed "$version" "$serve" "$old" "${files[@]}"
	pin vulnfeed-ingest "$version" "$ingest" "$old" "${files[@]}"
	prose vulnfeed "$chart/values.yaml" "$chart"/tests/*.yaml
	edit "$chart/Chart.yaml" -e "s/^appVersion:[[:space:]]*\"?$(re "$old")\"?/appVersion: \"$version\"/"

	if [ -n "$data" ]; then
		pin vulnfeed-data "$version-demo" "$data" "$old-demo" "${files[@]}"
		must "$chart/values.yaml" "$registry/vulnfeed-data:$version-demo@$data"
		notes+=("vulnfeed-data: pinned $version-demo ($data), built by data-demo.yml")
	else
		notes+=("WARNING vulnfeed-data: $registry/vulnfeed-data:$version-demo is not published, so data.image keeps its pin. serve must run the vulnfeed version the data image was built with: run data-demo.yml for $version and bump again, or confirm the schema didn't change (DEV-6)")
	fi

	# The local stack's tag (07 section 3.1, "Tiltfile default tag").
	for f in Tiltfile deploy/Makefile deploy/CLAUDE.md deploy/CONTRIBUTING.md deploy/README.md \
		deploy/scripts/tests/tiltfile.test.sh deploy/values/dev/*.yaml; do
		edit "$f" -e "s#localhost/vulnfeed(-data)?:$(re "$tilt")([^0-9A-Za-z.-]|\$)#localhost/vulnfeed\\1:$version\\2#g"
	done
	edit Tiltfile -e "s/'VULNFEED_IMAGE_TAG', '$(re "$tilt")'/'VULNFEED_IMAGE_TAG', '$version'/" \
		-e "s/\\(default $(re "$tilt")\\)/(default $version)/"
	edit deploy/Makefile -e "s/tag \\($(re "$tilt")\\)/tag ($version)/"
	edit deploy/scripts/tests/tiltfile.test.sh -e "s/the $(re "$tilt") image/the $version image/g"

	must "$chart/values.yaml" "$registry/vulnfeed:$version@$serve"
	must deploy/compose/compose.published.yaml "$registry/vulnfeed:$version@$serve"
	must deploy/compose/compose.published.yaml "$registry/vulnfeed-ingest:$version@$ingest"
	must server/deploy/compose.published.yaml "$registry/vulnfeed:$version@$serve"
	must server/deploy/compose.published.yaml "$registry/vulnfeed-ingest:$version@$ingest"
	must "$chart/Chart.yaml" "appVersion: \"$version\""
	must Tiltfile "'VULNFEED_IMAGE_TAG', '$version'"
	notes+=("vulnfeed: $old -> $version ($serve)" "vulnfeed-ingest: $old -> $version ($ingest)"
		"local Tilt tag: $tilt -> $version (build localhost/vulnfeed:$version and localhost/vulnfeed-data:$version in server/ for make -C deploy up)")
else
	chart=deploy/charts/vulnfeed-client
	old=$(appversion "$chart/Chart.yaml")
	if [ -z "$old" ]; then
		echo "bump-images: can't read the current appVersion" >&2
		exit 1
	fi
	client=$(resolve "$registry/vulnfeed-client:$version") || exit 1
	pin vulnfeed-client "$version" "$client" "$old" "$chart/values.yaml" "$chart/README.md.gotmpl" \
		deploy/compose/compose.published.yaml "$chart"/tests/*.yaml
	prose vulnfeed-client "$chart/values.yaml" "$chart"/tests/*.yaml
	edit "$chart/Chart.yaml" -e "s/^appVersion:[[:space:]]*\"?$(re "$old")\"?/appVersion: \"$version\"/"
	must "$chart/values.yaml" "$registry/vulnfeed-client:$version@$client"
	must deploy/compose/compose.published.yaml "$registry/vulnfeed-client:$version@$client"
	must "$chart/Chart.yaml" "appVersion: \"$version\""
	notes+=("vulnfeed-client: $old -> $version ($client)")
fi
notes+=("chart version: unchanged; release-please's charts release pull request sets it (DEV-4)")

if [ "$check" -eq 1 ]; then
	make -C deploy docs
	make -C deploy check
fi

echo "bump-images: $component $version"
for n in "${notes[@]}"; do echo "- $n"; done
