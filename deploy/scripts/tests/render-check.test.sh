#!/usr/bin/env bash
# Tests for scripts/render-check.sh against throwaway charts. Needs helm and
# kubeconform on PATH (run through make, or mise exec) and network access for
# kubeconform's schemas on the first run.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
: "${KUBE_VERSION:=1.37.0}"
export KUBE_VERSION
fail=0

digest=sha256:0000000000000000000000000000000000000000000000000000000000000000

# chart <name> <manifest>: a chart with one template and empty values files.
chart() {
	mkdir -p "$tmp/charts/$1/templates" "$tmp/values/ci" "$tmp/values/dev"
	printf 'apiVersion: v2\nname: %s\nversion: 0.1.0\n' "$1" >"$tmp/charts/$1/Chart.yaml"
	printf '%s\n' "$2" >"$tmp/charts/$1/templates/main.yaml"
	printf '{}\n' >"$tmp/values/ci/minimal-$1.yaml"
	printf '{}\n' >"$tmp/values/dev/$1.yaml"
}

pod() { # pod <image>
	printf 'apiVersion: v1\nkind: Pod\nmetadata:\n  name: p\nspec:\n  containers:\n    - name: c\n      image: %s\n' "$1"
}

imgvol() { # imgvol <reference>: a pinned pod with an image volume of <reference>
	pod "docker.io/library/busybox:1.37@$digest"
	printf '      volumeMounts:\n        - name: d\n          mountPath: /d\n  volumes:\n    - name: d\n      image:\n        reference: %s\n' "$1"
}

chart good "$(pod "docker.io/library/busybox:1.37@$digest")
---
$(pod localhost/thing:dev)
---
apiVersion: v1
kind: Service
metadata:
  name: s
spec:
  type: ClusterIP
  ports:
    - port: 80"
chart unpinned "$(pod docker.io/library/busybox:1.37)"
chart volume-unpinned "$(imgvol docker.io/library/busybox:1.37.0)"
chart volume-local "$(imgvol localhost/x:1)"
chart nodeport "apiVersion: v1
kind: Service
metadata:
  name: s
spec:
  type: NodePort
  ports:
    - port: 80"
chart invalid "apiVersion: v1
kind: Service
metadata:
  name: s
spec:
  notAField: true
  ports:
    - port: 80"

run() { # run <expected rc: 0|nonzero> <expected output regex> <description> <chart...>
	local want=$1 pattern=$2 desc=$3 out rc
	shift 3
	out=$(CHARTS_DIR="$tmp/charts" VALUES_DIR="$tmp/values" "$root/scripts/render-check.sh" "$@" 2>&1)
	rc=$?
	if { [ "$want" = 0 ] && [ $rc -ne 0 ]; } || { [ "$want" != 0 ] && [ $rc -eq 0 ]; }; then
		echo "FAIL $desc: exit $rc"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	elif ! printf '%s\n' "$out" | grep -qE -- "$pattern"; then
		echo "FAIL $desc: output lacks /$pattern/"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	else
		echo "ok   $desc"
	fi
}

run 0 'render-check: ok' "a pinned, ClusterIP-only chart passes" good
run nonzero 'unpinned image docker.io/library/busybox:1.37 ' "an image without a digest fails" unpinned
run nonzero 'unpinned image docker.io/library/busybox:1.37.0 ' "an image volume without a digest fails" volume-unpinned
run 0 'render-check: ok' "an image volume of a localhost/ image passes" volume-local
run nonzero 'Service of type NodePort' "a NodePort Service fails with the minimal values" nodeport
run nonzero 'kubeconform' "a manifest kubeconform rejects fails" invalid

exit $fail
