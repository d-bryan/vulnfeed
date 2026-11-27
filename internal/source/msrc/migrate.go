package msrc

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// migration is one schema step. Table names are unqualified: ingest runs it
// on the DSN whose search_path is msrc, so the tables land in msrc only
// (ADR-002; design D5).
type migration struct {
	version int
	sql     string
}

// migrations is every step, in order. A change to what Load stores, beyond
// upstream's model (which the code pin covers), must come with a new step,
// which may be a no-op, so that the recorded schema version changes and the
// skip rule reloads (fix-api-data-edge-cases D5). Version 1 is design D4: one row per
// record holding upstream's JSON, one row per superseded KB, and the commit
// the loaded data came from.
var migrations = []migration{
	{1, `
CREATE TABLE vulnerabilities (
  cve_id text  PRIMARY KEY,
  record jsonb NOT NULL
);
CREATE TABLE kb_supersedence (
  kb_id         text   PRIMARY KEY,
  superseded_by text[] NOT NULL
);
CREATE TABLE load_meta (
  singleton  bool        PRIMARY KEY DEFAULT true CHECK (singleton),
  commit_sha text        NOT NULL,
  loaded_at  timestamptz NOT NULL
);`},
	// Version 2 records, next to the data commit, the windows-vuln-feed code
	// pin and the schema version the rows were stored with, so the skip rule
	// reloads when either changed (fix-api-data-edge-cases D5, O2). A row
	// stored before version 2 gets the defaults, which match nothing: the next
	// run reloads once.
	{2, `
ALTER TABLE load_meta ADD COLUMN code_version   text NOT NULL DEFAULT '';
ALTER TABLE load_meta ADD COLUMN schema_version int  NOT NULL DEFAULT 0;`},
}

// latestVersion is the highest version this binary knows.
func latestVersion() int { return migrations[len(migrations)-1].version }

// migrate applies the pending steps in one transaction, as the ingest role.
// Only Load calls it, under the source's advisory lock, so two runs never
// migrate at once; serve never does (spec msrc-source, "Serve reads MSRC
// data without writing"). A database at a higher version than the binary
// knows fails, naming both.
func migrate(ctx context.Context, conn *pgx.Conn) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
  version    int         PRIMARY KEY,
  applied_at timestamptz NOT NULL
)`); err != nil {
			return fmt.Errorf("migrate msrc: %w", err)
		}
		var current int
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(version), 0) FROM schema_migrations`).Scan(&current); err != nil {
			return fmt.Errorf("migrate msrc: %w", err)
		}
		if current > latestVersion() {
			return fmt.Errorf("migrate msrc: the database is at schema version %d, but this binary knows only up to version %d; use a newer vulnfeed",
				current, latestVersion())
		}
		for _, m := range migrations {
			if m.version <= current {
				continue
			}
			if _, err := tx.Exec(ctx, m.sql); err != nil {
				return fmt.Errorf("migrate msrc to version %d: %w", m.version, err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES ($1, now())`, m.version); err != nil {
				return fmt.Errorf("migrate msrc to version %d: %w", m.version, err)
			}
		}
		return nil
	})
}
