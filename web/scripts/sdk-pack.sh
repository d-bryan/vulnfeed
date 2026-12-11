#!/usr/bin/env bash
# sdk-pack.sh [sdk-package-dir]: `pnpm sdk:pack`. Packs the TypeScript fetch SDK
# (default ../vulnfeed-sdk/sdks/typescript-fetch; packing runs its prepare build),
# replaces the tarball in vendor/ with it, and points package.json and
# pnpm-lock.yaml at the new file through `pnpm add`. The tarball's name carries
# the SDK version, so a hard-coded file: path would break on the first bump.
# Run from the repository root. Packing goes to a scratch directory first, so a
# failed pack leaves vendor/ and package.json as they were.
set -euo pipefail

sdk=${1:-../vulnfeed-sdk/sdks/typescript-fetch}
prefix=d-bryan-vulnfeed-sdk-fetch-

if [[ ! -f $sdk/package.json ]]; then
	echo "sdk-pack: no SDK package at $sdk; check out d-bryan/vulnfeed-sdk next to this repository" >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
pnpm --dir "$sdk" pack --pack-destination "$tmp" >/dev/null

shopt -s nullglob
packed=("$tmp/$prefix"*.tgz)
if [[ ${#packed[@]} -ne 1 ]]; then
	echo "sdk-pack: expected one $prefix*.tgz from pnpm pack, got ${#packed[@]}" >&2
	exit 1
fi
tarball=${packed[0]##*/}

mkdir -p vendor
rm -f "vendor/$prefix"*.tgz
mv "${packed[0]}" "vendor/$tarball"
pnpm add "./vendor/$tarball"
echo "sdk-pack: vendor/$tarball"
