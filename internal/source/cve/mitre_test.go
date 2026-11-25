package cve

import (
	"reflect"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"
)

// fxMitre is a CVE JSON 5 record with a CNA container and a CISA ADP
// container, which together set every path the MITRE core subset reads.
var fxMitre = models.Mitre{
	DataType: "CVE_RECORD", DataVersion: "5.1",
	CVEMetadata: models.MitreCVEMetadata{
		CVEID: "CVE-2024-3400", AssignerOrgID: "d6c1279f-00f6-4ef7-9217-f89ffe703ec0",
		AssignerShortName: ptr("palo_alto"), State: "PUBLISHED",
		DatePublished: &fxPublished, DateUpdated: &fxModified,
		DateReserved: ptr(time.Date(2024, 4, 5, 0, 0, 0, 0, time.UTC)),
		DateRejected: ptr(time.Date(2024, 4, 30, 0, 0, 0, 0, time.UTC)),
	},
	Containers: []models.MitreContainer{
		{
			ContainerType: "CNA",
			ProviderMetadata: models.MitreProviderMetadata{
				OrgID: "d6c1279f-00f6-4ef7-9217-f89ffe703ec0", ShortName: ptr("palo_alto"), DateUpdated: &fxModified,
			},
			Title:        ptr("PAN-OS: OS Command Injection Vulnerability in GlobalProtect"),
			Descriptions: []models.MitreDescription{{Lang: "en", Value: "A command injection as a result of arbitrary file creation."}},
			Affected: []models.MitreProduct{{
				Vendor: ptr("Palo Alto Networks"), Product: ptr("PAN-OS"), DefaultStatus: ptr("unaffected"),
				Cpes: []models.MitreProductCPE{{CPE: "cpe:2.3:o:paloaltonetworks:pan-os:10.2.0:*:*:*:*:*:*:*"}},
				Versions: []models.MitreProductVersion{{
					Status: "affected", VersionType: ptr("custom"), Version: "10.2.0",
					LessThan: ptr("10.2.9-h1"), LessThanOrEqual: ptr("10.2.9"),
				}},
			}},
			ProblemTypes: []models.MitreProblemType{{Descriptions: []models.MitreProblemTypeDescription{{
				Type: ptr("CWE"), Lang: "en", Description: "CWE-77 Command Injection", CweID: ptr("CWE-77"),
				References: []models.MitreProblemTypeDescriptionReference{{Reference: fxReference}},
			}}}},
			Metrics: []models.MitreMetric{{
				Format:  "CVSS",
				CVSSv2:  &models.MitreMetricCVSS2{Cvss2: fxCvss2},
				CVSSv30: &models.MitreMetricCVSS30{Cvss3: fxCvss3},
				CVSSv31: &models.MitreMetricCVSS31{Cvss3: fxCvss3},
				CVSSv40: &models.MitreMetricCVSS40{Cvss40: fxCvss40},
			}},
			References: []models.MitreReference{{Reference: fxReference}},
			DatePublic: &fxPublished,
		},
		{
			ContainerType: "ADP",
			ProviderMetadata: models.MitreProviderMetadata{
				OrgID: "134c704f-9b21-4f2e-91b3-4a467353bcc0", ShortName: ptr("CISA-ADP"), DateUpdated: &fxModified,
			},
			Title: ptr("CISA ADP Vulnrichment"),
			Metrics: []models.MitreMetric{
				{Format: "other", SSVC: &models.MitreMetricSSVC{
					Role: "CISA Coordinator", Version: "2.0.3", Timestamp: fxModified,
					Exploitation: ptr("active"), Automatable: ptr("yes"), TechnicalImpact: ptr("total"),
				}},
				{Format: "other", KEV: &models.MitreMetricKEV{
					DateAdded: time.Date(2024, 4, 12, 0, 0, 0, 0, time.UTC),
					Reference: "https://www.cisa.gov/known-exploited-vulnerabilities-catalog?search=CVE-2024-3400",
				}},
			},
		},
	},
}

// outsideCore is the reason for every MITRE path the core subset leaves out
// (design D8, option ii accepted 2026-11-25).
const outsideCore = "outside the MITRE core subset (design D8); can be added later without breaking SDKs (spike S2 D1)"

func init() {
	coverageRoots = append(coverageRoots, coverageRoot{
		slice: "Mitres",
		typ:   reflect.TypeFor[models.Mitre](),
		mapped: concat(
			under("CVEMetadata", []string{
				"CVEID", "AssignerOrgID", "AssignerShortName", "State",
				"DatePublished", "DateUpdated", "DateReserved", "DateRejected",
			}),
			under("Containers", []string{
				"ContainerType", "Title", "DatePublic",
				"ProviderMetadata.OrgID", "ProviderMetadata.ShortName", "ProviderMetadata.DateUpdated",
				"Descriptions.Lang", "Descriptions.Value",
				"Affected.Vendor", "Affected.Product", "Affected.DefaultStatus", "Affected.Cpes.CPE",
				"Affected.Versions.Status", "Affected.Versions.VersionType", "Affected.Versions.Version",
				"Affected.Versions.LessThan", "Affected.Versions.LessThanOrEqual",
				"ProblemTypes.Descriptions.Type", "ProblemTypes.Descriptions.Lang",
				"ProblemTypes.Descriptions.Description", "ProblemTypes.Descriptions.CweID",
				"Metrics.Format",
				"Metrics.SSVC.Role", "Metrics.SSVC.Version", "Metrics.SSVC.Timestamp",
				"Metrics.SSVC.Exploitation", "Metrics.SSVC.Automatable", "Metrics.SSVC.TechnicalImpact",
				"Metrics.KEV.DateAdded", "Metrics.KEV.Reference",
			}),
			under("Containers.ProblemTypes.Descriptions.References.Reference", referencePaths),
			under("Containers.Metrics.CVSSv2.Cvss2", cvss2Paths),
			under("Containers.Metrics.CVSSv30.Cvss3", cvss3Paths),
			under("Containers.Metrics.CVSSv31.Cvss3", cvss3Paths),
			under("Containers.Metrics.CVSSv40.Cvss40", cvss40Paths),
			under("Containers.References.Reference", referencePaths),
		),
		omitted: map[string]string{
			"DataType":                    "record format marker (CVE_RECORD), the same for every record",
			"DataVersion":                 "record format version (5.x), the same for every record",
			"CVEMetadata.RequesterUserID": outsideCore,
			"CVEMetadata.Serial":          outsideCore,
			"Containers.Descriptions.SupportingMedia": "rich-text copies of the description (design D8)",
			"Containers.Affected.CollectionURL":       outsideCore,
			"Containers.Affected.PackageName":         outsideCore,
			"Containers.Affected.Repo":                outsideCore,
			"Containers.Affected.Modules":             outsideCore,
			"Containers.Affected.ProgramFiles":        outsideCore,
			"Containers.Affected.ProgramRoutines":     outsideCore,
			"Containers.Affected.Platforms":           outsideCore,
			"Containers.Affected.Versions.Changes":    outsideCore,
			"Containers.Impacts":                      outsideCore,
			"Containers.Workarounds":                  outsideCore,
			"Containers.Solutions":                    outsideCore,
			"Containers.Exploits":                     outsideCore,
			"Containers.Configurations":               outsideCore,
			"Containers.Timeline":                     outsideCore,
			"Containers.Credits":                      outsideCore,
			"Containers.Source":                       outsideCore,
			"Containers.Tags":                         outsideCore,
			"Containers.TaxonomyMappings":             outsideCore,
			"Containers.DateAssigned":                 outsideCore,
			"Containers.Metrics.Scenarios":            outsideCore,
			"Containers.Metrics.Other":                "untyped JSON in a string, a poor fit for SDKs (design D8, option ii)",
		},
		fixtures: []any{fxMitre},
	})
}

// TEST-008: the MITRE core mapping as golden JSON.
func TestGoldenMitre(t *testing.T) {
	golden(t, "mitre", mapMitre(fxMitre))
}

// Spec cve-source, "MITRE records carry the core CVE record": the CNA and
// the CISA ADP container both survive, each with its own metrics.
func TestMitreKeepsCnaAndAdp(t *testing.T) {
	got := mapMitre(fxMitre)
	if len(got.Containers) != 2 {
		t.Fatalf("containers = %d, want 2", len(got.Containers))
	}
	cna, adp := got.Containers[0], got.Containers[1]
	if cna.ContainerType != "CNA" || adp.ContainerType != "ADP" {
		t.Errorf("container types = %q, %q; want CNA, ADP", cna.ContainerType, adp.ContainerType)
	}
	if adp.ProviderMetadata.ShortName == nil || *adp.ProviderMetadata.ShortName != "CISA-ADP" {
		t.Errorf("ADP provider = %+v, want CISA-ADP", adp.ProviderMetadata)
	}
	var ssvc, kev bool
	for _, m := range adp.Metrics {
		ssvc = ssvc || m.Ssvc != nil
		kev = kev || m.Kev != nil
	}
	if !ssvc || !kev {
		t.Errorf("ADP metrics carry SSVC %v and KEV %v, want both", ssvc, kev)
	}
	if len(cna.Metrics) != 1 || cna.Metrics[0].CvssV31 == nil {
		t.Errorf("CNA metrics = %+v, want one with CVSS v3.1", cna.Metrics)
	}
}
