package msrctest

// The invented MSRC dataset of cmd/synthdata: one CVE for one product, fixed
// by KB 9000001, which 9000002 supersedes and 9000003 supersedes in turn. The
// published file lists every successor of a KB, so 9000001 names both.
// Nothing here is Microsoft data; the names and numbers are made up.
const (
	datasetVulnerabilities = `[{
  "CVEID": "CVE-2099-2001",
  "Title": "Example OS Widget Service Remote Code Execution Vulnerability",
  "Description": "An invented flaw in the Example OS Widget Service.",
  "Tag": "Widget Service",
  "CNA": "Example Corp",
  "ExploitStatus": "Publicly Disclosed:No;Exploited:No",
  "Products": [{
    "ProductID": "99001",
    "Name": "Example OS 1 for x64-based Systems",
    "Impact": "Remote Code Execution",
    "Severity": "Important",
    "ScoreSet": {"BaseScore": "8.8", "TemporalScore": "7.7", "Vector": "CVSS:3.1/AV:N/AC:L/PR:L/UI:N/S:U/C:H/I:H/A:H"},
    "KBs": [{
      "Article": "9000001",
      "RestartRequired": "Yes",
      "SubType": "Security Update",
      "FixedBuild": "1.0.9000.1",
      "ArticleURL": "https://example.com/kb/9000001"
    }]
  }],
  "URL": "https://example.com/msrc/CVE-2099-2001",
  "Revisions": [{"Number": "1.0", "Date": "2026-01-14T08:00:00Z", "Description": "Information published."}]
}]`

	datasetSupersedence = `[
  {"KBID": "9000001", "Supersededby": {"KBIDs": ["9000002", "9000003"]}},
  {"KBID": "9000002", "Supersededby": {"KBIDs": ["9000003"]}}
]`
)
