//go:build integration

package cpe

// The unit tests of the PostgreSQL load (load_postgres.go), moved here from
// load_test.go so that owned-sqlite-storage phase 3 Task 5 deletes them with
// it (ruling F4). They need no database.

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"
)

// insertFunc stands in for upstream's InsertCpes.
type insertFunc func(models.FetchType, models.FetchedCPEs) error

// stepDB is a driver whose InsertCpes calls insert; any other call panics on
// the nil embedded driver.
type stepDB struct {
	cpedb.DB
	insert insertFunc
}

func (d *stepDB) InsertCpes(ft models.FetchType, c models.FetchedCPEs) error { return d.insert(ft, c) }

// A step counts every CPE string the fetch returned, current and
// deprecated, and inserts them under the feed's fetch type; a failed fetch
// inserts nothing.
func TestFetchStep(t *testing.T) {
	cpes := models.FetchedCPEs{
		CPEs:       []models.FetchedCPE{{Title: "a", CPEs: []string{"x", "y"}}},
		Deprecated: []models.FetchedCPE{{Title: "b", CPEs: []string{"z"}}},
	}
	var gotType models.FetchType
	var inserted bool
	ins := insertFunc(func(ft models.FetchType, c models.FetchedCPEs) error {
		gotType, inserted = ft, true
		if !reflect.DeepEqual(c, cpes) {
			t.Errorf("inserted %+v, want %+v", c, cpes)
		}
		return nil
	})

	n, err := fetchStep(func() (models.FetchedCPEs, error) { return cpes, nil }, models.Vuls)(&stepDB{insert: ins})
	if err != nil || n != 3 || gotType != models.Vuls || !inserted {
		t.Errorf("step = %d, %v, inserted %v as %q; want 3, nil, inserted as vls", n, err, inserted, gotType)
	}

	inserted = false
	_, err = fetchStep(func() (models.FetchedCPEs, error) { return models.FetchedCPEs{}, errors.New("down") }, models.Vuls)(&stepDB{insert: ins})
	if err == nil || !strings.Contains(err.Error(), "down") || inserted {
		t.Errorf("failed fetch: err %v, inserted %v; want the fetch error and no insert", err, inserted)
	}
}

// A feed without a step fails without touching the database.
func TestLoadUnknownFeed(t *testing.T) {
	err := loadFeed(context.Background(), "postgres://nowhere.invalid/x", "nope")
	if err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("error = %v, want one naming the feed", err)
	}
}

// Cancelling stops before a feed starts (design D3).
func TestLoadCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := loadFeed(ctx, "postgres://nowhere.invalid/x", FeedVuls); err == nil {
		t.Fatal("a cancelled load started")
	}
}

// Spec cpe-source, "An empty CPE fetch fails before writing" (design D2): a
// fetch that yields no CPE fails with an error saying so, and InsertCpes,
// which would delete the feed's rows, is never called. A feed that holds
// only deprecated CPEs is not empty.
func TestFetchStepEmptyFails(t *testing.T) {
	var inserted bool
	ins := insertFunc(func(models.FetchType, models.FetchedCPEs) error { inserted = true; return nil })

	for name, cpes := range map[string]models.FetchedCPEs{
		"nothing":           {},
		"entries without":   {CPEs: []models.FetchedCPE{{Title: "a"}}, Deprecated: []models.FetchedCPE{{Title: "b"}}},
		"empty collections": {CPEs: []models.FetchedCPE{}, Deprecated: []models.FetchedCPE{}},
	} {
		inserted = false
		n, err := fetchStep(func() (models.FetchedCPEs, error) { return cpes, nil }, models.NVD)(&stepDB{insert: ins})
		if err == nil || !strings.Contains(err.Error(), "no CPEs fetched") || n != 0 || inserted {
			t.Errorf("%s: step = %d, %v, inserted %v; want 0, an error saying no CPEs fetched, no insert", name, n, err, inserted)
		}
	}

	inserted = false
	deprecated := models.FetchedCPEs{Deprecated: []models.FetchedCPE{{Title: "b", CPEs: []string{"z"}}}}
	n, err := fetchStep(func() (models.FetchedCPEs, error) { return deprecated, nil }, models.NVD)(&stepDB{insert: ins})
	if err != nil || n != 1 || !inserted {
		t.Errorf("deprecated only: step = %d, %v, inserted %v; want 1, nil, inserted", n, err, inserted)
	}
}
