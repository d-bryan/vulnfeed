//go:build integration

package oval

import (
	"context"
	"reflect"
	"slices"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
)

// lookupStore loads the fixtures of amazon/2023, debian/12 and
// suse-enterprise-server/15 and returns a store over them as the serve
// role.
func lookupStore(t *testing.T) *Store {
	t.Helper()
	pg, ingestDSN := loadDB(t)
	loadFixtures(t, ingestDSN)
	return serveStore(t, pg.ServeDSN)
}

func definitionIDs(defs []OvalDefinition) []string {
	out := make([]string, len(defs))
	for i, d := range defs {
		out[i] = d.DefinitionID
	}
	return out
}

// Spec oval-source, "OVAL definitions by package": a definition with two
// matching package rows (Amazon's kernel, one row per arch) appears once;
// results are in definitionId order.
func TestByPackageDedupAndOrder(t *testing.T) {
	s := lookupStore(t)
	ctx := context.Background()

	// goval's join repeats the definition once per matching package row.
	var raw int
	if _, err := s.query(ctx, "raw", func(d ovaldb.DB) error {
		defs, err := d.GetByPackName(ovalconfig.Amazon, "2023", "kernel", "")
		raw = len(defs)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if raw < 2 {
		t.Fatalf("goval returned the kernel definition %d times; the fixture no longer shows the repeat", raw)
	}
	kernel, err := s.ByPackage(ctx, "amazon", "2023", "kernel", "")
	if err != nil {
		t.Fatal(err)
	}
	if ids := definitionIDs(kernel); !slices.Equal(ids, []string{"def-ALAS2023-2026-1710"}) {
		t.Errorf("amazon/2023 kernel = %v, want def-ALAS2023-2026-1710 once", ids)
	}

	perl, err := s.ByPackage(ctx, "debian", "12", "libxml-parser-perl", "")
	if err != nil {
		t.Fatal(err)
	}
	if ids := definitionIDs(perl); len(ids) != 2 || ids[0] >= ids[1] {
		t.Errorf("debian/12 libxml-parser-perl = %v, want two definitions in byte order", ids)
	}
}

// Spec oval-source, "OVAL definitions by package": scenario "Arch filter".
// aarch64 narrows Amazon's packages; for Debian, arch changes nothing.
func TestByPackageArch(t *testing.T) {
	s := lookupStore(t)
	ctx := context.Background()

	kernel, err := s.ByPackage(ctx, "amazon", "2023", "kernel", "aarch64")
	if err != nil {
		t.Fatal(err)
	}
	if len(kernel) != 1 || len(kernel[0].AffectedPackages) == 0 {
		t.Fatalf("amazon/2023 kernel aarch64 = %+v, want one definition with packages", kernel)
	}
	for _, p := range kernel[0].AffectedPackages {
		if p.Arch != "aarch64" {
			t.Errorf("package %s arch %s, want aarch64 only", p.Name, p.Arch)
		}
	}
	all, err := s.ByPackage(ctx, "amazon", "2023", "kernel", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all[0].AffectedPackages) <= len(kernel[0].AffectedPackages) {
		t.Errorf("without arch %d packages, with aarch64 %d; want more without", len(all[0].AffectedPackages), len(kernel[0].AffectedPackages))
	}

	plain, err := s.ByPackage(ctx, "debian", "12", "libxml-parser-perl", "")
	if err != nil {
		t.Fatal(err)
	}
	withArch, err := s.ByPackage(ctx, "debian", "12", "libxml-parser-perl", "aarch64")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plain, withArch) {
		t.Error("arch changed Debian's answer; goval applies it to amazon, oracle and fedora only")
	}
}

// Spec oval-source, "Only configured releases are served": scenario "SUSE
// service pack" (owner decision O1 a). With 15 configured, 15.7 reads the
// 15.7 root: stunnel's SP7-only definition is there and not in 15.6.
func TestByPackageServicePack(t *testing.T) {
	s := lookupStore(t)
	ctx := context.Background()
	sp7, err := s.ByPackage(ctx, "suse-enterprise-server", "15.7", "stunnel", "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(definitionIDs(sp7), "oval:org.opensuse.security:def:20153644") {
		t.Errorf("15.7 stunnel = %v, want the SP7 definition", definitionIDs(sp7))
	}
	sp6, err := s.ByPackage(ctx, "suse-enterprise-server", "15.6", "stunnel", "")
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(definitionIDs(sp6), "oval:org.opensuse.security:def:20153644") {
		t.Error("15.6 holds the SP7-only definition")
	}
}

// Spec oval-source, "OVAL definitions by CVE": scenarios "Known CVE" and
// "Unknown CVE".
func TestByCve(t *testing.T) {
	s := lookupStore(t)
	ctx := context.Background()
	got, err := s.ByCve(ctx, "debian", "12", "CVE-2006-10003", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Debian == nil || got[0].Debian.Dsa != "DSA-6182" {
		t.Errorf("debian/12 CVE-2006-10003 = %+v, want the DSA-6182 definition", got)
	}
	found := false
	for _, c := range got[0].Advisory.Cves {
		found = found || c.CveID == "CVE-2006-10003"
	}
	if !found {
		t.Error("the definition's advisory does not list CVE-2006-10003")
	}

	none, err := s.ByCve(ctx, "debian", "12", "CVE-1999-0001", "")
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("unknown CVE = %v, %v; want an empty, non-nil list", none, err)
	}
}
