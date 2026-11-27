//go:build integration

package oval

import (
	"context"
	"slices"
	"testing"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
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

// stampOf reads family's release stamp through s's driver.
func stampOf(t *testing.T, s *Store, gfam, rel string) time.Time {
	t.Helper()
	var stamp time.Time
	if _, err := s.query(context.Background(), "stamp", func(d ovaldb.DB) (err error) {
		stamp, err = d.GetLastModified(gfam, rel)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return stamp
}

// advisoriesOf builds family's release advisory list through a new store.
func advisoriesOf(t *testing.T, serveDSN, family, rel string) []OvalAdvisoryCves {
	t.Helper()
	l, err := serveStore(t, serveDSN).Advisories(context.Background(), family, rel)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// Spec oval-source, "OVAL reads see each root from one load": scenario
// "Advisory list built during a reload" (design D3, D5). A reload, with one
// advisory renamed, commits after the first build of the list and before
// it is kept. The first answer is one load's list, the build is not kept
// under the earlier load's stamp, and the next request answers from the
// new load. Debian's list comes from our own read, SUSE's from goval's.
func TestAdvisoriesDuringReload(t *testing.T) {
	for _, c := range []struct {
		family, gfam, rel string
		file, target, url string
		old, new          string
	}{
		{"debian", ovalconfig.Debian, "12", "debian/oval-definitions-bookworm.xml", "12", debianURL, "DSA-6182", "DSA-9182"},
		{"suse-enterprise-server", ovalconfig.SUSEEnterpriseServer, "15", "suse/suse.linux.enterprise.server.15.xml", "15", slesURL, "SUSE-SU-2015:1062-1", "SUSE-SU-2099:0001-1"},
	} {
		t.Run(c.family, func(t *testing.T) {
			pg, dsn := loadDB(t)
			first := sample(t, c.file, c.target, c.url)
			mustLoadItem(t, dsn, c.family, c.rel, filesStep(first))
			var second fetchFile
			if c.gfam == ovalconfig.Debian {
				second = withBody(t, first, ">"+c.old+"<", ">"+c.new+"<")
			} else {
				second = withBody(t, first, `ref_id="`+c.old+`"`, `ref_id="`+c.new+`"`)
			}

			// The release (a SUSE service pack) whose list names c.old.
			rel := ""
			for _, r := range []string{c.rel, c.rel + ".6", c.rel + ".7"} {
				if slices.ContainsFunc(advisoriesOf(t, pg.ServeDSN, c.family, r), func(a OvalAdvisoryCves) bool { return a.AdvisoryID == c.old }) {
					rel = r
					break
				}
			}
			if rel == "" {
				t.Fatalf("no %s release lists %s", c.family, c.old)
			}
			before := advisoriesOf(t, pg.ServeDSN, c.family, rel)

			s := serveStore(t, pg.ServeDSN)
			oldStamp := stampOf(t, s, c.gfam, rel)
			reloads := 0
			s.afterAdvisoryBuild = func() {
				if reloads++; reloads == 1 {
					mustLoadItem(t, dsn, c.family, c.rel, filesStep(second))
				}
			}
			got, err := s.Advisories(context.Background(), c.family, rel)
			s.afterAdvisoryBuild = nil
			if err != nil {
				t.Fatal(err)
			}
			after := advisoriesOf(t, pg.ServeDSN, c.family, rel)
			if !slices.ContainsFunc(after, func(a OvalAdvisoryCves) bool { return a.AdvisoryID == c.new }) {
				t.Fatalf("the reload's list does not name %s", c.new)
			}
			if g := mustJSON(t, got); g != mustJSON(t, before) && g != mustJSON(t, after) {
				t.Errorf("the first answer is neither load's list:\n got %s\nwant %s\n  or %s", g, mustJSON(t, before), mustJSON(t, after))
			}
			if _, ok := s.advisories.lookup(c.gfam+"/"+rel, oldStamp); ok {
				t.Error("a list built while a reload committed is kept under the earlier load's stamp")
			}
			next, err := s.Advisories(context.Background(), c.family, rel)
			if err != nil {
				t.Fatal(err)
			}
			if g := mustJSON(t, next); g != mustJSON(t, after) {
				t.Errorf("the next request:\n got %s\nwant the new load's %s", g, mustJSON(t, after))
			}
		})
	}
}

// Spec oval-source, "OVAL reads see each root from one load": scenario
// "CVE lookup during a reload" (design D2, D5). A reload of debian/12
// commits between the lookup's ID query and its definitions' load; the
// answer equals the one taken before the reload, with all its packages and
// CVEs.
func TestCveLookupDuringReload(t *testing.T) {
	pg, dsn := loadDB(t)
	step := debianStep(t)
	mustLoadItem(t, dsn, "debian", "12", step)
	s := serveStore(t, pg.ServeDSN)
	ctx := context.Background()

	const cve = "CVE-2006-10003"
	want, err := s.ByCve(ctx, "debian", "12", cve, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 || len(want[0].AffectedPackages) == 0 || len(want[0].Advisory.Cves) == 0 {
		t.Fatalf("%s before the reload = %+v; want a definition with packages and CVEs", cve, want)
	}

	reloads := 0
	s.betweenReads = func() {
		reloads++
		mustLoadItem(t, dsn, "debian", "12", step)
	}
	got, err := s.ByCve(ctx, "debian", "12", cve, "")
	s.betweenReads = nil
	if err != nil {
		t.Fatal(err)
	}
	if reloads != 1 {
		t.Fatalf("the reload ran %d times between the lookup's reads, want once", reloads)
	}
	if g, w := canonical(t, got), canonical(t, want); g != w {
		t.Errorf("%s during a reload:\n got %s\nwant %s", cve, g, w)
	}
}
