package oval

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/ubuntu"
)

// ubuntuSample decodes the noble sample, with each pair of strings in
// replace swapped in first.
func ubuntuSample(t *testing.T, replace ...string) *ubuntu.Root {
	t.Helper()
	body := string(sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL).Body)
	for i := 0; i+1 < len(replace); i += 2 {
		if !strings.Contains(body, replace[i]) {
			t.Fatalf("sample lacks %q", replace[i])
		}
		body = strings.ReplaceAll(body, replace[i], replace[i+1])
	}
	var root ubuntu.Root
	if err := xml.Unmarshal([]byte(body), &root); err != nil {
		t.Fatal(err)
	}
	return &root
}

func ubuntuDef(t *testing.T, defs []models.Definition, id string) models.Definition {
	t.Helper()
	d := findDef(defs, "oval:com.ubuntu.noble:def:"+id)
	if d == nil {
		t.Fatalf("no definition %s", id)
	}
	return *d
}

// Spec oval-source, "Ubuntu releases load the packages Canonical's feed
// names" (owner decision O8; design D15): scenarios "Fixed package" and
// "Package that might be affected"; public_date kept.
func TestUbuntuConvert(t *testing.T) {
	defs, _, err := ubuntuConvertToModel(ubuntuSample(t))
	if err != nil {
		t.Fatal(err)
	}

	fixed := ubuntuDef(t, defs, "2006100020000000")
	want := []models.Package{{Name: "libxml-parser-perl", Version: "2.47-1ubuntu0.24.04.1"}}
	if !reflect.DeepEqual(fixed.AffectedPacks, want) {
		t.Errorf("fixed package = %+v, want %+v", fixed.AffectedPacks, want)
	}
	if got := fixed.Advisory.Issued; !got.Equal(time.Date(2026, 3, 19, 12, 16, 0, 0, time.UTC)) {
		t.Errorf("issued = %v, want public_date 2026-03-19T12:16:00Z", got)
	}

	triage := ubuntuDef(t, defs, "200224390000000")
	var names []string
	for _, p := range triage.AffectedPacks {
		names = append(names, p.Name)
		if !p.NotFixedYet || p.Version != "" {
			t.Errorf("%s = %+v, want notFixedYet with no version", p.Name, p)
		}
	}
	if want := []string{"gcc-arm-none-eabi", "gcc-h8300-hms", "gcc-mingw-w64"}; !reflect.DeepEqual(names, want) {
		t.Errorf("might-be-affected packages = %v, want %v", names, want)
	}
}

// Spec oval-source, "Ubuntu releases load the packages Canonical's feed
// names": scenario "Older phrasing". The sample rewritten into goval's
// older phrases (and a date layout goval parses) converts exactly as goval's
// own converter converts it.
func TestUbuntuConvertOlderPhrasing(t *testing.T) {
	root := ubuntuSample(t,
		"is affected and has been fixed", "was vulnerable but has been fixed",
		"might be affected and may need fixing", "is affected and needs fixing",
		"2019-10-23T18:15:00Z", "2019-10-23 18:15:00",
		"2026-03-19T12:16:00Z", "2026-03-19 12:16:00",
	)
	// The third definition's date stays RFC 3339, which only the port reads;
	// drop it from the comparison.
	root.Definitions.Definitions = root.Definitions.Definitions[:2]

	ours, _, err := ubuntuConvertToModel(root)
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := ubuntu.ConvertToModel(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ours, theirs) {
		t.Errorf("older phrasing converts differently:\n ours   %+v\n theirs %+v", ours, theirs)
	}
	var pkgs int
	for _, d := range ours {
		pkgs += len(d.AffectedPacks)
	}
	if pkgs == 0 {
		t.Error("the rewritten sample yields no packages, so the comparison proves nothing")
	}
}

// An object whose comment names no package is skipped, where upstream
// panics (design D15).
func TestUbuntuConvertObjectWithoutPackage(t *testing.T) {
	root := ubuntuSample(t)
	root.Objects.Textfilecontent54Object[0].Comment = "kernel version"
	if _, _, err := ubuntuConvertToModel(root); err == nil || !strings.Contains(err.Error(), "Failed to find object ref") {
		t.Fatalf("error = %v, want upstream's missing object ref error", err)
	}
}

// Spec oval-source, "Unrecognised Ubuntu phrases are counted": scenario
// "Unknown phrase" (design D8). Two criteria with a phrase the converter does
// not know give no package; the others give theirs, and the tally holds the
// count and the phrase.
func TestUbuntuConvertUnknownPhrase(t *testing.T) {
	const novel = "source package in noble, is in a state nobody has seen."
	root := ubuntuSample(t,
		"gcc-arm-none-eabi source package in noble, might be affected and may need fixing.", "gcc-arm-none-eabi "+novel,
		"gcc-h8300-hms source package in noble, might be affected and may need fixing.", "gcc-h8300-hms "+novel,
	)
	defs, tally, err := ubuntuConvertToModel(root)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range ubuntuDef(t, defs, "200224390000000").AffectedPacks {
		names = append(names, p.Name)
	}
	if want := []string{"gcc-mingw-w64"}; !reflect.DeepEqual(names, want) {
		t.Errorf("packages of the first definition = %v, want %v", names, want)
	}
	if pk := ubuntuDef(t, defs, "2006100020000000").AffectedPacks; len(pk) != 1 {
		t.Errorf("the fixed definition lost its package: %+v", pk)
	}
	if tally.count != 2 {
		t.Errorf("tally count = %d, want 2", tally.count)
	}
	wantEx := []string{"gcc-arm-none-eabi " + novel, "gcc-h8300-hms " + novel}
	if !reflect.DeepEqual(tally.examples, wantEx) {
		t.Errorf("tally examples = %v, want %v", tally.examples, wantEx)
	}
}

// The tally keeps at most three distinct examples and counts every criterion.
func TestUbuntuTallyCapsExamples(t *testing.T) {
	root := ubuntuSample(t,
		"might be affected and may need fixing", "is in a state nobody has seen",
		"is affected and has been fixed", "is in another unseen state",
	)
	_, tally, err := ubuntuConvertToModel(root)
	if err != nil {
		t.Fatal(err)
	}
	if tally.count != 5 {
		t.Errorf("tally count = %d, want 5 (every criterion)", tally.count)
	}
	if len(tally.examples) != 3 {
		t.Errorf("tally examples = %v, want 3 distinct", tally.examples)
	}
	seen := map[string]bool{}
	for _, e := range tally.examples {
		if seen[e] {
			t.Errorf("example %q is repeated", e)
		}
		seen[e] = true
	}
}
