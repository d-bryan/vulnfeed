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
	mkdir -p "$d/.github/workflows"
	# w.yml sets MISE_VERSION itself; l.yml loads it from versions.env.
	cat >"$d/.github/workflows/w.yml" <<'EOF'
name: w
on: push
env:
  MISE_VERSION: 2026.11.15
jobs:
  a:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@abc # v1
      - name: mise
        uses: jdx/mise-action@abc # v5
        with:
          version: ${{ env.MISE_VERSION }}
          install: true
      - uses: actions/setup-node@abc # v6
        with:
          node-version: 24.22.3
EOF
	cat >"$d/.github/workflows/l.yml" <<'EOF'
name: l
on: push
jobs:
  b:
    runs-on: ubuntu-24.04
    steps:
      - name: load pinned versions
        run: grep -E '^MISE_VERSION=' sdk/tools/versions.env >> "$GITHUB_ENV"
      - uses: jdx/mise-action@abc # v5
        with:
          version: ${{ env.MISE_VERSION }}
EOF
}

# setline <file> <key> <line>: replace the first line whose text, after the
# indentation, starts with <key>, keeping the indentation.
setline() {
	awk -v k="$2" -v n="$3" '
		{ s = $0; sub(/^ */, "", s) }
		!done && index(s, k) == 1 { match($0, /^ */); $0 = substr($0, 1, RLENGTH) n; done = 1 }
		{ print }
	' "$1" >"$1.new" && mv "$1.new" "$1"
}

# dropline <file> <key>: delete every line whose text starts with <key>.
dropline() {
	awk -v k="$2" '{ s = $0; sub(/^ */, "", s) } index(s, k) != 1' "$1" >"$1.new" && mv "$1.new" "$1"
}

# judge <pass|fail> <name> <fixture dir>: run the check and compare.
judge() {
	local want=$1 name=$2 d=$3 got
	if "$check" "$d" >"$tmp/out$n" 2>&1; then got=pass; else got=fail; fi
	if [ "$got" = "$want" ]; then
		echo "ok   $name"
	else
		echo "FAIL $name: want $want, got $got"
		sed 's/^/     /' "$tmp/out$n"
		fail=1
	fi
}

# expect <pass|fail> <name> <shell commands run inside a fresh base fixture>
expect() {
	local want=$1 name=$2 setup=$3 d
	n=$((n + 1))
	d="$tmp/case$n"
	base "$d"
	(cd "$d" && eval "$setup")
	judge "$want" "$name" "$d"
}

# expect_line <pass|fail> <name> <file> <key> <line, or - to delete> [setup]:
# like expect, after setline (or dropline) on one fixture file.
expect_line() {
	local want=$1 name=$2 f=$3 key=$4 line=$5 setup=${6:-:} d
	n=$((n + 1))
	d="$tmp/case$n"
	base "$d"
	if [ "$line" = - ]; then dropline "$d/$f" "$key"; else setline "$d/$f" "$key" "$line"; fi
	(cd "$d" && eval "$setup")
	judge "$want" "$name" "$d"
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
expect fail no-pins 'rm -rf ./* .github && rm -f mise.toml'
expect fail versions-env-mise-differs 'sed -i.bak "s/^MISE_VERSION=.*/MISE_VERSION=2026.12.1/" sdk/tools/versions.env'
w=.github/workflows/w.yml
l=.github/workflows/l.yml
expect_line fail workflow-mise-literal-differs "$w" MISE_VERSION: "MISE_VERSION: 2026.12.1"
expect_line pass workflow-mise-literal-quoted "$w" MISE_VERSION: 'MISE_VERSION: "2026.11.15" # mise itself'
expect_line fail workflow-mise-expression "$w" MISE_VERSION: "MISE_VERSION: \${{ vars.MISE }}"
expect_line fail mise-action-without-version "$w" version: -
expect_line fail mise-action-last-step-without-version "$l" version: -
expect_line fail mise-action-version-in-another-step "$l" version: - 'printf "      - uses: azure/setup-helm@abc # v4\n        with:\n          version: 2026.11.15\n" >>.github/workflows/l.yml'
expect_line pass mise-action-literal-version-same "$l" version: 'version: "2026.11.15" # mise'
expect_line fail mise-action-literal-version-differs "$l" version: "version: 2026.1.0"
expect_line fail mise-action-version-other-expression "$l" version: "version: \${{ inputs.mise }}"
expect_line fail mise-version-neither-set-nor-loaded "$l" run: -
# The ${{ env.MISE_VERSION }} source is checked per job, and a load only
# counts before the mise-action step (GITHUB_ENV reaches later steps only).
job_c="  c:\n    runs-on: ubuntu-24.04\n%b    steps:\n      - uses: jdx/mise-action@abc # v5\n        with:\n          version: \${{ env.MISE_VERSION }}\n"
expect fail two-jobs-second-not-loaded "printf '$job_c' '' >>$l"
expect fail load-after-mise-step "printf 'name: l\non: push\njobs:\n  b:\n    runs-on: ubuntu-24.04\n    steps:\n      - uses: jdx/mise-action@abc # v5\n        with:\n          version: \${{ env.MISE_VERSION }}\n      - run: grep -E ^MISE_VERSION= sdk/tools/versions.env >> \"\$GITHUB_ENV\"\n' >$l"
expect fail literal-in-another-jobs-env "printf '$job_c' '' >>$l && sed -i.bak '/load pinned versions/,/GITHUB_ENV/d' $l && printf '  d:\n    runs-on: ubuntu-24.04\n    env:\n      MISE_VERSION: 2026.11.15\n    steps:\n      - run: true\n' >>$l"
expect pass job-env-literal "printf '$job_c' '    env:\n      MISE_VERSION: 2026.11.15\n' >>$l"
expect pass job-env-literal-after-steps "printf '$job_c    env:\n      MISE_VERSION: 2026.11.15\n' '' >>$l"
expect pass step-env-literal "printf '$job_c          install: true\n        env:\n          MISE_VERSION: 2026.11.15\n' '' >>$l"
expect pass workflow-env-literal-two-jobs "printf '$job_c' '' >>$w"
expect_line pass mise-action-quoted-uses "$l" "- uses:" '- uses: "jdx/mise-action@abc"'
expect_line fail mise-action-quoted-uses-without-version "$l" "- uses:" '- uses: "jdx/mise-action@abc"' 'sed -i.bak "/version:/d" .github/workflows/l.yml'
expect_line fail yaml-extension-checked "$l" version: - 'mv .github/workflows/l.yml .github/workflows/l.yaml'
expect_line fail node-version-differs "$w" node-version: "node-version: 24.21.0"
expect_line fail node-version-major-only "$w" node-version: 'node-version: "24"'
expect_line pass node-version-quoted-same "$w" node-version: 'node-version: "24.22.3"'
expect_line pass node-version-expression "$w" node-version: "node-version: \${{ env.NODE_VERSION }}"
expect pass no-workflows 'rm -rf .github'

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
