//go:build integration

package cve

import (
	"context"
	"errors"
	"iter"
	"strings"
	"testing"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// loadDB starts PostgreSQL, prepares it as ingest does (schemas, grants),
// sets the upstream globals and the cve revision, and returns the ingest
// role's cve DSN.
func loadDB(t *testing.T) (pg *dbtest.Postgres, sourceDSN string) {
	t.Helper()
	pg = dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	ingest.SetUpstreamSettings("")
	NewSource(defaultCVE).ApplyUpstreamSettings()
	sourceDSN, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return pg, sourceDSN
}

// withSteps replaces feed steps for one test, so loads need no network.
func withSteps(t *testing.T, steps map[string]feedStep) {
	t.Helper()
	saved := feedSteps
	merged := map[string]feedStep{}
	for k, v := range saved {
		merged[k] = v
	}
	for k, v := range steps {
		merged[k] = v
	}
	feedSteps = merged
	t.Cleanup(func() { feedSteps = saved })
}

// fortinetStep inserts fixture advisories, as the real step inserts fetched ones.
func fortinetStep(advs ...models.Fortinet) feedStep {
	return func(drv cvedb.DB) error { return drv.InsertFortinet(advs) }
}

// paloaltoStep inserts fixture advisories through upstream's iterator API.
func paloaltoStep(advs ...models.Paloalto) feedStep {
	return func(drv cvedb.DB) error {
		var seq iter.Seq2[models.Paloalto, error] = func(yield func(models.Paloalto, error) bool) {
			for _, a := range advs {
				if !yield(a, nil) {
					return
				}
			}
		}
		return drv.InsertPaloalto(seq)
	}
}

func fortinetAdv(cveID, title string) models.Fortinet {
	return models.Fortinet{
		AdvisoryID: "FG-IR-99-" + cveID[len(cveID)-3:], CveID: cveID, Title: title,
		PublishedDate: time.Date(2099, 1, 2, 0, 0, 0, 0, time.UTC),
	}
}

// readDriver opens the cve schema through the ingest DSN to inspect it.
func readDriver(t *testing.T, sourceDSN string) cvedb.DB {
	t.Helper()
	drv, err := cvedb.NewDB("postgres", sourceDSN, false, cvedb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = drv.CloseDB() })
	return drv
}

func count(t *testing.T, f func() (int, error)) int {
	t.Helper()
	n, err := f()
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Spec cve-source, "CVE loads record the upstream version": scenario
// "Version recorded"; design D3 (the load migrates the cve schema).
func TestLoadMigratesAndStampsFetchMeta(t *testing.T) {
	_, sourceDSN := loadDB(t)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})

	before := time.Now()
	if err := NewSource(defaultCVE).Load(context.Background(), sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}
	drv := readDriver(t, sourceDSN)
	meta, err := drv.GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if meta.GoCVEDictRevision != "v0.16.2" {
		t.Errorf("fetch_meta revision = %q, want v0.16.2", meta.GoCVEDictRevision)
	}
	if meta.LastFetchedAt.Before(before.Add(-time.Second)) {
		t.Errorf("fetch_meta LastFetchedAt = %v, want at or after %v", meta.LastFetchedAt, before)
	}
	if n := count(t, drv.CountFortinet); n != 1 {
		t.Errorf("fortinet rows = %d, want 1", n)
	}
}

// Spec cve-source, "A CVE feed load replaces that feed's data": scenario
// "Reload".
func TestLoadReplacesOnlyItsFeed(t *testing.T) {
	_, sourceDSN := loadDB(t)
	src := NewSource(defaultCVE)
	ctx := context.Background()

	withSteps(t, map[string]feedStep{
		FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"), fortinetAdv("CVE-2099-0002", "two")),
		FeedPaloAlto: paloaltoStep(models.Paloalto{AdvisoryID: "PAN-SA-2099-0001", CveID: "CVE-2099-0101", Title: "pan"}),
	})
	for _, f := range []string{FeedFortinet, FeedPaloAlto} {
		if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: f}); err != nil {
			t.Fatal(err)
		}
	}

	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0003", "three"))})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}

	drv := readDriver(t, sourceDSN)
	if n := count(t, drv.CountFortinet); n != 1 {
		t.Errorf("fortinet rows = %d after reload, want 1 (replaced)", n)
	}
	got, err := drv.Get("CVE-2099-0003")
	if err != nil || len(got.Fortinets) != 1 {
		t.Errorf("CVE-2099-0003 fortinet records = %v, %v; want the reloaded one", got, err)
	}
	if n := count(t, drv.CountPaloalto); n != 1 {
		t.Errorf("paloalto rows = %d, want 1 (untouched)", n)
	}
}

// Spec cve-source, "A CVE feed load replaces that feed's data": a failed
// load keeps the feed's earlier rows (BR-004). The failure happens inside
// upstream's own insert transaction: the title overflows varchar(255).
func TestLoadFailureKeepsRows(t *testing.T) {
	_, sourceDSN := loadDB(t)
	src := NewSource(defaultCVE)
	ctx := context.Background()

	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}

	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0002", strings.Repeat("x", 300)))})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err == nil {
		t.Fatal("load with an oversized title succeeded")
	}

	withSteps(t, map[string]feedStep{FeedFortinet: func(cvedb.DB) error { return errors.New("download failed") }})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err == nil {
		t.Fatal("load with a failing step succeeded")
	}

	drv := readDriver(t, sourceDSN)
	got, err := drv.Get("CVE-2099-0001")
	if err != nil || len(got.Fortinets) != 1 {
		t.Errorf("CVE-2099-0001 fortinet records = %v, %v; want the earlier load kept", got, err)
	}
	if n := count(t, drv.CountFortinet); n != 1 {
		t.Errorf("fortinet rows = %d, want 1", n)
	}
}
