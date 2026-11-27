//go:build integration

package cpe

import (
	"context"
	"errors"
	"slices"
	"testing"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

const (
	newcoFS    = "cpe:2.3:a:newco:widget:1.0:*:*:*:*:*:*:*"
	newcoTitle = "Newco Widget 1.0"
)

// loadDBFor returns the ingest role's cpe DSN for a database loadFixtures
// started.
func loadDBFor(t *testing.T, pg *dbtest.Postgres) (*dbtest.Postgres, string) {
	t.Helper()
	sourceDSN, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return pg, sourceDSN
}

func hasPair(pairs []CpeVendorProduct, vendor, product string) bool {
	return slices.ContainsFunc(pairs, func(p CpeVendorProduct) bool { return p.Vendor == vendor && p.Product == product })
}

// Spec cpe-source, "CPE lists follow every committed insert": scenario
// "Insert committed, load failed" (fix-api-data-edge-cases D4, O4). A reload
// of vuls commits CPEs for a new pair through upstream's InsertCpes and then
// fails before the load records its fetch time. LastFetchedAt is unchanged;
// the next list, entries and search read must still see the new CPEs.
func TestListsFollowCommittedInsertOfFailedLoad(t *testing.T) {
	pg := loadFixtures(t)
	_, sourceDSN := loadDBFor(t, pg)
	s := serveStore(t, pg, everyFeed)
	ctx := context.Background()

	pairs, err := s.ListPairs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if hasPair(pairs, "newco", "widget") {
		t.Fatal("the new pair is listed before the load")
	}
	if _, err := s.ListEntries(ctx, "golang", "go"); err != nil { // warm a per-pair entry too
		t.Fatal(err)
	}
	before, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}

	boom := errors.New("a step after the insert failed")
	step := func(drv cpedb.DB) (int, error) {
		n, err := fixtureStep(models.Vuls, fx{title: newcoTitle, cpe: newcoFS})(drv)
		if err != nil {
			return n, err
		}
		return n, boom
	}
	if err := load(t, sourceDSN, FeedVuls, step); !errors.Is(err, boom) {
		t.Fatalf("load error = %v, want the step's failure", err)
	}
	after, err := readDriver(t, sourceDSN).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if !after.LastFetchedAt.Equal(before.LastFetchedAt) {
		t.Fatalf("LastFetchedAt moved from %v to %v: the load was meant to fail before recording it", before.LastFetchedAt, after.LastFetchedAt)
	}

	pairs, err = s.ListPairs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPair(pairs, "newco", "widget") {
		t.Errorf("ListPairs after the committed insert = %v, want newco/widget", pairs)
	}
	if hasPair(pairs, "vulsio", "only_tool") {
		t.Errorf("ListPairs still holds vulsio/only_tool, which the insert replaced")
	}
	entries, err := s.ListEntries(ctx, "newco", "widget")
	if err != nil || len(entries) != 1 {
		t.Errorf("ListEntries(newco, widget) = %v, %v; want the new CPE", entries, err)
	}
	matches, err := s.Search(ctx, newcoTitle, 5)
	if err != nil || len(matches) == 0 || matches[0].FormattedString != newcoFS {
		t.Errorf("Search(%q) = %v, %v; want the new CPE first", newcoTitle, matches, err)
	}
}

// Spec cpe-source, "CPE lists follow every committed insert": scenario
// "Successful load".
func TestListsFollowSuccessfulLoad(t *testing.T) {
	pg := loadFixtures(t)
	_, sourceDSN := loadDBFor(t, pg)
	s := serveStore(t, pg, everyFeed)
	ctx := context.Background()

	if _, err := s.ListPairs(ctx); err != nil {
		t.Fatal(err)
	}
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, fx{title: newcoTitle, cpe: newcoFS}))
	pairs, err := s.ListPairs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hasPair(pairs, "newco", "widget") {
		t.Errorf("ListPairs after a successful load = %v, want newco/widget", pairs)
	}
}
