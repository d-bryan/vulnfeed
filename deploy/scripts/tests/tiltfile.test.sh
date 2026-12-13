#!/usr/bin/env bash
# Tests for the Tiltfile, evaluated with `tilt alpha tiltfile-result` (load
# time only: no cluster and no image builds). Needs tilt and helm on PATH (run
# through make, or mise exec). The sibling checkouts are stand-ins under a
# temp directory, so the test runs the same in CI, where there are none.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# kubeconfig <file> <current context>: two contexts on an address nothing
# listens on, so nothing here can reach a real cluster.
kubeconfig() {
	cat >"$1" <<EOF
apiVersion: v1
kind: Config
clusters:
  - name: nowhere
    cluster:
      server: https://127.0.0.1:9
users:
  - name: nobody
    user: {}
contexts:
  - name: kind-vulnfeed
    context: {cluster: nowhere, user: nobody}
  - name: other
    context: {cluster: nowhere, user: nobody}
current-context: $2
EOF
}
kubeconfig "$tmp/kind.yaml" kind-vulnfeed
kubeconfig "$tmp/other.yaml" other

# Stand-in siblings: just the marker each checkout() call looks for.
vf="$tmp/vf"
mkdir -p "$vf/vulnfeed" "$vf/vulnfeed-client" "$vf/vulnfeed-sdk/examples/go/kb-superseded"
printf 'FROM scratch AS serve\n' >"$vf/vulnfeed/Dockerfile"
printf 'FROM scratch\n' >"$vf/vulnfeed-client/Dockerfile"

# evaluate <kubeconfig> [VAR=value...] [-- <Tiltfile args>]: runs
# tiltfile-result against the stand-in siblings (any *_SRC or
# VULNFEED_IMAGE_TAG from the caller's environment is dropped); the JSON in
# $tmp/json, JSON and log together in $tmp/out, exit code in $rc.
evaluate() {
	local kc=$1
	shift
	local vars=() args=()
	while [ $# -gt 0 ] && [ "$1" != -- ]; do
		vars+=("$1")
		shift
	done
	[ $# -gt 0 ] && shift && args=(-- "$@")
	(cd "$root" && env -u VULNFEED_SRC -u CLIENT_SRC -u SDK_SRC -u VULNFEED_IMAGE_TAG \
		KUBECONFIG="$kc" VF_ROOT="$vf" ${vars[@]+"${vars[@]}"} tilt alpha tiltfile-result -f Tiltfile ${args[@]+"${args[@]}"}) >"$tmp/json" 2>"$tmp/log"
	rc=$?
	cat "$tmp/json" "$tmp/log" >"$tmp/out"
}

check() { # check <description> <condition...>
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc (exit $rc)"
		sed 's/^/     /' "$tmp/out" | tail -n 20
		fail=1
	fi
}
# The conditions below are called through check's "$@", which shellcheck
# can't follow.
# shellcheck disable=SC2329
says() { grep -qF -- "$1" "$tmp/out"; }
# shellcheck disable=SC2329
refused_with() { [ "$rc" -ne 0 ] && says "$1"; }
# shellcheck disable=SC2329
loaded() { [ "$rc" -eq 0 ]; }
# shellcheck disable=SC2329
lacks() { ! says "$1"; }
# builds <image>: Tilt builds <image> (an image target with that selector).
# shellcheck disable=SC2329
builds() { jq -e --arg i "$1" '[.Manifests[].ImageTargets[]?.selector] | index($i) != null' "$tmp/json" >/dev/null; }
# shellcheck disable=SC2329
doesnt_build() { loaded && ! builds "$1"; }
# runs <resource> <JSON array>: the resource's command is exactly that argv
# (no shell in between).
# shellcheck disable=SC2329
runs() { jq -e --arg n "$1" --argjson a "$2" '.Manifests[] | select(.Name == $n) | .DeployTarget.UpdateCmdSpec.args == $a' "$tmp/json" >/dev/null; }

evaluate "$tmp/kind.yaml" VULNFEED_SRC=/nonexistent
check "a missing vulnfeed checkout stops Tilt and names the override" \
	refused_with "vulnfeed checkout not found at /nonexistent (set VULNFEED_SRC)"

evaluate "$tmp/kind.yaml" CLIENT_SRC=/nonexistent
check "a missing client checkout stops Tilt and names the override" \
	refused_with "vulnfeed-client checkout not found at /nonexistent (set CLIENT_SRC)"

evaluate "$tmp/kind.yaml" SDK_SRC=/nonexistent
check "a missing SDK checkout stops Tilt and names the override" \
	refused_with "vulnfeed-sdk checkout not found at /nonexistent (set SDK_SRC)"

evaluate "$tmp/other.yaml"
check "a kube context other than kind-vulnfeed is refused" refused_with "refusing to deploy"

evaluate "$tmp/kind.yaml"
check "valid checkouts and the kind-vulnfeed context load" loaded
for name in vulnfeed-images vulnfeed vulnfeed-client smoke; do
	check "defines the $name resource" says "\"$name\""
done
for name in vulnfeed-postgresql vulnfeed-ingest vulnfeed-ingest-refresh vulnfeed-ingest-refresh-now; do
	check "has no $name resource" lacks "\"$name\""
done
check "loads serve and the data image into kind" runs vulnfeed-images '["scripts/load-images.sh","vulnfeed","localhost/vulnfeed:0.1.3","localhost/vulnfeed-data:0.1.3"]'
check "  … restarting serve in the namespace it deploys to" says "KUBE_NAMESPACE=default"
check "builds the client" builds localhost/vulnfeed-client
check "doesn't build serve by default (it loads the 0.1.3 image)" doesnt_build localhost/vulnfeed
# Every object belongs to a named resource (e.g. the config ConfigMap).
# shellcheck disable=SC2329
no_uncategorized() { ! says '"uncategorized"'; }
check "leaves no object uncategorized" no_uncategorized
# The charts' defaults pull from GHCR by digest; the local stack must not.
check "runs no published image (the charts' defaults)" lacks "ghcr.io/"

evaluate "$tmp/kind.yaml" -- --from-source
check "--from-source loads" loaded
check "--from-source builds serve from the vulnfeed checkout" builds localhost/vulnfeed
check "--from-source loads only the data image, not serve" runs vulnfeed-images '["scripts/load-images.sh","vulnfeed","localhost/vulnfeed-data:0.1.3"]'

evaluate "$tmp/kind.yaml" VULNFEED_IMAGE_TAG=local
check "VULNFEED_IMAGE_TAG picks the tag it loads" runs vulnfeed-images '["scripts/load-images.sh","vulnfeed","localhost/vulnfeed:local","localhost/vulnfeed-data:local"]'
check "  … and the tag the chart mounts" says "reference: localhost/vulnfeed-data:local"

exit $fail
