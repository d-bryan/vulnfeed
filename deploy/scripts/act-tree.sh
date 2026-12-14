#!/usr/bin/env bash
# Prints the directory act should run the CI workflow in.
#
#   act-tree.sh <dest>
#
# act copies the working directory (the repository root) into its job containers. In a normal
# checkout .git is a directory and travels with it, so this prints the
# checkout itself and creates nothing. In a git worktree (.claude/worktrees/)
# .git is a file pointing outside the copy, and every git command in the jobs
# would fail. Then it builds a clone at <dest> (which must not exist yet), at
# the same commit and with the worktree's index, lays the working tree over it
# (uncommitted edits and untracked files, minus ignored and deleted ones, as
# act would see them in a checkout) and prints <dest>.
#
# It never removes anything: scripts/act-run.sh owns <dest>'s parent, a
# mktemp directory it removes itself.
set -euo pipefail

dest=${1:?usage: act-tree.sh <dest>}
top=$(git rev-parse --show-toplevel)
if [ -d "$top/.git" ]; then
	echo "$top"
	exit 0
fi
if [ -e "$dest" ]; then
	echo "act-tree: $dest already exists" >&2
	exit 1
fi

git clone -q --no-checkout "$(git rev-parse --path-format=absolute --git-common-dir)" "$dest"
git -C "$dest" checkout -q --detach "$(git -C "$top" rev-parse HEAD)"
# The worktree's index, so staged files count as tracked (git ls-files).
cp "$(git -C "$top" rev-parse --path-format=absolute --git-path index)" "$dest/.git/index"

# Tracked files as they are now, plus untracked ones that aren't ignored.
(cd "$top" && git ls-files -z --cached --others --exclude-standard |
	while IFS= read -r -d '' f; do
		if [ -e "$f" ]; then printf '%s\0' "$f"; fi
	done | tar --null -T - -cf -) | tar -xf - -C "$dest"

# Files deleted in the working tree.
(cd "$top" && git ls-files -z --deleted) | (cd "$dest" && xargs -0 rm -f --)
git -C "$dest" update-index -q --refresh >/dev/null || true

echo "$dest"
