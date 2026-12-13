#!/usr/bin/env bash
# check-sources.sh: is vulnfeed's data fit to use right now?
#
# Prints one row per configured source, feed and release from GET /v1/sources
# and fails when an enabled item is unavailable (its last load failed). With
# --strict it also fails on stale and never-loaded items. Run it before a scan
# or from cron. Exit codes: see lib.sh.

set -u
here=${0%/*}
[ "$here" != "$0" ] || here=.
# shellcheck source=lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: check-sources.sh [--strict] [--source NAME]

  --strict       also fail on stale and never-loaded items
  --source NAME  only this source: cve, cpe, oval or msrc

Exits 0 when every enabled item is usable, 1 when one is not, 2 when serve is
not ready or cannot be reached, 3 when --source matches no item.
EOF
	exit 2
}

strict=false
source=''
while [ $# -gt 0 ]; do
	case $1 in
	--strict) strict=true ;;
	--source)
		[ $# -ge 2 ] || usage
		source=$2
		shift
		;;
	*) usage ;;
	esac
	shift
done

vf_need
vf_get /readyz >/dev/null || vf_die 2 "serve at $VF_URL is not ready"
sources=$(vf_get /v1/sources) || exit 2

# One tab-separated row per item, "-" for an empty field, then the item's
# verdict: "fail" when it makes the run fail.
rows=$(printf '%s\n' "$sources" | jq -r --arg src "$source" --argjson strict "$strict" '
	.items[]
	| select($src == "" or .source == $src)
	| (.enabled and (.status == "unavailable"
		or ($strict and (.status == "stale" or .status == "never-loaded")))) as $fail
	| [.source, (.feed // "-"), (.release // "-"), .status,
	   (.lastSuccessAt // "-" | sub("\\.[0-9]+"; "")), (.upstreamVersion // "-" | .[0:12]),
	   (if $fail then "fail" else "ok" end), (.lastError // "")]
	| join("\t")')
[ -n "$rows" ] || vf_die 3 "no item of source '$source'"

printf '%-6s %-24s %-8s %-13s %-22s %s\n' SOURCE FEED RELEASE STATUS 'LAST SUCCESS' UPSTREAM
failed=0
total=0
while IFS=$'\t' read -r src feed release status success upstream verdict lasterror; do
	total=$((total + 1))
	printf '%-6s %-24s %-8s %-13s %-22s %s\n' "$src" "$feed" "$release" "$status" "$success" "$upstream"
	[ -z "$lasterror" ] || printf '       last error: %s\n' "$lasterror"
	[ "$verdict" = ok ] || failed=$((failed + 1))
done <<EOF
$rows
EOF

if [ "$failed" -gt 0 ]; then
	printf '%s: not usable: %d of %d\n' "${0##*/}" "$failed" "$total" >&2
	exit 1
fi
printf '%s: usable: all %d\n' "${0##*/}" "$total" >&2
exit 0
