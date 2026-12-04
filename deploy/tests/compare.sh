#!/usr/bin/env bash
# Real-data comparison of two vulnfeed builds (deploy/tests/README.md).
#
#   deploy/tests/compare.sh <old-git-ref> msrc
#
# Confirms that the build in the working tree answers the MSRC operations
# byte for byte as the build at <old-git-ref> does, on real data. Only `msrc`
# is supported today; the second argument names the source so that `oval`
# can follow. Environment: COMPARE_SAMPLE (default 2000) sets how many CVE IDs
# and how many KB IDs are requested; VULNFEED_TEST_PORT (default 18080).
#
# What it does, in order, on the vulnfeed-test compose project:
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
#     PostgreSQL and serve, runs `ingest msrc`, requests getMsrcVulnerability
#     for the sampled CVE IDs and getKbSupersedence for the sampled KB IDs,
#     writes each response's status and body to a file, and runs `down -v`.
#     Each build runs from its own deploy/compose.yaml, so the old one keeps
#     the old PostgreSQL path and the new one the storage.dir path.
#  5. Compares the two directories and prints how many requests differ.
#
# Exit 0 only when no request differs. Exit 1 for a difference or any failure,
# 2 for a bad argument.
#
# It reaches the real network: GitHub's API and raw.githubusercontent.com, and
# the ingests fetch the real MSRC files. It names only the project
# vulnfeed-test, its volumes and its own two image pairs; never vulnfeed,
# vulnfeed-local or vulnfeed-e2e. Like full-ingest.sh, it refuses to start if
# the project, either of its volumes (vulnfeed-test_pgdata,
# vulnfeed-test_vfdata) or its port exists. deploy/compose.yaml pins its
# container names (container_name), so it also refuses while any container
# of those names exists, such as the vulnfeed-local stack's vulnfeed-db: it
# never starts beside another stack, and never takes one down. It checks the
# old ref's compose file the same way, and both again before each side
# starts. It uses `podman compose` when available, else `docker compose`
# (override with COMPOSE="docker compose"). Needs git, curl, jq, awk, sort,
# gzip, tar and openssl.
set -euo pipefail
cd "$(dirname "$0")/../.."

PROJECT=vulnfeed-test
PORT=${VULNFEED_TEST_PORT:-18080}
SAMPLE=${COMPARE_SAMPLE:-2000}
SEED=5
REPO=vulsio/windows-vuln-feed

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
if [ "$MODE" != msrc ]; then
	echo "compare: unsupported source '$MODE' (only msrc)" >&2
	exit 2
fi
for v in PORT SAMPLE; do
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
# The old compose bind-mounts deploy/initdb and deploy/sql into PostgreSQL,
# whose entrypoint reads them as the postgres user, so the tree must not
# inherit this script's umask 077.
(umask 022 && git archive --format=tar "$OLD_SHA" | tar -x -C "$old_tree")
chmod -R u=rwX,go=rX "$old_tree"
check_names "$old_tree/deploy/compose.yaml" || exit 1

echo "compare: resolving $REPO main"
commit=$(curl -sf --max-time 60 -H 'Accept: application/vnd.github.sha' \
	"https://api.github.com/repos/$REPO/commits/main") ||
	{ echo "compare: could not resolve $REPO main on api.github.com" >&2; exit 1; }
if ! [[ $commit =~ ^[0-9a-f]{40}$ ]]; then
	echo "compare: main resolved to '$commit', not a commit SHA" >&2
	exit 1
fi
echo "compare: pinned MSRC commit $commit"

# The settings file both builds read. A SHA pins the data (deploy/config.yaml).
umask 022
cat >"$work/config.yaml" <<EOF
sources:
  msrc:
    ref: $commit
EOF
umask 077
{
	echo "POSTGRES_PASSWORD=test-only-$(openssl rand -hex 16)"
	echo "VULNFEED_INGEST_PASSWORD=test-only-$(openssl rand -hex 16)"
	echo "VULNFEED_SERVE_PASSWORD=test-only-$(openssl rand -hex 16)"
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

# Both files at the pinned commit, and their IDs.
raw="https://raw.githubusercontent.com/$REPO/$commit"
echo "compare: downloading the two files at the pinned commit"
curl -sf --max-time 600 -o "$data/vulnerability.json.gz" "$raw/dist/vulnerability/vulnerability.json.gz" ||
	{ echo "compare: could not download the vulnerability file at $commit" >&2; exit 1; }
curl -sf --max-time 600 -o "$data/supercedence.json.gz" "$raw/dist/supercedence/supercedence.json.gz" ||
	{ echo "compare: could not download the supersedence file at $commit" >&2; exit 1; }

# ids <file.gz> <field>: the field of every element of the top-level array,
# in file order. --stream keeps memory to one value, because the vulnerability
# file is 244 MB as JSON; a path of length 2 is [index, field], so a field of
# the same name deeper in a record is not matched.
ids() {
	gzip -dc "$1" | jq -r --stream -n --arg f "$2" \
		'inputs | select(length == 2 and (.[0] | length) == 2 and .[0][1] == $f) | .[1]'
}

# sample <count>: reads IDs on stdin, writes count of them, in an order set by
# the seeded generator (see the header). awk, not head, takes the first count,
# because head's early exit would fail the pipeline under pipefail. Ties,
# which a generator period far beyond the input size makes rare, break on the
# ID.
sample() {
	awk -v seed="$SEED" 'BEGIN { x = seed; for (i = 0; i < 10; i++) x = (x * 16807) % 2147483647 } { x = (x * 16807) % 2147483647; printf "%d\t%s\n", x, $0 }' |
		LC_ALL=C sort -t "$(printf '\t')" -k1,1n -k2,2 |
		awk -v n="$1" 'NR <= n' | cut -f2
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
rm -rf "$data"

# request <dir> <name> <path>: the response's status and body, in files named
# for the request's position in the sample, so an ID never names a file.
request() {
	local code
	code=$(curl -s --max-time 60 -o "$1/$2.body" -w '%{http_code}' "http://127.0.0.1:$PORT$3" || true)
	printf '%s\n' "${code:-000}" >"$1/$2.status"
}

# run_side <old|new> <out dir>
run_side() {
	local side=$1 dir=$2 tag=cmp-$1 i id enc code tree=$repo_root
	[ "$side" = old ] && tree=$old_tree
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
	side_compose "$side" up --wait --quiet-pull postgres vulnfeed >"$work/$side-up.log" 2>&1 ||
		{ tail -20 "$work/$side-up.log" >&2; return 1; }
	echo "compare: [$side] ingest msrc"
	if ! side_compose "$side" run --rm ingest msrc >"$work/$side-ingest.log" 2>&1; then
		echo "compare: [$side] ingest msrc failed; last lines:" >&2
		tail -20 "$work/$side-ingest.log" >&2
		return 1
	fi
	echo "compare: [$side] requesting"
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
	# A run that answered nothing at all (serve down) is a failure of the
	# run, not a difference.
	code=$(cat "$dir/cve-1.status" 2>/dev/null || echo 000)
	if [ "$code" = 000 ]; then
		echo "compare: [$side] serve did not answer on 127.0.0.1:$PORT" >&2
		return 1
	fi
	side_compose "$side" --profile ingest down -v >/dev/null 2>&1 || true
	active=
}

run_side old "$out_old"
run_side new "$out_new"

# Per request: it differs when its status or its body does.
differ=0
total=0
: >"$work/differing"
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

if [ "$differ" -gt 0 ]; then
	echo "compare: first differing requests (status old/new):" >&2
	head -n 10 "$work/differing" | while read -r name; do
		echo "  $name: $(cat "$out_old/$name.status") / $(cat "$out_new/$name.status")" >&2
	done
	# The directories are removed with the work directory; keep the evidence.
	keep=$(mktemp -d "${TMPDIR:-/tmp}/vulnfeed-compare.XXXXXX")
	cp -R "$out_old" "$keep/old"
	cp -R "$out_new" "$keep/new"
	echo "compare: responses kept in $keep" >&2
fi
echo "compare: $differ of $total requests differ (old $OLD_REF $OLD_SHA, new working tree, MSRC commit $commit)"
[ "$differ" -eq 0 ]
