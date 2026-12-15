#!/usr/bin/env bash
# Tests for scripts/open-bump-pr.sh in scratch clones of a bare origin, with
# gh stubbed (BUMP_GH): the stub logs each call and answers `pr list` with
# OPEN (default 0) open pull requests. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/open-bump-pr.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
origin=$tmp/origin.git
log=$tmp/gh.log

cat >"$tmp/gh" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$GH_LOG"
case "$1 $2" in
"pr list") echo "${OPEN:-0}" ;;
"pr create") echo "https://github.invalid/pull/1" ;;
*) exit 1 ;;
esac
EOF
chmod +x "$tmp/gh"
echo "- vulnfeed: 0.1.3 -> 1.2.3" >"$tmp/notes.md"

(
	git init -q --bare "$origin" &&
		git init -q -b master "$tmp/seed" && cd "$tmp/seed" &&
		git config user.email t@example.invalid && git config user.name t &&
		mkdir -p deploy && echo 'tag: 0.1.3' >deploy/values.yaml &&
		git add -A && git commit -q -m base && git push -q "$origin" master
) || {
	echo "FAIL fixture"
	exit 1
}

# fresh <dir>: a new clone of origin's master, as a workflow's checkout.
fresh() {
	rm -rf "$1"
	git clone -q "$origin" "$1"
}
# run <dir> <args...>: the script in that clone; stdout and stderr in $out.
run() {
	local d=$1
	shift
	out=$(cd "$d" && env GH_LOG="$log" BUMP_GH="$tmp/gh" GH_TOKEN=dummy-token bash "$script" "$@" 2>&1)
}
ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}
calls() { grep -c "^$1" "$log" 2>/dev/null; }

w=$tmp/w1
fresh "$w"
: >"$log"
if run "$w" server 1.2.3 "$tmp/notes.md" && grep -qF "nothing to bump" <<<"$out"; then ok "a clean tree: nothing to bump, exit 0"; else bad "a clean tree: exit $?"; fi
if [ ! -s "$log" ]; then ok "  … and no gh call"; else bad "  … gh was called: $(cat "$log")"; fi

# The planted hooks fail and leave a mark: the script must run none of them.
for h in pre-commit commit-msg post-checkout pre-push reference-transaction; do
	printf '#!/bin/sh\ntouch "%s/hook-ran"\nexit 1\n' "$tmp" >"$w/.git/hooks/$h"
	chmod +x "$w/.git/hooks/$h"
done
echo 'tag: 1.2.3' >"$w/deploy/values.yaml"
: >"$log"
if run "$w" server 1.2.3 "$tmp/notes.md"; then ok "a bump: exit 0"; else bad "a bump: exit $?"; fi
branch=$(git --git-dir="$origin" for-each-ref --format='%(refname:short)' 'refs/heads/feature/bump-*')
if [[ $branch =~ ^feature/bump-server-1\.2\.3-[0-9a-f]{8}$ ]]; then ok "  … pushed $branch"; else bad "  … origin's bump branch is '$branch'"; fi
if env BASE_REF=master HEAD_REF="$branch" bash "$here/branch-check.sh" >/dev/null 2>&1; then ok "  … a branch name branch-check.sh lets into master"; else bad "  … branch-check.sh refuses $branch"; fi
subject=$(git --git-dir="$origin" log -1 --format=%s "$branch" 2>/dev/null)
if [ "$subject" = "fix(charts): bump server images to 1.2.3" ]; then ok "  … commit subject"; else bad "  … subject '$subject'"; fi
author=$(git --git-dir="$origin" log -1 --format='%an <%ae>' "$branch" 2>/dev/null)
if [ "$author" = "github-actions[bot] <41898282+github-actions[bot]@users.noreply.github.com>" ]; then ok "  … committed as github-actions[bot]"; else bad "  … author '$author'"; fi
if grep -qxF "pr create --base master --head $branch --title fix(charts): bump server images to 1.2.3 --body-file $tmp/notes.md" "$log"; then
	ok "  … pull request into master with the title and notes"
else bad "  … gh calls: $(cat "$log")"; fi
if [ "$(calls 'pr list')" = 0 ]; then ok "  … a new branch needs no pull request lookup"; else bad "  … looked up pull requests"; fi
if [ ! -e "$tmp/hook-ran" ]; then ok "  … no hook ran"; else bad "  … a planted hook ran"; fi
if ! grep -rqF dummy-token "$w/.git/config" && [ -z "$(git -C "$w" config --local --get-all credential.helper)" ]; then
	ok "  … the token is not in .git/config"
else bad "  … .git/config has the token or a credential helper"; fi

# The same release again, on a fresh checkout with the same edits.
fresh "$tmp/w2"
echo 'tag: 1.2.3' >"$tmp/w2/deploy/values.yaml"
: >"$log"
before=$(git --git-dir="$origin" rev-parse "$branch")
if OPEN=1 run "$tmp/w2" server 1.2.3 "$tmp/notes.md" && grep -qF "and its pull request exist" <<<"$out"; then ok "a re-run finds the branch and its pull request, exit 0"; else bad "a re-run: exit $?"; fi
if [ "$(calls 'pr create')" = 0 ]; then ok "  … and opens no second pull request"; else bad "  … opened another: $(cat "$log")"; fi
if [ "$(git --git-dir="$origin" rev-parse "$branch")" = "$before" ]; then ok "  … nor pushes"; else bad "  … the branch moved"; fi

fresh "$tmp/w3"
echo 'tag: 1.2.3' >"$tmp/w3/deploy/values.yaml"
: >"$log"
if run "$tmp/w3" server 1.2.3 "$tmp/notes.md" && grep -qF "exists without an open pull request" <<<"$out"; then ok "a branch without a pull request: exit 0"; else bad "a branch without a pull request: exit $?"; fi
if [ "$(calls 'pr create')" = 1 ] && [ "$(git --git-dir="$origin" rev-parse "$branch")" = "$before" ]; then ok "  … opens one, without pushing"; else bad "  … gh calls: $(cat "$log")"; fi

# Other edits for the same version (a newer master): a branch of their own.
fresh "$tmp/w4"
echo 'tag: 1.2.3 # newer master' >"$tmp/w4/deploy/values.yaml"
: >"$log"
if run "$tmp/w4" server 1.2.3 "$tmp/notes.md"; then ok "other edits: exit 0"; else bad "other edits: exit $?"; fi
n=$(git --git-dir="$origin" for-each-ref 'refs/heads/feature/bump-server-1.2.3-*' | wc -l | tr -d ' ')
if [ "$n" = 2 ]; then ok "  … on a second branch"; else bad "  … $n bump branches on origin"; fi

fresh "$tmp/w5"
echo 'client: 0.2.0' >"$tmp/w5/deploy/client.yaml"
: >"$log"
if run "$tmp/w5" web 0.2.0 "$tmp/notes.md" && grep -qF -- "--title fix(charts): bump web image to 0.2.0" "$log" &&
	grep -qE -- "--head feature/bump-web-0\.2\.0-[0-9a-f]{8} " "$log"; then
	ok "web: its own branch and title (a new file counts as an edit)"
else bad "web: exit $?, gh calls: $(cat "$log")"; fi

usage() { # usage <description> <args...>
	local desc=$1
	shift
	run "$tmp/w5" "$@"
	if [ $? -eq 2 ] && grep -qF usage <<<"$out"; then ok "$desc is usage"; else bad "$desc: not usage"; fi
}
usage "a component other than server or web" charts 1.2.3 "$tmp/notes.md"
usage "a version with a v" server v1.2.3 "$tmp/notes.md"
usage "two arguments" server 1.2.3
run "$tmp/w5" server 1.2.3 "$tmp/missing.md"
if [ $? -eq 2 ] && grep -qF "no notes file" <<<"$out"; then ok "a missing notes file is usage"; else bad "a missing notes file: not usage"; fi

exit $fail
