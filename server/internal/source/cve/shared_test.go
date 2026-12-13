package cve

import (
	"log/slog"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"
)

// Leaf paths of the upstream types the shared DTOs map (design D8), for the
// coverage lists of each feed.
var (
	cvss2Paths = []string{
		"VectorString", "AccessVector", "AccessComplexity", "Authentication",
		"ConfidentialityImpact", "IntegrityImpact", "AvailabilityImpact", "BaseScore", "Severity",
	}
	cvss3Paths = []string{
		"VectorString", "AttackVector", "AttackComplexity", "PrivilegesRequired", "UserInteraction",
		"Scope", "ConfidentialityImpact", "IntegrityImpact", "AvailabilityImpact",
		"BaseScore", "BaseSeverity", "ExploitabilityScore", "ImpactScore",
	}
	cvss40Paths = []string{
		"VectorString", "BaseScore", "BaseSeverity", "ThreatScore", "ThreatSeverity",
		"EnvironmentalScore", "EnvironmentalSeverity",
	}
	cpeBasePaths = []string{
		"URI", "FormattedString", "WellFormedName",
		"CpeWFN.Part", "CpeWFN.Vendor", "CpeWFN.Product", "CpeWFN.Version", "CpeWFN.Update",
		"CpeWFN.Edition", "CpeWFN.Language", "CpeWFN.SoftwareEdition", "CpeWFN.TargetSW",
		"CpeWFN.TargetHW", "CpeWFN.Other",
		"VersionStartExcluding", "VersionStartIncluding", "VersionEndExcluding", "VersionEndIncluding",
	}
	referencePaths = []string{"Link", "Source", "Tags", "Name"}
	certPaths      = []string{"Title", "Link"}
)

// under prefixes each path with prefix and a dot.
func under(prefix string, paths []string) []string {
	out := make([]string, len(paths))
	for i, p := range paths {
		out[i] = prefix + "." + p
	}
	return out
}

// concat joins path lists.
func concat(lists ...[]string) []string {
	var out []string
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// Fixture values for the shared upstream types, every field set.
var (
	fxPublished = time.Date(2024, 4, 12, 8, 15, 0, 0, time.UTC)
	fxModified  = time.Date(2024, 4, 19, 17, 30, 0, 0, time.UTC)

	fxCvss2 = models.Cvss2{
		VectorString: "AV:N/AC:L/Au:N/C:C/I:C/A:C", AccessVector: "NETWORK", AccessComplexity: "LOW",
		Authentication: "NONE", ConfidentialityImpact: "COMPLETE", IntegrityImpact: "COMPLETE",
		AvailabilityImpact: "COMPLETE", BaseScore: 10, Severity: "HIGH",
	}
	fxCvss3 = models.Cvss3{
		VectorString: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H", AttackVector: "NETWORK",
		AttackComplexity: "LOW", PrivilegesRequired: "NONE", UserInteraction: "NONE", Scope: "CHANGED",
		ConfidentialityImpact: "HIGH", IntegrityImpact: "HIGH", AvailabilityImpact: "HIGH",
		BaseScore: 10, BaseSeverity: "CRITICAL", ExploitabilityScore: 3.9, ImpactScore: 6,
	}
	fxCvss40 = models.Cvss40{
		VectorString: "CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:N/SI:N/SA:N",
		BaseScore:    10, BaseSeverity: "CRITICAL",
		ThreatScore: ptr(9.3), ThreatSeverity: ptr("CRITICAL"),
		EnvironmentalScore: ptr(9.1), EnvironmentalSeverity: ptr("CRITICAL"),
	}
	fxCpe = models.CpeBase{
		URI:             "cpe:/o:paloaltonetworks:pan-os:10.2.9",
		FormattedString: "cpe:2.3:o:paloaltonetworks:pan-os:10.2.9:*:*:*:*:*:*:*",
		WellFormedName:  `wfn:[part="o", vendor="paloaltonetworks", product="pan-os", version="10\.2\.9"]`,
		CpeWFN: models.CpeWFN{
			Part: "o", Vendor: "paloaltonetworks", Product: "pan-os", Version: "10.2.9", Update: "h1",
			Edition: "ent", Language: "en", SoftwareEdition: "sw", TargetSW: "tsw", TargetHW: "thw", Other: "oth",
		},
		VersionStartExcluding: "10.2.0", VersionStartIncluding: "10.2.1",
		VersionEndExcluding: "10.2.9-h1", VersionEndIncluding: "10.2.9",
	}
	fxEnvCpe = models.CpeBase{
		URI:             "cpe:/h:paloaltonetworks:pa-220:-",
		FormattedString: "cpe:2.3:h:paloaltonetworks:pa-220:-:*:*:*:*:*:*:*",
		WellFormedName:  `wfn:[part="h", vendor="paloaltonetworks", product="pa-220", version=NA]`,
		CpeWFN:          models.CpeWFN{Part: "h", Vendor: "paloaltonetworks", Product: "pa-220", Version: "-"},
	}
	fxReference = models.Reference{
		Link: "https://security.paloaltonetworks.com/CVE-2024-3400", Source: "psirt@paloaltonetworks.com",
		Tags: "Vendor Advisory", Name: "CVE-2024-3400 advisory",
	}
	fxCert = models.Cert{Title: "CISA KEV", Link: "https://www.cisa.gov/known-exploited-vulnerabilities-catalog"}
)

func ptr[T any](v T) *T { return &v }

// slogDiscard is a logger that drops every line.
func slogDiscard() *slog.Logger { return slog.New(slog.DiscardHandler) }
