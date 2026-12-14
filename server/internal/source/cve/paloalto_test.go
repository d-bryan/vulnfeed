package cve

import (
	"reflect"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxPaloalto sets every Palo Alto field the mapper reads.
var fxPaloalto = models.Paloalto{
	AdvisoryID:     "PAN-SA-2024-0001",
	CveID:          "CVE-2024-3400",
	Title:          "PAN-OS: Arbitrary File Creation Leads to OS Command Injection in GlobalProtect",
	Descriptions:   []models.PaloaltoDescription{{Description: "A command injection vulnerability."}},
	Affected:       []models.PaloaltoProduct{{CpeBase: fxCpe}},
	ProblemTypes:   []models.PaloaltoProblemType{{CweID: "CWE-77"}},
	Impacts:        []models.PaloaltoImpact{{CapecID: "CAPEC-88"}},
	CVSSv3:         []models.PaloaltoCVSS3{{Cvss3: fxCvss3}},
	CVSSv40:        []models.PaloaltoCVSS40{{Cvss40: fxCvss40}},
	Workarounds:    []models.PaloaltoWorkaround{{Workaround: "Enable Threat ID 95187."}},
	Solutions:      []models.PaloaltoSolution{{Solution: "Upgrade to PAN-OS 10.2.9-h1."}},
	Exploits:       []models.PaloaltoExploit{{Exploit: "Exploited in the wild."}},
	Configurations: []models.PaloaltoConfiguration{{Configuration: "GlobalProtect gateway configured."}},
	References:     []models.PaloaltoReference{{Reference: fxReference}},
	DatePublic:     &fxPublished,
}

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Paloaltos",
		typ:   reflect.TypeFor[models.Paloalto](),
		mapped: concat(
			[]string{
				"AdvisoryID", "CveID", "Title", "Descriptions.Description", "ProblemTypes.CweID",
				"Impacts.CapecID", "Workarounds.Workaround", "Solutions.Solution", "Exploits.Exploit",
				"Configurations.Configuration", "DatePublic",
			},
			under("Affected.CpeBase", cpeBasePaths),
			under("CVSSv3.Cvss3", cvss3Paths),
			under("CVSSv40.Cvss40", cvss40Paths),
			under("References.Reference", referencePaths),
		),
		fixtures: []any{fxPaloalto},
	})
}

// TEST-008: the Palo Alto mapping as golden JSON.
func TestGoldenPaloalto(t *testing.T) {
	golden(t, "paloalto", mapPaloalto(fxPaloalto))
}
