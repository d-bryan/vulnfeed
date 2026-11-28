package oval

import (
	"slices"
	"strings"
	"testing"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
)

// The SUSE samples are SLES 15's and Leap 16.0's files, trimmed
// (testdata/feeds/README.md).
const (
	slesURL = "https://ftp.suse.com/pub/projects/security/oval/suse.linux.enterprise.server.15.xml.gz"
	leapURL = "https://ftp.suse.com/pub/projects/security/oval/opensuse.leap.16.0.xml.gz"
)

func slesSamples(t *testing.T) Fetched {
	t.Helper()
	return Fetched{Files: []fetchFile{sample(t, "suse/suse.linux.enterprise.server.15.xml", "15", slesURL)}}
}

// TEST-009, SUSE: a trimmed SLES 15 file yields roots 15, 15.6 and 15.7
// (one per service pack, in release order) under
// suse.linux.enterprise.server; a definition naming GA and SP7 lands in
// both. A Leap 16.0 file yields one root 16.0. SUSE's 1000-01-01 advisory
// dates stay in the model (the DTO drops them; design D10).
func TestBuildSUSE(t *testing.T) {
	roots, err := buildSUSE(ovalconfig.SUSEEnterpriseServer)("15", slesSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, r := range roots {
		rels = append(rels, r.OSVersion)
		if r.Family != ovalconfig.SUSEEnterpriseServer {
			t.Errorf("root %s family %q", r.OSVersion, r.Family)
		}
		for _, d := range r.Definitions {
			if !d.Advisory.Issued.Equal(time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC)) {
				t.Errorf("%s: issued %v, want upstream's 1000-01-01", d.DefinitionID, d.Advisory.Issued)
			}
		}
	}
	if !slices.Equal(rels, []string{"15", "15.6", "15.7"}) {
		t.Fatalf("roots %v, want [15 15.6 15.7] in that order", rels)
	}
	for _, r := range roots {
		if r.OSVersion != "15.6" && findDef(r.Definitions, "oval:org.opensuse.security:def:20121095") == nil {
			t.Errorf("the GA and SP7 definition is missing from root %s", r.OSVersion)
		}
	}
	golden(t, "build/suse-enterprise-server-15", summarize(roots))

	leap, err := buildSUSE(ovalconfig.OpenSUSELeap)("16.0", Fetched{Files: []fetchFile{sample(t, "suse/opensuse.leap.16.0.xml", "16.0", leapURL)}})
	if err != nil {
		t.Fatal(err)
	}
	if len(leap) != 1 || leap[0].Family != ovalconfig.OpenSUSELeap || leap[0].OSVersion != "16.0" {
		t.Fatalf("leap roots = %+v, want one opensuse.leap/16.0", summarize(leap))
	}
	golden(t, "build/opensuse-leap-16.0", summarize(leap))
}

// bound-ingest-memory D2: the SUSE build drops each file's raw XML once it
// is parsed, so the bytes are not live while the converter builds the roots,
// and builds the same roots as before (TEST-009's golden).
func TestBuildSUSEDropsBodies(t *testing.T) {
	f := slesSamples(t)
	roots, err := buildSUSE(ovalconfig.SUSEEnterpriseServer)("15", f)
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range f.Files {
		if r.Body != nil {
			t.Errorf("file %d (%s) still holds %d bytes of raw XML", i, r.URL, len(r.Body))
		}
	}
	golden(t, "build/suse-enterprise-server-15", summarize(roots))
}

func TestBuildSUSEBadTimestamp(t *testing.T) {
	f := slesSamples(t)
	f.Files[0] = withBody(t, f.Files[0], "2026-11-26T05:04:06", "yesterday")
	if _, err := buildSUSE(ovalconfig.SUSEEnterpriseServer)("15", f); err == nil || !strings.Contains(err.Error(), "Failed to parse timestamp") {
		t.Fatalf("error = %v, want a timestamp parse error", err)
	}
}

func TestCompareRelease(t *testing.T) {
	got := []string{"15.10", "15.2", "15", "15.1", "12.5", "16.0"}
	slices.SortFunc(got, compareRelease)
	if want := []string{"12.5", "15", "15.1", "15.2", "15.10", "16.0"}; !slices.Equal(got, want) {
		t.Errorf("sorted %v, want %v", got, want)
	}
}
