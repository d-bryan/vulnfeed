#!/usr/bin/env bash
# Table-driven tests for the hooks in .claude/hooks. Run with `make hooks-test`.
#
# Each case pipes a JSON input into a hook and checks its exit code and a
# substring of its combined stdout and stderr. Cases that depend on a branch
# or a file build them in a throwaway git repository. bash 3.2 compatible.
set -u

hooks=$(cd "$(dirname "$0")/.." && pwd)
repo=$(cd "$hooks/../.." && pwd)
pass=0
fail=0

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# expect <name> <hook> <want-exit> <want-substring or -> <json>
expect() {
	local name=$1 hook=$2 want=$3 sub=$4 json=$5 out code
	out=$(printf '%s' "$json" | "$hooks/$hook" 2>&1)
	code=$?
	if [ "$code" = "$want" ] && { [ "$sub" = - ] || [[ $out == *"$sub"* ]]; }; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		printf 'FAIL %s: exit %s, want %s\n%s\n\n' "$name" "$code" "$want" "$out" >&2
	fi
}

# bash_in <command> <cwd>: PreToolUse input for the Bash tool.
bash_in() {
	jq -n --arg c "$1" --arg d "$2" \
		'{hook_event_name: "PreToolUse", cwd: $d, tool_name: "Bash", tool_input: {command: $c}}'
}

# file_in <event> <tool> <path>: input for Write or Edit on path.
file_in() {
	jq -n --arg e "$1" --arg t "$2" --arg p "$3" \
		'{hook_event_name: $e, cwd: "/", tool_name: $t, tool_input: {file_path: $p, content: "", old_string: "", new_string: ""}}'
}

# scratch_repo <dir> <branch>: an empty git repository on branch.
scratch_repo() {
	git init -q -b "$2" "$1"
}

# --- cases (one section per hook) ---------------------------------------------

# --- result -------------------------------------------------------------------

printf 'hooks-test: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
