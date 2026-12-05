package cve

// The PostgreSQL load path, kept only for the tagged tests and the parity
// recorder until owned-sqlite-storage phase 4 Task 6 deletes it. ingest
// loads every feed through LoadFile (load.go).

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/fetcher/cisco"
	"github.com/vulsio/go-cve-dictionary/fetcher/euvd"
	"github.com/vulsio/go-cve-dictionary/fetcher/fortinet"
	"github.com/vulsio/go-cve-dictionary/fetcher/paloalto"
	"github.com/vulsio/go-cve-dictionary/fetcher/vulncheck"
	"github.com/vulsio/go-cve-dictionary/models"
)

// feedStep fetches one feed and inserts it through drv. Each step ends in
// upstream's own insert, which deletes the feed's rows and inserts the new
// ones in one transaction (design D3). That transaction is what keeps the
// feed's earlier rows when a step fails (BR-004), but not through a rollback:
// at v0.16.2 InsertEuvd, InsertCisco, InsertPaloalto and InsertFortinet return
// on an iterator or insert error without tx.Rollback() (db/rdb.go:916,
// :1428, :1523, :1185). Their rows survive because the transaction never
// commits, and PostgreSQL rolls it back when ingest exits. Only
// InsertVulncheck rolls back. TestLoadIteratorErrorKeepsRows pins the outcome
// (guard-empty-loads D9, CR-030).
type feedStep func(drv cvedb.DB) error

// feedSteps maps each feed to its step, as upstream's commands/fetch<feed>.go
// runs it at v0.16.2 (design D3 table). A nil year list loads every year.
// Tests replace entries so that loads need no network.
var feedSteps = map[string]feedStep{
	// GHCR vuls-data-db:vuls-data-raw-nvd-api-cve, downloaded inside the
	// insert transaction.
	FeedNVD: func(drv cvedb.DB) error { return drv.InsertNvd(nil) },
	// GHCR vuls-data-db:vuls-data-raw-vulncheck-nist-nvd2.
	FeedVulnCheck: func(drv cvedb.DB) error {
		seq, err := vulncheck.FetchConvert(nil)
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		return vulncheckInsert(drv, seq)
	},
	// GHCR vuls-data-db:vuls-data-raw-enisa-euvd-list.
	FeedEUVD: func(drv cvedb.DB) error {
		seq, err := euvd.FetchConvert(nil)
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		return euvdInsert(drv, seq)
	},
	// GHCR vuls-data-db:vuls-data-raw-cisco-json.
	FeedCisco: func(drv cvedb.DB) error {
		seq, err := cisco.FetchConvert()
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		return ciscoInsert(drv, seq)
	},
	// GHCR vuls-data-db:vuls-data-raw-paloalto-json.
	FeedPaloAlto: func(drv cvedb.DB) error {
		seq, err := paloalto.FetchConvert()
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		return paloaltoInsert(drv, seq)
	},
	// GitHub archive CVEProject/cvelistV5, downloaded inside the insert
	// transaction.
	FeedMitre: func(drv cvedb.DB) error { return drv.InsertMitre(nil) },
	// GitHub archive vulsio/vuls-data-raw-fortinet.
	FeedFortinet: func(drv cvedb.DB) error {
		advs, err := fortinet.FetchConvert()
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		return fortinetInsert(drv, advs)
	},
	// jvndb.jvn.jp RSS, downloaded inside the insert transaction.
	FeedJVN: func(drv cvedb.DB) error { return drv.InsertJvn(nil) },
}

// The insert half of each fetched feed's step takes the fetch result, so
// tests can run it over an empty fetch without the network. Each refuses an
// empty fetch before its Insert*, which deletes the feed's rows first
// (design D4).

func vulncheckInsert(drv cvedb.DB, seq iter.Seq2[models.Vulncheck, error]) error {
	seq, stop, err := nonEmpty(FeedVulnCheck, seq)
	if err != nil {
		return err
	}
	defer stop()
	return drv.InsertVulncheck(seq)
}

func euvdInsert(drv cvedb.DB, seq iter.Seq2[models.Euvd, error]) error {
	seq, stop, err := nonEmpty(FeedEUVD, seq)
	if err != nil {
		return err
	}
	defer stop()
	return drv.InsertEuvd(seq)
}

func ciscoInsert(drv cvedb.DB, seq iter.Seq2[models.Cisco, error]) error {
	seq, stop, err := nonEmpty(FeedCisco, seq)
	if err != nil {
		return err
	}
	defer stop()
	return drv.InsertCisco(seq)
}

func paloaltoInsert(drv cvedb.DB, seq iter.Seq2[models.Paloalto, error]) error {
	seq, stop, err := nonEmpty(FeedPaloAlto, seq)
	if err != nil {
		return err
	}
	defer stop()
	return drv.InsertPaloalto(seq)
}

func fortinetInsert(drv cvedb.DB, advs []models.Fortinet) error {
	if len(advs) == 0 {
		return fmt.Errorf("no %s records fetched", FeedFortinet)
	}
	return drv.InsertFortinet(advs)
}

// feedCounts maps each feed to upstream's count of the feed's parent rows
// (db/db.go at v0.16.2), which the post-load check reads (design D5).
var feedCounts = map[string]func(cvedb.DB) (int, error){
	FeedNVD:       cvedb.DB.CountNvd,
	FeedVulnCheck: cvedb.DB.CountVulncheck,
	FeedEUVD:      cvedb.DB.CountEuvd,
	FeedCisco:     cvedb.DB.CountCisco,
	FeedPaloAlto:  cvedb.DB.CountPaloalto,
	FeedMitre:     cvedb.DB.CountMitre,
	FeedFortinet:  cvedb.DB.CountFortinet,
	FeedJVN:       cvedb.DB.CountJvn,
}

// errEmptyAfterLoad is the post-load check's failure: the rows are gone.
var errEmptyAfterLoad = errors.New("holds no records after the load")

// checkNotEmpty fails a load that left its feed with no record (design D5).
// It is the only check for nvd, mitre and jvn, which download inside their
// Insert*, and a backstop for the others. The rows are already replaced by
// then, so this makes the status truthful; it cannot keep them.
func checkNotEmpty(drv cvedb.DB, feed string) error {
	count, ok := feedCounts[feed]
	if !ok {
		return fmt.Errorf("cve feed %q has no count", feed)
	}
	n, err := count(drv)
	if err != nil {
		return fmt.Errorf("count the %s records: %w", feed, err)
	}
	if n == 0 {
		return fmt.Errorf("%s %w", feed, errEmptyAfterLoad)
	}
	return nil
}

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
func loadFeed(ctx context.Context, sourceDSN, feed string) error {
	step, ok := feedSteps[feed]
	if !ok {
		return fmt.Errorf("cve feed %q has no load step", feed)
	}
	return loadPostgres(ctx, sourceDSN, feed, step)
}

// LoadStep fetches one feed and inserts it through upstream's driver, as
// the steps in feedSteps do.
type LoadStep = func(drv cvedb.DB) error

// loadPostgres runs the load sequence around step. go-cve's config.Revision,
// which fetch_meta records, is the caller's to set.
func loadPostgres(ctx context.Context, sourceDSN, feed string, step LoadStep) (err error) {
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
	if err := checkNotEmpty(drv, feed); err != nil {
		if errors.Is(err, errEmptyAfterLoad) {
			// The step committed an empty feed, so the stored rows changed:
			// move the stamp that serve's list caches follow, as a success
			// would (design D6).
			meta.LastFetchedAt = time.Now()
			if serr := drv.UpsertFetchMeta(meta); serr != nil {
				err = errors.Join(err, fmt.Errorf("write cve fetch metadata: %w", serr))
			}
		}
		return fmt.Errorf("load cve feed %s: %w", feed, err)
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write cve fetch metadata: %w", err)
	}
	return nil
}

// nonEmpty peeks at a fetch before an Insert* sees it (design D4). Every
// Insert* deletes the feed's rows before it reads the first record, so an
// empty fetch must never reach one. It returns the sequence to insert, and a
// stop function the caller defers: it lets the fetcher's own clean-up run
// (vulncheck removes its download directory when its walk ends), even when
// the insert stops early. An empty sequence, or one whose first pair is an
// error, returns an error and no sequence; stop is then already done.
//
// Upstream ranges over the sequence on one goroutine, as iter.Pull2 requires,
// and a panic in the fetcher's iterator comes back out of next.
func nonEmpty[T any](feed string, seq iter.Seq2[T, error]) (iter.Seq2[T, error], func(), error) {
	next, stop := iter.Pull2(seq)
	first, err, ok := next()
	if !ok {
		stop()
		return nil, func() {}, fmt.Errorf("no %s records fetched", feed)
	}
	if err != nil {
		stop()
		return nil, func() {}, fmt.Errorf("fetch: %w", err)
	}
	return func(yield func(T, error) bool) {
		if !yield(first, nil) {
			return
		}
		for {
			v, err, ok := next()
			if !ok || !yield(v, err) {
				return
			}
		}
	}, stop, nil
}
