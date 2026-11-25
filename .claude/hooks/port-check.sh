#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# Before `compose up`, checks that the API's host publish port is free
# (CLAUDE.md: check ports before starting containers). The port is
# VULNFEED_PUBLISH_PORT from the command, else from deploy/.env, else 8080.
# PostgreSQL is never published, so 5432 is not checked; `make e2e` is not
# checked either, because deploy/e2e.sh refuses a busy port itself.
# A port held by the same compose project already running is fine: `up` is
# idempotent.
set -u
. "$(dirname "$0")/lib.sh"

cmd=$(field .tool_input.command)
re='(podman|docker)[ -]compose([[:space:]][^;&|]*)?[[:space:]]up([[:space:]]|$|[;&|])'
[[ $cmd =~ $re ]] || exit 0
command -v lsof >/dev/null 2>&1 || exit 0
cwd=$(field .cwd)
root=$(repo_root "${cwd:-.}")

port=8080
re='VULNFEED_PUBLISH_PORT=([0-9]+)'
if [[ $cmd =~ $re ]]; then
	port=${BASH_REMATCH[1]}
elif [ -n "$root" ] && [ -f "$root/deploy/.env" ]; then
	p=$(sed -n 's/^VULNFEED_PUBLISH_PORT=\([0-9][0-9]*\).*/\1/p' "$root/deploy/.env" | tail -n1)
	[ -z "$p" ] || port=$p
fi

holder=$(lsof -nP -iTCP:"$port" -sTCP:LISTEN -Fc 2>/dev/null | sed -n 's/^c//p' | head -n1)
[ -n "$holder" ] || exit 0

project=vulnfeed-local
re='(-p|--project-name)([[:space:]]+|=)([a-z0-9_-]+)'
if [[ $cmd =~ $re ]]; then project=${BASH_REMATCH[3]}; fi
if command -v podman >/dev/null 2>&1 &&
	podman ps --filter "label=com.docker.compose.project=$project" --format '{{.Names}}' 2>/dev/null | grep -q .; then
	exit 0
fi

block "Port $port is in use by '$holder', so compose cannot publish the API there. Stop that listener, or set VULNFEED_PUBLISH_PORT to a free port. Never stop another project's containers to free it."
