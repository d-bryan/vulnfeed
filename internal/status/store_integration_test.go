//go:build integration

package status_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// pools starts PostgreSQL, prepares it and returns an ingest pool and a
// serve pool.
func pools(t *testing.T) (ingest, serve *pgxpool.Pool) {
	t.Helper()
	pg := dbtest.Start(t)
	ctx := context.Background()
	if err := db.Prepare(ctx, pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	open := func(dsn string) *pgxpool.Pool {
		p, err := pgxpool.New(ctx, dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(p.Close)
		return p
	}
	return open(pg.IngestDSN), open(pg.ServeDSN)
}

// find returns the record for key in recs, or nil.
func find(recs []status.Record, key status.Key) *status.Record {
	for i := range recs {
		r := &recs[i]
		if r.Source == key.Source && r.Feed == key.Feed && r.Release == key.Release {
			return r
		}
	}
	return nil
}

var (
	t0  = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	t1  = t0.Add(24 * time.Hour)
	nvd = status.Key{Source: "cve", Feed: "nvd"}
)

// Spec source-status, "Ingest records each item's outcome": success after a
// failure clears the error and sets both times and the version.
func TestRecordSuccess(t *testing.T) {
	ingest, serve := pools(t)
	ctx := context.Background()
	if err := status.RecordFailure(ctx, ingest, nvd, t0, "v0.16.1", "fetch failed"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordSuccess(ctx, ingest, nvd, t1, "v0.16.2"); err != nil {
		t.Fatal(err)
	}
	recs, err := status.List(ctx, serve)
	if err != nil {
		t.Fatal(err)
	}
	r := find(recs, nvd)
	if r == nil {
		t.Fatal("no record")
	}
	if !r.LastAttemptAt.Equal(t1) || !r.LastSuccessAt.Equal(t1) || r.LastError != "" || r.UpstreamVersion != "v0.16.2" {
		t.Errorf("record = %+v", *r)
	}
}

// Spec source-status: failure after a success keeps the success time.
func TestRecordFailureKeepsSuccess(t *testing.T) {
	ingest, serve := pools(t)
	ctx := context.Background()
	if err := status.RecordSuccess(ctx, ingest, nvd, t0, "v0.16.2"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordFailure(ctx, ingest, nvd, t1, "v0.16.2", "fetch failed"); err != nil {
		t.Fatal(err)
	}
	recs, err := status.List(ctx, serve)
	if err != nil {
		t.Fatal(err)
	}
	r := find(recs, nvd)
	if r == nil || !r.LastSuccessAt.Equal(t0) || !r.LastAttemptAt.Equal(t1) || r.LastError != "fetch failed" {
		t.Errorf("record = %+v", r)
	}
}

// Spec source-status, "Status history is never erased": recording other
// items never removes a record, whatever the configuration lists.
func TestRecordNeverDeletes(t *testing.T) {
	ingest, serve := pools(t)
	ctx := context.Background()
	gone := status.Key{Source: "oval", Feed: "debian", Release: "11"}
	if err := status.RecordSuccess(ctx, ingest, gone, t0, "v0.15.3"); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if err := status.RecordSuccess(ctx, ingest, nvd, t0.Add(time.Duration(i)*time.Hour), "v0.16.2"); err != nil {
			t.Fatal(err)
		}
	}
	recs, err := status.List(ctx, serve)
	if err != nil {
		t.Fatal(err)
	}
	if find(recs, gone) == nil || len(recs) != 2 {
		t.Errorf("records = %+v, want both items", recs)
	}
}

// The serve role reads the records; it cannot write them.
func TestListRows(t *testing.T) {
	ingest, serve := pools(t)
	ctx := context.Background()
	if err := status.RecordSuccess(ctx, ingest, nvd, t0, "v0.16.2"); err != nil {
		t.Fatal(err)
	}
	recs, err := status.List(ctx, serve)
	if err != nil || len(recs) != 1 {
		t.Fatalf("List as serve = %v, %v", recs, err)
	}
	if err := status.RecordSuccess(ctx, serve, nvd, t1, "v0.16.2"); err == nil {
		t.Error("the serve role wrote a status record")
	}
}

// Spec source-status, "Revision on failure" (add-msrc-module design D7): an
// empty version keeps the stored one, because the old data is still what is
// served; a non-empty version overwrites it.
func TestRecordFailureKeepsVersion(t *testing.T) {
	ingest, serve := pools(t)
	ctx := context.Background()
	msrc := status.Key{Source: "msrc"}
	version := func() string {
		t.Helper()
		recs, err := status.List(ctx, serve)
		if err != nil {
			t.Fatal(err)
		}
		r := find(recs, msrc)
		if r == nil {
			t.Fatal("no record")
		}
		return r.UpstreamVersion
	}

	if err := status.RecordFailure(ctx, ingest, msrc, t0, "", "first failure"); err != nil {
		t.Fatal(err)
	}
	if got := version(); got != "" {
		t.Errorf("first-ever failure: version = %q, want empty", got)
	}
	if err := status.RecordSuccess(ctx, ingest, msrc, t0, "sha-a"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordFailure(ctx, ingest, msrc, t1, "", "fetch failed"); err != nil {
		t.Fatal(err)
	}
	if got := version(); got != "sha-a" {
		t.Errorf("after an empty-version failure: version = %q, want sha-a kept", got)
	}
	if err := status.RecordFailure(ctx, ingest, msrc, t1, "v2", "fetch failed"); err != nil {
		t.Fatal(err)
	}
	if got := version(); got != "v2" {
		t.Errorf("after a versioned failure: version = %q, want v2", got)
	}
}
