package oval

import (
	"strings"
	"testing"
)

// The Debian sample is oval-definitions-bookworm.xml, trimmed to five
// definitions (testdata/feeds/README.md).
const debianURL = "https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2"

// TEST-009, Debian: one root debian/12; a definition with a DSA; a package
// whose fixed version is "0" dropped (upstream: "notyetfixed or erroneous").
func TestBuildDebian(t *testing.T) {
	roots, err := buildDebian("12", Fetched{Files: []fetchFile{sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].Family != "debian" || roots[0].OSVersion != "12" {
		t.Fatalf("roots = %+v, want one debian/12", summarize(roots))
	}
	var dsa, dropped bool
	for _, d := range roots[0].Definitions {
		if d.Debian != nil && d.Debian.DSA != "" {
			dsa = true
		}
		if strings.HasPrefix(d.Title, "CVE-2001-1534 ") {
			dropped = len(d.AffectedPacks) == 0
		}
	}
	if !dsa {
		t.Error("no definition carries a DSA")
	}
	if !dropped {
		t.Error("CVE-2001-1534's apache2 package (fixed in \"0\") was not dropped")
	}
	golden(t, "build/debian", summarize(roots))
}

func TestBuildDebianBadTimestamp(t *testing.T) {
	f := withBody(t, sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL), "2026-11-26T07:25:49.188-04:00", "yesterday")
	_, err := buildDebian("12", Fetched{Files: []fetchFile{f}})
	if err == nil || !strings.Contains(err.Error(), "Failed to parse timestamp") {
		t.Fatalf("error = %v, want a timestamp parse error", err)
	}
}
