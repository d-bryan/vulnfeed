package cve

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// Spec cve-source, "Feed records stay separate": scenario "No cross-feed
// fields" (BR-001). NVD and VulnCheck give different CVSS v3 scores; each
// array keeps its own, and the detail has no field combining them.
func TestGoldenDetailBR001(t *testing.T) {
	got := mapDetail(models.CveDetail{
		CveID:      "CVE-2024-3400",
		Nvds:       []models.Nvd{fxNvd},
		Vulnchecks: []models.Vulncheck{fxVulncheck},
	})
	golden(t, "detail-br001", got)

	if a, b := got.Nvd[0].Cvss3[0].BaseScore, got.Vulncheck[0].Cvss3[0].BaseScore; a == b {
		t.Fatalf("fixture scores are equal (%v); the case needs them to differ", a)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range top {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"cisco", "cveId", "euvd", "fortinet", "jvn", "mitre", "nvd", "paloalto", "vulncheck"}
	if !slices.Equal(keys, want) {
		t.Errorf("CveDetail keys = %v, want exactly %v", keys, want)
	}
}

// Spec cve-source, "Get a CVE": every feed array is present, and a feed
// without records for the CVE is empty.
func TestMapDetailEveryFeed(t *testing.T) {
	got := mapDetail(models.CveDetail{
		CveID:      "CVE-2024-3400",
		Nvds:       []models.Nvd{fxNvd},
		Vulnchecks: []models.Vulncheck{fxVulncheck},
		Euvds:      []models.Euvd{fxEuvd},
		Ciscos:     []models.Cisco{fxCisco},
		Paloaltos:  []models.Paloalto{fxPaloalto},
		Mitres:     []models.Mitre{fxMitre},
		Fortinets:  []models.Fortinet{fxFortinet},
		Jvns:       []models.Jvn{fxJvn},
	})
	if got.CveID != "CVE-2024-3400" {
		t.Errorf("cveId = %q", got.CveID)
	}
	counts := []int{
		len(got.Nvd), len(got.Vulncheck), len(got.Euvd), len(got.Cisco),
		len(got.Paloalto), len(got.Mitre), len(got.Fortinet), len(got.Jvn),
	}
	for i, n := range counts {
		if n != 1 {
			t.Errorf("feed %d has %d records, want 1", i, n)
		}
	}
	empty := mapDetail(models.CveDetail{CveID: "CVE-2024-0001"})
	if empty.Nvd != nil || empty.Jvn != nil {
		t.Errorf("feeds without records = %+v, want nil arrays", empty)
	}
}

// Design D9: the coverage table registers every feed slice of CveDetail.
func TestCoverageRootsComplete(t *testing.T) {
	var want []string
	dt := reflect.TypeFor[models.CveDetail]()
	for i := range dt.NumField() {
		if dt.Field(i).Type.Kind() == reflect.Slice {
			want = append(want, dt.Field(i).Name)
		}
	}
	var got []string
	for _, r := range coverageRoots {
		got = append(got, r.slice)
		f, ok := dt.FieldByName(r.slice)
		if !ok || f.Type.Elem() != r.typ {
			t.Errorf("root %s does not match CveDetail.%s's element type", r.typ, r.slice)
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("coverage roots = %v, want every CveDetail feed slice %v", got, want)
	}
}
