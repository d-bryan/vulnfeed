#!/usr/bin/env bash
# Tests for scripts/contract-breaking.sh in a scratch repository, with oasdiff
# replaced by a stub that reports "breaking" (exit 1), "none" (0) or an error.
# bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

repo=$tmp/repo
mkdir -p "$repo/scripts" "$repo/server/api"
cp "$here/contract-breaking.sh" "$repo/scripts/"
printf '#!/bin/sh\nexit 1\n' >"$tmp/breaking"
printf '#!/bin/sh\nexit 0\n' >"$tmp/none"
printf '#!/bin/sh\nexit 3\n' >"$tmp/error"
chmod +x "$tmp/breaking" "$tmp/none" "$tmp/error"
(
	cd "$repo" &&
		git init -q -b master &&
		git config user.email t@example.invalid && git config user.name t &&
		echo 'openapi: 3.0.3' >server/api/openapi-3.0.yaml &&
		git add . && git commit -q -m 'chore: base' &&
		git tag base &&
		echo '# changed' >>server/api/openapi-3.0.yaml && git commit -qam 'fix(server): plain change' &&
		git tag plain &&
		echo '# break' >>server/api/openapi-3.0.yaml && git commit -qam 'feat(server)!: drop an operation' &&
		git tag bang
) || {
	echo "FAIL fixture"
	exit 1
}

# run <name> <want rc> <head tag> <stub> <event> <labels> [base]
run() {
	local name=$1 want=$2 head=$3 stub=$4 event=$5 labels=$6 base=${7-base} rc out
	out=$(cd "$repo" && git checkout -q "$head" &&
		env BASE="$base" EVENT="$event" PR_LABELS="$labels" OASDIFF_BREAKING="$tmp/$stub" \
			bash scripts/contract-breaking.sh 2>&1)
	rc=$?
	if [ "$rc" -eq "$want" ]; then
		echo "ok   $name → $rc"
	else
		echo "FAIL $name: exit $rc, want $want"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
	fi
}

run no-break 0 plain none pull_request ""
run break-no-bang-no-label 1 plain breaking pull_request ""
run break-label-no-bang 1 plain breaking pull_request "breaking-api"
run break-bang-no-label 1 bang breaking pull_request "docs"
run break-bang-label 0 bang breaking pull_request "docs,breaking-api"
run break-bang-label-only 0 bang breaking pull_request "breaking-api"
run label-lookalike 1 bang breaking pull_request "not-breaking-api"
run push-bang 0 bang breaking push ""
run push-no-bang 1 plain breaking push ""
run oasdiff-error 3 plain error pull_request ""
run no-base-spec 0 plain breaking pull_request "" 4b825dc642cb6eb9a060e54bf8d69288fbee4904
run usage 2 plain none pull_request "" ""

exit $fail
