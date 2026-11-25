package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxCisco sets every Cisco field the mapper reads.
var fxCisco = models.Cisco{
	AdvisoryID:     "cisco-sa-asaftd-websrvs-dos-X8gNucD2",
	Title:          "Cisco ASA and FTD Web Services Denial of Service",
	Summary:        "A vulnerability in the web services interface.",
	SIR:            "High",
	CveID:          "CVE-2024-20353",
	BugIDs:         []models.CiscoBugID{{BugID: "CSCwj10955"}},
	CweIDs:         []models.CiscoCweID{{CweID: "CWE-835"}},
	Affected:       []models.CiscoProduct{{CpeBase: fxCpe}},
	References:     []models.CiscoReference{{Reference: fxReference}},
	FirstPublished: fxPublished,
	LastUpdated:    fxModified,
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Ciscos",
		typ:   reflect.TypeFor[models.Cisco](),
		mapped: concat(
			[]string{
				"AdvisoryID", "Title", "Summary", "SIR", "CveID", "BugIDs.BugID", "CweIDs.CweID",
				"FirstPublished", "LastUpdated",
			},
			under("Affected.CpeBase", cpeBasePaths),
			under("References.Reference", referencePaths),
		),
		fixtures: []any{fxCisco},
	})
}

// TEST-008: the Cisco mapping as golden JSON.
func TestGoldenCisco(t *testing.T) {
	golden(t, "cisco", mapCisco(fxCisco))
}
