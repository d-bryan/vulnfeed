#!/usr/bin/env bash
# Which CI workflows a change needs (MR-ROOT-040, ADR-M005). The path table of
# ADR-M005 lives here and only here: ci.yml's `changes` job runs this script
# and calls each component workflow whose line says true.
#
#   ci-paths.sh [path...]        decide from the given paths
#   ci-paths.sh                  decide from paths on stdin, one per line
#   ci-paths.sh --all            every component workflow but docs (pushes,
#                                manual runs, unknown diffs)
#   ci-paths.sh --git <base> <head>
#                                decide from `git diff --name-only --no-renames base...head`
#                                (a rename counts its old and its new path);
#                                what --all prints when base is empty, all zeros
#                                (a new branch), not a commit here, or has no
#                                merge base with head
#
# Prints one line per workflow, `<name>=true|false`, in the order
# server sdk web deploy docs: append it to $GITHUB_OUTPUT.
# A path can match several rows; each row adds its workflows.
#
# The docs workflow runs for the docs site's own inputs only, never in --all:
# the site reads the other components when it is built, and docs-pages.yml
# builds it from master on its own schedule, so their changes never wait on
# it. Its inputs are docs/, the root pnpm files (docs is a workspace member),
# the root mise.toml and its two workflows.
set -euo pipefail

server=false sdk=false web=false deploy=false docs=false

all() { server=true sdk=true web=true deploy=true; }

mark() {
	local p=$1
	case "$p" in server/*) server=true ;; esac
	case "$p" in server/api/*) server=true sdk=true web=true ;; esac
	case "$p" in server/Dockerfile | server/deploy/*) server=true web=true deploy=true ;; esac
	case "$p" in server/examples/check-sources.sh) server=true deploy=true ;; esac
	case "$p" in sdk/*) sdk=true ;; esac
	case "$p" in sdk/typescript-fetch/*) sdk=true web=true ;; esac
	case "$p" in sdk/go/* | sdk/examples/go/*) sdk=true deploy=true ;; esac
	case "$p" in web/*) web=true ;; esac
	case "$p" in web/Dockerfile | web/nginx/*) web=true deploy=true ;; esac
	case "$p" in deploy/*) deploy=true ;; esac
	case "$p" in docs/*) docs=true ;; esac
	case "$p" in pnpm-lock.yaml | pnpm-workspace.yaml | package.json) sdk=true web=true docs=true ;; esac
	# deploy's version-check compares Chart.yaml with the manifest (DEV-4);
	# the root Tiltfile is the local stack's (MR-DEP-021).
	case "$p" in .release-please-manifest.json | release-please-config.json | Tiltfile) deploy=true ;; esac
	# The server's secret-scan job reads the root ignore file (MR-ROOT-014).
	case "$p" in .gitleaksignore) server=true ;; esac
	case "$p" in mise.toml | .github/* | scripts/*) all ;; esac
	case "$p" in mise.toml | .github/workflows/docs.yml | .github/workflows/docs-pages.yml) docs=true ;; esac
	return 0
}

print() {
	printf 'server=%s\nsdk=%s\nweb=%s\ndeploy=%s\ndocs=%s\n' \
		"$server" "$sdk" "$web" "$deploy" "$docs"
}

if [ "${1:-}" = --all ]; then
	all
	print
	exit 0
fi

if [ "${1:-}" = --git ]; then
	[ $# -eq 3 ] || {
		echo "usage: ci-paths.sh --git <base> <head>" >&2
		exit 2
	}
	base=$2 head=$3
	if [ -z "$base" ] || [ -z "${base//0/}" ] || ! git rev-parse --verify -q "$base^{commit}" >/dev/null; then
		echo "ci-paths: no usable base ('$base'): every workflow runs" >&2
		all
		print
		exit 0
	fi
	# A three-dot diff needs a merge base; without one (a force-pushed or
	# unrelated base) git diff fails, so check everything instead.
	git merge-base "$base" "$head" >/dev/null 2>&1 || {
		echo "ci-paths: $base and $head have no merge base: every workflow runs" >&2
		all
		print
		exit 0
	}
	files=$(git diff --name-only --no-renames "$base...$head")
	while IFS= read -r p; do
		[ -n "$p" ] && mark "$p"
	done <<EOF
$files
EOF
	print
	exit 0
fi

if [ $# -gt 0 ]; then
	for p in "$@"; do mark "$p"; done
else
	while IFS= read -r p; do
		[ -n "$p" ] && mark "$p"
	done
fi
print
