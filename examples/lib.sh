# shellcheck shell=bash
# Helpers shared by the vulnfeed examples. Source it; do not run it.
#
#   VULNFEED_URL         base URL of `vulnfeed serve` (default http://127.0.0.1:8080)
#   VULNFEED_PAGE_LIMIT  page size for paged lists (default: the operation's own)
#
# Exit codes used by every example:
#   0  answered, nothing to act on
#   1  answered with a finding
#   2  could not answer: bad usage, serve not ready, missing tool, API error
#   3  not found or not configured (404)
#
# Works with bash 3.2 (macOS) or later, curl and jq 1.6 or later.

VF_URL=${VULNFEED_URL:-http://127.0.0.1:8080}
VF_URL=${VF_URL%/}

# vf_die CODE MESSAGE...: print MESSAGE on stderr and exit with CODE.
vf_die() {
	local code=$1
	shift
	printf '%s: %s\n' "${0##*/}" "$*" >&2
	exit "$code"
}

# vf_need: exit 2 unless curl and jq are on the PATH.
vf_need() {
	local t
	for t in curl jq; do
		command -v "$t" >/dev/null 2>&1 || vf_die 2 "$t is required but not on the PATH"
	done
}

# vf_enc VALUE: VALUE encoded for a URL path segment or query value.
vf_enc() {
	jq -rn --arg v "$1" '$v | @uri'
}

# _vf_request METHOD PATH [JSON]: one HTTP request. The body goes to stdout on
# 2xx (return 0). A 404 returns 3 with no output. Any other status prints the
# RFC 9457 problem's status, title and detail on stderr and returns 2.
_vf_request() {
	local method=$1 path=$2 out status body
	if [ "$method" = POST ]; then
		out=$(curl -sS -X POST -H 'Content-Type: application/json' \
			--data-binary "$3" -w '\n%{http_code}' "$VF_URL$path")
	else
		out=$(curl -sS -w '\n%{http_code}' "$VF_URL$path")
	fi || {
		printf '%s: cannot reach %s\n' "${0##*/}" "$VF_URL" >&2
		return 2
	}
	status=$(printf '%s\n' "$out" | tail -n 1)
	body=$(printf '%s\n' "$out" | sed '$d')
	case $status in
	2??)
		printf '%s\n' "$body"
		return 0
		;;
	404) return 3 ;;
	esac
	printf '%s\n' "$body" | jq -r --arg s "$status" --arg p "$path" '
		"\($s) \(.title // "error") (\($p))" +
		(if (.detail // "") != "" then ": \(.detail)" else "" end) +
		([.errors[]? | .message] | if length > 0 then " [" + join("; ") + "]" else "" end)
	' >&2 2>/dev/null || printf '%s: HTTP %s from %s\n' "${0##*/}" "$status" "$path" >&2
	return 2
}

# vf_get PATH: GET VF_URL/PATH (see _vf_request for the results).
vf_get() { _vf_request GET "$1"; }

# vf_post PATH JSON: POST JSON to VF_URL/PATH (see _vf_request).
vf_post() { _vf_request POST "$1" "$2"; }

# vf_pages PATH: every item of a paged list, one compact JSON value per line.
# It follows nextCursor until a page has none. Returns like vf_get.
vf_pages() {
	local path=$1 sep='?' cursor='' page rc
	case $path in *\?*) sep='&' ;; esac
	if [ -n "${VULNFEED_PAGE_LIMIT-}" ]; then
		path="$path${sep}limit=$(vf_enc "$VULNFEED_PAGE_LIMIT")"
		sep='&'
	fi
	while :; do
		if [ -n "$cursor" ]; then
			page=$(vf_get "$path${sep}cursor=$(vf_enc "$cursor")")
		else
			page=$(vf_get "$path")
		fi
		rc=$?
		[ "$rc" -eq 0 ] || return "$rc"
		printf '%s\n' "$page" | jq -c '.items[]?'
		cursor=$(printf '%s\n' "$page" | jq -r '.nextCursor // empty')
		[ -n "$cursor" ] || return 0
	done
}

# jq definitions shared by cve-card.sh and cpe-exposure.sh. Prepend them to a
# filter: jq "$VF_JQ_DEFS best_score".
#
# best_score, on a CveDetail (getCve, getCvesBatch), gives the first score in
# this order, as {feed, version, score, severity}, or null when no feed has one:
# NVD CVSS 4.0 then 3.x, VulnCheck 4.0 then 3.x, MITRE 4.0, 3.1, 3.0,
# Palo Alto 4.0 then 3.x, Fortinet 3.x, JVN 3.x, EUVD's base score, and last
# Cisco's Security Impact Rating as a severity without a score.
# shellcheck disable=SC2016 # jq program, not shell
VF_JQ_DEFS='
def _vf_version: ((.vectorString // "") | capture("^CVSS:(?<v>[0-9.]+)/").v) // "";
def _vf_score(feed): select(type == "object" and .baseScore != null)
	| {feed: feed, version: _vf_version, score: .baseScore, severity: (.baseSeverity // "")};
def _vf_mitre: (.mitre // [])[] | (.containers // [])[] | (.metrics // [])[];
def best_score: [first(
	((.nvd // [])[] | (.cvss40 // [])[] | _vf_score("nvd")),
	((.nvd // [])[] | (.cvss3 // [])[] | _vf_score("nvd")),
	((.vulncheck // [])[] | (.cvss40 // [])[] | _vf_score("vulncheck")),
	((.vulncheck // [])[] | (.cvss3 // [])[] | _vf_score("vulncheck")),
	(_vf_mitre | .cvssV40 | _vf_score("mitre")),
	(_vf_mitre | .cvssV31 | _vf_score("mitre")),
	(_vf_mitre | .cvssV30 | _vf_score("mitre")),
	((.paloalto // [])[] | (.cvss40 // [])[] | _vf_score("paloalto")),
	((.paloalto // [])[] | (.cvss3 // [])[] | _vf_score("paloalto")),
	((.fortinet // [])[] | .cvss3 | _vf_score("fortinet")),
	((.jvn // [])[] | .cvss3 | _vf_score("jvn")),
	((.euvd // [])[] | select(.baseScore != null)
		| {feed: "euvd", version: (.baseScoreVersion // ""), score: .baseScore, severity: ""}),
	((.cisco // [])[] | select((.sir // "") != "")
		| {feed: "cisco", version: "", score: null, severity: .sir})
)] | .[0];
'
