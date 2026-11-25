#!/usr/bin/env bash
# First-run hook for the official PostgreSQL image: it runs executable
# scripts in /docker-entrypoint-initdb.d once, on an empty data directory.
# Creates the vulnfeed roles from deploy/sql/roles.sql, which compose mounts
# read-only at /vulnfeed/sql.
set -euo pipefail

: "${VULNFEED_INGEST_PASSWORD:?VULNFEED_INGEST_PASSWORD must be set}"
: "${VULNFEED_SERVE_PASSWORD:?VULNFEED_SERVE_PASSWORD must be set}"

psql --no-psqlrc \
	--username "$POSTGRES_USER" \
	--dbname "$POSTGRES_DB" \
	-v ON_ERROR_STOP=1 \
	-v ingest_password="$VULNFEED_INGEST_PASSWORD" \
	-v serve_password="$VULNFEED_SERVE_PASSWORD" \
	-f /vulnfeed/sql/roles.sql
