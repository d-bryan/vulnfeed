#!/usr/bin/env bash
# Tests for scripts/compose-drift.sh, run by `make script-test`. They feed the
# comparison already rendered JSON (the shape `compose config --format json`
# prints), so compose isn't needed, and check that a missing server file is an
# error, not a skip.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
drift="$here/../compose-drift.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

serve='{"security_opt":["no-new-privileges:true"],"cap_drop":["ALL"],"read_only":true,
  "environment":{"VULNFEED_STORAGE_DIR":"/var/lib/vulnfeed","VULNFEED_SERVER_LISTEN":"0.0.0.0:8080","GOMEMLIMIT":"1GiB"},
  "ports":[{"host_ip":"127.0.0.1","target":8080,"published":"8080"}],
  "volumes":[{"type":"volume","source":"vfdata","target":"/var/lib/vulnfeed","read_only":true}]}'
ingest='{"security_opt":["no-new-privileges:true"],"cap_drop":["ALL"],
  "environment":{"VULNFEED_STORAGE_DIR":"/var/lib/vulnfeed","GOMEMLIMIT":"8GiB"},
  "volumes":[{"type":"volume","source":"vfdata","target":"/var/lib/vulnfeed"}]}'
client='{"security_opt":["no-new-privileges:true"],"cap_drop":["ALL"],"read_only":true,"tmpfs":["/tmp"],
  "ports":[{"host_ip":"127.0.0.1","target":8080,"published":"3000"}]}'

# doc <file> <serve> <ingest> <client>: a rendered compose file.
doc() { jq -n --argjson s "$2" --argjson i "$3" --argjson c "$4" '{services: {vulnfeed: $s, ingest: $i, client: $c}}' >"$1"; }
# with <json> <jq filter>: a changed copy.
with() { jq -c "$2" <<<"$1"; }

doc "$tmp/server.json" "$serve" "$ingest" '{}'
doc "$tmp/client-src.json" '{}' '{}' "$client"

# expect <pass|fail> <name> <serve> <ingest> <client>: compare ours against the fixtures.
expect() {
	local want=$1 name=$2 got
	doc "$tmp/ours.json" "$3" "$4" "$5"
	if "$drift" --compare "$tmp/ours.json" "$tmp/client-src.json" "$tmp/server.json" "$tmp/server.json" >"$tmp/out" 2>&1; then
		got=pass
	else got=fail; fi
	if [[ $got == "$want" ]]; then
		echo "ok   $name"
	else
		echo "FAIL $name: want $want, got $got: $(cat "$tmp/out")"
		fail=1
	fi
}

expect pass same "$serve" "$ingest" "$client"
expect pass other-port-number "$(with "$serve" '.ports[0].published = "18080"')" "$ingest" "$client"
expect pass other-volume-source "$(with "$serve" '.volumes[0].source = "/srv/export" | .volumes[0].type = "bind"')" "$ingest" "$client"
expect pass image-user-spelled-out "$serve" "$(with "$ingest" '.user = "65532:65532"')" "$client"
expect fail serve-cap-drop "$(with "$serve" 'del(.cap_drop)')" "$ingest" "$client"
expect fail serve-writable "$(with "$serve" '.read_only = false')" "$ingest" "$client"
expect fail serve-data-writable "$(with "$serve" '.volumes[0].read_only = false')" "$ingest" "$client"
expect fail serve-on-every-address "$(with "$serve" '.ports[0].host_ip = "0.0.0.0"')" "$ingest" "$client"
expect fail serve-port-without-address "$(with "$serve" 'del(.ports[0].host_ip)')" "$ingest" "$client"
expect fail serve-environment "$(with "$serve" '.environment.GOMEMLIMIT = "off"')" "$ingest" "$client"
expect fail ingest-privileges "$serve" "$(with "$ingest" '.security_opt = []')" "$client"
expect fail ingest-root "$serve" "$(with "$ingest" '.user = "0:0"')" "$client"
expect fail ingest-missing "$serve" 'null' "$client"
expect fail client-tmpfs "$serve" "$ingest" "$(with "$client" 'del(.tmpfs)')"
expect fail client-cap-drop "$serve" "$ingest" "$(with "$client" '.cap_drop = ["NET_RAW"]')"
expect fail client-missing "$serve" "$ingest" 'null'

# The server is always in the monorepo, so a missing file is an error that
# names it, never a skip.
if (cd "$tmp" && "$drift" "$tmp/no-server" >"$tmp/out" 2>&1); then
	echo "FAIL no-server-directory-fails: passed: $(cat "$tmp/out")"
	fail=1
elif grep -q "$tmp/no-server/deploy/compose.yaml is missing" "$tmp/out" && ! grep -qi skip "$tmp/out"; then
	echo "ok   no-server-directory-fails"
else
	echo "FAIL no-server-directory-fails: $(cat "$tmp/out")"
	fail=1
fi
# A server directory with only one of its two files fails too.
mkdir -p "$tmp/half/deploy"
: >"$tmp/half/deploy/compose.yaml"
if (cd "$tmp" && "$drift" "$tmp/half" >"$tmp/out" 2>&1); then
	echo "FAIL half-server-directory-fails: passed"
	fail=1
elif grep -q "half/deploy/compose.published.yaml is missing" "$tmp/out"; then
	echo "ok   half-server-directory-fails"
else
	echo "FAIL half-server-directory-fails: $(cat "$tmp/out")"
	fail=1
fi
if "$drift" --compare "$tmp/server.json" >/dev/null 2>&1; then
	echo "FAIL compare-usage: passed"
	fail=1
else echo "ok   compare-usage"; fi

exit "$fail"
