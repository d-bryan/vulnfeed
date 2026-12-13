#!/usr/bin/env bash
# Load local Podman images into a kind cluster's node, only when the node
# doesn't already have that exact image, and restart a deployment if anything
# was loaded. Tilt's vulnfeed-images resource runs it for the images make up
# uses but doesn't build (the 12 GB data image above all).
#
#   scripts/load-images.sh <cluster> <image>...
#
# Every image must be in Podman; a missing one fails before anything loads.
# For each image it prints one line:
#   present <image>   the node has the same image ID; nothing to do
#   loaded <image>    kind load docker-image copied it into the node
# The IDs are compared here (Podman's image ID against crictl's on the node)
# rather than read from kind's log, so a tag rebuilt with new content is
# always reloaded. A reused tag changes nothing in the Deployment, so after
# any load it restarts RESTART_DEPLOYMENT (when set and already deployed) and
# prints "restarted <deployment>"; when it can't find the deployment it says
# so on stderr and carries on (the first `make up` loads before deploying).
#
# Env: RESTART_DEPLOYMENT (optional), with KUBE_CONTEXT (required) and
# KUBE_NAMESPACE (default "default") naming where it runs. podman, kind and
# kubectl come from PATH. Single-node clusters only: the node is
# <cluster>-control-plane.
set -euo pipefail

[ $# -ge 2 ] || {
	echo "usage: scripts/load-images.sh <cluster> <image>..." >&2
	exit 2
}
cluster=$1
shift
node="$cluster-control-plane"
namespace=${KUBE_NAMESPACE:-default}
if [ -n "${RESTART_DEPLOYMENT:-}" ]; then
	: "${KUBE_CONTEXT:?KUBE_CONTEXT must be set with RESTART_DEPLOYMENT}"
fi

# Otherwise a stopped machine would read as "image not found" below.
if ! podman info >/dev/null 2>&1; then
	echo "load-images: Podman isn't reachable: start the machine (podman machine start) and try again" >&2
	exit 1
fi

# host_id <image>: Podman's image ID, or nothing when it isn't there.
host_id() { podman image inspect --format '{{.Id}}' "$1" 2>/dev/null || true; }

# The vulnfeed make target that builds just that image at its tag (make image
# and make image-data replace only their own tags). The data image needs an
# export first.
for image in "$@"; do
	if [ -z "$(host_id "$image")" ]; then
		case $image in
		*/vulnfeed-data:*) build="make export && make image-data IMAGE_TAG=${image##*:}" ;;
		*) build="make image IMAGE_TAG=${image##*:}" ;;
		esac
		echo "load-images: $image not found in Podman: build it in the vulnfeed checkout with: $build" >&2
		exit 1
	fi
done

loaded=0
for image in "$@"; do
	want=$(host_id "$image")
	have=$(podman exec "$node" crictl inspecti -o go-template --template '{{.status.id}}' "$image" 2>/dev/null || true)
	if [ "${have#sha256:}" = "${want#sha256:}" ]; then
		echo "present $image"
		continue
	fi
	kind load docker-image "$image" --name "$cluster"
	echo "loaded $image"
	loaded=1
done

if [ "$loaded" = 1 ] && [ -n "${RESTART_DEPLOYMENT:-}" ]; then
	if kubectl --context "$KUBE_CONTEXT" --namespace "$namespace" get deployment/"$RESTART_DEPLOYMENT" >/dev/null 2>&1; then
		kubectl --context "$KUBE_CONTEXT" --namespace "$namespace" rollout restart deployment/"$RESTART_DEPLOYMENT"
		echo "restarted $RESTART_DEPLOYMENT"
	else
		echo "load-images: not restarting deployment/$RESTART_DEPLOYMENT: not found in namespace $namespace (not deployed yet, or the cluster isn't reachable)" >&2
	fi
fi
