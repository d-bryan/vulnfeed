#!/usr/bin/env bash
# SessionStart hook (matcher startup|resume|clear|compact), wired in
# .claude/settings.json.
#
# 1. Testcontainers on rootless Podman: when DOCKER_HOST is unset and a
#    Podman machine socket exists, appends DOCKER_HOST and
#    TESTCONTAINERS_RYUK_DISABLED=true to $CLAUDE_ENV_FILE, so ad-hoc
#    `go test -tags integration` works in this session's shell (the Makefile
#    already finds the socket for make targets; same lookup as its
#    PODMAN_SOCKET).
# 2. Prints a short status, which Claude receives as context: the branch,
#    OpenSpec changes in flight, and locked worktrees with their reasons.
set -u
. "$(dirname "$0")/lib.sh"

cwd=$(field .cwd)
root=$(repo_root "${cwd:-.}")
[ -n "$root" ] || exit 0

env_note=""
if [ -z "${DOCKER_HOST:-}" ] && [ -n "${CLAUDE_ENV_FILE:-}" ] && command -v podman >/dev/null 2>&1; then
	machine=$(podman machine list --format '{{.Name}}' 2>/dev/null | head -n1 | tr -d '*')
	sock=""
	[ -z "$machine" ] || sock=$(podman machine inspect "$machine" --format '{{.ConnectionInfo.PodmanSocket.Path}}' 2>/dev/null)
	if [ -n "$sock" ]; then
		printf 'export DOCKER_HOST=unix://%s\nexport TESTCONTAINERS_RYUK_DISABLED=true\n' "$sock" >>"$CLAUDE_ENV_FILE"
		env_note="Testcontainers: DOCKER_HOST is set to the Podman machine socket and Ryuk is disabled for this session's shell."
	fi
fi

changes=none
if command -v openspec >/dev/null 2>&1; then
	c=$(cd "$root" && openspec list --json 2>/dev/null |
		jq -r '[.changes[] | "\(.name) (\(.completedTasks // 0)/\(.totalTasks // 0) tasks)"] | join(", ")' 2>/dev/null)
	[ -z "$c" ] || changes=$c
fi

locked=$(git -C "$root" worktree list --porcelain 2>/dev/null | awk '
	/^worktree / { n = split($2, p, "/"); name = p[n] }
	/^locked/ { r = substr($0, 8); out = out (out ? "; " : "") name (r ? " (" r ")" : "") }
	END { print out }')

printf 'vulnfeed session status\n'
printf 'Branch: %s in %s\n' "$(branch_of "$root")" "$root"
printf 'OpenSpec changes in flight: %s\n' "$changes"
printf 'Locked worktrees: %s\n' "${locked:-none}"
[ -z "$env_note" ] || printf '%s\n' "$env_note"
exit 0
