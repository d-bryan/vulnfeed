package cve

import (
	"context"
	"fmt"

	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// StoreItem implements ingest.FileSource: each feed is its own item file.
func (s *Source) StoreItem(it ingest.Item) string { return storeItem(it.Feed) }

// SchemaVersion implements ingest.FileSource.
func (s *Source) SchemaVersion() int { return storeSchemaVersion }

// step returns the fetch step of feed: the one WithFetchSteps gave, or the
// default one.
func (s *Source) step(feed string) (FetchStep, error) {
	if step, ok := s.steps[feed]; ok {
		return step, nil
	}
	if step, ok := defaultSteps[feed]; ok {
		return step, nil
	}
	return nil, fmt.Errorf("cve feed %q has no fetch step", feed)
}

// LoadFile implements ingest.FileSource: it fetches one feed and writes its
// records into b, which ingest publishes as the feed's new generation. A
// fetch that fails, emits no record, or leaves no record stored fails the
// item; the build is then discarded, so the feed keeps its published
// generation (BR-004; guard-empty-loads D2, D5, now before publish).
// go-cve's fetchers ignore ctx, so cancelling stops between years and
// records, not inside a download.
func (s *Source) LoadFile(ctx context.Context, b *store.Build, it ingest.Item) (store.Meta, error) {
	if err := ctx.Err(); err != nil {
		return store.Meta{}, err
	}
	step, err := s.step(it.Feed)
	if err != nil {
		return store.Meta{}, err
	}
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		return store.Meta{}, fmt.Errorf("create the cve tables: %w", err)
	}
	w, err := newWriter(ctx, b.DB, it.Feed, b.Warn)
	if err != nil {
		return store.Meta{}, err
	}
	defer w.release()
	if err := step(ctx, w.Add); err != nil {
		return store.Meta{}, fmt.Errorf("load cve feed %s: %w", it.Feed, err)
	}
	if err := w.Close(); err != nil {
		return store.Meta{}, fmt.Errorf("load cve feed %s: %w", it.Feed, err)
	}
	if w.Emitted() == 0 {
		return store.Meta{}, fmt.Errorf("no %s records fetched", it.Feed)
	}
	if w.Records() == 0 {
		return store.Meta{}, fmt.Errorf("%s holds no records after the load", it.Feed)
	}
	return store.Meta{UpstreamVersion: upstreamVersion(), Records: w.Records()}, nil
}
