#!/usr/bin/env bash
# Commit what `make -C docs sync` changes (DEV-10, DEV-45), for the release
# jobs in release.yml: a docs sync must follow the commit that changed its
# sources (the synced data names the last commit of those paths), so it is a
# commit of its own, after the bump commit or after new release tags.
#
#   scripts/docs-sync-commit.sh <commit subject>
#
# Commits only docs/, and fails if the sync changed anything outside it or the
# tree had uncommitted changes before. Prints "nothing to commit" when the sync
# changed nothing. DOCS_SYNC=<cmd> replaces `make -C docs sync` (tests).
# bash 3.2 compatible.
set -euo pipefail

[ $# -eq 1 ] && [ -n "$1" ] || {
	echo "usage: docs-sync-commit.sh <commit subject>" >&2
	exit 2
}
subject=$1
cd "$(cd "$(dirname "$0")/.." && pwd)"

if [ -n "$(git status --porcelain)" ]; then
	echo "docs-sync-commit: the tree has uncommitted changes; commit them first (the sync must follow their commit)" >&2
	exit 1
fi
${DOCS_SYNC:-make -C docs sync}
outside=$(git status --porcelain -- . ':(exclude)docs')
if [ -n "$outside" ]; then
	echo "docs-sync-commit: the sync changed files outside docs/:" >&2
	printf '%s\n' "$outside" >&2
	exit 1
fi
if [ -z "$(git status --porcelain -- docs)" ]; then
	echo "docs-sync-commit: nothing to commit"
	exit 0
fi
git add -A docs
git commit -q -m "$subject"
echo "docs-sync-commit: $(git log -1 --format='%h %s')"
