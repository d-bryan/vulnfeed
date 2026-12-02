#!/bin/sh
# Runs one ingest entry of the vulnfeed-ingest Job (one init container each):
#
#   ingest-run.sh <ingest args...>
#
# runs `vulnfeed --config=/etc/vulnfeed/config.yaml ingest <args...>`.
# vulnfeed exits 3 on partial success: some items loaded, some skipped and
# flagged. The Job treats that as done, so it neither retries nor stops the
# entries after it, but says so on stderr. Every other exit code passes
# through: 1 (nothing loaded, or the source is busy) and 2 (bad config) fail
# the Job.
#
# In the first-load Job, check-loaded leaves a marker when the database
# already has data (files/data-state.sh). Every entry then skips, so a
# re-created Job never loads again; the refresh CronJob has no marker.
#
# POSIX sh: it runs in the Debian-based ingest image. VULNFEED_BIN and
# VULNFEED_LOADED_MARKER override the binary and the marker for tests.
set -u

if [ -e "${VULNFEED_LOADED_MARKER:-/run/vulnfeed/loaded}" ]; then
	echo "skipped: $* (data already loaded)" >&2
	exit 0
fi

rc=0
"${VULNFEED_BIN:-/usr/local/bin/vulnfeed}" --config=/etc/vulnfeed/config.yaml ingest "$@" || rc=$?

if [ "$rc" -eq 3 ]; then
	echo "WARNING: partial ingest: $*" >&2
	exit 0
fi
exit "$rc"
