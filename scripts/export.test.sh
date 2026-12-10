#!/usr/bin/env bash
# Checks make export's Linux handling (SRV-10) against a stub engine and a stub
# getenforce, so nothing is pulled, built or run. Run it as make export-test.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin"

# The engine stub answers `info` with STUB_ROOTLESS and records each compose
# call, with the variables compose would read, then exits STUB_EXIT.
cat >"$tmp/engine" <<'EOF'
#!/usr/bin/env bash
if [ "$1" = info ]; then
	echo "${STUB_ROOTLESS:-false}"
	exit 0
fi
echo "uid=${VULNFEED_UID-unset} gid=${VULNFEED_GID-unset} opts=${VULNFEED_DATA_MOUNT_OPTS-unset} data=${VULNFEED_DATA-unset} args=$*" >>"$STUB_LOG"
exit "${STUB_EXIT:-0}"
EOF
# getenforce prints STUB_SELINUX; with it unset, the command is missing, as on
# a host without SELinux.
cat >"$tmp/bin/getenforce" <<'EOF'
#!/usr/bin/env bash
[ -n "${STUB_SELINUX:-}" ] || exit 127
echo "$STUB_SELINUX"
EOF
chmod +x "$tmp/engine" "$tmp/bin/getenforce"

fails=0
expect() {
	local what=$1
	shift
	if "$@"; then echo "ok   $what"; else
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	fi
}
refuse() {
	local what=$1
	shift
	if "$@"; then
		echo "FAIL $what" >&2
		fails=$((fails + 1))
	else echo "ok   $what"; fi
}
has() { grep -qF -- "$2" "$1"; }
is() { [ "$1" = "$2" ]; }

# run <name> <env assignments...>: make export with the stubs; sets log and code.
log=""
code=0
run() {
	local name=$1
	shift
	log=$tmp/$name.log
	: >"$log"
	code=0
	env -u VULNFEED_UID -u VULNFEED_GID -u VULNFEED_DATA_MOUNT_OPTS -u SUDO_UID -u SUDO_GID \
		PATH="$tmp/bin:$PATH" STUB_LOG="$log" "$@" \
		make -s -C "$root" export ENGINE="$tmp/engine" DEST="$tmp/out/$name" SYNC="cve --feed paloalto" \
		>"$log.out" 2>&1 || code=$?
}

uid=$(id -u)
gid=$(id -g)

run macos UNAME_S=Darwin
expect "macOS: exits 0" is "$code" 0
expect "macOS: the image's user (no VULNFEED_UID or GID)" has "$log" "uid=unset gid=unset"
expect "macOS: no mount options" has "$log" "opts=unset"
expect "macOS: compose.yaml only" has "$log" "args=compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto"
expect "DEST is bound by its absolute path" has "$log" "data=$tmp/out/macos "
expect "DEST is created" test -d "$tmp/out/macos"

run rootful UNAME_S=Linux STUB_ROOTLESS=false
expect "Linux rootful: ingest runs as your UID and GID" has "$log" "uid=$uid gid=$gid"
expect "Linux rootful: no SELinux, no mount options" has "$log" "opts=unset"
refuse "Linux rootful: no rootless override" has "$log" "compose.rootless.yaml"

run rootful-selinux UNAME_S=Linux STUB_ROOTLESS=false STUB_SELINUX=Enforcing
expect "Linux rootful, SELinux enforcing: :z" has "$log" "uid=$uid gid=$gid opts=:z"

run rootful-permissive UNAME_S=Linux STUB_ROOTLESS=false STUB_SELINUX=Permissive
expect "Linux, SELinux permissive: no mount options" has "$log" "opts=unset"

run rootless UNAME_S=Linux STUB_ROOTLESS=true STUB_SELINUX=Enforcing
expect "Linux rootless: keep-id override" has "$log" "args=compose -f deploy/compose.yaml -f deploy/compose.rootless.yaml run --rm ingest"
expect "Linux rootless: the image's user, mapped to yours" has "$log" "uid=unset gid=unset"
expect "Linux rootless, SELinux enforcing: :z" has "$log" "opts=:z"

run own-values UNAME_S=Linux STUB_ROOTLESS=false STUB_SELINUX=Enforcing VULNFEED_UID=1234 VULNFEED_GID=5678 VULNFEED_DATA_MOUNT_OPTS=
expect "values you set win (UID, GID)" has "$log" "uid=1234 gid=5678"
expect "an empty VULNFEED_DATA_MOUNT_OPTS you set wins" has "$log" "opts= "

run sudo UNAME_S=Linux STUB_ROOTLESS=false SUDO_UID=4321 SUDO_GID=8765
expect "under sudo: SUDO_UID and SUDO_GID" has "$log" "uid=4321 gid=8765"

run partial UNAME_S=Darwin STUB_EXIT=3
expect "ingest exit 3: export warns and succeeds" is "$code" 0
expect "ingest exit 3: the warning" has "$log.out" "was partial (exit 3)"

run failed UNAME_S=Darwin STUB_EXIT=1
refuse "ingest exit 1: export fails" is "$code" 0

if [ "$fails" -ne 0 ]; then
	echo "$fails check(s) failed" >&2
	exit 1
fi
echo "export: all checks passed"
