package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxVulncheck sets every VulnCheck field the mapper reads. Its CVSS v3 base
// score differs from fxNvd's, for the BR-001 case in task 7.10.
var fxVulncheck = models.Vulncheck{
	CveID:        "CVE-2024-3400",
	Descriptions: []models.VulncheckDescription{{Lang: "en", Value: "GlobalProtect command injection (VulnCheck NVD++)."}},
	Cvss2: []models.VulncheckCvss2Extra{{
		Source: "nvd@nist.gov", Type: "Primary", Cvss2: fxCvss2,
		ExploitabilityScore: 10, ImpactScore: 10, ObtainAllPrivilege: true, ObtainUserPrivilege: true,
		ObtainOtherPrivilege: true, UserInteractionRequired: true,
	}},
	Cvss3: []models.VulncheckCvss3{{Source: "vulncheck", Type: "Secondary", Cvss3: func() models.Cvss3 {
		c := fxCvss3
		c.BaseScore, c.BaseSeverity = 9.8, "CRITICAL"
		return c
	}()}},
	Cvss40:     []models.VulncheckCvss40{{Source: "vulncheck", Type: "Secondary", Cvss40: fxCvss40}},
	Cwes:       []models.VulncheckCwe{{Source: "vulncheck", Type: "Secondary", CweID: "CWE-78"}},
	Cpes:       []models.VulncheckCpe{{CpeBase: fxCpe}},
	References: []models.VulncheckReference{{Reference: fxReference}},
	Certs:      []models.VulncheckCert{{Cert: fxCert}},

	PublishedDate:    fxPublished,
	LastModifiedDate: fxModified,
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Vulnchecks",
		typ:   reflect.TypeFor[models.Vulncheck](),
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
			under("Cpes.CpeBase", cpeBasePaths),
			under("References.Reference", referencePaths),
			under("Certs.Cert", certPaths),
		),
		fixtures: []any{fxVulncheck},
	})
}

// TEST-008: the VulnCheck mapping as golden JSON.
func TestGoldenVulncheck(t *testing.T) {
	golden(t, "vulncheck", mapVulncheck(fxVulncheck))
}
