package cve

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/d-bryan/vulnfeed/server/internal/source/cve/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// insertBatch is how many emitted records the writer buffers before it
// writes them, and how many CVEs one build transaction holds
// (store.Batcher). It is a variable so a test can cross a flush with a
// small fixture.
var insertBatch = store.DefaultBatch

// entry is one emitted record, ready to write: the CVEs it is filed under,
// its JSON, the bytes it was converted from, its CPE rows and its advisory
// pairs.
type entry struct {
	keys   []string
	model  []byte
	source []byte
	cpes   []cpeRow
	pairs  [][2]string
}

// writer writes one feed's emitted records into a build: one record row
// per CVE holding that CVE's array, the CPE rows and the advisory rows.
// It holds at most insertBatch records between flushes.
//
// It keeps the load's context, because the fetch steps hand it records
// through Emit, which takes none. It is not safe for concurrent use; a
// build has one connection.
type writer struct {
	ctx   context.Context
	feed  string
	model reflect.Type
	order func(a, b []byte) int
	warn  func(string, ...any)
	q     *sqlitedb.Queries
	bt    *store.Batcher[*sqlitedb.Queries]
	buf   []entry

	// seq numbers the cpe_row rows of the build.
	seq int64
	// emitted counts the records Add accepted; records the record rows
	// written.
	emitted, records int64
	// Counted for the end-of-load warnings: record keys and advisory pairs
	// outside the API's CVE form, CPE rows outside part a, o and h, and
	// the nvd CVEs stored without their source.
	skippedKeys, skippedCpes, skippedPairs int64
	noSource                               map[string]struct{}
}

// newWriter prepares the inserts on db, whose tables schemaSQL created, for
// feed's records. warn, which may be nil, receives the end-of-load
// warnings.
func newWriter(ctx context.Context, db *sql.DB, feed string, warn func(string, ...any)) (*writer, error) {
	zero, ok := feedModels[feed]
	if !ok {
		return nil, fmt.Errorf("cve feed %q has no record model", feed)
	}
	q, err := sqlitedb.Prepare(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("prepare the cve inserts: %w", err)
	}
	return &writer{
		ctx:      ctx,
		feed:     feed,
		model:    reflect.TypeOf(zero),
		order:    recordOrder(feed),
		warn:     warn,
		q:        q,
		bt:       store.NewBatcher(db, insertBatch, q.WithTx),
		buf:      make([]entry, 0, insertBatch),
		noSource: map[string]struct{}{},
	}, nil
}

// Add buffers rec, the feed's upstream model by value, with source, the
// bytes it was converted from (nil when none). It writes the buffer once
// it holds insertBatch records. It is the Emit the feed's step calls.
func (w *writer) Add(rec any, source []byte) error {
	if t := reflect.TypeOf(rec); t != w.model {
		return fmt.Errorf("cve feed %s takes %s records, not %s", w.feed, w.model, t)
	}
	keys, dropped := recordKeys(rec)
	w.skippedKeys += int64(dropped)
	pairs, dropped := advisoryPairs(rec)
	w.skippedPairs += int64(dropped)
	w.emitted++
	if len(keys) == 0 && len(pairs) == 0 {
		return nil
	}
	model, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode a %s record: %w", w.feed, err)
	}
	var cpes []cpeRow
	if len(keys) > 0 {
		cpes = slices.DeleteFunc(cpeRows(rec), func(c cpeRow) bool {
			if c.Part == "a" || c.Part == "o" || c.Part == "h" {
				return false
			}
			w.skippedCpes++
			return true
		})
	}
	w.buf = append(w.buf, entry{keys: keys, model: model, source: source, cpes: cpes, pairs: pairs})
	if len(w.buf) >= insertBatch {
		return w.flush()
	}
	return nil
}

// filed is one record of the buffer under one of its keys.
type filed struct {
	key string
	e   *entry
}

// flush writes the buffered records, CVE by CVE in key order, then
// releases the buffer.
func (w *writer) flush() error {
	var byKey []filed
	for i := range w.buf {
		for _, k := range w.buf[i].keys {
			byKey = append(byKey, filed{k, &w.buf[i]})
		}
	}
	slices.SortStableFunc(byKey, func(a, b filed) int { return cmp.Compare(a.key, b.key) })
	for start := 0; start < len(byKey); {
		end := start + 1
		for end < len(byKey) && byKey[end].key == byKey[start].key {
			end++
		}
		if err := w.writeCve(byKey[start:end]); err != nil {
			return err
		}
		start = end
	}
	for i := range w.buf {
		for _, p := range w.buf[i].pairs {
			if err := w.ctx.Err(); err != nil {
				return err
			}
			q, err := w.bt.Row(w.ctx)
			if err != nil {
				return err
			}
			if err := q.InsertAdvisory(w.ctx, sqlitedb.InsertAdvisoryParams{AdvisoryID: p[0], CveID: p[1]}); err != nil {
				return fmt.Errorf("insert advisory %s of %s: %w", p[0], p[1], err)
			}
		}
	}
	clear(w.buf)
	w.buf = w.buf[:0]
	return nil
}

// writeCve writes one CVE's records of this flush: merged with the row an
// earlier flush wrote, if any, sorted by recordOrder, then its new CPE
// rows. The read and the writes go through one Batcher.Row, so they share
// the open transaction on the build's single connection (ruling F10).
func (w *writer) writeCve(recs []filed) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	key := recs[0].key
	q, err := w.bt.Row(w.ctx)
	if err != nil {
		return err
	}
	models := make([][]byte, 0, len(recs))
	merged := len(recs) > 1
	prev, err := q.GetRecordForMerge(w.ctx, key)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		w.records++
	case err != nil:
		return fmt.Errorf("read %s for a merge: %w", key, err)
	default:
		plain, err := store.Decompress(prev.Model)
		if err != nil {
			return fmt.Errorf("read %s for a merge: %w", key, err)
		}
		var elems []json.RawMessage
		if err := json.Unmarshal(plain, &elems); err != nil {
			return fmt.Errorf("read %s for a merge: %w", key, err)
		}
		for _, e := range elems {
			models = append(models, e)
		}
		merged = true
	}
	for _, r := range recs {
		models = append(models, r.e.model)
	}
	slices.SortFunc(models, w.order)

	// One record's source is kept; a CVE reached twice has no single
	// source, so it keeps none (Review focus 5).
	var source []byte
	var sum sql.NullString
	if src := recs[0].e.source; !merged && src != nil {
		h := sha256.Sum256(src)
		source, sum = store.Compress(src), sql.NullString{String: hex.EncodeToString(h[:]), Valid: true}
	}
	if w.feed == FeedNVD {
		if source == nil {
			w.noSource[key] = struct{}{}
		} else {
			delete(w.noSource, key)
		}
	}

	array := append(append([]byte{'['}, bytes.Join(models, []byte{','})...), ']')
	if err := q.UpsertRecord(w.ctx, sqlitedb.UpsertRecordParams{
		CveID: key, Model: store.Compress(array), Source: source, SourceSha256: sum,
	}); err != nil {
		return fmt.Errorf("write %s: %w", key, err)
	}
	for _, r := range recs {
		for _, c := range r.e.cpes {
			if err := w.insertCpe(q, key, c); err != nil {
				return err
			}
		}
	}
	return nil
}

// insertCpe writes one CPE row of key, with the next seq.
func (w *writer) insertCpe(q *sqlitedb.Queries, key string, c cpeRow) error {
	var env []byte
	if len(c.env) > 0 {
		var err error
		if env, err = json.Marshal(c.env); err != nil {
			return fmt.Errorf("encode the environment CPEs of %s: %w", key, err)
		}
	}
	w.seq++
	err := q.InsertCpeRow(w.ctx, sqlitedb.InsertCpeRowParams{
		Part: c.Part, Vendor: c.Vendor, Product: c.Product, CveID: key, Seq: w.seq,
		Uri: c.URI, Fs: c.FormattedString, Wfn: c.WellFormedName,
		Version: c.Version, CpeUpdate: c.Update, Edition: c.Edition, Language: c.Language,
		SoftwareEdition: c.SoftwareEdition, TargetSw: c.TargetSW, TargetHw: c.TargetHW, Other: c.Other,
		VersionStartIncluding: c.VersionStartIncluding, VersionStartExcluding: c.VersionStartExcluding,
		VersionEndIncluding: c.VersionEndIncluding, VersionEndExcluding: c.VersionEndExcluding,
		Env: env,
	})
	if err != nil {
		return fmt.Errorf("insert CPE %s of %s: %w", c.URI, key, err)
	}
	return nil
}

// Close writes what is buffered, commits, and logs the end-of-load
// warnings.
func (w *writer) Close() error {
	if err := w.flush(); err != nil {
		return err
	}
	if err := w.bt.Commit(); err != nil {
		return err
	}
	w.release()
	if w.warn == nil {
		return nil
	}
	if w.skippedKeys > 0 || w.skippedCpes > 0 || w.skippedPairs > 0 {
		w.warn("skipped records and CPE rows outside the API's forms", "feed", w.feed,
			"records", w.skippedKeys, "cpeRows", w.skippedCpes, "advisories", w.skippedPairs)
	}
	if n := len(w.noSource); n > 0 {
		w.warn("nvd records stored without their source", "feed", w.feed, "count", n)
	}
	return nil
}

// release abandons an open transaction and closes the prepared statements.
// It is safe to defer, and to call after Close.
func (w *writer) release() {
	w.bt.Rollback()
	// The statements belong to a build that is published or discarded
	// next; a close error loses nothing.
	_ = w.q.Close()
}

// Records returns the record rows written: the CVEs stored.
func (w *writer) Records() int64 { return w.records }

// Emitted returns the records Add accepted, stored or skipped.
func (w *writer) Emitted() int64 { return w.emitted }
