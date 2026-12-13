package cve

import (
	"time"

	"github.com/vulsio/go-cve-dictionary/models"
)

// Mappers from upstream models to the DTOs in dto.go (design D8). They
// copy every mapped field as the feed states it and never combine feeds
// (BR-001). TestFieldCoverage lists which upstream fields each one reads.

// mapDetail maps upstream's CveDetail, one array per feed (FR-001). It
// copies each feed independently; masking disabled feeds is the store's
// job (design D6).
func mapDetail(d models.CveDetail) CveDetail {
	return CveDetail{
		CveID:     d.CveID,
		Nvd:       mapAll(d.Nvds, mapNvd),
		Vulncheck: mapAll(d.Vulnchecks, mapVulncheck),
		Euvd:      mapAll(d.Euvds, mapEuvd),
		Cisco:     mapAll(d.Ciscos, mapCisco),
		Paloalto:  mapAll(d.Paloaltos, mapPaloalto),
		Mitre:     mapAll(d.Mitres, mapMitre),
		Fortinet:  mapAll(d.Fortinets, mapFortinet),
		Jvn:       mapAll(d.Jvns, mapJvn),
	}
}

// mapAll maps a slice, keeping an empty one nil so it encodes as null.
func mapAll[T, U any](in []T, f func(T) U) []U {
	if len(in) == 0 {
		return nil
	}
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// timeOrNil omits a zero time; others are reported in UTC.
func timeOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}

// timePtr is timeOrNil for an optional upstream time.
func timePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	return timeOrNil(*t)
}

func mapCvss2(c models.Cvss2) CveCvss2 {
	return CveCvss2{
		VectorString: c.VectorString, AccessVector: c.AccessVector, AccessComplexity: c.AccessComplexity,
		Authentication: c.Authentication, ConfidentialityImpact: c.ConfidentialityImpact,
		IntegrityImpact: c.IntegrityImpact, AvailabilityImpact: c.AvailabilityImpact,
		BaseScore: c.BaseScore, Severity: c.Severity,
	}
}

// mapCvss2Extra maps the NVD-style v2 assessment with its source and extra
// fields; NVD and VulnCheck share the shape.
func mapCvss2Extra(source, typ string, c models.Cvss2, exploitability, impact float64, all, user, other, ui bool) CveCvss2 {
	d := mapCvss2(c)
	d.Source, d.Type = source, typ
	d.ExploitabilityScore, d.ImpactScore = &exploitability, &impact
	d.ObtainAllPrivilege, d.ObtainUserPrivilege, d.ObtainOtherPrivilege = &all, &user, &other
	d.UserInteractionRequired = &ui
	return d
}

func mapCvss3(source, typ string, c models.Cvss3) CveCvss3 {
	return CveCvss3{
		Source: source, Type: typ,
		VectorString: c.VectorString, AttackVector: c.AttackVector, AttackComplexity: c.AttackComplexity,
		PrivilegesRequired: c.PrivilegesRequired, UserInteraction: c.UserInteraction, Scope: c.Scope,
		ConfidentialityImpact: c.ConfidentialityImpact, IntegrityImpact: c.IntegrityImpact,
		AvailabilityImpact: c.AvailabilityImpact, BaseScore: c.BaseScore, BaseSeverity: c.BaseSeverity,
		ExploitabilityScore: c.ExploitabilityScore, ImpactScore: c.ImpactScore,
	}
}

func mapCvss40(source, typ string, c models.Cvss40) CveCvss40 {
	return CveCvss40{
		Source: source, Type: typ,
		VectorString: c.VectorString, BaseScore: c.BaseScore, BaseSeverity: c.BaseSeverity,
		ThreatScore: c.ThreatScore, ThreatSeverity: c.ThreatSeverity,
		EnvironmentalScore: c.EnvironmentalScore, EnvironmentalSeverity: c.EnvironmentalSeverity,
	}
}

func mapCpe(c models.CpeBase) CveCpe {
	return CveCpe{
		URI: c.URI, FormattedString: c.FormattedString, WellFormedName: c.WellFormedName,
		Part: c.Part, Vendor: c.Vendor, Product: c.Product, Version: c.Version, Update: c.Update,
		Edition: c.Edition, Language: c.Language, SoftwareEdition: c.SoftwareEdition,
		TargetSw: c.TargetSW, TargetHw: c.TargetHW, Other: c.Other,
		VersionStartExcluding: c.VersionStartExcluding, VersionStartIncluding: c.VersionStartIncluding,
		VersionEndExcluding: c.VersionEndExcluding, VersionEndIncluding: c.VersionEndIncluding,
	}
}

func mapReference(r models.Reference) CveReference {
	return CveReference{Link: r.Link, Source: r.Source, Tags: r.Tags, Name: r.Name}
}

func mapCert(c models.Cert) CveCert { return CveCert{Title: c.Title, Link: c.Link} }

func mapNvd(n models.Nvd) NvdRecord {
	return NvdRecord{
		CveID: n.CveID,
		Descriptions: mapAll(n.Descriptions, func(d models.NvdDescription) CveDescription {
			return CveDescription{Lang: d.Lang, Value: d.Value}
		}),
		Cvss2: mapAll(n.Cvss2, func(c models.NvdCvss2Extra) CveCvss2 {
			return mapCvss2Extra(c.Source, c.Type, c.Cvss2, c.ExploitabilityScore, c.ImpactScore,
				c.ObtainAllPrivilege, c.ObtainUserPrivilege, c.ObtainOtherPrivilege, c.UserInteractionRequired)
		}),
		Cvss3:  mapAll(n.Cvss3, func(c models.NvdCvss3) CveCvss3 { return mapCvss3(c.Source, c.Type, c.Cvss3) }),
		Cvss40: mapAll(n.Cvss40, func(c models.NvdCvss40) CveCvss40 { return mapCvss40(c.Source, c.Type, c.Cvss40) }),
		Cwes: mapAll(n.Cwes, func(c models.NvdCwe) CveCwe {
			return CveCwe{Source: c.Source, Type: c.Type, CweID: c.CweID}
		}),
		Cpes: mapAll(n.Cpes, func(c models.NvdCpe) NvdCpe {
			return NvdCpe{
				CveCpe:  mapCpe(c.CpeBase),
				EnvCpes: mapAll(c.EnvCpes, func(e models.NvdEnvCpe) CveCpe { return mapCpe(e.CpeBase) }),
			}
		}),
		References:       mapAll(n.References, func(r models.NvdReference) CveReference { return mapReference(r.Reference) }),
		Certs:            mapAll(n.Certs, func(c models.NvdCert) CveCert { return mapCert(c.Cert) }),
		PublishedDate:    timeOrNil(n.PublishedDate),
		LastModifiedDate: timeOrNil(n.LastModifiedDate),
	}
}

func mapVulncheck(n models.Vulncheck) VulnCheckRecord {
	return VulnCheckRecord{
		CveID: n.CveID,
		Descriptions: mapAll(n.Descriptions, func(d models.VulncheckDescription) CveDescription {
			return CveDescription{Lang: d.Lang, Value: d.Value}
		}),
		Cvss2: mapAll(n.Cvss2, func(c models.VulncheckCvss2Extra) CveCvss2 {
			return mapCvss2Extra(c.Source, c.Type, c.Cvss2, c.ExploitabilityScore, c.ImpactScore,
				c.ObtainAllPrivilege, c.ObtainUserPrivilege, c.ObtainOtherPrivilege, c.UserInteractionRequired)
		}),
		Cvss3:  mapAll(n.Cvss3, func(c models.VulncheckCvss3) CveCvss3 { return mapCvss3(c.Source, c.Type, c.Cvss3) }),
		Cvss40: mapAll(n.Cvss40, func(c models.VulncheckCvss40) CveCvss40 { return mapCvss40(c.Source, c.Type, c.Cvss40) }),
		Cwes: mapAll(n.Cwes, func(c models.VulncheckCwe) CveCwe {
			return CveCwe{Source: c.Source, Type: c.Type, CweID: c.CweID}
		}),
		Cpes:             mapAll(n.Cpes, func(c models.VulncheckCpe) CveCpe { return mapCpe(c.CpeBase) }),
		References:       mapAll(n.References, func(r models.VulncheckReference) CveReference { return mapReference(r.Reference) }),
		Certs:            mapAll(n.Certs, func(c models.VulncheckCert) CveCert { return mapCert(c.Cert) }),
		PublishedDate:    timeOrNil(n.PublishedDate),
		LastModifiedDate: timeOrNil(n.LastModifiedDate),
	}
}

func mapEuvd(e models.Euvd) EuvdRecord {
	return EuvdRecord{
		EuvdID: e.EuvdID, EnisaUUID: e.EnisaUUID, Description: e.Description,
		DatePublished: timeOrNil(e.DatePublished), DateUpdated: timeOrNil(e.DateUpdated),
		BaseScore: e.BaseScore, BaseScoreVersion: e.BaseScoreVersion, BaseScoreVector: e.BaseScoreVector,
		References:     mapAll(e.References, func(r models.EuvdReference) CveReference { return mapReference(r.Reference) }),
		Aliases:        mapAll(e.Aliases, func(a models.EuvdAlias) string { return a.Alias }),
		Assigner:       e.Assigner,
		Epss:           e.EPSS,
		ExploitedSince: timePtr(e.ExploitedSince),
	}
}

func mapCisco(c models.Cisco) CiscoRecord {
	return CiscoRecord{
		AdvisoryID: c.AdvisoryID, CveID: c.CveID, Title: c.Title, Summary: c.Summary, Sir: c.SIR,
		BugIDs:         mapAll(c.BugIDs, func(b models.CiscoBugID) string { return b.BugID }),
		CweIDs:         mapAll(c.CweIDs, func(w models.CiscoCweID) string { return w.CweID }),
		Affected:       mapAll(c.Affected, func(p models.CiscoProduct) CveCpe { return mapCpe(p.CpeBase) }),
		References:     mapAll(c.References, func(r models.CiscoReference) CveReference { return mapReference(r.Reference) }),
		FirstPublished: timeOrNil(c.FirstPublished),
		LastUpdated:    timeOrNil(c.LastUpdated),
	}
}

func mapPaloalto(p models.Paloalto) PaloaltoRecord {
	return PaloaltoRecord{
		AdvisoryID: p.AdvisoryID, CveID: p.CveID, Title: p.Title,
		Descriptions: mapAll(p.Descriptions, func(d models.PaloaltoDescription) string { return d.Description }),
		Affected:     mapAll(p.Affected, func(a models.PaloaltoProduct) CveCpe { return mapCpe(a.CpeBase) }),
		ProblemTypes: mapAll(p.ProblemTypes, func(pt models.PaloaltoProblemType) string { return pt.CweID }),
		Impacts:      mapAll(p.Impacts, func(i models.PaloaltoImpact) string { return i.CapecID }),
		Cvss3:        mapAll(p.CVSSv3, func(c models.PaloaltoCVSS3) CveCvss3 { return mapCvss3("", "", c.Cvss3) }),
		Cvss40:       mapAll(p.CVSSv40, func(c models.PaloaltoCVSS40) CveCvss40 { return mapCvss40("", "", c.Cvss40) }),
		Workarounds:  mapAll(p.Workarounds, func(w models.PaloaltoWorkaround) string { return w.Workaround }),
		Solutions:    mapAll(p.Solutions, func(s models.PaloaltoSolution) string { return s.Solution }),
		Exploits:     mapAll(p.Exploits, func(e models.PaloaltoExploit) string { return e.Exploit }),
		Configurations: mapAll(p.Configurations, func(c models.PaloaltoConfiguration) string {
			return c.Configuration
		}),
		References: mapAll(p.References, func(r models.PaloaltoReference) CveReference { return mapReference(r.Reference) }),
		DatePublic: timePtr(p.DatePublic),
	}
}

func mapFortinet(f models.Fortinet) FortinetRecord {
	var cvss3 *CveCvss3
	if f.Cvss3.Cvss3 != (models.Cvss3{}) {
		c := mapCvss3("", "", f.Cvss3.Cvss3)
		cvss3 = &c
	}
	return FortinetRecord{
		AdvisoryID: f.AdvisoryID, CveID: f.CveID, Title: f.Title, Summary: f.Summary,
		Descriptions:     f.Descriptions,
		Cvss3:            cvss3,
		Cwes:             mapAll(f.Cwes, func(w models.FortinetCwe) string { return w.CweID }),
		Cpes:             mapAll(f.Cpes, func(c models.FortinetCpe) CveCpe { return mapCpe(c.CpeBase) }),
		References:       mapAll(f.References, func(r models.FortinetReference) CveReference { return mapReference(r.Reference) }),
		PublishedDate:    timeOrNil(f.PublishedDate),
		LastModifiedDate: timeOrNil(f.LastModifiedDate),
		AdvisoryURL:      f.AdvisoryURL,
	}
}

func mapJvn(j models.Jvn) JvnRecord {
	var cvss2 *CveCvss2
	if j.Cvss2.Cvss2 != (models.Cvss2{}) {
		c := mapCvss2(j.Cvss2.Cvss2)
		cvss2 = &c
	}
	var cvss3 *CveCvss3
	if j.Cvss3.Cvss3 != (models.Cvss3{}) {
		c := mapCvss3("", "", j.Cvss3.Cvss3)
		cvss3 = &c
	}
	return JvnRecord{
		CveID: j.CveID, JvnID: j.JvnID, Title: j.Title, Summary: j.Summary, JvnLink: j.JvnLink,
		Cvss2: cvss2, Cvss3: cvss3,
		Cpes:             mapAll(j.Cpes, func(c models.JvnCpe) CveCpe { return mapCpe(c.CpeBase) }),
		References:       mapAll(j.References, func(r models.JvnReference) CveReference { return mapReference(r.Reference) }),
		Certs:            mapAll(j.Certs, func(c models.JvnCert) CveCert { return mapCert(c.Cert) }),
		PublishedDate:    timeOrNil(j.PublishedDate),
		LastModifiedDate: timeOrNil(j.LastModifiedDate),
	}
}

// mapMitre maps the MITRE core subset (design D8, option ii).
func mapMitre(m models.Mitre) MitreRecord {
	md := m.CVEMetadata
	return MitreRecord{
		CveID: md.CVEID, AssignerOrgID: md.AssignerOrgID, AssignerShortName: md.AssignerShortName,
		State:         md.State,
		DatePublished: timePtr(md.DatePublished), DateUpdated: timePtr(md.DateUpdated),
		DateReserved: timePtr(md.DateReserved), DateRejected: timePtr(md.DateRejected),
		Containers: mapAll(m.Containers, mapMitreContainer),
	}
}

func mapMitreContainer(c models.MitreContainer) MitreContainer {
	return MitreContainer{
		ContainerType: c.ContainerType,
		ProviderMetadata: MitreProviderMetadata{
			OrgID: c.ProviderMetadata.OrgID, ShortName: c.ProviderMetadata.ShortName,
			DateUpdated: timePtr(c.ProviderMetadata.DateUpdated),
		},
		Title: c.Title,
		Descriptions: mapAll(c.Descriptions, func(d models.MitreDescription) CveDescription {
			return CveDescription{Lang: d.Lang, Value: d.Value}
		}),
		Affected: mapAll(c.Affected, func(p models.MitreProduct) MitreProduct {
			return MitreProduct{
				Vendor: p.Vendor, Product: p.Product, DefaultStatus: p.DefaultStatus,
				Cpes: mapAll(p.Cpes, func(c models.MitreProductCPE) string { return c.CPE }),
				Versions: mapAll(p.Versions, func(v models.MitreProductVersion) MitreProductVersion {
					return MitreProductVersion{
						Status: v.Status, VersionType: v.VersionType, Version: v.Version,
						LessThan: v.LessThan, LessThanOrEqual: v.LessThanOrEqual,
					}
				}),
			}
		}),
		ProblemTypes: mapAll(c.ProblemTypes, func(pt models.MitreProblemType) MitreProblemType {
			return MitreProblemType{Descriptions: mapAll(pt.Descriptions,
				func(d models.MitreProblemTypeDescription) MitreProblemTypeDescription {
					return MitreProblemTypeDescription{
						Type: d.Type, Lang: d.Lang, Description: d.Description, CweID: d.CweID,
						References: mapAll(d.References, func(r models.MitreProblemTypeDescriptionReference) CveReference {
							return mapReference(r.Reference)
						}),
					}
				})}
		}),
		Metrics:    mapAll(c.Metrics, mapMitreMetric),
		References: mapAll(c.References, func(r models.MitreReference) CveReference { return mapReference(r.Reference) }),
		DatePublic: timePtr(c.DatePublic),
	}
}

func mapMitreMetric(m models.MitreMetric) MitreMetric {
	out := MitreMetric{Format: m.Format}
	if m.CVSSv2 != nil {
		c := mapCvss2(m.CVSSv2.Cvss2)
		out.CvssV2 = &c
	}
	if m.CVSSv30 != nil {
		c := mapCvss3("", "", m.CVSSv30.Cvss3)
		out.CvssV30 = &c
	}
	if m.CVSSv31 != nil {
		c := mapCvss3("", "", m.CVSSv31.Cvss3)
		out.CvssV31 = &c
	}
	if m.CVSSv40 != nil {
		c := mapCvss40("", "", m.CVSSv40.Cvss40)
		out.CvssV40 = &c
	}
	if s := m.SSVC; s != nil {
		out.Ssvc = &MitreSsvc{
			Role: s.Role, Version: s.Version, Timestamp: timeOrNil(s.Timestamp),
			Exploitation: s.Exploitation, Automatable: s.Automatable, TechnicalImpact: s.TechnicalImpact,
		}
	}
	if k := m.KEV; k != nil {
		out.Kev = &MitreKev{DateAdded: timeOrNil(k.DateAdded), Reference: k.Reference}
	}
	return out
}
