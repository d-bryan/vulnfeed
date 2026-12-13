#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# After an edit to a *.sh file anywhere in this project (or one of its
# worktrees):
#   - shfmt -w formats it, silently, where the repository formats shell with
#     shfmt: deploy/ (its `make shell-lint`) and the root's own scripts
#     (scripts/, .claude/hooks/). Other components' scripts keep their style;
#   - shellcheck -x checks it from its component directory (or the root), so
#     the nearest .shellcheckrc applies, and findings go to Claude (exit 2).
# Each tool that isn't on the PATH is skipped. Scoped by path (MR-ROOT-050).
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
comp=$(component_of "$rel")
dir=$root
srel=$rel
if [ -n "$comp" ]; then
	dir=$root/$comp
	srel=${rel#"$comp"/}
fi

case "$rel" in
deploy/* | scripts/* | .claude/hooks/*)
	if command -v shfmt >/dev/null 2>&1; then
		shfmt -w "$file" >/dev/null 2>&1 || true
	fi
	;;
esac
if command -v shellcheck >/dev/null 2>&1; then
	out=$(cd "$dir" && shellcheck -x "$srel" 2>&1) || block "shellcheck -x $rel:
$out"
fi
exit 0
