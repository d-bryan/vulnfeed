package ingest

import (
	"context"
	"fmt"
	"hash/crc32"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// reservedLockKeys returns the advisory-lock keys that db.Prepare reserves;
// a variable so tests can force a collision.
var reservedLockKeys = db.PrepareLockKeys

// LockKeys returns the two advisory-lock keys of source: the vulnfeed
// namespace (db.AdvisoryLockNamespace) and the CRC-32 of the source name.
func LockKeys(source string) (namespace, key int32) {
	return db.AdvisoryLockNamespace, int32(crc32.ChecksumIEEE([]byte(source))) //nolint:gosec // a hash, wrapped into int4 on purpose
}

// tryLock takes source's session-level advisory lock on conn without
// waiting (spec ingest-runs, "One run per source at a time"; design D3). The
// lock lasts until unlock or the end of the session, so a killed process
// releases it when PostgreSQL closes its connection.
func tryLock(ctx context.Context, conn *pgx.Conn, source string) (bool, error) {
	k1, k2 := LockKeys(source)
	var ok bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1, $2)`, k1, k2).Scan(&ok); err != nil {
		return false, fmt.Errorf("take the ingest lock of source %s: %w", source, err)
	}
	return ok, nil
}

// unlock releases source's advisory lock on conn.
func unlock(ctx context.Context, conn *pgx.Conn, source string) {
	k1, k2 := LockKeys(source)
	_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock($1, $2)`, k1, k2)
}
