#!/usr/bin/env bash
# make nginx-test: checks how the image's nginx template uses its NGINX_*
# variables. It builds the image, runs it the way compose does (read-only
# root, tmpfs /tmp) on a random loopback port, and checks:
#   - by default, Host localhost gets 200 and any other Host gets 421;
#   - NGINX_SERVER_NAMES adds names nginx answers to;
#   - NGINX_VULNFEED_UPSTREAM is the /v1 upstream; its default is
#     http://vulnfeed:8080, the compose service.
# The image builds with the repository root as its context (web/Dockerfile).
# Needs Podman (or PODMAN pointing at a compatible CLI). Not part of
# `make check`, since it builds and runs containers; CI runs it in ci.yml's
# integration-web job with PODMAN=docker.
set -euo pipefail

PODMAN=${PODMAN:-podman}
image=localhost/vulnfeed-client:nginx-test
root=$(cd "$(dirname "$0")/.." && pwd)
repo=$(cd "$root/.." && pwd)
fail=0

# Every container this run starts carries this label, and cleanup removes by
# it. start() runs in a subshell ($(...)), so a list kept in a variable there
# would never reach this trap. The value is per run, so two runs at once don't
# remove each other's containers.
label="vulnfeed-client.nginx-test=$$"

ours() {
	"$PODMAN" ps -aq --filter "label=$label"
}

cleanup() {
	local ids
	ids=$(ours)
	if [ -n "$ids" ]; then
		# shellcheck disable=SC2086 # one id per word
		"$PODMAN" rm -f $ids >/dev/null 2>&1 || true
	fi
}
trap cleanup EXIT

echo "building $image"
"$PODMAN" build -q -f "$root/Dockerfile" -t "$image" "$repo" >/dev/null

# start [NAME=value...]: runs the image and prints its container id once
# nginx answers.
start() {
	local args=() e id port
	for e in "$@"; do args+=(-e "$e"); done
	id=$("$PODMAN" run -d --label "$label" --read-only --tmpfs /tmp -p 127.0.0.1::8080 ${args[@]+"${args[@]}"} "$image")
	port=$("$PODMAN" port "$id" 8080 | head -n 1 | sed 's/.*://')
	for _ in $(seq 1 30); do
		if curl -s -o /dev/null "http://127.0.0.1:$port/"; then
			echo "$id $port"
			return 0
		fi
		sleep 0.5
	done
	echo "nginx did not answer on port $port" >&2
	"$PODMAN" logs "$id" >&2 || true
	return 1
}

# expect_status <port> <Host> <code> <description>
expect_status() {
	local got
	got=$(curl -s -o /dev/null -w '%{http_code}' -H "Host: $2" "http://127.0.0.1:$1/")
	if [ "$got" = "$3" ]; then
		echo "ok   $4"
	else
		echo "FAIL $4: got $got, want $3"
		fail=1
	fi
}

# expect_conf <container> <line> <description>
expect_conf() {
	if "$PODMAN" exec "$1" cat /tmp/vulnfeed-client.conf | grep -qF -- "$2"; then
		echo "ok   $3"
	else
		echo "FAIL $3: /tmp/vulnfeed-client.conf lacks: $2"
		fail=1
	fi
}

# The expected config lines hold nginx's own $vulnfeed, so they stay in
# single quotes.
read -r id port <<<"$(start)"
expect_status "$port" localhost 200 "default: Host localhost is served"
expect_status "$port" evil.example 421 "default: any other Host gets 421"
# shellcheck disable=SC2016
expect_conf "$id" 'set $vulnfeed http://vulnfeed:8080;' "default: upstream is the compose service"

read -r _ port <<<"$(start 'NGINX_SERVER_NAMES=localhost vulnfeed-client.default.svc.cluster.local')"
expect_status "$port" vulnfeed-client.default.svc.cluster.local 200 "NGINX_SERVER_NAMES adds a name"

read -r id _ <<<"$(start NGINX_VULNFEED_UPSTREAM=http://upstream.invalid:8080)"
# shellcheck disable=SC2016
expect_conf "$id" 'set $vulnfeed http://upstream.invalid:8080;' "NGINX_VULNFEED_UPSTREAM sets the upstream"

cleanup
if [ -n "$(ours)" ]; then
	echo "FAIL cleanup: containers labelled $label are still there"
	fail=1
else
	echo "ok   cleanup: no test containers left"
fi

exit $fail
