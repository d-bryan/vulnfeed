package cve

import "time"

// The API's CVE types (ADR-003; design D8). Each feed's record keeps the
// fields as that feed states them (BR-001); shapes several feeds share are
// one type each. Names are unique across the API, because Huma names
// schemas after the Go type. A list with no entries encodes as null (spike
// S2 D2); a field with no value is omitted.

// CveCvss2 is a CVSS v2 assessment.
type CveCvss2 struct {
	Source                  string   `json:"source,omitempty" doc:"Who made the assessment, where the feed says."`
	Type                    string   `json:"type,omitempty" doc:"Primary or Secondary, where the feed says."`
	VectorString            string   `json:"vectorString" doc:"CVSS v2 vector string."`
	AccessVector            string   `json:"accessVector,omitempty"`
	AccessComplexity        string   `json:"accessComplexity,omitempty"`
	Authentication          string   `json:"authentication,omitempty"`
	ConfidentialityImpact   string   `json:"confidentialityImpact,omitempty"`
	IntegrityImpact         string   `json:"integrityImpact,omitempty"`
	AvailabilityImpact      string   `json:"availabilityImpact,omitempty"`
	BaseScore               float64  `json:"baseScore" doc:"CVSS v2 base score."`
	Severity                string   `json:"severity,omitempty"`
	ExploitabilityScore     *float64 `json:"exploitabilityScore,omitempty" doc:"Where the feed gives it."`
	ImpactScore             *float64 `json:"impactScore,omitempty" doc:"Where the feed gives it."`
	ObtainAllPrivilege      *bool    `json:"obtainAllPrivilege,omitempty" doc:"Where the feed gives it."`
	ObtainUserPrivilege     *bool    `json:"obtainUserPrivilege,omitempty" doc:"Where the feed gives it."`
	ObtainOtherPrivilege    *bool    `json:"obtainOtherPrivilege,omitempty" doc:"Where the feed gives it."`
	UserInteractionRequired *bool    `json:"userInteractionRequired,omitempty" doc:"Where the feed gives it."`
}

// CveCvss3 is a CVSS v3.x assessment.
type CveCvss3 struct {
	Source                string  `json:"source,omitempty" doc:"Who made the assessment, where the feed says."`
	Type                  string  `json:"type,omitempty" doc:"Primary or Secondary, where the feed says."`
	VectorString          string  `json:"vectorString" doc:"CVSS v3.x vector string."`
	AttackVector          string  `json:"attackVector,omitempty"`
	AttackComplexity      string  `json:"attackComplexity,omitempty"`
	PrivilegesRequired    string  `json:"privilegesRequired,omitempty"`
	UserInteraction       string  `json:"userInteraction,omitempty"`
	Scope                 string  `json:"scope,omitempty"`
	ConfidentialityImpact string  `json:"confidentialityImpact,omitempty"`
	IntegrityImpact       string  `json:"integrityImpact,omitempty"`
	AvailabilityImpact    string  `json:"availabilityImpact,omitempty"`
	BaseScore             float64 `json:"baseScore" doc:"CVSS v3.x base score."`
	BaseSeverity          string  `json:"baseSeverity,omitempty"`
	ExploitabilityScore   float64 `json:"exploitabilityScore"`
	ImpactScore           float64 `json:"impactScore"`
}

// CveCvss40 is a CVSS v4.0 assessment.
type CveCvss40 struct {
	Source                string   `json:"source,omitempty" doc:"Who made the assessment, where the feed says."`
	Type                  string   `json:"type,omitempty" doc:"Primary or Secondary, where the feed says."`
	VectorString          string   `json:"vectorString" doc:"CVSS v4.0 vector string."`
	BaseScore             float64  `json:"baseScore" doc:"CVSS v4.0 base score."`
	BaseSeverity          string   `json:"baseSeverity,omitempty"`
	ThreatScore           *float64 `json:"threatScore,omitempty"`
	ThreatSeverity        *string  `json:"threatSeverity,omitempty"`
	EnvironmentalScore    *float64 `json:"environmentalScore,omitempty"`
	EnvironmentalSeverity *string  `json:"environmentalSeverity,omitempty"`
}

// CveCpe is a CPE the feed lists as affected, with any version range.
type CveCpe struct {
	URI                   string `json:"uri,omitempty" doc:"CPE 2.2 URI binding (cpe:/...)."`
	FormattedString       string `json:"formattedString,omitempty" doc:"CPE 2.3 formatted string (cpe:2.3:...)."`
	WellFormedName        string `json:"wellFormedName,omitempty" doc:"CPE well-formed name."`
	Part                  string `json:"part,omitempty"`
	Vendor                string `json:"vendor,omitempty"`
	Product               string `json:"product,omitempty"`
	Version               string `json:"version,omitempty"`
	Update                string `json:"update,omitempty"`
	Edition               string `json:"edition,omitempty"`
	Language              string `json:"language,omitempty"`
	SoftwareEdition       string `json:"softwareEdition,omitempty"`
	TargetSw              string `json:"targetSw,omitempty"`
	TargetHw              string `json:"targetHw,omitempty"`
	Other                 string `json:"other,omitempty"`
	VersionStartExcluding string `json:"versionStartExcluding,omitempty"`
	VersionStartIncluding string `json:"versionStartIncluding,omitempty"`
	VersionEndExcluding   string `json:"versionEndExcluding,omitempty"`
	VersionEndIncluding   string `json:"versionEndIncluding,omitempty"`
}

// CveReference is a link the feed gives for the CVE.
type CveReference struct {
	Link   string `json:"link" doc:"The URL."`
	Source string `json:"source,omitempty"`
	Tags   string `json:"tags,omitempty" doc:"The feed's tags, as one string."`
	Name   string `json:"name,omitempty"`
}

// CveCert is a CERT alert the feed links.
type CveCert struct {
	Title string `json:"title,omitempty"`
	Link  string `json:"link" doc:"The URL."`
}

// CveDescription is a description in one language.
type CveDescription struct {
	Lang  string `json:"lang,omitempty" doc:"Language code, such as en."`
	Value string `json:"value"`
}

// CveCwe is a weakness (CWE) the feed assigns.
type CveCwe struct {
	Source string `json:"source,omitempty" doc:"Who assigned it, where the feed says."`
	Type   string `json:"type,omitempty" doc:"Primary or Secondary, where the feed says."`
	CweID  string `json:"cweId" doc:"CWE ID, such as CWE-79."`
}

// NvdCpe is an NVD CPE match with its environmental CPEs, the
// configurations it is vulnerable in.
type NvdCpe struct {
	CveCpe
	EnvCpes []CveCpe `json:"envCpes" doc:"Environmental (not vulnerable) CPEs of the same configuration."`
}

// NvdRecord is one CVE record from the NVD feed.
type NvdRecord struct {
	CveID            string           `json:"cveId"`
	Descriptions     []CveDescription `json:"descriptions"`
	Cvss2            []CveCvss2       `json:"cvss2"`
	Cvss3            []CveCvss3       `json:"cvss3"`
	Cvss40           []CveCvss40      `json:"cvss40"`
	Cwes             []CveCwe         `json:"cwes"`
	Cpes             []NvdCpe         `json:"cpes"`
	References       []CveReference   `json:"references"`
	Certs            []CveCert        `json:"certs"`
	PublishedDate    *time.Time       `json:"publishedDate,omitempty"`
	LastModifiedDate *time.Time       `json:"lastModifiedDate,omitempty"`
}

// VulnCheckRecord is one CVE record from VulnCheck's NVD++ feed.
type VulnCheckRecord struct {
	CveID            string           `json:"cveId"`
	Descriptions     []CveDescription `json:"descriptions"`
	Cvss2            []CveCvss2       `json:"cvss2"`
	Cvss3            []CveCvss3       `json:"cvss3"`
	Cvss40           []CveCvss40      `json:"cvss40"`
	Cwes             []CveCwe         `json:"cwes"`
	Cpes             []CveCpe         `json:"cpes"`
	References       []CveReference   `json:"references"`
	Certs            []CveCert        `json:"certs"`
	PublishedDate    *time.Time       `json:"publishedDate,omitempty"`
	LastModifiedDate *time.Time       `json:"lastModifiedDate,omitempty"`
}

// EuvdRecord is one record of ENISA's EU Vulnerability Database (EUVD). It
// is found by its aliases, which include the CVE ID.
type EuvdRecord struct {
	EuvdID           string         `json:"euvdId" doc:"EUVD ID, such as EUVD-2024-0001."`
	EnisaUUID        string         `json:"enisaUuid,omitempty"`
	Description      string         `json:"description,omitempty"`
	DatePublished    *time.Time     `json:"datePublished,omitempty"`
	DateUpdated      *time.Time     `json:"dateUpdated,omitempty"`
	BaseScore        float64        `json:"baseScore" doc:"Base score in the CVSS version given by baseScoreVersion."`
	BaseScoreVersion string         `json:"baseScoreVersion,omitempty"`
	BaseScoreVector  string         `json:"baseScoreVector,omitempty"`
	References       []CveReference `json:"references"`
	Aliases          []string       `json:"aliases" doc:"Other IDs of the same vulnerability, CVE IDs among them."`
	Assigner         string         `json:"assigner,omitempty"`
	Epss             float64        `json:"epss" doc:"EPSS score as EUVD states it."`
	ExploitedSince   *time.Time     `json:"exploitedSince,omitempty"`
}

// CiscoRecord is one Cisco security advisory's entry for a CVE.
type CiscoRecord struct {
	AdvisoryID     string         `json:"advisoryId"`
	CveID          string         `json:"cveId"`
	Title          string         `json:"title,omitempty"`
	Summary        string         `json:"summary,omitempty"`
	Sir            string         `json:"sir,omitempty" doc:"Cisco's Security Impact Rating."`
	BugIDs         []string       `json:"bugIds" doc:"Cisco bug IDs."`
	CweIDs         []string       `json:"cweIds" doc:"CWE IDs, such as CWE-79."`
	Affected       []CveCpe       `json:"affected"`
	References     []CveReference `json:"references"`
	FirstPublished *time.Time     `json:"firstPublished,omitempty"`
	LastUpdated    *time.Time     `json:"lastUpdated,omitempty"`
}

// PaloaltoRecord is one Palo Alto Networks security advisory's entry for a
// CVE.
type PaloaltoRecord struct {
	AdvisoryID     string         `json:"advisoryId"`
	CveID          string         `json:"cveId"`
	Title          string         `json:"title,omitempty"`
	Descriptions   []string       `json:"descriptions"`
	Affected       []CveCpe       `json:"affected"`
	ProblemTypes   []string       `json:"problemTypes" doc:"CWE IDs, such as CWE-77."`
	Impacts        []string       `json:"impacts" doc:"CAPEC IDs, such as CAPEC-88."`
	Cvss3          []CveCvss3     `json:"cvss3"`
	Cvss40         []CveCvss40    `json:"cvss40"`
	Workarounds    []string       `json:"workarounds"`
	Solutions      []string       `json:"solutions"`
	Exploits       []string       `json:"exploits"`
	Configurations []string       `json:"configurations" doc:"Configurations required to be vulnerable."`
	References     []CveReference `json:"references"`
	DatePublic     *time.Time     `json:"datePublic,omitempty"`
}

// FortinetRecord is one FortiGuard PSIRT advisory's entry for a CVE.
type FortinetRecord struct {
	AdvisoryID       string         `json:"advisoryId"`
	CveID            string         `json:"cveId"`
	Title            string         `json:"title,omitempty"`
	Summary          string         `json:"summary,omitempty"`
	Descriptions     string         `json:"descriptions,omitempty" doc:"The advisory's description text."`
	Cvss3            *CveCvss3      `json:"cvss3,omitempty" doc:"The advisory's CVSS v3 assessment, when it gives one."`
	Cwes             []string       `json:"cwes" doc:"CWE IDs, such as CWE-787."`
	Cpes             []CveCpe       `json:"cpes"`
	References       []CveReference `json:"references"`
	PublishedDate    *time.Time     `json:"publishedDate,omitempty"`
	LastModifiedDate *time.Time     `json:"lastModifiedDate,omitempty"`
	AdvisoryURL      string         `json:"advisoryUrl,omitempty"`
}

// JvnRecord is one JVN iPedia (Japan Vulnerability Notes) entry for a CVE.
type JvnRecord struct {
	CveID            string         `json:"cveId"`
	JvnID            string         `json:"jvnId" doc:"JVN iPedia ID, such as JVNDB-2024-000001."`
	Title            string         `json:"title,omitempty"`
	Summary          string         `json:"summary,omitempty"`
	JvnLink          string         `json:"jvnLink,omitempty"`
	Cvss2            *CveCvss2      `json:"cvss2,omitempty" doc:"The entry's CVSS v2 assessment, when it gives one."`
	Cvss3            *CveCvss3      `json:"cvss3,omitempty" doc:"The entry's CVSS v3 assessment, when it gives one."`
	Cpes             []CveCpe       `json:"cpes"`
	References       []CveReference `json:"references"`
	Certs            []CveCert      `json:"certs"`
	PublishedDate    *time.Time     `json:"publishedDate,omitempty"`
	LastModifiedDate *time.Time     `json:"lastModifiedDate,omitempty"`
}
