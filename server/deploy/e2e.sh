#!/usr/bin/env bash
# End-to-end check of the compose deployment: TEST-018 (loopback only by
# default) and TEST-017 in part (compose comes up and serves; the CVE, CPE,
# OVAL and MSRC sources each ingest real data and serve it, which needs the
# network). Run from
# anywhere; uses `podman compose` when available, else `docker compose`
# (override with COMPOSE="docker compose").
#
# It uses its own compose project (vulnfeed-e2e), refuses to start if port
# 8080 is taken, and always removes what it created.
set -euo pipefail
cd "$(dirname "$0")/.."
# Each project here uses its own vfdata volume: a VULNFEED_DATA exported in
# the shell (make export, deploy/README.md) would bind that directory instead
# and load this run's data into it. compose lets the shell override --env-file.
unset VULNFEED_DATA
# The version the images built below report (compose.yaml's build args): a
# snapshot of this checkout, as `make image` builds. Unset or empty, compose
# falls back to 0.0.0-snapshot.
VULNFEED_VERSION=$(scripts/snapshot-version.sh) || VULNFEED_VERSION=
export VULNFEED_VERSION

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
# The settings file compose mounts into serve and ingest (Q-009; add-cpe-module
# design D14). It lives under deploy/ (git-ignored), because the Podman
# machine shares the repository with its VM but not the host's temp
# directory.
cfgname=.e2e-config.yaml
cfgfile=deploy/$cfgname
compose() { $COMPOSE -p "$PROJECT" -f deploy/compose.yaml --env-file "$envfile" "$@"; }
# Containers created (never started) to read files out of an image, and the
# directory they are copied into.
created=()
docdir=$(mktemp -d)
# Inventories and a jq-less PATH for the examples checks (add-examples).
exdir=$(mktemp -d)
# An empty VULNFEED_DATA directory for the ingest-export checks. It lives under
# deploy/ (git-ignored) for the same reason as the settings file: the Podman
# machine cannot bind-mount the host's temp directory.
exportdir=$PWD/deploy/.e2e-export
cleanup() {
	# The created containers first: one that mounts vfdata keeps `down -v`
	# from removing the volume.
	if [ "${#created[@]}" -gt 0 ]; then
		$ENGINE rm -f "${created[@]}" >/dev/null 2>&1 || true
	fi
	compose --profile ingest down -v >/dev/null 2>&1 || true
	rm -f "$envfile" "$cfgfile"
	rm -rf "$docdir" "$exdir" "$exportdir"
}
trap cleanup EXIT

umask 077
echo "VULNFEED_CONFIG_FILE=./$cfgname" >"$envfile"
# Readable by the images' non-root users. server.listen here must lose to the
# environment's 0.0.0.0:8080, or the API would not answer on the published
# port.
umask 022
cat >"$cfgfile" <<'EOF'
server:
  listen: 127.0.0.1:9090
sources:
  cve:
    cisco: false
  cpe:
    jvn: true
  oval:
    alpine: ["3.24", "3.99"]
EOF
umask 077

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

# ingest-export: one variable, VULNFEED_DATA, names the source of both data
# mounts. Unset, it is the vfdata volume as before; set to an absolute path,
# both services bind that directory, serve's still read-only.
data_mounts() {
	compose --profile ingest config --format json |
		jq -c '[.services.vulnfeed.volumes[], .services.ingest.volumes[]] | map(select(.target == "/var/lib/vulnfeed")) | map({type, source, read_only})'
}
mounts=$(data_mounts) || true
check "with VULNFEED_DATA unset, both data mounts are the vfdata volume (${mounts})" \
	test "$mounts" = '[{"type":"volume","source":"vfdata","read_only":true},{"type":"volume","source":"vfdata","read_only":null}]'
mounts=$(VULNFEED_DATA="$exportdir" data_mounts) || true
check "VULNFEED_DATA=$exportdir binds that directory in both services (${mounts})" \
	test "$mounts" = "[{\"type\":\"bind\",\"source\":\"$exportdir\",\"read_only\":true},{\"type\":\"bind\",\"source\":\"$exportdir\",\"read_only\":null}]"

echo "e2e: starting with $COMPOSE (project $PROJECT)"
compose up --build --wait --quiet-pull >/dev/null
# The one-shot ingest service has its own image (add-cve-module design D15).
compose --profile ingest build ingest >/dev/null

# Spec local-deployment, "Minimal, pinned image": scenario "Git only where
# ingest needs it". Upstream's GHCR fetcher runs git; serve never does.
check "the ingest image runs git" \
	$ENGINE run --rm --entrypoint git localhost/vulnfeed-ingest:local --version
check "the serve image has no git" \
	bash -c "! $ENGINE run --rm --entrypoint git localhost/vulnfeed:local --version >/dev/null 2>&1"
check "the serve image has no shell" \
	bash -c "! $ENGINE run --rm --entrypoint sh localhost/vulnfeed:local -c true >/dev/null 2>&1"

# Spec local-deployment, "Images carry the project licence" (scenarios
# "Project licence in both images", "Upstream licences still beside it" and
# "Read without a shell") and "Images carry the upstream licences" (scenarios
# "Licence texts in both images", "Every linked module is covered"). The
# licences are generated at image build (untrack-spikes-generate-licences D2,
# D4). The files are copied out of a created, never-started container,
# because the serve image has no shell to cat them with. Needs Go on the host
# for the module cache and `go version -m`.
licences_match() { # licences_match <image>
	local image=$1 id out m dir f missing
	id=$($ENGINE create "$image") || return 1
	created+=("$id")
	out=$docdir/${image//[^a-zA-Z0-9]/_}
	mkdir -p "$out"
	$ENGINE cp "$id:/usr/share/doc/vulnfeed/." "$out" || return 1
	cmp LICENSE "$out/LICENSE" || return 1
	# The four upstreams: the file the image carries is the module's own
	# LICENSE at the pinned version (go-licenses may file it under a package
	# directory of the module).
	for m in go-cve-dictionary go-cpe-dictionary goval-dictionary windows-vuln-feed; do
		dir=$(go list -m -f '{{.Dir}}' "github.com/vulsio/$m") || return 1
		f=$(find "$out/third_party/github.com/vulsio/$m" -type f -name 'LICENSE*' 2>/dev/null | head -n1)
		[ -n "$f" ] && cmp "$dir/LICENSE" "$f" || return 1
	done
	# Every module linked into the image's own binary has a licence directory.
	$ENGINE cp "$id:/usr/local/bin/vulnfeed" "$out/vulnfeed" || return 1
	missing=$(go version -m "$out/vulnfeed" | awk '$1 == "dep" {print $2}' |
		while read -r m; do [ -d "$out/third_party/$m" ] || echo "$m"; done)
	if [ -n "$missing" ]; then
		echo "no licence for: $missing" >&2
		return 1
	fi
}
check "the serve image carries the project licence and every linked module's" \
	licences_match localhost/vulnfeed:local
check "the ingest image carries the project licence and every linked module's" \
	licences_match localhost/vulnfeed-ingest:local
check "the ingest image overrides a repository's fsmonitor and hooks settings" \
	bash -c "out=\$($ENGINE run --rm --entrypoint sh localhost/vulnfeed-ingest:local -c '
		cd /tmp && git init -q r && git -C r config core.fsmonitor \"touch /tmp/pwned\" &&
		git -C r config core.hooksPath /tmp/hooks &&
		echo \$(git -C r config --get core.fsmonitor) \$(git -C r config --get core.hooksPath)'); [ \"\$out\" = 'false /dev/null' ]"
check "the ingest user can write upstream's cache directory (MITRE unpacks there)" \
	$ENGINE run --rm --entrypoint sh localhost/vulnfeed-ingest:local -c \
	'mkdir -p "${XDG_CACHE_HOME:-$HOME/.cache}/go-cve-dictionary" && touch "${XDG_CACHE_HOME:-$HOME/.cache}/go-cve-dictionary/probe"'
check "both images run as a non-root user" \
	bash -c "for i in localhost/vulnfeed:local localhost/vulnfeed-ingest:local; do u=\$($ENGINE image inspect --format '{{.Config.User}}' \$i); [ -n \"\$u\" ] && [ \"\${u%%:*}\" != root ] && [ \"\${u%%:*}\" != 0 ] || exit 1; done"

base="http://127.0.0.1:$PORT"
ready=0
for _ in $(seq 1 60); do
	if [ "$(curl -s -o /dev/null -w '%{http_code}' "$base/readyz")" = 200 ]; then
		ready=1
		break
	fi
	sleep 1
done

# Review focus 1, serve half: a fresh deployment, with nothing ingested yet,
# answers /v1/sources 200 (every item never-loaded) as well as /readyz 200.
check "GET /v1/sources on a fresh deployment is 200 with no item loaded" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '(.items | length > 0) and all(.items[]; .status == \"never-loaded\" or .status == \"disabled\")' >/dev/null"

# Spec local-deployment, "Compose reads settings from a mounted config
# file": scenario "Environment still wins" (the file sets 127.0.0.1:9090).
check "GET /healthz on 127.0.0.1 is 200 (the environment's listen address wins over the file)" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/healthz")" = 200
check "GET /readyz on 127.0.0.1 is 200 once serve reads storage.dir" test "$ready" = 1
# Spec api-contract, "Requests for unknown host names are refused": scenario
# "Every listen address is checked". Inside the container serve listens on
# 0.0.0.0, so this proves the check runs there (harden-serve-http O1 c).
check "a request with an unlisted Host is refused with 421" \
	test "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: attacker.example' "$base/healthz")" = 421

# TEST-018: the API refused on the host's own network address.
addr=$(ipconfig getifaddr en0 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}' || true)
if [ -n "$addr" ]; then
	check "API refused on host address $addr:$PORT" \
		bash -c "! curl -s --max-time 3 -o /dev/null http://$addr:$PORT/healthz"
else
	echo "SKIP  API refused on the host's network address (no non-loopback address found)"
fi

# Spec local-deployment, "Ingest has a soft memory limit": scenario "Default
# ingest memory limit" (bound-ingest-memory D4). The env file sets no
# VULNFEED_INGEST_GOMEMLIMIT, so compose's default applies.
set +e
ingest_memlimit=$(compose run --rm --no-deps -T --entrypoint printenv ingest GOMEMLIMIT 2>/dev/null)
set -e
check "the ingest container's GOMEMLIMIT defaults to 8GiB" test "$ingest_memlimit" = 8GiB

# TEST-017, CVE part (add-cve-module design D13): ingest runs as its own
# one-shot service and loads the smallest CVE feed (Palo Alto, about 2 MB on
# GHCR, so this needs the network); serve then reads it back. CVE data is a
# SQLite generation per feed in vfdata (owned-sqlite-storage phase 4), so the
# CVE ID comes from the API's answer for the loaded feed, never from a
# hard-coded upstream record.
set +e
ingest_out=$(compose run --rm ingest cve --feed paloalto 2>&1)
ingest_code=$?
set -e
check "compose run --rm ingest cve --feed paloalto exits 0" test "$ingest_code" = 0
if [ "$ingest_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$ingest_out" | tail -20 >&2
fi
# storage.dir: ingest records every source's outcome in <storage.dir>/status.
# The file is read out of a created container that mounts the volume, as the
# licence check reads files out of an image.
status_file_exists() { # status_file_exists <source>
	local id
	id=$($ENGINE create -v "${PROJECT}_vfdata:/var/lib/vulnfeed:ro" localhost/vulnfeed-ingest:local) || return 1
	created+=("$id")
	$ENGINE cp "$id:/var/lib/vulnfeed/status/$1.json" "$docdir/$1.status.json" &&
		jq -e . "$docdir/$1.status.json" >/dev/null
}
check "ingest wrote /var/lib/vulnfeed/status/cve.json into the vfdata volume" status_file_exists cve
# vfdata_file_exists <path under /var/lib/vulnfeed>: the same, for a file
# whose content this script does not read, such as an item's CURRENT.
vfdata_file_exists() {
	local id
	id=$($ENGINE create -v "${PROJECT}_vfdata:/var/lib/vulnfeed:ro" localhost/vulnfeed-ingest:local) || return 1
	created+=("$id")
	$ENGINE cp "$id:/var/lib/vulnfeed/$1" "$docdir/vfdata-probe" && [ -s "$docdir/vfdata-probe" ]
}
check "ingest published /var/lib/vulnfeed/cve/paloalto/CURRENT into the vfdata volume" \
	vfdata_file_exists cve/paloalto/CURRENT
# The first CVE of the first paloalto advisory (advisories without a CVE are
# not listed), cross-checked below against the ID walk and getCve.
cve_id=$(curl -sf "$base/v1/cves/advisories/paloalto" | jq -r '.items[0].cveIds[0] // empty' || true)
check "GET /v1/cves/advisories/paloalto gives a CVE ID ('${cve_id}')" \
	bash -c "[[ '$cve_id' =~ ^CVE-[0-9]{4}-[0-9]{4,}\$ ]]"
# cve_ids_walk <file>: every ID listCveIds lists, one per line, following
# nextCursor. The page cap only stops a cursor that never ends.
cve_ids_walk() {
	local page cursor='' pages=0
	: >"$1"
	while [ "$pages" -lt 10000 ]; do
		pages=$((pages + 1))
		page=$(curl -sf "$base/v1/cves/ids?limit=50${cursor:+&cursor=$cursor}") || return 1
		jq -r '.items[]' <<<"$page" >>"$1" || return 1
		cursor=$(jq -r '.nextCursor // empty | @uri' <<<"$page") || return 1
		[ -n "$cursor" ] || return 0
	done
	return 1
}
cve_id_listed() { cve_ids_walk "$docdir/cve-ids" && [ -n "$cve_id" ] && grep -qxF "$cve_id" "$docdir/cve-ids"; }
check "GET /v1/cves/ids, walked with nextCursor, lists $cve_id" cve_id_listed
unknown=CVE-2099-0000001
check "GET /v1/cves/$cve_id is 200 with paloalto records" \
	bash -c "curl -sf '$base/v1/cves/$cve_id' | jq -e '.cveId == \"$cve_id\" and (.paloalto | length > 0)' >/dev/null"
check "GET /v1/cves/$unknown is 404" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/v1/cves/$unknown")" = 404
check "POST /v1/cves/batch [$cve_id, $unknown, $cve_id] returns exactly $cve_id" \
	bash -c "curl -sf -H 'Content-Type: application/json' \
		-d '{\"cveIds\":[\"$cve_id\",\"$unknown\",\"$cve_id\"]}' '$base/v1/cves/batch' |
		jq -e '[.cves[].cveId] == [\"$cve_id\"]' >/dev/null"

# Q-009 (add-cpe-module design D14): serve and ingest both read the mounted
# settings file. Neither check needs the network.
check "GET /v1/sources: cve/cisco disabled and cpe/jvn never-loaded (serve read the file)" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '
		([.items[] | select(.source == \"cve\" and .feed == \"cisco\") | .status] == [\"disabled\"]) and
		([.items[] | select(.source == \"cpe\" and .feed == \"jvn\") | .status] == [\"never-loaded\"])' >/dev/null"
set +e
cisco_out=$(compose run --rm ingest cve --feed cisco 2>&1)
cisco_code=$?
set -e
check "compose run --rm ingest cve --feed cisco exits 2 naming sources.cve.cisco (ingest read the file)" \
	bash -c "[ '$cisco_code' = 2 ] && printf '%s' \"\$1\" | grep -q 'sources.cve.cisco'" _ "$cisco_out"

# TEST-017, CPE part (add-cpe-module design D14): the vuls feed is one small
# JSON file from GitHub (no GHCR), loaded by the one-shot ingest service;
# serve reads it back through all three CPE operations. CPE data is a SQLite
# generation per feed in vfdata (owned-sqlite-storage phase 3), so vendor,
# product and title come from the feed itself: annotation/vuls.json on the
# master branch, the URL go-cpe's fetcher/vuls fetches at v0.10.0. The entry
# is the first with a title whose first CPE's vendor and product (formatted
# string fields 4 and 5) are plain [a-z0-9_]: for such values the formatted
# string's field equals the stored WFN value, so no unescaping is needed.
set +e
cpe_out=$(compose run --rm ingest cpe --feed vuls 2>&1)
cpe_code=$?
set -e
check "compose run --rm ingest cpe --feed vuls exits 0" test "$cpe_code" = 0
if [ "$cpe_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$cpe_out" | tail -20 >&2
fi
check "ingest published /var/lib/vulnfeed/cpe/vuls/CURRENT into the vfdata volume" \
	vfdata_file_exists cpe/vuls/CURRENT
vuls_feed=$docdir/vuls.json
vendor=
product=
title=
set +e
curl -sf --max-time 120 -o "$vuls_feed" https://raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json
vuls_code=$?
set -e
check "download of go-cpe-dictionary's annotation/vuls.json succeeds" test "$vuls_code" = 0
if [ "$vuls_code" = 0 ]; then
	vuls_pick=$(jq -r 'first(.[] | select((.title // "") != "" and ((.cpes // []) | length) > 0)
		| (.cpes[0] | split(":")) as $f
		| select(($f[3] // "" | test("^[a-z0-9_]+$")) and ($f[4] // "" | test("^[a-z0-9_]+$")))
		| [$f[3], $f[4], .title] | @tsv)' "$vuls_feed" 2>/dev/null || true)
	IFS=$'\t' read -r vendor product title <<<"$vuls_pick" || true
fi
check "vuls.json gives a vendor, product and title ('${vendor}' '${product}' '${title}')" \
	bash -c "[ -n \"\$1\" ] && [ -n \"\$2\" ] && [ -n \"\$3\" ]" _ "$vendor" "$product" "$title"
enc() { jq -rn --arg v "$1" '$v | @uri'; }
check "GET /v1/cpes/vendor-products holds $vendor/$product" \
	bash -c "curl -sf '$base/v1/cpes/vendor-products' | jq -e --arg v \"\$1\" --arg p \"\$2\" \
		'any(.items[]; .vendor == \$v and .product == \$p)' >/dev/null" _ "$vendor" "$product"
check "GET /v1/cpes/$vendor/$product has an entry with uri and formattedString" \
	bash -c "curl -sf \"$base/v1/cpes/\$1/\$2\" | jq -e \
		'any(.items[]; (.uri | startswith(\"cpe:/\")) and (.formattedString | startswith(\"cpe:2.3:\")))' >/dev/null" \
	_ "$(enc "$vendor")" "$(enc "$product")"
check "GET /v1/cpes/search?title=<that title>&limit=1 returns it with score 1" \
	bash -c "curl -sf \"$base/v1/cpes/search?title=\$1&limit=1\" | jq -e --arg t \"\$2\" \
		'(.matches | length) == 1 and .matches[0].title == \$t and .matches[0].score == 1' >/dev/null" \
	_ "$(enc "$title")" "$title"

# TEST-017, OVAL part (add-oval-module design D12): Alpine 3.24 is two small
# YAML files from secdb.alpinelinux.org, loaded by the one-shot ingest
# service; serve reads it back through all three OVAL operations. Alpine
# names no advisories. OVAL data is a SQLite generation in vfdata
# (owned-sqlite-storage phase 2), so the package and CVE come from the feed
# itself: main.yaml, the first of goval's two alpine URLs (fetcher/alpine at
# v0.15.3). goval makes one definition per CVE a package's secfixes list,
# so the package is the first one with a CVE, and the CVE the first in the
# API's form (goval keeps the text before a space).
set +e
oval_out=$(compose run --rm ingest oval --family alpine --release 3.24 2>&1)
oval_code=$?
set -e
check "compose run --rm ingest oval --family alpine --release 3.24 exits 0" test "$oval_code" = 0
if [ "$oval_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$oval_out" | tail -20 >&2
fi
check "ingest published /var/lib/vulnfeed/oval/alpine-3.24/CURRENT into the vfdata volume" \
	vfdata_file_exists oval/alpine-3.24/CURRENT
alpine_secdb=$docdir/alpine-3.24-main.yaml
oval_pkg=
oval_cve=
set +e
curl -sf --max-time 120 -o "$alpine_secdb" https://secdb.alpinelinux.org/v3.24/main.yaml
secdb_code=$?
set -e
check "download of https://secdb.alpinelinux.org/v3.24/main.yaml succeeds" test "$secdb_code" = 0
if [ "$secdb_code" = 0 ]; then
	oval_pkg=$(awk '/^packages:/ { p = 1; next }
		p && $1 == "name:" { name = $2; next }
		p && name != "" && $1 == "-" && $2 ~ /^CVE-/ { print name; exit }' "$alpine_secdb")
	oval_cve=$(awk '$1 == "-" && $2 ~ /^CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9][0-9]*$/ { print $2; exit }' "$alpine_secdb")
fi
check "Alpine's downloaded secdb gives a package ('${oval_pkg}') and a CVE ('${oval_cve}')" \
	bash -c "[ -n '$oval_pkg' ] && [[ '$oval_cve' =~ ^CVE-[0-9]{4}-[0-9]{4,}\$ ]]"
check "GET /v1/oval/alpine/3.24/packages/$oval_pkg is 200 with a page of definitions" \
	bash -c "curl -sf \"$base/v1/oval/alpine/3.24/packages/\$1\" | jq -e '.items | length > 0' >/dev/null" \
	_ "$(enc "$oval_pkg")"
check "GET /v1/oval/alpine/3.24/cves/$oval_cve is 200 with definitions" \
	bash -c "curl -sf '$base/v1/oval/alpine/3.24/cves/$oval_cve' | jq -e '.definitions | length > 0' >/dev/null"
check "GET /v1/oval/alpine/3.24/advisories is 200 with an empty page" \
	bash -c "curl -sf '$base/v1/oval/alpine/3.24/advisories' | jq -e '(.items | length) == 0 and (has(\"nextCursor\") | not)' >/dev/null"
check "GET /v1/oval/debian/11/packages/openssl is 404 (not configured)" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/v1/oval/debian/11/packages/openssl")" = 404

# TEST-011 against a real missing URL: the settings file lists alpine 3.99,
# which secdb does not publish (404), so that ingest exits 1 and /v1/sources
# shows the release unavailable.
set +e
compose run --rm ingest oval --family alpine --release 3.99 >/dev/null 2>&1
missing_code=$?
set -e
check "compose run --rm ingest oval --family alpine --release 3.99 exits 1" test "$missing_code" = 1
check "GET /v1/sources: oval alpine/3.99 is unavailable and alpine/3.24 ok at v0.15.3" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '
		([.items[] | select(.source == \"oval\" and .feed == \"alpine\" and .release == \"3.99\") | .status] == [\"unavailable\"]) and
		([.items[] | select(.source == \"oval\" and .feed == \"alpine\" and .release == \"3.24\") | [.status, .upstreamVersion]] == [[\"ok\", \"v0.15.3\"]])' >/dev/null"

# TEST-017, MSRC part (add-msrc-module design D14): ingest resolves
# sources.msrc.ref (default main) on api.github.com and downloads both files
# (about 11 MB) from raw.githubusercontent.com, so this needs the network.
# MSRC data lives in a SQLite file under storage.dir, not in PostgreSQL, so
# the IDs for the reads below come from the two published files at the commit
# serve reports in /v1/sources, which is the data ingest just loaded.
set +e
msrc_out=$(compose run --rm ingest msrc 2>&1)
msrc_code=$?
set -e
check "compose run --rm ingest msrc exits 0" test "$msrc_code" = 0
if [ "$msrc_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$msrc_out" | tail -20 >&2
fi
check "ingest wrote /var/lib/vulnfeed/status/msrc.json into the vfdata volume" status_file_exists msrc
check "GET /v1/sources: msrc is ok with a 40-character commit as upstreamVersion" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '
		[.items[] | select(.source == \"msrc\")] | length == 1 and .[0].status == \"ok\" and
		(.[0].upstreamVersion | test(\"^[0-9a-f]{40}$\"))' >/dev/null"
msrc_commit=$(curl -sf "$base/v1/sources" |
	jq -r '[.items[] | select(.source == "msrc")][0].upstreamVersion // empty' || true)
msrc_raw=https://raw.githubusercontent.com/vulsio/windows-vuln-feed/$msrc_commit/dist
msrc_vuln=$docdir/msrc-vulnerability.json.gz
msrc_sup=$docdir/msrc-supercedence.json.gz
msrc_have_files() {
	[[ $msrc_commit =~ ^[0-9a-f]{40}$ ]] &&
		curl -sf --max-time 600 -o "$msrc_vuln" "$msrc_raw/vulnerability/vulnerability.json.gz" &&
		curl -sf --max-time 600 -o "$msrc_sup" "$msrc_raw/supercedence/supercedence.json.gz"
}
# msrc_records <file>: each element of the file's top-level array as one JSON
# line, read as a stream, because the vulnerability file is 244 MB as JSON.
msrc_records() { gzip -dc "$1" | jq -cn --stream 'fromstream(1 | truncate_stream(inputs))'; }
msrc_cve=
msrc_kb=
if msrc_have_files; then
	# A pipeline cut short by head or awk exits non-zero, hence the || true.
	msrc_cve=$(msrc_records "$msrc_vuln" |
		jq -r 'select(.CVEID | test("^CVE-[0-9]{4}-[0-9]{4,}$")) | .CVEID' |
		awk 'NR == 1 {print; exit}' || true)
	# A KB with a successor other than itself, so the API's list is not empty.
	msrc_kb=$(msrc_records "$msrc_sup" |
		jq -r 'select(.KBID | test("^[0-9]{5,8}$")) | .KBID as $k
			| select([.Supersededby.KBIDs[]? | select(. != $k)] | length > 0) | $k' |
		awk 'NR == 1 {print; exit}' || true)
fi
check "the MSRC files at commit '${msrc_commit}' give a CVE ID ('${msrc_cve}') and a superseded KB ('${msrc_kb}')" \
	bash -c "[[ '$msrc_cve' =~ ^CVE-[0-9]{4}-[0-9]{4,}\$ ]] && [[ '$msrc_kb' =~ ^[0-9]{5,8}\$ ]]"
check "GET /v1/msrc/vulnerabilities/$msrc_cve is 200 with that cveId" \
	bash -c "curl -sf '$base/v1/msrc/vulnerabilities/$msrc_cve' | jq -e '.cveId == \"$msrc_cve\"' >/dev/null"
check "GET /v1/msrc/kbs/$msrc_kb/supersedence is 200 with successors" \
	bash -c "curl -sf '$base/v1/msrc/kbs/$msrc_kb/supersedence' |
		jq -e '.kbId == \"$msrc_kb\" and (.supersededBy.kbIds | length > 0)' >/dev/null"
check "GET /v1/msrc/vulnerabilities/CVE-2099-0000001 is 404" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/v1/msrc/vulnerabilities/CVE-2099-0000001")" = 404
check "GET /v1/msrc/kbs/99999999/supersedence is 404" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/v1/msrc/kbs/99999999/supersedence")" = 404

# >>> examples (add-examples)
# Spec api-examples (design D6): every script in examples/ runs against the
# data loaded above. Its inputs come from the loaded rows, or from the API's
# answer for them, never from a hard-coded upstream record.
ex() { # ex <want exit> <ERE the output must hold, or ''> <script> [args...]
	local want=$1 pat=$2 script=examples/$3 out code=0
	shift 3
	out=$(VULNFEED_URL=$base "$script" "$@" 2>&1) || code=$?
	if [ "$code" != "$want" ]; then
		printf '      exit %s, want %s; last lines:\n' "$code" "$want"
		printf '%s\n' "$out" | tail -5 | sed 's/^/      /'
		return 1
	fi
	if [ -n "$pat" ] && ! grep -Eq -- "$pat" <<<"$out"; then
		printf '      output lacks /%s/; last lines:\n' "$pat"
		printf '%s\n' "$out" | tail -5 | sed 's/^/      /'
		return 1
	fi
}
ere() { sed 's/[][\.*^$+?(){}|/]/\\&/g' <<<"$1"; }
# The first CPE 2.2 URI among the paloalto records getCve answers for cve_id.
ex_cpe=$(curl -sf "$base/v1/cves/$cve_id" |
	jq -r 'first(.paloalto[]?.affected[]?.uri | select(type == "string" and startswith("cpe:/"))) // empty' || true)
# A CVE with a numbered fixing KB that something supersedes, that KB, and a
# successor of it, from the two files at the loaded commit. The only read of
# the upstream record shape (D6). Candidates are tried until one has a
# product the example can name.
kb_cve=
kb_fix=
kb_next=
kb_product=
if [ -f "$msrc_vuln" ] && [ -f "$msrc_sup" ]; then
	msrc_records "$msrc_sup" |
		jq -c 'select(.KBID | test("^[0-9]{5,8}$")) | .KBID as $k
			| [.Supersededby.KBIDs[]? | select(. != $k)] | select(length > 0) | {($k): .[0]}' |
		jq -s 'add // {}' >"$docdir/msrc-successor.json" || true
	kb_candidates=$(msrc_records "$msrc_vuln" |
		jq -r --slurpfile m "$docdir/msrc-successor.json" '
			select(.CVEID | test("^CVE-[0-9]{4}-[0-9]{4,}$")) | .CVEID as $c
			| first(.Products[]?.KBs[]?.Article | select($m[0][.] != null)) as $a
			| "\($c) \($a) \($m[0][$a])"' | head -n 20 || true)
	while read -r c f n; do
		[ -n "$c" ] || continue
		# A product fixed by that KB whose name no other product's name
		# contains, so --product selects it alone.
		p=$(curl -sf "$base/v1/msrc/vulnerabilities/$c" | jq -r --arg k "$f" '
			[.products[].name | ascii_downcase] as $all
			| first(.products[] | select(any(.kbs[]?; .article == $k)) | .name
				| select(ascii_downcase as $n | [$all[] | select(contains($n))] | length == 1))' || true)
		if [ -n "$p" ]; then
			kb_cve=$c kb_fix=$f kb_next=$n kb_product=$p
			break
		fi
	done <<<"$kb_candidates"
fi
adv=$(curl -sf "$base/v1/cves/$cve_id" | jq -r '.paloalto[0].advisoryId // empty' || true)
check "examples: inputs from the loaded rows (cpe '$ex_cpe'; '$kb_cve' fixed by KB$kb_fix, superseded by KB$kb_next, product '$kb_product'; advisory '$adv')" \
	bash -c '[[ $1 == cpe:/* ]] && [[ $2 =~ ^CVE- ]] && [[ $3 =~ ^[0-9]{5,8}$ ]] && [[ $4 =~ ^[0-9]{5,8}$ ]] && [ -n "$5" ] && [ -n "$6" ]' \
	_ "$ex_cpe" "${kb_cve:-}" "${kb_fix:-}" "${kb_next:-}" "$kb_product" "$adv"
for s in check-sources.sh cve-card.sh cpe-exposure.sh oval-package-fix.sh kb-coverage.sh; do
	check "examples: $s --help prints usage and exits 2" ex 2 '^usage: ' "$s" --help
done
for s in cve-card.sh oval-package-fix.sh kb-coverage.sh; do
	check "examples: $s with no arguments prints usage and exits 2" ex 2 '^usage: ' "$s"
done
mkdir -p "$exdir/bin"
ln -s "$(command -v curl)" "$exdir/bin/curl"
check "examples: check-sources.sh without jq on the PATH names jq and exits 2" \
	bash -c 'out=$(PATH=$1 /bin/bash examples/check-sources.sh 2>&1); [ $? = 2 ] && grep -q jq <<<"$out"' _ "$exdir/bin"

check "examples: check-sources.sh exits 1 with alpine 3.99 unavailable" \
	ex 1 '^oval +alpine +3\.99 +unavailable' check-sources.sh
check "examples: check-sources.sh --source msrc exits 0" ex 0 '^msrc +' check-sources.sh --source msrc
check "examples: check-sources.sh --source msrc prints only msrc rows" \
	bash -c 'set -o pipefail; VULNFEED_URL=$1 examples/check-sources.sh --source msrc 2>/dev/null |
		awk "NR > 1 {rows++; if (\$1 != \"msrc\") bad = 1} END {exit bad || rows == 0}"' _ "$base"

check "examples: cve-card.sh $cve_id names the CVE" ex 0 "^$cve_id\$" cve-card.sh "$cve_id"
check "examples: cve-card.sh $cve_id shows advisory $adv" \
	ex 0 "^  paloalto +$(ere "$adv")" cve-card.sh "$cve_id"
check "examples: cve-card.sh $oval_cve --oval alpine/3.24 lists a definition's packages" \
	ex 0 '^    [^ ].*  (fixed in |no fix)' cve-card.sh "$oval_cve" --oval alpine/3.24
check "examples: cve-card.sh CVE-2099-0000001 exits 3" ex 3 '' cve-card.sh CVE-2099-0000001
check "examples: cve-card.sh cve-2024-3400 reports the 422 and exits 2" ex 2 '^422 ' cve-card.sh cve-2024-3400

printf '# e2e inventory\n\n%s\n' "$ex_cpe" >"$exdir/inventory"
printf '# nothing matches\n\ncpe:/a:vulnfeed-e2e:none  # made up\n' >"$exdir/none"
check "examples: cpe-exposure.sh lists $cve_id for $ex_cpe and exits 1" \
	ex 1 "$(printf '\t%s\t' "$cve_id")" cpe-exposure.sh "$exdir/inventory"
check "examples: cpe-exposure.sh with VULNFEED_PAGE_LIMIT=1 lists the same CVEs" \
	bash -c 'a=$(VULNFEED_URL=$1 examples/cpe-exposure.sh "$2" 2>/dev/null)
		b=$(VULNFEED_URL=$1 VULNFEED_PAGE_LIMIT=1 examples/cpe-exposure.sh "$2" 2>/dev/null)
		[ "$(wc -l <<<"$a")" -gt 2 ] && [ "$a" = "$b" ]' _ "$base" "$exdir/inventory"
check "examples: cpe-exposure.sh on an inventory with no match exits 0" \
	ex 0 ': 0 matching CVEs' cpe-exposure.sh "$exdir/none"
check "examples: cpe-exposure.sh --search '$title' finds it" \
	ex 0 "$(ere "$title")" cpe-exposure.sh --search "$title" --limit 1

check "examples: oval-package-fix.sh alpine 3.24 $oval_pkg lists definitions" \
	ex 0 ': [1-9][0-9]* entries for ' oval-package-fix.sh alpine 3.24 "$oval_pkg"
check "examples: oval-package-fix.sh debian 11 openssl exits 3" ex 3 '' oval-package-fix.sh debian 11 openssl

check "examples: kb-coverage.sh $kb_cve KB$kb_next is covered through supersedence" \
	ex 0 "^COVERED .*KB${kb_next:-x} \\(supersedes fix KB${kb_fix:-x}\\)" \
	kb-coverage.sh "${kb_cve:-x}" "${kb_next:-1}" --product "$kb_product"
check "examples: kb-coverage.sh $kb_cve 99999999 is not covered and exits 1" \
	ex 1 "^NOT COVERED .*KB${kb_fix:-x}" kb-coverage.sh "${kb_cve:-x}" 99999999 --product "$kb_product"
check "examples: kb-coverage.sh CVE-2099-0000001 exits 3" ex 3 '' kb-coverage.sh CVE-2099-0000001 99999999
# <<< examples (add-examples)

# serve cannot write the volume. Its image has no shell to try it with, so
# read the mount's mode from the running container.
check "serve mounts /var/lib/vulnfeed read-only" \
	bash -c "[ \"\$($ENGINE inspect --format '{{range .Mounts}}{{if eq .Destination \"/var/lib/vulnfeed\"}}{{.RW}}{{end}}{{end}}' $(compose ps -q vulnfeed))\" = false ]"

# Serve holds no ingest credentials.
serve_id=$(compose ps -q vulnfeed)
check "serve container holds no ingest credentials" \
	bash -c "! $ENGINE inspect --format '{{range .Config.Env}}{{println .}}{{end}}' $serve_id | grep -q INGEST"

# ingest-export, review focus 5: serve recreated on an empty VULNFEED_DATA
# directory starts and reads every item as never-loaded, as on a fresh volume.
# vfdata holds loaded data by now, so never-loaded also shows the bind took
# effect. This runs last because it replaces the serve container.
mkdir -p "$exportdir"
chmod 755 "$exportdir"
set +e
VULNFEED_DATA="$exportdir" compose up -d --wait vulnfeed >/dev/null 2>&1
export_up=$?
set -e
check "serve starts on an empty VULNFEED_DATA directory" test "$export_up" = 0
check "GET /v1/sources on an empty VULNFEED_DATA directory is 200 with no item loaded" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '(.items | length > 0) and all(.items[]; .status == \"never-loaded\" or .status == \"disabled\")' >/dev/null"

if [ "$failures" -gt 0 ]; then
	echo "e2e: $failures check(s) failed" >&2
	exit 1
fi
echo "e2e: all checks passed"
