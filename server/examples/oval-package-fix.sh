#!/usr/bin/env bash
# oval-package-fix.sh: which advisories name a package on a distro release,
# and which version fixes each?
#
# Pages the release's OVAL definitions that affect the package
# (GET /v1/oval/{family}/{release}/packages/{name}) and prints one line per
# affected package entry: definition, fixed version (or "no fix"), and the
# CVEs its advisory names. Comparing these versions with an installed one is
# left to the distribution's own tools (apk version -t, dpkg
# --compare-versions, rpmdev-vercmp), as the API leaves it to the client;
# scanning a host is vuls's job. Exit codes: see lib.sh.

set -u
here=${0%/*}
[ "$here" != "$0" ] || here=.
# shellcheck source=lib.sh
. "$here/lib.sh"

usage() {
	cat >&2 <<'EOF'
usage: oval-package-fix.sh FAMILY RELEASE PACKAGE [--arch ARCH]

  FAMILY   debian, ubuntu, alpine, redhat, oracle, amazon, fedora,
           suse-enterprise-server or opensuse-leap
  RELEASE  a configured release, such as 12, 24.04 or 3.24
  --arch   only this architecture (amazon, oracle and fedora)

Exits 0 when answered, 3 when the release is not configured, 2 on an error.
EOF
	exit 2
}

arch=''
set_args=''
while [ $# -gt 0 ]; do
	case $1 in
	--arch)
		[ $# -ge 2 ] || usage
		arch=$2
		shift
		;;
	-*) usage ;;
	*) set_args="$set_args$1"$'\n' ;;
	esac
	shift
done
family=$(printf '%s' "$set_args" | sed -n 1p)
release=$(printf '%s' "$set_args" | sed -n 2p)
package=$(printf '%s' "$set_args" | sed -n 3p)
[ -n "$package" ] && [ -z "$(printf '%s' "$set_args" | sed -n 4p)" ] || usage
vf_need

path="/v1/oval/$(vf_enc "$family")/$(vf_enc "$release")/packages/$(vf_enc "$package")"
[ -z "$arch" ] || path="$path?arch=$(vf_enc "$arch")"
items=$(vf_pages "$path")
case $? in
0) ;;
3) vf_die 3 "$family $release is not a configured release" ;;
*) exit 2 ;;
esac

lines=$(printf '%s\n' "$items" | jq -r --arg p "$package" --arg a "$arch" '
	select(. != null)
	| .definitionId as $d
	| ([(.advisory.cves // [])[] | .cveId] | unique | join(" ")) as $cves
	| (.affectedPackages // [])[]
	| select(.name == $p and ($a == "" or (.arch // "") == "" or .arch == $a))
	| [$d,
	   (if .notFixedYet then "no fix" else (.version // "?") end)
	   + (if (.arch // "") != "" then " (\(.arch))" else "" end),
	   (if $cves == "" then "-" else $cves end)]
	| @tsv') || exit 2

if [ -z "$lines" ]; then
	printf '%s: no definition of %s %s affects %s\n' "${0##*/}" "$family" "$release" "$package" >&2
	exit 0
fi
printf '%-40s %-24s %s\n' DEFINITION 'FIXED IN' CVES
printf '%s\n' "$lines" | while IFS=$'\t' read -r def fixed cves; do
	printf '%-40s %-24s %s\n' "$def" "$fixed" "$cves"
done
printf '%s: %d entries for %s on %s %s\n' "${0##*/}" "$(printf '%s\n' "$lines" | wc -l | tr -d ' ')" \
	"$package" "$family" "$release" >&2
exit 0
