#!/usr/bin/env bash
# Tests for scripts/load-images.sh with stub podman, kind and kubectl on PATH:
# nothing here reaches Podman or a cluster. The stubs log every call and
# answer from fixture files: host-ids and node-ids map an image to its ID
# (a missing line means "no such image"), and deployment-exists says whether
# `kubectl get deployment` succeeds.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

serve=localhost/vulnfeed:0.1.2
data=localhost/vulnfeed-data:0.1.2

mkdir -p "$tmp/bin"
cat >"$tmp/bin/podman" <<'EOF'
#!/usr/bin/env bash
echo "podman $*" >>"$STUB_DIR/calls"
img=${*: -1}
case "$1 $2" in
"info "*) [ "$(cat "$STUB_DIR/podman-up")" = yes ] ;;
"image inspect")
	id=$(awk -v i="$img" '$1 == i { print $2 }' "$STUB_DIR/host-ids")
	[ -n "$id" ] || { echo "Error: $img: image not known" >&2; exit 125; }
	echo "$id"
	;;
"exec "*)
	id=$(awk -v i="$img" '$1 == i { print $2 }' "$STUB_DIR/node-ids")
	[ -n "$id" ] || { echo "no such image \"$img\" present" >&2; exit 1; }
	echo "$id"
	;;
*) exit 1 ;;
esac
EOF
cat >"$tmp/bin/kind" <<'EOF'
#!/usr/bin/env bash
echo "kind $*" >>"$STUB_DIR/calls"
EOF
cat >"$tmp/bin/kubectl" <<'EOF'
#!/usr/bin/env bash
echo "kubectl $*" >>"$STUB_DIR/calls"
case " $* " in
*" get "*) [ "$(cat "$STUB_DIR/deployment-exists")" = yes ] ;;
esac
EOF
chmod +x "$tmp/bin/podman" "$tmp/bin/kind" "$tmp/bin/kubectl"

# setup <deployment exists: yes|no> [image host-id node-id]...: fresh fixtures
# ("-" for an ID leaves that image out).
setup() {
	rm -rf "$tmp/stub"
	mkdir -p "$tmp/stub"
	: >"$tmp/stub/calls"
	: >"$tmp/stub/host-ids"
	: >"$tmp/stub/node-ids"
	echo "$1" >"$tmp/stub/deployment-exists"
	echo yes >"$tmp/stub/podman-up"
	shift
	while [ $# -gt 0 ]; do
		[ "$2" = - ] || echo "$1 $2" >>"$tmp/stub/host-ids"
		[ "$3" = - ] || echo "$1 sha256:$3" >>"$tmp/stub/node-ids"
		shift 3
	done
}

# run <image>...: the script against the stubs, with KUBE_CONTEXT,
# KUBE_NAMESPACE and RESTART_DEPLOYMENT as Tilt sets them; stdout, stderr and
# the exit code in $out, $err and $rc.
run() {
	env PATH="$tmp/bin:$PATH" STUB_DIR="$tmp/stub" KUBE_CONTEXT=kind-vulnfeed KUBE_NAMESPACE=default RESTART_DEPLOYMENT=vulnfeed \
		"$root/scripts/load-images.sh" vulnfeed "$@" >"$tmp/out" 2>"$tmp/err"
	rc=$?
	out=$(cat "$tmp/out")
	err=$(cat "$tmp/err")
}

check() { # check <description> <condition...>
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc (exit $rc)"
		printf 'stdout:\n%s\nstderr:\n%s\ncalls:\n%s\n' "$out" "$err" "$(cat "$tmp/stub/calls")" | sed 's/^/     /'
		fail=1
	fi
}
# The conditions below are called through check's "$@", which shellcheck
# can't follow.
# shellcheck disable=SC2329
says() { grep -qF -- "$1" "$tmp/out"; }
# shellcheck disable=SC2329
called() { grep -qF -- "$1" "$tmp/stub/calls"; }
# shellcheck disable=SC2329
not_called() { ! called "$1"; }
# shellcheck disable=SC2329
exited() { [ "$rc" -eq "$1" ]; }
# shellcheck disable=SC2329
complains() { grep -qF -- "$1" "$tmp/err"; }
# shellcheck disable=SC2329
called_times() { [ "$(grep -cF -- "$2" "$tmp/stub/calls")" -eq "$1" ]; }

setup yes $serve aaa bbb $data - -
run $serve $data
check "fails naming a missing image" exited 1
check "  … with the image in the message" complains "load-images: $data not found in Podman"
check "  … and how to build just that image" complains "make export && make image-data IMAGE_TAG=0.1.2"
check "  … before loading anything" not_called "kind "

setup yes $serve - - $data ccc ddd
run $serve $data
check "fails naming a missing serve image" exited 1
check "  … with the image in the message" complains "load-images: $serve not found in Podman"
# vulnfeed's make image replaces only its own tags (SRV-06), so it is safe to
# point at.
check "  … and the make target that builds it at that tag" complains "make image IMAGE_TAG=0.1.2"
check "  … before loading anything" not_called "kind "

setup yes $serve aaa aaa
run $serve
check "skips an image the node already has" exited 0
check "  … printing present" says "present $serve"
check "  … without a kind load" not_called "kind "
check "  … or a restart" not_called "kubectl"

setup yes $data new old
run $data
check "reloads a changed image and restarts serve" exited 0
check "  … loading it into the cluster" called "kind load docker-image $data --name vulnfeed"
check "  … printing loaded" says "loaded $data"
check "  … restarting the deployment in the kind context and Tilt's namespace" called "kubectl --context kind-vulnfeed --namespace default rollout restart deployment/vulnfeed"
check "  … printing restarted" says "restarted vulnfeed"

setup yes $data new -
run $data
check "loads an image the node doesn't have" called "kind load docker-image $data --name vulnfeed"

setup no $data new old
run $data
check "loads without restarting when serve isn't deployed yet" exited 0
check "  … loading it" called "kind load docker-image $data"
check "  … with no restart" not_called "rollout restart"
check "  … saying why it didn't restart" complains "not restarting deployment/vulnfeed: not found in namespace default"

setup yes $serve aaa aaa
echo no >"$tmp/stub/podman-up"
run $serve
check "fails naming Podman when it can't be reached" exited 1
check "  … not as a missing image" complains "load-images: Podman isn't reachable"
check "  … and loads nothing" not_called "kind "

setup yes $serve s1 s0 $data d1 d0
run $serve $data
check "restarts once for several loaded images" called_times 1 "rollout restart"
check "  … after loading both" called_times 2 "kind load docker-image"

setup yes $serve aaa aaa
env PATH="$tmp/bin:$PATH" STUB_DIR="$tmp/stub" "$root/scripts/load-images.sh" vulnfeed >"$tmp/out" 2>"$tmp/err"
rc=$?
out=$(cat "$tmp/out")
err=$(cat "$tmp/err")
check "without images: exit 2" exited 2
check "  … printing usage" complains usage

exit $fail
