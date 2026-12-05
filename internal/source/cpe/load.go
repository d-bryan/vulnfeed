package cpe

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/vulsio/go-cpe-dictionary/fetcher/jvn"
	"github.com/vulsio/go-cpe-dictionary/fetcher/nvd"
	"github.com/vulsio/go-cpe-dictionary/fetcher/vuls"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// FetchStep fetches one whole feed. Tests replace a feed's step through
// WithFetchSteps so that loads need no network.
type FetchStep = func() (models.FetchedCPEs, error)

// fetchers maps each feed to upstream's fetcher for it, as its
// commands/fetch<feed>.go calls it at v0.10.0 (design D3 table). Each
// returns the whole feed before anything is written.
var fetchers = map[string]FetchStep{
	// GHCR vuls-data-db:vuls-data-raw-nvd-api-cpe and
	// vuls-data-raw-nvd-api-cpematch, unpacked with `git restore` (CON-007).
	FeedNVD: nvd.FetchNVD,
	// raw.githubusercontent.com/vulsio/go-cpe-dictionary/master/annotation/vuls.json.
	FeedVuls: vuls.FetchVuls,
	// jvndb.jvn.jp RSS, one file per year from 2002.
	FeedJVN: jvn.FetchJVN,
}

// fetchTypes maps each feed to the fetch type upstream's converter is given
// (models/models.go at v0.10.0; the vuls feed's is "vls"). It picks how a
// CPE string is unbound: jvn's are 2.2 URIs, the others formatted strings.
var fetchTypes = map[string]models.FetchType{
	FeedNVD:  models.NVD,
	FeedVuls: models.Vuls,
	FeedJVN:  models.JVN,
}

// exactCount holds the fetch types whose converted count must equal the
// fetched count. nvd and vuls were measured equal on real data
// (add-cpe-module measurements); jvn never was, so it only fails on zero
// (design D3).
var exactCount = map[models.FetchType]bool{models.NVD: true, models.Vuls: true}

// insertBatch bounds the rows of one build transaction (store.Batcher). It
// is a variable so a test can cross a batch boundary with a small fixture.
var insertBatch = store.DefaultBatch

// errNoCPEs is the empty-fetch failure (design D2): a fetch that yields no
// CPE string fails before anything is written, so the feed keeps its
// published generation.
var errNoCPEs = errors.New("no CPEs fetched")

// errNoStorableCPEs is the empty-load failure after skipping (owner
// decision 2026-12-05): every converted row was refused by checkStorable,
// so the load would publish an empty generation. It fails instead, as an
// empty fetch does, and the feed keeps its published generation.
var errNoStorableCPEs = errors.New("no storable CPEs")

// loadSummaryMsg is the message of the line each load logs with its counts.
const loadSummaryMsg = "cpe rows stored"

// shortConvertError is the count guard's failure: upstream's converter
// returned fewer rows than the fetch held CPE strings. With checkConvertible
// in front, every entry holds one string that unbinds, and upstream's
// converter returns one row for each, so the guard fails only if a go-cpe
// change breaks that. The entries it used to catch, several strings in one
// entry or one that does not unbind, are refused before conversion, since
// the converter crashes on them (owner default A). The build is discarded,
// so the published generation stays.
type shortConvertError struct {
	converted, fetched int
}

func (e *shortConvertError) Error() string {
	return fmt.Sprintf("only part of the fetched CPEs converted: %d of %d CPEs", e.converted, e.fetched)
}

// StoreItem implements ingest.FileSource: each feed is its own item file.
func (s *Source) StoreItem(it ingest.Item) string { return storeItem(it.Feed) }

// SchemaVersion implements ingest.FileSource.
func (s *Source) SchemaVersion() int { return storeSchemaVersion }

// step returns the fetch step of feed: the one WithFetchSteps gave, or
// upstream's fetcher.
func (s *Source) step(feed string) (FetchStep, error) {
	if step, ok := s.steps[feed]; ok {
		return step, nil
	}
	if fetch, ok := fetchers[feed]; ok {
		return fetch, nil
	}
	return nil, fmt.Errorf("cpe feed %q has no fetch step", feed)
}

// LoadFile implements ingest.FileSource: it fetches one feed and writes its
// rows into b, which ingest publishes as the feed's new generation. Nothing
// is written for a fetch that fails or yields no CPE string, and any later
// failure discards the build, so the feed keeps its published generation.
// go-cpe's fetchers ignore ctx, so cancelling stops before the fetch or
// between chunks, not inside a fetch.
func (s *Source) LoadFile(ctx context.Context, b *store.Build, it ingest.Item) (store.Meta, error) {
	if err := ctx.Err(); err != nil {
		return store.Meta{}, err
	}
	fetch, err := s.step(it.Feed)
	if err != nil {
		return store.Meta{}, err
	}
	cpes, err := fetch()
	if err != nil {
		return store.Meta{}, fmt.Errorf("fetch cpe feed %s: %w", it.Feed, err)
	}
	if fetchedCount(&cpes) == 0 {
		return store.Meta{}, fmt.Errorf("cpe feed %s: %w", it.Feed, errNoCPEs)
	}
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		return store.Meta{}, fmt.Errorf("create the cpe table: %w", err)
	}
	rows, err := writeFeed(ctx, b.DB, it.Feed, &cpes)
	if err != nil {
		return store.Meta{}, err
	}
	return store.Meta{UpstreamVersion: upstreamVersion(), Records: rows}, nil
}

// fetchedCount counts the CPE strings of both lists of cpes.
func fetchedCount(cpes *models.FetchedCPEs) int {
	n := 0
	for _, list := range [][]models.FetchedCPE{cpes.CPEs, cpes.Deprecated} {
		for _, c := range list {
			n += len(c.CPEs)
		}
	}
	return n
}

// writeFeed converts cpes as feed and writes every row into db, whose table
// schemaSQL created, in transactions of at most insertBatch rows. It returns
// the rows written. A row that checkStorable refuses is skipped and counted
// (owner decision 2026-12-05, skip and count). After the last chunk the
// count guard runs over the converted rows, skipped ones included: nvd and
// vuls need every fetched CPE converted, jvn at least one. A load that
// skips every row fails (errNoStorableCPEs). Each chunk's fetched entries
// are dropped once written (convertChunks). The first error stops it; the
// caller discards the build.
func writeFeed(ctx context.Context, db *sql.DB, feed string, cpes *models.FetchedCPEs) (rows int64, err error) {
	fetchType, ok := fetchTypes[feed]
	if !ok {
		return 0, fmt.Errorf("cpe feed %q has no fetch type", feed)
	}
	// Counted before convertChunks zeroes the entries it reads.
	fetched := fetchedCount(cpes)
	if err := checkConvertible(cpes, fetchType); err != nil {
		return 0, fmt.Errorf("cpe feed %s: %w", feed, err)
	}

	q, err := sqlitedb.Prepare(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("prepare the cpe insert: %w", err)
	}
	defer func() { _ = q.Close() }() // statements on a build that is published or discarded next
	bt := store.NewBatcher(db, insertBatch, q.WithTx)
	defer bt.Rollback()

	var skipped skipTally
	converted, err := convertChunks(ctx, cpes, fetchType, func(chunk []models.CategorizedCpe) error {
		for i := range chunk {
			row := insertParams(&chunk[i])
			if err := checkStorable(row); err != nil {
				skipped.add(row, err)
				continue
			}
			tq, err := bt.Row(ctx)
			if err != nil {
				return err
			}
			if err := tq.InsertCpe(ctx, row); err != nil {
				return fmt.Errorf("insert %q: %w", shorten(row.CpeFs), err)
			}
			rows++
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("cpe feed %s: %w", feed, err)
	}
	if err := bt.Commit(); err != nil {
		return 0, err
	}
	if converted == 0 || (exactCount[fetchType] && converted != fetched) {
		return 0, fmt.Errorf("cpe feed %s: %w", feed, &shortConvertError{converted: converted, fetched: fetched})
	}
	if rows == 0 {
		return 0, fmt.Errorf("cpe feed %s: %w: %d skipped, such as %s", feed, errNoStorableCPEs, skipped.count, skipped.sample())
	}
	// Logged only once every guard has passed, so a load they fail never
	// shows a line that reads as stored rows.
	if skipped.count > 0 {
		slog.Default().Warn("cpe rows that cannot be stored were skipped", "source", Name, "feed", feed,
			"skipped_unstorable", skipped.count, "examples", skipped.sample())
	}
	slog.Default().Info(loadSummaryMsg, "source", Name, "feed", feed, "rows", rows, "skipped_unstorable", skipped.count)
	return rows, nil
}

// skipExamples bounds the skipped rows a load names, so a feed with many
// never floods the log or the status record.
const skipExamples = 3

// skipTally counts the rows checkStorable refused and keeps the first few,
// each as its formatted string and the reason. %q keeps a sample valid
// UTF-8 whatever bytes the row holds.
type skipTally struct {
	count    int64
	examples []string
}

func (s *skipTally) add(row sqlitedb.InsertCpeParams, err error) {
	s.count++
	if len(s.examples) < skipExamples {
		s.examples = append(s.examples, fmt.Sprintf("%q (%v)", shorten(row.CpeFs), err))
	}
}

func (s *skipTally) sample() string { return strings.Join(s.examples, " | ") }

// insertParams is c as a cpe row: the columns the reads use.
func insertParams(c *models.CategorizedCpe) sqlitedb.InsertCpeParams {
	p := sqlitedb.InsertCpeParams{
		Vendor: c.Vendor, Product: c.Product, CpeUri: c.CpeURI, CpeFs: c.CpeFS, Title: c.Title,
	}
	if c.Deprecated {
		p.Deprecated = 1
	}
	return p
}

// checkStorable refuses a row with a NUL byte or invalid UTF-8 in a text
// column, naming the column. PostgreSQL refused such a value; SQLite would
// store it, but the cursor keys join columns with a NUL separator (keySep,
// order.go), and impossibleValue (api.go) answers a path value holding
// either as matching nothing without a read (Review focus 5), so such a row
// must never be stored. writeFeed skips and counts it (owner decision
// 2026-12-05); PostgreSQL failed the item instead. Other PostgreSQL limits,
// such as go-cpe's varchar(255), are not reproduced (phase 2 ruling A).
func checkStorable(row sqlitedb.InsertCpeParams) error {
	for _, c := range [...]struct{ name, value string }{
		{"vendor", row.Vendor},
		{"product", row.Product},
		{"cpe_uri", row.CpeUri},
		{"cpe_fs", row.CpeFs},
		{"title", row.Title},
	} {
		if strings.IndexByte(c.value, 0) >= 0 {
			return fmt.Errorf("the %s holds a NUL byte", c.name)
		}
		if !utf8.ValidString(c.value) {
			return fmt.Errorf("the %s is not valid UTF-8", c.name)
		}
	}
	return nil
}
