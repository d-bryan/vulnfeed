#!/usr/bin/env bash
# Table tests for scripts/toolchain-check.sh: each case builds a small fake
# monorepo and expects the check to pass or fail. The last case runs the check
# on this repository. bash 3.2 compatible.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
check="$here/toolchain-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
n=0

# base <dir>: a consistent fake monorepo
base() {
	local d=$1
	mkdir -p "$d/server" "$d/sdk/tools" "$d/web" "$d/docs"
	cat >"$d/mise.toml" <<'EOF'
monorepo_root = true
[monorepo]
config_roots = ["server", "sdk", "web", "docs"]
[tools]
go = "1.27.4"
node = "24.22.3"
pnpm = "12.22.0"
[tasks.check]
run = "true"
EOF
	printf '[tools]\ngo = "1.27.4"\n' >"$d/server/mise.toml"
	printf 'module x\n\ngo 1.27\n\ntoolchain go1.27.4\n' >"$d/server/go.mod"
	printf "FROM --platform=\$BUILDPLATFORM docker.io/library/golang:1.27.4-trixie@sha256:abc AS build\nFROM scratch\n" >"$d/server/Dockerfile"
	printf '[tools]\ngo = "1.27.4"  # matches the server\nnode = "24.22.3"\npnpm = "12.22.0"\njava = "temurin-21"\n' >"$d/sdk/mise.toml"
	printf '# comment\nGO_VERSION=1.27.4\nNODE_VERSION=24.22.3\nPNPM_VERSION=12.22.0\nJDK_VERSION=temurin-21\nMISE_VERSION=2026.11.15\n' >"$d/sdk/tools/versions.env"
	printf '[tools]\npnpm = "12.22.0"\n' >"$d/web/mise.toml"
	printf '{\n  "name": "web",\n  "packageManager": "pnpm@12.22.0"\n}\n' >"$d/web/package.json"
	printf 'FROM docker.io/library/node:24-alpine@sha256:abc AS build\nFROM docker.io/nginxinc/nginx-unprivileged:stable-alpine@sha256:def AS web\n' >"$d/web/Dockerfile"
	printf '[tools]\nnode = "24.22.3"\n' >"$d/docs/mise.toml"
	printf '[tools]\ngo = "1.27.4"\n' >"$d/docs/mise.examples.toml"
}

# expect <pass|fail> <name> <shell commands run inside a fresh base fixture>
expect() {
	local want=$1 name=$2 setup=$3 d got
	n=$((n + 1))
	d="$tmp/case$n"
	base "$d"
	(cd "$d" && eval "$setup")
	if "$check" "$d" >"$tmp/out$n" 2>&1; then got=pass; else got=fail; fi
	if [ "$got" = "$want" ]; then
		echo "ok   $name"
	else
		echo "FAIL $name: want $want, got $got"
		sed 's/^/     /' "$tmp/out$n"
		fail=1
	fi
}

expect pass consistent ':'
expect fail component-mise-differs 'printf "[tools]\npnpm = \"12.11.2\"\n" >web/mise.toml'
expect fail root-mise-differs 'sed -i.bak "s/^node = .*/node = \"26.0.0\"/" mise.toml'
expect fail versions-env-differs 'sed -i.bak "s/^GO_VERSION=.*/GO_VERSION=1.27.5/" sdk/tools/versions.env'
expect fail versions-env-java-differs 'sed -i.bak "s/^JDK_VERSION=.*/JDK_VERSION=temurin-25/" sdk/tools/versions.env'
expect fail go-mod-toolchain-differs 'sed -i.bak "s/^toolchain .*/toolchain go1.27.5/" server/go.mod'
expect fail dockerfile-golang-differs 'sed -i.bak "s/golang:1.27.4-/golang:1.27.5-/" server/Dockerfile'
expect fail web-dockerfile-node-major-differs 'sed -i.bak "s/node:24-alpine/node:26-alpine/" web/Dockerfile'
expect pass web-dockerfile-node-full-version-same 'sed -i.bak "s/node:24-alpine/node:24.22.3-alpine/" web/Dockerfile'
expect fail web-dockerfile-node-full-version-differs 'sed -i.bak "s/node:24-alpine/node:24.21.0-alpine/" web/Dockerfile'
expect pass web-dockerfile-without-node 'printf "FROM scratch\n" >web/Dockerfile'
expect fail package-manager-differs 'printf "{\"packageManager\": \"pnpm@12.11.2\"}\n" >web/package.json'
expect fail mise-env-file-differs 'printf "[tools]\ngo = \"1.26.0\"\n" >docs/mise.examples.toml'
expect pass local-mise-file-skipped 'printf "[tools]\ngo = \"1.0.0\"\n" >web/mise.local.toml'
expect pass other-tables-ignored 'printf "[env]\ngo = \"9\"\n[tasks.go]\nrun = \"x\"\n" >>server/mise.toml'
expect pass tool-pinned-once 'printf "[tools]\nhelm = \"4.3.2\"\n" >docs/mise.toml'
expect pass no-go-mod-or-dockerfile 'rm server/go.mod server/Dockerfile'
expect fail no-pins 'rm -rf ./* && rm -f mise.toml'

n=$((n + 1))
if "$check" >"$tmp/out-repo" 2>&1; then
	echo "ok   this-repository"
else
	echo "FAIL this-repository"
	sed 's/^/     /' "$tmp/out-repo"
	fail=1
fi

[ "$fail" -eq 0 ] && echo "toolchain-check.test.sh: $n passed" || echo "toolchain-check.test.sh: failures" >&2
exit "$fail"
