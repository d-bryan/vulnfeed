//go:build integration

package cve

import (
	"context"
	"slices"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// cpeRowFixtures lists the CVEs loadCpeRowRecords adds, each with the D3
// rule it covers (speed-up-cpe-matching design D4). Every CPE row is for
// acme:gadget unless it says otherwise.
var cpeRowFixtures = []string{
	"CVE-2099-0201", // NVD alone, 1.0
	"CVE-2099-0202", // Fortinet alone, 1.0
	"CVE-2099-0203", // Palo Alto alone, 1.0
	"CVE-2099-0204", // Cisco alone, 1.0
	"CVE-2099-0205", // VulnCheck alone, 1.0
	"CVE-2099-0206", // VulnCheck 1.0 with an NVD row 1.0
	"CVE-2099-0207", // JVN alone, no version
	"CVE-2099-0208", // JVN with a Cisco row 3.0
	"CVE-2099-0209", // NVD 3.0 next to VulnCheck 1.0: VulnCheck ignored while NVD is on
	"CVE-2099-0210", // VulnCheck 1.0 with an NVD row for acme:other only
	"CVE-2099-0211", // NVD, no version, before 2.0 (a range)
	"CVE-2099-0212", // NVD for acme:other only: never listed
	"CVE-2099-0213", // NVD for acme:multi-tool 1.0 (an escaped product)
}

// loadCpeRowRecords adds, on top of loadEveryFeed, the CVEs of
// cpeRowFixtures with their CPE rows, stored as upstream stores them: the
// URI as given and the WFN strings, escaped, in part, vendor, product and
// version.
func loadCpeRowRecords(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg := loadEveryFeed(t)
	superExec(t, pg,
		`INSERT INTO cve.nvds (id, cve_id) VALUES
			(9301, 'CVE-2099-0201'), (9306, 'CVE-2099-0206'), (9309, 'CVE-2099-0209'),
			(9310, 'CVE-2099-0210'), (9311, 'CVE-2099-0211'), (9312, 'CVE-2099-0212'), (9313, 'CVE-2099-0213')`,
		`INSERT INTO cve.nvd_cpes (nvd_id, uri, part, vendor, product, version, version_end_excluding) VALUES
			(9301, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0', ''),
			(9306, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0', ''),
			(9309, 'cpe:/a:acme:gadget:3.0', 'a', 'acme', 'gadget', '3\.0', ''),
			(9310, 'cpe:/a:acme:other:1.0', 'a', 'acme', 'other', '1\.0', ''),
			(9311, 'cpe:/a:acme:gadget', 'a', 'acme', 'gadget', 'ANY', '2.0'),
			(9312, 'cpe:/a:acme:other:1.0', 'a', 'acme', 'other', '1\.0', ''),
			(9313, 'cpe:/a:acme:multi-tool:1.0', 'a', 'acme', 'multi\-tool', '1\.0', '')`,
		`INSERT INTO cve.fortinets (id, cve_id) VALUES (9302, 'CVE-2099-0202')`,
		`INSERT INTO cve.fortinet_cpes (fortinet_id, uri, part, vendor, product, version) VALUES
			(9302, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0')`,
		`INSERT INTO cve.paloaltos (id, cve_id, advisory_id) VALUES (9303, 'CVE-2099-0203', 'PAN-SA-2099-0203')`,
		`INSERT INTO cve.paloalto_products (paloalto_id, uri, part, vendor, product, version) VALUES
			(9303, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0')`,
		`INSERT INTO cve.ciscos (id, cve_id, advisory_id) VALUES (9304, 'CVE-2099-0204', 'cisco-sa-0204'), (9308, 'CVE-2099-0208', 'cisco-sa-0208')`,
		`INSERT INTO cve.cisco_products (cisco_id, uri, part, vendor, product, version) VALUES
			(9304, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0'),
			(9308, 'cpe:/a:acme:gadget:3.0', 'a', 'acme', 'gadget', '3\.0')`,
		`INSERT INTO cve.vulnchecks (id, cve_id) VALUES
			(9305, 'CVE-2099-0205'), (9306, 'CVE-2099-0206'), (9309, 'CVE-2099-0209'), (9310, 'CVE-2099-0210')`,
		`INSERT INTO cve.vulncheck_cpes (vulncheck_id, uri, part, vendor, product, version) VALUES
			(9305, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0'),
			(9306, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0'),
			(9309, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0'),
			(9310, 'cpe:/a:acme:gadget:1.0', 'a', 'acme', 'gadget', '1\.0')`,
		`INSERT INTO cve.jvns (id, cve_id) VALUES (9307, 'CVE-2099-0207'), (9308, 'CVE-2099-0208')`,
		`INSERT INTO cve.jvn_cpes (jvn_id, uri, part, vendor, product, version) VALUES
			(9307, 'cpe:/a:acme:gadget', 'a', 'acme', 'gadget', 'ANY'),
			(9308, 'cpe:/a:acme:gadget', 'a', 'acme', 'gadget', 'ANY')`,
	)
	return pg
}

// perCVEPath is the reference: upstream's Get, the mask and upstream's
// filter for every fixture CVE, kept when a CPE-bearing feed has a record
// left, in numeric order (speed-up-cpe-matching design D4).
func perCVEPath(t *testing.T, s *Store, cpe string) []string {
	t.Helper()
	drv, err := s.driver()
	if err != nil {
		t.Fatal(err)
	}
	ids := slices.Clone(cpeRowFixtures)
	keep := make([]bool, len(ids))
	if err := s.eachMatch(context.Background(), drv, cpe, ids, func(i int, _ *models.CveDetail) { keep[i] = true }); err != nil {
		t.Fatal(err)
	}
	var out []string
	for i, id := range ids {
		if keep[i] {
			out = append(out, id)
		}
	}
	sortCveIDs(out)
	return out
}

// speed-up-cpe-matching design D4: the row-based CPE list equals the
// per-CVE path on fixtures covering every rule of D3, for each feed
// configuration and request; known answers keep the reference honest.
func TestCpeRowsMatchPerCVEPath(t *testing.T) {
	pg := loadCpeRowRecords(t)
	ctx := context.Background()

	withJVN := defaultCVE
	withJVN.JVN = true
	noNVD := withJVN
	noNVD.NVD = false
	noCisco := withJVN
	noCisco.Cisco = false
	configs := []struct {
		name string
		s    *Store
	}{
		{"default", serveStoreWith(t, pg, defaultCVE)},
		{"jvn on", serveStoreWith(t, pg, withJVN)},
		{"jvn on, nvd off", serveStoreWith(t, pg, noNVD)},
		{"jvn on, cisco off", serveStoreWith(t, pg, noCisco)},
	}
	requests := []string{
		"cpe:/a:acme:gadget",
		"cpe:/a:acme:gadget:1.0",
		"cpe:/a:acme:gadget:3.0",
		"cpe:/a:acme:gadget:2.5",
		"cpe:/a:acme:multi-tool:1.0",
	}
	got := map[string][]string{}
	for _, c := range configs {
		for _, cpe := range requests {
			rows, err := c.s.cpeRowIDs(ctx, cpe)
			if err != nil {
				t.Fatalf("%s: cpeRowIDs(%s): %v", c.name, cpe, err)
			}
			want := perCVEPath(t, c.s, cpe)
			if !slices.Equal(rows, want) {
				t.Errorf("%s, %s: rows give %v, the per-CVE path %v", c.name, cpe, rows, want)
			}
			got[c.name+" "+cpe] = rows
		}
	}

	known := []struct {
		key  string
		id   string
		want bool
	}{
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0201", true},
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0202", true},
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0203", true},
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0204", true},
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0205", true},
		{"default cpe:/a:acme:gadget:1.0", "CVE-2099-0207", false},
		{"jvn on cpe:/a:acme:gadget:1.0", "CVE-2099-0207", true},
		{"jvn on cpe:/a:acme:gadget:1.0", "CVE-2099-0208", false},
		{"jvn on, cisco off cpe:/a:acme:gadget:1.0", "CVE-2099-0208", true},
		{"jvn on cpe:/a:acme:gadget:1.0", "CVE-2099-0209", false},
		{"jvn on, nvd off cpe:/a:acme:gadget:1.0", "CVE-2099-0209", true},
		{"jvn on cpe:/a:acme:gadget:1.0", "CVE-2099-0210", true},
		{"jvn on cpe:/a:acme:gadget:1.0", "CVE-2099-0211", true},
		{"jvn on cpe:/a:acme:gadget:2.5", "CVE-2099-0211", false},
		{"jvn on cpe:/a:acme:gadget", "CVE-2099-0212", false},
		{"jvn on cpe:/a:acme:multi-tool:1.0", "CVE-2099-0213", true},
	}
	for _, k := range known {
		if slices.Contains(got[k.key], k.id) != k.want {
			t.Errorf("%s: %s listed = %v, want %v (got %v)", k.key, k.id, !k.want, k.want, got[k.key])
		}
	}
}
