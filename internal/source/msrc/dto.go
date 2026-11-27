package msrc

// The MSRC operations' own types (ADR-003, BR-001; design D10). Upstream's
// model types never leave this package; map.go builds these from them.
// Names are unique across the API. Values are as windows-vuln-feed states
// them: scores and dates are strings, and text is not changed.

// MsrcVulnerability is one vulnerability as Microsoft's Security Update
// Guide publishes it, through windows-vuln-feed.
type MsrcVulnerability struct {
	CveID           string               `json:"cveId" doc:"The CVE ID, such as CVE-2024-38063."`
	Title           string               `json:"title,omitempty" doc:"The vulnerability's title."`
	Description     string               `json:"description,omitempty" doc:"Description as published. May hold HTML; do not render it unsanitized."`
	Faqs            []string             `json:"faqs" doc:"Frequently asked questions as published. May hold HTML; do not render it unsanitized."`
	Tag             string               `json:"tag,omitempty" doc:"The affected component, such as Windows TCP/IP."`
	Cna             string               `json:"cna,omitempty" doc:"The CVE Numbering Authority that assigned the ID."`
	ExploitStatus   string               `json:"exploitStatus,omitempty" doc:"Exploitability as published, a semicolon-separated list such as Publicly Disclosed:No;Exploited:No."`
	Mitigation      string               `json:"mitigation,omitempty" doc:"Mitigations as published. May hold HTML; do not render it unsanitized."`
	Workaround      string               `json:"workaround,omitempty" doc:"Workarounds as published. May hold HTML; do not render it unsanitized."`
	Products        []MsrcProduct        `json:"products" doc:"Affected products, each with its fixing KBs."`
	URL             string               `json:"url,omitempty" doc:"The vulnerability's page in the Security Update Guide."`
	Acknowledgments []MsrcAcknowledgment `json:"acknowledgments" doc:"Who reported the vulnerability."`
	Revisions       []MsrcRevision       `json:"revisions" doc:"The record's revision history."`
}

// MsrcProduct is one product a vulnerability affects.
type MsrcProduct struct {
	ProductID string        `json:"productId,omitempty" doc:"Microsoft's product ID."`
	Name      string        `json:"name" doc:"The product's name."`
	Impact    string        `json:"impact,omitempty" doc:"The impact on this product, such as Remote Code Execution."`
	Severity  string        `json:"severity,omitempty" doc:"The severity for this product, such as Critical."`
	ScoreSet  *MsrcScoreSet `json:"scoreSet,omitempty" doc:"CVSS scores for this product, where published."`
	Kbs       []MsrcKb      `json:"kbs" doc:"The updates that fix the vulnerability for this product."`
}

// MsrcScoreSet is a product's CVSS scores, as strings.
type MsrcScoreSet struct {
	BaseScore     string `json:"baseScore,omitempty" doc:"CVSS base score as published, such as \"9.8\"."`
	TemporalScore string `json:"temporalScore,omitempty" doc:"CVSS temporal score as published."`
	Vector        string `json:"vector,omitempty" doc:"CVSS vector string."`
}

// MsrcKb is one update that fixes a vulnerability for a product.
type MsrcKb struct {
	Article         string `json:"article" doc:"The KB article number, such as 5040442, or a label such as Release Notes."`
	RestartRequired string `json:"restartRequired,omitempty" doc:"Whether installing it needs a restart, as published."`
	SubType         string `json:"subType,omitempty" doc:"The kind of update, such as Security Update."`
	FixedBuild      string `json:"fixedBuild,omitempty" doc:"The first build that has the fix."`
	ArticleURL      string `json:"articleUrl,omitempty" doc:"The KB article's page."`
	DownloadURL     string `json:"downloadUrl,omitempty" doc:"Where to download the update."`
}

// MsrcAcknowledgment credits who reported a vulnerability.
type MsrcAcknowledgment struct {
	Name string `json:"name,omitempty" doc:"Who is credited, as published. May hold HTML; do not render it unsanitized."`
	URL  string `json:"url,omitempty" doc:"A link for the credit."`
}

// MsrcRevision is one entry of a vulnerability's revision history.
type MsrcRevision struct {
	Number      string `json:"number,omitempty" doc:"The revision number, such as 1.0."`
	Date        string `json:"date,omitempty" doc:"The revision date as published, with or without a trailing Z."`
	Description string `json:"description,omitempty" doc:"What changed. May hold HTML; do not render it unsanitized."`
}

// KbSupersedence lists the updates that supersede a KB.
type KbSupersedence struct {
	KbID         string         `json:"kbId" doc:"The superseded KB, digits only, such as 4503327."`
	SupersededBy KbSupersededBy `json:"supersededBy" doc:"The updates that supersede it."`
}

// KbSupersededBy holds a KB's successors.
type KbSupersededBy struct {
	KbIDs []string `json:"kbIds" doc:"Every KB that supersedes this one, directly or through others, each once, in ascending numeric order. Never the KB itself."`
}
