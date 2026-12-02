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
printf 'FROM scratch AS serve\nFROM scratch AS ingest\n' >"$vf/vulnfeed/Dockerfile"
printf 'FROM scratch\n' >"$vf/vulnfeed-client/Dockerfile"

# evaluate <kubeconfig> [VAR=value...]: runs tiltfile-result against the
# stand-in siblings (any *_SRC from the caller's environment is dropped);
# output in $tmp/out, exit code in $rc.
evaluate() {
	local kc=$1
	shift
	(cd "$root" && env -u VULNFEED_SRC -u CLIENT_SRC -u SDK_SRC \
		KUBECONFIG="$kc" VF_ROOT="$vf" "$@" tilt alpha tiltfile-result -f Tiltfile) >"$tmp/out" 2>&1
	rc=$?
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
for name in vulnfeed-postgresql vulnfeed vulnfeed-ingest vulnfeed-ingest-refresh vulnfeed-ingest-refresh-now vulnfeed-client smoke; do
	check "defines the $name resource" says "\"$name\""
done
# Every object belongs to a named resource (e.g. the PostgreSQL data claim).
# shellcheck disable=SC2329
no_uncategorized() { ! says '"uncategorized"'; }
check "leaves no object uncategorized" no_uncategorized

exit $fail
