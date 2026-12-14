#!/usr/bin/env bash
# Tests for scripts/release-gate.sh in a scratch clone with a bare origin:
# a manifest, web/package.json, two charts and the real
# web/scripts/release-check.sh, with release tags on master and one off it.
# bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
repo=$tmp/work

# release <server> <sdk> <web> <deploy> <web package> <chart a> <chart b>: a
# commit with those versions.
release() {
	printf '{"server":"%s","sdk":"%s","web":"%s","deploy":"%s"}\n' "$1" "$2" "$3" "$4" >.release-please-manifest.json
	printf '{\n  "name": "web",\n  "version": "%s"\n}\n' "$5" >web/package.json
	printf 'name: a\nversion: %s\n' "$6" >deploy/charts/a/Chart.yaml
	printf 'name: b\nversion: "%s"\nappVersion: "9.9.9"\n' "$7" >deploy/charts/b/Chart.yaml
	git add -A && git commit -q -m "release $*"
}

(
	git init -q --bare "$tmp/origin.git" &&
		git init -q -b master "$repo" && cd "$repo" &&
		git config user.email t@example.invalid && git config user.name t &&
		# A user's fetch.pruneTags would delete the local tags origin lacks.
		git config fetch.prune false && git config fetch.pruneTags false &&
		git remote add origin "$tmp/origin.git" &&
		mkdir -p scripts web/scripts deploy/charts/a deploy/charts/b &&
		cp "$here/release-gate.sh" scripts/ &&
		cp "$here/../web/scripts/release-check.sh" web/scripts/ &&
		release 0.1.3 0.1.0 0.1.0 0.3.0 0.1.0 0.3.0 0.3.0 &&
		git tag server/v0.1.3 && git tag sdk/v0.1.0 && git tag web/v0.1.0 && git tag charts/v0.3.0 &&
		release 0.2.0 0.1.0 0.1.0 0.3.0 0.1.0 0.3.0 0.3.0 && git tag server/v0.2.0 &&
		# A patch on the older line, released after 0.2.0.
		release 0.1.4 0.1.0 0.1.0 0.3.0 0.1.0 0.3.0 0.3.0 && git tag server/v0.1.4 &&
		# Tags whose versions disagree with the files.
		git tag charts/v0.4.0 &&
		release 0.1.4 0.1.0 0.2.0 0.5.0 0.1.9 0.5.0 0.4.0 && git tag web/v0.2.0 && git tag charts/v0.5.0 &&
		# v01.2.3 has a leading zero: not strict semver, so not compared.
		git tag server/v01.2.3 &&
		git push -q origin master &&
		git switch -q -c feature/x &&
		release 0.3.0 0.1.0 0.1.0 0.3.0 0.1.0 0.3.0 0.3.0 && git tag server/v0.3.0 &&
		git switch -q master && git fetch -q origin
) || {
	echo "FAIL fixture"
	exit 1
}

# gate <description> <expected rc> <expected stderr or stdout text> <env...> -- <args...>
gate() {
	local desc=$1 want=$2 msg=$3 out rc
	shift 3
	local envs=()
	while [ "$1" != -- ]; do
		envs+=("$1")
		shift
	done
	shift
	out=$(cd "$repo" && env ${envs[@]+"${envs[@]}"} bash scripts/release-gate.sh "$@" 2>"$tmp/err")
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && ! grep -qF -- "$msg" <<<"$out$(cat "$tmp/err")"; then
		echo "FAIL $desc: output lacks '$msg'"
	else
		echo "ok   $desc"
		last=$out
		return
	fi
	printf '%s\n' "$out" "$(cat "$tmp/err")" | sed 's/^/     /'
	fail=1
	last=
}
# has <description> <line>: the last passing run printed that stdout line.
has() {
	if grep -qxF -- "$2" <<<"$last"; then echo "ok   $1"; else
		echo "FAIL $1: stdout lacks '$2'"
		printf '%s\n' "$last" | sed 's/^/     /'
		fail=1
	fi
}

gate "server/v0.2.0 passes" 0 "" -- server/v0.2.0 server
has "  … component" "component=server"
has "  … version" "version=0.2.0"
has "  … sha" "sha=$(git -C "$repo" rev-parse 'server/v0.2.0^{commit}')"
has "  … the highest server tag on master is latest (v0.3.0 is off master)" "latest=true"
has "  … and the highest in 0.2" "latest_in_minor=true"
has "  … two images, serve and ingest" 'images=[{"name":"vulnfeed","target":"serve","context":"server","file":"server/Dockerfile"},{"name":"vulnfeed-ingest","target":"ingest","context":"server","file":"server/Dockerfile"}]'
if grep -qvE '^[a-z_]+=' <<<"$last"; then
	echo "FAIL stdout is only key=value lines (GITHUB_OUTPUT)"
	fail=1
else echo "ok   stdout is only key=value lines (GITHUB_OUTPUT)"; fi

gate "server/v0.1.4, a patch on the older line, passes" 0 "" -- server/v0.1.4 server web
has "  … not latest (0.2.0 is higher)" "latest=false"
has "  … but latest in 0.1" "latest_in_minor=true"
gate "server/v0.1.3 passes" 0 "" -- server/v0.1.3 server
has "  … not latest" "latest=false"
has "  … nor latest in 0.1" "latest_in_minor=false"

gate "web/v0.1.0 passes (release-check.sh)" 0 "release-check: web/v0.1.0" -- web/v0.1.0 web
has "  … one image from the repository root" 'images=[{"name":"vulnfeed-client","target":"web","context":".","file":"web/Dockerfile"}]'
gate "charts/v0.3.0 passes (both Chart.yaml)" 0 "" -- charts/v0.3.0 charts
has "  … no images" "images=[]"
gate "sdk/v0.1.0 passes" 0 "" -- sdk/v0.1.0 sdk
has "  … no images" "images=[]"

gate "a tag off master is refused" 1 "is not on origin/master" -- server/v0.3.0 server
gate "a manifest that disagrees is refused" 1 "gives deploy '0.3.0', not 0.4.0" -- charts/v0.4.0 charts
gate "a chart whose version disagrees is refused" 1 "deploy/charts/b/Chart.yaml on charts/v0.5.0 has version '0.4.0'" -- charts/v0.5.0 charts
gate "web/package.json that disagrees is refused" 1 "says version 0.1.9, not 0.2.0" -- web/v0.2.0 web
gate "a component the workflow doesn't release is refused" 1 "this workflow releases web sdk" -- server/v0.2.0 web sdk
gate "a missing tag is refused" 1 "no tag server/v9.9.9" -- server/v9.9.9 server
gate "a leading zero is refused" 1 "isn't <server|sdk|web|charts>/vX.Y.Z" -- server/v01.2.3 server
gate "a tag without v is refused" 1 "isn't" -- server/0.2.0 server
gate "another prefix is refused" 1 "isn't" -- deploy/v0.3.0 charts
gate "sdk/go/v0.1.0 is refused" 1 "isn't" -- sdk/go/v0.1.0 sdk
gate "a dispatch from a feature branch is refused" 1 "dispatched from master only, not refs/heads/feature/x" \
	EVENT=workflow_dispatch REF=refs/heads/feature/x -- server/v0.2.0 server
gate "a dispatch from master passes" 0 "" EVENT=workflow_dispatch REF=refs/heads/master -- server/v0.2.0 server
gate "a tag push passes (the ref is the tag)" 0 "" EVENT=push REF=refs/tags/server/v0.2.0 -- server/v0.2.0 server
gate "MASTER=feature/x lets the feature tag pass" 0 "" MASTER=feature/x -- server/v0.3.0 server
gate "a missing MASTER is refused" 1 "no origin/nope" MASTER=origin/nope -- server/v0.2.0 server

gate "no component is usage" 2 "usage" -- server/v0.2.0
gate "no arguments is usage" 2 "usage" --
gate "an unknown component is usage" 2 "usage" -- server/v0.2.0 server deploy

exit $fail
