package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxNvd sets every NVD field the mapper reads.
var fxNvd = models.Nvd{
	CveID:        "CVE-2024-3400",
	Descriptions: []models.NvdDescription{{Lang: "en", Value: "A command injection in GlobalProtect."}},
	Cvss2: []models.NvdCvss2Extra{{
		Source: "nvd@nist.gov", Type: "Primary", Cvss2: fxCvss2,
		ExploitabilityScore: 10, ImpactScore: 10, ObtainAllPrivilege: true, ObtainUserPrivilege: true,
		ObtainOtherPrivilege: true, UserInteractionRequired: true,
	}},
	Cvss3:  []models.NvdCvss3{{Source: "nvd@nist.gov", Type: "Primary", Cvss3: fxCvss3}},
	Cvss40: []models.NvdCvss40{{Source: "psirt@paloaltonetworks.com", Type: "Secondary", Cvss40: fxCvss40}},
	Cwes:   []models.NvdCwe{{Source: "nvd@nist.gov", Type: "Primary", CweID: "CWE-77"}},
	Cpes: []models.NvdCpe{{CpeBase: fxCpe, EnvCpes: []models.NvdEnvCpe{
		{CpeBase: fxEnvCpe},
		{CpeBase: fxCpe}, // every CPE field set, for coverage
	}}},
	References: []models.NvdReference{{Reference: fxReference}},
	Certs:      []models.NvdCert{{Cert: fxCert}},

	PublishedDate:    fxPublished,
	LastModifiedDate: fxModified,
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Nvds",
		typ:   reflect.TypeFor[models.Nvd](),
		mapped: concat(
			[]string{"CveID", "Descriptions.Lang", "Descriptions.Value", "PublishedDate", "LastModifiedDate"},
			[]string{
				"Cvss2.Source", "Cvss2.Type", "Cvss2.ExploitabilityScore", "Cvss2.ImpactScore",
				"Cvss2.ObtainAllPrivilege", "Cvss2.ObtainUserPrivilege", "Cvss2.ObtainOtherPrivilege",
				"Cvss2.UserInteractionRequired",
			},
			under("Cvss2.Cvss2", cvss2Paths),
			[]string{"Cvss3.Source", "Cvss3.Type"}, under("Cvss3.Cvss3", cvss3Paths),
			[]string{"Cvss40.Source", "Cvss40.Type"}, under("Cvss40.Cvss40", cvss40Paths),
			[]string{"Cwes.Source", "Cwes.Type", "Cwes.CweID"},
			under("Cpes.CpeBase", cpeBasePaths), under("Cpes.EnvCpes.CpeBase", cpeBasePaths),
			under("References.Reference", referencePaths),
			under("Certs.Cert", certPaths),
		),
		fixtures: []any{fxNvd},
	})
}

// TEST-008: the NVD mapping, field by field, as golden JSON.
func TestGoldenNvd(t *testing.T) {
	golden(t, "nvd", mapNvd(fxNvd))
}

// An empty record maps to null arrays and omitted dates (spike S2 D2).
func TestMapNvdEmpty(t *testing.T) {
	got := mapNvd(models.Nvd{CveID: "CVE-2024-0001"})
	if got.Descriptions != nil || got.Cpes != nil || got.PublishedDate != nil {
		t.Errorf("empty NVD record mapped to %+v, want nil slices and dates", got)
	}
}
