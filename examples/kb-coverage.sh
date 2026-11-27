#!/usr/bin/env bash
# kb-coverage.sh: do these Windows KBs include the fix for a CVE?
#
# Reads Microsoft's record of the CVE (GET /v1/msrc/vulnerabilities/{cveId}).
# A product counts as covered when one of the given KBs is one of its fixing
# KBs, or supersedes one of them, directly or through others
# (GET /v1/msrc/kbs/{kbId}/supersedence). It is a lookup on the numbers you
# give; collecting them from a machine (for example `Get-HotFix` in
# PowerShell) and scanning hosts are left to you and to vuls.
# Exit codes: see lib.sh.

set -u
here=${0%/*}
[ "$here" != "$0" ] || here=.
# shellcheck source=lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: kb-coverage.sh CVE-ID KB [KB...] [--product TEXT]

  KB              a KB number, with or without the KB prefix: 5040442, KB5040442
  --product TEXT  only products whose name contains TEXT (case-insensitive)

Exits 0 when every selected product is covered, 1 when one is not, 3 when
Microsoft has no record of the CVE or no product matches, 2 on an error.
EOF
	exit 2
}

cve=''
kbs=''
product=''
while [ $# -gt 0 ]; do
	case $1 in
	--product)
		[ $# -ge 2 ] || usage
		product=$2
		shift
		;;
	-*) usage ;;
	*)
		if [ -z "$cve" ]; then
			cve=$1
		else
			kb=${1#[Kk][Bb]}
			case $kb in
			*[!0-9]* | '') usage ;;
			esac
			kbs="$kbs $kb"
		fi
		;;
	esac
	shift
done
[ -n "$cve" ] && [ -n "$kbs" ] || usage
vf_need

record=$(vf_get "/v1/msrc/vulnerabilities/$(vf_enc "$cve")")
case $? in
0) ;;
3) vf_die 3 "Microsoft has no record of $cve" ;;
*) exit 2 ;;
esac

# The selected products, each with its numbered fixing KBs; other articles,
# such as "Release Notes", cannot be matched against KB numbers.
products=$(printf '%s\n' "$record" | jq -c --arg t "$product" '
	[(.products // [])[]
	 | select($t == "" or (.name | ascii_downcase | contains($t | ascii_downcase)))
	 | {name, fixes: ([(.kbs // [])[] | .article | select(test("^[0-9]{5,8}$"))] | unique),
	    other: ([(.kbs // [])[] | .article | select(test("^[0-9]{5,8}$") | not)] | unique)}]') || exit 2
[ "$(printf '%s\n' "$products" | jq length)" -gt 0 ] || vf_die 3 "no product of $cve matches '$product'"

# Successors of every fixing KB, one getKbSupersedence call each, as
# {"<kb>": [successors]}. A 404 means nothing supersedes that KB.
successors='{}'
for fix in $(printf '%s\n' "$products" | jq -r '[.[].fixes[]] | unique[]'); do
	answer=$(vf_get "/v1/msrc/kbs/$fix/supersedence")
	case $? in
	0) next=$(printf '%s\n' "$answer" | jq -c '.supersededBy.kbIds // []') ;;
	3) next='[]' ;;
	*) exit 2 ;;
	esac
	successors=$(printf '%s\n' "$successors" | jq -c --arg k "$fix" --argjson n "$next" '. + {($k): $n}')
done

given=$(printf '%s\n' $kbs | jq -Rnc '[inputs]')
report=$(printf '%s\n' "$products" | jq -r --argjson succ "$successors" --argjson given "$given" '
	.[]
	| . as $p
	| [ .fixes[] as $f | $given[] as $g
	    | select($g == $f or ($succ[$f] // [] | index($g) != null))
	    | if $g == $f then "KB\($g) (the fix)" else "KB\($g) (supersedes fix KB\($f))" end ] as $by
	| if ($by | length) > 0 then
		"COVERED      \($p.name)  by \($by[0])"
	  else
		"NOT COVERED  \($p.name)  " +
		(if ($p.fixes | length) > 0 then "install KB\($p.fixes | join(" or KB")) or a later update"
		 else "no numbered KB (\($p.other | join(", ")))" end)
	  end') || exit 2

printf '%s\n' "$report"
if printf '%s\n' "$report" | grep -q '^NOT COVERED'; then
	printf '%s: not covered: %d of %d products\n' "${0##*/}" \
		"$(printf '%s\n' "$report" | grep -c '^NOT COVERED')" "$(printf '%s\n' "$report" | wc -l | tr -d ' ')" >&2
	exit 1
fi
printf '%s: covered: all %d products\n' "${0##*/}" "$(printf '%s\n' "$report" | wc -l | tr -d ' ')" >&2
exit 0
