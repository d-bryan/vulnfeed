package status

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// DB is the part of a pgx pool or connection the store uses. Writes need the
// ingest role; List works as the serve role.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Key identifies one item's record. Feed and Release are empty where they do
// not apply.
type Key struct {
	Source, Feed, Release string
}

// RecordSuccess records a successful load finished at at: both times, the
// upstream version, and no error (spec source-status, "Ingest records each
// item's outcome").
func RecordSuccess(ctx context.Context, d DB, k Key, at time.Time, version string) error {
	_, err := d.Exec(ctx, `INSERT INTO `+db.StatusTable+`
		(source, feed, release, last_attempt_at, last_success_at, last_error, upstream_version)
		VALUES ($1, $2, $3, $4, $4, NULL, $5)
		ON CONFLICT (source, feed, release) DO UPDATE SET
		  last_attempt_at = EXCLUDED.last_attempt_at,
		  last_success_at = EXCLUDED.last_success_at,
		  last_error = NULL,
		  upstream_version = EXCLUDED.upstream_version`,
		k.Source, k.Feed, k.Release, at, version)
	if err != nil {
		return fmt.Errorf("record success for %s: %w", k, err)
	}
	return nil
}

// RecordFailure records a failed load finished at at with errText, keeping
// the last success time and the stored upstream version: the earlier data
// is still what is served, so the version stays that of the data served,
// for every source (spec source-status, "Ingest records each item's
// outcome"; harden-ingest-runs design D8, owner decision O2). An item that
// never loaded has no version. errText must already be free of secrets.
func RecordFailure(ctx context.Context, d DB, k Key, at time.Time, errText string) error {
	if errText == "" {
		errText = "unknown error"
	}
	_, err := d.Exec(ctx, `INSERT INTO `+db.StatusTable+`
		(source, feed, release, last_attempt_at, last_error)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (source, feed, release) DO UPDATE SET
		  last_attempt_at = EXCLUDED.last_attempt_at,
		  last_error = EXCLUDED.last_error`,
		k.Source, k.Feed, k.Release, at, errText)
	if err != nil {
		return fmt.Errorf("record failure for %s: %w", k, err)
	}
	return nil
}

// List returns every stored record. Nothing here deletes a record (spec
// source-status, "Status history is never erased"). Before the first ingest
// neither the table nor its schema exists, and the read answers no records:
// PostgreSQL reports both as SQLSTATE 42P01, the "never loaded" signal every
// source module reads (spec source-status, "Sources before the first
// ingest"; fix-api-data-edge-cases D3).
func List(ctx context.Context, d DB) ([]Record, error) {
	rows, err := d.Query(ctx, `SELECT source, feed, release, last_attempt_at,
		last_success_at, coalesce(last_error, ''), upstream_version
		FROM `+db.StatusTable+` ORDER BY source, feed, release`)
	if err != nil {
		if db.IsUndefinedTable(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read status records: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Record, error) {
		var r Record
		var success *time.Time
		err := row.Scan(&r.Source, &r.Feed, &r.Release, &r.LastAttemptAt, &success, &r.LastError, &r.UpstreamVersion)
		if success != nil {
			r.LastSuccessAt = *success
		}
		return r, err
	})
}

// String names the item for logs and errors: source, then feed and release
// where they apply.
func (k Key) String() string {
	s := k.Source
	for _, part := range []string{k.Feed, k.Release} {
		if part != "" {
			s += "/" + part
		}
	}
	return s
}
