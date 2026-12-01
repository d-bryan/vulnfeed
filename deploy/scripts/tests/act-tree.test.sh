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
printf 'last\n' >"$repo/zzz-last.txt"
git -C "$repo" add -A
git -C "$repo" commit -qm init
git -C "$repo" worktree add -q -b feature "$tmp/wt"

# A checkout whose .git is a directory: act can use it as it is, and nothing
# is created.
out=$(cd "$repo" && bash "$script" "$tmp/unused")
check "a normal checkout prints itself" [ "$out" = "$(cd "$repo" && pwd -P)" ]
check "a normal checkout creates nothing" [ ! -e "$tmp/unused" ]

# A worktree, with uncommitted changes of every kind. zzz-last.txt sorts last
# among the listed files, and deleting it once made the script exit 1.
wt="$tmp/wt"
printf 'new\n' >"$wt/tracked.txt"
printf 'untracked\n' >"$wt/untracked.txt"
printf 'ignored\n' >"$wt/ignored.txt"
printf 'staged\n' >"$wt/staged.txt"
git -C "$wt" add staged.txt
rm "$wt/deleted.txt" "$wt/zzz-last.txt"
dest="$tmp/copy/repo"
mkdir -p "$tmp/copy"
tree=$(cd "$wt" && bash "$script" "$dest")
rc=$?
check "a worktree gets a copy at the destination (exit 0)" [ "$rc" -eq 0 ] && check "  … and prints it" [ "$tree" = "$dest" ]
check "the copy has a real .git directory" [ -d "$dest/.git" ]
check "git works in the copy, at the worktree's commit" \
	[ "$(git -C "$dest" rev-parse HEAD 2>/dev/null)" = "$(git -C "$wt" rev-parse HEAD)" ]
check "uncommitted edits are copied" grep -qx new "$dest/tracked.txt"
check "untracked files are copied" [ -f "$dest/untracked.txt" ]
check "ignored files are not copied" [ ! -e "$dest/ignored.txt" ]
check "files deleted in the worktree are gone, the last-listed one too" \
	[ ! -e "$dest/deleted.txt" ] && check "  … zzz-last.txt" [ ! -e "$dest/zzz-last.txt" ]
check "the worktree's index comes along (a staged file is tracked)" \
	[ "$(git -C "$dest" ls-files staged.txt)" = staged.txt ]
check "the copy can add a worktree of its own (hooks-test does)" \
	git -C "$dest" worktree add -q --detach "$tmp/wt2" HEAD

# The destination must be new: the script never writes into or over an
# existing directory.
mkdir -p "$tmp/existing"
(cd "$wt" && bash "$script" "$tmp/existing") >/dev/null 2>&1
check "an existing destination is refused" [ $? -ne 0 ]

exit $fail
