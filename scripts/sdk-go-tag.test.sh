#!/usr/bin/env bash
# Tests for scripts/sdk-go-tag.sh with gh stubbed (SDK_GH): the stub logs
# each call and answers the tag lookup with EXISTING (a sha), or fails as a
# 404 would when it is empty. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/sdk-go-tag.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
log=$tmp/gh.log
sha=0123456789abcdef0123456789abcdef01234567
other=fedcba9876543210fedcba9876543210fedcba98

cat >"$tmp/gh" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$GH_LOG"
case "$*" in
"api repos/"*"/git/ref/tags/"*) [ -n "${EXISTING:-}" ] || exit 1; echo "$EXISTING" ;;
"api -X POST "*) echo '{"ref":"created"}' ;;
*) exit 3 ;;
esac
EOF
chmod +x "$tmp/gh"

# check_case <description> <expected rc> <expected output> <expected POSTs> <env...> -- <args...>
check_case() {
	local desc=$1 want=$2 msg=$3 posts=$4 out rc got
	shift 4
	local envs=()
	while [ "$1" != -- ]; do
		envs+=("$1")
		shift
	done
	shift
	: >"$log"
	out=$(env -u GITHUB_REPOSITORY GH_LOG="$log" SDK_GH="$tmp/gh" ${envs[@]+"${envs[@]}"} bash "$script" "$@" 2>&1)
	rc=$?
	got=$(grep -c '^api -X POST' "$log")
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && ! grep -qF -- "$msg" <<<"$out"; then
		echo "FAIL $desc: output lacks '$msg'"
	elif [ "$got" != "$posts" ]; then
		echo "FAIL $desc: $got POSTs, want $posts"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	sed 's/^/     gh /' "$log"
	fail=1
}

check_case "the tag on the same commit: exit 0, no POST" 0 "sdk/go/v0.1.5 already on $sha" 0 \
	REPO=o/r EXISTING="$sha" -- 0.1.5 "$sha"
check_case "the tag on another commit: exit 1, no POST" 1 "exists on $other, not on $sha" 0 \
	REPO=o/r EXISTING="$other" -- 0.1.5 "$sha"
check_case "no tag yet: one POST, exit 0" 0 "created sdk/go/v0.1.5 on $sha" 1 \
	REPO=o/r -- 0.1.5 "$sha"
if grep -qxF "api -X POST repos/o/r/git/refs -f ref=refs/tags/sdk/go/v0.1.5 -f sha=$sha" "$log"; then
	echo "ok     … refs/tags/sdk/go/v0.1.5 on the sha"
else
	echo "FAIL   … POSTed: $(grep POST "$log")"
	fail=1
fi
check_case "GITHUB_REPOSITORY stands in for REPO" 0 "created" 1 GITHUB_REPOSITORY=o/r -- 0.1.5 "$sha"
check_case "no repository is usage" 2 "REPO" 0 -- 0.1.5 "$sha"
check_case "a version with a v is usage" 2 "usage" 0 REPO=o/r -- v0.1.5 "$sha"
check_case "a short sha is usage" 2 "usage" 0 REPO=o/r -- 0.1.5 0123456
check_case "one argument is usage" 2 "usage" 0 REPO=o/r -- 0.1.5

exit $fail
