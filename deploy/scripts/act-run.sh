#!/usr/bin/env bash
# Runs the CI workflow under act for `make ci` and friends.
#
#   act-run.sh [--expect-refusal <text>] <act arguments...>
#
# Env: DOCKER_HOST (required: the Podman machine's API socket; the Makefile
# finds it), GITHUB_TOKEN (optional; otherwise `gh auth token` when gh is
# logged in), ACT_CONTAINER_ARCH (optional, e.g. linux/amd64; default: the
# host's architecture).
#
# - act runs in the directory scripts/act-tree.sh prints: this checkout, or,
#   from a git worktree, a clone in a mktemp directory this script creates.
#   That directory is the only thing it ever removes (trap on exit).
# - --action-offline-mode reuses an action already in act's cache instead of
#   re-fetching it for every job: parallel jobs re-fetching one action read
#   it half-written.
# - No --artifact-server-path: act's artifact server binds a LAN address the
#   Podman VM's containers can't use here, so package.yml skips its upload
#   under act (if: !env.ACT), and the release job packages for itself.
# - --container-daemon-socket=- stops act bind-mounting the socket into the
#   jobs: on macOS its path doesn't exist inside the Podman VM, and the jobs
#   don't need a container engine. act ignores host-reaching flags in a
#   project .actrc, so it is passed here.
# - --container-architecture is always set, to the host's architecture (a
#   Podman machine runs the host's). Without it act takes whichever variant
#   of the runner image is already cached, even one of another architecture,
#   and the jobs then run under the VM's qemu emulation: on Apple silicon an
#   amd64 image made helm-docs 1.14.2 (built with Go 1.22) crash with SIGSEGV
#   in docs-check. A fixed flag in .actrc would be wrong on the other
#   architecture, so it is worked out here. ACT_CONTAINER_ARCH overrides it,
#   for a remote DOCKER_HOST or to run amd64 as GitHub's runners do.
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

arch=${ACT_CONTAINER_ARCH:-}
if [ -z "$arch" ]; then
	machine=$(uname -m)
	case $machine in
	arm64 | aarch64) arch=linux/arm64 ;;
	x86_64 | amd64) arch=linux/amd64 ;;
	*)
		echo "act-run: no container architecture for host $machine: set ACT_CONTAINER_ARCH (e.g. linux/amd64)" >&2
		exit 1
		;;
	esac
fi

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
