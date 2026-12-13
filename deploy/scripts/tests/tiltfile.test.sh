#!/usr/bin/env bash
# Tests for the Tiltfile (at the repository root), evaluated from there with
# `tilt alpha tiltfile-result` (load time only: no cluster and no image
# builds). Needs tilt and helm on PATH (run through make, or mise exec). The
# component directories are stand-ins under a temp directory (REPO_ROOT), so
# the test doesn't depend on what the real server/, web/ and sdk/ contain; one
# case runs against the real repository.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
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

# Stand-in components: just the marker each checkout() call looks for.
vf="$tmp/vf"
mkdir -p "$vf/server" "$vf/web" "$vf/sdk/examples/go/kb-superseded"
printf 'FROM scratch AS serve\n' >"$vf/server/Dockerfile"
printf 'FROM scratch\n' >"$vf/web/Dockerfile"
# The client build's context allow-list, which Tilt reads next to the Dockerfile.
printf '*\n!web/**\n' >"$vf/web/Dockerfile.dockerignore"

# evaluate <kubeconfig> [VAR=value...] [-- <Tiltfile args>]: runs
# tiltfile-result with REPO_ROOT at the stand-in components (any *_SRC or
# VULNFEED_IMAGE_TAG from the caller's environment is dropped; REPO_ROOT= with
# no value falls back to git's top level); the JSON in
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
		KUBECONFIG="$kc" REPO_ROOT="$vf" ${vars[@]+"${vars[@]}"} tilt alpha tiltfile-result -f Tiltfile ${args[@]+"${args[@]}"}) >"$tmp/json" 2>"$tmp/log"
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
# builds <image> [<context dir> <ignore pattern>]: Tilt builds <image> (an
# image target with that selector), and when given, from that build context
# with that pattern among the ignores it takes from <Dockerfile>.dockerignore.
# shellcheck disable=SC2329
builds() {
	jq -e --arg i "$1" --arg c "${2-}" --arg p "${3-}" '[.Manifests[].ImageTargets[]? | select(.selector == $i)
		| select($c == "" or .BuildDetails.context == $c)
		| select($p == "" or ([.BuildDetails.contextIgnores[].patterns[]?] | index($p) != null))] | length > 0' "$tmp/json" >/dev/null
}
# shellcheck disable=SC2329
doesnt_build() { loaded && ! builds "$1"; }
# runs <resource> <JSON array>: the resource's command is exactly that argv
# (no shell in between).
# shellcheck disable=SC2329
runs() { jq -e --arg n "$1" --argjson a "$2" '.Manifests[] | select(.Name == $n) | .DeployTarget.UpdateCmdSpec.args == $a' "$tmp/json" >/dev/null; }

evaluate "$tmp/kind.yaml" VULNFEED_SRC=/nonexistent
check "a missing server checkout stops Tilt and names the override" \
	refused_with "server checkout not found at /nonexistent (set VULNFEED_SRC)"

evaluate "$tmp/kind.yaml" CLIENT_SRC=/nonexistent
check "a missing web checkout stops Tilt and names the override" \
	refused_with "web checkout not found at /nonexistent (set CLIENT_SRC)"

evaluate "$tmp/kind.yaml" SDK_SRC=/nonexistent
check "a missing SDK checkout stops Tilt and names the override" \
	refused_with "sdk checkout not found at /nonexistent (set SDK_SRC)"

evaluate "$tmp/kind.yaml" REPO_ROOT="$tmp/empty"
check "a REPO_ROOT without the components stops Tilt, naming where it looked" \
	refused_with "server checkout not found at $tmp/empty/server (set VULNFEED_SRC)"

# Without REPO_ROOT the components are found from git's top level, i.e. inside
# the repository this script is in (a worktree resolves to its own tree).
top=$(cd "$root" && git rev-parse --show-toplevel)
evaluate "$tmp/kind.yaml" REPO_ROOT=
check "with no REPO_ROOT, loads from the repository's own server/, web/ and sdk/" loaded
# The quotes anchor the whole value: smoke's env holds exactly this path, so a
# lookup above the repository (or a longer path) can't match.
check "  … serve and smoke use server/ and sdk/ of that repository, not a directory above it" \
	says "\"VULNFEED_SRC=$top/server\""
check "  … the client builds from the repository root with the real web/Dockerfile.dockerignore" \
	builds localhost/vulnfeed-client "$top" '!sdk/typescript-fetch/**'

# CLIENT_SRC only picks the Dockerfile (and its .dockerignore): the client's
# build context stays the repository root.
mkdir -p "$tmp/altweb"
printf 'FROM scratch\n# alt-client-dockerfile\n' >"$tmp/altweb/Dockerfile"
evaluate "$tmp/kind.yaml" CLIENT_SRC="$tmp/altweb"
check "CLIENT_SRC picks the client's Dockerfile" says "# alt-client-dockerfile"
check "  … and the build context is still the repository root" builds localhost/vulnfeed-client "$vf"

# make up runs this checkout's Tiltfile; REPO_ROOT (here, another tree) only
# moves where the components are found.
here_root=$(cd "$root" && pwd -P)
(cd "$root/deploy" && make -n up REPO_ROOT="$tmp/vf" TILT_DOCKER_HOST=unix:///nonexistent) >"$tmp/out" 2>&1
rc=$?
check "make up passes this checkout's Tiltfile, whatever REPO_ROOT is" says "--file '$here_root/Tiltfile'"
check "  … and not the one under REPO_ROOT" lacks "$tmp/vf/Tiltfile"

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
check "loads serve and the data image into kind" runs vulnfeed-images '["deploy/scripts/load-images.sh","vulnfeed","localhost/vulnfeed:0.1.3","localhost/vulnfeed-data:0.1.3"]'
check "  … restarting serve in the namespace it deploys to" says "KUBE_NAMESPACE=default"
check "builds the client" builds localhost/vulnfeed-client
check "  … from the repository root, taking its ignores from web/Dockerfile.dockerignore" \
	builds localhost/vulnfeed-client "$vf" '!web/**'
check "doesn't build serve by default (it loads the 0.1.3 image)" doesnt_build localhost/vulnfeed
# Every object belongs to a named resource (e.g. the config ConfigMap).
# shellcheck disable=SC2329
no_uncategorized() { ! says '"uncategorized"'; }
check "leaves no object uncategorized" no_uncategorized
# The charts' defaults pull from GHCR by digest; the local stack must not.
check "runs no published image (the charts' defaults)" lacks "ghcr.io/"

evaluate "$tmp/kind.yaml" -- --from-source
check "--from-source loads" loaded
check "--from-source builds serve from server/" builds localhost/vulnfeed
check "--from-source loads only the data image, not serve" runs vulnfeed-images '["deploy/scripts/load-images.sh","vulnfeed","localhost/vulnfeed-data:0.1.3"]'

evaluate "$tmp/kind.yaml" VULNFEED_IMAGE_TAG=local
check "VULNFEED_IMAGE_TAG picks the tag it loads" runs vulnfeed-images '["deploy/scripts/load-images.sh","vulnfeed","localhost/vulnfeed:local","localhost/vulnfeed-data:local"]'
check "  … and the tag the chart mounts" says "reference: localhost/vulnfeed-data:local"

exit $fail
