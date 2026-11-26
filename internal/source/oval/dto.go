package oval

import "time"

// The OVAL operations' own types (ADR-003, BR-001; design D10, owner
// decision O3 a). goval's model types never leave this package; map.go
// builds these from them. Every field goval stores is mapped, as stored,
// except row IDs and the root's family, release and load time, which the
// path gives or which are not data. Names start with Oval, so they are
// unique across the API.

// OvalDefinitions is the answer of listOvalByPackage and listOvalByCve: an
// object, so fields can be added later (ADR-004).
type OvalDefinitions struct {
	Definitions []OvalDefinition `json:"definitions" doc:"The matching definitions of the release, each once, ordered by definitionId in byte order."`
}

// OvalDefinition is one OVAL definition of one release, as its feed states
// it.
type OvalDefinition struct {
	DefinitionID     string          `json:"definitionId" doc:"The definition's ID in its feed, such as oval:org.debian:def:1234 or ALAS2023-2026-1710."`
	Title            string          `json:"title,omitempty" doc:"The definition's title."`
	Description      string          `json:"description,omitempty" doc:"The definition's description as published."`
	Advisory         OvalAdvisory    `json:"advisory" doc:"The advisory: severity, CVEs, bugzillas, affected CPEs and dates."`
	Debian           *OvalDebian     `json:"debian,omitempty" doc:"Debian's DSA record; only Debian definitions have one."`
	AffectedPackages []OvalPackage   `json:"affectedPackages" doc:"The packages the definition affects. Version comparison is left to the client (OOS-001)."`
	References       []OvalReference `json:"references" doc:"The definition's references."`
}

// OvalAdvisory is a definition's advisory.
type OvalAdvisory struct {
	Severity            string           `json:"severity,omitempty" doc:"Severity as the feed states it, such as Important or MODERATE."`
	Cves                []OvalCve        `json:"cves" doc:"The CVEs the advisory names. A feed may list one more than once."`
	Bugzillas           []OvalBugzilla   `json:"bugzillas" doc:"Bug reports the advisory names."`
	AffectedResolutions []OvalResolution `json:"affectedResolutions" doc:"Red Hat's resolution states, such as Will not fix, with their components."`
	AffectedCpes        []string         `json:"affectedCpes" doc:"CPEs of the affected products."`
	AffectedRepository  string           `json:"affectedRepository,omitempty" doc:"The repository the fix is in, for Amazon Linux's extras and livepatch, such as amzn2extra-nginx1."`
	Issued              *time.Time       `json:"issued,omitempty" doc:"When the advisory was issued, in RFC 3339; absent when the feed gives no date."`
	Updated             *time.Time       `json:"updated,omitempty" doc:"When the advisory was last updated, in RFC 3339; absent when the feed gives no date."`
}

// OvalCve is one CVE an advisory names, with the scores the feed gives.
type OvalCve struct {
	CveID  string `json:"cveId" doc:"The CVE ID."`
	Cvss2  string `json:"cvss2,omitempty" doc:"CVSS v2 score and vector as the feed gives them."`
	Cvss3  string `json:"cvss3,omitempty" doc:"CVSS v3 score and vector as the feed gives them."`
	Cwe    string `json:"cwe,omitempty" doc:"CWE ID as the feed gives it."`
	Impact string `json:"impact,omitempty" doc:"Impact as the feed gives it."`
	Href   string `json:"href,omitempty" doc:"A link for the CVE."`
	Public string `json:"public,omitempty" doc:"When the CVE was made public, as the feed gives it."`
}

// OvalBugzilla is one bug report an advisory names.
type OvalBugzilla struct {
	BugzillaID string `json:"bugzillaId,omitempty" doc:"The bug's ID."`
	URL        string `json:"url,omitempty" doc:"The bug's page."`
	Title      string `json:"title,omitempty" doc:"The bug's title."`
}

// OvalResolution is one of Red Hat's resolution states with its components.
type OvalResolution struct {
	State      string   `json:"state,omitempty" doc:"The resolution state, such as Affected or Will not fix."`
	Components []string `json:"components" doc:"The packages in that state."`
}

// OvalPackage is one package a definition affects.
type OvalPackage struct {
	Name            string `json:"name" doc:"The package name."`
	Version         string `json:"version,omitempty" doc:"The version that fixes the definition: versions earlier than it are affected. Absent when no fix exists."`
	Arch            string `json:"arch,omitempty" doc:"The architecture, for Amazon Linux, Oracle Linux and Fedora."`
	NotFixedYet     bool   `json:"notFixedYet" doc:"True when no fix is released. For Ubuntu this includes packages Canonical says might be affected."`
	ModularityLabel string `json:"modularityLabel,omitempty" doc:"The module stream, for Red Hat 8 and later."`
}

// OvalReference is one reference of a definition.
type OvalReference struct {
	Source string `json:"source,omitempty" doc:"The reference's source, such as CVE, RHSA or USN."`
	RefID  string `json:"refId,omitempty" doc:"The ID at that source."`
	RefURL string `json:"refUrl,omitempty" doc:"A link for the reference."`
}

// OvalDebian is Debian's DSA record of a definition.
type OvalDebian struct {
	Dsa      string     `json:"dsa,omitempty" doc:"The Debian Security Advisory, such as DSA-6182."`
	MoreInfo string     `json:"moreInfo,omitempty" doc:"Debian's further information."`
	Date     *time.Time `json:"date,omitempty" doc:"The DSA's date, in RFC 3339; absent when the feed gives none."`
}

// OvalAdvisoryCves is one advisory of a release and the CVEs it fixes, an
// item of listOvalAdvisories.
type OvalAdvisoryCves struct {
	AdvisoryID string   `json:"advisoryId" doc:"The advisory's ID, such as DSA-6182, USN-8174-1 or RHSA-2022:1728."`
	CveIDs     []string `json:"cveIds" doc:"The CVEs it fixes, each once, in numeric order (year, then number)."`
}
