#!/usr/bin/env bash
# Render each chart with its minimal (values/ci/minimal-<chart>.yaml) and dev
# (values/dev/<chart>.yaml) values and check the result:
#   - kubeconform -strict against the cluster's Kubernetes version;
#   - every image, in a container or an image volume's reference, is pinned
#     by @sha256 digest, or is a local image named localhost/<name>:<tag>
#     (Tilt-built or loaded), or is one of the three images this repository
#     publishes at exactly the root VERSION, with no digest (the exception of
#     scripts/version-files.sh, design section 6; nothing wider);
#   - with the minimal values, no Service is of type NodePort or LoadBalancer.
#
# Usage: KUBE_VERSION=1.37.0 scripts/render-check.sh <chart>...
# Env: KUBE_VERSION (required); CHARTS_DIR (default charts) and VALUES_DIR
# (default values), for tests.
set -euo pipefail

: "${KUBE_VERSION:?KUBE_VERSION must be set (make render-check sets it)}"
[ $# -gt 0 ] || {
	echo "usage: scripts/render-check.sh <chart>..." >&2
	exit 2
}
root=$(cd "$(dirname "$0")/.." && pwd)
charts_dir=${CHARTS_DIR:-$root/charts}
values_dir=${VALUES_DIR:-$root/values}
cache="$root/.cache/kubeconform"
mkdir -p "$cache"

# The exact references that need no digest, separated by spaces: the release's
# own images at VERSION. Empty without the repository's scripts.
allowed=""
if [ -f "$root/../scripts/version-files.sh" ]; then
	# shellcheck source=../../scripts/version-files.sh
	. "$root/../scripts/version-files.sh"
	allowed=$(version_image_refs)
fi

fail=0
for chart in "$@"; do
	for values in "$values_dir/ci/minimal-$chart.yaml" "$values_dir/dev/$chart.yaml"; do
		label="$chart -f ${values#"$values_dir"/}"
		if ! out=$(helm template "$chart" "$charts_dir/$chart" -f "$values" --namespace default 2>&1); then
			echo "FAIL $label: helm template failed:"
			printf '%s\n' "$out" | sed 's/^/     /'
			fail=1
			continue
		fi

		if ! printf '%s\n' "$out" | kubeconform -strict -summary -kubernetes-version "$KUBE_VERSION" -cache "$cache"; then
			echo "FAIL $label: kubeconform rejected the rendered manifests"
			fail=1
		fi

		# Container images (image: <ref>) and image volumes (image: then
		# reference: <ref>); an image volume's own "image:" line has no value.
		images=$(printf '%s\n' "$out" | sed -nE 's/^[[:space:]]*(-[[:space:]]+)?(image|reference):[[:space:]]*"?([^"[:space:]]+)"?.*$/\3/p')
		for image in $images; do
			if [[ ! $image =~ @sha256:[0-9a-f]{64}$ && $image != localhost/* && " $allowed " != *" $image "* ]]; then
				echo "FAIL $label: unpinned image $image (want <name>@sha256:<digest> or localhost/<name>:<tag>)"
				fail=1
			fi
		done

		if [ "$values" = "$values_dir/ci/minimal-$chart.yaml" ]; then
			exposed=$(printf '%s\n' "$out" | sed -nE 's/^[[:space:]]*type:[[:space:]]*"?(NodePort|LoadBalancer)"?[[:space:]]*$/\1/p')
			for type in $exposed; do
				echo "FAIL $label: Service of type $type (the API has no authentication; reach it through a port-forward)"
				fail=1
			done
		fi
	done
done

[ "$fail" -eq 0 ] || exit 1
echo "render-check: ok"
