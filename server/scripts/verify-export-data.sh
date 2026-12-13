#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

DATA_DIR="$(dirname $SCRIPT_DIR)/data"

# 1. Convert all SQLite databases to rollback journal mode and compact pages
find "$DATA_DIR" -type f -name '*.sqlite' | sort | while read -r db; do
  sqlite3 "$db" <<'SQL'
PRAGMA wal_checkpoint(TRUNCATE);
PRAGMA journal_mode = DELETE;
PRAGMA page_size = 4096;
VACUUM;
PRAGMA optimize;
SQL
  sqlite3 "$db" "PRAGMA integrity_check;" | grep -qx "ok"
done

# 2. Verify every CURRENT pointer resolves to an existing .sqlite file
find "$DATA_DIR" -name 'CURRENT' | sort | while read -r ptr; do
  dir="$(dirname "$ptr")"
  if [ -L "$ptr" ]; then
    target="$(readlink "$ptr")"
  else
    target="$(tr -d '[:space:]' < "$ptr")"
  fi
  test -f "$dir/$target"
done

# 3. Generate a deterministic manifest covering databases, pointers, and status JSONs
(
  cd "$DATA_DIR"
  find . -type f ! -name 'SHA256SUMS' | sort | xargs sha256sum > SHA256SUMS
  find . -type l | sort | xargs -r stat -c '%N' >> SHA256SUMS
)
