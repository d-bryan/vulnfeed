#!/usr/bin/env bash
# cpe-exposure.sh: which CVEs match an inventory of CPEs?
#
# For each CPE 2.2 URI (one per line; blank lines and # comments ignored) it
# pages the matching CVE IDs (GET /v1/cves/ids?cpe=...), fetches their details
# in batches of at most 50 (POST /v1/cves/batch), and prints one
# tab-separated line per match: cpe, cveId, severity, score, feed. Per-CPE
# counts go to stderr, so stdout stays a clean TSV. --search finds candidate
# CPEs by product title (GET /v1/cpes/search). Exit codes: see lib.sh.

set -u
here=${0%/*}
[ "$here" != "$0" ] || here=.
# shellcheck source=lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: cpe-exposure.sh [FILE]        inventory from FILE, or stdin when omitted
       cpe-exposure.sh --search TITLE [--limit N]

An inventory line is a CPE 2.2 URI, such as cpe:/o:paloaltonetworks:pan-os
or cpe:/a:openssl:openssl:3.0.13. A URI without a version matches every
version.

Exits 1 when any CPE matches a CVE, 0 when none does, 2 on an error.
--search exits 0 and prints score, uri and title per match.
EOF
	exit 2
}

search=''
limit=10
file=''
while [ $# -gt 0 ]; do
	case $1 in
	--search)
		[ $# -ge 2 ] || usage
		search=$2
		shift
		;;
	--limit)
		[ $# -ge 2 ] || usage
		limit=$2
		shift
		;;
	-) file=/dev/stdin ;;
	-*) usage ;;
	*)
		[ -z "$file" ] || usage
		file=$1
		;;
	esac
	shift
done
vf_need

if [ -n "$search" ]; then
	result=$(vf_get "/v1/cpes/search?title=$(vf_enc "$search")&limit=$(vf_enc "$limit")") || exit 2
	printf '%s\n' "$result" | jq -r '.matches[] | [(.score * 1000 | round / 1000), .uri, .title] | @tsv'
	exit 0
fi

[ -n "$file" ] || file=/dev/stdin
[ "$file" = /dev/stdin ] || [ -r "$file" ] || vf_die 2 "cannot read $file"

# details CPE ID...: one TSV line per CVE, from one getCvesBatch call.
details() {
	local cpe=$1 body result
	shift
	body=$(printf '%s\n' "$@" | jq -Rnc '{cveIds: [inputs]}')
	result=$(vf_post /v1/cves/batch "$body") || return 2
	printf '%s\n' "$result" | jq -r --arg cpe "$cpe" "$VF_JQ_DEFS"'
		.cves[] | best_score as $b
		| [$cpe, .cveId, (if ($b.severity // "") == "" then "-" else $b.severity end),
		   ($b.score // "-" | tostring), ($b.feed // "-")] | @tsv'
}

printf 'cpe\tcveId\tseverity\tscore\tfeed\n'
matched=0
while IFS= read -r line || [ -n "$line" ]; do
	cpe=$(printf '%s' "$line" | sed 's/#.*//; s/^[[:space:]]*//; s/[[:space:]]*$//')
	[ -n "$cpe" ] || continue
	ids=$(vf_pages "/v1/cves/ids?cpe=$(vf_enc "$cpe")" | jq -r .) || exit 2
	n=0
	set --
	for id in $ids; do
		set -- "$@" "$id"
		n=$((n + 1))
		if [ $# -eq 50 ]; then
			details "$cpe" "$@" || exit 2
			set --
		fi
	done
	[ $# -eq 0 ] || details "$cpe" "$@" || exit 2
	printf '%s: %s: %d matching CVEs\n' "${0##*/}" "$cpe" "$n" >&2
	matched=$((matched + n))
done <"$file"

[ "$matched" -eq 0 ] || exit 1
exit 0
