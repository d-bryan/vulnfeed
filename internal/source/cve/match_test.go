package cve

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cve-dictionary/models"
)

// matchGolden holds go-cve v0.16.2's answers over matchGrid, recorded from
// the linknamed match and isSamePartVendorProduct while they existed.
var matchGolden = filepath.Join("testdata", "match.golden")

// matchCase is one cpeMatch call of the grid.
type matchCase struct {
	uri string
	row models.CpeBase
}

// matchExtraVersions are request versions no fixture gives: rpm-style, and
// two semver cannot parse.
var matchExtraVersions = []string{"1.2-3.el9", "1..2", "v1"}

// matchWrongPart swaps a part for another, for the wrong-part requests.
var matchWrongPart = map[string]string{"a": "o", "o": "a", "h": "a"}

// matchGrid returns the grid TestMatchGrid holds the port to, built only
// from the fixtures. Per part, vendor and product of the fixtures' CPE
// rows, it crosses
//
//   - requests: every fixture CPE URI of the product (parityCpeURIs), the
//     versioned ones also with an update, each also with a wrong part,
//     vendor and product; the product with version NA; the product at each
//     of matchExtraVersions; and the product as a 2.3 formatted string,
//     which UnbindURI rejects;
//   - rows: every fixture row of the product, and the product with version
//     ANY and NA, with each single version bound, two pairs of bounds, an
//     unparseable bound, an rpm-style range, and as a 2.3 formatted string.
//
// A request crosses only the rows of the product it was built from: rows
// of another product differ by part, vendor or product, which the wrong
// requests already cross. The Palo Alto pan-os rows meet requests of
// pan-os with and without an update, under part o and, as the wrong part,
// a. pairs crosses the same requests with each distinct row URI.
func matchGrid(t *testing.T) (cases []matchCase, pairs [][2]string) {
	t.Helper()
	type product struct {
		wfn  common.WellFormedName
		uris map[string]bool
		rows map[string]models.CpeBase
	}
	products := map[string]*product{}
	productOf := func(uri string) (string, *product) {
		wfn, err := naming.UnbindURI(uri)
		if err != nil {
			t.Fatalf("fixture CPE %s: %v", uri, err)
		}
		p := matchWith(t, common.NewWellFormedName(), map[string]any{
			common.AttributePart:    wfn.Get(common.AttributePart),
			common.AttributeVendor:  wfn.Get(common.AttributeVendor),
			common.AttributeProduct: wfn.Get(common.AttributeProduct),
		})
		key := naming.BindToURI(p)
		if products[key] == nil {
			products[key] = &product{wfn: p, uris: map[string]bool{}, rows: map[string]models.CpeBase{}}
		}
		return key, products[key]
	}
	addRow := func(p *product, row models.CpeBase) {
		p.rows[row.URI+"\t"+matchBounds(row)] = row
	}

	for _, row := range parityCpeRows(t) {
		_, p := productOf(row.URI)
		addRow(p, row)
	}
	for _, uri := range parityCpeURIs(t) {
		_, p := productOf(uri)
		wfn, err := naming.UnbindURI(uri)
		if err != nil {
			t.Fatal(err)
		}
		forms := []common.WellFormedName{wfn}
		if _, ok := wfn.Get(common.AttributeVersion).(string); ok {
			forms = append(forms, matchWith(t, wfn, map[string]any{common.AttributeUpdate: "h3"}))
		}
		for _, f := range forms {
			p.uris[naming.BindToURI(f)] = true
			part, _ := f.Get(common.AttributePart).(string)
			vendor, _ := f.Get(common.AttributeVendor).(string)
			prod, _ := f.Get(common.AttributeProduct).(string)
			for _, wrong := range []map[string]any{
				{common.AttributePart: matchWrongPart[part]},
				{common.AttributeVendor: vendor + "x"},
				{common.AttributeProduct: prod + "x"},
			} {
				p.uris[naming.BindToURI(matchWith(t, f, wrong))] = true
			}
		}
	}

	na, err := common.NewLogicalValue("NA")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range products {
		p.uris[naming.BindToURI(matchWith(t, p.wfn, map[string]any{common.AttributeVersion: na}))] = true
		for _, v := range matchExtraVersions {
			p.uris[naming.BindToURI(matchWith(t, p.wfn, map[string]any{common.AttributeVersion: parityWFNEscape(v)}))] = true
		}
		p.uris[naming.BindToFS(p.wfn)] = true

		anyURI := naming.BindToURI(p.wfn)
		naURI := naming.BindToURI(matchWith(t, p.wfn, map[string]any{common.AttributeVersion: na}))
		for _, row := range []models.CpeBase{
			{URI: anyURI},
			{URI: naURI},
			{URI: anyURI, VersionStartIncluding: "1.0"},
			{URI: anyURI, VersionStartExcluding: "1.0"},
			{URI: anyURI, VersionEndIncluding: "2.0"},
			{URI: anyURI, VersionEndExcluding: "2.0"},
			{URI: anyURI, VersionStartIncluding: "1.0", VersionEndExcluding: "2.0"},
			{URI: anyURI, VersionStartExcluding: "1.0", VersionEndIncluding: "2.0"},
			{URI: anyURI, VersionStartIncluding: "1..2"},
			{URI: anyURI, VersionStartIncluding: "1.2-1.el9_1", VersionEndExcluding: "1.2-5.el9_1"},
			{URI: naming.BindToFS(p.wfn)},
		} {
			addRow(p, row)
		}
	}

	for _, key := range slices.Sorted(maps.Keys(products)) {
		p := products[key]
		rowKeys := slices.Sorted(maps.Keys(p.rows))
		rowURIs := map[string]bool{}
		for _, k := range rowKeys {
			rowURIs[p.rows[k].URI] = true
		}
		for _, uri := range slices.Sorted(maps.Keys(p.uris)) {
			for _, k := range rowKeys {
				cases = append(cases, matchCase{uri: uri, row: p.rows[k]})
			}
			for _, b := range slices.Sorted(maps.Keys(rowURIs)) {
				pairs = append(pairs, [2]string{uri, b})
			}
		}
	}
	return cases, pairs
}

// matchWith returns a copy of wfn with the attributes set.
func matchWith(t *testing.T, wfn common.WellFormedName, set map[string]any) common.WellFormedName {
	t.Helper()
	out := common.NewWellFormedName()
	maps.Copy(out, wfn)
	for _, a := range slices.Sorted(maps.Keys(set)) {
		if err := out.Set(a, set[a]); err != nil {
			t.Fatalf("set %s to %v: %v", a, set[a], err)
		}
	}
	return out
}

// matchBounds writes a row's version bounds, "-" for none.
func matchBounds(row models.CpeBase) string {
	var b []string
	for _, c := range []struct{ op, v string }{
		{">=", row.VersionStartIncluding},
		{">", row.VersionStartExcluding},
		{"<=", row.VersionEndIncluding},
		{"<", row.VersionEndExcluding},
	} {
		if c.v != "" {
			b = append(b, c.op+c.v)
		}
	}
	if len(b) == 0 {
		return "-"
	}
	return strings.Join(b, " ")
}

// matchLines answers the grid with match and same, one golden line per call:
// "<uri>\t<row uri>\t<bounds>\t<exact> <rough> <vp> <err != nil>" for
// match, then "<a>\t<b>\t<same> <err != nil>" for same.
func matchLines(t *testing.T,
	match func(string, models.CpeBase) (bool, bool, bool, error),
	same func(string, string) (bool, error),
) []string {
	t.Helper()
	cases, pairs := matchGrid(t)
	out := make([]string, 0, len(cases)+len(pairs))
	for _, c := range cases {
		exact, rough, vp, err := match(c.uri, c.row)
		out = append(out, fmt.Sprintf("%s\t%s\t%s\t%t %t %t %t", c.uri, c.row.URI, matchBounds(c.row), exact, rough, vp, err != nil))
	}
	for _, p := range pairs {
		ok, err := same(p[0], p[1])
		out = append(out, fmt.Sprintf("%s\t%s\t%t %t", p[0], p[1], ok, err != nil))
	}
	return out
}

func readMatchGolden(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(matchGolden) //nolint:gosec // G304: this package's own testdata file
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// diffLines fails on the first lines where got and want differ.
func diffLines(t *testing.T, got, want []string, what string) {
	t.Helper()
	bad := 0
	for i := range max(len(got), len(want)) {
		var g, w string
		if i < len(got) {
			g = got[i]
		}
		if i < len(want) {
			w = want[i]
		}
		if g != w {
			t.Errorf("%s line %d:\n got  %q\n want %q", what, i+1, g, w)
			if bad++; bad == 10 {
				t.Fatalf("%s: stopping after 10 differences (%d lines, want %d)", what, len(got), len(want))
			}
		}
	}
}

// The port answers go-cve's recorded answers over the grid, line by line,
// and the grid reaches every outcome.
func TestMatchGrid(t *testing.T) {
	got := matchLines(t, cpeMatch, samePartVendorProduct)
	diffLines(t, got, readMatchGolden(t), "match.golden")

	outcomes := map[string]int{}
	for _, l := range got {
		f := strings.Split(l, "\t")
		r := strings.Fields(f[len(f)-1])
		if len(f) == 4 {
			for i, name := range []string{"exact", "rough", "vendorProduct", "matchErr"} {
				if r[i] == "true" {
					outcomes[name]++
				}
			}
			if !slices.Contains(r, "true") {
				outcomes["noMatch"]++
			}
			continue
		}
		switch {
		case r[1] == "true":
			outcomes["sameErr"]++
		case r[0] == "true":
			outcomes["same"]++
		default:
			outcomes["notSame"]++
		}
	}
	for _, name := range []string{"exact", "rough", "vendorProduct", "matchErr", "noMatch", "same", "notSame", "sameErr"} {
		if outcomes[name] == 0 {
			t.Errorf("the grid reaches no %s outcome; widen matchGrid", name)
		}
	}
}

// The golden is what the linknamed upstream functions answer over the grid.
// With VULNFEED_RECORD_MATCH=1 it rewrites the golden from them. Deleted in
// Task 6 with the linknames; the golden keeps their answers.
func TestMatchGridMatchesLinkname(t *testing.T) {
	got := matchLines(t, matchRow, samePVP)
	if os.Getenv("VULNFEED_RECORD_MATCH") == "1" {
		if err := os.WriteFile(matchGolden, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("recorded %d lines to %s", len(got), matchGolden)
		return
	}
	diffLines(t, got, readMatchGolden(t), "match.golden")
}

// matchDetails returns the fixtures as upstream CveDetails, one per CVE ID,
// sorted by it: every feed's records under the CVE ID they carry.
func matchDetails(t *testing.T) []models.CveDetail {
	t.Helper()
	details := map[string]*models.CveDetail{}
	get := func(id string) *models.CveDetail {
		if details[id] == nil {
			details[id] = &models.CveDetail{CveID: id}
		}
		return details[id]
	}
	for _, n := range parityNvd(t) {
		d := get(n.CveID)
		d.Nvds = append(d.Nvds, n)
	}
	for _, m := range parityMitre(t) {
		d := get(m.CVEMetadata.CVEID)
		d.Mitres = append(d.Mitres, m)
	}
	for _, feed := range parityFeedOrder {
		for _, r := range parityRecords(feed) {
			switch r := r.(type) {
			case models.Vulncheck:
				d := get(r.CveID)
				d.Vulnchecks = append(d.Vulnchecks, r)
			case models.Euvd:
				for _, a := range r.Aliases {
					d := get(a.Alias)
					d.Euvds = append(d.Euvds, r)
				}
			case models.Cisco:
				d := get(r.CveID)
				d.Ciscos = append(d.Ciscos, r)
			case models.Paloalto:
				d := get(r.CveID)
				d.Paloaltos = append(d.Paloaltos, r)
			case models.Fortinet:
				d := get(r.CveID)
				d.Fortinets = append(d.Fortinets, r)
			case models.Jvn:
				d := get(r.CveID)
				d.Jvns = append(d.Jvns, r)
			}
		}
	}
	out := make([]models.CveDetail, 0, len(details))
	for _, id := range slices.Sorted(maps.Keys(details)) {
		out = append(out, *details[id])
	}
	return out
}

// For every fixture detail and every request of the grid, the port's filter
// leaves the detail the linknamed upstream filter leaves. Deleted in Task 6
// with the linknames.
func TestFilterMatchesLinkname(t *testing.T) {
	cases, _ := matchGrid(t)
	var uris []string
	for _, c := range cases {
		uris = append(uris, c.uri)
	}
	slices.Sort(uris)
	uris = slices.Compact(uris)

	kept, emptied := 0, 0
	for _, d := range matchDetails(t) {
		for _, uri := range uris {
			got, want := parityCopy(d), parityCopy(d)
			if err := filterByCpeURI(uri, &got); err != nil {
				t.Fatalf("filterByCpeURI(%s, %s): %v", uri, d.CveID, err)
			}
			if err := filterByCpe(uri, &want); err != nil {
				t.Fatalf("filterByCpe(%s, %s): %v", uri, d.CveID, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s filtered by %s:\n got  %+v\n want %+v", d.CveID, uri, got, want)
			}
			if len(want.Nvds)+len(want.Vulnchecks)+len(want.Fortinets)+len(want.Paloaltos)+len(want.Ciscos)+len(want.Jvns) > 0 {
				kept++
			} else {
				emptied++
			}
		}
	}
	if kept == 0 || emptied == 0 {
		t.Errorf("the filter kept records %d times and emptied a detail %d times; want some of each", kept, emptied)
	}

	// The fixtures do not reach every feed's every detection method, so
	// each grid case also runs as a detail of one feed holding only its row.
	methods := map[string]bool{}
	for _, c := range cases {
		for _, d := range matchRowDetails(c.row) {
			got, want := parityCopy(d), parityCopy(d)
			_ = filterByCpeURI(c.uri, &got)
			_ = filterByCpe(c.uri, &want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("row %s %s filtered by %s:\n got  %+v\n want %+v", c.row.URI, matchBounds(c.row), c.uri, got, want)
			}
			for _, m := range matchDetectionMethods(want) {
				methods[m] = true
			}
		}
	}
	if len(methods) != 16 {
		t.Errorf("the grid reaches detection methods %v, want all 16", slices.Sorted(maps.Keys(methods)))
	}
	if err := filterByCpeURI("cpe:/a:acme:gadget", nil); err != nil {
		t.Errorf("filterByCpeURI on nil = %v, want nil", err)
	}
}

// matchRowDetails returns one detail per CPE-bearing feed, each holding a
// single record whose only CPE is row.
func matchRowDetails(row models.CpeBase) []models.CveDetail {
	const id = "CVE-2025-99999"
	return []models.CveDetail{
		{CveID: id, Nvds: []models.Nvd{{CveID: id, Cpes: []models.NvdCpe{{CpeBase: row}}}}},
		{CveID: id, Vulnchecks: []models.Vulncheck{{CveID: id, Cpes: []models.VulncheckCpe{{CpeBase: row}}}}},
		{CveID: id, Fortinets: []models.Fortinet{{CveID: id, Cpes: []models.FortinetCpe{{CpeBase: row}}}}},
		{CveID: id, Paloaltos: []models.Paloalto{{CveID: id, Affected: []models.PaloaltoProduct{{CpeBase: row}}}}},
		{CveID: id, Ciscos: []models.Cisco{{CveID: id, Affected: []models.CiscoProduct{{CpeBase: row}}}}},
		{CveID: id, Jvns: []models.Jvn{{CveID: id, Cpes: []models.JvnCpe{{CpeBase: row}}}}},
	}
}

// matchDetectionMethods lists the detection methods a filtered detail's
// records carry.
func matchDetectionMethods(d models.CveDetail) []string {
	var out []string
	for _, r := range d.Nvds {
		out = append(out, r.DetectionMethod)
	}
	for _, r := range d.Vulnchecks {
		out = append(out, r.DetectionMethod)
	}
	for _, r := range d.Fortinets {
		out = append(out, r.DetectionMethod)
	}
	for _, r := range d.Paloaltos {
		out = append(out, r.DetectionMethod)
	}
	for _, r := range d.Ciscos {
		out = append(out, r.DetectionMethod)
	}
	for _, r := range d.Jvns {
		out = append(out, r.DetectionMethod)
	}
	return out
}
