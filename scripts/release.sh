#!/usr/bin/env bash
# Starts a release (design section 8, ADR-M009): pushes the tags vX.Y.Z and
# sdk/go/vX.Y.Z of the version in VERSION to origin, both or neither. v* starts
# .github/workflows/release.yml, which builds and publishes everything; Go
# resolves the module in sdk/go/ from the second tag. Run it as `make release`,
# on the owner's machine. Only the owner runs it, never an agent or a workflow.
#
# It pushes nothing, says why and exits 1 unless all of this holds:
#   - the checkout is master, with nothing changed or untracked;
#   - HEAD is origin's master, fetched now;
#   - scripts/version-check.sh passes;
#   - neither tag is on origin;
#   - origin is one repository on github.com, and its check ci-ok passed on
#     this commit. It is asked once; nothing is waited for.
# A question that gets no clear answer (no network, gh not logged in) counts as
# a no, because a published version cannot be taken back.
#
# No local tag is made: the push names the commit itself. Env: GITHUB_REPOSITORY
# (owner/repo) is needed only when origin's URL does not show it, as with an SSH
# host alias. Exit 2 on a usage error. bash 3.2 compatible.
set -euo pipefail

if [ $# -ne 0 ]; then
	echo "usage: release.sh (no arguments: the version is VERSION's)" >&2
	exit 2
fi

here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=version-files.sh
. "$here/version-files.sh"
cd "$version_root"

die() {
	echo "release: $*" >&2
	echo "release: nothing was pushed" >&2
	exit 1
}

command -v git >/dev/null 2>&1 || die "git is not installed"
command -v gh >/dev/null 2>&1 || die "gh is not installed: run mise install -C deploy gh, or install it yourself, then gh auth login"

# The user's configuration may hide untracked files, so ask for them.
changes=$(git status --porcelain --untracked-files=normal) || die "git status failed"
[ -z "$changes" ] || die "the working tree is not clean; commit, move or delete these files first:
$changes"
branch=$(git symbolic-ref --quiet --short HEAD) || die "HEAD is on no branch; run: git switch master"
[ "$branch" = master ] || die "the branch is $branch, not master; run: git switch master"

git fetch --quiet --no-tags origin +refs/heads/master:refs/remotes/origin/master ||
	die "cannot fetch master from origin; check the network and the access to origin"
sha=$(git rev-parse --verify HEAD) || die "HEAD cannot be read"
remote=$(git rev-parse --verify refs/remotes/origin/master) || die "origin/master cannot be read"
if [ "$sha" != "$remote" ]; then
	if git merge-base --is-ancestor "$sha" "$remote"; then
		die "master is behind origin/master; run: git pull --ff-only, and check that the new commits belong in this release"
	elif git merge-base --is-ancestor "$remote" "$sha"; then
		die "master is ahead of origin/master; a release is cut from a merged commit, so merge through a pull request first"
	fi
	die "master and origin/master have diverged; make master equal to origin/master first"
fi

version=$(version_read) || die "VERSION does not hold X.Y.Z"
scripts/version-check.sh || die "version-check failed; fix the findings above in a pull request (make version VERSION=$version)"
tag=v$version
go_tag=sdk/go/v$version

on_origin=$(git ls-remote origin "refs/tags/$tag" "refs/tags/$go_tag") ||
	die "cannot read the tags of origin; check the network and the access to origin"
[ -z "$on_origin" ] || die "origin already has a tag of $version, and a tag is never moved; release the next version (make version VERSION=X.Y.Z):
$on_origin"

# github_repo <url>: owner/repo of a github.com URL, or a non-zero status.
github_repo() {
	local url=${1%/} re='^(git@github\.com:|ssh://git@github\.com/|https://([^/@]*@)?github\.com/)([A-Za-z0-9._-]+/[A-Za-z0-9._-]+)$'
	url=${url%.git}
	[[ $url =~ $re ]] || return 1
	printf '%s' "${BASH_REMATCH[3]}"
}

# ci-ok must be read from the repository the tags go to. The URLs stay out of
# the messages: one may hold a credential.
fetch_url=$(git remote get-url origin) || die "the URL of origin cannot be read"
push_url=$(git remote get-url --push --all origin) || die "the push URL of origin cannot be read"
repo=$(github_repo "$fetch_url") || repo=""
if [ "$push_url" != "$fetch_url" ]; then
	push_repo=$(github_repo "$push_url") || push_repo=""
	[ -n "$push_repo" ] && [ "$push_repo" = "$repo" ] ||
		die "origin pushes to another repository than it fetches from, or to several; check: git remote -v"
fi
if [ -n "${GITHUB_REPOSITORY:-}" ]; then
	[[ $GITHUB_REPOSITORY =~ ^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$ ]] || die "GITHUB_REPOSITORY is not owner/repo"
	[ -z "$repo" ] || [ "$repo" = "$GITHUB_REPOSITORY" ] ||
		die "GITHUB_REPOSITORY is $GITHUB_REPOSITORY, but origin is $repo; unset it"
	repo=$GITHUB_REPOSITORY
fi
[ -n "$repo" ] || die "the URL of origin does not name a github.com repository; set GITHUB_REPOSITORY=owner/repo"

# The latest ci-ok of GitHub Actions (app 15368: a check run of that name from
# another app does not count).
state=$(gh api --hostname github.com "repos/$repo/commits/$sha/check-runs?check_name=ci-ok&filter=latest&app_id=15368" \
	--jq '.check_runs[0] | select(.) | "\(.status) \(.conclusion)"') ||
	die "cannot read ci-ok of $sha from $repo; check the network and gh auth status"
runs="https://github.com/$repo/actions/workflows/ci.yml?query=branch%3Amaster"
case "$state" in
"completed success") ;;
"") die "$sha has no ci-ok yet; wait for ci on master to finish, then run this again: $runs" ;;
*[!a-z_\ ]*) die "unexpected answer for ci-ok of $sha: $state" ;;
completed\ *) die "ci-ok concluded ${state#completed } on $sha; re-run its failed jobs or merge a fix, then run this again: $runs" ;;
*) die "ci-ok is ${state%% *} on $sha; wait for ci on master to finish, then run this again: $runs" ;;
esac

echo "release: $version, commit $sha of $repo:"
git --no-pager log -1 --format='release:   %s (%an, %ad)' --date=short "$sha"
echo "release: pushing the tags $tag and $go_tag to origin"
# With push.followTags set, git would add annotated tags nobody asked for.
GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=push.followTags GIT_CONFIG_VALUE_0=false \
	git push --atomic origin "$sha:refs/tags/$tag" "$sha:refs/tags/$go_tag" || {
		echo "release: the push failed. It is atomic, so origin has both tags or neither; check with: git ls-remote origin 'refs/tags/*$tag'" >&2
		exit 1
	}
echo "release: pushed. Watch https://github.com/$repo/actions/workflows/release.yml, and re-run only failed jobs"
