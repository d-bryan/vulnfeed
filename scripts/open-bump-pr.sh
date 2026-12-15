#!/usr/bin/env bash
# Open the pull request that pins a server or web release in deploy/:
#
#   scripts/open-bump-pr.sh <server|web> <X.Y.Z> <notes-file>
#
# Commits the edits scripts/bump-images.sh (and make -C deploy docs) left in
# the working tree, pushes them to feature/bump-<component>-<X.Y.Z>-<hash> and
# opens a pull request into master with <notes-file> as its body. <hash> is
# the first 8 hex of the diff's hash: a re-run of the same release with the
# same edits finds its branch and pull request and opens no second one, and
# edits made on a newer master get a branch of their own.
#   nothing changed                     "nothing to bump", exit 0
#   the branch exists, a pull request   exit 0
#   the branch exists, no pull request  opens one
# GH_TOKEN (RELEASE_TOKEN: a pull request opened with the workflow token
# starts no CI) reaches git only through a credential helper on the commands
# that talk to origin, never .git/config. No hooks run: the tools that made
# the edits ran in this clone. BUMP_GH=<cmd> replaces gh (tests). Exit 0
# done, 1 failed, 2 usage. bash 3.2 compatible.
set -euo pipefail

usage() {
	echo "usage: open-bump-pr.sh <server|web> <X.Y.Z> <notes-file>" >&2
	exit 2
}
[ $# -eq 3 ] || usage
component=$1 version=$2 notes=$3
case "$component" in
server) title="fix(charts): bump server images to $version" ;;
web) title="fix(charts): bump web image to $version" ;;
*) usage ;;
esac
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || usage
[ -f "$notes" ] || {
	echo "open-bump-pr: no notes file $notes" >&2
	exit 2
}
gh=${BUMP_GH:-gh}

git() { command git -c core.hooksPath=/dev/null "$@"; }
# remote <git args>: a git command that talks to origin, with the token. The
# helper's own shell expands $GH_TOKEN, so it never appears in an argument.
remote() {
	git -c credential.helper= -c "credential.helper=!f() { echo username=x-access-token; echo \"password=\$GH_TOKEN\"; }; f" "$@"
}

git add -A
if git diff --cached --quiet; then
	echo "open-bump-pr: nothing to bump for $component $version"
	exit 0
fi
hash=$(git diff --cached | git hash-object --stdin | cut -c1-8)
branch="feature/bump-$component-$version-$hash"

rc=0
remote ls-remote --exit-code --heads origin "refs/heads/$branch" >/dev/null || rc=$?
case "$rc" in
0)
	open=$($gh pr list --head "$branch" --state open --json number --jq length)
	if [ "$open" != 0 ]; then
		echo "open-bump-pr: $branch and its pull request exist"
		exit 0
	fi
	echo "open-bump-pr: $branch exists without an open pull request"
	;;
2)
	git switch -q -c "$branch"
	git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" \
		commit -q -m "$title"
	remote push -q origin "refs/heads/$branch:refs/heads/$branch"
	echo "open-bump-pr: pushed $branch"
	;;
*)
	echo "open-bump-pr: can't read origin's branches (git ls-remote exit $rc)" >&2
	exit 1
	;;
esac
$gh pr create --base master --head "$branch" --title "$title" --body-file "$notes"
