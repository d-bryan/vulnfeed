#!/usr/bin/env bash
# Prints the Docker-API socket of the running Podman machine, as
# unix://<path>, or nothing when no machine is running. Tilt's builds go
# through it (DOCKER_HOST). Machines are looked up by name, since the running
# one is not always podman-machine-default; without a machine (Linux), it
# falls back to Podman's own socket when that exists.
set -euo pipefail

command -v podman >/dev/null 2>&1 || exit 0

machine=$(podman machine list --format '{{.Name}} {{.Running}}' 2>/dev/null |
	awk '$2 == "true" { sub(/\*$/, "", $1); print $1; exit }')
if [ -n "$machine" ]; then
	path=$(podman machine inspect "$machine" --format '{{.ConnectionInfo.PodmanSocket.Path}}' 2>/dev/null || true)
else
	path=$(podman info --format '{{if .Host.RemoteSocket.Exists}}{{.Host.RemoteSocket.Path}}{{end}}' 2>/dev/null || true)
fi
[ -n "$path" ] || exit 0
case $path in
unix://*) echo "$path" ;;
*) echo "unix://$path" ;;
esac
