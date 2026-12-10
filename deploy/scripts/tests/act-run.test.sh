#!/usr/bin/env bash
# Tests for scripts/act-run.sh, with stub act and gh commands on PATH (act
# itself never runs here).
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/../act-run.sh"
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
		sed 's/^/     /' "$tmp/out" 2>/dev/null | tail -n 15
		fail=1
	fi
}

# The stub act records where and how it ran, prints STUB_OUTPUT and exits
# STUB_RC. The stub gh prints STUB_GH_TOKEN, or fails when it is empty. The
# stub uname answers -m with STUB_UNAME_M (default x86_64), so the container
# architecture act-run picks doesn't depend on the machine running the tests.
stubs="$tmp/stubs"
record="$tmp/record"
mkdir -p "$stubs"
cat >"$stubs/act" <<'EOF'
#!/usr/bin/env bash
{
	echo "pwd=$(pwd -P)"
	if [ -d .git ]; then echo "gitdir=yes"; else echo "gitdir=no"; fi
	echo "args=$*"
	echo "token=${GITHUB_TOKEN:-}"
	echo "docker_host=${DOCKER_HOST:-}"
} >"$RECORD"
printf '%s\n' "${STUB_OUTPUT:-}"
exit "${STUB_RC:-0}"
EOF
cat >"$stubs/gh" <<'EOF'
#!/usr/bin/env bash
[ -n "${STUB_GH_TOKEN:-}" ] || exit 1
echo "$STUB_GH_TOKEN"
EOF
cat >"$stubs/uname" <<'EOF'
#!/usr/bin/env bash
if [ "${1:-}" = -m ]; then
	echo "${STUB_UNAME_M:-x86_64}"
else
	exec /usr/bin/uname "$@"
fi
EOF
chmod +x "$stubs/act" "$stubs/gh" "$stubs/uname"

# A repo inside a parent directory, and a worktree of it.
parent="$tmp/Parent"
repo="$parent/repo"
mkdir -p "$parent"
git init -q "$repo"
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
printf 'x\n' >"$repo/file.txt"
git -C "$repo" add -A
git -C "$repo" commit -qm init
git -C "$repo" worktree add -q -b feature "$tmp/wt"

# run <dir> [VAR=value...] -- <act-run args...>: output in $tmp/out, exit in $rc.
run() {
	local dir=$1
	shift
	local envs=()
	while [ "$1" != -- ]; do
		envs+=("$1")
		shift
	done
	shift
	rm -f "$record"
	(cd "$dir" && env -u GITHUB_TOKEN PATH="$stubs:$PATH" RECORD="$record" \
		DOCKER_HOST=unix:///stub.sock ${envs[@]+"${envs[@]}"} bash "$script" "$@") >"$tmp/out" 2>&1
	rc=$?
}
# The conditions below are called through check's "$@", which shellcheck
# can't follow.
# shellcheck disable=SC2329
recorded() { grep -qxF -- "$1" "$record"; }
# shellcheck disable=SC2329
recorded_re() { grep -qxE -- "$1" "$record"; }
# shellcheck disable=SC2329
says() { grep -qF -- "$1" "$tmp/out"; }
# shellcheck disable=SC2329
ran() { [ -f "$record" ]; }
# shellcheck disable=SC2329
not() { ! "$@"; }

# No socket: act never runs.
run "$repo" DOCKER_HOST= -- push
check "no DOCKER_HOST: exit 1 with the reason" [ "$rc" -eq 1 ]
check "  … names the fix" says "no container socket"
check "  … act never ran" not ran

# A normal checkout: act runs in it, with the fixed flags.
run "$repo" -- push
check "a checkout: exit 0" [ "$rc" -eq 0 ]
check "  … act ran in the checkout" recorded "pwd=$(cd "$repo" && pwd -P)"
check "  … with offline actions and no socket mount, and no artifact server (no LAN listener)" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"
check "  … with DOCKER_HOST" recorded "docker_host=unix:///stub.sock"
check "  … and the checkout is still there" [ -f "$repo/file.txt" ]

run "$repo" STUB_RC=3 -- push
check "act's exit code comes back (3)" [ "$rc" -eq 3 ]

# The checkout entered through a differently-cased path, on a case-insensitive
# file system (macOS APFS): nothing outside act-run's own temp dir is removed.
upper="$tmp/PARENT/repo"
if [ -d "$upper" ]; then
	run "$upper" STUB_RC=1 -- push
	check "a differently-cased path: the parent directory survives" [ -d "$parent" ]
	check "  … and the checkout too" [ -f "$repo/file.txt" ]
else
	echo "skip case-variant path: the file system is case-sensitive"
fi

# A worktree: act runs in a temporary clone, which is removed afterwards,
# also when act fails.
run "$tmp/wt" -- push
check "a worktree: exit 0" [ "$rc" -eq 0 ]
check "  … act ran in a clone with a real .git" recorded "gitdir=yes"
clone=$(sed -n 's/^pwd=//p' "$record")
check "  … elsewhere than the worktree" [ "$clone" != "$(cd "$tmp/wt" && pwd -P)" ]
check "  … and the clone is gone afterwards" [ ! -e "$clone" ]
run "$tmp/wt" STUB_RC=2 -- push
clone=$(sed -n 's/^pwd=//p' "$record")
check "a worktree, act failing: exit 2 and the clone is gone" [ "$rc" -eq 2 ] && check "  … gone" [ ! -e "$clone" ]

# The token: from gh, or kept when already exported; only ever by name on argv.
run "$repo" STUB_GH_TOKEN=ghtok -- push
check "gh's token reaches act through env" recorded "token=ghtok"
check "  … named as a secret, its value never on argv" recorded_re "args=push -s GITHUB_TOKEN --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"
check "  … and never printed" not says ghtok
run "$repo" GITHUB_TOKEN=preset -- push
check "an exported GITHUB_TOKEN is kept when gh has none" recorded "token=preset"
run "$repo" -- push
check "no token anywhere: no secret flag" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"

# The container architecture: the engine's own, so act never reuses a cached
# image of another architecture and runs the jobs under emulation.
for m in arm64 aarch64; do
	run "$repo" STUB_UNAME_M=$m -- push
	check "an $m host: act runs linux/arm64 containers" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/arm64"
done
run "$repo" STUB_UNAME_M=x86_64 -- push
check "an x86_64 host: act runs linux/amd64 containers" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"
run "$repo" STUB_UNAME_M=arm64 ACT_CONTAINER_ARCH=linux/amd64 -- push
check "ACT_CONTAINER_ARCH overrides the host's architecture" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"
run "$repo" STUB_UNAME_M=riscv64 -- push
check "an unknown host architecture: exit 1" [ "$rc" -eq 1 ]
check "  … names the override" says "ACT_CONTAINER_ARCH"
check "  … act never ran" not ran
run "$repo" STUB_UNAME_M=riscv64 ACT_CONTAINER_ARCH=linux/riscv64 -- push
check "  … unless ACT_CONTAINER_ARCH names one" recorded_re "args=push --action-offline-mode --container-daemon-socket=- --container-architecture linux/riscv64"

# --expect-refusal: passes only when act fails AND prints the text.
refusal="branch-check: only feature/<name> branches merge into master"
run "$repo" STUB_RC=1 "STUB_OUTPUT=| $refusal (this pull request merges 'staging')" -- --expect-refusal "$refusal" pull_request
check "expected refusal: act failed with the text → exit 0" [ "$rc" -eq 0 ]
check "  … act got the arguments after the option" recorded_re "args=pull_request --action-offline-mode --container-daemon-socket=- --container-architecture linux/amd64"
run "$repo" STUB_RC=1 "STUB_OUTPUT=Error: image pull failed" -- --expect-refusal "$refusal" pull_request
check "expected refusal: act failed for another reason → exit 1" [ "$rc" -eq 1 ]
check "  … says so" says "failed without"
run "$repo" STUB_RC=0 "STUB_OUTPUT=$refusal" -- --expect-refusal "$refusal" pull_request
check "expected refusal: act succeeded → exit 1" [ "$rc" -eq 1 ]
run "$repo" DOCKER_HOST= -- --expect-refusal "$refusal" pull_request
check "expected refusal: no socket → exit 1, not a pass" [ "$rc" -eq 1 ]

exit $fail
