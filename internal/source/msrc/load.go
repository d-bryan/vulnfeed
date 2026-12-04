package msrc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"

	"github.com/d-bryan/vulnfeed/internal/buildinfo"
	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// storeItem is the one item's directory under <storage.dir>/msrc.
const storeItem = Name

// insertBatch bounds the rows of one build transaction. One transaction per
// row is slow even with the journal off; one for the whole file would hold
// every page of a 244 MB feed dirty at once. It is a variable so a test can
// cross a batch boundary with a small fixture.
var insertBatch = 5000

// loadSummaryMsg is the message of the line each load logs with its counts.
const loadSummaryMsg = "msrc records stored"

// kbKey is the KB form the API looks up (the kbId path pattern). An entry
// keyed otherwise could never be read.
var kbKey = regexp.MustCompile(`^\d{5,8}$`)

// errNoRecords is the failure of a file that stores no record.
var errNoRecords = errors.New("no records")

// StoreItem implements ingest.FileSource: msrc's one item is the whole feed.
func (s *Source) StoreItem(ingest.Item) string { return storeItem }

// SchemaVersion implements ingest.FileSource.
func (s *Source) SchemaVersion() int { return storeSchemaVersion }

// LoadFile implements ingest.FileSource: it resolves sources.msrc.ref to a
// commit and writes both files at that commit into b (design D2, D6).
//
// It returns ingest.ErrUnchanged, downloading nothing, when the published
// generation holds that commit under this binary's windows-vuln-feed pin
// and schema version (O8; fix-api-data-edge-cases D5, O2): the stored
// records are json.Marshal of upstream's model, so either changing can
// change what a load writes while the commit stays. A pin of
// buildinfo.Unknown never matches, so a binary without build info reloads.
//
// A record no lookup could reach is skipped and counted, never stored (spec
// section 2): a vulnerability whose ID is not of the API's CVE form, and a
// supersedence entry whose KB is not 5 to 8 digits. Successors are stored as
// upstream lists them; the mapper orders them at read time.
func (s *Source) LoadFile(ctx context.Context, b *store.Build, _ ingest.Item) (store.Meta, error) {
	f, err := s.newFetcher()
	if err != nil {
		return store.Meta{}, err
	}
	sha, err := f.resolve(ctx, s.cfg.Ref)
	if err != nil {
		return store.Meta{}, err
	}
	if s.published(ctx, b.Root(), sha) {
		s.setLoaded(sha)
		return store.Meta{}, ingest.ErrUnchanged
	}

	vulnPath, supPath, cleanup, err := f.downloadBoth(ctx, sha)
	if err != nil {
		return store.Meta{}, err
	}
	defer cleanup()

	n, err := s.write(ctx, b.DB, vulnPath, supPath)
	if err != nil {
		return store.Meta{}, fmt.Errorf("load msrc data at commit %s: %w", sha, err)
	}
	s.setLoaded(sha)
	return store.Meta{UpstreamVersion: s.codeVersion, UpstreamRevision: sha, Records: n}, nil
}

// published reports whether the published generation already holds commit
// sha as this binary would write it. A generation that cannot be read is
// logged and loaded over: a new publish replaces it, which is the repair.
func (s *Source) published(ctx context.Context, root, sha string) bool {
	m, err := store.Current(ctx, root, Name, storeItem)
	switch {
	case errors.Is(err, store.ErrNotPublished):
		return false
	case err != nil:
		s.logger().Warn("the published msrc generation cannot be read; loading again", "error", err.Error())
		return false
	}
	return m.UpstreamRevision == sha && m.UpstreamVersion == s.codeVersion &&
		m.SchemaVersion == storeSchemaVersion && s.codeVersion != buildinfo.Unknown
}

// write creates the tables in db and streams both files into them through
// the decoders, which check each record (design D3). It returns the number
// of vulnerabilities stored. On any error the caller discards the build, so
// a partly written file is never published.
func (s *Source) write(ctx context.Context, db *sql.DB, vulnPath, supPath string) (int64, error) {
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return 0, fmt.Errorf("create the msrc tables: %w", err)
	}
	q, err := sqlitedb.Prepare(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("prepare the msrc inserts: %w", err)
	}
	defer func() { _ = q.Close() }() // statements on a build that is closed next

	vf, err := openGzip(vulnPath, s.maxDecompressed)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", vulnerabilityFile, err)
	}
	defer func() { _ = vf.Close() }()
	nv, sv, err := s.insertVulnerabilities(ctx, db, q, vf)
	if err != nil {
		return 0, err
	}

	sf, err := openGzip(supPath, s.maxDecompressed)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", supersedenceFile, err)
	}
	defer func() { _ = sf.Close() }()
	ns, ss, err := s.insertSupersedences(ctx, db, q, sf)
	if err != nil {
		return 0, err
	}

	// An empty table would publish the source as holding nothing (design
	// D10); a file whose every record was skipped counts as empty.
	if nv == 0 {
		return 0, fmt.Errorf("%s: %w", vulnerabilityFile, errNoRecords)
	}
	if ns == 0 {
		return 0, fmt.Errorf("%s: %w", supersedenceFile, errNoRecords)
	}

	// Logged only once the load can succeed, so a failed one never shows a
	// line that reads as stored records.
	level := slog.LevelInfo
	if sv+ss > 0 {
		level = slog.LevelWarn
	}
	s.logger().Log(ctx, level, loadSummaryMsg,
		"vulnerabilities", nv, "supersedences", ns,
		"skipped_vulnerabilities", sv, "skipped_supersedences", ss)
	return nv, nil
}

// insertVulnerabilities stores each vulnerability as the zstd of upstream's
// JSON (design D4). A repeated CVE ID fails on the primary key.
func (s *Source) insertVulnerabilities(ctx context.Context, db *sql.DB, q *sqlitedb.Queries, r io.Reader) (stored, skipped int64, err error) {
	recs, err := newVulnerabilities(r, s.recordBudget)
	if err != nil {
		return 0, 0, err
	}
	err = inBatches(ctx, db, q, func(q *sqlitedb.Queries) (bool, error) {
		v, err := recs.Next()
		if err != nil || v == nil {
			return false, err
		}
		if !cveid.Valid(v.CVEID) {
			skipped++
			return true, nil
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return false, fmt.Errorf("%s: %s: %w", vulnerabilityFile, v.CVEID, err)
		}
		if err := q.InsertVulnerability(ctx, sqlitedb.InsertVulnerabilityParams{CveID: v.CVEID, Record: store.Compress(raw)}); err != nil {
			return false, fmt.Errorf("%s: insert %s: %w", vulnerabilityFile, v.CVEID, err)
		}
		stored++
		return true, nil
	})
	return stored, skipped, err
}

// insertSupersedences stores each superseded KB with its successors as a
// JSON array in upstream's order (design D4). A repeated KB fails on the
// primary key.
func (s *Source) insertSupersedences(ctx context.Context, db *sql.DB, q *sqlitedb.Queries, r io.Reader) (stored, skipped int64, err error) {
	recs, err := newSupersedences(r, s.recordBudget)
	if err != nil {
		return 0, 0, err
	}
	err = inBatches(ctx, db, q, func(q *sqlitedb.Queries) (bool, error) {
		e, err := recs.Next()
		if err != nil || e == nil {
			return false, err
		}
		if !kbKey.MatchString(e.KBID) {
			skipped++
			return true, nil
		}
		by, err := json.Marshal(e.Supersededby.KBIDs)
		if err != nil {
			return false, fmt.Errorf("%s: %s: %w", supersedenceFile, e.KBID, err)
		}
		if err := q.InsertSupersedence(ctx, sqlitedb.InsertSupersedenceParams{KbID: e.KBID, SupersededBy: string(by)}); err != nil {
			return false, fmt.Errorf("%s: insert %s: %w", supersedenceFile, e.KBID, err)
		}
		stored++
		return true, nil
	})
	return stored, skipped, err
}

// inBatches calls next, with q bound to the open transaction, until it
// reports no more, committing every insertBatch calls.
func inBatches(ctx context.Context, db *sql.DB, q *sqlitedb.Queries, next func(*sqlitedb.Queries) (bool, error)) error {
	for more := true; more; {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin a build transaction: %w", err)
		}
		tq := q.WithTx(tx)
		for i := 0; i < insertBatch && more; i++ {
			if more, err = next(tq); err != nil {
				_ = tx.Rollback() // the build is discarded; its error is the one to report
				return err
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit a build transaction: %w", err)
		}
	}
	return nil
}

// setLoaded records the commit a successful load loaded (design D7).
func (s *Source) setLoaded(sha string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loaded = sha
}
