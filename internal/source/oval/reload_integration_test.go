//go:build integration

package oval

import (
	"context"
	"testing"
)

// debianStep is debian/12's fixture fetch step.
func debianStep(t *testing.T) FetchStep {
	t.Helper()
	return filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL))
}

// Spec oval-source, "OVAL reads see each root from one load": scenario
// "Package page during a reload" (design D1, D5). A reload of debian/12
// commits between the page's ID query and its definitions' load; the page
// still holds one whole definition and a cursor, equal to the page taken
// before the reload.
func TestPackagePageDuringReload(t *testing.T) {
	pg, dsn := loadDB(t)
	step := debianStep(t)
	mustLoadItem(t, dsn, "debian", "12", step)
	s := serveStore(t, pg.ServeDSN)
	ctx := context.Background()

	const pkg = "libxml-parser-perl" // two definitions in the fixture
	want, err := s.PackagePage(ctx, "debian", "12", pkg, "", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(want.Items) != 1 || want.NextCursor == "" || len(want.Items[0].AffectedPackages) == 0 {
		t.Fatalf("page 1 before the reload = %+v; want one definition with packages and a cursor", want)
	}

	reloads := 0
	s.betweenReads = func() {
		reloads++
		mustLoadItem(t, dsn, "debian", "12", step)
	}
	got, err := s.PackagePage(ctx, "debian", "12", pkg, "", "", 1)
	s.betweenReads = nil
	if err != nil {
		t.Fatal(err)
	}
	if reloads != 1 {
		t.Fatalf("the reload ran %d times, want once", reloads)
	}
	if got.NextCursor != want.NextCursor {
		t.Errorf("nextCursor = %q, want %q", got.NextCursor, want.NextCursor)
	}
	if g, w := canonical(t, got.Items), canonical(t, want.Items); g != w {
		t.Errorf("page 1 during a reload:\n got %s\nwant %s", g, w)
	}
}
