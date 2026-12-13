#!/usr/bin/env bash
# PreToolUse guard (matcher Write|Edit|MultiEdit|NotebookEdit), wired in
# .claude/settings.json: denies Write/Edit on read-only paths.
#   - docs/obsidian-portfolio-design-system/ (vendored; import from it, never edit)
#
# Monorepo (MR-ROOT-050, MR-DOC-011): the docs repository's guard also denied
# edits to the sibling repositories and to their parent folder. Those are now
# directories of this repository, and cross-component changes are the point of
# the monorepo, so docs work is not blocked from editing other components
# (MR-ROOT-050 DECISION, default applied 2026-12-13).
# Fails closed: any error denies the edit. Covers Claude's file tools only, not Bash.
# Denies via exit 2 + stderr (no JSON), so odd characters in a path can't break the block.
set -uo pipefail

deny() {
	printf '%s\n' "$1" >&2
	exit 2
}
lower() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]'; }

command -v jq >/dev/null || deny "guard-readonly: jq not found, refusing edits until it is installed."
input=$(cat)
f=$(printf '%s' "$input" | jq -r '.tool_input.file_path // .tool_input.notebook_path // empty') ||
	deny "guard-readonly: could not parse hook input."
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
lf=$(lower "$f") # macOS filesystems are case-insensitive by default

case "$lf" in
*/obsidian-portfolio-design-system/*)
	deny "docs/obsidian-portfolio-design-system/ is read-only: import its tokens, fonts and CSS, never copy or edit them."
	;;
esac
exit 0
