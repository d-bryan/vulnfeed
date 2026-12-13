#!/usr/bin/env bash
# make links: checks every Markdown link that climbs with ../ (inline links,
# images and reference definitions, outside fenced and inline code).
# In the monorepo a ../ link is fine when it resolves inside the repository
# root and its target exists: GitHub resolves it against the file's own
# directory, so ../server/README.md from web/README.md works there. A link
# that climbs out of the root, or points at nothing, fails. Links to other
# repositories use an absolute URL; plain ../ paths in commands and prose are
# fine.
# The root is `git rev-parse --show-toplevel`; MD_LINKS_ROOT overrides it (the
# tests use it to build a throwaway tree).
# Usage: scripts/md-links.sh FILE...
set -euo pipefail

[[ $# -gt 0 ]] || {
	echo "usage: $0 FILE..." >&2
	exit 2
}

# resolve_in_root ROOT DIR TARGET: print TARGET (relative to DIR) as a path
# under ROOT, normalised without touching the disk. Returns 1 when it climbs
# above ROOT.
resolve_in_root() {
	local root=$1 dir=$2 target=$3 rel part
	local -a stack=()
	rel=${dir#"$root"}
	rel=${rel#/}
	local IFS=/
	for part in $rel $target; do
		case $part in
		'' | .) ;;
		..)
			((${#stack[@]} > 0)) || return 1
			unset "stack[$((${#stack[@]} - 1))]"
			;;
		*) stack+=("$part") ;;
		esac
	done
	echo "$root${stack[*]:+/${stack[*]}}"
}

if [[ -n ${MD_LINKS_ROOT:-} ]]; then
	root=$(cd "$MD_LINKS_ROOT" && pwd -P)
else
	root=$(git rev-parse --show-toplevel 2>/dev/null) || {
		echo "not in a git repository; set MD_LINKS_ROOT" >&2
		exit 2
	}
	root=$(cd "$root" && pwd -P)
fi

status=0
for f in "$@"; do
	[[ -f $f ]] || {
		echo "$f: no such file" >&2
		status=2
		continue
	}
	dir=$(cd "$(dirname "$f")" && pwd -P)
	# One tab-separated record per ../ link: line number, target, the line.
	links=$(awk '
		/^ ? ? ?(```|~~~)/ { fence = !fence; next }
		fence { next }
		{
			line = $0
			gsub(/`[^`]*`/, "", line)
			rest = line
			while (match(rest, /\]\(<?(\.\/)*\.\.\/[^) \t>"]*/)) {
				t = substr(rest, RSTART + 2, RLENGTH - 2)
				sub(/^</, "", t)
				printf "%d\t%s\t%s\n", FNR, t, $0
				rest = substr(rest, RSTART + RLENGTH)
			}
			if (match(line, /^ ? ? ?\[[^]]+\]:[ \t]*<?(\.\/)*\.\.\/[^ \t>]*/)) {
				t = substr(line, RSTART, RLENGTH)
				sub(/^ ? ? ?\[[^]]+\]:[ \t]*<?/, "", t)
				printf "%d\t%s\t%s\n", FNR, t, $0
			}
		}
	' "$f")
	[[ -n $links ]] || continue
	while IFS=$'\t' read -r lineno target text; do
		path=${target%%#*}
		path=${path%%\?*}
		if ! resolved=$(resolve_in_root "$root" "$dir" "$path"); then
			printf '%s:%d: link leaves the repository root: %s\n' "$f" "$lineno" "$text"
			[[ $status -ne 0 ]] || status=1
		elif [[ ! -e $resolved ]]; then
			printf '%s:%d: link target does not exist (%s): %s\n' "$f" "$lineno" "${resolved#"$root"/}" "$text"
			[[ $status -ne 0 ]] || status=1
		fi
	done <<<"$links"
done
exit "$status"
