#!/usr/bin/env bash
# Tests for scripts/wait-ci-ok.sh with the check-run query stubbed
# (WAIT_CI_QUERY): the stub prints the Nth line of a script of answers, one
# per call, and repeats the last. bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/wait-ci-ok.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
sha=0123456789abcdef0123456789abcdef01234567

# An answer of "!" makes that call fail, as a gh api error would.
cat >"$tmp/query" <<'EOF'
#!/usr/bin/env bash
n=$(($(cat "$CALLS" 2>/dev/null || echo 0) + 1))
echo "$n" >"$CALLS"
echo "$1" >"$CALLS.sha"
total=$(wc -l <"$ANSWERS")
[ "$n" -le "$total" ] || n=$total
line=$(sed -n "${n}p" "$ANSWERS")
[ "$line" != "!" ] || exit 1
printf '%s\n' "$line"
EOF
chmod +x "$tmp/query"

# check_case <description> <expected rc> <expected output> <expected calls> <answers> [args...]
check_case() {
	local desc=$1 want=$2 msg=$3 calls=$4 out rc got
	printf '%b' "$5" >"$tmp/answers"
	shift 5
	rm -f "$tmp/calls"
	out=$(env CALLS="$tmp/calls" ANSWERS="$tmp/answers" WAIT_CI_QUERY="$tmp/query" \
		WAIT_CI_INTERVAL=0 WAIT_CI_TIMEOUT="${TIMEOUT:-5}" bash "$script" "$@" 2>&1)
	rc=$?
	got=$(cat "$tmp/calls" 2>/dev/null || echo 0)
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL $desc: exit $rc, want $want"
	elif [ -n "$msg" ] && ! grep -qF -- "$msg" <<<"$out"; then
		echo "FAIL $desc: output lacks '$msg'"
	elif [ "$calls" != any ] && [ "$got" != "$calls" ]; then
		echo "FAIL $desc: $got queries, want $calls"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

check_case "an immediate success passes" 0 "ci-ok passed on $sha" 1 'completed success\n' "$sha"
if [ "$(cat "$tmp/calls.sha")" = "$sha" ]; then echo "ok     … the query gets the sha"; else
	echo "FAIL   … the query got '$(cat "$tmp/calls.sha")'"
	fail=1
fi
check_case "absent, queued, in progress, then success passes" 0 "ci-ok passed" 4 \
	'\nqueued null\nin_progress null\ncompleted success\n' "$sha"
check_case "a failed query is asked again" 0 "ci-ok passed" 2 '!\ncompleted success\n' "$sha"
check_case "a failure fails" 1 "concluded failure" 1 'completed failure\n' "$sha"
check_case "in progress, then cancelled fails" 1 "concluded cancelled" 2 'in_progress null\ncompleted cancelled\n' "$sha"
check_case "skipped is not success" 1 "concluded skipped" 1 'completed skipped\n' "$sha"
check_case "  … saying how to recover" 1 "re-run ci's failed jobs for this commit, then, once ci-ok passes, re-run or dispatch this workflow" 1 'completed failure\n' "$sha"
TIMEOUT=0 check_case "never there fails at the timeout, with what to do" 1 \
	"re-run ci for this commit, then dispatch this workflow again" 1 '\n' "$sha"
TIMEOUT=0 check_case "  … naming the last state" 1 "(last: in_progress null)" 1 'in_progress null\n' "$sha"

check_case "no sha is usage" 2 "usage" 0 '\n'
check_case "a short sha is usage" 2 "usage" 0 '\n' 0123456
check_case "an uppercase sha is usage" 2 "usage" 0 '\n' 0123456789ABCDEF0123456789ABCDEF01234567
check_case "two arguments are usage" 2 "usage" 0 '\n' "$sha" "$sha"
TIMEOUT=soon check_case "a timeout that isn't seconds is usage" 2 "whole seconds" 0 '\n' "$sha"
out=$(env -u WAIT_CI_QUERY -u GITHUB_REPOSITORY bash "$script" "$sha" 2>&1)
rc=$?
if [ "$rc" -eq 2 ] && grep -qF GITHUB_REPOSITORY <<<"$out"; then echo "ok   no GITHUB_REPOSITORY is usage"; else
	echo "FAIL no GITHUB_REPOSITORY is usage: exit $rc"
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
fi

exit $fail
