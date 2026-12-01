#!/usr/bin/env bash
# Run a command while a Prism mock of spec/upstream/openapi.yaml listens on
# 127.0.0.1:4010, and stop the mock on every exit path (add-contract-testing
# design D2, ADR-0018). Usage: test/prism/with-mock.sh <command> [args]
set -u

root=$(cd "$(dirname "$0")/../.." && pwd)
here="$root/test/prism"
host=127.0.0.1
port=4010
url="http://$host:$port"
log="$root/build/prism.log"
probe="$url/v1/sources"
run=""
command -v mise >/dev/null 2>&1 && run="mise exec --"

if [ $# -eq 0 ]; then
	echo "usage: test/prism/with-mock.sh <command> [args]" >&2
	exit 2
fi

if curl -s -o /dev/null --max-time 2 "$url/"; then
	echo "with-mock: something already answers on $host:$port; stop it first" >&2
	exit 1
fi

# Prism is pinned by test/prism/pnpm-lock.yaml (ADR-0018, ADR-0020).
if [ ! -d "$here/node_modules" ] || [ "$here/pnpm-lock.yaml" -nt "$here/node_modules" ]; then
	(cd "$here" && $run pnpm install --frozen-lockfile --silent) || {
		echo "with-mock: pnpm install in test/prism failed" >&2
		exit 1
	}
	touch "$here/node_modules"
fi

mkdir -p "$root/build"
spec=spec/upstream/openapi.yaml
# The seed makes "Prefer: dynamic=true" answers repeatable; only searchCpes asks
# for one (tests/README.md, "searchCpes uses a dynamic mock body").
seed=vulnfeed-sdk
echo "with-mock: prism mock $spec on $host:$port, seed $seed" >"$log"
(cd "$root" && exec $run node "$here/node_modules/@stoplight/prism-cli/dist/index.js" \
	mock -h "$host" -p "$port" --seed "$seed" "$spec") >>"$log" 2>&1 &
pid=$!

stop() {
	kill "$pid" 2>/dev/null
	wait "$pid" 2>/dev/null
}
trap stop EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

ready=""
for _ in $(seq 1 120); do
	if curl -s -o /dev/null --max-time 2 "$probe"; then
		ready=yes
		break
	fi
	if ! kill -0 "$pid" 2>/dev/null; then
		break
	fi
	sleep 0.5
done
if [ -z "$ready" ]; then
	echo "with-mock: Prism did not answer on $probe within 60 seconds; end of build/prism.log:" >&2
	tail -n 20 "$log" >&2
	exit 1
fi

"$@"
