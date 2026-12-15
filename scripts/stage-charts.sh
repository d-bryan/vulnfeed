#!/usr/bin/env bash
# Packages both charts into OUTDIR, from a copy, at the version in VERSION:
#
#   scripts/stage-charts.sh [--digests FILE] OUTDIR
#
# OUTDIR gets vulnfeed-X.Y.Z.tgz and vulnfeed-client-X.Y.Z.tgz. The chart
# version and appVersion are VERSION's, set on the package, so no file of the
# working tree is edited.
#
# FILE has one line "<image name> sha256:<64 hex>" for each of vulnfeed,
# vulnfeed-ingest and vulnfeed-client, the digests the images stage of a
# release pushed. In the copy, the image of vulnfeed and of vulnfeed-client
# becomes ghcr.io/d-bryan/<name>:X.Y.Z@sha256:<digest>, whatever tag and
# digest it had. The charts do not name vulnfeed-ingest (only the compose
# files do), but it is required in FILE so a release cannot skip an image.
# Anything else, the demo data image included, is left alone. Without
# --digests the references are unchanged.
#
# A reference that is expected and missing fails, with no .tgz written, so a
# chart never ships with an unreplaced reference. With --digests the finished
# packages are read back as well, and removed unless each names its image by the
# digest of FILE: this is the last look before a release publishes them.
# Env: HELM replaces the helm command (one program, no arguments); by default
# the Helm that deploy/mise.toml pins runs, through mise, and a helm on PATH
# only where mise is not installed. bash 3.2 compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
registry=ghcr.io/d-bryan
# The three images a release publishes, and the chart whose values.yaml names
# each (none for vulnfeed-ingest).
images="vulnfeed vulnfeed-ingest vulnfeed-client"

die() {
	echo "stage-charts: $*" >&2
	exit 1
}
usage() {
	echo "usage: stage-charts.sh [--digests FILE] OUTDIR" >&2
	exit 2
}

digests=""
outdir=""
while [ $# -gt 0 ]; do
	case "$1" in
	--digests)
		[ $# -ge 2 ] || usage
		digests=$2
		shift
		;;
	-*) usage ;;
	*)
		[ -z "$outdir" ] || usage
		outdir=$1
		;;
	esac
	shift
done
[ -n "$outdir" ] || usage

version=$(tr -d '[:space:]' <"$root/VERSION")
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "VERSION must be X.Y.Z, got '$version'"

# digest_of <image>: the digest FILE names for it, validated beforehand.
digest_of() { awk -v n="$1" '$1 == n { print $2 }' "$digests"; }

if [ -n "$digests" ]; then
	[ -f "$digests" ] || die "$digests does not exist"
	for name in $images; do
		count=$(awk -v n="$name" '$1 == n' "$digests" | wc -l | tr -d ' ')
		[ "$count" -eq 1 ] || die "$digests must have exactly one line for $name (found $count)"
		[[ $(digest_of "$name") =~ ^sha256:[0-9a-f]{64}$ ]] || die "the digest of $name in $digests is not sha256:<64 hex>"
	done
	# Nothing else: a typo in an image name must not pass unnoticed.
	while read -r name _; do
		[ -n "$name" ] || continue
		case " $images " in *" $name "*) ;; *) die "$digests names $name, which is not one of: $images" ;; esac
	done <"$digests"
fi

# The Helm that packages the charts: HELM, else the pin of deploy/mise.toml
# through mise, else a helm on PATH, and that one only where mise is absent: a
# runner image ships its own, which is not the pinned one.
if [ -n "${HELM:-}" ]; then
	helm=("$HELM")
elif command -v mise >/dev/null 2>&1; then
	helm=(mise exec -C "$root/deploy" -- helm)
elif command -v helm >/dev/null 2>&1; then
	helm=(helm)
else
	die "neither mise nor helm is installed"
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -R "$root/deploy/charts" "$work/charts"

# rewrite <chart> <image>: the one "image:" line of the chart's values.yaml
# that names <image>, pinned to this release's tag and digest.
rewrite() {
	local chart=$1 name=$2 file="$work/charts/$1/values.yaml" digest pattern count
	digest=$(digest_of "$name")
	pattern="^([[:space:]]*image:[[:space:]]+${registry//./\\.}/$name):[^@[:space:]]+(@sha256:[0-9a-f]{64})?[[:space:]]*\$"
	count=$(grep -cE "$pattern" "$file" || true)
	[ "$count" -eq 1 ] || die "deploy/charts/$chart/values.yaml must have exactly one image line for $registry/$name, found $count"
	sed -E "s|$pattern|\\1:$version@$digest|" "$file" >"$file.new"
	mv "$file.new" "$file"
}

if [ -n "$digests" ]; then
	rewrite vulnfeed vulnfeed
	rewrite vulnfeed-client vulnfeed-client
fi

mkdir -p "$outdir"
# mise exec -C runs Helm in deploy/, where a relative OUTDIR would be wrong.
outdir=$(cd "$outdir" && pwd)
"${helm[@]}" package "$work/charts/vulnfeed" "$work/charts/vulnfeed-client" \
	--version "$version" --app-version "$version" --destination "$outdir" >&2
ls "$outdir/vulnfeed-$version.tgz" "$outdir/vulnfeed-client-$version.tgz" >/dev/null

# check_package <chart> <image>: the one line of the package's values.yaml that
# names <image> has this release's tag and digest.
check_package() {
	local want got
	want="$registry/$2:$version@$(digest_of "$2")"
	got=$(tar -xzOf "$outdir/$1-$version.tgz" "$1/values.yaml" |
		sed -nE "s|^[[:space:]]*image:[[:space:]]+(${registry//./\\.}/$2:.*)\$|\\1|p") || got=unreadable
	if [ "$got" != "$want" ]; then
		rm -f "$outdir"/*.tgz
		die "the packaged chart $1 names its image as '$got', want '$want'; the packages were removed"
	fi
}
if [ -n "$digests" ]; then
	check_package vulnfeed vulnfeed
	check_package vulnfeed-client vulnfeed-client
fi
