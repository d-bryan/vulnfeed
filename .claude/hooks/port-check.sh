#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# Before `compose up`, checks that the API's host publish port is free
# (CLAUDE.md: check ports before starting containers). The port is
# VULNFEED_PUBLISH_PORT from the command, else from server/deploy/.env, else
# 8080; for the vulnfeed-test project (-p vulnfeed-test or -f
# [server/]deploy/tests/compose.yaml), VULNFEED_TEST_PORT from the command,
# else 18080, which its override publishes instead. In the monorepo the
# server's compose files live under server/ (MR-ROOT-050).
# PostgreSQL is never published, so 5432 is not checked; `make e2e` is not
# checked either, because deploy/e2e.sh refuses a busy port itself, nor is
# deploy/tests/full-ingest.sh, for the same reason.
# A port the same compose project's running containers publish is fine: `up`
# is idempotent. Another listener on the port blocks, whether or not the
# project is running.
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
re_test='((-p|--project-name)([[:space:]]+|=)vulnfeed-test([[:space:]]|$|[;&|])|-f[[:space:]]+(server/)?deploy/tests/compose\.yaml)'
re_test_port='VULNFEED_TEST_PORT=([0-9]+)'
if [[ $cmd =~ $re_test ]]; then
	port=18080
	if [[ $cmd =~ $re_test_port ]]; then port=${BASH_REMATCH[1]}; fi
elif [[ $cmd =~ $re ]]; then
	port=${BASH_REMATCH[1]}
elif [ -n "$root" ] && [ -f "$root/server/deploy/.env" ]; then
	p=$(sed -n 's/^VULNFEED_PUBLISH_PORT=\([0-9][0-9]*\).*/\1/p' "$root/server/deploy/.env" | tail -n1)
	[ -z "$p" ] || port=$p
fi

holder=$(lsof -nP -iTCP:"$port" -sTCP:LISTEN -Fc 2>/dev/null | sed -n 's/^c//p' | head -n1)
[ -n "$holder" ] || exit 0

project=vulnfeed-local
if [[ $cmd =~ $re_test ]]; then project=vulnfeed-test; fi
re='(-p|--project-name)([[:space:]]+|=)([a-z0-9_-]+)'
if [[ $cmd =~ $re ]]; then project=${BASH_REMATCH[3]}; fi
# Only the project's own published port is exempt: one of its running
# containers must publish this host port (Ports reads like
# 127.0.0.1:8080->8080/tcp). The project merely running is not enough, or
# any other listener would pass while it is up.
if command -v podman >/dev/null 2>&1 &&
	podman ps --filter "label=com.docker.compose.project=$project" --format '{{.Ports}}' 2>/dev/null |
	tr ',' '\n' | grep -qF ":$port->"; then
	exit 0
fi

block "Port $port is in use by '$holder', so compose cannot publish the API there. Stop that listener, or set VULNFEED_PUBLISH_PORT to a free port. Never stop another project's containers to free it."
