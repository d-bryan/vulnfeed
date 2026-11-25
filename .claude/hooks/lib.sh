# shellcheck shell=bash
# Shared helpers for the hooks in .claude/hooks. Each hook sources this file
# first; it reads the hook's JSON input from stdin once.
#
# Hooks run with bash 3.2 on macOS: no associative arrays, mapfile or ${x,,}.
# CLAUDE_PROJECT_DIR stays at the main checkout even when Claude works in a
# worktree, so hooks locate the repository from the input (cwd or the file
# path), never from CLAUDE_PROJECT_DIR.

HOOK_INPUT=$(cat)

# field <jq path>: a string from the input, empty when absent.
field() { printf '%s' "$HOOK_INPUT" | jq -r "$1 // empty" 2>/dev/null; }

# nearest_dir <path>: the path itself if it is a directory, else its nearest
# existing ancestor (a file about to be written may not exist yet).
nearest_dir() {
	local d=$1
	[ -d "$d" ] || d=$(dirname "$d")
	while [ ! -d "$d" ]; do d=$(dirname "$d"); done
	printf '%s' "$d"
}

# rel_path <file>: the file's path relative to its repository root, empty
# outside a repository. Uses git's prefix rather than comparing absolute
# paths, so symlinked temp dirs (/var vs /private/var) do not matter.
rel_path() {
	local p=$1 rest d prefix
	d=$(dirname "$p")
	rest=$(basename "$p")
	while [ ! -d "$d" ]; do
		rest="$(basename "$d")/$rest"
		d=$(dirname "$d")
	done
	prefix=$(git -C "$d" rev-parse --show-prefix 2>/dev/null) || return 0
	printf '%s%s' "$prefix" "$rest"
}

# repo_root <path>: the top of the repository holding path.
repo_root() { git -C "$(nearest_dir "$1")" rev-parse --show-toplevel 2>/dev/null; }

# branch_of <path>: the branch checked out where path lives.
branch_of() { git -C "$(nearest_dir "$1")" branch --show-current 2>/dev/null; }

# block <message>: refuse the tool call (PreToolUse) or report to Claude
# (PostToolUse). Exit 2 sends stderr to Claude.
block() {
	printf '%s\n' "$*" >&2
	exit 2
}

# context <event> <text>: allow, adding text to Claude's context.
context() {
	jq -n --arg e "$1" --arg c "$2" '{hookSpecificOutput: {hookEventName: $e, additionalContext: $c}}'
	exit 0
}
