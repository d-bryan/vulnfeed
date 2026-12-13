#!/usr/bin/env bash
# SessionStart hook, wired in .claude/settings.json.
#
# The container engine is Podman on macOS. kind, Tilt and act need to reach it,
# so this exports into the session's environment (CLAUDE_ENV_FILE):
# - KIND_EXPERIMENTAL_PROVIDER=podman, so a bare `kind` uses Podman;
# - DOCKER_HOST, the running Podman machine's API socket, when DOCKER_HOST is
#   unset (the same lookup as the Makefile's act wrapper: machines are looked
#   up by name because this one is not podman-machine-default).
# Never fails the session: with no env file or no running machine it does less.
set -u
cat >/dev/null # the hook's stdin JSON is not needed

[ -n "${CLAUDE_ENV_FILE:-}" ] || exit 0

{
	echo 'export KIND_EXPERIMENTAL_PROVIDER=podman'
	if [ -z "${DOCKER_HOST:-}" ] && command -v podman >/dev/null 2>&1; then
		m=$(podman machine list --format '{{.Name}} {{.Running}}' 2>/dev/null |
			awk '$2 == "true" { sub(/\*$/, "", $1); print $1; exit }')
		if [ -n "$m" ]; then
			p=$(podman machine inspect "$m" --format '{{.ConnectionInfo.PodmanSocket.Path}}' 2>/dev/null)
		else
			p=$(podman info --format '{{if .Host.RemoteSocket.Exists}}{{.Host.RemoteSocket.Path}}{{end}}' 2>/dev/null)
		fi
		if [ -n "$p" ]; then
			case $p in unix://*) ;; *) p="unix://$p" ;; esac
			echo "export DOCKER_HOST=$p"
		fi
	fi
} >>"$CLAUDE_ENV_FILE"
exit 0
