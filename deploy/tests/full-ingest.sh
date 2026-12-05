#!/usr/bin/env bash
# Full real ingests on the vulnfeed-test compose project (deploy/tests/README.md).
#
#   deploy/tests/full-ingest.sh [--keep] [--interval SECONDS] [INGEST_ARGS]...
#
# Each INGEST_ARGS is one quoted `vulnfeed ingest` argument list, run in
# order: "cve" "cpe" by default (every default feed). Examples:
#
#   deploy/tests/full-ingest.sh                       # ingest cve, then cpe
#   deploy/tests/full-ingest.sh oval msrc
#   deploy/tests/full-ingest.sh "cve --feed nvd"
#   deploy/tests/full-ingest.sh --keep cve            # leave the stack up
#   deploy/tests/full-ingest.sh --down                # remove a kept stack
#
# It builds its own images (localhost/vulnfeed:test,
# localhost/vulnfeed-ingest:test) from the repository's Dockerfile, starts
# PostgreSQL and serve under the project vulnfeed-test with throwaway
# passwords, publishes the API on 127.0.0.1:${VULNFEED_TEST_PORT:-18080}
# only, runs each ingest while sampling its container's peak memory and /tmp
# use, prints each item's outcome, the PostgreSQL schema sizes, the sizes of
# oval, msrc and cpe under storage.dir (du of the vfdata volume) and GET
# /v1/sources, and removes the project with its volume (down -v) and its two
# images unless --keep is given.
#
# It reaches the real network: the ingests fetch the upstream feeds. It
# never names the projects vulnfeed, vulnfeed-local or vulnfeed-e2e, or
# their volumes. Uses `podman compose` when available, else `docker
# compose` (override with COMPOSE="docker compose").
set -euo pipefail
cd "$(dirname "$0")/../.."

PROJECT=vulnfeed-test
PORT=${VULNFEED_TEST_PORT:-18080}
INTERVAL=5
KEEP=0
DOWN=0
# A kept stack's settings, so --down (and the README's compose commands)
# can reach it. Git-ignored.
KEPT_ENV=deploy/tests/.env

while [ $# -gt 0 ]; do
	case "$1" in
	--keep) KEEP=1 ;;
	--down) DOWN=1 ;;
	--interval)
		INTERVAL=${2:?--interval needs a number of seconds}
		shift
		;;
	-h | --help)
		sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'
		exit 0
		;;
	--*)
		echo "full-ingest: unknown option $1" >&2
		exit 2
		;;
	*) break ;;
	esac
	shift
done
if [ $# -eq 0 ]; then
	set -- cve cpe
fi
case "$PORT" in
'' | *[!0-9]*)
	echo "full-ingest: VULNFEED_TEST_PORT must be a port number" >&2
	exit 2
	;;
esac
if [ "$PORT" = 8080 ]; then
	echo "full-ingest: port 8080 belongs to vulnfeed-local and make e2e; choose another VULNFEED_TEST_PORT" >&2
	exit 2
fi

if [ -z "${COMPOSE:-}" ]; then
	if command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
		COMPOSE="podman compose"
	else
		COMPOSE="docker compose"
	fi
fi
ENGINE=${COMPOSE%% *}

compose() {
	$COMPOSE -p "$PROJECT" -f deploy/compose.yaml -f deploy/tests/compose.yaml --env-file "$envfile" "$@"
}

if [ "$DOWN" = 1 ]; then
	if [ ! -f "$KEPT_ENV" ]; then
		echo "full-ingest: no kept stack ($KEPT_ENV is missing)" >&2
		exit 1
	fi
	envfile=$KEPT_ENV
	compose --profile ingest down -v
	rm -f "$KEPT_ENV"
	exit 0
fi

# A stack left by --keep has other passwords; never start over it.
if [ -n "$($ENGINE ps -a -q --filter "label=com.docker.compose.project=$PROJECT")" ] ||
	$ENGINE volume inspect "${PROJECT}_pgdata" >/dev/null 2>&1; then
	echo "full-ingest: project $PROJECT already exists; remove it first with deploy/tests/full-ingest.sh --down" >&2
	exit 1
fi
if (exec 3<>"/dev/tcp/127.0.0.1/$PORT") 2>/dev/null; then
	echo "full-ingest: port $PORT is already in use; refusing to start (set VULNFEED_TEST_PORT)" >&2
	exit 1
fi

umask 077
envfile=$(mktemp)
results=$(mktemp -d "${TMPDIR:-/tmp}/vulnfeed-full-ingest.XXXXXX")
cleanup() {
	if [ "$KEEP" = 1 ]; then
		cp "$envfile" "$KEPT_ENV"
		echo "full-ingest: stack kept; remove it with deploy/tests/full-ingest.sh --down"
	else
		compose --profile ingest down -v >/dev/null 2>&1 || true
		# Its own two images only; the build cache stays for the next run.
		$ENGINE rmi localhost/vulnfeed:test localhost/vulnfeed-ingest:test >/dev/null 2>&1 || true
	fi
	rm -f "$envfile"
	echo "full-ingest: logs and samples in $results"
}
trap cleanup EXIT

# Test-only passwords, new for every run.
{
	echo "POSTGRES_PASSWORD=test-only-$(openssl rand -hex 16)"
	echo "VULNFEED_INGEST_PASSWORD=test-only-$(openssl rand -hex 16)"
	echo "VULNFEED_SERVE_PASSWORD=test-only-$(openssl rand -hex 16)"
	echo "VULNFEED_TEST_PORT=$PORT"
	# The settings file, relative to deploy/: deploy/config.yaml (defaults)
	# unless VULNFEED_CONFIG_FILE names another.
	echo "VULNFEED_CONFIG_FILE=${VULNFEED_CONFIG_FILE:-./config.yaml}"
} >"$envfile"

echo "full-ingest: building localhost/vulnfeed:test and localhost/vulnfeed-ingest:test"
compose build vulnfeed >"$results/build.log" 2>&1
compose --profile ingest build ingest >>"$results/build.log" 2>&1
echo "full-ingest: starting project $PROJECT (API on 127.0.0.1:$PORT)"
compose up --wait --quiet-pull postgres vulnfeed >"$results/up.log" 2>&1

# sample <container> <file>: one line per INTERVAL while the container runs:
# seconds since start, cgroup memory.peak in bytes, the cgroup's current
# anonymous memory in bytes (memory.stat anon), /tmp in KiB. memory.peak
# also counts the page cache of what ingest writes under /tmp, so it reads
# higher than the process's own memory; anon leaves the cache out.
sample() {
	local ctr=$1 out=$2 start
	start=$(date +%s)
	until $ENGINE container inspect "$ctr" >/dev/null 2>&1; do
		sleep 1
	done
	# The run's own clock starts with the container.
	start=$(date +%s)
	while $ENGINE container inspect "$ctr" >/dev/null 2>&1; do
		# shellcheck disable=SC2016 # expanded by the container's shell
		$ENGINE exec "$ctr" sh -c 'echo "$(cat /sys/fs/cgroup/memory.peak 2>/dev/null || echo 0) $(sed -n "s/^anon //p" /sys/fs/cgroup/memory.stat 2>/dev/null || echo 0) $(du -sk /tmp 2>/dev/null | cut -f1)"' 2>/dev/null |
			sed "s/^/$(($(date +%s) - start)) /" >>"$out" || true
		sleep "$INTERVAL"
	done
}

failed=0
n=0
for args in "$@"; do
	n=$((n + 1))
	ctr="${PROJECT}-ingest-run-$n"
	log="$results/ingest-$n.log"
	samples="$results/ingest-$n.samples"
	echo "full-ingest: ingest $args"
	sample "$ctr" "$samples" &
	sampler=$!
	start=$(date +%s)
	# shellcheck disable=SC2086 # each argument list is split on purpose
	if compose run --rm --name "$ctr" ingest $args >"$log" 2>&1; then
		code=0
	else
		code=$?
		failed=$((failed + 1))
	fi
	elapsed=$(($(date +%s) - start))
	# The container is gone (--rm); stop the sampler, also when the
	# container never started.
	kill "$sampler" 2>/dev/null || true
	wait "$sampler" 2>/dev/null || true

	gib() { awk -v c="$1" -v d="$2" '$c > m { m = $c } END { printf "%.2f GiB", m / d }' "$samples" 2>/dev/null || echo "n/a"; }
	echo "  exit $code after ${elapsed}s; peak memory.peak $(gib 2 1073741824), peak anon $(gib 3 1073741824), peak /tmp $(gib 4 1048576) (sampled every ${INTERVAL}s)"
	# One line per item: loaded with its duration, or failed with its error.
	if command -v jq >/dev/null 2>&1; then
		jq -rR 'fromjson? | select((.msg // "") | test("^item (loaded|failed)"))
			| "    \(.item): \(.msg) \(.duration // "") \((.error // "")[0:300])"' "$log" || true
	else
		grep -E '"msg":"item (loaded|failed)' "$log" | cut -c1-400 | sed 's/^/    /' || true
	fi
	if grep -q 'insecure file path' "$log"; then
		echo "  WARNING: an archive entry was refused as an insecure file path (see $log)"
	fi
done

# msrc, oval and cpe store their data as SQLite generations under storage.dir,
# not in PostgreSQL, so they have no schema to size.
echo "full-ingest: schema sizes (PostgreSQL; msrc, oval and cpe are not in it)"
compose exec -T postgres psql --no-psqlrc -U postgres -d vulnfeed -At -F ' ' -c \
	"SELECT n.nspname, pg_size_pretty(sum(pg_total_relation_size(c.oid))::bigint)
	 FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
	 WHERE n.nspname IN ('cve', 'meta') AND c.relkind IN ('r', 'm')
	 GROUP BY n.nspname ORDER BY n.nspname" 2>/dev/null | sed 's/^/  /' || true

# The vfdata volume is read through a container of the ingest image (it has a
# shell; serve's has none), read-only and removed at once, so that `down -v`
# can still remove the volume. A generation's size is its whole item: the
# previous generation, kept for in-flight readers, is counted too.
echo "full-ingest: storage.dir sizes (the vfdata volume)"
# shellcheck disable=SC2016 # expanded by the container's shell
$ENGINE run --rm --network none -v "${PROJECT}_vfdata:/var/lib/vulnfeed:ro" --entrypoint sh \
	localhost/vulnfeed-ingest:test -c '
		cd /var/lib/vulnfeed 2>/dev/null || exit 0
		for d in oval msrc cpe; do [ -d "$d" ] && du -sh "$d"; done
		for s in oval cpe; do [ -d "$s" ] && for d in "$s"/*/; do du -sh "${d%/}"; done; done
		true' 2>/dev/null | sed 's/^/  /' || true

echo "full-ingest: GET /v1/sources"
sources=$(curl -s --max-time 30 "http://127.0.0.1:$PORT/v1/sources" || true)
printf '%s\n' "$sources" >"$results/sources.json"
if command -v jq >/dev/null 2>&1; then
	jq -r '.items[] | "  \([.source, .feed, .release] | map(select(. != null)) | join("/")): \(.status) \(.upstreamVersion // "")"' \
		"$results/sources.json" 2>/dev/null || printf '%s\n' "$sources"
else
	printf '%s\n' "$sources"
fi

if [ "$failed" -gt 0 ]; then
	echo "full-ingest: $failed ingest run(s) exited non-zero" >&2
	exit 1
fi
echo "full-ingest: every ingest run exited 0"
