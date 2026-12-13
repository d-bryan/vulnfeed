package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Meta describes one published generation of one item. It is the single row
// of the generation's meta table.
type Meta struct {
	Module           string
	Item             string
	SchemaVersion    int
	CodeVersion      string
	UpstreamVersion  string
	UpstreamRevision string
	Generation       string
	LoadedAt         time.Time
	Records          int64
}

const metaDDL = `CREATE TABLE meta (
  singleton         INTEGER PRIMARY KEY CHECK (singleton = 1),
  module            TEXT NOT NULL CHECK (module IN ('cve','cpe','oval','msrc')),
  item              TEXT NOT NULL,
  schema_version    INTEGER NOT NULL,
  code_version      TEXT NOT NULL,
  upstream_version  TEXT NOT NULL,
  upstream_revision TEXT NOT NULL,
  generation        TEXT NOT NULL,
  loaded_at         TEXT NOT NULL,   -- RFC 3339, UTC
  records           INTEGER NOT NULL
) STRICT`

const metaInsert = `INSERT INTO meta (singleton, module, item, schema_version, code_version,
  upstream_version, upstream_revision, generation, loaded_at, records)
VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

const metaSelect = `SELECT module, item, schema_version, code_version, upstream_version,
  upstream_revision, generation, loaded_at, records FROM meta WHERE singleton = 1`

// writeMeta creates the meta table in db and stores m in it.
func writeMeta(ctx context.Context, db *sql.DB, m Meta) error {
	if _, err := db.ExecContext(ctx, metaDDL); err != nil {
		return fmt.Errorf("create meta table: %w", err)
	}
	loaded := m.LoadedAt
	if loaded.IsZero() {
		loaded = time.Now()
	}
	_, err := db.ExecContext(ctx, metaInsert, m.Module, m.Item, m.SchemaVersion, m.CodeVersion,
		m.UpstreamVersion, m.UpstreamRevision, m.Generation,
		loaded.UTC().Format(time.RFC3339Nano), m.Records)
	if err != nil {
		return fmt.Errorf("insert meta row: %w", err)
	}
	return nil
}

// readMeta reads the meta row of the database db.
func readMeta(ctx context.Context, db *sql.DB) (Meta, error) {
	var (
		m      Meta
		loaded string
	)
	err := db.QueryRowContext(ctx, metaSelect).Scan(&m.Module, &m.Item, &m.SchemaVersion,
		&m.CodeVersion, &m.UpstreamVersion, &m.UpstreamRevision, &m.Generation, &loaded, &m.Records)
	if err != nil {
		return Meta{}, fmt.Errorf("read meta row: %w", err)
	}
	m.LoadedAt, err = time.Parse(time.RFC3339Nano, loaded)
	if err != nil {
		return Meta{}, fmt.Errorf("parse meta loaded_at %q: %w", loaded, err)
	}
	return m, nil
}
