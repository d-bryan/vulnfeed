#!/usr/bin/env bash
# make links: fails on markdown links that climb out of the repo with ../
# (inline links, images and reference definitions, outside fenced and inline
# code).
# On a developer's disk ../vulnfeed is a sibling checkout, but GitHub resolves
# it against /blob/master/, so the link 404s there. Link other repos by
# absolute URL; plain ../ paths in commands and prose are fine.
# Usage: scripts/md-links.sh FILE...
set -euo pipefail

[[ $# -gt 0 ]] || {
	echo "usage: $0 FILE..." >&2
	exit 2
}

status=0
for f in "$@"; do
	[[ -f $f ]] || {
		echo "$f: no such file" >&2
		status=2
		continue
	}
	awk '
		/^ ? ? ?(```|~~~)/ { fence = !fence; next }
		fence { next }
		{ line = $0; gsub(/`[^`]*`/, "", line) }
		line ~ /\]\((\.\/)*\.\.\// || line ~ /^ ? ? ?\[[^]]+\]:[ \t]*<?(\.\/)*\.\.\// {
			printf "%s:%d: link leaves the repo with ../ (use an absolute URL): %s\n", FILENAME, FNR, $0
			bad = 1
		}
		END { exit bad }
	' "$f" || { [[ $status -ne 0 ]] || status=1; }
done
exit "$status"
