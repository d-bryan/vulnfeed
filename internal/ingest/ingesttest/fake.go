// Package ingesttest provides fake ingest sources for tests of the ingest
// framework, before any real source module exists (add-ingest-framework
// design D1). Only tests import it.
package ingesttest

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Schema is the source schema the fake loads into.
const Schema = "cve"

// RowsPerLoad is how many rows one successful load of an item leaves.
const RowsPerLoad = 3

// Feeds returns enabled feed items with the given names.
func Feeds(names ...string) []ingest.Item {
	items := make([]ingest.Item, len(names))
	for i, n := range names {
		items[i] = ingest.Item{Feed: n, Enabled: true}
	}
	return items
}

// Fake is an ingest.Source whose loads write rows to fake_rows in its
// schema, replacing an item's rows in one transaction as the upstreams do.
// It can be told to fail or hold an item.
type Fake struct {
	name       string
	items      []ingest.Item
	staleAfter time.Duration

	mu     sync.Mutex
	fail   map[string]error
	panics map[string]any
	after  map[string]func(ctx context.Context, sourceDSN string) error
	holds  map[string]chan struct{}
	starts map[string]chan struct{}
	loaded []string
	// version is what UpstreamVersion returns; "" means "fake-v1".
	version string
	// applied counts ApplyUpstreamSettings calls; loadsBeforeApply counts
	// loads that started before the first one.
	applied, loadsBeforeApply int
}

// New returns a fake source named name with items. An item without a
// Switch gets "sources.<name>.<item>".
func New(name string, items []ingest.Item) *Fake {
	items = slices.Clone(items)
	for i := range items {
		if items[i].Switch == "" {
			items[i].Switch = fmt.Sprintf("sources.%s.%s", name, items[i])
		}
	}
	return &Fake{
		name: name, items: items,
		fail: map[string]error{}, panics: map[string]any{},
		after: map[string]func(context.Context, string) error{},
		holds: map[string]chan struct{}{}, starts: map[string]chan struct{}{},
	}
}

// Name implements ingest.Source.
func (f *Fake) Name() string { return f.name }

// Schema implements ingest.DBSource.
func (f *Fake) Schema() string { return Schema }

// Items implements ingest.Source.
func (f *Fake) Items() []ingest.Item { return slices.Clone(f.items) }

// StaleAfter implements ingest.Source.
func (f *Fake) StaleAfter() time.Duration { return f.staleAfter }

// SetStaleAfter sets the source's own stale threshold.
func (f *Fake) SetStaleAfter(d time.Duration) { f.staleAfter = d }

// UpstreamVersion implements ingest.Source: "fake-v1" unless
// SetUpstreamVersion changed it.
func (f *Fake) UpstreamVersion() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.version == "" {
		return "fake-v1"
	}
	return f.version
}

// SetUpstreamVersion sets what UpstreamVersion returns, as a binary built
// with another upstream version would.
func (f *Fake) SetUpstreamVersion(v string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.version = v
}

// ApplyUpstreamSettings implements ingest.Source. It only counts the call.
func (f *Fake) ApplyUpstreamSettings() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied++
}

// Applied returns how many times ApplyUpstreamSettings was called.
func (f *Fake) Applied() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.applied
}

// LoadsBeforeApply returns how many loads started before the first
// ApplyUpstreamSettings call.
func (f *Fake) LoadsBeforeApply() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.loadsBeforeApply
}

// Disable turns the item named label off.
func (f *Fake) Disable(label string) {
	for i := range f.items {
		if f.items[i].String() == label {
			f.items[i].Enabled = false
		}
	}
}

// Fail makes every later load of the item named label return err without
// writing anything.
func (f *Fake) Fail(label string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail[label] = err
}

// Panic makes the next load of the item named label panic with v before it
// writes anything.
func (f *Fake) Panic(label string, v any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.panics[label] = v
}

// AfterLoad makes fn run after every later successful load of the item
// named label, with the load's context and source DSN. An error from fn is
// the load's error.
func (f *Fake) AfterLoad(label string, fn func(ctx context.Context, sourceDSN string) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.after[label] = fn
}

// Hold makes the next load of the item named label wait until release is
// called or its context ends. started is closed when that load begins.
func (f *Fake) Hold(label string) (started <-chan struct{}, release func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, s := make(chan struct{}), make(chan struct{})
	f.holds[label], f.starts[label] = h, s
	var once sync.Once
	return s, func() { once.Do(func() { close(h) }) }
}

// Loaded returns the labels of every load attempted, in order.
func (f *Fake) Loaded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.loaded)
}

// Load implements ingest.DBSource.
func (f *Fake) Load(ctx context.Context, sourceDSN string, it ingest.Item) error {
	label := it.String()
	f.mu.Lock()
	f.loaded = append(f.loaded, label)
	if f.applied == 0 {
		f.loadsBeforeApply++
	}
	failErr := f.fail[label]
	panicValue, panics := f.panics[label]
	delete(f.panics, label)
	after := f.after[label]
	hold, start := f.holds[label], f.starts[label]
	delete(f.holds, label)
	delete(f.starts, label)
	f.mu.Unlock()

	if start != nil {
		close(start)
		select {
		case <-hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if panics {
		panic(panicValue)
	}
	if failErr != nil {
		return failErr
	}
	if err := f.write(ctx, sourceDSN, label); err != nil {
		return err
	}
	if after != nil {
		return after(ctx, sourceDSN)
	}
	return nil
}

// write replaces the item's rows in one transaction, like the upstreams do.
func (f *Fake) write(ctx context.Context, sourceDSN, label string) error {
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS fake_rows (source text, item text, n int)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM fake_rows WHERE source = $1 AND item = $2`, f.name, label); err != nil {
			return err
		}
		for n := range RowsPerLoad {
			if _, err := tx.Exec(ctx, `INSERT INTO fake_rows VALUES ($1, $2, $3)`, f.name, label, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// Rows returns item label -> row count in fake_rows, read through dsn (any
// role; no search_path needed). A missing table counts as no rows.
func Rows(ctx context.Context, dsn string) (map[string]int, error) {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close(ctx) }()
	var exists bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, Schema+".fake_rows").Scan(&exists); err != nil || !exists {
		return map[string]int{}, err
	}
	rows, err := conn.Query(ctx, `SELECT item, count(*) FROM `+Schema+`.fake_rows GROUP BY item`)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for rows.Next() {
		var item string
		var n int
		if err := rows.Scan(&item, &n); err != nil {
			return nil, err
		}
		out[item] = n
	}
	return out, rows.Err()
}
