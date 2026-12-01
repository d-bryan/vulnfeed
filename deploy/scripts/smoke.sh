#!/usr/bin/env bash
# Smoke checks against the running local stack, through Tilt's port-forwards.
# Tilt runs this (the smoke resource) once the first load is done and the
# client is up; `make e2e` fails if it fails.
#
#   1. vulnfeed's examples/check-sources.sh: every enabled source is usable.
#   2. The SDK's Go kb-superseded example: KB5034441 is superseded (needs the
#      msrc data the dev set loads).
#   3. The client serves the app.
#   4. The client proxies /v1 to the API (nginx -> serve, in-cluster).
#
# Env: API_URL (default http://127.0.0.1:18080), CLIENT_URL (default
# http://127.0.0.1:3000), VULNFEED_SRC and SDK_SRC (the sibling checkouts).
# Needs bash, curl, jq and go.
set -euo pipefail

API_URL=${API_URL:-http://127.0.0.1:18080}
CLIENT_URL=${CLIENT_URL:-http://127.0.0.1:3000}
: "${VULNFEED_SRC:?VULNFEED_SRC must be set (the Tiltfile sets it)}"
: "${SDK_SRC:?SDK_SRC must be set (the Tiltfile sets it)}"

out=$(mktemp)
trap 'rm -f "$out"' EXIT

# pass <description>
pass() { echo "ok   $1"; }
# fail <description>: prints the captured output and stops.
fail() {
	echo "FAIL $1"
	sed 's/^/     /' "$out"
	exit 1
}

if VULNFEED_URL=$API_URL "$VULNFEED_SRC/examples/check-sources.sh" >"$out" 2>&1; then
	pass "check-sources.sh: every enabled source is usable"
else
	fail "check-sources.sh exited $?"
fi

if (cd "$SDK_SRC/examples/go/kb-superseded" && VULNFEED_URL=$API_URL go run . 5034441) >"$out" 2>&1 &&
	grep -qE '^KB5034441 is superseded; newest replacement: KB[0-9]+$' "$out"; then
	pass "SDK kb-superseded: $(cat "$out")"
else
	fail "SDK kb-superseded did not report KB5034441 as superseded"
fi

if curl -fsS "$CLIENT_URL/" >"$out" 2>&1 && grep -qF '<div id="root">' "$out"; then
	pass "client serves the app at $CLIENT_URL/"
else
	fail "client did not serve the app at $CLIENT_URL/"
fi

if curl -fsS "$CLIENT_URL/v1/sources" >"$out" 2>&1 && jq -e '.items | length > 0' "$out" >/dev/null 2>&1; then
	pass "client proxies /v1/sources to the API"
else
	fail "client did not proxy /v1/sources to the API"
fi
