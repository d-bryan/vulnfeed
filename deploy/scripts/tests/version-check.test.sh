#!/usr/bin/env bash
# Tests for scripts/version-check.sh in a throwaway monorepo: the charts share
# one version, and it is the `deploy` version in .release-please-manifest.json
# at the repository root (release-please owns both; DEV-4). The script runs
# from deploy/, as `make version-check` does.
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
mkdir -p "$repo/deploy/charts/a/templates" "$repo/deploy/charts/b" "$repo/server"
mk_chart() { # mk_chart <chart> <version line>
	printf 'apiVersion: v2\nname: %s\n%s\nappVersion: "1.0.0"\n' "$1" "$2" >"$repo/deploy/charts/$1/Chart.yaml"
}
mk_chart a 'version: 0.1.0 # x-release-please-version'
mk_chart b 'version: 0.1.0 # x-release-please-version'
printf 'kind: ConfigMap\n' >"$repo/deploy/charts/a/templates/cm.yaml"
printf '{ "server": "0.1.3", "deploy": "0.1.0" }\n' >"$repo/.release-please-manifest.json"
git -C "$repo" add -A
git -C "$repo" commit -qm base

# check_case <description> <expected rc> <expected output or ""> [VAR=value...]
# Runs in $repo/deploy.
check_case() {
	local desc=$1 want=$2 msg=$3 out rc
	shift 3
	out=$(cd "$repo/deploy" && env -u REPO_ROOT -u BASE_REF "$@" bash "$script" 2>&1)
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
# reset: the committed tree again.
reset() { git -C "$repo" checkout -q -- . && git -C "$repo" clean -qfd; }

check_case "every chart equals the manifest's deploy version, marker comments and all" 0 "ok (every chart is 0.1.0"

# The old rule is gone: a changed chart needs no bump (release-please raises it
# in its release pull request), on a pull request into master or anywhere.
printf 'kind: Secret\n' >"$repo/deploy/charts/a/templates/cm.yaml"
git -C "$repo" commit -qam "change a chart"
check_case "a changed chart without a version bump passes" 0 ""
check_case "  … also as a pull request into master" 0 "ok" BASE_REF=master

mk_chart a 'version: "0.1.0" # x-release-please-version'
check_case "a quoted version with the marker is read as the version" 0 "ok"
reset

# The marker is how release-please's generic updater finds the line: without
# it the next release PR would leave the chart behind.
mk_chart b 'version: 0.1.0'
check_case "a version: line without the marker fails, naming the chart" 1 "charts/b/Chart.yaml: the version: line has no trailing '# x-release-please-version' marker"
check_case "  … saying to keep the marker" 1 "keep the marker"
mk_chart b 'version: 0.1.0 # some other comment'
check_case "a different trailing comment is not the marker" 1 "charts/b/Chart.yaml: the version: line has no trailing"
mk_chart b 'version: 0.1.0   #   x-release-please-version  '
check_case "spacing around the marker is tolerated" 0 "ok"
mk_chart b 'version: 0.1.0 # x-release-please-version'
printf '# x-release-please-version\n' >>"$repo/deploy/charts/b/Chart.yaml"
mk_chart a 'version: 0.1.0'
check_case "a marker on another line does not count" 1 "charts/a/Chart.yaml: the version: line has no trailing"
reset

mk_chart a 'version: 0.2.0 # x-release-please-version'
mk_chart b 'version: 0.2.0 # x-release-please-version'
check_case "charts bumped together but not the manifest fail, naming the chart and both versions" 1 "charts/a/Chart.yaml has version 0.2.0, but .release-please-manifest.json says deploy is 0.1.0"
check_case "  … every chart" 1 "charts/b/Chart.yaml has version 0.2.0"
check_case "  … saying not to edit it by hand" 1 "release-please's release pull request"
mk_chart b 'version: 0.1.0 # x-release-please-version'
check_case "charts at different versions fail: versioned together" 1 "versioned together"
check_case "  … naming each version" 1 "charts/a: 0.2.0"
reset

printf '{ "server": "0.1.3", "deploy": "0.2.0" }\n' >"$repo/.release-please-manifest.json"
check_case "a manifest that moved without the charts fails" 1 "has version 0.1.0, but .release-please-manifest.json says deploy is 0.2.0"
mk_chart a 'version: 0.2.0 # x-release-please-version'
mk_chart b 'version: 0.2.0 # x-release-please-version'
check_case "  … and both together (release-please's release pull request) passes" 0 "every chart is 0.2.0"
reset

rm "$repo/.release-please-manifest.json"
check_case "no manifest fails, naming it" 1 ".release-please-manifest.json not found"
printf '{ "server": "0.1.3" }\n' >"$repo/.release-please-manifest.json"
check_case "a manifest without a deploy entry fails, naming it" 1 'has no "deploy" entry'
reset

# The manifest is read from the repository root, not the current directory.
printf '{ "deploy": "9.9.9" }\n' >"$repo/deploy/.release-please-manifest.json"
check_case "a manifest in deploy/ is not the one read" 0 "every chart is 0.1.0"
rm "$repo/deploy/.release-please-manifest.json"
printf '{ "deploy": "0.3.0" }\n' >"$tmp/other-manifest.json"
mkdir "$tmp/other-root"
cp "$tmp/other-manifest.json" "$tmp/other-root/.release-please-manifest.json"
check_case "REPO_ROOT points at another root's manifest" 1 "says deploy is 0.3.0" REPO_ROOT="$tmp/other-root"

exit $fail
