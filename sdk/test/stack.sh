#!/usr/bin/env bash
# Run a command while the local integration stack (test/compose.yaml) serves the
# snapshot on 127.0.0.1:8080 (full) and 127.0.0.1:8081 (partial), and stop the
# stack on every exit path (add-integration-testing design D3; local only,
# ADR-0017, ADR-0022). Usage: test/stack.sh <command> [args]; ENGINE picks podman or docker.
# VULNFEED_FULL_PORT and VULNFEED_PARTIAL_PORT move the two API ports, for a
# machine that already serves something on 8080; the command gets VULNFEED_URL
# and VULNFEED_PARTIAL_URL for whichever ports are used. STACK_READY_WITHIN
# (seconds, default 120) is for tools/sdktool/repocheck/stack_test.go only, which
# runs this script with a fake engine to test its timeout path. FROM_SOURCE=1
# runs SERVER_IMAGE (default localhost/vulnfeed:local, which make FROM_SOURCE=1
# builds from ../server/Dockerfile) instead of the image spec/spec.lock records
# (MR-SDK-025).
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
engine=${ENGINE:-podman}
log="$root/build/stack.log"
ready_within=${STACK_READY_WITHIN:-120}
export VULNFEED_FULL_PORT=${VULNFEED_FULL_PORT:-8080}
export VULNFEED_PARTIAL_PORT=${VULNFEED_PARTIAL_PORT:-8081}
export VULNFEED_URL="http://127.0.0.1:$VULNFEED_FULL_PORT"
export VULNFEED_PARTIAL_URL="http://127.0.0.1:$VULNFEED_PARTIAL_PORT"

if [ $# -eq 0 ]; then
	echo "usage: test/stack.sh <command> [args]" >&2
	exit 2
fi

if [ "${FROM_SOURCE:-}" = 1 ]; then
	serve_image=${SERVER_IMAGE:-localhost/vulnfeed:local}
else
	serve_image=$("$root/build/sdktool" lock image serve) || exit 1
fi
export VULNFEED_SERVE_IMAGE="$serve_image"

compose() { "$engine" compose -f "$root/test/compose.yaml" "$@"; }

for port in "$VULNFEED_FULL_PORT" "$VULNFEED_PARTIAL_PORT"; do
	if curl -s -o /dev/null --max-time 2 "http://127.0.0.1:$port/"; then
		echo "stack: something already answers on 127.0.0.1:$port; stop it, or move the stack with VULNFEED_FULL_PORT and VULNFEED_PARTIAL_PORT" >&2
		exit 1
	fi
done

stop() {
	compose down --volumes --timeout 10 >>"$log" 2>&1
}
trap stop EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir -p "$root/build"
: >"$log"
fail() {
	echo "stack: $1; every service log follows" >&2
	compose logs --no-color >&2 2>&1
	exit 1
}

echo "stack: starting $VULNFEED_SERVE_IMAGE on the local snapshot"
compose up -d >>"$log" 2>&1 || fail "compose up failed (build/stack.log)"
started=$(date +%s)

ready=""
deadline=$((started + ready_within))
while [ "$(date +%s)" -lt "$deadline" ]; do
	full=$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$VULNFEED_URL/readyz")
	partial=$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$VULNFEED_PARTIAL_URL/readyz")
	if [ "$full" = 200 ] && [ "$partial" = 200 ]; then
		ready=yes
		break
	fi
	sleep 1
done
[ -n "$ready" ] || fail "both API instances were not ready within $ready_within seconds (full $full, partial $partial)"
echo "stack: ready in $(($(date +%s) - started)) s"

"$@"
