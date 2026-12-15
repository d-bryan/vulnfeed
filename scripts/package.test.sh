#!/usr/bin/env bash
# Tests for the refusals of scripts/package.sh: they come before anything is
# built or published. The accepted runs are not tested here (they build
# everything, and --release publishes), so no case below may get past its
# refusal. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/package.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
printf 'nginx sha256:%064d\n' 0 >"$tmp/digests.txt"

# refused <description> <message fragment> <GITHUB_ACTIONS value, or unset> <args...>
refused() {
	local desc=$1 frag=$2 ci=$3 out rc
	shift 3
	if [ "$ci" = unset ]; then
		out=$(env -u GITHUB_ACTIONS bash "$script" "$@" 2>&1)
	else
		out=$(env GITHUB_ACTIONS="$ci" bash "$script" "$@" 2>&1)
	fi
	rc=$?
	if [ "$rc" -ne 2 ]; then
		echo "FAIL $desc: exit $rc, want 2"
	elif ! grep -qF -- "$frag" <<<"$out"; then
		echo "FAIL $desc: the message lacks '$frag'"
	elif [ "$(wc -l <<<"$out" | tr -d ' ')" -ne 1 ]; then
		echo "FAIL $desc: more than the refusal was printed (did a build start?)"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

refused "--release without --digests" "--release needs --digests" true --release
refused "--release outside GitHub Actions" "only in GitHub Actions" unset --release --digests "$tmp/digests.txt"
refused "--release with GITHUB_ACTIONS=false" "only in GitHub Actions" false --release --digests "$tmp/digests.txt"
refused "--release with an empty GITHUB_ACTIONS" "only in GitHub Actions" "" --release --digests "$tmp/digests.txt"
refused "--digests without --release" "--digests is for --release only" unset --digests "$tmp/digests.txt"
refused "an unknown option" "usage:" unset --publish

exit $fail
