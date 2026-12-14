#!/usr/bin/env bash
# Wait for the ci-ok check of a commit, the one required check of master:
#
#   scripts/wait-ci-ok.sh <40-hex sha>
#
# A release publishes what master's full suite passed on, and no suite runs
# again for it: the tagged commit's ci (ci.yml on the push to master) is the
# gate. Polls the latest ci-ok check run of GitHub Actions (app 15368, so a
# check run of that name from another app doesn't count) every
# WAIT_CI_INTERVAL seconds (30) for at most WAIT_CI_TIMEOUT seconds (2700).
#   completed success      exit 0
#   completed, any other   exit 1
#   absent, queued, in progress, or the query failed: ask again
#   still not done at the timeout: exit 1
# Env: GITHUB_REPOSITORY (owner/repo) and GH_TOKEN (checks: read) for gh;
# WAIT_CI_QUERY=<cmd> replaces the query (`<cmd> <sha>` prints
# "<status> <conclusion>"; tests). Exit 2 usage. bash 3.2 compatible.
set -euo pipefail

usage() {
	echo "usage: wait-ci-ok.sh <40-hex commit sha>" >&2
	exit 2
}
[ $# -eq 1 ] || usage
sha=$1
[[ $sha =~ ^[0-9a-f]{40}$ ]] || usage
timeout=${WAIT_CI_TIMEOUT:-2700}
interval=${WAIT_CI_INTERVAL:-30}
[[ $timeout =~ ^[0-9]+$ && $interval =~ ^[0-9]+$ ]] || {
	echo "wait-ci-ok: WAIT_CI_TIMEOUT and WAIT_CI_INTERVAL are whole seconds" >&2
	exit 2
}
if [ -z "${WAIT_CI_QUERY:-}" ] && [ -z "${GITHUB_REPOSITORY:-}" ]; then
	echo "wait-ci-ok: GITHUB_REPOSITORY (owner/repo) is not set" >&2
	exit 2
fi

query() {
	if [ -n "${WAIT_CI_QUERY:-}" ]; then
		$WAIT_CI_QUERY "$1"
		return
	fi
	gh api "repos/$GITHUB_REPOSITORY/commits/$1/check-runs?check_name=ci-ok&filter=latest&app_id=15368" \
		--jq '.check_runs[0] | select(.) | "\(.status) \(.conclusion)"'
}

start=$SECONDS
while :; do
	if ! state=$(query "$sha"); then state="(query failed)"; fi
	case "$state" in
	"completed success")
		echo "wait-ci-ok: ci-ok passed on $sha"
		exit 0
		;;
	completed\ *)
		echo "wait-ci-ok: ci-ok on $sha concluded ${state#completed }; nothing is published for a commit master's ci did not pass: re-run ci's failed jobs for this commit, then, once ci-ok passes, re-run or dispatch this workflow" >&2
		exit 1
		;;
	esac
	if [ $((SECONDS - start)) -ge "$timeout" ]; then
		echo "wait-ci-ok: no finished ci-ok on $sha after ${timeout}s (last: ${state:-absent}): re-run ci for this commit, then dispatch this workflow again" >&2
		exit 1
	fi
	echo "wait-ci-ok: ci-ok on $sha: ${state:-absent}; asking again in ${interval}s" >&2
	sleep "$interval"
done
