#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# "Pin everything" (CLAUDE.md): after an edit to a workflow, a kind config or a
# values file, runs the repo's own scripts/pin-check.sh on that file, the same
# check CI runs (make repo-check), and reports what it finds to Claude (exit 2).
# Does nothing until scripts/pin-check.sh exists (plan Task 6), and only runs
# it from this project or its worktrees, never from another repo's files.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field '.tool_response.filePath // .tool_input.file_path')
[ -n "$file" ] && [ -f "$file" ] || exit 0
file=$(physical "$file")
root=$(repo_of "$file")
[ -n "$root" ] && same_project "$root" && [ -x "$root/scripts/pin-check.sh" ] || exit 0

rel=${file#"$root"/}
case "$rel" in
.github/workflows/*.yml | .github/workflows/*.yaml) ;;
kind/*.yml | kind/*.yaml) ;;
values/*.yml | values/*.yaml) ;; # in a case pattern * also matches /
charts/*/values*.yml | charts/*/values*.yaml) ;;
*) exit 0 ;;
esac

if ! out=$(cd "$root" && scripts/pin-check.sh "$rel" 2>&1); then
	block "$rel is not fully pinned (CLAUDE.md: actions by SHA, images by digest, no latest; localhost/ images are exempt):
$out"
fi
exit 0
