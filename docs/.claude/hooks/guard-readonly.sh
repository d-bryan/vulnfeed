#!/usr/bin/env bash
# PreToolUse guard: deny Write/Edit on read-only paths.
#   - obsidian-portfolio-design-system/ (vendored; import from it, never edit)
#   - sibling source repos under vf/: vulnfeed, vulnfeed-sdk, vulnfeed-client, vulnfeed-charts
#   - files directly in vf/ itself
# vf/ is found two levels up from git's common dir (works from worktrees); VF_ROOT overrides.
# Fails closed: any error denies the edit. Covers Claude's file tools only, not Bash.
set -uo pipefail

deny() {
  printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"%s"}}\n' "$1"
  exit 0
}
lower() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]'; }

command -v jq >/dev/null || deny "guard-readonly: jq not found, refusing edits until it is installed."
input=$(cat)
f=$(printf '%s' "$input" | jq -r '.tool_input.file_path // .tool_input.notebook_path // empty') \
  || deny "guard-readonly: could not parse hook input."
[ -z "$f" ] && exit 0
case "$f" in /*) ;; *) f="${CLAUDE_PROJECT_DIR:-$PWD}/$f" ;; esac

# Canonicalise: resolve the nearest existing ancestor (symlinks, ..), then append the rest.
rest=""
p="$f"
while [ ! -d "$p" ]; do
  rest="/$(basename "$p")$rest"
  p=$(dirname "$p")
done
case "$rest/" in */../*) deny "guard-readonly: path has unresolvable '..' segments: $f" ;; esac
base=$(cd "$p" && pwd -P) || deny "guard-readonly: cannot resolve $p"
f="${base%/}$rest"
lf=$(lower "$f")   # macOS filesystems are case-insensitive by default

case "$lf" in
  */obsidian-portfolio-design-system/*)
    deny "obsidian-portfolio-design-system/ is read-only: import its tokens, fonts and CSS, never copy or edit them." ;;
esac

if [ -n "${VF_ROOT:-}" ]; then
  vf=$(cd "$VF_ROOT" && pwd -P) || deny "guard-readonly: VF_ROOT=$VF_ROOT does not resolve."
else
  common=$(git -C "${CLAUDE_PROJECT_DIR:-$PWD}" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) \
    || deny "guard-readonly: cannot locate the git repo to find vf/; set VF_ROOT."
  vf=$(cd "$(dirname "$common")/.." && pwd -P) || deny "guard-readonly: cannot resolve vf/."
fi
lvf=$(lower "$vf")

[ "$(dirname "$lf")" = "$lvf" ] && deny "vf/ itself gets no files."
for repo in vulnfeed vulnfeed-sdk vulnfeed-client vulnfeed-charts; do
  case "$lf" in
    "$lvf/$repo/"*|"$lvf/$repo")
      deny "$repo is a read-only source repo from vulnfeed-docs. Change it through its own repo and flow, then re-run sync here." ;;
  esac
done
exit 0
