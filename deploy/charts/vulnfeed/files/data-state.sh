#!/bin/sh
# Does the vulnfeed database hold data yet, or is a load already running? Runs
# in the postgres image, which has psql. "Has data" means meta.source_status
# (vulnfeed's status table) has a row with last_success_at set. A database
# never prepared has no such table, and counts as no data.
#
# "A load is running" means some session holds a vulnfeed advisory lock:
# namespace 0x76666564 (vulnfeed's db.AdvisoryLockNamespace), taken per
# source by ingest and by its schema Prepare. pg_locks is readable by any
# role. This keeps a second first-load Job (an upgrade during the first load
# creates one per revision) from loading beside the first.
#
#   data-state.sh check <marker>
#     The first-load Job's check-loaded step. With data, or with a load
#     running, it creates <marker>, and ingest-run.sh then skips every load.
#     Otherwise it does nothing. Exit 0 either way; 2 when the database can't
#     be queried.
#
# The connection comes from libpq's environment: PGHOST, PGPORT, PGDATABASE,
# PGUSER, PGPASSWORD and PGSSLMODE. PSQL_BIN overrides psql for tests.
#
# POSIX sh: it runs under dash.
set -u

query() {
	"${PSQL_BIN:-psql}" -XtAq -v ON_ERROR_STOP=1 -c "$1"
}

# has_data: 0 with data, 1 without, 2 when the query fails.
has_data() {
	table=$(query "SELECT to_regclass('meta.source_status') IS NOT NULL") || return 2
	[ "$table" = t ] || return 1
	loaded=$(query "SELECT EXISTS (SELECT 1 FROM meta.source_status WHERE last_success_at IS NOT NULL)") || return 2
	[ "$loaded" = t ] || return 1
	return 0
}

# load_running: 0 when a vulnfeed advisory lock is held in this database, 1
# when none is, 2 when the query fails. Two-key advisory locks show the first
# key as classid and objsubid 2.
load_running() {
	held=$(query "SELECT EXISTS (SELECT 1 FROM pg_locks WHERE locktype = 'advisory' AND classid = 1986421092 AND objsubid = 2 AND database = (SELECT oid FROM pg_database WHERE datname = current_database()))") || return 2
	[ "$held" = t ] || return 1
	return 0
}

where="${PGHOST:-}/${PGDATABASE:-}"

case ${1:-} in
check)
	marker=${2:?usage: data-state.sh check <marker>}
	rc=0
	has_data || rc=$?
	if [ "$rc" -eq 1 ]; then
		rc=0
		load_running || rc=$?
		case $rc in
		0)
			: >"$marker"
			echo "a load is already running: skipping the first load"
			exit 0
			;;
		1)
			echo "no data yet: loading"
			exit 0
			;;
		esac
	elif [ "$rc" -eq 0 ]; then
		: >"$marker"
		echo "data already loaded: skipping the first load"
		exit 0
	fi
	echo "data-state: cannot query $where; see the psql error above" >&2
	exit 2
	;;
*)
	echo "usage: data-state.sh check <marker>" >&2
	exit 2
	;;
esac
