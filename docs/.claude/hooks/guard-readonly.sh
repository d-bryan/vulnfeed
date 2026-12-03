#!/usr/bin/env bash
# PreToolUse guard: deny Write/Edit on read-only paths.
#   - obsidian-portfolio-design-system/ (vendored; import from it, never edit)
#   - sibling source repos under vf/: vulnfeed, vulnfeed-sdk, vulnfeed-client, vulnfeed-charts
# vf/ is found two levels up from git's common dir (works from worktrees); VF_ROOT overrides.
set -euo pipefail

f=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty')
[ -z "$f" ] && exit 0

# Resolve the parent dir if it exists, so ../ and symlinks can't sneak past.
d=$(dirname "$f")
if [ -d "$d" ]; then f="$(cd "$d" && pwd -P)/$(basename "$f")"; fi

deny() {
  jq -n --arg r "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$r}}'
  exit 0
}

case "$f" in
  */obsidian-portfolio-design-system/*)
    deny "obsidian-portfolio-design-system/ is read-only: import its tokens, fonts and CSS, never copy or edit them." ;;
esac

if [ -n "${VF_ROOT:-}" ]; then
  vf=$(cd "$VF_ROOT" && pwd -P)
else
  common=$(git -C "${CLAUDE_PROJECT_DIR:-.}" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || exit 0
  vf=$(cd "$(dirname "$common")/.." && pwd -P)
fi

for repo in vulnfeed vulnfeed-sdk vulnfeed-client vulnfeed-charts; do
  case "$f" in
    "$vf/$repo/"*)
      deny "$repo is a read-only source repo from vulnfeed-docs. Change it through its own repo and flow, then re-run sync here." ;;
  esac
done
exit 0
