package cpe

// The PostgreSQL load that the cpe source ran until owned-sqlite-storage
// phase 3. Ingest no longer calls it: only the tagged tests and the parity
// recorder do, until Task 5 deletes this file with them (ruling F4).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"
)

// schema is the PostgreSQL schema go-cpe-dictionary migrates and loads into
// (ADR-002).
const schema = "cpe"

// LoadStep fetches one feed and inserts it through upstream's driver. It
// returns how many CPEs the fetch produced, which the commit check compares
// with what the insert left behind (design D3).
type LoadStep = func(drv cpedb.DB) (fetched int, err error)

// feedSteps maps each feed to its step: upstream's fetch, then InsertCpes,
// which deletes the feed's rows and inserts the new ones in one transaction
// and rolls back on error, so a failed step keeps the feed's earlier rows
// (BR-004).
var feedSteps = func() map[string]LoadStep {
	steps := make(map[string]LoadStep, len(fetchers))
	for feed, fetch := range fetchers {
		steps[feed] = fetchStep(fetch, fetchTypes[feed])
	}
	return steps
}()

// fetchStep fetches a whole feed and inserts it as fetchType. It reports
// every CPE string fetched, current and deprecated. A fetch that yields none
// fails before InsertCpes runs, so the feed keeps its earlier rows.
func fetchStep(fetch FetchStep, fetchType models.FetchType) LoadStep {
	return func(drv cpedb.DB) (int, error) {
		cpes, err := fetch()
		if err != nil {
			return 0, fmt.Errorf("fetch: %w", err)
		}
		n := fetchedCount(&cpes)
		if n == 0 {
			return 0, errNoCPEs
		}
		if err := drv.InsertCpes(fetchType, cpes); err != nil {
			return n, fmt.Errorf("insert: %w", err)
		}
		return n, nil
	}
}

// dialect is the upstream database type for PostgreSQL.
const dialect = "postgres"

// errNotCommitted is the commit check's failure (design D3, O5).
var errNotCommitted = errors.New("the new CPEs were not committed: the earlier rows are still in place")

// maxCpeID reads the highest row ID in the CPE table before a feed's insert,
// 0 when the table is empty (design D3, "Commit check").
func maxCpeID(ctx context.Context, sourceDSN string) (int64, error) {
	n, err := tableNames()
	if err != nil {
		return 0, err
	}
	var maxID int64
	q := fmt.Sprintf("SELECT COALESCE(MAX(%s), 0) FROM %s",
		pgx.Identifier{n.id}.Sanitize(), pgx.Identifier{n.table}.Sanitize())
	err = withConn(ctx, sourceDSN, func(conn *pgx.Conn) error {
		return conn.QueryRow(ctx, q).Scan(&maxID)
	})
	if err != nil {
		return 0, fmt.Errorf("commit check: read the highest cpe row id: %w", err)
	}
	return maxID, nil
}

// checkCommitted fails when upstream's insert reported success but its
// transaction did not commit (upstream ignores Commit's result, db/rdb.go:304
// at v0.10.0). InsertCpes deletes every row of fetchType, and new rows take
// IDs above maxID from the table's sequence, so after a committed insert no
// row of fetchType has an ID at or below maxID. The per-source lock keeps
// other loads from writing meanwhile (FR-010).
func checkCommitted(ctx context.Context, sourceDSN string, fetchType models.FetchType, maxID int64, fetched int) error {
	n, err := tableNames()
	if err != nil {
		return err
	}
	q := fmt.Sprintf("SELECT COUNT(*), COUNT(*) FILTER (WHERE %s <= $2) FROM %s WHERE %s = $1",
		pgx.Identifier{n.id}.Sanitize(), pgx.Identifier{n.table}.Sanitize(), pgx.Identifier{n.fetchType}.Sanitize())
	var total, old int64
	err = withConn(ctx, sourceDSN, func(conn *pgx.Conn) error {
		return conn.QueryRow(ctx, q, string(fetchType), maxID).Scan(&total, &old)
	})
	if err != nil {
		return fmt.Errorf("commit check: count the %s rows: %w", fetchType, err)
	}
	if old > 0 {
		return errNotCommitted
	}
	// No earlier row of this fetch type is left, so the insert committed, or
	// there was nothing to keep. Rows that upstream's ConvertToModels dropped
	// leave fewer than were fetched. nvd and vuls were measured equal on real
	// data (add-cpe-module measurements); jvn never was, so it only fails on
	// zero (design D3).
	if total == 0 || (exactCount[fetchType] && total < int64(fetched)) {
		return &shortInsertError{inserted: total, fetched: fetched}
	}
	return nil
}

// shortInsertError is the commit check's failure when the insert committed
// fewer CPEs than the fetch yielded. Unlike errNotCommitted it does not say
// the earlier rows are in place: they are gone (design D3).
type shortInsertError struct {
	inserted int64
	fetched  int
}

func (e *shortInsertError) Error() string {
	return fmt.Sprintf("only part of the fetched CPEs were stored: inserted %d of %d CPEs", e.inserted, e.fetched)
}

// withConn runs f on a short-lived connection through sourceDSN.
func withConn(ctx context.Context, sourceDSN string, f func(*pgx.Conn) error) (err error) {
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := conn.Close(ctx); cerr != nil {
			err = errors.Join(err, cerr)
		}
	}()
	return f(conn)
}

// loadFeed loads one feed through sourceDSN, the ingest role's DSN with
// search_path set to the cpe schema.
func loadFeed(ctx context.Context, sourceDSN, feed string) error {
	step, ok := feedSteps[feed]
	if !ok {
		return fmt.Errorf("cpe feed %q has no load step", feed)
	}
	return loadPostgres(ctx, sourceDSN, feed, step)
}

// loadPostgres runs the sequence of upstream's commands/fetch<feed>.go at
// v0.10.0 around step (design D3):
//
//	NewDB (migrates the cpe schema) -> GetFetchMeta -> OutDated check ->
//	UpsertFetchMeta -> feed step -> LastFetchedAt -> UpsertFetchMeta
//
// Upstream ignores ctx, so cancelling stops before a feed, not inside one.
// Errors may carry the DSN; ingest redacts every recorded or logged error.
func loadPostgres(ctx context.Context, sourceDSN, feed string, step LoadStep) (err error) {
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

	fetchType, ok := fetchTypes[feed]
	if !ok {
		return fmt.Errorf("cpe feed %q has no fetch type", feed)
	}
	maxID, err := maxCpeID(ctx, sourceDSN)
	if err != nil {
		return err
	}
	fetched, err := step(drv)
	if err != nil {
		return fmt.Errorf("load cpe feed %s: %w", feed, err)
	}
	if err := checkCommitted(ctx, sourceDSN, fetchType, maxID, fetched); err != nil {
		var short *shortInsertError
		if errors.As(err, &short) {
			// The insert committed, so the stored CPEs changed: move the
			// stamp the list cache follows, as a success would (design D6).
			meta.LastFetchedAt = time.Now()
			if serr := drv.UpsertFetchMeta(meta); serr != nil {
				err = errors.Join(err, fmt.Errorf("write cpe fetch metadata: %w", serr))
			}
		}
		return fmt.Errorf("load cpe feed %s: %w", feed, err)
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cpe fetch metadata: %w", err)
	}
	return nil
}
