//go:build integration

package cve

import (
	"context"
	"errors"
	"iter"
	"slices"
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
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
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

	before, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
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
	// Design D6: a failed step changed nothing, so the stamp stays.
	after, err := drv.GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if !after.LastFetchedAt.Equal(before.LastFetchedAt) {
		t.Errorf("LastFetchedAt moved from %v to %v on failed loads", before.LastFetchedAt, after.LastFetchedAt)
	}
}

// noRecords is a fetch that yields nothing, with no error.
func noRecords[T any]() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {}
}

// Spec cve-source, "An empty CVE fetch fails before writing": scenarios
// "Empty advisory stream", "Empty advisory list" and "First load with an
// empty fetch" (design D4). The steps are built from the real feeds' insert
// functions, with the fetch replaced by an empty one.
func TestLoadEmptyFetchKeepsRows(t *testing.T) {
	t.Run("empty advisory stream over earlier rows", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		ctx := context.Background()
		src := NewSource(defaultCVE)
		withSteps(t, map[string]feedStep{FeedPaloAlto: paloaltoStep(
			models.Paloalto{AdvisoryID: "PAN-SA-2099-0001", CveID: "CVE-2099-0101", Title: "pan"})})
		if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedPaloAlto}); err != nil {
			t.Fatal(err)
		}

		withSteps(t, map[string]feedStep{FeedPaloAlto: func(drv cvedb.DB) error {
			return paloaltoInsert(drv, noRecords[models.Paloalto]())
		}})
		err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedPaloAlto})
		if err == nil || !strings.Contains(err.Error(), "no paloalto records fetched") {
			t.Fatalf("error = %v, want one saying no paloalto records were fetched", err)
		}
		if n := count(t, readDriver(t, sourceDSN).CountPaloalto); n != 1 {
			t.Errorf("paloalto rows = %d, want the 1 earlier row", n)
		}
	})
	t.Run("empty advisory list over earlier rows", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		ctx := context.Background()
		src := NewSource(defaultCVE)
		withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
		if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
			t.Fatal(err)
		}

		withSteps(t, map[string]feedStep{FeedFortinet: func(drv cvedb.DB) error {
			return fortinetInsert(drv, []models.Fortinet{})
		}})
		err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet})
		if err == nil || !strings.Contains(err.Error(), "no fortinet records fetched") {
			t.Fatalf("error = %v, want one saying no fortinet records were fetched", err)
		}
		if n := count(t, readDriver(t, sourceDSN).CountFortinet); n != 1 {
			t.Errorf("fortinet rows = %d, want the 1 earlier row", n)
		}
	})
	t.Run("first load", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		ctx := context.Background()
		withSteps(t, map[string]feedStep{FeedCisco: func(drv cvedb.DB) error {
			return ciscoInsert(drv, noRecords[models.Cisco]())
		}})
		err := NewSource(defaultCVE).Load(ctx, sourceDSN, ingest.Item{Feed: FeedCisco})
		if err == nil || !strings.Contains(err.Error(), "no cisco records fetched") {
			t.Fatalf("error = %v, want one saying no cisco records were fetched", err)
		}
	})
	t.Run("the other iterator feeds", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		ctx := context.Background()
		withSteps(t, map[string]feedStep{
			FeedVulnCheck: func(drv cvedb.DB) error { return vulncheckInsert(drv, noRecords[models.Vulncheck]()) },
			FeedEUVD:      func(drv cvedb.DB) error { return euvdInsert(drv, noRecords[models.Euvd]()) },
		})
		for _, feed := range []string{FeedVulnCheck, FeedEUVD} {
			err := NewSource(defaultCVE).Load(ctx, sourceDSN, ingest.Item{Feed: feed})
			if err == nil || !strings.Contains(err.Error(), "no "+feed+" records fetched") {
				t.Errorf("%s: error = %v, want one saying no records were fetched", feed, err)
			}
		}
	})
}

// Spec cve-source, "A CVE load that leaves its feed empty fails": scenario
// "Empty download inside the insert" (design D5). nvd, mitre and jvn download
// inside their Insert*, which cannot run without the network. A replaced
// step with upstream's real delete-and-commit over an empty feed has the same
// effect: InsertFortinet(nil) commits an empty fortinet.
func TestLoadEmptyAfterInsertFails(t *testing.T) {
	_, sourceDSN := loadDB(t)
	ctx := context.Background()
	src := NewSource(defaultCVE)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}

	before, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}

	withSteps(t, map[string]feedStep{FeedFortinet: func(drv cvedb.DB) error { return drv.InsertFortinet(nil) }})
	err = src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet})
	if err == nil || !strings.Contains(err.Error(), "fortinet holds no records after the load") {
		t.Fatalf("error = %v, want one saying fortinet holds no records after the load", err)
	}
	if n := count(t, readDriver(t, sourceDSN).CountFortinet); n != 0 {
		t.Errorf("fortinet rows = %d, want 0 (upstream's insert committed an empty feed)", n)
	}
	// Design D6: the data changed, so the stamp that serve's list caches
	// follow moves although the item fails.
	after, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if !after.LastFetchedAt.After(before.LastFetchedAt) {
		t.Errorf("LastFetchedAt = %v, want after %v", after.LastFetchedAt, before.LastFetchedAt)
	}
}

// Spec cve-source, "A CVE load that leaves its feed empty fails": scenario
// "Lists follow the emptied feed" (design D6), at store level as the other
// list tests are. A walk after the emptying load no longer lists the IDs,
// with the same Store, so its cache followed the stamp.
func TestListsFollowEmptiedFeed(t *testing.T) {
	pg, sourceDSN := loadDB(t)
	ctx := context.Background()
	src := NewSource(defaultCVE)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(
		fortinetAdv("CVE-2099-0001", "one"), fortinetAdv("CVE-2099-0002", "two"))})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}

	store := serveStore(t, pg)
	got, err := store.ListIDs(ctx, "")
	if err != nil || !slices.Equal(got, []string{"CVE-2099-0001", "CVE-2099-0002"}) {
		t.Fatalf("ListIDs = %v, %v; want the two loaded IDs", got, err)
	}

	withSteps(t, map[string]feedStep{FeedFortinet: func(drv cvedb.DB) error { return drv.InsertFortinet(nil) }})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err == nil {
		t.Fatal("a load that emptied the feed succeeded")
	}
	got, err = store.ListIDs(ctx, "")
	if err != nil || len(got) != 0 {
		t.Errorf("ListIDs after the emptying load = %v, %v; want none", got, err)
	}
}

// Spec cve-source, "A CVE feed load replaces that feed's data": scenario
// "Fetch fails part way" (design D9, CR-030). Upstream's InsertEuvd deletes
// the feed's rows, then returns on an iterator error without tx.Rollback().
// The deletes stay uncommitted on a connection that is idle in transaction,
// so the earlier rows survive: the test pins that outcome, not the mechanism,
// and still passes if a bump adds the rollback.
//
// It must be this test's last euvd load: the open transaction keeps its row
// locks until the test's container ends.
func TestLoadIteratorErrorKeepsRows(t *testing.T) {
	_, sourceDSN := loadDB(t)
	ctx := context.Background()
	src := NewSource(defaultCVE)
	when := time.Date(2099, 1, 2, 0, 0, 0, 0, time.UTC)
	record := func(id string) models.Euvd {
		return models.Euvd{
			EuvdID: id, EnisaUUID: id, DatePublished: when, DateUpdated: when,
			Aliases: []models.EuvdAlias{{Alias: "CVE-2099-0001"}},
		}
	}
	step := func(seq iter.Seq2[models.Euvd, error]) feedStep {
		return func(drv cvedb.DB) error { return drv.InsertEuvd(seq) }
	}

	withSteps(t, map[string]feedStep{FeedEUVD: step(func(yield func(models.Euvd, error) bool) {
		yield(record("EUVD-2099-0001"), nil)
	})})
	if err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedEUVD}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, readDriver(t, sourceDSN).CountEuvd); n != 1 {
		t.Fatalf("euvd rows = %d after the first load, want 1", n)
	}

	broken := errors.New("stream broke")
	withSteps(t, map[string]feedStep{FeedEUVD: step(func(yield func(models.Euvd, error) bool) {
		if yield(record("EUVD-2099-0002"), nil) {
			yield(models.Euvd{}, broken)
		}
	})})
	err := src.Load(ctx, sourceDSN, ingest.Item{Feed: FeedEUVD})
	if !errors.Is(err, broken) {
		t.Fatalf("error = %v, want the stream's error", err)
	}
	if n := count(t, readDriver(t, sourceDSN).CountEuvd); n != 1 {
		t.Errorf("euvd rows = %d through a new driver, want the 1 earlier row", n)
	}
}
