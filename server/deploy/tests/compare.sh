#!/usr/bin/env bash
# Real-data comparison of two vulnfeed builds (deploy/tests/README.md).
#
#   deploy/tests/compare.sh <old-git-ref> msrc
#   deploy/tests/compare.sh <old-git-ref> oval
#   deploy/tests/compare.sh <old-git-ref> cpe
#   deploy/tests/compare.sh <old-git-ref> cve
#
# Confirms that the build in the working tree answers the MSRC, OVAL, CPE or
# CVE operations byte for byte as the build at <old-git-ref> does, on real
# data. Environment: COMPARE_SAMPLE (default 2000) sets how many IDs of each
# kind are requested; VULNFEED_TEST_PORT (default 18080); for oval,
# COMPARE_OVAL_RELEASES (below); for cpe, COMPARE_SEARCH (below); for cve,
# COMPARE_CPE (below).
#
# Each side runs from its own deploy/compose.yaml, and starts PostgreSQL only
# when that file defines a postgres service (compose config --services): an
# old ref from before owned-sqlite-storage phase 4 has one, the working tree
# none.
#
# msrc mode, in order, on the vulnfeed-test compose project:
#
#  1. Extracts <old-git-ref> with `git archive` into a directory under build/
#     (git-ignored, and inside the repository because the Podman machine
#     shares the repository with its VM but not the host's temp directory).
#     The working tree, the branch and the index are never touched.
#  2. Resolves `main` of vulsio/windows-vuln-feed to a commit, once, and pins
#     sources.msrc.ref to it for both runs through a settings file.
#  3. Downloads the two data files at that commit and picks the IDs. Only IDs
#     in the API's forms are kept: CVE-<4 digits>-<4 or more digits> for CVEs
#     and 5 to 8 digits for KBs. Any other ID is 422 on both sides before a
#     lookup runs, so it would only shrink the sample. The sample is the first
#     N kept IDs of each file after ordering them by a Park-Miller generator
#     (x = 16807 * x mod 2147483647) seeded with 5, with one draw per kept ID
#     in file order. The first 10 draws are dropped, since a small seed starts
#     small. The filter and the generator are written out in awk, so the same
#     commit gives the same sample on every awk and every machine.
#  4. For each build in turn (old, then new): builds its images (tags
#     localhost/vulnfeed:cmp-old and cmp-new, and the ingest pair), starts
#     serve (with PostgreSQL, if its compose file has it), runs `ingest
#     msrc`, requests getMsrcVulnerability for the sampled CVE IDs and
#     getKbSupersedence for the sampled KB IDs, writes each response's status
#     and body to a file, and runs `down -v`. Each build runs from its own
#     deploy/compose.yaml, so an old one keeps its PostgreSQL path and the new
#     one the storage.dir path.
#  5. Compares the two directories and prints how many requests differ.
#
# oval mode: steps 1, 4 and 5 as above, with `ingest oval`, and:
#
#  - Settings. A settings file pins sources.oval to one release per family,
#    from COMPARE_OVAL_RELEASES (default "debian=12 ubuntu=24.04 alpine=3.24
#    redhat=9 oracle=9 amazon=2023 fedora=45 suse.suse-enterprise-server=15
#    suse.opensuse-leap=16.0"). A family it leaves out is turned off ([]).
#    OVAL feeds have no revision to pin, so the two ingests run back to back
#    and a difference is checked against the feed before it counts
#    (deploy/tests/README.md).
#  - Request list, made once from the old side after its ingest:
#    listOvalAdvisories of each release, every page (limit=25, the
#    maximum); the (release, CVE) pairs from those pages and, for alpine,
#    which names no advisories, from Alpine's two secdb files; the (release,
#    package) pairs from the old side's listOvalByCve answers for the sampled
#    CVEs (affectedPackages[].name). The same sampler, seed 5, picks
#    COMPARE_SAMPLE pairs of each kind from the sorted, distinct pairs, CVE
#    IDs in the API's form only. A dotless suse-enterprise-server release
#    such as 15 also serves its service packs, so each of its requests is
#    also made for 15.1 to 15.7; one with no root answers empty on both sides.
#  - Replay. The list is replayed on each side. A package or advisories
#    request follows nextCursor and keeps every page's status and body, in
#    order, as one request.
#  - Comparison. Status and body compare byte for byte. A package or CVE
#    body that differs is compared again after a jq canonicalization that
#    sorts, by tojson, the arrays inside each definition whose order is
#    unspecified today (affectedPackages, references, and the advisory's
#    cves, bugzillas, affectedResolutions with their components, and
#    affectedCpes), as the parity tests do.
#  - On a difference it lists every differing request and keeps both
#    directories, the request list, the ingest logs and each side's
#    GET /v1/sources.
#
# cpe mode: steps 1, 4 and 5 as above, with `ingest cpe`, and:
#
#  - Settings. A settings file sets sources.cpe to the default feeds (nvd
#    and vuls on, jvn off). go-cpe's feeds cannot be pinned (nvd fetches two
#    GHCR tags by name, vuls fetches the master branch), so the two ingests
#    run back to back. Right before and right after each ingest the script
#    records and prints the two GHCR manifest digests and vuls.json's
#    SHA-256 (<side>-feeds-before.txt, <side>-feeds-after.txt), so a
#    difference can be checked against the feed before it counts
#    (deploy/tests/README.md).
#  - Request list, made once from the old side after its ingest: the walk of
#    listCpeVendorProducts (limit=50, the maximum); COMPARE_SAMPLE (vendor,
#    product) pairs, chosen by the same sampler, seed 5, from the distinct
#    pairs of that walk, each a listCpes walk at limit=50; COMPARE_SEARCH
#    (default 200) searchCpes requests at limit=50, whose title is
#    "<vendor> <product>" with WFN backslashes removed, from the first
#    sampled pairs; /v1/cpes/nosuch/pair and
#    /v1/cpes/vendor-products?cursor=!! (422).
#  - Replay. The list is replayed on each side, one request at a time, so
#    the two-slot search gate never answers busy. A paged request follows
#    nextCursor and keeps every page's status and body, in order, as one
#    request.
#  - Comparison. Status and body compare byte for byte, with no
#    canonicalization: no CPE array has unspecified order.
#  - A partly failed ingest. An `ingest cpe` that exits 3 (a feed failed, the
#    others loaded) does not end the run, since a feed can hold data neither
#    build can store; what loaded is compared, and the outcome (the exit code
#    and each cpe feed's status in GET /v1/sources) counts as one more
#    request, so a feed that fails on one side only is a difference, and so
#    is a /v1/sources answer that cannot be read on either side. Any other
#    non-zero exit ends the run. The last line names the feeds compared
#    (ok on both sides) and those that failed on both. An old side that
#    lists no vendor/product pair ends the run with exit 1: nothing would
#    be compared.
#  - On a difference it keeps the same evidence as oval, with the feed
#    records.
#
# cve mode: steps 1, 4 and 5 as above, with `ingest cve`, and:
#
#  - Settings. A settings file sets sources.cve to the default feeds (jvn
#    off). The GHCR and GitHub feeds cannot be pinned, so the two ingests run
#    back to back. Right before its ingest each side records and prints the
#    manifest digests of the five GHCR feeds (nvd, vulncheck, euvd, cisco,
#    paloalto), and the head commits of the two GitHub branches (mitre,
#    fortinet) the other feeds download (<side>-feeds.txt), so a difference
#    can be checked against the feed before it counts (deploy/tests/README.md).
#  - Request list, made once from the old side after its ingest: the full
#    listCveIds walk at limit=50, compared as one list of pages;
#    COMPARE_SAMPLE IDs sampled from it by the same sampler, seed 5, each a
#    getCve, and getCvesBatch over them in chunks of 50 (POST); COMPARE_CPE
#    (default 200) CPE 2.2 URIs sampled from the distinct cpe:/ URIs of those
#    getCve answers (the uri of every affected or cpes entry, or the entry
#    itself when it is a string), each as given and without its version
#    (cpe:/<part>:<vendor>:<product>), as listCveIds?cpe= walked at limit=50
#    and listCvesByCpe walked at limit=25 (its maximum); every
#    listCveAdvisories walk for euvd, fortinet, paloalto and cisco at
#    limit=25; getCve of CVE-2099-0000001 and listCveIds?cursor=!! (422).
#  - Replay, as cpe: one request at a time, a paged request following
#    nextCursor and kept as all its pages.
#  - Comparison. Status and body compare byte for byte. A body that differs
#    is compared again after a jq canonicalization that sorts, by tojson,
#    each feed array of every CVE detail and every array nested inside one,
#    as parityEqual does (internal/source/cve/parity_requests_test.go).
#  - A partly failed ingest is handled as in cpe mode: exit 3 does not end
#    the run, what loaded is compared, and the outcome (the exit code and
#    each cve feed's status) is one more request.
#  - On a difference it keeps the same evidence as oval, with the feed
#    records.
#
# Exit 0 only when no request differs. Exit 1 for a difference or any failure,
# 2 for a bad argument.
#
# It reaches the real network: for msrc, GitHub's API and
# raw.githubusercontent.com, and the ingests fetch the real MSRC files; for
# oval, secdb.alpinelinux.org and every configured release's feeds; for cpe,
# ghcr.io and raw.githubusercontent.com, and the ingests' feeds; for cve,
# ghcr.io and api.github.com, and the ingests' feeds. It names only the
# project vulnfeed-test, its volumes and its own two image pairs; never
# vulnfeed, vulnfeed-local or vulnfeed-e2e. Like full-ingest.sh, it refuses
# to start if the project, either of its volumes (vulnfeed-test_vfdata, and
# vulnfeed-test_pgdata, which an old ref's PostgreSQL creates) or its port
# exists. deploy/compose.yaml pins its container names (container_name), so
# it also refuses while any container of those names exists, such as the
# vulnfeed-local stack's vulnfeed-serve (or an old ref's vulnfeed-db): it
# never starts beside another stack,
# and never takes one down. It checks the old ref's compose file the same
# way, and both again before each side starts. It uses `podman compose` when
# available, else `docker compose` (override with COMPOSE="docker compose").
# Needs git, curl, jq, awk, sort, gzip, tar and openssl.
set -euo pipefail
cd "$(dirname "$0")/../.."
# Each project here uses its own vfdata volume: a VULNFEED_DATA exported in
# the shell (make export, deploy/README.md) would bind that directory instead
# and load this run's data into it. compose lets the shell override --env-file.
unset VULNFEED_DATA

PROJECT=vulnfeed-test
PORT=${VULNFEED_TEST_PORT:-18080}
SAMPLE=${COMPARE_SAMPLE:-2000}
SEARCH=${COMPARE_SEARCH:-200}
SEED=5
REPO=vulsio/windows-vuln-feed
OVAL_RELEASES=${COMPARE_OVAL_RELEASES:-debian=12 ubuntu=24.04 alpine=3.24 redhat=9 oracle=9 amazon=2023 fedora=45 suse.suse-enterprise-server=15 suse.opensuse-leap=16.0}
# The keys of sources.oval, in deploy/config.yaml's order.
OVAL_KEYS="debian ubuntu alpine redhat oracle amazon fedora suse.suse-enterprise-server suse.opensuse-leap"
# listOvalAdvisories' largest page (api.ObjectPageSize).
OVAL_PAGE=25
# listCpeVendorProducts' and listCpes' largest page (api.IDPageSize), and
# searchCpes' largest limit.
CPE_PAGE=50
# What go-cpe's nvd and vuls fetchers download at v0.10.0 (fetcher/nvd,
# fetcher/vuls), for the feed records.
CPE_GHCR_REPO=vulsio/vuls-data-db
CPE_GHCR_TAGS="vuls-data-raw-nvd-api-cpe vuls-data-raw-nvd-api-cpematch"
CPE_VULS_URL=https://raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json
CVE_CPE=${COMPARE_CPE:-200}
CVE_GHCR_REPO=vulsio/vuls-data-db
# What go-cve-dictionary's fetchers download at v0.16.2: the GHCR tags of
# ghcr.io/vulsio/vuls-data-db (fetcher.FetchFromGHCR: nvd, vulncheck, euvd,
# cisco, paloalto), and the GitHub branches mitre and fortinet fetch.
CVE_GHCR_TAGS="vuls-data-raw-nvd-api-cve vuls-data-raw-vulncheck-nist-nvd2 vuls-data-raw-enisa-euvd-list vuls-data-raw-cisco-json vuls-data-raw-paloalto-json"
CVE_GITHUB_HEADS="CVEProject/cvelistV5:main vulsio/vuls-data-raw-fortinet:main"
# listCveIds' largest page (api.IDPageSize); listCveAdvisories' and
# listCvesByCpe's (api.ObjectPageSize); getCvesBatch's most IDs.
CVE_ID_PAGE=50
CVE_OBJ_PAGE=25
CVE_BATCH=50
CVE_ADV_FEEDS="euvd fortinet paloalto cisco"

usage() {
	sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//'
}
case "${1:-}" in
-h | --help)
	usage
	exit 0
	;;
esac
if [ $# -ne 2 ]; then
	usage >&2
	exit 2
fi
OLD_REF=$1
MODE=$2
case "$MODE" in
msrc | oval | cpe | cve) ;;
*)
	echo "compare: unsupported source '$MODE' (msrc, oval, cpe or cve)" >&2
	exit 2
	;;
esac
for v in PORT SAMPLE SEARCH CVE_CPE; do
	case "${!v}" in
	'' | *[!0-9]*)
		echo "compare: $v must be a number" >&2
		exit 2
		;;
	esac
done
if [ "$PORT" = 8080 ]; then
	echo "compare: port 8080 belongs to vulnfeed-local and make e2e; choose another VULNFEED_TEST_PORT" >&2
	exit 2
fi
if [ "$SAMPLE" -lt 1 ]; then
	echo "compare: COMPARE_SAMPLE must be at least 1" >&2
	exit 2
fi

# oval_release <key>: the release COMPARE_OVAL_RELEASES gives the key, or
# nothing.
oval_release() {
	local tok
	for tok in $OVAL_RELEASES; do
		if [ "${tok%%=*}" = "$1" ]; then
			printf '%s\n' "${tok#*=}"
			return 0
		fi
	done
}
if [ "$MODE" = oval ]; then
	seen=' '
	for tok in $OVAL_RELEASES; do
		key=${tok%%=*}
		rel=${tok#*=}
		case " $OVAL_KEYS " in
		*" $key "*) ;;
		*)
			echo "compare: COMPARE_OVAL_RELEASES: unknown family '$key' (one of: $OVAL_KEYS)" >&2
			exit 2
			;;
		esac
		case "$seen" in
		*" $key "*)
			echo "compare: COMPARE_OVAL_RELEASES: '$key' given twice; give one release per family" >&2
			exit 2
			;;
		esac
		seen="$seen$key "
		if ! [[ $rel =~ ^[0-9]+(\.[0-9]+)*$ ]]; then
			echo "compare: COMPARE_OVAL_RELEASES: '$tok' is not <family>=<release>, such as debian=12" >&2
			exit 2
		fi
	done
	if [ "$seen" = ' ' ]; then
		echo "compare: COMPARE_OVAL_RELEASES names no release" >&2
		exit 2
	fi
fi

for tool in git curl jq awk sort gzip tar openssl; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "compare: $tool is required" >&2
		exit 2
	fi
done
if ! git rev-parse --verify --quiet "$OLD_REF^{commit}" >/dev/null; then
	echo "compare: '$OLD_REF' is not a commit of this repository" >&2
	exit 2
fi
OLD_SHA=$(git rev-parse "$OLD_REF^{commit}")

if [ -z "${COMPOSE:-}" ]; then
	if command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
		COMPOSE="podman compose"
	else
		COMPOSE="docker compose"
	fi
fi
ENGINE=${COMPOSE%% *}

# check_names <compose file>: refuses when a container named by the file's
# container_name settings exists. deploy/compose.yaml pins those names, so
# the owner's vulnfeed-local stack (vulnfeed-db and the others) blocks this
# one, and a failed `up` here must never lead to a `down` that reaches it.
# The names come from the file, not from a list kept here. A file with none
# is refused too: either the parse missed them, and the check would pass
# without checking, or the file changed and this check needs a new look.
check_names() {
	local name taken='' count=0
	while read -r name; do
		# YAML may quote the name.
		name=${name#[\"\']}
		name=${name%[\"\']}
		[ -n "$name" ] || continue
		count=$((count + 1))
		if $ENGINE container inspect "$name" >/dev/null 2>&1; then
			taken="$taken $name"
		fi
	done < <(sed -n 's/^[[:space:]]*container_name:[[:space:]]*\([^[:space:]#]*\).*/\1/p' "$1")
	if [ "$count" -eq 0 ]; then
		echo "compare: found no container_name in $1, so cannot check that its containers are free; refusing. Nothing was started or removed." >&2
		return 1
	fi
	if [ -n "$taken" ]; then
		echo "compare: container(s)$taken already exist, and $1 pins those names." >&2
		echo "compare: another stack (vulnfeed-local?) is up; run \`make down\` first. Nothing was started or removed." >&2
		return 1
	fi
}

check_names deploy/compose.yaml || exit 1
if [ -n "$($ENGINE ps -a -q --filter "label=com.docker.compose.project=$PROJECT")" ] ||
	$ENGINE volume inspect "${PROJECT}_pgdata" >/dev/null 2>&1 ||
	$ENGINE volume inspect "${PROJECT}_vfdata" >/dev/null 2>&1; then
	echo "compare: project $PROJECT already exists; remove it first with deploy/tests/full-ingest.sh --down" >&2
	exit 1
fi
if (exec 3<>"/dev/tcp/127.0.0.1/$PORT") 2>/dev/null; then
	echo "compare: port $PORT is already in use; refusing to start (set VULNFEED_TEST_PORT)" >&2
	exit 1
fi

repo_root=$(pwd)
mkdir -p build
umask 077
work=$(mktemp -d "$repo_root/build/compare.XXXXXX")
envfile=$work/env
# The directories the Podman VM reads (the extracted tree, the settings
# file) must be readable by the images' non-root users.
chmod 755 "$work"
old_tree=$work/old-tree
out_old=$work/out-old
out_new=$work/out-new
data=$work/data
mkdir -p "$old_tree" "$out_old" "$out_new" "$data"

# The side whose stack this script started, so cleanup takes down only that.
# It is set after check_names has passed for the side's compose file, and
# never otherwise, so cleanup cannot run `down` on a stack that is not ours.
active=
cleanup() {
	if [ -n "$active" ]; then
		side_compose "$active" --profile ingest down -v >/dev/null 2>&1 || true
	fi
	# Its own four images only; the build cache stays.
	$ENGINE rmi localhost/vulnfeed:cmp-old localhost/vulnfeed-ingest:cmp-old \
		localhost/vulnfeed:cmp-new localhost/vulnfeed-ingest:cmp-new >/dev/null 2>&1 || true
	rm -rf "$work"
}
trap cleanup EXIT

# side_compose <old|new> <compose args>: the side's own compose file, with the
# override that gives its images and its port to this project.
side_compose() {
	local side=$1 tree=$repo_root
	shift
	[ "$side" = old ] && tree=$old_tree
	$COMPOSE -p "$PROJECT" -f "$tree/deploy/compose.yaml" -f "$work/$side.override.yaml" \
		--env-file "$envfile" "$@"
}

echo "compare: extracting $OLD_REF ($OLD_SHA) into ${old_tree#"$repo_root"/}"
# An old ref's compose bind-mounts deploy/initdb and deploy/sql into
# PostgreSQL, whose entrypoint reads them as the postgres user, so the tree
# must not inherit this script's umask 077.
# git archive without a path archives the current directory (server/) of the
# ref, so a ref in the monorepo layout comes out rooted at the server. A ref
# from before the migration has no server/ (the repository root was the
# server), so it is archived from the repository root.
old_archive_dir=.
if ! git cat-file -e "$OLD_SHA:./deploy/compose.yaml" 2>/dev/null; then
	old_archive_dir=$(git rev-parse --show-toplevel)
fi
(umask 022 && git -C "$old_archive_dir" archive --format=tar "$OLD_SHA" | tar -x -C "$old_tree")
chmod -R u=rwX,go=rX "$old_tree"
check_names "$old_tree/deploy/compose.yaml" || exit 1

# side_services <compose file>: the services `up` starts for that side, one
# per line: postgres when the file defines it (an old ref from before
# owned-sqlite-storage phase 4), then vulnfeed. --no-interpolate, because an
# old file requires its passwords before the env file exists. A file that
# cannot be read, or has no vulnfeed service, is refused rather than run
# without its database.
side_services() {
	local list
	list=$($COMPOSE -f "$1" config --no-interpolate --services 2>"$work/services.err") ||
		{ echo "compare: compose cannot read $1:" >&2; tail -5 "$work/services.err" >&2; return 1; }
	if ! grep -qx vulnfeed <<<"$list"; then
		echo "compare: $1 defines no vulnfeed service; refusing" >&2
		return 1
	fi
	if grep -qx postgres <<<"$list"; then
		echo postgres
	fi
	echo vulnfeed
}
old_services=$(side_services "$old_tree/deploy/compose.yaml") || exit 1
new_services=$(side_services "$repo_root/deploy/compose.yaml") || exit 1
echo "compare: services started: old $(paste -sd ' ' - <<<"$old_services"), new $(paste -sd ' ' - <<<"$new_services")"

# The settings file both builds read (readable by the images' users).
commit=
if [ "$MODE" = msrc ]; then
	echo "compare: resolving $REPO main"
	commit=$(curl -sf --max-time 60 -H 'Accept: application/vnd.github.sha' \
		"https://api.github.com/repos/$REPO/commits/main") ||
		{ echo "compare: could not resolve $REPO main on api.github.com" >&2; exit 1; }
	if ! [[ $commit =~ ^[0-9a-f]{40}$ ]]; then
		echo "compare: main resolved to '$commit', not a commit SHA" >&2
		exit 1
	fi
	echo "compare: pinned MSRC commit $commit"

	# A SHA pins the data (deploy/config.yaml).
	umask 022
	cat >"$work/config.yaml" <<EOF
sources:
  msrc:
    ref: $commit
EOF
	umask 077
elif [ "$MODE" = cpe ]; then
	# The default feeds, written out so both builds read the same.
	umask 022
	cat >"$work/config.yaml" <<EOF
sources:
  cpe:
    nvd: true
    vuls: true
    jvn: false
EOF
	umask 077
elif [ "$MODE" = cve ]; then
	# The default feeds, written out so both builds read the same.
	umask 022
	cat >"$work/config.yaml" <<EOF
sources:
  cve:
    nvd: true
    vulncheck: true
    euvd: true
    cisco: true
    paloalto: true
    mitre: true
    fortinet: true
    jvn: false
EOF
	umask 077
else
	# Every key of sources.oval, so that a family left out is off rather
	# than at its default releases.
	umask 022
	{
		echo "sources:"
		echo "  oval:"
		for key in $OVAL_KEYS; do
			rel=$(oval_release "$key")
			list='[]'
			[ -n "$rel" ] && list="[\"$rel\"]"
			case "$key" in
			suse.suse-enterprise-server)
				echo "    suse:"
				echo "      ${key#suse.}: $list"
				;;
			suse.*) echo "      ${key#suse.}: $list" ;;
			*) echo "    $key: $list" ;;
			esac
		done
	} >"$work/config.yaml"
	umask 077
	# One line per configured release: the family as the API's path names
	# it, a tab, the release.
	for key in $OVAL_KEYS; do
		rel=$(oval_release "$key")
		if [ -n "$rel" ]; then
			printf '%s\t%s\n' "${key#suse.}" "$rel"
		fi
	done >"$work/oval-targets"
	echo "compare: OVAL releases $(tr '\t\n' '/ ' <"$work/oval-targets")"
fi
{
	# An old ref with PostgreSQL refuses to start without its three
	# passwords; the working tree's compose file reads none.
	if grep -qx postgres <<<"$old_services"$'\n'"$new_services"; then
		echo "POSTGRES_PASSWORD=test-only-$(openssl rand -hex 16)"
		echo "VULNFEED_INGEST_PASSWORD=test-only-$(openssl rand -hex 16)"
		echo "VULNFEED_SERVE_PASSWORD=test-only-$(openssl rand -hex 16)"
	fi
	echo "VULNFEED_CONFIG_FILE=$work/config.yaml"
} >"$envfile"

for side in old new; do
	cat >"$work/$side.override.yaml" <<EOF
# Generated by deploy/tests/compare.sh: this side's image tags, and the
# loopback port (replacing the deployment's port list).
services:
  vulnfeed:
    image: localhost/vulnfeed:cmp-$side
    ports: !override
      - "127.0.0.1:$PORT:8080"
  ingest:
    image: localhost/vulnfeed-ingest:cmp-$side
EOF
done

# sample <count>: reads lines on stdin, writes count of them, in an order set
# by the seeded generator (see the header). awk, not head, takes the first
# count, because head's early exit would fail the pipeline under pipefail.
# Ties, which a generator period far beyond the input size makes rare, break
# on the rest of the line (an ID, or oval's tab-separated pair).
sample() {
	awk -v seed="$SEED" 'BEGIN { x = seed; for (i = 0; i < 10; i++) x = (x * 16807) % 2147483647 } { x = (x * 16807) % 2147483647; printf "%d\t%s\n", x, $0 }' |
		LC_ALL=C sort -t "$(printf '\t')" -k1,1n -k2 |
		awk -v n="$1" 'NR <= n' | cut -f2-
}

# in_form <cve|kb>: keeps the IDs on stdin that match the API's path pattern
# (^CVE-\d{4}-\d{4,}$, ^\d{5,8}$). Spelled without {m,n} intervals, which
# some awks lack.
in_form() {
	case $1 in
	cve) awk '/^CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9][0-9]*$/' ;;
	kb) awk '/^[0-9][0-9][0-9][0-9][0-9]+$/ && length($0) <= 8' ;;
	esac
}

if [ "$MODE" = msrc ]; then
	# Both files at the pinned commit, and their IDs.
	raw="https://raw.githubusercontent.com/$REPO/$commit"
	echo "compare: downloading the two files at the pinned commit"
	curl -sf --max-time 600 -o "$data/vulnerability.json.gz" "$raw/dist/vulnerability/vulnerability.json.gz" ||
		{ echo "compare: could not download the vulnerability file at $commit" >&2; exit 1; }
	curl -sf --max-time 600 -o "$data/supercedence.json.gz" "$raw/dist/supercedence/supercedence.json.gz" ||
		{ echo "compare: could not download the supersedence file at $commit" >&2; exit 1; }

	# ids <file.gz> <field>: the field of every element of the top-level
	# array, in file order. --stream keeps memory to one value, because the
	# vulnerability file is 244 MB as JSON; a path of length 2 is [index,
	# field], so a field of the same name deeper in a record is not matched.
	ids() {
		gzip -dc "$1" | jq -r --stream -n --arg f "$2" \
			'inputs | select(length == 2 and (.[0] | length) == 2 and .[0][1] == $f) | .[1]'
	}

	echo "compare: sampling $SAMPLE CVE IDs and $SAMPLE KB IDs (seed $SEED)"
	ids "$data/vulnerability.json.gz" CVEID >"$work/cve-all"
	ids "$data/supercedence.json.gz" KBID >"$work/kb-all"
	in_form cve <"$work/cve-all" | sample "$SAMPLE" >"$work/cve-ids"
	in_form kb <"$work/kb-all" | sample "$SAMPLE" >"$work/kb-ids"
	for kind in cve kb; do
		all=$(wc -l <"$work/$kind-all" | tr -d ' ')
		kept=$(in_form "$kind" <"$work/$kind-all" | wc -l | tr -d ' ')
		echo "compare: $kind: $kept of $all IDs in the API's form"
	done
	rm -f "$work/cve-all" "$work/kb-all"
	echo "compare: $(wc -l <"$work/cve-ids" | tr -d ' ') CVE IDs, $(wc -l <"$work/kb-ids" | tr -d ' ') KB IDs sampled"
fi
rm -rf "$data"

# request <dir> <name> <path>: the response's status and body, in files named
# for the request's position in the sample, so an ID never names a file.
request() {
	local code
	code=$(curl -s --max-time 60 -o "$1/$2.body" -w '%{http_code}' "http://127.0.0.1:$PORT$3" || true)
	printf '%s\n' "${code:-000}" >"$1/$2.status"
}

# fetch_pages <file prefix> <path>: requests path and, while the answer is a
# 200 with a nextCursor, the next page. Each page's status is a line of
# <prefix>.status and its body a line of <prefix>.body, in order. A request
# with no cursor (listOvalByCve) is one page.
fetch_pages() {
	local prefix=$1 path=$2 sep='?' cursor='' code pages=0
	case $path in *\?*) sep='&' ;; esac
	: >"$prefix.status"
	: >"$prefix.body"
	while :; do
		pages=$((pages + 1))
		if [ -n "$cursor" ]; then
			code=$(curl -s --max-time 60 -o "$work/page" -w '%{http_code}' \
				"http://127.0.0.1:$PORT$path${sep}cursor=$cursor" || true)
		else
			code=$(curl -s --max-time 60 -o "$work/page" -w '%{http_code}' "http://127.0.0.1:$PORT$path" || true)
		fi
		: >>"$work/page"
		printf '%s\n' "${code:-000}" >>"$prefix.status"
		cat "$work/page" >>"$prefix.body"
		printf '\n' >>"$prefix.body"
		[ "$code" = 200 ] || return 0
		# The cursor arrives URI-encoded for the next request.
		cursor=$(jq -r '.nextCursor // empty | @uri' "$work/page" 2>/dev/null || true)
		[ -n "$cursor" ] || return 0
		# A cursor that never ends is a failure of its own; the line makes
		# the request differ from any real answer.
		if [ "$pages" -ge 100000 ]; then
			printf 'compare: gave up after %s pages\n' "$pages" >>"$prefix.status"
			return 0
		fi
	done
}

# post_json <file prefix> <path> <json>: one POST of the JSON body, its
# status and body written as fetch_pages writes a one-page request.
post_json() {
	local code
	: >"$work/page"
	code=$(curl -s --max-time 60 -o "$work/page" -w '%{http_code}' -H 'Content-Type: application/json' \
		--data-binary "$3" "http://127.0.0.1:$PORT$2" || true)
	printf '%s\n' "${code:-000}" >"$1.status"
	cat "$work/page" >"$1.body"
	printf '\n' >>"$1.body"
}

# oval_expand <family> <release>: the releases a request for this release
# is made for. A dotless suse-enterprise-server release also serves its
# service packs <release>.1 to <release>.7.
oval_expand() {
	printf '%s\n' "$2"
	if [ "$1" = suse-enterprise-server ] && [[ $2 != *.* ]]; then
		local n
		for n in 1 2 3 4 5 6 7; do
			printf '%s.%s\n' "$2" "$n"
		done
	fi
}

# oval_list: writes the request list, one "<kind>\t<path>" line per request
# (kind adv, cve or pkg), from the old side's answers (see the header).
oval_list() {
	local fam rel r cve name repo probe=$work/probe
	: >"$work/requests"
	: >"$work/cve-pool"
	while IFS=$'\t' read -r fam rel; do
		for r in $(oval_expand "$fam" "$rel"); do
			printf 'adv\t/v1/oval/%s/%s/advisories?limit=%s\n' "$fam" "$r" "$OVAL_PAGE" >>"$work/requests"
			fetch_pages "$probe" "/v1/oval/$fam/$r/advisories?limit=$OVAL_PAGE"
			{ jq -r '.items[]?.cveIds[]?' "$probe.body" 2>/dev/null || true; } | in_form cve |
				awk -v f="$fam" -v r="$rel" '{ print f "\t" r "\t" $0 }' >>"$work/cve-pool"
		done
		if [ "$fam" = alpine ]; then
			# goval's two URLs (fetcher/alpine at v0.15.3); goval keeps the
			# text of a secfixes entry before its first space.
			for repo in main community; do
				curl -sf --max-time 120 -o "$probe.yaml" "https://secdb.alpinelinux.org/v$rel/$repo.yaml" ||
					{ echo "compare: could not download Alpine's v$rel/$repo.yaml" >&2; return 1; }
				awk '$1 == "-" && $2 ~ /^CVE-/ { print $2 }' "$probe.yaml" | in_form cve |
					awk -v f="$fam" -v r="$rel" '{ print f "\t" r "\t" $0 }' >>"$work/cve-pool"
			done
		fi
	done <"$work/oval-targets"
	LC_ALL=C sort -u "$work/cve-pool" | sample "$SAMPLE" >"$work/cve-sample"
	echo "compare: $(wc -l <"$work/cve-sample" | tr -d ' ') (release, CVE) pairs sampled of $(LC_ALL=C sort -u "$work/cve-pool" | wc -l | tr -d ' ')"

	: >"$work/pkg-pool"
	while IFS=$'\t' read -r fam rel cve; do
		for r in $(oval_expand "$fam" "$rel"); do
			printf 'cve\t/v1/oval/%s/%s/cves/%s\n' "$fam" "$r" "$cve" >>"$work/requests"
			fetch_pages "$probe" "/v1/oval/$fam/$r/cves/$cve"
			{ jq -r '.definitions[]?.affectedPackages[]?.name' "$probe.body" 2>/dev/null || true; } |
				awk -v f="$fam" -v r="$rel" 'NF { print f "\t" r "\t" $0 }' >>"$work/pkg-pool"
		done
	done <"$work/cve-sample"
	LC_ALL=C sort -u "$work/pkg-pool" | sample "$SAMPLE" >"$work/pkg-sample"
	echo "compare: $(wc -l <"$work/pkg-sample" | tr -d ' ') (release, package) pairs sampled of $(LC_ALL=C sort -u "$work/pkg-pool" | wc -l | tr -d ' ')"

	while IFS=$'\t' read -r fam rel name; do
		for r in $(oval_expand "$fam" "$rel"); do
			printf 'pkg\t/v1/oval/%s/%s/packages/%s\n' "$fam" "$r" "$(jq -rn --arg v "$name" '$v | @uri')" >>"$work/requests"
		done
	done <"$work/pkg-sample"
	rm -f "$probe.status" "$probe.body" "$probe.yaml"
	echo "compare: $(wc -l <"$work/requests" | tr -d ' ') requests in the list"
}

# cpe_feeds <file>: the feed records (see the header), one "<what> <value>"
# line each; a value that cannot be read is "unknown". Best effort: a
# failure here never fails the run.
cpe_feeds() {
	local out=$1 tok tag digest sum
	{
		echo "time $(date -u +%Y-%m-%dT%H:%M:%SZ)"
		tok=$(curl -sf --max-time 30 "https://ghcr.io/token?scope=repository:$CPE_GHCR_REPO:pull" |
			jq -r '.token // empty' 2>/dev/null || true)
		for tag in $CPE_GHCR_TAGS; do
			digest=
			if [ -n "$tok" ]; then
				digest=$(curl -sfI --max-time 30 -H "Authorization: Bearer $tok" \
					-H 'Accept: application/vnd.oci.image.manifest.v1+json' \
					"https://ghcr.io/v2/$CPE_GHCR_REPO/manifests/$tag" |
					tr -d '\r' | awk -F': ' 'tolower($1) == "docker-content-digest" { print $2 }' || true)
			fi
			echo "ghcr.io/$CPE_GHCR_REPO:$tag ${digest:-unknown}"
		done
		sum=$(curl -sf --max-time 120 "$CPE_VULS_URL" | openssl dgst -sha256 -r 2>/dev/null | cut -d' ' -f1 || true)
		echo "vuls.json sha256 ${sum:-unknown}"
	} >"$out"
}

# cpe_list: writes the request list, one "<kind>\t<path>" line per request
# (kind pairs, ent, search or bad), from the old side's answers (see the
# header). A pair travels as a JSON array line, because WFN values hold
# backslashes that a tab-separated line would escape.
cpe_list() {
	local probe=$work/probe pair
	: >"$work/requests"
	printf 'pairs\t/v1/cpes/vendor-products?limit=%s\n' "$CPE_PAGE" >>"$work/requests"
	fetch_pages "$probe" "/v1/cpes/vendor-products?limit=$CPE_PAGE"
	echo "compare: the vendor/product walk took $(wc -l <"$probe.status" | tr -d ' ') pages"
	{ jq -c '.items[]? | [.vendor, .product]' "$probe.body" 2>/dev/null || true; } |
		LC_ALL=C sort -u >"$work/pair-pool"
	sample "$SAMPLE" <"$work/pair-pool" >"$work/pair-sample"
	echo "compare: $(wc -l <"$work/pair-sample" | tr -d ' ') (vendor, product) pairs sampled of $(wc -l <"$work/pair-pool" | tr -d ' ')"
	# With no pair, every CPE request would answer empty on both sides and
	# the run would pass without comparing any CPE.
	if [ ! -s "$work/pair-sample" ]; then
		echo "compare: the old side lists no vendor/product pair; nothing to compare" >&2
		return 1
	fi
	while IFS= read -r pair; do
		printf 'ent\t%s\n' "$(jq -r --arg l "$CPE_PAGE" '"/v1/cpes/\(.[0] | @uri)/\(.[1] | @uri)?limit=\($l)"' <<<"$pair")"
	done <"$work/pair-sample" >>"$work/requests"
	awk -v n="$SEARCH" 'NR <= n' "$work/pair-sample" | while IFS= read -r pair; do
		printf 'search\t%s\n' "$(jq -r --arg l "$CPE_PAGE" \
			'"/v1/cpes/search?title=\("\(.[0]) \(.[1])" | gsub("\\\\"; "") | @uri)&limit=\($l)"' <<<"$pair")"
	done >>"$work/requests"
	printf 'bad\t/v1/cpes/nosuch/pair\n' >>"$work/requests"
	printf 'bad\t/v1/cpes/vendor-products?cursor=!!\n' >>"$work/requests"
	rm -f "$probe.status" "$probe.body" "$work/pair-pool"
	echo "compare: $(wc -l <"$work/requests" | tr -d ' ') requests in the list"
}

# cve_feeds <file>: the feed records (see the header), one "<what> <value>"
# line each; a value that cannot be read is "unknown". Best effort: a
# failure here never fails the run.
cve_feeds() {
	local out=$1 tok tag digest head repo branch sha
	{
		echo "time $(date -u +%Y-%m-%dT%H:%M:%SZ)"
		tok=$(curl -sf --max-time 30 "https://ghcr.io/token?scope=repository:$CVE_GHCR_REPO:pull" |
			jq -r '.token // empty' 2>/dev/null || true)
		for tag in $CVE_GHCR_TAGS; do
			digest=
			if [ -n "$tok" ]; then
				digest=$(curl -sfI --max-time 30 -H "Authorization: Bearer $tok" \
					-H 'Accept: application/vnd.oci.image.manifest.v1+json' \
					"https://ghcr.io/v2/$CVE_GHCR_REPO/manifests/$tag" |
					tr -d '\r' | awk -F': ' 'tolower($1) == "docker-content-digest" { print $2 }' || true)
			fi
			echo "ghcr.io/$CVE_GHCR_REPO:$tag ${digest:-unknown}"
		done
		for head in $CVE_GITHUB_HEADS; do
			repo=${head%%:*}
			branch=${head#*:}
			sha=$(curl -sf --max-time 30 -H 'Accept: application/vnd.github.sha' \
				"https://api.github.com/repos/$repo/commits/$branch" || true)
			[[ $sha =~ ^[0-9a-f]{40}$ ]] || sha=
			echo "github.com/$repo@$branch ${sha:-unknown}"
		done
	} >"$out"
}

# The CPE 2.2 URIs of a CVE detail's records: the uri of every affected or
# cpes entry at any depth (mitre nests cpes in affected), or the entry itself
# when it is a string.
cve_uris='.. | objects | (.affected, .cpes) | select(type == "array") | .[]
	| (if type == "object" then .uri else . end)
	| select(type == "string" and startswith("cpe:/"))'

# cve_list: writes the request list, one "<kind>\t<path>" line per request,
# or "batch\t<path>\t<JSON body>" for a POST (kinds ids, cve, batch, cpeids,
# bycpe, adv and bad), from the old side's answers (see the header).
cve_list() {
	local probe=$work/probe id ids uri bare u enc feed
	: >"$work/requests"
	printf 'ids\t/v1/cves/ids?limit=%s\n' "$CVE_ID_PAGE" >>"$work/requests"
	fetch_pages "$probe" "/v1/cves/ids?limit=$CVE_ID_PAGE"
	echo "compare: the CVE ID walk took $(wc -l <"$probe.status" | tr -d ' ') pages"
	{ jq -r '.items[]?' "$probe.body" 2>/dev/null || true; } | in_form cve >"$work/id-pool"
	sample "$SAMPLE" <"$work/id-pool" >"$work/id-sample"
	echo "compare: $(wc -l <"$work/id-sample" | tr -d ' ') CVE IDs sampled of $(wc -l <"$work/id-pool" | tr -d ' ')"
	# With no ID, every CVE request would answer empty on both sides and the
	# run would pass without comparing any CVE.
	if [ ! -s "$work/id-sample" ]; then
		echo "compare: the old side lists no CVE ID; nothing to compare" >&2
		return 1
	fi
	: >"$work/cpe-pool"
	while IFS= read -r id; do
		printf 'cve\t/v1/cves/%s\n' "$id" >>"$work/requests"
		fetch_pages "$probe" "/v1/cves/$id"
		{ jq -r "$cve_uris" "$probe.body" 2>/dev/null || true; } >>"$work/cpe-pool"
	done <"$work/id-sample"
	# The IDs are in the API's form, so they need no JSON escaping.
	awk -v n="$CVE_BATCH" '{ ids = ids (ids == "" ? "" : ",") "\"" $0 "\"" }
		NR % n == 0 { print ids; ids = "" } END { if (ids != "") print ids }' "$work/id-sample" |
		while IFS= read -r ids; do
			printf 'batch\t/v1/cves/batch\t{"cveIds":[%s]}\n' "$ids"
		done >>"$work/requests"
	LC_ALL=C sort -u "$work/cpe-pool" | sample "$CVE_CPE" >"$work/cpe-sample"
	echo "compare: $(wc -l <"$work/cpe-sample" | tr -d ' ') CPE URIs sampled of $(LC_ALL=C sort -u "$work/cpe-pool" | wc -l | tr -d ' ')"
	while IFS= read -r uri; do
		# cpe:/<part>:<vendor>:<product>; colons inside a 2.2 value are
		# percent-encoded, so the fields split on ":".
		bare=$(cut -d: -f1-4 <<<"$uri")
		printf '%s\n' "$uri" "$bare" | awk '!seen[$0]++' | while IFS= read -r u; do
			enc=$(jq -rn --arg v "$u" '$v | @uri')
			printf 'cpeids\t/v1/cves/ids?cpe=%s&limit=%s\n' "$enc" "$CVE_ID_PAGE"
			printf 'bycpe\t/v1/cves/by-cpe?cpe=%s&limit=%s\n' "$enc" "$CVE_OBJ_PAGE"
		done
	done <"$work/cpe-sample" >>"$work/requests"
	for feed in $CVE_ADV_FEEDS; do
		printf 'adv\t/v1/cves/advisories/%s?limit=%s\n' "$feed" "$CVE_OBJ_PAGE"
	done >>"$work/requests"
	printf 'bad\t/v1/cves/CVE-2099-0000001\n' >>"$work/requests"
	printf 'bad\t/v1/cves/ids?cursor=!!\n' >>"$work/requests"
	rm -f "$probe.status" "$probe.body" "$work/id-pool" "$work/cpe-pool"
	echo "compare: $(wc -l <"$work/requests" | tr -d ' ') requests in the list"
}

# feed_outcome <side> <ingest exit code>: the ingest's exit code and each
# feed's status of the mode's source (cpe or cve) in the side's GET
# /v1/sources, one "<feed> <status>" line each. The error texts and times
# are left out: they differ between builds by design.
feed_outcome() {
	local feeds
	echo "ingest exit $2"
	feeds=$(jq -r --arg s "$MODE" '.items[] | select(.source == $s) | "\(.feed) \(.status)"' "$work/$1-sources.json" 2>/dev/null) || feeds=
	if [ -n "$feeds" ]; then
		printf '%s\n' "$feeds"
	else
		# Named by side, so an unreadable answer never equals the other
		# side's, even when both are unreadable.
		echo "no readable $MODE status in /v1/sources on the $1 side"
	fi
}

# feed_summary: the feeds that loaded on both sides (status ok in both
# outcomes), and those that failed on both (unavailable in both), for the
# last line, such as "vuls (nvd failed on both sides)".
feed_summary() {
	local ok failed
	ok=$(awk 'NF == 2 && $2 == "ok" { n[$1]++ } END { for (k in n) if (n[k] == 2) print k }' \
		"$out_old/outcome" "$out_new/outcome" 2>/dev/null | LC_ALL=C sort | paste -sd ' ' -)
	failed=$(awk 'NF == 2 && $2 == "unavailable" { n[$1]++ } END { for (k in n) if (n[k] == 2) print k }' \
		"$out_old/outcome" "$out_new/outcome" 2>/dev/null | LC_ALL=C sort | paste -sd ' ' -)
	printf '%s' "${ok:-none}"
	[ -n "$failed" ] && printf ' (%s failed on both sides)' "$failed"
	printf '\n'
}

# replay <dir>: every request of the list, request i into <dir>/req-i.
replay() {
	local i=0 kind path body
	while IFS=$'\t' read -r kind path body; do
		i=$((i + 1))
		if [ "$kind" = batch ]; then
			post_json "$1/req-$i" "$path" "$body"
		else
			fetch_pages "$1/req-$i" "$path"
		fi
	done <"$work/requests"
}

# run_side <old|new> <out dir>
run_side() {
	local side=$1 dir=$2 tag=cmp-$1 i id enc code icode tree=$repo_root first services=$new_services
	[ "$side" = old ] && tree=$old_tree && services=$old_services
	# Checked again right before anything starts, since the earlier check
	# was minutes ago (builds, downloads).
	check_names "$tree/deploy/compose.yaml" || return 1
	active=$side
	echo "compare: [$side] building localhost/vulnfeed:$tag and localhost/vulnfeed-ingest:$tag"
	side_compose "$side" build vulnfeed >"$work/$side-build.log" 2>&1 ||
		{ tail -20 "$work/$side-build.log" >&2; return 1; }
	side_compose "$side" --profile ingest build ingest >>"$work/$side-build.log" 2>&1 ||
		{ tail -20 "$work/$side-build.log" >&2; return 1; }
	echo "compare: [$side] starting project $PROJECT (API on 127.0.0.1:$PORT)"
	# shellcheck disable=SC2086 # one service per line, split on purpose
	side_compose "$side" up --wait --quiet-pull $services >"$work/$side-up.log" 2>&1 ||
		{ tail -20 "$work/$side-up.log" >&2; return 1; }
	if [ "$MODE" = cpe ]; then
		cpe_feeds "$work/$side-feeds-before.txt"
		echo "compare: [$side] feeds before the ingest:"
		sed 's/^/  /' "$work/$side-feeds-before.txt"
	elif [ "$MODE" = cve ]; then
		cve_feeds "$work/$side-feeds.txt"
		echo "compare: [$side] feeds before the ingest:"
		sed 's/^/  /' "$work/$side-feeds.txt"
	fi
	echo "compare: [$side] ingest $MODE ($(date -u +%Y-%m-%dT%H:%M:%SZ))"
	icode=0
	side_compose "$side" run --rm ingest "$MODE" >"$work/$side-ingest.log" 2>&1 || icode=$?
	# A cpe or cve feed can fail on both sides alike (exit 3, partly
	# loaded), for data no build of either side can store; what did load is
	# still compared, and the outcome per feed is compared as one more
	# request (feed_outcome). Any other failure ends the run.
	if [ "$icode" != 0 ] && ! { { [ "$MODE" = cpe ] || [ "$MODE" = cve ]; } && [ "$icode" = 3 ]; }; then
		echo "compare: [$side] ingest $MODE failed; last lines:" >&2
		tail -20 "$work/$side-ingest.log" >&2
		return 1
	fi
	if [ "$icode" = 3 ]; then
		echo "compare: [$side] ingest $MODE partly failed (exit 3); comparing what loaded:" >&2
		{ jq -rR 'fromjson? | select((.msg // "") | test("^item failed")) | "  \(.item): \((.error // "")[0:300])"' \
			"$work/$side-ingest.log" || true; } >&2
	fi
	curl -s --max-time 30 -o "$work/$side-sources.json" "http://127.0.0.1:$PORT/v1/sources" || true
	if [ "$MODE" = cpe ]; then
		# Recorded again, so a feed that moved during the ingest shows too.
		cpe_feeds "$work/$side-feeds-after.txt"
		echo "compare: [$side] feeds after the ingest:"
		sed 's/^/  /' "$work/$side-feeds-after.txt"
		feed_outcome "$side" "$icode" >"$dir/outcome"
	elif [ "$MODE" = cve ]; then
		feed_outcome "$side" "$icode" >"$dir/outcome"
	fi
	echo "compare: [$side] requesting"
	if [ "$MODE" = msrc ]; then
		i=0
		while IFS= read -r id; do
			i=$((i + 1))
			enc=$(jq -rn --arg v "$id" '$v | @uri')
			request "$dir" "cve-$i" "/v1/msrc/vulnerabilities/$enc"
		done <"$work/cve-ids"
		i=0
		while IFS= read -r id; do
			i=$((i + 1))
			enc=$(jq -rn --arg v "$id" '$v | @uri')
			request "$dir" "kb-$i" "/v1/msrc/kbs/$enc/supersedence"
		done <"$work/kb-ids"
		first=$dir/cve-1.status
	else
		if [ "$side" = old ]; then
			if [ "$MODE" = cpe ]; then
				cpe_list || return 1
			elif [ "$MODE" = cve ]; then
				cve_list || return 1
			else
				oval_list || return 1
			fi
		fi
		replay "$dir"
		first=$dir/req-1.status
	fi
	# A run that answered nothing at all (serve down) is a failure of the
	# run, not a difference.
	code=$(head -n 1 "$first" 2>/dev/null || echo 000)
	if [ "$code" = 000 ]; then
		echo "compare: [$side] serve did not answer on 127.0.0.1:$PORT" >&2
		return 1
	fi
	side_compose "$side" --profile ingest down -v >/dev/null 2>&1 || true
	active=
}

run_side old "$out_old"
run_side new "$out_new"

# The unspecified-order arrays of each definition, sorted by their JSON
# (parityEqual in internal/source/oval/parity_requests_test.go). Every other
# array, the definitions' own order and the key order count.
canon='def srt(k): if (.[k] | type) == "array" then .[k] |= sort_by(tojson) else . end;
def defn: srt("affectedPackages") | srt("references")
	| if (.advisory | type) == "object" then .advisory |= (
		(if (.affectedResolutions | type) == "array"
			then .affectedResolutions |= map(if type == "object" then srt("components") else . end)
			else . end)
		| srt("cves") | srt("bugzillas") | srt("affectedResolutions") | srt("affectedCpes"))
	else . end;
def defs(k): if (.[k] | type) == "array" then .[k] |= map(if type == "object" then defn else . end) else . end;
if type == "object" then defs("items") | defs("definitions") else . end'

# Each feed array of every CVE detail (an object of cveId and the eight feed
# keys, in that order), and every array nested inside one, sorted by their
# JSON (parityEqual in internal/source/cve/parity_requests_test.go). Every
# other array, such as items, cves and cveIds, and the key order count.
canon_cve='def deep: if type == "array" then map(deep) | sort_by(tojson)
	elif type == "object" then map_values(deep) else . end;
def feeds: ["nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"];
walk(if type == "object" and keys_unsorted == ["cveId"] + feeds
	then reduce feeds[] as $k (.; .[$k] |= deep) else . end)'

# same_canonical <jq filter> <old body> <new body>: both bodies equal after
# the filter.
same_canonical() {
	local a b
	a=$(jq -c "$1" "$2" 2>/dev/null) || return 1
	b=$(jq -c "$1" "$3" 2>/dev/null) || return 1
	[ "$a" = "$b" ]
}

# Per request: it differs when its status or its body does.
differ=0
total=0
: >"$work/differing"
if [ "$MODE" = msrc ]; then
	for f in "$out_old"/*.status; do
		name=$(basename "$f" .status)
		total=$((total + 1))
		if ! cmp -s "$f" "$out_new/$name.status" || ! cmp -s "$out_old/$name.body" "$out_new/$name.body"; then
			differ=$((differ + 1))
			echo "$name" >>"$work/differing"
		fi
	done
	# Files only one side wrote count as differences too.
	if ! diff -rq "$out_old" "$out_new" >"$work/diff.txt" 2>&1 && [ "$differ" -eq 0 ]; then
		differ=$(wc -l <"$work/diff.txt" | tr -d ' ')
		cat "$work/diff.txt" >&2
	fi
else
	# Every request of the list on both sides; a missing file differs.
	i=0
	while IFS=$'\t' read -r kind path _; do
		i=$((i + 1))
		total=$((total + 1))
		name=req-$i
		same=1
		if ! cmp -s "$out_old/$name.status" "$out_new/$name.status"; then
			same=0
		elif ! cmp -s "$out_old/$name.body" "$out_new/$name.body"; then
			same=0
			if [ "$MODE" = oval ] && [ "$kind" != adv ] && same_canonical "$canon" "$out_old/$name.body" "$out_new/$name.body"; then
				same=1
			elif [ "$MODE" = cve ] && same_canonical "$canon_cve" "$out_old/$name.body" "$out_new/$name.body"; then
				same=1
			fi
		fi
		if [ "$same" = 0 ]; then
			differ=$((differ + 1))
			printf '%s\t%s\n' "$name" "$path" >>"$work/differing"
		fi
	done <"$work/requests"
	if [ "$MODE" = cpe ] || [ "$MODE" = cve ]; then
		total=$((total + 1))
		if ! cmp -s "$out_old/outcome" "$out_new/outcome"; then
			differ=$((differ + 1))
			printf 'outcome\tthe ingest exit code and each feed'"'"'s status\n' >>"$work/differing"
		fi
	fi
fi

if [ "$differ" -gt 0 ]; then
	# The directories are removed with the work directory; keep the evidence.
	keep=$(mktemp -d "${TMPDIR:-/tmp}/vulnfeed-compare.XXXXXX")
	cp -R "$out_old" "$keep/old"
	cp -R "$out_new" "$keep/new"
	if [ "$MODE" = msrc ]; then
		echo "compare: first differing requests (status old/new):" >&2
		head -n 10 "$work/differing" | while read -r name; do
			echo "  $name: $(cat "$out_old/$name.status") / $(cat "$out_new/$name.status")" >&2
		done
	else
		cp "$work/requests" "$work/differing" "$keep/"
		cp "$work"/*-ingest.log "$work"/*-sources.json "$keep/" 2>/dev/null || true
		cp "$work"/*-feeds*.txt "$keep/" 2>/dev/null || true
		echo "compare: differing requests (status old / new, one per page):" >&2
		while IFS=$'\t' read -r name path; do
			echo "  $name $path: $(tr '\n' ' ' <"$out_old/$name.status" 2>/dev/null)/ $(tr '\n' ' ' <"$out_new/$name.status" 2>/dev/null)" >&2
		done <"$work/differing"
		echo "compare: check each against its feed before counting it (deploy/tests/README.md)" >&2
	fi
	echo "compare: responses kept in $keep" >&2
fi
if [ "$MODE" = msrc ]; then
	echo "compare: $differ of $total requests differ (old $OLD_REF $OLD_SHA, new working tree, MSRC commit $commit)"
elif [ "$MODE" = cpe ]; then
	echo "compare: $differ of $total requests differ (old $OLD_REF $OLD_SHA, new working tree, CPE feeds compared: $(feed_summary))"
elif [ "$MODE" = cve ]; then
	echo "compare: $differ of $total requests differ (old $OLD_REF $OLD_SHA, new working tree, CVE feeds compared: $(feed_summary))"
else
	echo "compare: $differ of $total requests differ (old $OLD_REF $OLD_SHA, new working tree, OVAL releases $(tr '\t\n' '/ ' <"$work/oval-targets" | sed 's/ $//'))"
fi
[ "$differ" -eq 0 ]
