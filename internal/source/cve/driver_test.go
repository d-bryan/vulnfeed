package cve

import (
	"testing"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
)

// TEST-021 (S4 decision D1): upstream's unexported db.newDB, pulled in by
// the linkname in driver.go, builds a driver whose dialect is set, so OpenDB
// accepts it without NewDB's migration. A rename or signature change in an upstream
// bump fails the link; a changed meaning fails here.
func TestNewDBName(t *testing.T) {
	drv, err := newDB(dialect)
	if err != nil {
		t.Fatal(err)
	}
	if drv == nil || drv.Name() != "postgres" {
		t.Fatalf("newDB(%q) = %v, want a driver named postgres", dialect, drv)
	}
}

// add-cursor-pagination design D4: upstream's unexported candidate query,
// (*RDBDriver).getCveIDsByPartVendorProduct, pulled in by linkname. It
// parses the URI before it touches the connection, so a malformed URI
// fails on a driver that was never opened.
func TestCandidatesLinkname(t *testing.T) {
	ids, err := candidates(&cvedb.RDBDriver{}, "not-a-cpe")
	if err == nil {
		t.Fatalf("candidates(not-a-cpe) = %v, want upstream's unbind error", ids)
	}
}

// add-cursor-pagination design D4: upstream's unexported
// filterCveDetailByCpeURI, pulled in by linkname, keeps only the records
// matching the CPE.
func TestFilterByCpeLinkname(t *testing.T) {
	d := &models.CveDetail{
		CveID: "CVE-2024-3400",
		Nvds: []models.Nvd{
			{CveID: "CVE-2024-3400", Cpes: []models.NvdCpe{{CpeBase: models.CpeBase{URI: "cpe:/o:paloaltonetworks:pan-os:10.2.0"}}}},
			{CveID: "CVE-2024-3400", Cpes: []models.NvdCpe{{CpeBase: models.CpeBase{URI: "cpe:/a:example:other:1.0"}}}},
		},
	}
	if err := filterByCpe("cpe:/o:paloaltonetworks:pan-os:10.2.0", d); err != nil {
		t.Fatal(err)
	}
	if len(d.Nvds) != 1 || d.Nvds[0].Cpes[0].URI != "cpe:/o:paloaltonetworks:pan-os:10.2.0" {
		t.Fatalf("filtered NVD records = %+v, want only the pan-os one", d.Nvds)
	}
}
