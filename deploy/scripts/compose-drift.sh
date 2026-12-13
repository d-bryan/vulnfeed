#!/usr/bin/env bash
# compose-drift.sh [server-dir]: `make compose-drift`. deploy/compose/
# compose.published.yaml repeats the hardening of the server's own compose
# files for serve and ingest, and of deploy/compose/compose.yaml for the
# client, so it can drift from them. This renders each file with
# `compose config` and compares, per service: security_opt, cap_drop,
# read_only, tmpfs, user (unset means the image's 65532:65532), environment,
# the host address of every published port, and whether /var/lib/vulnfeed is
# mounted read-only. serve and ingest are compared with the server's
# deploy/compose.yaml and deploy/compose.published.yaml.
#
# The server directory defaults to server/ of this repository (git's top
# level). It is always there in the monorepo, so a missing file is an error,
# never a skip. COMPOSE names the compose command (default: podman compose,
# else docker compose). Shell VULNFEED_* variables and .env files are left out
# of the rendering, so only the files' own defaults are compared.
#
# compose-drift.sh --compare <ours.json> <client-src.json> <server.json>...
# compares already rendered files (the tests use this).
set -euo pipefail

# compare <ours.json> <client-src.json> <server.json>...: print each difference;
# fail if there is one.
compare() {
	local ours=$1 cli=$2 first=$3 srv out fail=0
	shift 2
	for srv in "$@"; do
		# The client is compared once, alongside the first server file.
		out=$(jq -n -r --slurpfile o "$ours" --slurpfile s "$srv" --slurpfile c "$cli" --arg name "${srv##*/}" \
			--argjson client "$([[ $srv == "$first" ]] && echo true || echo false)" '
			def hard($svc): {
				security_opt: (.security_opt // [] | sort),
				cap_drop: (.cap_drop // [] | sort),
				read_only: (.read_only // false),
				tmpfs: (.tmpfs // [] | sort),
				user: (.user // "65532:65532"),
				environment: (.environment // {}),
				port_hosts: ([.ports // [] | .[].host_ip // "0.0.0.0"] | sort),
				data_read_only: ([.volumes // [] | .[] | select(.target == "/var/lib/vulnfeed") | (.read_only // false)])
			};
			def diff($label; $a; $b):
				($a | keys_unsorted[]) as $k
				| select($a[$k] != $b[$k])
				| "\($label).\($k): compose.published.yaml has \($a[$k] | tojson), \($b[$k] | tojson) in the other file";
			($o[0].services) as $os
			| (
				(["vulnfeed", "ingest"][] as $svc
					| if ($s[0].services[$svc] | not) then "\($svc): missing from \($name)"
					  elif ($os[$svc] | not) then "\($svc): missing from compose.published.yaml"
					  else diff("\($svc) vs \($name)"; $os[$svc] | hard($svc); $s[0].services[$svc] | hard($svc)) end),
				(if ($client | not) then empty
				 elif ($os.client | not) then "client: missing from compose.published.yaml"
				 else diff("client vs compose.yaml"; $os.client | hard("client") | del(.environment, .data_read_only);
					$c[0].services.client | hard("client") | del(.environment, .data_read_only)) end)
			)')
		if [[ -n $out ]]; then
			printf '%s\n' "$out" | sort -u >&2
			fail=1
		fi
	done
	return "$fail"
}

if [[ ${1:-} == --compare ]]; then
	shift
	[[ $# -ge 3 ]] || {
		echo "usage: compose-drift.sh --compare <ours.json> <client-src.json> <server.json>..." >&2
		exit 2
	}
	compare "$@"
	exit
fi

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ours_dir=$here/../compose
if [[ -n ${1:-} ]]; then
	server=$1
else
	top=$(git -C "$here" rev-parse --show-toplevel) || {
		echo "compose-drift: not in a git checkout, and no server directory given" >&2
		exit 1
	}
	server=$top/server
fi
for f in "$server/deploy/compose.yaml" "$server/deploy/compose.published.yaml" "$ours_dir/compose.yaml" "$ours_dir/compose.published.yaml"; do
	if [[ ! -f $f ]]; then
		echo "compose-drift: $f is missing; the check needs the server's and the stack's compose files" >&2
		exit 1
	fi
done
if [[ -z ${COMPOSE:-} ]]; then
	if command -v podman >/dev/null; then COMPOSE="podman compose"; else COMPOSE="docker compose"; fi
fi
read -r -a compose <<<"$COMPOSE"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# Shell variables that would change the rendering are unset for compose.
unset_args=()
while IFS= read -r v; do
	[[ -n $v ]] && unset_args+=(-u "$v")
done < <(compgen -e | grep -E '^(VULNFEED_|COMPOSE_PROFILES$|COMPOSE_PROJECT_NAME$)' || true)
# render <out.json> [NAME=value...] <compose args...>: the file as compose config sees it.
render() {
	local out=$1 set_args=()
	shift
	while [[ ${1:-} == *=* ]]; do
		set_args+=("$1")
		shift
	done
	env ${unset_args[@]+"${unset_args[@]}"} ${set_args[@]+"${set_args[@]}"} "${compose[@]}" \
		--env-file /dev/null --profile ingest "$@" config --format json >"$out" 2>"$tmp/err" || {
		echo "compose-drift: $COMPOSE config failed for $*:" >&2
		cat "$tmp/err" >&2
		exit 1
	}
}
render "$tmp/ours.json" -f "$ours_dir/compose.published.yaml"
# compose.yaml includes the server's compose file and requires VULNFEED_DATA;
# only its client service is compared.
render "$tmp/client-src.json" VULNFEED_DATA=/nonexistent -f "$ours_dir/compose.yaml"
render "$tmp/compose.yaml" -f "$server/deploy/compose.yaml"
render "$tmp/compose.published.yaml" -f "$server/deploy/compose.published.yaml"

if compare "$tmp/ours.json" "$tmp/client-src.json" "$tmp/compose.yaml" "$tmp/compose.published.yaml"; then
	echo "compose-drift: deploy/compose/compose.published.yaml matches the hardening of $server/deploy/compose.yaml, $server/deploy/compose.published.yaml and deploy/compose/compose.yaml"
else
	echo "compose-drift: deploy/compose/compose.published.yaml differs (above); copy the change, or explain it here" >&2
	exit 1
fi
