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

# norm_path <path>: resolve "." and ".." segments lexically (a/x/../b -> a/b).
norm_path() {
	local IFS=/ part out=
	set -f
	for part in $1; do
		case $part in
		'' | .) ;;
		..) case $out in */*) out=${out%/*} ;; *) out= ;; esac ;;
		*) out=${out:+$out/}$part ;;
		esac
	done
	set +f
	printf '%s' "$out"
}

# lower <text>: lower case. Matching is case-insensitive because macOS
# filesystems are, so API/OpenAPI.yaml is the same file as api/openapi.yaml.
lower() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]'; }

# rel_path <file>: the file's path relative to its repository root, with
# "." and ".." resolved; empty outside a repository. Uses git's prefix of the
# nearest existing directory rather than comparing absolute paths, so
# symlinked temp dirs (/var vs /private/var) do not matter, and segments
# through directories that do not exist yet are resolved lexically.
rel_path() {
	local p=$1 rest d prefix
	d=$(dirname "$p")
	rest=$(basename "$p")
	while [ ! -d "$d" ]; do
		rest="$(basename "$d")/$rest"
		d=$(dirname "$d")
	done
	prefix=$(git -C "$d" rev-parse --show-prefix 2>/dev/null) || return 0
	norm_path "$prefix$rest"
}

# repo_root <path>: the top of the repository holding path.
repo_root() { git -C "$(nearest_dir "$1")" rev-parse --show-toplevel 2>/dev/null; }

# in_project <path>: true when path lives in this project, meaning the
# repository at CLAUDE_PROJECT_DIR or one of its worktrees (same git common
# dir). Hooks that run repository code (go tool) must check it, so an edit in
# some other checkout never runs that checkout's tools.
in_project() {
	local mine theirs
	[ -n "${CLAUDE_PROJECT_DIR:-}" ] || return 1
	mine=$(git -C "$CLAUDE_PROJECT_DIR" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || return 1
	theirs=$(git -C "$(nearest_dir "$1")" rev-parse --path-format=absolute --git-common-dir 2>/dev/null) || return 1
	[ "$mine" = "$theirs" ]
}

# branch_of <path>: the branch checked out where path lives.
branch_of() { git -C "$(nearest_dir "$1")" branch --show-current 2>/dev/null; }

# segments <command>: the command split into simple commands, one per line:
# at ; & | and newlines, and at ( ) ` { } so that a command substitution or
# group is a segment of its own.
segments() { printf '%s\n' "$1" | tr ';&|()`{}' '\n\n\n\n\n\n\n\n'; }

# ours_name <name>: true for a container, pod or network of this
# repository's compose projects (vulnfeed-local, vulnfeed-e2e,
# vulnfeed-test): the whole name is the project name, - or _, and a plain
# rest, as compose names them (vulnfeed-e2e-postgres-1, vulnfeed-e2e_default).
# A name with a shell expansion or quoting character anywhere ($, `, \, *,
# ?, [, {, ~, quotes) never matches. Input is lower case.
ours_name() { [[ $1 =~ ^vulnfeed-(local|e2e|test)[-_][a-z0-9_.-]+$ ]]; }

# ours_args <args>: true when the arguments of a stop, kill or remove name
# at least one resource and every one is ours_name. Flags are skipped, with
# the value of -t/--time/--timeout and -s/--signal; a flag or value with any
# character outside [a-z0-9=._:-] fails, as do flags that select resources by
# other means (-a/--all, -l/--latest, --filter, --cidfile, --pod-id-file,
# --depend). Redirections are dropped first.
ours_args() {
	local args tok n=0 skip=0 ok=0
	args=$(printf '%s' "$1" | sed -E 's/[0-9]*[<>]+[[:space:]]*[^[:space:]]*//g')
	set -f
	for tok in $args; do
		if [ "$skip" = 1 ]; then
			skip=0
			[[ $tok =~ ^[a-z0-9]+$ ]] && continue
			ok=1
			break
		fi
		case $tok in
		-*)
			if ! [[ $tok =~ ^-[-a-z0-9=._:]*$ ]]; then
				ok=1
				break
			fi
			case $tok in
			--all | --latest | --filter | --filter=* | --cidfile | --cidfile=* | --pod-id-file | --pod-id-file=* | --depend | --depend=*)
				ok=1
				break
				;;
			--time | --timeout | --signal) skip=1 ;;
			--*) ;;
			*)
				case $tok in *a* | *l*)
					ok=1
					break
					;;
				esac
				case $tok in *t | *s) skip=1 ;; esac
				;;
			esac
			;;
		*)
			if ! ours_name "$tok"; then
				ok=1
				break
			fi
			n=$((n + 1))
			;;
		esac
	done
	set +f
	[ "$ok" = 0 ] && [ "$n" -gt 0 ]
}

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
