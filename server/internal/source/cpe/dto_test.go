package cpe

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// Spec cpe-source, "CPE responses use the service's own types": scenario
// "Golden mapping" (TEST-008). Fixed rows map to a page of pairs, a page of
// entries and a search result.
func TestGoldenVendorProducts(t *testing.T) {
	rows := []pairRow{{"golang", "go"}, {"linux", "linux_kernel"}, {"acme", `multi\-tool`}}
	page := api.Page[CpeVendorProduct]{NextCursor: "bGludXgAbGludXhfa2VybmVs"}
	for _, r := range rows {
		page.Items = append(page.Items, mapPair(r))
	}
	golden(t, "vendor-products", page)
}

func TestGoldenEntries(t *testing.T) {
	rows := []cpeRow{
		{uri: "cpe:/a:golang:go:1.3:rc1:~~~~amd64~", fs: "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"},
		{uri: "cpe:/a:golang:go:1.4", fs: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
		{uri: "cpe:/a:golang:go:1.4", fs: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*", deprecated: true},
	}
	page := api.Page[CpeEntry]{}
	for _, r := range rows {
		page.Items = append(page.Items, mapEntry(r))
	}
	golden(t, "entries", page)
}

func TestGoldenSearch(t *testing.T) {
	res := CpeSearchResult{Matches: []CpeMatch{
		mapMatch(titleCpe{title: "Go Programming Language amd64 go1.3rc1", cpeRow: cpeRow{
			uri: "cpe:/a:golang:go:1.3:rc1:~~~~amd64~", fs: "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*",
		}}, 1),
		mapMatch(titleCpe{title: "Go 1.4", cpeRow: cpeRow{
			uri: "cpe:/a:golang:go:1.4", fs: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*", deprecated: true,
		}}, 0.5),
	}}
	golden(t, "search", res)
}

// The fields of upstream's CategorizedCpe (models/models.go at v0.10.0),
// each mapped to a DTO, used but not exposed, or omitted with a reason
// (design D10).
var (
	coverageMapped = []string{"CpeURI", "CpeFS", "Deprecated", "Title", "Vendor", "Product"}
	coverageUsed   = map[string]string{
		"FetchType": "picks how the load unbinds a CPE string; not stored, since each feed has its own file and serve opens only the enabled feeds' (BR-002); which feed listed a CPE is not exposed (FR-006)",
	}
	coverageOmitted = map[string]string{
		"ID":              "GORM primary key",
		"Part":            "a WFN attribute, carried by uri and formattedString",
		"Version":         "a WFN attribute, carried by uri and formattedString",
		"Update":          "a WFN attribute, carried by uri and formattedString",
		"Edition":         "a WFN attribute, carried by uri and formattedString",
		"Language":        "a WFN attribute, carried by uri and formattedString",
		"SoftwareEdition": "a WFN attribute, carried by uri and formattedString",
		"TargetSoftware":  "a WFN attribute, carried by uri and formattedString",
		"TargetHardware":  "a WFN attribute, carried by uri and formattedString",
		"Other":           "a WFN attribute, carried by uri and formattedString",
	}
)

// Spec cpe-source, "CPE responses use the service's own types": scenario
// "Upstream field change". Every field of CategorizedCpe is classified
// once, and every classified field exists.
func TestFieldCoverage(t *testing.T) {
	typ := reflect.TypeFor[models.CategorizedCpe]()
	var fields []string
	for i := range typ.NumField() {
		fields = append(fields, typ.Field(i).Name)
	}

	seen := map[string]int{}
	for _, f := range coverageMapped {
		seen[f]++
	}
	for f := range coverageUsed {
		seen[f]++
	}
	for f, why := range coverageOmitted {
		seen[f]++
		if why == "" {
			t.Errorf("omitted field %s has no reason", f)
		}
	}
	for _, f := range fields {
		switch seen[f] {
		case 0:
			t.Errorf("CategorizedCpe.%s is new upstream: map it, or list it as used or omitted with a reason", f)
		case 1:
		default:
			t.Errorf("CategorizedCpe.%s is classified %d times", f, seen[f])
		}
	}
	for f := range seen {
		if !slices.Contains(fields, f) {
			t.Errorf("CategorizedCpe.%s is classified but no longer exists upstream", f)
		}
	}
}
