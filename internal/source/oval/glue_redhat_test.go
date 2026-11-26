package oval

import (
	"reflect"
	"strings"
	"testing"

	"github.com/vulsio/goval-dictionary/models"
)

// The Red Hat samples are RHEL 9's OVAL v2 file and the v1 archive's RHEL 9
// file, trimmed (testdata/feeds/README.md). Upstream's fetcher names a v1
// file by the archive URL plus the member name.
const (
	redhatV2URL = "https://access.redhat.com/security/data/oval/v2/RHEL9/rhel-9-including-unpatched.oval.xml.bz2"
	redhatV1URL = "https://access.redhat.com/security/data/archive/oval_v1_20230706.tar.gz/com.redhat.rhsa-RHEL9.xml"
)

// The RHSA both samples hold.
const sharedRHSA = "oval:com.redhat.rhsa:def:20221728"

func redhatSamples(t *testing.T) Fetched {
	t.Helper()
	// Upstream's fetcher returns v1 first, then v2; the build orders them.
	return Fetched{Files: []fetchFile{
		sample(t, "redhat/com.redhat.rhsa-RHEL9.xml", "9", redhatV1URL),
		sample(t, "redhat/rhel-9-including-unpatched.oval.xml", "9", redhatV2URL),
	}}
}

// TEST-009, Red Hat: one root redhat/9 from a v2 and a v1 file; the RHSA
// in both appears once, taken from v2 (upstream's file order); unaffected
// definitions are skipped.
func TestBuildRedHat(t *testing.T) {
	roots, err := buildRedHat("9", redhatSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].Family != "redhat" || roots[0].OSVersion != "9" {
		t.Fatalf("roots = %+v, want one redhat/9", summarize(roots))
	}
	ids := map[string]int{}
	for _, d := range roots[0].Definitions {
		ids[d.DefinitionID]++
		if strings.HasPrefix(d.DefinitionID, "oval:com.redhat.unaffected:def:") {
			t.Errorf("unaffected definition %s was kept", d.DefinitionID)
		}
	}
	if ids[sharedRHSA] != 1 {
		t.Errorf("%s appears %d times, want once", sharedRHSA, ids[sharedRHSA])
	}
	if ids["oval:com.redhat.rhba:def:20225749"] != 1 {
		t.Error("the v1-only definition is missing")
	}
	// The merged copy is the v2 one, built alone.
	f := redhatSamples(t)
	v1, err := buildRedHat("9", Fetched{Files: f.Files[:1]})
	if err != nil {
		t.Fatal(err)
	}
	v2, err := buildRedHat("9", Fetched{Files: f.Files[1:]})
	if err != nil {
		t.Fatal(err)
	}
	merged, fromV1, fromV2 := oneDef(roots, sharedRHSA), oneDef(v1, sharedRHSA), oneDef(v2, sharedRHSA)
	if !reflect.DeepEqual(merged, fromV2) {
		t.Errorf("%s is not the v2 copy:\n got %+v\nwant %+v", sharedRHSA, merged, fromV2)
	}
	if reflect.DeepEqual(fromV1, fromV2) {
		t.Logf("%s is the same in v1 and v2, so the file order is not observable here", sharedRHSA)
	}
	golden(t, "build/redhat", summarize(roots))
}

// oneDef is the summary of definition id in roots.
func oneDef(roots []models.Root, id string) defSummary {
	for _, r := range summarize(roots) {
		for _, d := range r.Definitions {
			if d.ID == id {
				return d
			}
		}
	}
	return defSummary{}
}

// Upstream skips a definition whose description says "** REJECT **". The
// current feeds write "[REJECTED CVE]" instead, which it keeps (see the
// golden), so the marker is put in for this test.
func TestBuildRedHatSkipsReject(t *testing.T) {
	f := redhatSamples(t)
	f.Files[1] = withBody(t, f.Files[1], "<description>DOCUMENTATION: [REJECTED CVE]", "<description>** REJECT ** DOCUMENTATION: [REJECTED CVE]")
	roots, err := buildRedHat("9", f)
	if err != nil {
		t.Fatal(err)
	}
	if findDef(roots[0].Definitions, "oval:com.redhat.cve:def:20179411") != nil {
		t.Error("a ** REJECT ** definition was kept")
	}
}

func TestBuildRedHatBadTimestamp(t *testing.T) {
	f := redhatSamples(t)
	f.Files[1] = withBody(t, f.Files[1], "2026-11-23T09:15:00", "yesterday")
	if _, err := buildRedHat("9", f); err == nil || !strings.Contains(err.Error(), "Failed to parse timestamp") {
		t.Fatalf("error = %v, want a timestamp parse error", err)
	}
}

func findDef(defs []models.Definition, id string) *models.Definition {
	for i := range defs {
		if defs[i].DefinitionID == id {
			return &defs[i]
		}
	}
	return nil
}
