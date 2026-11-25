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
