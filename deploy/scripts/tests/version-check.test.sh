#!/usr/bin/env bash
# Tests for scripts/version-check.sh in a throwaway repo: the charts share
# one version (they're released together), and a pull request into master
# must raise it when a chart's packaged files changed.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../version-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

repo="$tmp/repo"
git init -q -b master "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
mkdir -p "$repo/charts/a/templates" "$repo/charts/a/tests" "$repo/charts/b"
printf 'apiVersion: v2\nname: a\nversion: 0.1.0\n' >"$repo/charts/a/Chart.yaml"
printf 'kind: ConfigMap\n' >"$repo/charts/a/templates/cm.yaml"
printf 'suite: a\n' >"$repo/charts/a/tests/a_test.yaml"
printf 'apiVersion: v2\nname: b\nversion: 0.1.0\n' >"$repo/charts/b/Chart.yaml"
git -C "$repo" add -A
git -C "$repo" commit -qm base

# branch <name> <script…>: a branch off master with the given edits committed.
branch() {
	local name=$1
	shift
	git -C "$repo" switch -q -c "$name" master
	(cd "$repo" && eval "$*")
	git -C "$repo" add -A
	git -C "$repo" commit -qm "$name" --allow-empty
}

# check_case <description> <expected rc> <expected output or ""> <branch> [BASE_REF]
# Runs in $repo/$subdir (the monorepo case: the charts are under deploy/, the
# script runs from there, but git's root is the repository).
subdir=
check_case() {
	local desc=$1 want=$2 msg=$3 br=$4 base=${5-master} out rc
	git -C "$repo" switch -q "$br"
	out=$(cd "$repo/$subdir" && BASE_REF=$base bash "$script" 2>&1)
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && [[ $out != *"$msg"* ]]; then
		echo "FAIL $desc: output lacks '$msg'"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

# set_version <version> <chart...>: (inside branch's edits) the charts' version.
# shellcheck disable=SC2329 # called from the eval in branch
set_version() {
	local v=$1 c
	shift
	for c in "$@"; do
		sed -i.bak "s/^version: .*/version: $v/" "charts/$c/Chart.yaml"
		rm "charts/$c/Chart.yaml.bak"
	done
}

branch no-bump 'printf "kind: Secret\n" >charts/a/templates/cm.yaml'
branch bumped 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.2.0 a b'
branch downgraded 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.0.9 a b'
branch minor-ten 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.10.0 a b'
branch tests-only 'printf "suite: a2\n" >charts/a/tests/a_test.yaml'
branch new-chart 'mkdir -p charts/c; printf "apiVersion: v2\nname: c\nversion: 0.1.0\n" >charts/c/Chart.yaml'
branch outside 'printf "x\n" >README.md'
branch split 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.2.0 a'

check_case "a changed chart without a version bump fails, naming it" 1 "charts/a" no-bump
check_case "  … and both versions" 1 "0.1.0" no-bump
check_case "a bumped version passes" 0 "" bumped
check_case "a lower version fails" 1 "charts/a" downgraded
check_case "versions compare as numbers (0.10.0 > 0.1.0)" 0 "" minor-ten
check_case "a change only to the chart's unit tests needs no bump" 0 "" tests-only
check_case "a new chart needs no bump" 0 "" new-chart
check_case "changes outside charts/ need no bump" 0 "" outside
check_case "charts at different versions fail, even on a push (no tag could release them)" 1 "versioned together" split ""
check_case "  … naming each version" 1 "charts/b: 0.1.0" split ""
check_case "  … and on a pull request into master" 1 "versioned together" split
check_case "a pull request into another branch is skipped" 0 "skipped" no-bump feature/a
check_case "a push (no base) is skipped" 0 "skipped" no-bump ""

# The monorepo layout: the charts are in deploy/charts, the script runs from
# deploy/, and master's history (the base) has them there too. `git show
# <base>:charts/...` would look at the repository root and find nothing, so
# without the cwd-relative form every chart would read as new and a change
# without a bump would pass.
repo="$tmp/mono"
subdir=deploy
git init -q -b master "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
mkdir -p "$repo/deploy/charts/a/templates" "$repo/deploy/charts/b" "$repo/server"
printf 'apiVersion: v2\nname: a\nversion: 0.1.0\n' >"$repo/deploy/charts/a/Chart.yaml"
printf 'kind: ConfigMap\n' >"$repo/deploy/charts/a/templates/cm.yaml"
printf 'apiVersion: v2\nname: b\nversion: 0.1.0\n' >"$repo/deploy/charts/b/Chart.yaml"
git -C "$repo" add -A
git -C "$repo" commit -qm base

# branch_in_deploy <name> <script…>: like branch, with the edits run from deploy/.
branch_in_deploy() {
	local name=$1
	shift
	git -C "$repo" switch -q -c "$name" master
	(cd "$repo/deploy" && eval "$*")
	git -C "$repo" add -A
	git -C "$repo" commit -qm "$name" --allow-empty
}
branch_in_deploy m-no-bump 'printf "kind: Secret\n" >charts/a/templates/cm.yaml'
branch_in_deploy m-bumped 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.1.1 a b'
branch_in_deploy m-downgraded 'printf "kind: Secret\n" >charts/a/templates/cm.yaml; set_version 0.0.9 a b'
branch_in_deploy m-other-component 'printf "x\n" >../server/file'

check_case "monorepo: a changed chart without a version bump fails, naming it" 1 "charts/a changed since master but its version didn't go up (0.1.0 -> 0.1.0)" m-no-bump
check_case "monorepo: a bumped version passes, reporting the old and new version" 0 "charts/a 0.1.0 -> 0.1.1" m-bumped
check_case "monorepo: a lower version fails" 1 "0.1.0 -> 0.0.9" m-downgraded
check_case "monorepo: a change outside deploy/charts needs no bump" 0 "" m-other-component

# A base from before the charts moved under deploy/: master has them at the
# repository root (the standalone charts repository). The cwd-relative path
# finds nothing there, so the root path is the fallback.
repo="$tmp/premove"
subdir=
git init -q -b master "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
mkdir -p "$repo/charts/a"
printf 'apiVersion: v2\nname: a\nversion: 0.1.0\n' >"$repo/charts/a/Chart.yaml"
git -C "$repo" add -A
git -C "$repo" commit -qm base
git -C "$repo" switch -q -c moved master
mkdir -p "$repo/deploy"
git -C "$repo" mv charts deploy/charts
printf 'kind: Secret\n' >"$repo/deploy/charts/a/cm.yaml"
git -C "$repo" add -A
git -C "$repo" commit -qm moved
subdir=deploy
check_case "a base from before the move: the root path is the fallback, so a missing bump fails" 1 "(0.1.0 -> 0.1.0)" moved
(cd "$repo/deploy" && set_version 0.1.1 a)
git -C "$repo" commit -qam bumped
check_case "  … and a bump passes" 0 "charts/a 0.1.0 -> 0.1.1" moved

exit $fail
