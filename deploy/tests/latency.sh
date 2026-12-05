#!/usr/bin/env bash
# Request latency on a running vulnfeed (TEST-019, deploy/tests/README.md).
#
#   deploy/tests/latency.sh <base-url> <requests-file>
#
# Replays <requests-file>, one request path per line (such as
# /v1/cves/CVE-2024-3094), against <base-url> (such as
# http://127.0.0.1:18080), one request at a time, and prints the number of
# requests, the number that did not answer 200, and the p50 and p95 of
# curl's time_total in milliseconds. Blank lines and lines starting with #
# are skipped. Percentiles are nearest-rank: the value at position
# ceil(q * count) of the sorted times. A non-200 answer is timed and counted
# like any other, and also reported, since a fast error would flatter the
# figures. Needs curl, awk and sort.
set -euo pipefail

if [ $# -ne 2 ]; then
	sed -n '2,/^set -euo/p' "$0" | sed '$d' | sed 's/^# \{0,1\}//' >&2
	exit 2
fi
base=${1%/}
file=$2
if [ ! -r "$file" ]; then
	echo "latency: cannot read $file" >&2
	exit 2
fi

times=$(mktemp)
trap 'rm -f "$times"' EXIT

while IFS= read -r path || [ -n "$path" ]; do
	case "$path" in
	'' | '#'*) continue ;;
	esac
	# One "<status> <seconds>" line per request; a request that fails to
	# connect reads 000 and still counts.
	curl -s --max-time 60 -o /dev/null -w '%{http_code} %{time_total}\n' "$base$path" >>"$times" ||
		printf '000 0\n' >>"$times"
done <"$file"

if [ ! -s "$times" ]; then
	echo "latency: $file holds no request" >&2
	exit 2
fi

LC_ALL=C sort -k2,2g "$times" | awk '
	{ t[NR] = $2 * 1000; if ($1 != 200) bad++ }
	END {
		n = NR
		i50 = int(0.50 * n); if (i50 < 0.50 * n) i50++
		i95 = int(0.95 * n); if (i95 < 0.95 * n) i95++
		printf "count %d, non-200 %d, p50 %.2f ms, p95 %.2f ms\n", n, bad + 0, t[i50], t[i95]
	}'
