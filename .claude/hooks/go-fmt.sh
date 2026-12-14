#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# Formats an edited .go file with gofumpt and goimports through
# `golangci-lint fmt`, at the version and with the config of the Go module the
# file belongs to (MR-ROOT-050: scoped by path, one module each):
# - server/**/*.go: from server/, with server/tools/golangci-lint/go.mod and
#   server/.golangci.yml (the ones `make -C server lint` and CI use);
# - sdk/tools/sdktool/**/*.go: from that module, with
#   sdk/tools/golangci-lint/go.mod and its .golangci.yml.
# Every other file is left alone (generated SDK code is never formatted here).
# Runs from the file's own repository, so edits in a worktree use that
# worktree's config. Silent: a file that does not parse yet is left for the
# compiler to report. Only files in this project (main checkout or its
# worktrees) are formatted: `go tool` builds and runs what the modfile names,
# so another checkout's modfile is never run.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field '.tool_response.filePath // .tool_input.file_path')
case "$file" in *.go) ;; *) exit 0 ;; esac
[ -f "$file" ] || exit 0
in_project "$file" || exit 0
root=$(repo_root "$file")
[ -n "$root" ] || exit 0
rel=$(rel_path "$file")

case "$rel" in
server/*)
	dir=server
	modfile=tools/golangci-lint/go.mod
	;;
sdk/tools/sdktool/*)
	dir=sdk/tools/sdktool
	modfile=../golangci-lint/go.mod
	;;
*) exit 0 ;;
esac
[ -f "$root/$dir/$modfile" ] || exit 0
cd "$root/$dir" && go tool -modfile="$modfile" golangci-lint fmt "$file" >/dev/null 2>&1
exit 0
