//go:build integration

package oval

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
)

// sortedValues sorts each list of m, so maps compare as sets per key.
func sortedValues(m map[string][]string) map[string][]string {
	out := make(map[string][]string, len(m))
	for k, v := range m {
		out[k] = slices.Sorted(slices.Values(v))
	}
	return out
}

// Design D9, owner decision O4 a: our Debian advisory read on PostgreSQL
// equals upstream's GetAdvisories on SQLite, where upstream's rule works,
// over the same fixture; and upstream's rule fails on PostgreSQL, which is
// why the read exists (`Preload("Debian", "dsa != \"\"")`, db/rdb.go).
func TestDebianAdvisoriesMatchUpstream(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	fixture := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	mustLoadItem(t, ingestDSN, "debian", "12", filesStep(fixture))

	// The same fixture in SQLite, through upstream's own driver.
	lite, err := ovaldb.NewDB("sqlite3", filepath.Join(t.TempDir(), "oval.sqlite3"), false, ovaldb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lite.CloseDB() })
	roots, err := buildDebian("12", Fetched{Files: []fetchFile{fixture}})
	if err != nil {
		t.Fatal(err)
	}
	for i := range roots {
		if err := lite.InsertOval(&roots[i]); err != nil {
			t.Fatal(err)
		}
	}
	want, err := lite.GetAdvisories(ovalconfig.Debian, "12")
	if err != nil {
		t.Fatal(err)
	}
	if len(want) < 2 {
		t.Fatalf("upstream finds %d DSAs in the fixture, want several", len(want))
	}

	s := serveStore(t, pg.ServeDSN)
	got, loaded, err := s.debianAdvisories(context.Background(), "12")
	if err != nil || !loaded {
		t.Fatalf("debianAdvisories = loaded %v, %v", loaded, err)
	}
	if !reflect.DeepEqual(sortedValues(got), sortedValues(want)) {
		t.Errorf("our read = %v\nupstream on SQLite = %v", got, want)
	}

	drv, err := s.drv.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := drv.GetAdvisories(ovalconfig.Debian, "12"); err == nil {
		t.Error("upstream's Debian GetAdvisories now works on PostgreSQL; the narrow read may no longer be needed (design D9)")
	}
}

// A never-loaded schema reads as not loaded, with no error.
func TestDebianAdvisoriesNeverLoaded(t *testing.T) {
	pg, _ := loadDB(t)
	s := serveStore(t, pg.ServeDSN)
	got, loaded, err := s.debianAdvisories(context.Background(), "12")
	if err != nil || loaded || len(got) != 0 {
		t.Errorf("debianAdvisories = %v, loaded %v, %v; want nothing, not loaded, no error", got, loaded, err)
	}
}
