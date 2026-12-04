package ingesttest

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// FileName is the name of every FileFake. It is a real module name because
// a generation's meta row admits only cve, cpe, oval and msrc.
const FileName = "msrc"

// FileSchemaVersion is what FileFake.SchemaVersion returns.
const FileSchemaVersion = 1

// FileFake is an ingest.FileSource whose loads write one row into a table t
// of the build. It can be told to fail or panic on an item.
type FileFake struct {
	items []ingest.Item

	mu      sync.Mutex
	fail    map[string]error
	panics  map[string]any
	loaded  []string
	version string
}

// NewFileFake returns a file source named FileName with items. An item
// without a Switch gets "sources.msrc.<item>".
func NewFileFake(items []ingest.Item) *FileFake {
	items = slices.Clone(items)
	for i := range items {
		if items[i].Switch == "" {
			items[i].Switch = fmt.Sprintf("sources.%s.%s", FileName, items[i])
		}
	}
	return &FileFake{items: items, fail: map[string]error{}, panics: map[string]any{}}
}

// Name implements ingest.Source.
func (f *FileFake) Name() string { return FileName }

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

// ApplyUpstreamSettings implements ingest.Source. It does nothing.
func (f *FileFake) ApplyUpstreamSettings() {}

// StoreItem implements ingest.FileSource: the item's label, or the source
// name for a single unnamed item.
func (f *FileFake) StoreItem(it ingest.Item) string {
	if s := it.String(); s != "" {
		return s
	}
	return FileName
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
	failErr := f.fail[label]
	panicValue, panics := f.panics[label]
	delete(f.panics, label)
	f.mu.Unlock()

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
