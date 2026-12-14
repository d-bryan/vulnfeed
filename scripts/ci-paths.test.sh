#!/usr/bin/env bash
# Table tests for scripts/ci-paths.sh: each case gives changed paths and the
# workflows that must run (the rest must not). One case per row of the
# ADR-M005 path table, plus the git and --all modes. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/ci-paths.sh"
fail=0
# check <name> <expected workflows, space-separated or "none"> <path...>
check() {
	local name=$1 want=$2 got out
	shift 2
	out=$(bash "$script" "$@" 2>&1 </dev/null) || {
		echo "FAIL $name: exit $?"
		printf '%s\n' "$out" | sed 's/^/     /'
		fail=1
		return
	}
	got=$(printf '%s\n' "$out" | sed -n 's/=true$//p' | tr '\n' ' ' | sed 's/ $//')
	[ -n "$got" ] || got=none
	if [ "$got" = "$want" ]; then
		echo "ok   $name → $got"
	else
		echo "FAIL $name: want '$want', got '$got'"
		fail=1
	fi
}

check server-code "server" server/internal/api/handler.go
check server-spec "server sdk web" server/api/openapi-3.0.yaml
check server-dockerfile "server web deploy" server/Dockerfile
check server-compose "server web deploy" server/deploy/compose.yaml
check check-sources "server deploy" server/examples/check-sources.sh
check diagrams "server" server/docs/architecture/diagrams/roadmap.mmd
check schemas "server" server/schemas/vulnfeed.sql
check sdk "sdk" sdk/tools/sdktool/main.go
check sdk-ts-fetch "sdk web" sdk/typescript-fetch/src/index.ts
check sdk-go "sdk deploy" sdk/go/client.go
check sdk-go-example "sdk deploy" sdk/examples/go/kb-superseded/main.go
check web "web" web/src/App.tsx
check web-dockerfile "web deploy" web/Dockerfile
check web-nginx "web deploy" web/nginx/default.conf.template
check deploy "deploy" deploy/charts/vulnfeed/values.yaml
check docs-only "docs" docs/src/content/docs/index.mdx
check pnpm-lock "sdk web docs" pnpm-lock.yaml
check pnpm-workspace "sdk web docs" pnpm-workspace.yaml
check root-package "sdk web docs" package.json
check manifest "deploy" .release-please-manifest.json
check rp-config "deploy" release-please-config.json
check root-tiltfile "deploy" Tiltfile
# The secret scan runs in repo-checks, which every change runs.
check gitleaksignore "none" .gitleaksignore
check mise "server sdk web deploy docs" mise.toml
check workflow "server sdk web deploy" .github/workflows/ci.yml
# The docs site's own workflows run it too.
check docs-workflow "server sdk web deploy docs" .github/workflows/docs.yml
check docs-pages-workflow "server sdk web deploy docs" .github/workflows/docs-pages.yml
check scripts "server sdk web deploy" scripts/ci-paths.sh
check readme "none" README.md
check nothing "none"
# Look-alikes must not match: only the exact root files and directories count.
check web-package-json "web" web/package.json
check docs-mise "docs" docs/mise.toml
check deploy-tiltfile "deploy" deploy/Tiltfile
check serverish "none" server-notes.md
check several "server web docs" server/cmd/main.go web/src/x.ts docs/a.md
# stdin mode
got=$(printf 'docs/a.md\nweb/b.ts\n' | bash "$script" | sed -n 's/=true$//p' | tr '\n' ' ')
if [ "$got" = "web docs " ]; then echo "ok   stdin → web docs"; else
	echo "FAIL stdin: got '$got'"
	fail=1
fi
check all "server sdk web deploy" --all
# ci.yml reads exactly these five outputs.
lines=$(bash "$script" --all | sed -n 's/=.*//p' | tr '\n' ' ')
if [ "$lines" = "server sdk web deploy docs " ]; then echo "ok   five outputs"; else
	echo "FAIL five outputs: got '$lines'"
	fail=1
fi

# Release and docs-input paths no longer run docs (DEV-56): the site reads
# them when it is built.
check release-manifest "deploy" .release-please-manifest.json
check chart "deploy" deploy/charts/vulnfeed/Chart.yaml
check web-package "web" web/package.json
check server-changelog "server" server/CHANGELOG.md
check web-readme "web" web/README.md

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# --git mode, in a scratch repository.
(
	cd "$tmp" &&
		git init -q -b master &&
		git config user.email t@example.invalid && git config user.name t &&
		mkdir -p docs web && echo a >docs/a.md && git add . && git commit -q -m one &&
		echo b >docs/b.md && git add . && git commit -q -m two &&
		mkdir -p server/api && printf 'openapi: 3.0.3\npaths: {}\n' >server/api/spec.yaml &&
		git add . && git commit -q -m three &&
		mv server/api/spec.yaml server/spec.yaml && git add -A && git commit -q -m four &&
		git commit-tree -m unrelated "$(git hash-object -t tree /dev/null)" >orphan.sha
) || {
	echo "FAIL git fixture"
	fail=1
}
gitcase() {
	local name=$1 want=$2 got
	shift 2
	got=$(cd "$tmp" && bash "$script" --git "$@" 2>/dev/null | sed -n 's/=true$//p' | tr '\n' ' ' | sed 's/ $//')
	[ -n "$got" ] || got=none
	if [ "$got" = "$want" ]; then echo "ok   git $name → $got"; else
		echo "FAIL git $name: want '$want', got '$got'"
		fail=1
	fi
}
gitcase docs-commit "docs" HEAD~3 HEAD~2
# A pure rename counts both paths: moving a file out of server/api/ is a
# contract change (rename detection would show only the new path).
gitcase rename-out-of-api "server sdk web" HEAD~1 HEAD
gitcase empty-base "server sdk web deploy" "" HEAD
gitcase zero-base "server sdk web deploy" 0000000000000000000000000000000000000000 HEAD
gitcase unknown-base "server sdk web deploy" 1234567890abcdef1234567890abcdef12345678 HEAD
# A commit with no merge base (an unrelated history) cannot be diffed with
# three dots.
gitcase unrelated-base "server sdk web deploy" "$(cat "$tmp/orphan.sha")" HEAD
if (cd "$tmp" && bash "$script" --git HEAD >/dev/null 2>&1); then
	echo "FAIL git usage: want exit 2"
	fail=1
else echo "ok   git usage error"; fi

exit $fail
