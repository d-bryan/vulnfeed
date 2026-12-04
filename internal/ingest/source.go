// Package ingest runs `vulnfeed ingest`: it loads each source item by item,
// skips and flags a failed item, keeps two runs of a source apart, and sets
// the upstream libraries' global settings (spec ingest-runs;
// add-ingest-framework design). The lock and the recorded outcomes live in
// storage.dir for every source (owned-sqlite-storage).
//
// It imports no source module. cmd/vulnfeed builds each module's Source and
// hands it in (design D12).
package ingest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// All is the reserved argument that runs every known source (design D8).
const All = "all"

// Item is one loadable unit of a source: a feed, or a family and release.
// The fields that do not apply are empty.
type Item struct {
	Feed, Family, Release string
	// Enabled is false when the source's configuration turns the item off.
	Enabled bool
	// Switch names the configuration key that enables the item, for error
	// messages.
	Switch string
}

// String names the item: the feed, or family/release.
func (it Item) String() string {
	parts := slices.DeleteFunc([]string{it.Feed, it.Family, it.Release}, func(s string) bool { return s == "" })
	return strings.Join(parts, "/")
}

// Source is what a source module provides to ingest (design D12). Every
// source also implements exactly one of DBSource and FileSource, which says
// where its data goes.
type Source interface {
	// Name is the source argument, such as "cve". Never "all".
	Name() string
	// Items lists every configured item, in a fixed order.
	Items() []Item
	// StaleAfter is the source's own stale threshold; zero means the global
	// stale_after (design D5).
	StaleAfter() time.Duration
	// UpstreamVersion is the pinned upstream module version that loads the
	// data, recorded with each successful load that reports no version of
	// its own.
	UpstreamVersion() string
	// ApplyUpstreamSettings sets the global settings this source's upstream
	// library reads beyond the shared viper keys, such as the revision it
	// records with its data. ingest calls it once per run, before any item
	// loads; serve and spec never do (spec ingest-runs, "Source upstream
	// settings are set by ingest only"; add-cve-module design D2). A source
	// with no such settings does nothing.
	ApplyUpstreamSettings()
}

// DBSource is a Source whose upstream library loads into PostgreSQL.
type DBSource interface {
	Source
	// Schema is the PostgreSQL schema the source loads into, one of
	// db.SourceSchemas.
	Schema() string
	// Load fetches and loads one item through sourceDSN, whose search_path
	// is the source's schema. A returned error is the item's failure, and
	// so is a panic on the calling goroutine, which Run recovers. A panic
	// on a goroutine that Load or its upstream library starts ends the
	// process (harden-ingest-runs design D3).
	Load(ctx context.Context, sourceDSN string, it Item) error
}

// FileSource is a Source whose data lives in storage.dir. Each load fills a
// new SQLite generation of one item, and Run publishes it only when the load
// succeeds, so a failed load leaves the published generation in place.
type FileSource interface {
	Source
	// StoreItem names the item's directory under <storage.dir>/<source>.
	StoreItem(it Item) string
	// SchemaVersion is the version of the tables LoadFile writes. It is
	// recorded in each generation, so a reader can refuse a layout it does
	// not know.
	SchemaVersion() int
	// LoadFile fetches one item and writes it through b.DB. It returns the
	// meta fields only the source knows, such as the upstream version and
	// the record count; Run sets the rest before it publishes. Errors and
	// panics are the item's failure, as for DBSource.Load.
	LoadFile(ctx context.Context, b *store.Build, it Item) (store.Meta, error)
}

// ErrUnchanged is what FileSource.LoadFile returns when the published
// generation already holds what the load would write. Run discards the
// build and records a success: the data served is current, so the item
// must not turn stale while its upstream is quiet.
var ErrUnchanged = errors.New("unchanged")

// LoadedVersioner is implemented by a Source whose loads report the
// upstream version they loaded, such as a data commit (spec source-status,
// "Ingest records each item's outcome"; add-msrc-module design D7, O6).
// Run records that version instead of UpstreamVersion on success. A failure
// keeps the stored version for every source, with or without this hook
// (harden-ingest-runs design D8).
type LoadedVersioner interface {
	// LoadedVersion is the version the last successful Load of it loaded,
	// or "" to record UpstreamVersion.
	LoadedVersion(it Item) string
}

// CheckSources rejects a source list that ingest cannot run: an empty,
// reserved or duplicate name, a source that is not exactly one of DBSource
// and FileSource, or a DBSource schema that is not a source schema.
func CheckSources(srcs []Source) error {
	seen := map[string]bool{}
	for _, s := range srcs {
		name := s.Name()
		ds, isDB := s.(DBSource)
		_, isFile := s.(FileSource)
		switch {
		case name == "":
			return errors.New("a source has no name")
		case name == All:
			return fmt.Errorf("source name %q is reserved", All)
		case seen[name]:
			return fmt.Errorf("source %q is registered twice", name)
		case isDB == isFile:
			return fmt.Errorf("source %q must be exactly one of a database source and a file source", name)
		case isDB && !slices.Contains(db.SourceSchemas, ds.Schema()):
			return fmt.Errorf("source %q uses schema %q, want one of %s", name, ds.Schema(), strings.Join(db.SourceSchemas, ", "))
		}
		seen[name] = true
	}
	return nil
}

// Selection holds the --feed, --family and --release flags (design D9).
type Selection struct {
	Feed, Family, Release string
}

// Empty reports whether no selection flag was given.
func (s Selection) Empty() bool { return s == Selection{} }

// SelectionError is an invalid selection: cmd/vulnfeed reports it as a
// usage error (exit 2).
type SelectionError struct{ msg string }

func (e *SelectionError) Error() string { return e.msg }

func selectionErrorf(format string, args ...any) error {
	return &SelectionError{msg: fmt.Sprintf(format, args...)}
}

// ErrSelectionNeedsSource is returned for selection flags with `all`.
var ErrSelectionNeedsSource error = &SelectionError{msg: "selection flags (--feed, --family, --release) need a single source, not all"}

// Select returns the enabled items of src that sel matches, in the source's
// order (spec service-cli, "Ingest selection flags"). With no flags it
// returns every enabled item.
//
// A source with no configured item, such as oval with every release list
// empty, has nothing to ingest: no flag returns no item and no error, and
// a flag is a selection error that says so (spec ingest-runs, "A source
// with no configured item has nothing to ingest"; harden-ingest-runs
// design D1).
func Select(src Source, sel Selection) ([]Item, error) {
	items := src.Items()
	if len(items) == 0 {
		if sel.Empty() {
			return nil, nil
		}
		return nil, selectionErrorf("source %s has no configured item", src.Name())
	}
	flags := []struct {
		name, value string
		field       func(Item) string
	}{
		{"--feed", sel.Feed, func(it Item) string { return it.Feed }},
		{"--family", sel.Family, func(it Item) string { return it.Family }},
		{"--release", sel.Release, func(it Item) string { return it.Release }},
	}

	matched := items
	for _, f := range flags {
		if f.value == "" {
			continue
		}
		var valid []string
		for _, it := range items {
			if v := f.field(it); v != "" && !slices.Contains(valid, v) {
				valid = append(valid, v)
			}
		}
		if len(valid) == 0 {
			return nil, selectionErrorf("source %s does not use %s", src.Name(), f.name)
		}
		if !slices.Contains(valid, f.value) {
			return nil, selectionErrorf("%s %q matches no item of source %s; valid values: %s",
				f.name, f.value, src.Name(), strings.Join(valid, ", "))
		}
		matched = slices.DeleteFunc(slices.Clone(matched), func(it Item) bool { return f.field(it) != f.value })
	}
	if len(matched) == 0 {
		return nil, selectionErrorf("no item of source %s matches the selection", src.Name())
	}

	enabled := slices.DeleteFunc(slices.Clone(matched), func(it Item) bool { return !it.Enabled })
	if len(enabled) == 0 && !sel.Empty() {
		var switches []string
		for _, it := range matched {
			if !slices.Contains(switches, it.Switch) {
				switches = append(switches, it.Switch)
			}
		}
		return nil, selectionErrorf("%s of source %s is disabled in configuration (%s)",
			labelsOf(matched), src.Name(), strings.Join(switches, ", "))
	}
	return enabled, nil
}

func labelsOf(items []Item) string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.String()
	}
	return strings.Join(out, ", ")
}
