#!/usr/bin/env bash
# Tests for test/demo-check.sh, run by `make scripts-test`: the function that
# judges a /v1/sources answer, the tag and readiness checks, and the script's
# cleanup on every exit path (against a stub engine, so no container starts).
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
script="$root/test/demo-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# A scratch repository must never find this checkout above it.
export GIT_CEILING_DIRECTORIES=$tmp
fail=0

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}
# assert <name> <detail for a failure> <command ...>: passes when it succeeds.
assert() {
	local name=$1 detail=$2
	shift 2
	if "$@"; then ok "$name"; else bad "$name: $detail"; fi
}

# shellcheck source=demo-check.sh
. "$script" || exit 1

# --- demo_judge ---------------------------------------------------------

demo_keys='cve/mitre cpe/nvd oval/debian/12 oval/alpine/3.24 msrc'

# mk [key=status ...] [-key ...]: a /v1/sources body with the five demo items
# ok and two other items never-loaded, after the changes: key=status sets an
# item's status, -key removes it.
mk() {
	local changes='[]'
	[ $# -eq 0 ] || changes=$(printf '%s\n' "$@" | jq -R . | jq -s .)
	jq -n --argjson changes "$changes" '
		def item($s; $f; $r; $st):
			{source: $s, enabled: true, status: $st}
			+ (if $f == "" then {} else {feed: $f} end)
			+ (if $r == "" then {} else {release: $r} end);
		[item("cve"; "mitre"; ""; "ok"), item("cve"; "jvn"; ""; "never-loaded"),
		 item("cpe"; "nvd"; ""; "ok"), item("oval"; "debian"; "12"; "ok"),
		 item("oval"; "ubuntu"; "24.04"; "never-loaded"),
		 item("oval"; "alpine"; "3.24"; "ok"), item("msrc"; ""; ""; "ok")]
		| map(. + {key: ([.source, .feed, .release] | map(select(. != null)) | join("/"))})
		| reduce ($changes[]) as $c (.;
			if ($c | startswith("-")) then map(select(.key != $c[1:]))
			else ($c | capture("^(?<k>[^=]+)=(?<s>.*)$")) as $m
				| map(if .key == $m.k then .status = $m.s else . end) end)
		| {items: map(del(.key))}'
}

# judge <pass|fail> <name> <body> [text the complaint must hold ...]
judge() {
	local want=$1 name=$2 body=$3 got err
	shift 3
	err=$(printf '%s' "$body" | demo_judge 2>&1 >/dev/null) && got=pass || got=fail
	if [ "$got" != "$want" ]; then
		bad "$name: want $want, got $got: $err"
		return
	fi
	local text
	for text in "$@"; do
		case $err in
		*"$text"*) ;;
		*)
			bad "$name: the complaint lacks '$text': $err"
			return
			;;
		esac
	done
	ok "$name"
}

judge pass all-demo-items-ok "$(mk)"
judge pass demo-items-stale "$(mk cve/mitre=stale cpe/nvd=stale oval/debian/12=stale oval/alpine/3.24=stale msrc=stale)"
judge pass other-items-never-loaded-or-unavailable "$(mk cve/jvn=unavailable oval/ubuntu/24.04=disabled)"
for k in $demo_keys; do
	judge fail "never-loaded-$k" "$(mk "$k=never-loaded")" "$k" never-loaded
	judge fail "unavailable-$k" "$(mk "$k=unavailable")" "$k" unavailable
	judge fail "missing-$k" "$(mk "-$k")" "$k" missing
	judge fail "disabled-$k" "$(mk "$k=disabled")" "$k" disabled
done
judge fail unknown-status "$(mk msrc=bogus)" msrc bogus
judge fail every-problem-is-named "$(mk cpe/nvd=never-loaded -oval/alpine/3.24)" cpe/nvd oval/alpine/3.24
judge fail wrong-oval-release-is-not-the-item '{"items":[{"source":"cve","feed":"mitre","status":"ok"},{"source":"cpe","feed":"nvd","status":"ok"},{"source":"oval","feed":"debian","release":"13","status":"ok"},{"source":"oval","feed":"alpine","release":"3.24","status":"ok"},{"source":"msrc","status":"ok"}]}' oval/debian/12
judge fail no-items '{"items":[]}' items
judge fail items-null '{"items":null}' items
judge fail no-items-key '{}' items
judge fail items-not-a-list '{"items":{"a":1}}' items
judge fail top-level-list '[]' JSON
judge fail not-json '<!doctype html><html><body>vulnfeed</body></html>' JSON
judge fail empty-answer '' JSON
judge fail items-of-no-object '{"items":[1,"x",null]}' cve/mitre

# --- demo_version, demo_tag_exists -----------------------------------------

repo=$tmp/repo
git init -q -b master "$repo"
g() { git -C "$repo" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false "$@"; }
g commit -q --allow-empty -m first
printf '0.4.0\n' >"$repo/VERSION"

# check <name> <want-status> <command ...>: the command's exit status.
check() {
	local name=$1 want=$2 got
	shift 2
	"$@" >"$tmp/out" 2>&1
	got=$?
	if [ "$got" = "$want" ]; then ok "$name"; else bad "$name: want status $want, got $got: $(cat "$tmp/out")"; fi
}

v=$(demo_version "$repo")
assert version-read "'$v'" test "$v" = 0.4.0
check tag-missing 1 demo_tag_exists "$repo" 0.4.0
g update-ref refs/tags/v0.4.0 HEAD
check tag-exists 0 demo_tag_exists "$repo" 0.4.0
check other-version-missing 1 demo_tag_exists "$repo" 0.4.1
g update-ref refs/tags/v0.5.0/inner HEAD
check nested-ref-is-not-the-tag 1 demo_tag_exists "$repo" 0.5.0
g update-ref refs/heads/v0.6.0 HEAD
check branch-of-the-name-is-not-the-tag 1 demo_tag_exists "$repo" 0.6.0
mkdir -p "$tmp/nogit"
check not-a-repository-is-an-error 2 demo_tag_exists "$tmp/nogit" 0.4.0
check unreadable-root-is-an-error 2 demo_tag_exists "$tmp/none" 0.4.0

mkdir -p "$tmp/v"
check version-file-missing 1 demo_version "$tmp/v"
for junk in '' 'v0.4.0' '0.4' '0.4.0-rc1' '0.4.0 1' 'x.y.z'; do
	printf '%s\n' "$junk" >"$tmp/v/VERSION"
	check "version-file-junk-'$junk'" 1 demo_version "$tmp/v"
done

# --- demo_sources_body ------------------------------------------------------

# A curl that answers $STUB_CODE with the body in $STUB_BODY, to the file -o
# names; $STUB_CODE of 000 stands for a connection that failed.
stubs=$tmp/stubs
mkdir -p "$stubs"
cat >"$stubs/curl" <<'EOF'
#!/usr/bin/env bash
out=''
url=''
while [ $# -gt 0 ]; do
	[ "$1" = -o ] && out=$2
	url=$1
	shift
done
[ -z "${STUB_CURL_LOG:-}" ] || echo "curl" >>"$STUB_CURL_LOG"
# STUB_FREED_BY_DOWN names a file the stub engine creates when it removes the
# stack: until then something answers on the client's port, afterwards nothing.
if [ -n "${STUB_FREED_BY_DOWN:-}" ] && [ "${url%/v1/sources}" = "$url" ]; then
	[ ! -e "$STUB_FREED_BY_DOWN" ] || exit 7
	printf '200'
	exit 0
fi
# STUB_SOURCES_BODY is what GET /v1/sources answers; nothing else answers.
if [ -n "${STUB_SOURCES_BODY:-}" ]; then
	[ "${url%/v1/sources}" != "$url" ] || exit 7
	printf '%s' "$STUB_SOURCES_BODY" >"$out"
	printf '200'
	exit 0
fi
[ "${STUB_CODE:-000}" != 000 ] || exit 7
[ -z "$out" ] || printf '%s' "$STUB_BODY" >"$out"
printf '%s' "$STUB_CODE"
EOF
chmod +x "$stubs/curl"

sources_with() {
	STUB_CODE=$1 STUB_BODY=$2 PATH="$stubs:$PATH" demo_sources_body http://127.0.0.1:1
}
# The client's nginx answers every path but /v1/ with index.html and 200.
check readiness-refuses-index-html 1 sources_with 200 '<!doctype html><html></html>'
check readiness-refuses-503 1 sources_with 503 '{"title":"Service Unavailable"}'
check readiness-refuses-no-answer 1 sources_with 000 ''
check readiness-refuses-empty-200 1 sources_with 200 ''
check readiness-accepts-json 0 sources_with 200 '{"items":[]}'
out=$(sources_with 200 '{"items":[{"source":"msrc"}]}')
assert readiness-prints-the-body "'$out'" test "$out" = '{"items":[{"source":"msrc"}]}'

# --- the script against a stub engine ---------------------------------------

# A scratch checkout holding a copy of the script, a VERSION and a stub
# engine that logs every call. STUB_UP is what `compose up` does: fail, or
# hang until it is killed (its pid goes to up.pid).
scratch=$tmp/scratch
mkdir -p "$scratch/web/test" "$scratch/deploy/compose" "$scratch/server/examples"
cp "$script" "$scratch/web/test/demo-check.sh"
: >"$scratch/web/test/compose.demo.yaml"
: >"$scratch/deploy/compose/compose.published.yaml"
printf '#!/usr/bin/env bash\nexit 0\n' >"$scratch/server/examples/check-sources.sh"
chmod +x "$scratch/server/examples/check-sources.sh"
git init -q -b master "$scratch"
git -C "$scratch" -c user.name=test -c user.email=test@example.invalid -c commit.gpgsign=false commit -q --allow-empty -m first
printf '0.4.0\n' >"$scratch/VERSION"
cat >"$tmp/engine" <<'EOF'
#!/usr/bin/env bash
echo "$* [data=${VULNFEED_DATA-unset}]" >>"$STUB_LOG"
case $1 in
image) [ -z "${STUB_NO_IMAGES:-}" ] || exit 1 ;;
compose)
	case " $* " in
	*" down "*)
		[ -z "${STUB_FREED_BY_DOWN:-}" ] || : >"$STUB_FREED_BY_DOWN"
		if [ -n "${STUB_DOWN_FAIL:-}" ]; then
			echo "stub: cannot remove volume vulnfeed-demo-check_vfdata" >&2
			exit 1
		fi
		;;
	*" up "*)
		echo $$ >"$STUB_DIR/up.pid"
		case ${STUB_UP:-fail} in
		fail) exit 1 ;;
		hang) exec sleep 60 ;;
		ok) exit 0 ;;
		esac
		;;
	esac
	;;
esac
EOF
chmod +x "$tmp/engine"

# run_script <name>: runs the scratch copy to its end, with the stub engine.
run_script() {
	: >"$tmp/log"
	rm -f "$tmp/up.pid"
	STUB_LOG=$tmp/log STUB_DIR=$tmp PODMAN=$tmp/engine DEMO_CHECK_PORT=18992 \
		VULNFEED_DATA=/some/real/dir "$scratch/web/test/demo-check.sh" >"$tmp/out" 2>&1
}

expect_status() {
	local name=$1 want=$2 got=$3
	if [ "$got" = "$want" ]; then ok "$name"; else bad "$name: want status $want, got $got: $(cat "$tmp/out")"; fi
}
log_has() {
	if grep -q -- "$2" "$tmp/log"; then ok "$1"; else bad "$1: the engine log lacks '$2': $(cat "$tmp/log")"; fi
}
log_lacks() {
	if grep -q -- "$2" "$tmp/log"; then bad "$1: the engine log has '$2': $(cat "$tmp/log")"; else ok "$1"; fi
}

# The tag exists: nothing starts.
g2() { git -C "$scratch" "$@"; }
g2 update-ref refs/tags/v0.4.0 HEAD
run_script
expect_status tag-exists-skips-the-check 0 $?
assert tag-exists-calls-no-engine "$(cat "$tmp/log")" test ! -s "$tmp/log"
assert tag-exists-says-why "$(cat "$tmp/out")" grep -q 'v0.4.0 exists' "$tmp/out"
g2 update-ref -d refs/tags/v0.4.0

# A missing image names the target that builds it, and starts nothing.
STUB_NO_IMAGES=1 run_script
expect_status missing-image-fails 1 $?
assert missing-image-names-the-target "$(cat "$tmp/out")" grep -q 'make -C web images' "$tmp/out"
log_lacks missing-image-starts-nothing ' up '
log_lacks missing-image-removes-nothing ' down '

# Something already answers on the port: nothing starts.
STUB_CURL_LOG=$tmp/curl.log PATH="$stubs:$PATH" STUB_CODE=200 STUB_BODY=x run_script
expect_status busy-port-fails 1 $?
assert busy-port-names-the-variable "$(cat "$tmp/out")" grep -q 'DEMO_CHECK_PORT' "$tmp/out"
log_lacks busy-port-starts-nothing ' up '
log_has busy-port-removes-leftovers-first 'down --volumes'

# compose up fails: the stack is removed, under the check's own project, and
# the caller's VULNFEED_DATA never reaches the engine.
STUB_UP=fail run_script
expect_status failed-up-fails 1 $?
log_has failed-up-removes-the-stack 'down --volumes'
log_has failed-up-uses-its-own-project '-p vulnfeed-demo-check'
log_lacks failed-up-hides-the-callers-data 'data=/some/real/dir'
log_has failed-up-unsets-the-data-variable 'data=unset'
compose_calls=$(grep -c '^compose ' "$tmp/log")
own_calls=$(grep -c '^compose .*-p vulnfeed-demo-check ' "$tmp/log")
assert every-compose-call-names-the-project "$(cat "$tmp/log")" test "$compose_calls" = "$own_calls"
first=$(grep '^compose ' "$tmp/log" | head -n1)
case $first in
*" down "*) ok leftovers-of-an-older-run-go-first ;;
*) bad "leftovers-of-an-older-run-go-first: $first" ;;
esac

# A killed run leaves its containers, and they hold the port: the leftovers go
# first, and only then is the port judged. Here the stub answers on the port
# until the engine has removed the stack.
rm -f "$tmp/freed"
STUB_FREED_BY_DOWN=$tmp/freed STUB_UP=fail PATH="$stubs:$PATH" run_script
expect_status leftover-on-the-port-goes-on 1 $?
assert leftover-on-the-port-is-not-called-busy "$(cat "$tmp/out")" test -z "$(grep 'already answers' "$tmp/out")"
log_has leftover-on-the-port-reaches-the-up ' up '
first=$(grep '^compose ' "$tmp/log" | head -n1)
case $first in
*" down "*) ok leftover-removal-precedes-the-port-check ;;
*) bad "leftover-removal-precedes-the-port-check: $first" ;;
esac

# The end of a run that gets as far as the verdict: the stack is removed, and
# a removal that fails is said so, with the log and the command to run by hand.
# The check's own status stands, except that a pass with a failed removal fails.
good_body=$(mk)
bad_body=$(mk cpe/nvd=never-loaded)
removal_failed() { grep -q 'removing the stack failed' "$tmp/out"; }
removal_says() { grep -q "$1" "$tmp/out"; }

STUB_SOURCES_BODY=$good_body STUB_UP=ok PATH="$stubs:$PATH" run_script
expect_status pass-and-clean-removal-passes 0 $?
assert pass-and-clean-removal-is-quiet "$(cat "$tmp/out")" test -z "$(grep 'removing the stack failed' "$tmp/out")"
assert pass-says-so "$(cat "$tmp/out")" removal_says 'reads the demo data image'

STUB_SOURCES_BODY=$good_body STUB_UP=ok STUB_DOWN_FAIL=1 PATH="$stubs:$PATH" run_script
expect_status pass-and-failed-removal-fails 1 $?
assert failed-removal-is-reported "$(cat "$tmp/out")" removal_failed
assert failed-removal-shows-the-log "$(cat "$tmp/out")" removal_says 'cannot remove volume vulnfeed-demo-check_vfdata'
assert failed-removal-names-the-project "$(cat "$tmp/out")" removal_says 'project vulnfeed-demo-check may still hold'
assert failed-removal-gives-the-command "$(cat "$tmp/out")" removal_says 'down --volumes$'

STUB_SOURCES_BODY=$bad_body STUB_UP=ok PATH="$stubs:$PATH" run_script
expect_status failed-check-and-clean-removal-fails 1 $?
assert failed-check-names-the-item "$(cat "$tmp/out")" removal_says 'cpe/nvd is never-loaded'
assert failed-check-and-clean-removal-is-quiet "$(cat "$tmp/out")" test -z "$(grep 'removing the stack failed' "$tmp/out")"

STUB_SOURCES_BODY=$bad_body STUB_UP=ok STUB_DOWN_FAIL=1 PATH="$stubs:$PATH" run_script
expect_status failed-check-and-failed-removal-fails 1 $?
assert failed-check-and-failed-removal-reports-both "$(cat "$tmp/out")" removal_failed
assert failed-check-and-failed-removal-still-names-the-item "$(cat "$tmp/out")" removal_says 'cpe/nvd is never-loaded'

# An interrupt or a termination while compose up runs: the up is stopped and
# the stack removed, and the status is the signal's, also when the removal
# fails (which is then said, and does not replace the status).
set -m
for variant in INT TERM INT:removal-fails; do
	sig=${variant%%:*}
	downfail=''
	case $variant in *:removal-fails) downfail=1 ;; esac
	: >"$tmp/log"
	rm -f "$tmp/up.pid"
	STUB_LOG=$tmp/log STUB_DIR=$tmp PODMAN=$tmp/engine DEMO_CHECK_PORT=18992 STUB_UP=hang STUB_DOWN_FAIL=$downfail \
		"$scratch/web/test/demo-check.sh" >"$tmp/out" 2>&1 &
	pid=$!
	waited=0
	while [ ! -s "$tmp/up.pid" ] && [ "$waited" -lt 100 ]; do
		sleep 0.1
		waited=$((waited + 1))
	done
	if [ ! -s "$tmp/up.pid" ]; then
		bad "$variant-before-up: compose up never started: $(cat "$tmp/out")"
		kill "$pid" 2>/dev/null
		continue
	fi
	up_pid=$(cat "$tmp/up.pid")
	kill -"$sig" "$pid"
	wait "$pid"
	status=$?
	case $sig in INT) want=130 ;; TERM) want=143 ;; esac
	expect_status "$variant-during-up-exits-with-the-signal" "$want" "$status"
	last=$(grep '^compose ' "$tmp/log" | tail -n1)
	case $last in
	*" down "*"--volumes"* | *"--volumes"*" down "*) ok "$variant-during-up-removes-the-stack" ;;
	*) bad "$variant-during-up-removes-the-stack: last call: $last" ;;
	esac
	if kill -0 "$up_pid" 2>/dev/null; then
		bad "$variant-during-up-stops-the-up"
		kill "$up_pid" 2>/dev/null
	else
		ok "$variant-during-up-stops-the-up"
	fi
	if [ -n "$downfail" ]; then
		assert "$variant-says-the-removal-failed" "$(cat "$tmp/out")" removal_failed
	fi
done
set +m

[ "$fail" = 0 ] || exit 1
echo "demo-check.test.sh: all passed"
