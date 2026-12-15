#!/usr/bin/env bash
# Runs a root workflow under act for `make ci` and friends, from the
# repository root (act reads the root .actrc and .github/workflows).
#
#   act-run.sh [--expect-refusal <text>] <act arguments...>
#
# Env: DOCKER_HOST (required: the Podman machine's API socket; the Makefile
# finds it), GITHUB_TOKEN (optional; otherwise `gh auth token` when gh is
# logged in), ACT_CONTAINER_ARCH (optional, e.g. linux/arm64; default:
# linux/amd64).
#
# - act runs in the directory scripts/act-tree.sh prints: this checkout, or,
#   from a git worktree, a clone in a mktemp directory this script creates.
#   That directory is the only thing it ever removes (trap on exit).
# - --action-offline-mode reuses an action already in act's cache instead of
#   re-fetching it for every job: parallel jobs re-fetching one action read
#   it half-written.
# - No --artifact-server-path: act's artifact server binds a LAN address the
#   Podman VM's containers can't use here; no job this runs uploads an
#   artifact, and the release job packages for itself.
# - --container-daemon-socket=- stops act bind-mounting the socket into the
#   jobs: on macOS its path doesn't exist inside the Podman VM. So a job that
#   needs a container engine (ci.yml's integration jobs, the SDK's generator
#   and contract steps, the charts' compose-drift) fails here: run those on the host, or pick
#   other jobs with -j. act ignores host-reaching flags in a project .actrc,
#   so it is passed here.
# - --container-architecture is always set, to linux/amd64, the architecture
#   of GitHub's ubuntu-24.04 runners. Without it act takes whichever variant
#   of the runner image is already cached, so the jobs ran amd64 or arm64 by
#   accident. On Apple silicon the Podman machine must run amd64 through
#   Rosetta (created with machine.rosetta = true): under its qemu emulation
#   helm-docs 1.14.2 (built with Go 1.22) crashes with SIGSEGV in docs-check.
#   ACT_CONTAINER_ARCH=linux/arm64 runs the host's own architecture instead,
#   on a machine without Rosetta.
# - A token is handed to act as the GITHUB_TOKEN secret by name (`-s
#   GITHUB_TOKEN` reads it from env), so its value is never on argv or
#   printed. It keeps mise-action's downloads from being rate-limited.
# - --expect-refusal: exit 0 only when act fails and its output contains
#   <text>; any other outcome (act passing, or failing for another reason)
#   exits 1.
#
# Otherwise exits with act's exit code.
set -euo pipefail

expect=
if [ "${1:-}" = --expect-refusal ]; then
	expect=${2:?usage: act-run.sh --expect-refusal <text> <act arguments...>}
	shift 2
fi
[ $# -gt 0 ] || {
	echo "usage: act-run.sh [--expect-refusal <text>] <act arguments...>" >&2
	exit 2
}

if [ -z "${DOCKER_HOST:-}" ]; then
	echo "act-run: no container socket: start Podman (podman machine start) or set DOCKER_HOST" >&2
	exit 1
fi

arch=${ACT_CONTAINER_ARCH:-linux/amd64}

if [ -z "${GITHUB_TOKEN:-}" ]; then
	GITHUB_TOKEN=$(gh auth token 2>/dev/null || true)
fi
export GITHUB_TOKEN
secret=()
if [ -n "$GITHUB_TOKEN" ]; then
	secret=(-s GITHUB_TOKEN)
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tree=$("$(dirname "$0")/act-tree.sh" "$work/repo")

echo "act $* ${secret[*]:-} (in $tree, DOCKER_HOST=$DOCKER_HOST)"
set +e
(cd "$tree" && act "$@" ${secret[@]+"${secret[@]}"} --action-offline-mode --container-daemon-socket=- \
	--container-architecture "$arch") 2>&1 |
	tee "$work/act.log"
rc=${PIPESTATUS[0]}
set -e

if [ -z "$expect" ]; then
	exit "$rc"
fi
if [ "$rc" -eq 0 ]; then
	echo "act-run: expected act to fail with \"$expect\", but it passed" >&2
	exit 1
fi
if ! grep -qF -- "$expect" "$work/act.log"; then
	echo "act-run: act failed without \"$expect\" (exit $rc): a different failure" >&2
	exit 1
fi
echo "act-run: ok, act refused as expected: $expect"
