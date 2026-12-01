# shellcheck shell=bash
# Helpers shared by the hooks in this directory. Source it; do not run it.
# Written for bash 3.2 (macOS). Hooks find the repo from the edited file or the
# working directory, never from CLAUDE_PROJECT_DIR: that stays at the main
# checkout even when the session works in a .claude/worktrees/ worktree.

HOOK_INPUT=$(cat)

# field JQ: one value from the hook's stdin JSON ("" when absent).
field() {
	printf '%s' "$HOOK_INPUT" | jq -r "$1 // empty" 2>/dev/null
}

# physical PATH: PATH with symlinked directories resolved (/var -> /private/var
# on macOS), so it can be compared with git's top level, which is resolved.
physical() {
	local d
	d=$(cd "$(dirname "$1")" 2>/dev/null && pwd -P) || {
		printf '%s' "$1"
		return
	}
	printf '%s/%s' "$d" "$(basename "$1")"
}

# repo_of PATH: the git top level that contains PATH ("" outside a repo).
repo_of() {
	local d=$1
	[ -d "$d" ] || d=$(dirname "$d")
	git -C "$d" rev-parse --show-toplevel 2>/dev/null
}

# block MESSAGE: report MESSAGE to Claude and stop (exit 2).
block() {
	printf '%s\n' "$*" >&2
	exit 2
}
