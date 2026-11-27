#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# Formats an edited .go file with gofumpt and goimports through
# `golangci-lint fmt`, at the version pinned in tools/golangci-lint/go.mod (the one
# `make lint` and CI use). Runs from the file's own repository, so edits in
# a worktree use that worktree's .golangci.yml and tools/golangci-lint/go.mod. Silent:
# a file that does not parse yet is left for the compiler to report.
# Only files in this project (main checkout or its worktrees) are formatted:
# `go tool` builds and runs what tools/golangci-lint/go.mod names, so another checkout's
# tools/golangci-lint/go.mod is never run.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field '.tool_response.filePath // .tool_input.file_path')
case "$file" in *.go) ;; *) exit 0 ;; esac
[ -f "$file" ] || exit 0
in_project "$file" || exit 0
root=$(repo_root "$file")
[ -n "$root" ] && [ -f "$root/tools/golangci-lint/go.mod" ] || exit 0
cd "$root" && go tool -modfile=tools/golangci-lint/go.mod golangci-lint fmt "$file" >/dev/null 2>&1
exit 0
