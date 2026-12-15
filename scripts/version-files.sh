# shellcheck shell=bash disable=SC2034
# Where the repository's version is written and checked, in one place. Sourced
# by scripts/set-version.sh (which writes these files), scripts/version-check.sh
# (which reads exactly the same list, so a file cannot be written but not
# checked), the two pin checks, render-check.sh and the pin-check edit hook
# (which allow the image names below at the current version). Paths are
# relative to the repository root. The file is sourced, never run, and works
# from any directory. bash 3.2 compatible.

# The repository root: where this file sits, not the working directory, so a
# copy of the scripts in a throwaway repository finds its own VERSION.
version_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

# Both charts: `version` and `appVersion` are the repository's version.
version_charts='deploy/charts/vulnfeed/Chart.yaml deploy/charts/vulnfeed-client/Chart.yaml'

# The images this repository publishes. Their tag in git is the version, with
# no digest: the digest does not exist before the release builds the image.
# vulnfeed-data (the demo data image) has its own version and keeps its digest.
version_registry='ghcr.io/d-bryan'
version_images='vulnfeed vulnfeed-ingest vulnfeed-client'

# Every file that names one of those images with a tag: chart values and their
# unit tests, and both published compose files.
version_image_files='deploy/charts/vulnfeed/values.yaml deploy/charts/vulnfeed-client/values.yaml deploy/charts/vulnfeed/tests/serve_test.yaml deploy/charts/vulnfeed-client/tests/client_test.yaml deploy/compose/compose.published.yaml server/deploy/compose.published.yaml'

# Everything set-version.sh writes by hand. The SDK files and the chart READMEs
# it regenerates afterwards are not listed: their generators and drift checks
# own them.
version_files="VERSION sdk/VERSION web/package.json $version_charts $version_image_files CHANGELOG.md"

# An image reference of the three images, with its tag and any digest, as an
# ERE for grep and sed. Group 1 is what precedes it (a start of line or a
# character that cannot belong to a longer name, so another registry or owner
# never matches), group 2 the image name. Following `:` makes the name exact:
# vulnfeed-data does not match vulnfeed.
version_image_re="(^|[^A-Za-z0-9._/-])$(printf '%s' "$version_registry" | sed 's/\./\\./g')/($(printf '%s' "$version_images" | tr ' ' '|')):[A-Za-z0-9._-]+(@sha256:[0-9a-f]+)?"

# version_valid X.Y.Z: three numbers without leading zeros, nothing else.
version_valid() {
	[[ ${1:-} =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
}

# version_read: the content of the root VERSION file, when it is valid;
# otherwise nothing and a non-zero status.
version_read() {
	local v=""
	IFS= read -r v <"$version_root/VERSION" 2>/dev/null || true
	version_valid "$v" || return 1
	printf '%s' "$v"
}

# version_image_refs: the one exception to "images by digest" (design section
# 6): exactly <registry>/<image>:<VERSION> for the three images, separated by
# spaces, with no digest. Another tag, a suffix, another image, registry or
# owner is not in the list. Prints nothing when VERSION is missing or invalid,
# so a broken VERSION widens nothing.
version_image_refs() {
	local v name out=""
	v=$(version_read) || return 0
	for name in $version_images; do
		out="${out:+$out }$version_registry/$name:$v"
	done
	printf '%s' "$out"
}
