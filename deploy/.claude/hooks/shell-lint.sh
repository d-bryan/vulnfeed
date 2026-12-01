#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# After an edit to a *.sh file in this project (or one of its worktrees):
#   - shfmt -w formats it, silently;
#   - shellcheck -x checks it, and findings go to Claude (exit 2).
# The same tools and settings as `make shell-lint`. The upstream copy
# charts/vulnfeed/files/10-roles.sh is left alone (never hand-edited), and
# each tool that isn't on the PATH is skipped.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field '.tool_response.filePath // .tool_input.file_path')
[ -n "$file" ] && [ -f "$file" ] || exit 0
case "$file" in
*.sh) ;;
*) exit 0 ;;
esac
file=$(physical "$file")
root=$(repo_of "$file")
[ -n "$root" ] && same_project "$root" || exit 0
rel=${file#"$root"/}
[ "$rel" = charts/vulnfeed/files/10-roles.sh ] && exit 0

if command -v shfmt >/dev/null 2>&1; then
	shfmt -w "$file" >/dev/null 2>&1 || true
fi
if command -v shellcheck >/dev/null 2>&1; then
	out=$(cd "$root" && shellcheck -x "$rel" 2>&1) || block "shellcheck -x $rel:
$out"
fi
exit 0
