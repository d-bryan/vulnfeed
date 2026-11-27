package oval

import (
	"strings"
	"testing"

	"github.com/inconshreveable/log15"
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

// Spec oval-source, "Unrecognised Ubuntu phrases are counted": the scenario
// "Unknown phrase" (design D8, TEST-009). A file with two unknown phrases
// logs one warning, not one per criterion, with the count and an example.
func TestBuildUbuntuLogsOnce(t *testing.T) {
	var warns []*log15.Record
	root := log15.Root()
	saved := root.GetHandler()
	root.SetHandler(log15.FuncHandler(func(r *log15.Record) error {
		if r.Msg == "Failed to detect patch status." {
			warns = append(warns, r)
		}
		return nil
	}))
	t.Cleanup(func() { root.SetHandler(saved) })

	const novel = "source package in noble, is in a state nobody has seen."
	f := sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)
	f = withBody(t, f, "gcc-arm-none-eabi source package in noble, might be affected and may need fixing.", "gcc-arm-none-eabi "+novel)
	f = withBody(t, f, "gcc-h8300-hms source package in noble, might be affected and may need fixing.", "gcc-h8300-hms "+novel)
	if _, err := buildUbuntu("24.04", Fetched{Files: []fetchFile{f}}); err != nil {
		t.Fatal(err)
	}

	if len(warns) != 1 {
		t.Fatalf("%d warnings, want 1 for the file", len(warns))
	}
	ctx := map[any]any{}
	for i := 0; i+1 < len(warns[0].Ctx); i += 2 {
		ctx[warns[0].Ctx[i]] = warns[0].Ctx[i+1]
	}
	if ctx["Count"] != 2 {
		t.Errorf("Count = %v, want 2", ctx["Count"])
	}
	if ex, _ := ctx["Examples"].(string); !strings.Contains(ex, "gcc-arm-none-eabi "+novel) {
		t.Errorf("Examples = %v, want one holding the unknown phrase", ctx["Examples"])
	}
	if ctx["File"] != "oci.com.ubuntu.noble.cve.oval.xml.bz2" {
		t.Errorf("File = %v, want the feed file's name", ctx["File"])
	}
}
