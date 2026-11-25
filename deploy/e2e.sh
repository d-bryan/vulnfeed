#!/usr/bin/env bash
# End-to-end check of the compose deployment: TEST-018 (loopback only by
# default) and TEST-017 in part (compose comes up and serves). Run from
# anywhere; uses `podman compose` when available, else `docker compose`
# (override with COMPOSE="docker compose").
#
# It uses its own compose project (vulnfeed-e2e) and throwaway passwords,
# refuses to start if port 8080 is taken, and always removes what it created.
set -euo pipefail
cd "$(dirname "$0")/.."

PROJECT=vulnfeed-e2e
PORT=8080

if [ -z "${COMPOSE:-}" ]; then
	if command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
		COMPOSE="podman compose"
	else
		COMPOSE="docker compose"
	fi
fi
ENGINE=${COMPOSE%% *}

if (exec 3<>"/dev/tcp/127.0.0.1/$PORT") 2>/dev/null; then
	echo "e2e: port $PORT is already in use; refusing to start" >&2
	exit 1
fi

envfile=$(mktemp)
compose() { $COMPOSE -p "$PROJECT" -f deploy/compose.yaml --env-file "$envfile" "$@"; }
cleanup() {
	compose --profile ingest down -v >/dev/null 2>&1 || true
	rm -f "$envfile"
}
trap cleanup EXIT

umask 077
{
	echo "POSTGRES_PASSWORD=$(openssl rand -hex 16)"
	echo "VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 16)"
	echo "VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 16)"
} >"$envfile"

failures=0
check() { # check <name> <command...>
	local name=$1
	shift
	if "$@"; then
		echo "PASS  $name"
	else
		echo "FAIL  $name"
		failures=$((failures + 1))
	fi
}

echo "e2e: starting with $COMPOSE (project $PROJECT)"
compose up --build --wait --quiet-pull >/dev/null

base="http://127.0.0.1:$PORT"
ready=0
for _ in $(seq 1 60); do
	if [ "$(curl -s -o /dev/null -w '%{http_code}' "$base/readyz")" = 200 ]; then
		ready=1
		break
	fi
	sleep 1
done

check "GET /healthz on 127.0.0.1 is 200" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/healthz")" = 200
check "GET /readyz on 127.0.0.1 is 200 once PostgreSQL answers" test "$ready" = 1

# TEST-018: no host port for PostgreSQL; the API refused on the host's own
# network address.
# `compose port` prints ":0" (exit 0) for a port with no host mapping.
pg_port=$(compose port postgres 5432 2>/dev/null || true)
check "PostgreSQL has no host port (compose port: '${pg_port}')" \
	bash -c "[ -z '$pg_port' ] || [ '${pg_port##*:}' = 0 ]"
addr=$(ipconfig getifaddr en0 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}' || true)
if [ -n "$addr" ]; then
	check "API refused on host address $addr:$PORT" \
		bash -c "! curl -s --max-time 3 -o /dev/null http://$addr:$PORT/healthz"
else
	echo "SKIP  API refused on the host's network address (no non-loopback address found)"
fi

# Ingest runs as its own one-shot service; serve holds no ingest credentials.
set +e
compose run --rm ingest cve >/dev/null 2>&1
ingest_code=$?
set -e
check "compose run --rm ingest cve exits 2 (no source modules yet)" test "$ingest_code" = 2
serve_id=$(compose ps -q vulnfeed)
check "serve container holds no ingest credentials" \
	bash -c "! $ENGINE inspect --format '{{range .Config.Env}}{{println .}}{{end}}' $serve_id | grep -q INGEST"

if [ "$failures" -gt 0 ]; then
	echo "e2e: $failures check(s) failed" >&2
	exit 1
fi
echo "e2e: all checks passed"
