// Package ingesttest provides a fake ingest source for tests of the ingest
// framework and the binary (add-ingest-framework design D1). Only tests
// import it.
package ingesttest

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// FileName is the name NewFileFake gives. It is a real module name because
// a generation's meta row admits only cve, cpe, oval and msrc.
const FileName = "msrc"

// FileSchemaVersion is what FileFake.SchemaVersion returns.
const FileSchemaVersion = 1

// Feeds returns enabled feed items with the given names.
func Feeds(names ...string) []ingest.Item {
	items := make([]ingest.Item, len(names))
	for i, n := range names {
		items[i] = ingest.Item{Feed: n, Enabled: true}
	}
	return items
}

// FileFake is an ingest.FileSource whose loads write one row into a table t
// of the build. It can be told to fail, panic or hold on an item.
type FileFake struct {
	name  string
	items []ingest.Item

	mu      sync.Mutex
	fail    map[string]error
	panics  map[string]any
	holds   map[string]chan struct{}
	starts  map[string]chan struct{}
	loaded  []string
	version string
	// applied counts ApplyUpstreamSettings calls; loadsBeforeApply counts
	// loads that started before the first one.
	applied, loadsBeforeApply int
}

// NewFileFake returns a file source named FileName with items. An item
// without a Switch gets "sources.msrc.<item>".
func NewFileFake(items []ingest.Item) *FileFake {
	return NewNamedFileFake(FileName, items)
}

// NewNamedFileFake returns a file source named name with items, for tests
// that need several sources at once. name must be cve, cpe, oval or msrc,
// the module names a generation's meta row admits. An item without a Switch
// gets "sources.<name>.<item>".
func NewNamedFileFake(name string, items []ingest.Item) *FileFake {
	items = slices.Clone(items)
	for i := range items {
		if items[i].Switch == "" {
			items[i].Switch = fmt.Sprintf("sources.%s.%s", name, items[i])
		}
	}
	return &FileFake{
		name: name, items: items,
		fail: map[string]error{}, panics: map[string]any{},
		holds: map[string]chan struct{}{}, starts: map[string]chan struct{}{},
	}
}

// Name implements ingest.Source.
func (f *FileFake) Name() string { return f.name }

// Items implements ingest.Source.
func (f *FileFake) Items() []ingest.Item { return slices.Clone(f.items) }

// StaleAfter implements ingest.Source.
func (f *FileFake) StaleAfter() time.Duration { return 0 }

// UpstreamVersion implements ingest.Source: "fake-v1" unless
// SetUpstreamVersion changed it.
func (f *FileFake) UpstreamVersion() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.version == "" {
		return "fake-v1"
	}
	return f.version
}

// SetUpstreamVersion sets what UpstreamVersion returns, as a binary built
// with another upstream version would.
func (f *FileFake) SetUpstreamVersion(v string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.version = v
}

// ApplyUpstreamSettings implements ingest.Source. It only counts the call.
func (f *FileFake) ApplyUpstreamSettings() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied++
}

// Applied returns how many times ApplyUpstreamSettings was called.
func (f *FileFake) Applied() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.applied
}

// LoadsBeforeApply returns how many loads started before the first
// ApplyUpstreamSettings call.
func (f *FileFake) LoadsBeforeApply() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.loadsBeforeApply
}

// StoreItem implements ingest.FileSource: the item's label, or the source
// name for a single unnamed item.
func (f *FileFake) StoreItem(it ingest.Item) string {
	if s := it.String(); s != "" {
		return s
	}
	return f.name
}

// SchemaVersion implements ingest.FileSource.
func (f *FileFake) SchemaVersion() int { return FileSchemaVersion }

// Disable turns the item named label off.
func (f *FileFake) Disable(label string) {
	for i := range f.items {
		if f.items[i].String() == label {
			f.items[i].Enabled = false
		}
	}
}

// Fail makes every later load of the item named label return err without
// writing anything. A nil err clears it.
func (f *FileFake) Fail(label string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail[label] = err
}

// Panic makes the next load of the item named label panic with v after it
// has written to the build, so a recovered panic must still discard it.
func (f *FileFake) Panic(label string, v any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.panics[label] = v
}

// Hold makes the next load of the item named label wait, before it writes,
// until release is called or its context ends. started is closed when that
// load begins.
func (f *FileFake) Hold(label string) (started <-chan struct{}, release func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	h, s := make(chan struct{}), make(chan struct{})
	f.holds[label], f.starts[label] = h, s
	var once sync.Once
	return s, func() { once.Do(func() { close(h) }) }
}

// Loaded returns the labels of every load attempted, in order.
func (f *FileFake) Loaded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.loaded)
}

// LoadFile implements ingest.FileSource.
func (f *FileFake) LoadFile(ctx context.Context, b *store.Build, it ingest.Item) (store.Meta, error) {
	label := it.String()
	f.mu.Lock()
	f.loaded = append(f.loaded, label)
	if f.applied == 0 {
		f.loadsBeforeApply++
	}
	failErr := f.fail[label]
	panicValue, panics := f.panics[label]
	delete(f.panics, label)
	hold, start := f.holds[label], f.starts[label]
	delete(f.holds, label)
	delete(f.starts, label)
	f.mu.Unlock()

	if start != nil {
		close(start)
		select {
		case <-hold:
		case <-ctx.Done():
			return store.Meta{}, ctx.Err()
		}
	}
	if failErr != nil {
		return store.Meta{}, failErr
	}
	if _, err := b.DB.ExecContext(ctx, `CREATE TABLE t (v TEXT) STRICT`); err != nil {
		return store.Meta{}, err
	}
	if _, err := b.DB.ExecContext(ctx, `INSERT INTO t VALUES (?)`, label); err != nil {
		return store.Meta{}, err
	}
	if panics {
		panic(panicValue)
	}
	return store.Meta{Records: 1}, nil
}
