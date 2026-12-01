#!/bin/sh
# Does the vulnfeed database hold data yet? Runs in the postgres image, which
# has psql. "Has data" means meta.source_status (vulnfeed's status table) has
# a row with last_success_at set. A database never prepared has no such
# table, and counts as no data.
#
#   data-state.sh check <marker>
#     The first-load Job's check-loaded step. With data, it creates <marker>,
#     and ingest-run.sh then skips every load. Without data, it does nothing.
#     Exit 0 either way; 2 when the database can't be queried.
#   data-state.sh wait
#     serve's wait-for-data step. Loops until there is data, then exits 0.
#     Query errors are logged and retried.
#
# The connection comes from libpq's environment: PGHOST, PGPORT, PGDATABASE,
# PGUSER, PGPASSWORD and PGSSLMODE. PSQL_BIN overrides psql, and
# WAIT_INTERVAL (seconds, default 5) the pause between tries, for tests.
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

where="${PGHOST:-}/${PGDATABASE:-}"

case ${1:-} in
check)
	marker=${2:?usage: data-state.sh check <marker>}
	rc=0
	has_data || rc=$?
	case $rc in
	0)
		: >"$marker"
		echo "data already loaded: skipping the first load"
		;;
	1) echo "no data yet: loading" ;;
	*)
		echo "data-state: cannot query $where; see the psql error above" >&2
		exit 2
		;;
	esac
	;;
wait)
	interval=${WAIT_INTERVAL:-5}
	last=0
	while :; do
		rc=0
		has_data || rc=$?
		if [ "$rc" -eq 0 ]; then
			echo "data found in $where"
			exit 0
		fi
		now=$(date +%s)
		if [ $((now - last)) -ge 60 ]; then
			if [ "$rc" -eq 2 ]; then
				echo "waiting for data in $where (the query failed; retrying)"
			else
				echo "waiting for data in $where (the first load hasn't finished an item yet)"
			fi
			last=$now
		fi
		sleep "$interval"
	done
	;;
*)
	echo "usage: data-state.sh check <marker> | wait" >&2
	exit 2
	;;
esac
