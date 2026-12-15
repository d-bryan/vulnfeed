#!/usr/bin/env bash
# Can the server built from this checkout read the pinned demo data image?
#
# The server refuses data whose schema version differs from its own, and the
# charts and the published compose file use the demo image by default. While
# the tag v<VERSION> does not exist (a version pull request) the images built
# from the checkout have never met that data, so this starts them on it
# (test/compose.demo.yaml over deploy/compose/compose.published.yaml, project
# vulnfeed-demo-check, profile demo) and runs server/examples/check-sources.sh
# through the client. The question is whether the server can read the data, not
# whether it is fresh: stale passes, and so does never-loaded for any item the
# image does not hold; the five items it does hold must be ok or stale.
#
# Once the tag exists the images are the released ones and the check is skipped.
#
# Usage: test/demo-check.sh; PODMAN picks podman or docker. Both images
# (localhost/vulnfeed:local and localhost/vulnfeed-client:local) must exist:
# make images builds them. The first run pulls the demo image, about 1 GB, and
# unpacks 2.7 GB into the stack's own volume. DEMO_CHECK_PORT (default 18092)
# is the client's loopback port, the next one the API's.
# DEMO_CHECK_READY_WITHIN (seconds, default 120) is how long the client gets to
# answer once the stack is up. The stack's containers, network and volume are
# removed on every exit path, interrupts included; the pulled image is not.

# The five items the demo image holds, as source[/feed[/release]].
DEMO_ITEMS='["cve/mitre","cpe/nvd","oval/debian/12","oval/alpine/3.24","msrc"]'

# demo_judge: reads a GET /v1/sources body on stdin. Returns 0 when every demo
# item is there as ok or stale. Otherwise it names each item that is missing or
# in another status (never-loaded, unavailable, disabled, anything unknown) on
# stderr and returns 1, and so it does for an answer that is not JSON or holds
# no items.
demo_judge() {
	local body problems line failed=0
	body=$(cat)
	if ! printf '%s' "$body" | jq -e true >/dev/null 2>&1; then
		echo "demo-check: the /v1/sources answer is not JSON" >&2
		return 1
	fi
	problems=$(printf '%s' "$body" | jq -r --argjson want "$DEMO_ITEMS" '
		(if type == "object" then .items else null end) as $items
		| if ($items | type) != "array" or ($items | length) == 0 then
			"the /v1/sources JSON has no items"
		else
			[$items[] | select(type == "object")
			| {key: ([.source, .feed, .release] | map(select(type == "string" and . != "")) | join("/")),
			   status: .status}] as $have
			| $want[] as $k
			| [$have[] | select(.key == $k)] as $found
			| if ($found | length) == 0 then "\($k) is missing from the answer"
			  else $found[] | select(.status != "ok" and .status != "stale")
				| "\($k) is \(.status // "without a status"), want ok or stale" end
		end')
	while IFS= read -r line; do
		[ -n "$line" ] || continue
		echo "demo-check: $line" >&2
		failed=1
	done <<EOF
$problems
EOF
	return "$failed"
}

# demo_version ROOT: prints the version in ROOT/VERSION; returns 1 and says why
# when the file is missing or does not hold X.Y.Z.
demo_version() {
	local v
	if [ ! -f "$1/VERSION" ]; then
		echo "demo-check: $1/VERSION is missing" >&2
		return 1
	fi
	IFS= read -r v <"$1/VERSION"
	v=${v%"${v##*[![:space:]]}"}
	if ! [[ $v =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
		echo "demo-check: $1/VERSION does not hold X.Y.Z" >&2
		return 1
	fi
	printf '%s\n' "$v"
}

# demo_tag_exists ROOT VERSION: 0 when ROOT's refs hold the tag v<VERSION>, 1
# when they do not, 2 when git cannot tell (not a repository, unreadable). It
# asks for the exact ref, so a branch or a deeper ref of that name does not count.
demo_tag_exists() {
	git -C "$1" show-ref --verify --quiet "refs/tags/v$2"
	case $? in
	0) return 0 ;;
	1) return 1 ;;
	*)
		echo "demo-check: git could not look up the tag v$2 in $1" >&2
		return 2
		;;
	esac
}

# demo_sources_body URL: prints GET URL/v1/sources and returns 0 once it
# answers 200 with JSON. The client's nginx passes only /v1/ to the server and
# answers every other path, /readyz included, with index.html and 200, so only
# this path shows that the server is up behind it.
demo_sources_body() {
	local f code rc=1
	f=$(mktemp) || return 1
	code=$(curl -s -o "$f" -w '%{http_code}' --max-time 5 "$1/v1/sources") || code=000
	if [ "$code" = 200 ] && jq -e true "$f" >/dev/null 2>&1; then
		cat "$f"
		rc=0
	fi
	rm -f "$f"
	return "$rc"
}

# The state the exit trap needs is global: it runs wherever the exit happens.
dc_up_pid=''
dc_workdir=''
dc_started=''

dc_compose() {
	"${dc_cmd[@]}" "$@"
}

# Removes this project's containers, network and volume and nothing else; the
# demo image stays. Signals are ignored meanwhile so a second one cannot leave
# the stack half removed. A removal that fails is said so, with the log and the
# command that does it by hand, because the stack's volume holds 2.7 GB and a
# published port; the check's own status stays unless it was 0, which then
# becomes 1.
dc_stop() {
	local status=$?
	trap '' INT TERM
	if [ -n "$dc_up_pid" ]; then
		kill "$dc_up_pid" 2>/dev/null
		wait "$dc_up_pid" 2>/dev/null
		dc_up_pid=''
	fi
	local removed=0
	if [ -n "$dc_started" ]; then
		dc_compose down --volumes --timeout 10 >>"$dc_workdir/stack.log" 2>&1 || removed=1
	fi
	if [ "$removed" != 0 ]; then
		echo "demo-check: removing the stack failed; its log follows" >&2
		cat "$dc_workdir/stack.log" >&2
		echo "demo-check: the project $dc_project may still hold containers, a network and a volume; remove them with: ${dc_cmd[*]} down --volumes" >&2
		[ "$status" != 0 ] || status=1
	fi
	[ -z "$dc_workdir" ] || rm -rf "$dc_workdir"
	exit "$status"
}

dc_fail() {
	echo "demo-check: $1" >&2
	if [ -f "$dc_workdir/stack.log" ]; then
		echo "demo-check: the stack's log follows" >&2
		cat "$dc_workdir/stack.log" >&2
	fi
	if [ -n "$dc_started" ]; then
		dc_compose logs --no-color >&2 2>&1
	fi
	exit 1
}

demo_check_main() {
	local root version rc img url within deadline body failed
	root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
	dc_engine=${PODMAN:-podman}
	dc_project=vulnfeed-demo-check
	dc_base=$root/deploy/compose/compose.published.yaml
	dc_override=$root/web/test/compose.demo.yaml
	local port=${DEMO_CHECK_PORT:-18092}
	# The caller's data directory must not replace the stack's own volume.
	unset VULNFEED_DATA
	url=http://127.0.0.1:$port
	within=${DEMO_CHECK_READY_WITHIN:-120}

	version=$(demo_version "$root") || exit 1
	demo_tag_exists "$root" "$version"
	case $? in
	0)
		echo "demo-check: the tag v$version exists, so its images are the released ones; skipped"
		exit 0
		;;
	1) ;;
	*) exit 1 ;;
	esac

	for tool in curl jq; do
		command -v "$tool" >/dev/null 2>&1 || {
			echo "demo-check: $tool is required but not on the PATH" >&2
			exit 1
		}
	done
	for img in localhost/vulnfeed:local localhost/vulnfeed-client:local; do
		"$dc_engine" image inspect "$img" >/dev/null 2>&1 || {
			echo "demo-check: the image $img is missing; run: make -C web images PODMAN=$dc_engine" >&2
			exit 1
		}
	done
	# The ports are this check's, not the published stack's 3000 and 18080.
	dc_cmd=("$dc_engine" compose -p "$dc_project" -f "$dc_base" -f "$dc_override" --profile demo)
	export VULNFEED_CLIENT_PORT=$port
	export VULNFEED_CLIENT_API_PORT=$((port + 1))

	dc_workdir=$(mktemp -d) || exit 1
	trap dc_stop EXIT
	trap 'exit 130' INT
	trap 'exit 143' TERM
	: >"$dc_workdir/stack.log"

	# A run that was killed outright leaves its containers and its volume, and
	# a volume that already holds data is not refilled: start from nothing.
	dc_started=yes
	dc_compose down --volumes --timeout 10 >>"$dc_workdir/stack.log" 2>&1

	# After the removal above: a leftover of an earlier run may hold the port.
	for p in "$port" $((port + 1)); do
		if curl -s -o /dev/null --max-time 2 "http://127.0.0.1:$p/"; then
			echo "demo-check: something already answers on 127.0.0.1:$p; stop it, or move the check with DEMO_CHECK_PORT" >&2
			exit 1
		fi
	done

	echo "demo-check: starting the images built here on the pinned demo data (the first run pulls about 1 GB)"
	# In the background, so a signal reaches the trap now and not after the
	# pull; exec, so killing the job kills compose and not just a subshell.
	(exec "${dc_cmd[@]}" up -d) >>"$dc_workdir/stack.log" 2>&1 &
	dc_up_pid=$!
	wait "$dc_up_pid"
	rc=$?
	dc_up_pid=''
	[ "$rc" = 0 ] || dc_fail "compose up failed (status $rc)"

	deadline=$(($(date +%s) + within))
	body=''
	until body=$(demo_sources_body "$url"); do
		[ "$(date +%s)" -lt "$deadline" ] || dc_fail "GET /v1/sources through the client did not answer 200 with JSON within $within seconds"
		sleep 1
	done

	failed=0
	VULNFEED_URL=$url "$root/server/examples/check-sources.sh" || failed=1
	printf '%s' "$body" | demo_judge || failed=1
	if [ "$failed" != 0 ]; then
		echo "demo-check: the server built from this checkout cannot read the pinned demo data image (checking version $version)" >&2
		exit 1
	fi
	echo "demo-check: the server built from this checkout reads the demo data image: its five items are ok or stale"
}

# Sourced by the test, which wants the functions only.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
	set -u
	demo_check_main "$@"
fi
