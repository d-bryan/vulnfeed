#!/usr/bin/env bash
# PostgreSQL first-run hook of the snapshot build and the integration stack
# (add-integration-testing design D2, D3). It runs the server's pinned
# 10-roles.sh, mounted at /vulnfeed/initdb, in its own shell: the pin writes
# role files with mode 644, and the entrypoint would source a non-executable
# script into its own shell, set -u included. The pinned script creates the
# vulnfeed roles and grants them the database POSTGRES_DB.
set -euo pipefail
bash /vulnfeed/initdb/10-roles.sh
