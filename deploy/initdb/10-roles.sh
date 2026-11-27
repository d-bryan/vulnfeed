#!/usr/bin/env bash
# First-run hook for the official PostgreSQL image: it runs executable
# scripts in /docker-entrypoint-initdb.d once, on an empty data directory.
# Creates the vulnfeed roles from deploy/sql/roles.sql, which compose mounts
# read-only at /vulnfeed/sql. The script reads the two role passwords from
# this container's environment (psql inherits it), so they are never in psql's
# argument list.
set -euo pipefail

: "${VULNFEED_INGEST_PASSWORD:?VULNFEED_INGEST_PASSWORD must be set}"
: "${VULNFEED_SERVE_PASSWORD:?VULNFEED_SERVE_PASSWORD must be set}"

psql --no-psqlrc \
	--username "$POSTGRES_USER" \
	--dbname "$POSTGRES_DB" \
	-v ON_ERROR_STOP=1 \
	-f /vulnfeed/sql/roles.sql
