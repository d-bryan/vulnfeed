//go:build integration

package cpe

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// loadDB starts PostgreSQL, prepares it as ingest does (schemas, grants),
// sets the upstream globals and the cpe revision, and returns the ingest
// role's cpe DSN.
func loadDB(t *testing.T) (pg *dbtest.Postgres, sourceDSN string) {
	t.Helper()
	pg = dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	// The PostgreSQL load records it in fetch_meta; ApplyUpstreamSettings no
	// longer sets it, since the SQLite load has no fetch_meta.
	cpeconfig.Revision = upstreamVersion()
	sourceDSN, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return pg, sourceDSN
}

// fx is one fixture CPE: its title, its CPE string as the feed gives it
// (2.3 for nvd and vuls, a 2.2 URI for jvn) and whether it is deprecated.
type fx struct {
	title, cpe string
	deprecated bool
}

// fixtureStep inserts rows as fetchType through upstream's InsertCpes, as
// the real steps insert what they fetch.
func fixtureStep(fetchType models.FetchType, rows ...fx) LoadStep {
	var cpes models.FetchedCPEs
	for _, r := range rows {
		// One CPE per FetchedCPE: upstream's ConvertToModels reads one
		// result per entry (design, Risks).
		f := models.FetchedCPE{Title: r.title, CPEs: []string{r.cpe}}
		if r.deprecated {
			cpes.Deprecated = append(cpes.Deprecated, f)
		} else {
			cpes.CPEs = append(cpes.CPEs, f)
		}
	}
	return func(drv cpedb.DB) (int, error) { return len(rows), drv.InsertCpes(fetchType, cpes) }
}

// load runs the PostgreSQL load of one feed with its step replaced.
func load(t *testing.T, sourceDSN, feed string, step LoadStep) error {
	t.Helper()
	return loadPostgres(context.Background(), sourceDSN, feed, step)
}

// mustLoad is load that fails the test on error.
func mustLoad(t *testing.T, sourceDSN, feed string, step LoadStep) {
	t.Helper()
	if err := load(t, sourceDSN, feed, step); err != nil {
		t.Fatalf("load %s: %v", feed, err)
	}
}

// storedCPEs lists the stored cpe_fs values of one fetch type, sorted.
func storedCPEs(t *testing.T, sourceDSN string, fetchType models.FetchType) []string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT cpe_fs FROM categorized_cpes WHERE fetch_type = $1", string(fetchType))
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

// readDriver opens the cpe schema through the ingest DSN to inspect it.
func readDriver(t *testing.T, sourceDSN string) cpedb.DB {
	t.Helper()
	drv, err := cpedb.NewDB("postgres", sourceDSN, false, cpedb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = drv.CloseDB() })
	return drv
}

const (
	goFS     = "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"
	goFS2    = "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"
	kernelFS = "cpe:2.3:o:linux:linux_kernel:6.1:*:*:*:*:*:*:*"
)

// Spec cpe-source, "CPE loads record the upstream version": the upstream
// fetch metadata records the pinned version; design D3 (the load migrates
// the cpe schema).
func TestLoadMigratesAndStampsFetchMeta(t *testing.T) {
	_, sourceDSN := loadDB(t)
	before := time.Now()
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))

	meta, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if meta.GoCPEDictRevision != "v0.10.0" {
		t.Errorf("fetch_meta revision = %q, want v0.10.0", meta.GoCPEDictRevision)
	}
	if meta.LastFetchedAt.Before(before.Add(-time.Second)) {
		t.Errorf("fetch_meta LastFetchedAt = %v, want at or after %v", meta.LastFetchedAt, before)
	}
	if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS}) {
		t.Errorf("vuls CPEs = %v, want [%s]", got, goFS)
	}
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Reload".
func TestLoadReplacesOnlyItsFeed(t *testing.T) {
	_, sourceDSN := loadDB(t)
	mustLoad(t, sourceDSN, FeedNVD, fixtureStep(models.NVD, fx{title: "Linux Kernel 6.1", cpe: kernelFS}))
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))

	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.4", cpe: goFS2}))

	if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS2}) {
		t.Errorf("vuls CPEs = %v after reload, want only [%s]", got, goFS2)
	}
	if got := storedCPEs(t, sourceDSN, models.NVD); !slices.Equal(got, []string{kernelFS}) {
		t.Errorf("nvd CPEs = %v, want [%s] (untouched)", got, kernelFS)
	}
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Unreachable feed": a failing fetch writes nothing.
func TestLoadFetchFailureKeepsRows(t *testing.T) {
	_, sourceDSN := loadDB(t)
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))

	failing := func(cpedb.DB) (int, error) { return 0, errors.New("download failed") }
	err := load(t, sourceDSN, FeedVuls, failing)
	if err == nil || !strings.Contains(err.Error(), "download failed") {
		t.Fatalf("error = %v, want the fetch's error", err)
	}
	if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS}) {
		t.Errorf("vuls CPEs = %v, want the earlier [%s]", got, goFS)
	}
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "New CPEs not committed" (design D3, O5). A step that reports CPEs but
// leaves the table as it was stands in for upstream's ignored Commit result.
func TestLoadDetectsUncommittedInsert(t *testing.T) {
	lost := func(n int) LoadStep { return func(cpedb.DB) (int, error) { return n, nil } }
	const wantErr = "the new CPEs were not committed"

	t.Run("over earlier rows", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))
		before, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}

		err = load(t, sourceDSN, FeedVuls, lost(1))
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("error = %v, want %q", err, wantErr)
		}
		if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS}) {
			t.Errorf("vuls CPEs = %v, want the earlier [%s]", got, goFS)
		}
		after, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}
		if !after.LastFetchedAt.Equal(before.LastFetchedAt) {
			t.Errorf("LastFetchedAt moved from %v to %v on a failed load", before.LastFetchedAt, after.LastFetchedAt)
		}
	})
	t.Run("over an empty table", func(t *testing.T) {
		// Over an empty table a lost commit and a dropped row look the same,
		// so the load is a short insert (design D3).
		_, sourceDSN := loadDB(t)
		err := load(t, sourceDSN, FeedVuls, lost(1))
		if err == nil || !strings.Contains(err.Error(), "inserted 0 of 1 CPEs") {
			t.Fatalf("error = %v, want %q", err, "inserted 0 of 1 CPEs")
		}
	})
	t.Run("reloads pass", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		mustLoad(t, sourceDSN, FeedNVD, fixtureStep(models.NVD, fx{title: "Linux Kernel 6.1", cpe: kernelFS}))
		mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))
		// An unchanged feed: the same rows again, under new IDs.
		mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))
		// A changed feed.
		mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.4", cpe: goFS2}))
		if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS2}) {
			t.Errorf("vuls CPEs = %v after the reloads, want [%s]", got, goFS2)
		}
	})
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Insert fails part way". The second chunk overflows varchar(255) after
// the delete and the first chunk ran, inside upstream's transaction.
func TestLoadInsertFailureKeepsRows(t *testing.T) {
	_, sourceDSN := loadDB(t)
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: "Go 1.3rc1", cpe: goFS}))

	rows := make([]fx, 0, 30)
	for range 29 { // more than one batch-size (25) chunk before the bad row
		rows = append(rows, fx{title: "Go 1.4", cpe: goFS2})
	}
	rows = append(rows, fx{title: "too long", cpe: "cpe:2.3:a:golang:" + strings.Repeat("x", 300) + ":1:*:*:*:*:*:*:*"})
	if err := load(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, rows...)); err == nil {
		t.Fatal("load with an oversized CPE succeeded")
	}
	if got := storedCPEs(t, sourceDSN, models.Vuls); !slices.Equal(got, []string{goFS}) {
		t.Errorf("vuls CPEs = %v, want the earlier [%s]", got, goFS)
	}
}

// emptyFetcher stands in for a feed whose download yields no CPE.
func emptyFetcher() (models.FetchedCPEs, error) { return models.FetchedCPEs{}, nil }

// Spec cpe-source, "An empty CPE fetch fails before writing": scenarios
// "Empty fetch over earlier CPEs" and "First load with an empty fetch"
// (design D2). The step is the real fetchStep over a fetcher that returns
// nothing.
func TestLoadEmptyFetchKeepsRows(t *testing.T) {
	const wantErr = "no CPEs fetched"

	t.Run("over earlier rows", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		mustLoad(t, sourceDSN, FeedNVD, fixtureStep(models.NVD, fx{title: "Linux Kernel 6.1", cpe: kernelFS}))
		before, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}

		err = load(t, sourceDSN, FeedNVD, fetchStep(emptyFetcher, models.NVD))
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("error = %v, want %q", err, wantErr)
		}
		if got := storedCPEs(t, sourceDSN, models.NVD); !slices.Equal(got, []string{kernelFS}) {
			t.Errorf("nvd CPEs = %v, want the earlier [%s]", got, kernelFS)
		}
		after, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}
		if !after.LastFetchedAt.Equal(before.LastFetchedAt) {
			t.Errorf("LastFetchedAt moved from %v to %v on an empty fetch", before.LastFetchedAt, after.LastFetchedAt)
		}
	})
	t.Run("first load", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		err := load(t, sourceDSN, FeedVuls, fetchStep(emptyFetcher, models.Vuls))
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("error = %v, want %q", err, wantErr)
		}
	})
}

// reporting is a step that inserts what step inserts but reports fetched
// CPEs, as a fetch that yielded more than the insert stored.
func reporting(fetched int, step LoadStep) LoadStep {
	return func(drv cpedb.DB) (int, error) {
		_, err := step(drv)
		return fetched, err
	}
}

const (
	jvnURI  = "cpe:/a:golang:go:1.3"
	jvnURI2 = "cpe:/a:golang:go:1.4"
)

// Spec cpe-source, "A short CPE insert is reported" (design D3, CR-035):
// scenarios "CPEs dropped by the insert", "Every CPE dropped" and "Complete
// insert". The exact count check covers nvd and vuls; jvn has only the zero
// rule, because its URIs were never measured to unbind one for one.
func TestLoadDetectsShortInsert(t *testing.T) {
	t.Run("vuls inserts 2 of 3", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		before, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}
		step := reporting(3, fixtureStep(models.Vuls,
			fx{title: "Go 1.3rc1", cpe: goFS}, fx{title: "Go 1.4", cpe: goFS2}))
		err = load(t, sourceDSN, FeedVuls, step)
		if err == nil || !strings.Contains(err.Error(), "inserted 2 of 3 CPEs") {
			t.Fatalf("error = %v, want %q", err, "inserted 2 of 3 CPEs")
		}
		if got := storedCPEs(t, sourceDSN, models.Vuls); len(got) != 2 {
			t.Errorf("vuls CPEs = %v, want the 2 committed rows", got)
		}
		// Design D6: committed data moves the cache stamp even when the
		// item fails, so serve's lists follow the stored CPEs. (A load that
		// fails with errNotCommitted keeps the stamp: see
		// TestLoadDetectsUncommittedInsert.)
		after, err := readDriver(t, sourceDSN).GetFetchMeta()
		if err != nil {
			t.Fatal(err)
		}
		if !after.LastFetchedAt.After(before.LastFetchedAt) {
			t.Errorf("LastFetchedAt = %v, want after %v for a short insert", after.LastFetchedAt, before.LastFetchedAt)
		}
	})
	t.Run("jvn inserts 0 of 2", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		err := load(t, sourceDSN, FeedJVN, reporting(2, fixtureStep(models.JVN)))
		if err == nil || !strings.Contains(err.Error(), "inserted 0 of 2 CPEs") {
			t.Fatalf("error = %v, want %q", err, "inserted 0 of 2 CPEs")
		}
		if strings.Contains(err.Error(), "still in place") {
			t.Errorf("error = %v, must not say the earlier rows are still in place", err)
		}
	})
	t.Run("jvn inserts 2 of 3 passes", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		step := reporting(3, fixtureStep(models.JVN,
			fx{title: "Go 1.3", cpe: jvnURI}, fx{title: "Go 1.4", cpe: jvnURI2}))
		mustLoad(t, sourceDSN, FeedJVN, step)
	})
	t.Run("nvd current and deprecated pass", func(t *testing.T) {
		_, sourceDSN := loadDB(t)
		mustLoad(t, sourceDSN, FeedNVD, fixtureStep(models.NVD,
			fx{title: "Go 1.3rc1", cpe: goFS},
			fx{title: "Go 1.4", cpe: goFS2, deprecated: true},
			fx{title: "Linux Kernel 6.1", cpe: kernelFS}))
		if got := storedCPEs(t, sourceDSN, models.NVD); len(got) != 3 {
			t.Errorf("nvd CPEs = %v, want 3", got)
		}
	})
}
