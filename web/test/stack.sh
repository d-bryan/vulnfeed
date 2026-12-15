#!/usr/bin/env bash
# Run a command while the web test stack (test/compose.yaml) serves the client
# on 127.0.0.1:18090 in front of a vulnfeed server holding the invented dataset,
# and stop the stack on every exit path.
# Usage: test/stack.sh <command> [args]; PODMAN picks podman or docker. The
# command gets VULNFEED_CLIENT_URL. VULNFEED_CLIENT_TEST_PORT moves the port.
# Both images must exist: make test-integration builds them. SERVER_IMAGE and
# CLIENT_IMAGE name them (default localhost/vulnfeed:local and
# localhost/vulnfeed-client:local). The dataset is the one make -C ../sdk
# dataset writes. STACK_READY_WITHIN (seconds, default 120) is how long the
# stack gets to answer.
# Do not run it at the same time as ../sdk/test/stack.sh on one checkout: both
# read sdk/build/dataset, which make dataset deletes and rewrites.
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
engine=${PODMAN:-podman}
dataset="$root/../sdk/build/dataset/full"
log="$root/test/stack.log"
ready_within=${STACK_READY_WITHIN:-120}
export VULNFEED_CLIENT_TEST_PORT=${VULNFEED_CLIENT_TEST_PORT:-18090}
export VULNFEED_CLIENT_URL="http://127.0.0.1:$VULNFEED_CLIENT_TEST_PORT"
export VULNFEED_SERVE_IMAGE=${SERVER_IMAGE:-localhost/vulnfeed:local}
export VULNFEED_CLIENT_IMAGE=${CLIENT_IMAGE:-localhost/vulnfeed-client:local}

if [ $# -eq 0 ]; then
	echo "usage: test/stack.sh <command> [args]" >&2
	exit 2
fi

# Checked before anything starts: a bind mount of a missing directory fails
# late, or, with Docker, creates it empty and root-owned.
if [ ! -d "$dataset" ]; then
	echo "stack: the dataset $dataset is missing; run: make -C sdk dataset" >&2
	exit 1
fi

compose() { "$engine" compose -f "$root/test/compose.yaml" "$@"; }

if curl -s -o /dev/null --max-time 2 "$VULNFEED_CLIENT_URL/"; then
	echo "stack: something already answers on 127.0.0.1:$VULNFEED_CLIENT_TEST_PORT; stop it, or move the stack with VULNFEED_CLIENT_TEST_PORT" >&2
	exit 1
fi

stop() {
	compose down --volumes --timeout 10 >>"$log" 2>&1
}
trap stop EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

: >"$log"
fail() {
	echo "stack: $1; every service log follows" >&2
	compose logs --no-color >&2 2>&1
	exit 1
}

echo "stack: starting $VULNFEED_CLIENT_IMAGE in front of $VULNFEED_SERVE_IMAGE"
compose up -d >>"$log" 2>&1 || fail "compose up failed (test/stack.log)"
started=$(date +%s)

status=""
ready=""
deadline=$((started + ready_within))
while [ "$(date +%s)" -lt "$deadline" ]; do
	status=$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$VULNFEED_CLIENT_URL/v1/sources")
	if [ "$status" = 200 ]; then
		ready=yes
		break
	fi
	sleep 1
done
[ -n "$ready" ] || fail "GET /v1/sources through the client did not return 200 within $ready_within seconds (last status $status)"
echo "stack: ready in $(($(date +%s) - started)) s"

"$@"
