package cve

import (
	"context"
	"errors"
	"fmt"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
)

// feedStep fetches one feed and inserts it through drv. Each step is
// upstream's own insert, which deletes the feed's rows and inserts the new
// ones in one transaction and rolls back on error (design D3), so a failed
// step keeps the feed's earlier rows (BR-004).
type feedStep func(drv cvedb.DB) error

// feedSteps maps each feed to its step. Tests replace entries so that loads
// need no network.
var feedSteps = map[string]feedStep{}

// dialect is the upstream database type for PostgreSQL.
const dialect = "postgres"

// loadFeed loads one feed through sourceDSN, the ingest role's DSN with
// search_path set to the cve schema. It runs the sequence of upstream's
// commands/fetch<feed>.go at v0.16.2 (design D3):
//
//	NewDB (migrates the cve schema) -> GetFetchMeta -> OutDated check ->
//	UpsertFetchMeta -> feed step -> LastFetchedAt -> UpsertFetchMeta
//
// Upstream ignores ctx, so cancelling stops before a feed, not inside one.
// Errors may carry the DSN; ingest redacts every recorded or logged error.
func loadFeed(ctx context.Context, sourceDSN, feed string) (err error) {
	step, ok := feedSteps[feed]
	if !ok {
		return fmt.Errorf("cve feed %q has no load step", feed)
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	drv, err := cvedb.NewDB(dialect, sourceDSN, false, cvedb.Option{})
	if drv != nil {
		defer func() {
			if cerr := drv.CloseDB(); cerr != nil {
				err = errors.Join(err, fmt.Errorf("close cve database: %w", cerr))
			}
		}()
	}
	if err != nil {
		return fmt.Errorf("open cve database: %w", err)
	}

	meta, err := drv.GetFetchMeta()
	if err != nil {
		return fmt.Errorf("read cve fetch metadata: %w", err)
	}
	if meta.OutDated() {
		return fmt.Errorf("cve schema version %d is older than go-cve-dictionary's; drop the cve schema's tables and ingest again", meta.SchemaVersion)
	}
	// As upstream does: record the schema version before the first insert.
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cve fetch metadata: %w", err)
	}

	if err := step(drv); err != nil {
		return fmt.Errorf("load cve feed %s: %w", feed, err)
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cve fetch metadata: %w", err)
	}
	return nil
}
