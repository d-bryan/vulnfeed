package cpe

import (
	"context"
	"errors"
	"fmt"
	"time"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
)

// LoadStep fetches one feed and inserts it through upstream's driver. It
// returns how many CPEs the fetch produced, which the commit check compares
// with what the insert left behind (design D3).
type LoadStep = func(drv cpedb.DB) (fetched int, err error)

// feedSteps maps each feed to its step, as upstream's commands/fetch<feed>.go
// runs it at v0.10.0 (design D3 table). Each step is upstream's own fetch
// followed by InsertCpes, which deletes the feed's rows and inserts the new
// ones in one transaction and rolls back on error, so a failed step keeps
// the feed's earlier rows (BR-004). Tests replace entries so that loads need
// no network.
var feedSteps = map[string]LoadStep{}

// dialect is the upstream database type for PostgreSQL.
const dialect = "postgres"

// loadFeed loads one feed through sourceDSN, the ingest role's DSN with
// search_path set to the cpe schema.
func loadFeed(ctx context.Context, sourceDSN, feed string) error {
	step, ok := feedSteps[feed]
	if !ok {
		return fmt.Errorf("cpe feed %q has no load step", feed)
	}
	return loadWith(ctx, sourceDSN, feed, step)
}

// loadWith runs the sequence of upstream's commands/fetch<feed>.go at
// v0.10.0 around step (design D3):
//
//	NewDB (migrates the cpe schema) -> GetFetchMeta -> OutDated check ->
//	UpsertFetchMeta -> feed step -> LastFetchedAt -> UpsertFetchMeta
//
// Upstream ignores ctx, so cancelling stops before a feed, not inside one.
// Errors may carry the DSN; ingest redacts every recorded or logged error.
func loadWith(ctx context.Context, sourceDSN, feed string, step LoadStep) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}

	drv, err := cpedb.NewDB(dialect, sourceDSN, false, cpedb.Option{})
	if drv != nil {
		// Upstream's commands never close it.
		defer func() {
			if cerr := drv.CloseDB(); cerr != nil {
				err = errors.Join(err, fmt.Errorf("close cpe database: %w", cerr))
			}
		}()
	}
	if err != nil {
		return fmt.Errorf("open cpe database: %w", err)
	}

	meta, err := drv.GetFetchMeta()
	if err != nil {
		return fmt.Errorf("read cpe fetch metadata: %w", err)
	}
	if meta.OutDated() {
		return fmt.Errorf("cpe schema version %d is older than go-cpe-dictionary's; drop the cpe schema's tables and ingest again", meta.SchemaVersion)
	}
	// As upstream does: record the schema version before the first insert.
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cpe fetch metadata: %w", err)
	}

	if _, err := step(drv); err != nil {
		return fmt.Errorf("load cpe feed %s: %w", feed, err)
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cpe fetch metadata: %w", err)
	}
	return nil
}
