package oval

import (
	"strings"
	"testing"
)

// The Ubuntu sample is oci.com.ubuntu.noble.cve.oval.xml, trimmed to three
// definitions (testdata/feeds/README.md).
const ubuntuURL = "https://security-metadata.canonical.com/oval/oci.com.ubuntu.noble.cve.oval.xml.bz2"

// TEST-009, Ubuntu: one root ubuntu/24.04, converted by the ported
// converter (owner decision O8): notFixedYet from a "might be affected"
// criterion, the fixed version from an "is affected and has been fixed" one.
func TestBuildUbuntu(t *testing.T) {
	roots, err := buildUbuntu("24.04", Fetched{Files: []fetchFile{sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].Family != "ubuntu" || roots[0].OSVersion != "24.04" {
		t.Fatalf("roots = %+v, want one ubuntu/24.04", summarize(roots))
	}
	var notFixed, fixed bool
	for _, d := range roots[0].Definitions {
		for _, p := range d.AffectedPacks {
			notFixed = notFixed || (p.NotFixedYet && p.Version == "")
			fixed = fixed || (!p.NotFixedYet && p.Version != "")
		}
	}
	if !notFixed || !fixed {
		t.Errorf("notFixedYet package found %v, fixed version found %v; want both", notFixed, fixed)
	}
	golden(t, "build/ubuntu", summarize(roots))
}

func TestBuildUbuntuBadTimestamp(t *testing.T) {
	f := withBody(t, sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL), "2026-11-25T18:15:05", "yesterday")
	_, err := buildUbuntu("24.04", Fetched{Files: []fetchFile{f}})
	if err == nil || !strings.Contains(err.Error(), "Failed to parse timestamp") {
		t.Fatalf("error = %v, want a timestamp parse error", err)
	}
}
