package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// StatusTable holds one row per source, feed and release: ingest outcomes
// only, never a derived state (spec source-status; add-ingest-framework
// design D4). An empty feed or release means "not applicable", because
// primary-key columns cannot be null.
const StatusTable = StatusSchema + ".source_status"

const statusTableDDL = `CREATE TABLE IF NOT EXISTS ` + StatusTable + ` (
  source           text        NOT NULL,
  feed             text        NOT NULL DEFAULT '',
  release          text        NOT NULL DEFAULT '',
  last_attempt_at  timestamptz NOT NULL,
  last_success_at  timestamptz,
  last_error       text,
  upstream_version text        NOT NULL DEFAULT '',
  PRIMARY KEY (source, feed, release)
)`

// AdvisoryLockNamespace is the first key of every vulnfeed advisory lock:
// ASCII "vfed" (add-ingest-framework design D3). The ingest lock of each
// source uses it with the CRC-32 of the source name as the second key.
const AdvisoryLockNamespace int32 = 0x76666564

// prepareLockKey is the second key of Prepare's lock, reserved: no source
// may use it (ingest.CheckSources; harden-ingest-runs design D7).
const prepareLockKey int32 = 0

// PrepareLockKeys returns the two advisory-lock keys that serialize
// concurrent preparations.
func PrepareLockKeys() (namespace, key int32) {
	return AdvisoryLockNamespace, prepareLockKey
}

// Prepare readies the database for ingest, as the ingest role, in one
// transaction (spec database-setup; add-local-deployment design D7), under
// an advisory lock that serializes concurrent preparations:
//
//   - default privileges, so serveRole can use every schema and read every
//     table the ingest role creates from now on;
//   - every schema in Schemas, created if missing;
//   - USAGE on each schema and SELECT on the tables already in it, for
//     anything created before the default privileges existed;
//   - the status table StatusTable, created if missing (add-ingest-framework
//     design D4).
//
// It is idempotent and creates nothing in public. Errors describe the
// connection without its password.
func Prepare(ctx context.Context, ingestDSN, serveRole string) error {
	conn, err := pgx.Connect(ctx, ingestDSN)
	if err != nil {
		return fmt.Errorf("prepare database: connect to %s: %w", Describe(ingestDSN), err)
	}
	defer func() { _ = conn.Close(ctx) }()

	role := pgx.Identifier{serveRole}.Sanitize()
	stmts := []string{
		"ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS TO " + role,
		"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO " + role,
	}
	for _, s := range Schemas() {
		schema := pgx.Identifier{s}.Sanitize()
		stmts = append(stmts,
			"CREATE SCHEMA IF NOT EXISTS "+schema,
			"GRANT USAGE ON SCHEMA "+schema+" TO "+role,
			"GRANT SELECT ON ALL TABLES IN SCHEMA "+schema+" TO "+role,
		)
	}
	// Created after the default privileges, so serveRole can read it.
	stmts = append(stmts, statusTableDDL)

	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		// Concurrent preparations run one after another: two ingest
		// processes starting together would otherwise race on the same
		// catalog rows (spec database-setup, "Concurrent preparations are
		// serialized"; harden-ingest-runs design D7). The lock waits, and
		// ends with the transaction.
		k1, k2 := PrepareLockKeys()
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, $2)`, k1, k2); err != nil {
			return fmt.Errorf("take the preparation lock: %w", err)
		}
		for _, stmt := range stmts {
			if _, err := tx.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("%s: %w", stmt, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("prepare database %s: %w", Describe(ingestDSN), err)
	}
	return nil
}
