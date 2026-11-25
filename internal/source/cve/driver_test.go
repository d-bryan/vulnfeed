package cve

import (
	"testing"

	"github.com/inconshreveable/log15"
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

// speed-up-cpe-matching design D3: upstream's unexported db.match, pulled
// in by linkname as matchRow, decides one CPE row against the requested
// URI, version ranges included.
func TestMatchRowLinkname(t *testing.T) {
	kernel := models.CpeBase{URI: "cpe:/o:linux:linux_kernel", VersionEndExcluding: "6.2"}
	cases := []struct {
		uri  string
		row  models.CpeBase
		want bool
	}{
		{"cpe:/o:linux:linux_kernel:6.1", kernel, true},
		{"cpe:/o:linux:linux_kernel:6.3", kernel, false},
		{"cpe:/o:linux:other_kernel:6.1", kernel, false},
	}
	for _, c := range cases {
		exact, rough, vendorProduct, err := matchRow(c.uri, c.row)
		if err != nil {
			t.Fatalf("matchRow(%s): %v", c.uri, err)
		}
		if got := exact || rough || vendorProduct; got != c.want {
			t.Errorf("matchRow(%s, <%s before 6.2>) = %v, %v, %v; want a match: %v", c.uri, c.row.URI, exact, rough, vendorProduct, c.want)
		}
	}
}

// speed-up-cpe-matching design D3: upstream's unexported
// db.isSamePartVendorProduct, pulled in by linkname as samePVP, compares
// two URIs' part, vendor and product, escaping included.
func TestSamePVPLinkname(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"cpe:/o:paloaltonetworks:pan-os:10.2.0", "cpe:/o:paloaltonetworks:pan-os", true},
		{"cpe:/o:paloaltonetworks:pan-os", "cpe:/a:paloaltonetworks:pan-os", false},
		{"cpe:/o:paloaltonetworks:pan-os", "cpe:/o:fortinet:pan-os", false},
		{"cpe:/o:paloaltonetworks:pan-os", "cpe:/o:paloaltonetworks:globalprotect", false},
	}
	for _, c := range cases {
		got, err := samePVP(c.a, c.b)
		if err != nil {
			t.Fatalf("samePVP(%s, %s): %v", c.a, c.b, err)
		}
		if got != c.want {
			t.Errorf("samePVP(%s, %s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
	if _, err := samePVP("not-a-cpe", "cpe:/o:linux:linux_kernel"); err == nil {
		t.Error("samePVP(not-a-cpe, …) = nil error, want upstream's unbind error")
	}
}

// speed-up-cpe-matching design D1: the per-row cost of upstream's match on
// a representative NVD row (a version range), for the projection of a CPE
// list's first request. Upstream formats every debug line before log15
// filters it; serve's handler then drops it below info, so the benchmark
// discards them too.
func BenchmarkMatchRow(b *testing.B) {
	log15.Root().SetHandler(log15.DiscardHandler())
	row := models.CpeBase{URI: "cpe:/o:linux:linux_kernel", VersionStartIncluding: "5.15", VersionEndExcluding: "6.1.62"}
	for b.Loop() {
		if _, _, _, err := matchRow("cpe:/o:linux:linux_kernel:6.1.10", row); err != nil {
			b.Fatal(err)
		}
	}
}
