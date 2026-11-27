package oval

import "testing"

// TEST-021 for oval (S4 decision D1; design D7): goval's unexported
// db.newDB, pulled in by the linkname in driver.go, builds a driver whose
// dialect is set, so OpenDB accepts it without NewDB's migration. On an
// upstream bump a rename fails the link, a changed signature fails
// TestLinknameSignatures, and a changed meaning fails here.
func TestNewDBName(t *testing.T) {
	drv, err := newDB(dialect)
	if err != nil {
		t.Fatal(err)
	}
	if drv == nil || drv.Name() != "postgres" {
		t.Fatalf("newDB(%q) = %v, want a driver named postgres", dialect, drv)
	}
}
