#!/usr/bin/env bash
# Tests for charts/vulnfeed/files/ingest-run.sh with a stub vulnfeed binary
# that records its arguments and exits with $STUB_RC.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

stub="$tmp/vulnfeed"
# $* and $STUB_RC belong to the stub's body; they must not expand here.
# shellcheck disable=SC2016
printf '#!/bin/sh\necho "$*" >"%s/args"\nexit "${STUB_RC:-0}"\n' "$tmp" >"$stub"
chmod +x "$stub"

# case <STUB_RC> <expected rc> <stderr regex, or empty for none>
case_rc() {
	local stub_rc=$1 want=$2 pattern=$3 rc
	STUB_RC=$stub_rc VULNFEED_BIN=$stub sh "$root/charts/vulnfeed/files/ingest-run.sh" cve --feed mitre 2>"$tmp/stderr"
	rc=$?
	if [ "$rc" -ne "$want" ]; then
		echo "FAIL vulnfeed exit $stub_rc: wrapper exited $rc, want $want"
		fail=1
	elif [ -n "$pattern" ] && ! grep -qE -- "$pattern" "$tmp/stderr"; then
		echo "FAIL vulnfeed exit $stub_rc: stderr lacks /$pattern/:"
		sed 's/^/     /' "$tmp/stderr"
		fail=1
	else
		echo "ok   vulnfeed exit $stub_rc -> $rc"
	fi
}

case_rc 0 0 ''
case_rc 3 0 '^WARNING: partial ingest: cve --feed mitre$'
case_rc 1 1 ''
case_rc 2 2 ''

STUB_RC=0 VULNFEED_BIN=$stub sh "$root/charts/vulnfeed/files/ingest-run.sh" cve --feed mitre 2>/dev/null
want='--config=/etc/vulnfeed/config.yaml ingest cve --feed mitre'
if [ "$(cat "$tmp/args" 2>/dev/null)" = "$want" ]; then
	echo "ok   vulnfeed receives: $want"
else
	echo "FAIL vulnfeed received: $(cat "$tmp/args" 2>/dev/null)"
	fail=1
fi

# With the first-load marker present, nothing runs.
rm -f "$tmp/args"
: >"$tmp/loaded"
VULNFEED_LOADED_MARKER="$tmp/loaded" STUB_RC=1 VULNFEED_BIN=$stub sh "$root/charts/vulnfeed/files/ingest-run.sh" cve --feed mitre 2>"$tmp/stderr"
rc=$?
if [ "$rc" -ne 0 ]; then
	echo "FAIL marker present: wrapper exited $rc, want 0"
	fail=1
elif ! grep -qx 'skipped: cve --feed mitre (data already loaded)' "$tmp/stderr"; then
	echo "FAIL marker present: stderr lacks the skipped line:"
	sed 's/^/     /' "$tmp/stderr"
	fail=1
elif [ -e "$tmp/args" ]; then
	echo "FAIL marker present: vulnfeed ran anyway"
	fail=1
else
	echo "ok   marker present: skipped without running vulnfeed"
fi

exit $fail
