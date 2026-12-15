#!/usr/bin/env bash
# Tests for scripts/release.sh, which pushes the two tags of a release. They
# can reach neither the real repository nor GitHub, also when a stub is
# missing:
#   - each case is a throwaway repository whose origin is a local bare one;
#   - PATH holds only a directory of this test: the stubs of git and gh and
#     links to the plain tools the script needs, so without a stub there is no
#     git or gh at all;
#   - the git stub logs any command with the word push and never runs it. For
#     everything else it runs git with only the file protocol allowed;
#   - the environment is emptied (env -i): no token, no gh login, no git
#     configuration of the user.
# Origin gets its commits by fetching and its tags by update-ref, so the test
# pushes nothing either. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# A GIT_DIR of the caller (a git hook) would point every git here elsewhere.
# shellcheck disable=SC2046 # a list of variable names
unset $(git rev-parse --local-env-vars)
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_ALLOW_PROTOCOL=file

real_git=$(command -v git)
real_jq=$(command -v jq) || {
	echo "FAIL jq is not installed (the gh stub applies the script's query with it)"
	exit 1
}

stubs=$tmp/stubs
mkdir -p "$stubs" "$tmp/home"
for tool in bash dirname sed tr grep awk cat; do
	ln -s "$(command -v "$tool")" "$stubs/$tool"
done

# git: push is logged with the push.followTags it would have seen.
cat >"$stubs/git" <<EOF
#!/bin/bash
for a in "\$@"; do
	if [ "\$a" = push ]; then
		echo "\$*" >>"$tmp/push.log"
		"$real_git" config --get push.followTags >>"$tmp/follow.log"
		exit "\${STUB_PUSH_RC:-0}"
	fi
done
if [ "\$1" = remote ] && [ "\$2" = get-url ]; then
	case "\$*" in
	*--push*) printf '%s\n' "\${STUB_PUSH_URL:-\$STUB_URL}" ;;
	*) printf '%s\n' "\$STUB_URL" ;;
	esac
	exit 0
fi
[ "\$1" = "\${STUB_GIT_FAILS:-}" ] && exit 128
exec "$real_git" "\$@"
EOF

# gh: answers with STUB_CHECK_RUNS, through the script's own --jq expression.
cat >"$stubs/gh" <<EOF
#!/bin/bash
echo "\$*" >>"$tmp/gh.log"
[ -z "\${STUB_GH_FAILS:-}" ] || { echo "gh: not logged in" >&2; exit 4; }
[ -z "\${STUB_GH_PRINTS:-}" ] || { printf '%s\n' "\$STUB_GH_PRINTS"; exit 0; }
while [ \$# -gt 0 ]; do
	if [ "\$1" = --jq ]; then
		printf '{"check_runs":[%s]}' "\$STUB_CHECK_RUNS" | "$real_jq" -r "\$2"
		exit
	fi
	shift
done
echo "gh stub: no --jq" >&2
exit 1
EOF
chmod +x "$stubs/git" "$stubs/gh"

git_() { "$real_git" -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false -c core.fsmonitor=false "$@"; }

# commit <dir> <file>: one commit that adds the file.
commit() {
	echo "$2" >"$1/$2" && git_ -C "$1" add -A && git_ -C "$1" commit -q -m "add $2"
}

# origin_gets <dir>: origin's master becomes the master of that repository.
origin_gets() { git_ -C "$origin" fetch -q "$1" +master:master; }

# origin_moves <file>: someone else's commit lands on origin's master.
origin_moves() {
	git_ clone -q "$repo" "$tmp/$n/other" && commit "$tmp/$n/other" "$1" && origin_gets "$tmp/$n/other"
}

# fixture: a clean master equal to origin's, at 0.5.0, in $repo and $origin.
n=0
fixture() {
	n=$((n + 1))
	repo=$tmp/$n/work origin=$tmp/$n/origin.git
	mkdir -p "$repo/scripts"
	git_ init -q -b master "$repo" || return
	git_ init -q --bare -b master "$origin" || return
	cp "$here/release.sh" "$here/version-files.sh" "$repo/scripts/" || return
	# version-check.sh has its own tests: here it only passes or fails.
	cat >"$repo/scripts/version-check.sh" <<'EOF'
#!/usr/bin/env bash
[ -z "${STUB_VERSION_CHECK_FAILS:-}" ] || { echo "version-check: web/package.json: version is 0.4.0" >&2; exit 1; }
EOF
	chmod +x "$repo"/scripts/*.sh
	echo 0.5.0 >"$repo/VERSION"
	commit "$repo" first || return
	origin_gets "$repo" || return
	git_ -C "$repo" remote add origin "$origin" || return
	git_ -C "$repo" fetch -q origin || return
	sha=$(git_ -C "$repo" rev-parse HEAD)
}

passed='{"status":"completed","conclusion":"success"}'
url=git@github.com:example/vulnfeed.git

# release <environment...>: run the script in the fixture. The arguments are
# NAME=value pairs, then nothing: the script takes no argument.
release() {
	rm -f "$tmp"/*.log
	out=$(cd "$repo" && env -i PATH="$stubs" HOME="$tmp/home" GH_CONFIG_DIR="$tmp/home/gh" \
		GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_ALLOW_PROTOCOL=file \
		STUB_URL="$url" STUB_CHECK_RUNS="$passed" "$@" "$stubs/bash" scripts/release.sh 2>&1)
	rc=$?
}

bad() {
	echo "FAIL $1"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

# pushes <description> <environment...>: exactly one push, of both tags.
pushes() {
	local desc=$1 want
	shift
	release "$@"
	want="push --atomic origin $sha:refs/tags/v0.5.0 $sha:refs/tags/sdk/go/v0.5.0"
	if [ "$rc" -ne 0 ]; then
		bad "$desc: exit $rc, want 0"
	elif [ "$(cat "$tmp/push.log" 2>/dev/null)" != "$want" ]; then
		bad "$desc: pushed '$(cat "$tmp/push.log" 2>/dev/null)', want exactly '$want'"
	else
		echo "ok   $desc"
	fi
}

# refuses <description> <message fragment> <environment...>: exit 1, the
# reason named, nothing pushed.
refuses() {
	local desc=$1 frag=$2
	shift 2
	release "$@"
	if [ -e "$tmp/push.log" ]; then
		bad "$desc: pushed '$(cat "$tmp/push.log")'"
	elif [ "$rc" -ne 1 ]; then
		bad "$desc: exit $rc, want 1"
	elif ! grep -qF -- "$frag" <<<"$out"; then
		bad "$desc: the message lacks '$frag'"
	else
		echo "ok   $desc"
	fi
}

setup_failed() {
	echo "FAIL fixture"
	exit 1
}

# Everything holds.
fixture || setup_failed
git_ -C "$repo" config push.followTags true
pushes "all conditions hold: one atomic push of both tags"
if [ "$(cat "$tmp/follow.log" 2>/dev/null)" = false ]; then
	echo "ok   the push cannot take other tags along (push.followTags is off)"
else
	bad "push.followTags of the user's configuration reaches the push"
fi
if [ -z "$(git_ -C "$repo" for-each-ref refs/tags)" ]; then
	echo "ok   no local tag is created"
else
	bad "a local tag was created"
fi
if [[ $out == *"$sha"* && $out == *"v0.5.0"* && $out == *"sdk/go/v0.5.0"* && $out == *"example/vulnfeed"* ]]; then
	echo "ok   it shows the commit, both tags and the repository"
else
	bad "the output must show the commit, both tags and the repository"
fi
query="api --hostname github.com repos/example/vulnfeed/commits/$sha/check-runs?check_name=ci-ok&filter=latest&app_id=15368 "
if [ "$(wc -l <"$tmp/gh.log" | tr -d ' ')" = 1 ] && grep -qF -- "$query" "$tmp/gh.log"; then
	echo "ok   ci-ok is read once, for this commit and from GitHub Actions only"
else
	bad "the ci-ok query is '$(cat "$tmp/gh.log")', want one with '$query'"
fi
pushes "an https origin" STUB_URL=https://github.com/example/vulnfeed
pushes "an ssh:// origin" STUB_URL=ssh://git@github.com/example/vulnfeed.git
pushes "fetch over https, push over ssh, one repository" STUB_URL=https://github.com/example/vulnfeed.git STUB_PUSH_URL="$url"
pushes "GITHUB_REPOSITORY names it when the origin URL does not" STUB_URL=work-alias:example/vulnfeed.git GITHUB_REPOSITORY=example/vulnfeed
release STUB_PUSH_RC=1
if [ "$rc" -eq 1 ] && [[ $out == *"push failed"* ]]; then
	echo "ok   a push that fails is reported (exit 1)"
else
	bad "a push that fails: exit $rc"
fi

# The working tree and the branch.
echo change >>"$repo/first"
refuses "a changed file" "not clean"
git_ -C "$repo" add -A
refuses "a staged change" "not clean"
fixture || setup_failed
echo new >"$repo/untracked"
refuses "an untracked file" "not clean"
git_ -C "$repo" config status.showUntrackedFiles no
refuses "an untracked file that git is configured to hide" "not clean"
fixture || setup_failed
refuses "git status fails" "git status failed" STUB_GIT_FAILS=status
git_ -C "$repo" switch -q -c feature/x
refuses "another branch, at the same commit" "feature/x"
git_ -C "$repo" switch -q --detach
refuses "a detached HEAD" "no branch"

# master against origin/master, after a fetch.
fixture || setup_failed
origin_moves second || setup_failed
refuses "origin/master has moved since the last fetch" "behind"
fixture || setup_failed
commit "$repo" second || setup_failed
refuses "a commit that is not on origin" "ahead"
fixture || setup_failed
origin_moves theirs || setup_failed
commit "$repo" ours || setup_failed
refuses "master and origin/master have diverged" "diverged"
fixture || setup_failed
refuses "the fetch fails" "cannot fetch" STUB_GIT_FAILS=fetch

# The version and the tags on origin.
refuses "version-check fails" "version-check" STUB_VERSION_CHECK_FAILS=1
git_ -C "$origin" update-ref refs/tags/v0.5.0 "$sha"
refuses "the tag vX.Y.Z is on origin" "refs/tags/v0.5.0"
fixture || setup_failed
git_ -C "$origin" update-ref refs/tags/sdk/go/v0.5.0 "$sha"
refuses "the tag sdk/go/vX.Y.Z is on origin" "refs/tags/sdk/go/v0.5.0"
fixture || setup_failed
refuses "the tags of origin cannot be read" "cannot read the tags" STUB_GIT_FAILS=ls-remote

# ci-ok.
refuses "ci-ok absent" "no ci-ok" STUB_CHECK_RUNS=
refuses "ci-ok queued" "queued" STUB_CHECK_RUNS='{"status":"queued","conclusion":null}'
refuses "ci-ok in progress" "in_progress" STUB_CHECK_RUNS='{"status":"in_progress","conclusion":null}'
for conclusion in failure cancelled skipped neutral timed_out; do
	refuses "ci-ok concluded $conclusion" "$conclusion" STUB_CHECK_RUNS="{\"status\":\"completed\",\"conclusion\":\"$conclusion\"}"
done
refuses "gh fails (no network, not logged in)" "gh auth status" STUB_GH_FAILS=1
refuses "an answer that is not a check run's state" "unexpected answer" STUB_GH_PRINTS='<html>'
refuses "a passing state with more after it" "unexpected answer" STUB_GH_PRINTS='completed success
completed failure'

# Which repository.
refuses "an origin that is not on github.com" "GITHUB_REPOSITORY" STUB_URL=https://gitlab.example.com/example/vulnfeed.git
refuses "a look-alike host" "GITHUB_REPOSITORY" STUB_URL=https://github.com.example.com/example/vulnfeed.git
refuses "GITHUB_REPOSITORY is not owner/repo" "owner/repo" GITHUB_REPOSITORY=example/vulnfeed/../other
refuses "GITHUB_REPOSITORY names another repository" "someone/else" GITHUB_REPOSITORY=someone/else
refuses "origin pushes to another repository" "pushes to" STUB_PUSH_URL=git@github.com:someone/else.git
refuses "origin pushes to two repositories" "pushes to" STUB_PUSH_URL="$url
git@github.com:someone/else.git"

out=$(cd "$repo" && env -i PATH="$stubs" "$stubs/bash" scripts/release.sh v0.5.0 2>&1)
rc=$?
if [ "$rc" -eq 2 ] && [[ $out == *usage* ]] && [ ! -e "$tmp/push.log" ]; then
	echo "ok   an argument is a usage error"
else
	bad "an argument: exit $rc, want 2"
fi

# Without a stub nothing of the machine stands in for it.
rm "$stubs/gh"
refuses "gh is not installed (and the test never finds a real one)" "gh is not installed"
rm "$stubs/git"
refuses "git is not installed (and the test never finds a real one)" "git is not installed"

exit $fail
