#!/usr/bin/env bash
# Prints the directory `make ci` should run act in.
#
# act copies the working directory into its job containers. In a normal
# checkout .git is a directory and travels with it, so this prints the
# checkout itself. In a git worktree (.claude/worktrees/) .git is a file
# pointing outside the copy, and every git command in the jobs would fail.
# Then this builds a temporary clone at the same commit, lays the working
# tree over it (uncommitted edits and untracked files, minus ignored and
# deleted ones, as act would see them in a checkout) and prints its path.
# The caller removes it.
set -euo pipefail

top=$(git rev-parse --show-toplevel)
if [ -d "$top/.git" ]; then
	echo "$top"
	exit 0
fi

dest=$(mktemp -d)/repo
git clone -q --no-checkout "$(git rev-parse --path-format=absolute --git-common-dir)" "$dest"
git -C "$dest" checkout -q --detach "$(git -C "$top" rev-parse HEAD)"

# Tracked files as they are now, plus untracked ones that aren't ignored.
(cd "$top" && git ls-files -z --cached --others --exclude-standard |
	while IFS= read -r -d '' f; do
		[ -e "$f" ] && printf '%s\0' "$f"
	done | tar --null -T - -cf -) | tar -xf - -C "$dest"

# Files deleted in the working tree.
(cd "$top" && git ls-files -z --deleted) | (cd "$dest" && xargs -0 rm -f --)

echo "$dest"
