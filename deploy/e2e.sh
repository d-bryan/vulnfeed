#!/usr/bin/env bash
# End-to-end check of the compose deployment: TEST-018 (loopback only by
# default) and TEST-017 in part (compose comes up and serves; the CVE, CPE,
# OVAL and MSRC sources each ingest real data and serve it, which needs the
# network). Run from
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
cleanup() {
	compose --profile ingest down -v >/dev/null 2>&1 || true
	if [ "${#created[@]}" -gt 0 ]; then
		$ENGINE rm -f "${created[@]}" >/dev/null 2>&1 || true
	fi
	rm -f "$envfile" "$cfgfile"
	rm -rf "$docdir"
}
trap cleanup EXIT

umask 077
{
	echo "POSTGRES_PASSWORD=$(openssl rand -hex 16)"
	echo "VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 16)"
	echo "VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 16)"
	echo "VULNFEED_CONFIG_FILE=./$cfgname"
} >"$envfile"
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

# Spec local-deployment, "Compose reads settings from a mounted config
# file": scenario "Environment still wins" (the file sets 127.0.0.1:9090).
check "GET /healthz on 127.0.0.1 is 200 (the environment's listen address wins over the file)" \
	test "$(curl -s -o /dev/null -w '%{http_code}' "$base/healthz")" = 200
check "GET /readyz on 127.0.0.1 is 200 once PostgreSQL answers" test "$ready" = 1
# Spec api-contract, "Requests for unknown host names are refused": scenario
# "Every listen address is checked". Inside the container serve listens on
# 0.0.0.0, so this proves the check runs there (harden-serve-http O1 c).
check "a request with an unlisted Host is refused with 421" \
	test "$(curl -s -o /dev/null -w '%{http_code}' -H 'Host: attacker.example' "$base/healthz")" = 421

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

# TEST-017, CVE part (add-cve-module design D13): ingest runs as its own
# one-shot service and loads the smallest CVE feed (Palo Alto, about 2 MB on
# GHCR, so this needs the network); serve then reads it back. The CVE ID
# comes from the loaded rows, never from a hard-coded upstream record.
set +e
ingest_out=$(compose run --rm ingest cve --feed paloalto 2>&1)
ingest_code=$?
set -e
check "compose run --rm ingest cve --feed paloalto exits 0" test "$ingest_code" = 0
if [ "$ingest_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$ingest_out" | tail -20 >&2
fi
cve_id=$(compose exec -T postgres psql -U postgres -d vulnfeed -tAc \
	"SELECT cve_id FROM cve.paloaltos WHERE cve_id ~ '^CVE-[0-9]{4}-[0-9]{4,}$' ORDER BY cve_id LIMIT 1" \
	2>/dev/null | tr -d '[:space:]' || true)
check "cve.paloaltos holds a CVE ID ('${cve_id}')" \
	bash -c "[[ '$cve_id' =~ ^CVE-[0-9]{4}-[0-9]{4,}\$ ]]"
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
# serve reads it back through all three CPE operations. Vendor, product and
# title come from the loaded rows.
set +e
cpe_out=$(compose run --rm ingest cpe --feed vuls 2>&1)
cpe_code=$?
set -e
check "compose run --rm ingest cpe --feed vuls exits 0" test "$cpe_code" = 0
if [ "$cpe_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$cpe_out" | tail -20 >&2
fi
psql_one() {
	compose exec -T postgres psql -U postgres -d vulnfeed -tAc "$1" 2>/dev/null || true
}
cpe_id=$(psql_one "SELECT id FROM cpe.categorized_cpes WHERE fetch_type = 'vls' AND title <> '' ORDER BY id LIMIT 1" | tr -d '[:space:]')
vendor=$(psql_one "SELECT vendor FROM cpe.categorized_cpes WHERE id = ${cpe_id:-0}")
product=$(psql_one "SELECT product FROM cpe.categorized_cpes WHERE id = ${cpe_id:-0}")
title=$(psql_one "SELECT title FROM cpe.categorized_cpes WHERE id = ${cpe_id:-0}")
check "cpe.categorized_cpes holds a vuls CPE ('${vendor}' '${product}' '${title}')" \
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
# service; serve reads it back through all three OVAL operations, for a
# package and a CVE taken from the loaded rows. Alpine names no advisories.
set +e
oval_out=$(compose run --rm ingest oval --family alpine --release 3.24 2>&1)
oval_code=$?
set -e
check "compose run --rm ingest oval --family alpine --release 3.24 exits 0" test "$oval_code" = 0
if [ "$oval_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$oval_out" | tail -20 >&2
fi
oval_pkg=$(psql_one "SELECT p.name FROM oval.packages p JOIN oval.definitions d ON p.definition_id = d.id
	JOIN oval.roots r ON d.root_id = r.id WHERE r.family = 'alpine' AND r.os_version = '3.24' ORDER BY p.name LIMIT 1" | tr -d '[:space:]')
oval_cve=$(psql_one "SELECT c.cve_id FROM oval.cves c JOIN oval.advisories a ON c.advisory_id = a.id
	JOIN oval.definitions d ON a.definition_id = d.id JOIN oval.roots r ON d.root_id = r.id
	WHERE r.family = 'alpine' AND r.os_version = '3.24' AND c.cve_id ~ '^CVE-[0-9]{4}-[0-9]{4,}$' ORDER BY c.cve_id LIMIT 1" | tr -d '[:space:]')
check "oval tables hold an alpine/3.24 package ('${oval_pkg}') and CVE ('${oval_cve}')" \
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
# serve then reads both operations back for IDs taken from the loaded rows.
set +e
msrc_out=$(compose run --rm ingest msrc 2>&1)
msrc_code=$?
set -e
check "compose run --rm ingest msrc exits 0" test "$msrc_code" = 0
if [ "$msrc_code" != 0 ]; then
	echo "e2e: ingest output (last 20 lines):" >&2
	printf '%s\n' "$msrc_out" | tail -20 >&2
fi
check "GET /v1/sources: msrc is ok with a 40-character commit as upstreamVersion" \
	bash -c "curl -sf '$base/v1/sources' | jq -e '
		[.items[] | select(.source == \"msrc\")] | length == 1 and .[0].status == \"ok\" and
		(.[0].upstreamVersion | test(\"^[0-9a-f]{40}$\"))' >/dev/null"
msrc_cve=$(psql_one "SELECT cve_id FROM msrc.vulnerabilities WHERE cve_id ~ '^CVE-[0-9]{4}-[0-9]{4,}$' ORDER BY cve_id LIMIT 1" | tr -d '[:space:]')
msrc_kb=$(psql_one "SELECT kb_id FROM msrc.kb_supersedence WHERE kb_id ~ '^[0-9]{5,8}$' ORDER BY kb_id LIMIT 1" | tr -d '[:space:]')
check "msrc tables hold a CVE ID ('${msrc_cve}') and a superseded KB ('${msrc_kb}')" \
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

# Serve holds no ingest credentials.
serve_id=$(compose ps -q vulnfeed)
check "serve container holds no ingest credentials" \
	bash -c "! $ENGINE inspect --format '{{range .Config.Env}}{{println .}}{{end}}' $serve_id | grep -q INGEST"

if [ "$failures" -gt 0 ]; then
	echo "e2e: $failures check(s) failed" >&2
	exit 1
fi
echo "e2e: all checks passed"
