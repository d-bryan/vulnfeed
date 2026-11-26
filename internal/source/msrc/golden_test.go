package msrc

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// update rewrites the golden files instead of comparing against them:
//
//	go test ./internal/source/msrc -run Golden -update
var update = flag.Bool("update", false, "rewrite testdata/*.golden.json")

// golden compares v's JSON, as the API encodes it, with
// testdata/<name>.golden.json (TEST-008; design D11).
func golden(t *testing.T, name string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", name+".golden.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // G304: a test-chosen name under testdata/
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the golden file; run with -update after checking the change\n--- got ---\n%s", path, got)
	}
}

// Hand-built records (design D11: no real MSRC data is committed). Every
// upstream field the mapper reads is set somewhere, and they cover a
// product without a score set, a non-numeric KB article, both revision date
// forms, HTML in text, and a record with a null product list.
var (
	fixtureVulnerability = vulnmodel.Vulnerability{
		CVEID:         "CVE-2099-0001",
		Title:         "Example Remote Code Execution Vulnerability",
		Description:   "<p>An example description with <b>HTML</b>.</p>",
		FAQs:          []string{"<p>How could an attacker exploit this?</p>", "<p>Second FAQ.</p>"},
		Tag:           "Windows TCP/IP",
		CNA:           "Microsoft",
		ExploitStatus: "Publicly Disclosed:No;Exploited:No;Latest Software Release:Exploitation More Likely",
		Mitigation:    "<p>Disable the feature.</p>",
		Workaround:    "<p>Block the port.</p>",
		Products: []vulnmodel.Product{
			{
				ProductID: "12345",
				Name:      "Windows 11 Version 24H2 for x64-based Systems",
				Impact:    "Remote Code Execution",
				Severity:  "Critical",
				ScoreSet:  &vulnmodel.ScoreSet{BaseScore: "9.8", TemporalScore: "8.5", Vector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H/E:U/RL:O/RC:C"},
				KBs: []vulnmodel.KB{
					{
						Article:         "5000001",
						RestartRequired: "Yes",
						SubType:         "Security Update",
						FixedBuild:      "10.0.26100.1000",
						ArticleURL:      "https://support.example.com/help/5000001",
						DownloadURL:     "https://catalog.example.com/Search.aspx?q=KB5000001",
					},
					{Article: "Release Notes", ArticleURL: "https://example.com/release-notes"},
				},
			},
			{ProductID: "12346", Name: "Example Server 2099", Impact: "Remote Code Execution"},
		},
		URL:             "https://msrc.example.com/update-guide/vulnerability/CVE-2099-0001",
		Acknowledgments: []vulnmodel.Acknowledgment{{Name: "<a href=\"https://example.com\">Researcher</a>", URL: "https://example.com"}},
		Revisions: []vulnmodel.Revision{
			{Number: "1.0", Date: "2099-09-10T07:00:00", Description: "<p>Information published.</p>"},
			{Number: "1.1", Date: "2099-09-12T08:00:00Z", Description: "<p>Corrected a product.</p>"},
		},
	}
	// fixtureNoProducts has a null product list and nothing optional.
	fixtureNoProducts = vulnmodel.Vulnerability{CVEID: "CVE-2099-0002", Title: "Advisory without products"}
)

// Spec msrc-source, "MSRC records are returned as upstream states them":
// scenario "Golden mapping" (TEST-008, MSRC case).
func TestGoldenMsrcVulnerability(t *testing.T) {
	golden(t, "msrc-vulnerability", mapVulnerability(&fixtureVulnerability))
	golden(t, "msrc-vulnerability-no-products", mapVulnerability(&fixtureNoProducts))
}

// A supersedence chain: 4000001 is superseded directly by 4000002 and
// transitively by 4000003 (design D10).
func TestGoldenKbSupersedence(t *testing.T) {
	golden(t, "kb-supersedence", mapSupersedence("4000001", []string{"4000002", "4000003"}))
}

// Spec msrc-source, scenario "Strings kept": scores and dates stay strings.
func TestMapKeepsStrings(t *testing.T) {
	got := mapVulnerability(&fixtureVulnerability)
	if got.Products[0].ScoreSet == nil || got.Products[0].ScoreSet.BaseScore != "9.8" {
		t.Errorf("base score = %+v, want \"9.8\"", got.Products[0].ScoreSet)
	}
	if got.Revisions[0].Date != "2099-09-10T07:00:00" || got.Revisions[1].Date != "2099-09-12T08:00:00Z" {
		t.Errorf("revision dates = %q, %q; want them unchanged", got.Revisions[0].Date, got.Revisions[1].Date)
	}
	if got.Description != fixtureVulnerability.Description {
		t.Errorf("description changed: %q", got.Description)
	}
	if got.Products[1].ScoreSet != nil {
		t.Errorf("a product without a score set mapped to %+v", got.Products[1].ScoreSet)
	}
}
