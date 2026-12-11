#!/usr/bin/env bash
# The server chart's kubeVersion (Chart.yaml) is what refuses a cluster
# without stable image volumes (GA in 1.36): Helm checks it on install against the
# cluster's version, and helm template against --kube-version. helm-unittest
# doesn't apply kubeVersion, so it is checked here. Needs helm on PATH (run
# through make, or mise exec).
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
fail=0

# render <kube version>: helm template's exit code and output in $rc, $out.
render() {
	out=$(helm template vulnfeed "$root/charts/vulnfeed" --kube-version "$1" 2>&1)
	rc=$?
}

check() { # check <description> <condition...>
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc (exit $rc)"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}
# shellcheck disable=SC2329
refused() { [ "$rc" -ne 0 ] && grep -qF "incompatible with Kubernetes v$1" <<<"$out"; }
# shellcheck disable=SC2329
rendered() { [ "$rc" -eq 0 ]; }

render 1.35.0
check "vulnfeed refuses Kubernetes 1.35 (image volumes are still beta there)" refused 1.35.0
render 1.36.0
check "vulnfeed renders for Kubernetes 1.36 (image volumes stable, on by default)" rendered
render 1.37.0
check "vulnfeed renders for Kubernetes 1.37 (the kind node's version)" rendered

exit $fail
