#!/usr/bin/env bash
# PostgreSQL first-run hook of the integration stack (add-integration-testing
# design D3), after 10-roles.sh has created the roles and granted them
# "vulnfeed": create "vulnfeed_partial", grant it with the pinned roles.sql
# (which grants on psql's DBNAME, the database it is connected to), and restore
# the local snapshot's two dumps.
set -euo pipefail

psql --no-psqlrc --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -v ON_ERROR_STOP=1 \
	-c 'CREATE DATABASE vulnfeed_partial'
psql --no-psqlrc --username "$POSTGRES_USER" --dbname vulnfeed_partial -v ON_ERROR_STOP=1 \
	-f /vulnfeed/sql/roles.sql

restore() {
	echo "20-fixtures.sh: restoring $1 into $2"
	pg_restore --username "$POSTGRES_USER" --dbname "$2" --exit-on-error "/fixtures/$1"
}
restore fixtures.dump vulnfeed
restore fixtures-partial.dump vulnfeed_partial
echo "20-fixtures.sh: both dumps restored"
