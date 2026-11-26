//go:build integration

package ingesttest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
)

// The fake loads rows for an item into its own table in the source schema,
// replacing that item's rows in one transaction like the upstreams do, and
// a failing item changes nothing.
func TestFakeLoadsRows(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	if err := db.Prepare(ctx, pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	dsn, err := db.SourceDSN(pg.IngestDSN, "cve")
	if err != nil {
		t.Fatal(err)
	}

	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	a, b := f.Items()[0], f.Items()[1]
	for range 2 {
		if err := f.Load(ctx, dsn, a); err != nil {
			t.Fatal(err)
		}
	}
	f.Fail("b", errors.New("feed missing"))
	if err := f.Load(ctx, dsn, b); err == nil || err.Error() != "feed missing" {
		t.Fatalf("Load b = %v, want feed missing", err)
	}

	rows, err := ingesttest.Rows(ctx, pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	if rows["a"] != ingesttest.RowsPerLoad || rows["b"] != 0 {
		t.Errorf("rows = %v, want a=%d (replaced, not appended) and no b", rows, ingesttest.RowsPerLoad)
	}
	if got := f.Loaded(); len(got) != 3 || got[0] != "a" || got[2] != "b" {
		t.Errorf("Loaded = %v", got)
	}
	var _ ingest.Source = f
}

// The test hooks: Panic panics once before writing, AfterLoad runs after a
// successful write and its error is the load's, and SetUpstreamVersion
// changes UpstreamVersion.
func TestFakeHooks(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	if err := db.Prepare(ctx, pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	dsn, err := db.SourceDSN(pg.IngestDSN, "cve")
	if err != nil {
		t.Fatal(err)
	}
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	a, b := f.Items()[0], f.Items()[1]

	f.Panic("a", "boom")
	func() {
		defer func() {
			if r := recover(); r != "boom" {
				t.Errorf("recovered %v, want boom", r)
			}
		}()
		_ = f.Load(ctx, dsn, a)
		t.Error("Load did not panic")
	}()
	if err := f.Load(ctx, dsn, a); err != nil {
		t.Fatalf("second load of a = %v, want the panic to happen once", err)
	}

	var calls int
	hookErr := errors.New("hook failed")
	f.AfterLoad("b", func(ctx context.Context, sourceDSN string) error {
		calls++
		if sourceDSN != dsn {
			t.Errorf("hook DSN = %q, want %q", sourceDSN, dsn)
		}
		return hookErr
	})
	if err := f.Load(ctx, dsn, b); !errors.Is(err, hookErr) {
		t.Fatalf("Load b = %v, want the hook's error", err)
	}
	rows, err := ingesttest.Rows(ctx, pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || rows["a"] != ingesttest.RowsPerLoad || rows["b"] != ingesttest.RowsPerLoad {
		t.Errorf("calls = %d, rows = %v; want 1 call and both items written", calls, rows)
	}

	if v := f.UpstreamVersion(); v != "fake-v1" {
		t.Errorf("UpstreamVersion = %q, want fake-v1", v)
	}
	f.SetUpstreamVersion("fake-v2")
	if v := f.UpstreamVersion(); v != "fake-v2" {
		t.Errorf("UpstreamVersion = %q, want fake-v2", v)
	}
}
