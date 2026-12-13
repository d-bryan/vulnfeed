package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxFortinet sets every Fortinet field the mapper reads.
var fxFortinet = models.Fortinet{
	AdvisoryID:       "FG-IR-24-015",
	CveID:            "CVE-2024-21762",
	Title:            "Out-of-bound Write in sslvpnd",
	Summary:          "An out-of-bounds write vulnerability in FortiOS.",
	Descriptions:     "A remote unauthenticated attacker may execute arbitrary code.",
	Cvss3:            models.FortinetCvss3{Cvss3: fxCvss3},
	Cwes:             []models.FortinetCwe{{CweID: "CWE-787"}},
	Cpes:             []models.FortinetCpe{{CpeBase: fxCpe}},
	References:       []models.FortinetReference{{Reference: fxReference}},
	PublishedDate:    fxPublished,
	LastModifiedDate: fxModified,
	AdvisoryURL:      "https://fortiguard.fortinet.com/psirt/FG-IR-24-015",
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Fortinets",
		typ:   reflect.TypeFor[models.Fortinet](),
		mapped: concat(
			[]string{
				"AdvisoryID", "CveID", "Title", "Summary", "Descriptions", "Cwes.CweID",
				"PublishedDate", "LastModifiedDate", "AdvisoryURL",
			},
			under("Cvss3.Cvss3", cvss3Paths),
			under("Cpes.CpeBase", cpeBasePaths),
			under("References.Reference", referencePaths),
		),
		fixtures: []any{fxFortinet},
	})
}

// TEST-008: the Fortinet mapping as golden JSON.
func TestGoldenFortinet(t *testing.T) {
	golden(t, "fortinet", mapFortinet(fxFortinet))
}

// A Fortinet advisory without a CVSS v3 assessment omits cvss3.
func TestMapFortinetNoCvss3(t *testing.T) {
	if got := mapFortinet(models.Fortinet{AdvisoryID: "FG-IR-24-016"}); got.Cvss3 != nil {
		t.Errorf("cvss3 = %+v, want nil", got.Cvss3)
	}
}
