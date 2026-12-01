#!/usr/bin/env bash
# Tests for scripts/act-tree.sh in a throwaway repo with a worktree.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../act-tree.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

check() { # check <description> <condition...>
	local desc=$1
	shift
	if "$@"; then
		echo "ok   $desc"
	else
		echo "FAIL $desc"
		fail=1
	fi
}

repo="$tmp/repo"
git init -q "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
printf 'ignored.txt\n' >"$repo/.gitignore"
printf 'old\n' >"$repo/tracked.txt"
printf 'gone\n' >"$repo/deleted.txt"
git -C "$repo" add -A
git -C "$repo" commit -qm init
git -C "$repo" worktree add -q -b feature "$tmp/wt"

# A checkout whose .git is a directory: act can use it as it is.
out=$(cd "$repo" && bash "$script")
check "a normal checkout prints itself" [ "$out" = "$(cd "$repo" && pwd -P)" ]

# A worktree, with uncommitted changes of every kind.
wt="$tmp/wt"
printf 'new\n' >"$wt/tracked.txt"
printf 'untracked\n' >"$wt/untracked.txt"
printf 'ignored\n' >"$wt/ignored.txt"
rm "$wt/deleted.txt"
tree=$(cd "$wt" && bash "$script")
rc=$?
check "a worktree gets a copy (exit 0, another directory)" [ "$rc" -eq 0 ] && [ -n "$tree" ] && [ "$tree" != "$wt" ]
check "the copy has a real .git directory" [ -d "$tree/.git" ]
check "git works in the copy, at the worktree's commit" \
	[ "$(git -C "$tree" rev-parse HEAD 2>/dev/null)" = "$(git -C "$wt" rev-parse HEAD)" ]
check "uncommitted edits are copied" grep -qx new "$tree/tracked.txt"
check "untracked files are copied" [ -f "$tree/untracked.txt" ]
check "ignored files are not copied" [ ! -e "$tree/ignored.txt" ]
check "files deleted in the worktree are gone" [ ! -e "$tree/deleted.txt" ]
check "the copy can add a worktree of its own (hooks-test does)" \
	git -C "$tree" worktree add -q --detach "$tmp/wt2" HEAD
rm -rf "$tree"

exit $fail
