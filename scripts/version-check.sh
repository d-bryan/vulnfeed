#!/usr/bin/env bash
# One version for the whole repository (design section 6, ADR-M009): fails when
# the files that carry it disagree.
#
#   scripts/version-check.sh [--tag TAG]
#
# The version is the content of VERSION. The check reads the files that
# scripts/version-files.sh lists, the same list set-version.sh writes:
#   - sdk/VERSION and web/package.json hold it;
#   - both charts have it as version and appVersion;
#   - every reference to vulnfeed, vulnfeed-ingest and vulnfeed-client in the
#     image files has it as its tag, and no digest (the digest of a released
#     image is added to the packaged charts, never to git);
#   - CHANGELOG.md has a section "## X.Y.Z - YYYY-MM-DD" with a body.
# With --tag TAG, TAG must be v plus the version, so a release can only be cut
# from a commit that says so. The generated SDK files and chart READMEs are
# judged by their own drift checks, which run the generators.
#
# Every finding names its file. Exit 0 when all agree, 1 on findings, 2 on a
# usage error. bash 3.2 and BSD tool compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=version-files.sh
. "$here/version-files.sh"
cd "$version_root"

tag=""
case $# in
0) ;;
2)
	# An empty TAG is a usage error, not "no tag": a release step that lost
	# its ref name must fail, not pass.
	if [ "$1" != --tag ] || [ -z "$2" ]; then
		echo "usage: version-check.sh [--tag TAG]" >&2
		exit 2
	fi
	tag=$2
	;;
*)
	echo "usage: version-check.sh [--tag TAG]" >&2
	exit 2
	;;
esac

bad=0
finding() {
	echo "version-check: $*" >&2
	bad=1
}

want=$(version_read) || {
	echo "version-check: VERSION does not hold X.Y.Z" >&2
	exit 1
}

for f in $version_files; do
	[ -f "$f" ] || finding "$f does not exist (scripts/version-files.sh lists it)"
done
[ "$bad" -eq 0 ] || exit 1

# expect <file> <what> <have>: a finding when the value differs from VERSION.
expect() {
	[ "$3" = "$want" ] || finding "$1: $2 is '${3:-<none>}', want $want (run: make version VERSION=$want)"
}

# value <file> <key>: the value of a top-level `key: value` line of a chart,
# with or without quotes or a trailing comment.
value() {
	sed -nE "s/^$2:[[:space:]]*\"?([^\"[:space:]#]+)\"?.*\$/\\1/p" "$1"
}

expect sdk/VERSION "the version" "$(tr -d '[:space:]' <sdk/VERSION)"
expect web/package.json "version" "$(sed -nE 's/^  "version": "([^"]*)",?$/\1/p' web/package.json)"
for f in $version_charts; do
	expect "$f" version "$(value "$f" version)"
	expect "$f" appVersion "$(value "$f" appVersion)"
done

for f in $version_image_files; do
	found=0
	# grep -o prints the match with its leading boundary character, if any.
	while IFS=: read -r line ref; do
		[ -n "$line" ] || continue
		found=1
		ref=${ref#[!g]}
		for name in $version_images; do
			[ "${ref#"$version_registry/$name:"}" != "$ref" ] || continue
			[ "$ref" = "$version_registry/$name:$want" ] ||
				finding "$f:$line: $ref, want $version_registry/$name:$want with no digest (run: make version VERSION=$want)"
		done
	done < <(grep -noE "$version_image_re" "$f" || true)
	[ "$found" -eq 1 ] || finding "$f: no reference to $version_images (scripts/version-files.sh lists it)"
done

# The heading rule is changelog-section.sh's. Its own stderr says whether the
# section is missing or empty; a second section for the version is a finding
# too, because the reader of the changelog would only ever see the first.
export CHANGELOG_FILE="$version_root/CHANGELOG.md"
sections=$("$here/changelog-section.sh" --count "$want")
if [ "$sections" -gt 1 ]; then
	finding "CHANGELOG.md: $sections sections for $want, want one"
elif ! err=$("$here/changelog-section.sh" "$want" 2>&1 >/dev/null); then
	finding "CHANGELOG.md: ${err#changelog-section: }"
fi

[ -z "$tag" ] || [ "$tag" = "v$want" ] ||
	finding "tag $tag is not v$want (VERSION)"

[ "$bad" -eq 0 ] || exit 1
echo "version-check: ok ($want${tag:+, tag $tag})"
