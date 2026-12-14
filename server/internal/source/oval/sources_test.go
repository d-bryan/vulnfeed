package oval

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// sourceCase is one family and release the capture tests run on. files
// builds a fresh Fetched on every call: buildSUSE clears the Bodys of the
// slice it is given, so a Fetched must never be shared between a capture and
// a build.
type sourceCase struct {
	name   string
	family string
	rel    string
	files  func(t *testing.T) Fetched
}

func sourceCases() []sourceCase {
	return []sourceCase{
		{"debian", "debian", "12", func(t *testing.T) Fetched {
			return Fetched{Files: []fetchFile{sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)}}
		}},
		{"ubuntu", "ubuntu", "24.04", func(t *testing.T) Fetched {
			return Fetched{Files: []fetchFile{sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)}}
		}},
		{"redhat", "redhat", "9", redhatSamples},
		{"oracle-9", "oracle", "9", oracleSamples},
		{"oracle-10", "oracle", "10", oracleSamples},
		{"sles-15", "suse-enterprise-server", "15", slesSamples},
		{"leap-16.0", "opensuse-leap", "16.0", func(t *testing.T) Fetched {
			return Fetched{Files: []fetchFile{sample(t, "suse/opensuse.leap.16.0.xml", "16.0", leapURL)}}
		}},
	}
}

var (
	// startTag matches the start tag of a definition element, with or
	// without a namespace prefix, and not extend_definition.
	startTag = regexp.MustCompile(`<(?:[A-Za-z0-9_.-]+:)?definition[\s>/]`)
	endTag   = regexp.MustCompile(`</(?:[A-Za-z0-9_.-]+:)?definition>$|/>$`)
)

// scanAll collects what scanDefinitions yields, copying each raw (the slice
// is valid only during the callback).
func scanAll(t *testing.T, body []byte) (ids []string, raws [][]byte) {
	t.Helper()
	err := scanDefinitions(body, func(id string, raw []byte) error {
		ids = append(ids, id)
		raws = append(raws, bytes.Clone(raw))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return ids, raws
}

// Every sample file: each raw is one whole definition element as it stands
// in the file, and the count matches an independent count of start tags.
func TestScanDefinitionsExactBytes(t *testing.T) {
	for _, c := range sourceCases() {
		for _, file := range c.files(t).Files {
			ids, raws := scanAll(t, file.Body)
			if want := len(startTag.FindAll(file.Body, -1)); len(ids) != want || want == 0 {
				t.Errorf("%s %s: %d definitions, want %d", c.name, file.URL, len(ids), want)
			}
			for i, raw := range raws {
				if !startTag.Match(raw[:min(len(raw), 64)]) || raw[0] != '<' || !endTag.Match(raw) {
					t.Errorf("%s %s: raw does not start and end as a definition element", c.name, ids[i])
				}
				if !bytes.Contains(file.Body, raw) {
					t.Errorf("%s %s: raw is not a verbatim slice of the file", c.name, ids[i])
				}
				if !bytes.Contains(raw, []byte(`id="`+ids[i]+`"`)) && !bytes.Contains(raw, []byte(`id='`+ids[i]+`'`)) {
					t.Errorf("%s %s: raw does not carry its id", c.name, ids[i])
				}
				// The criteria tree keeps its references to tests.
				if bytes.Contains(raw, []byte("<criterion")) && !bytes.Contains(raw, []byte("test_ref=")) {
					t.Errorf("%s %s: criterion without test_ref", c.name, ids[i])
				}
				// Nothing of a neighbouring definition leaks in.
				if n := len(startTag.FindAll(raw, -1)); n != 1 {
					t.Errorf("%s %s: raw holds %d definition start tags", c.name, ids[i], n)
				}
			}
		}
	}
}

// The real samples hold no comments or prefixes (their trimming tool drops
// them), so a synthetic document pins what must survive: prefixes, comments,
// whitespace, quote styles, ">" inside an attribute, a self-closing element
// and CDATA.
func TestScanDefinitionsKeepsEverythingInside(t *testing.T) {
	defA := "<o:definition id=\"a\" note=\">\">\n    <!-- inside -->\n    <o:criteria  operator = \"OR\"><o:criterion test_ref='t1' comment=\"c\" /></o:criteria>\n    <o:description><![CDATA[a < b & c]]></o:description>\n  </o:definition>"
	defB := `<o:definition id='b'/>`
	doc := "<?xml version=\"1.0\"?>\n<o:oval_definitions xmlns:o=\"urn:x\">\n <o:definitions>\n  <!-- before -->\n  " +
		defA + "\n  " + defB + "\n  <!-- after -->\n </o:definitions>\n</o:oval_definitions>\n"
	ids, raws := scanAll(t, []byte(doc))
	if !slices.Equal(ids, []string{"a", "b"}) {
		t.Fatalf("ids = %v", ids)
	}
	if string(raws[0]) != defA || string(raws[1]) != defB {
		t.Errorf("raws = %q, want %q and %q", raws, defA, defB)
	}
}

func TestScanDefinitionsIgnoresNested(t *testing.T) {
	doc := `<oval_definitions><generator/>
<definitions>
  <definition id="a"><criteria><extend_definition definition_ref="x"/><definition id="inner"/></criteria></definition>
</definitions>
<foo><definition id="under-foo"/></foo>
<foo><definitions><definition id="under-foo-definitions"/></definitions></foo>
<definitions><definition id="b" class="vulnerability"/></definitions>
</oval_definitions>`
	ids, _ := scanAll(t, []byte(doc))
	// The rule is about the parent's name, not the depth, so a definition
	// under a definitions element anywhere counts; the one nested in a
	// definition does not, because the scan skips its parent whole.
	if want := []string{"a", "under-foo-definitions", "b"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestScanDefinitionsMissingID(t *testing.T) {
	err := scanDefinitions([]byte(`<r><definitions><definition class="x"/></definitions></r>`), func(string, []byte) error { return nil })
	if !errors.Is(err, errNoSource) {
		t.Errorf("err = %v, want errNoSource", err)
	}
}

func TestScanDefinitionsStopsOnYieldError(t *testing.T) {
	want := errors.New("stop")
	calls := 0
	err := scanDefinitions([]byte(`<r><definitions><definition id="a"/><definition id="b"/></definitions></r>`),
		func(string, []byte) error { calls++; return want })
	if !errors.Is(err, want) || calls != 1 {
		t.Errorf("err = %v after %d calls, want %v after 1", err, calls, want)
	}
}

// An ID present in the v2 and the v1 sample: the capture is the v2 file's,
// the order upstream's ConvertToModel keeps the first in (redhatFiles order,
// not the order the fetcher returned the files in).
func TestCaptureSourcesRedHatOrder(t *testing.T) {
	fetched := redhatSamples(t) // v1 first, v2 second, as upstream's fetcher returns them
	recs, err := captureSources(familyByName("redhat"), "9", redhatSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	var v2Raw, v1Raw []byte
	for _, file := range fetched.Files {
		err := scanDefinitions(file.Body, func(id string, raw []byte) error {
			switch {
			case id != sharedRHSA:
			case file.URL == redhatV2URL:
				v2Raw = bytes.Clone(raw)
			default:
				v1Raw = bytes.Clone(raw)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if v2Raw == nil || v1Raw == nil || bytes.Equal(v1Raw, v2Raw) {
		t.Fatal("the fixtures must hold the shared RHSA in two different forms")
	}
	got, err := store.Decompress(recs[sharedRHSA].zstd)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, v2Raw) {
		t.Errorf("captured the v1 definition, want the v2 one")
	}
	if recs["oval:com.redhat.rhba:def:20225749"].zstd == nil {
		t.Error("the v1-only definition has no record")
	}
}

// Upstream's ConvertToModel skips the unaffected definitions, so no record is
// kept for them.
func TestCaptureSourcesRedHatSkipsUnaffected(t *testing.T) {
	recs, err := captureSources(familyByName("redhat"), "9", redhatSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) == 0 {
		t.Fatal("no records")
	}
	for id := range recs {
		if strings.HasPrefix(id, "oval:com.redhat.unaffected:def:") {
			t.Errorf("record for skipped %s", id)
		}
	}
}

// A file the Red Hat build does not read has no record either.
func TestCaptureSourcesRedHatIgnoresUnlistedFile(t *testing.T) {
	fetched := redhatSamples(t)
	fetched.Files[0].URL = "https://example.invalid/other-file.xml"
	recs, err := captureSources(familyByName("redhat"), "9", fetched)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := recs["oval:com.redhat.rhba:def:20225749"]; ok {
		t.Error("a file outside redhatFiles was captured")
	}
}

func TestRedHatFiles(t *testing.T) {
	want := []string{
		"rhel-9-including-unpatched.oval.xml.bz2",
		"rhel-9-extras-including-unpatched.oval.xml.bz2",
		"rhel-9-supplementary.oval.xml.bz2",
		"rhel-9-els.oval.xml.bz2",
		"com.redhat.rhsa-RHEL9.xml",
		"com.redhat.rhsa-RHEL9-ELS.xml",
	}
	if got := redhatFiles("9"); !slices.Equal(got, want) {
		t.Errorf("redhatFiles(9) = %v, want %v", got, want)
	}
}

// Every definition a build returns has a record whose hash matches its
// decompressed bytes, and whose bytes are a slice of a published file. The
// capture runs on its own Fetched, before the build, as load must.
func TestCaptureSourcesCoverBuild(t *testing.T) {
	for _, c := range sourceCases() {
		t.Run(c.name, func(t *testing.T) {
			f := familyByName(c.family)
			if f == nil {
				t.Fatalf("no family %q", c.family)
			}
			recs, err := captureSources(f, c.rel, c.files(t))
			if err != nil {
				t.Fatal(err)
			}
			roots, err := f.build(c.rel, c.files(t))
			if err != nil {
				t.Fatal(err)
			}
			var bodies [][]byte
			for _, file := range c.files(t).Files {
				bodies = append(bodies, file.Body)
			}
			n := 0
			for _, root := range roots {
				for _, d := range root.Definitions {
					n++
					rec, ok := recs[d.DefinitionID]
					if !ok {
						t.Errorf("%s/%s: no record for %s", root.Family, root.OSVersion, d.DefinitionID)
						continue
					}
					raw, err := store.Decompress(rec.zstd)
					if err != nil {
						t.Fatal(err)
					}
					sum := sha256.Sum256(raw)
					if hex.EncodeToString(sum[:]) != rec.sha256 {
						t.Errorf("%s: sha256 %s does not match the decompressed bytes", d.DefinitionID, rec.sha256)
					}
					if !slices.ContainsFunc(bodies, func(b []byte) bool { return bytes.Contains(b, raw) }) {
						t.Errorf("%s: record is not a slice of any published file", d.DefinitionID)
					}
				}
			}
			if n == 0 {
				t.Fatal("the build returned no definitions; the test proves nothing")
			}
		})
	}
}

// A record holds its compressed bytes only. zstd's EncodeAll gives a small
// input a buffer as large as the input itself, so an uncopied record would
// keep the definition's full size alive: on the real Oracle file (279 MB,
// 11,260 definitions) that was 457 MB of heap for 21.6 MB of records.
func TestCaptureSourcesRecordsAreCompact(t *testing.T) {
	for _, c := range sourceCases() {
		recs, err := captureSources(familyByName(c.family), c.rel, c.files(t))
		if err != nil {
			t.Fatal(err)
		}
		var length, capacity int
		for _, r := range recs {
			length += len(r.zstd)
			capacity += cap(r.zstd)
		}
		if capacity > length+length/4+64*len(recs) {
			t.Errorf("%s: records hold %d bytes of capacity for %d bytes of data", c.name, capacity, length)
		}
	}
}

// A capture reads the bodies and leaves them alone.
func TestCaptureSourcesKeepsBodies(t *testing.T) {
	for _, c := range sourceCases() {
		fetched := c.files(t)
		before := make([][]byte, len(fetched.Files))
		for i, file := range fetched.Files {
			before[i] = bytes.Clone(file.Body)
		}
		if _, err := captureSources(familyByName(c.family), c.rel, fetched); err != nil {
			t.Fatal(err)
		}
		for i, file := range fetched.Files {
			if !bytes.Equal(file.Body, before[i]) {
				t.Errorf("%s: capture changed Files[%d].Body", c.name, i)
			}
		}
	}
}

// buildSUSE clears the bodies of the Fetched it is given, so a capture after
// it would see nothing. It must fail rather than return an empty map.
func TestCaptureSourcesAfterSUSEBuildFails(t *testing.T) {
	f := familyByName("suse-enterprise-server")
	fetched := slesSamples(t)
	if _, err := f.build("15", fetched); err != nil {
		t.Fatal(err)
	}
	recs, err := captureSources(f, "15", fetched)
	if err == nil || !strings.Contains(err.Error(), slesURL) {
		t.Errorf("recs = %v, err = %v, want an error naming %s", recs, err, slesURL)
	}
}

func TestCaptureSourcesNone(t *testing.T) {
	for _, name := range []string{"alpine", "amazon", "fedora"} {
		fetched := Fetched{Files: []fetchFile{{URL: "https://example.invalid/x", Body: []byte("not xml")}}}
		recs, err := captureSources(familyByName(name), "1", fetched)
		if recs != nil || err != nil {
			t.Errorf("%s: recs = %v, err = %v, want nil, nil", name, recs, err)
		}
	}
}

func TestCaptureSourcesBadXML(t *testing.T) {
	for _, c := range sourceCases() {
		fetched := c.files(t)
		file := &fetched.Files[len(fetched.Files)-1]
		// Cut inside the last definition's closing tag.
		i := bytes.LastIndex(file.Body, []byte("</definition>"))
		if i < 0 {
			t.Fatalf("%s: no definition end tag to cut at", c.name)
		}
		file.Body = file.Body[:i+4]
		recs, err := captureSources(familyByName(c.family), c.rel, fetched)
		if err == nil || !strings.Contains(err.Error(), file.URL) {
			t.Errorf("%s: %d records, err = %v, want an error naming %s", c.name, len(recs), err, file.URL)
		}
	}
}

// An ID repeated across the files of a non-Red Hat family: Files order, first
// wins, as the converters keep it.
func TestCaptureSourcesFirstIDWins(t *testing.T) {
	a := fetchFile{URL: "https://example.invalid/a.xml", Body: []byte(`<r><definitions><definition id="x"><a/></definition></definitions></r>`)}
	b := fetchFile{URL: "https://example.invalid/b.xml", Body: []byte(`<r><definitions><definition id="x"><b/></definition><definition id="y"/></definitions></r>`)}
	recs, err := captureSources(familyByName("debian"), "12", Fetched{Files: []fetchFile{a, b}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := store.Decompress(recs["x"].zstd)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `<definition id="x"><a/></definition>` || len(recs) != 2 {
		t.Errorf("x = %q, %d records", raw, len(recs))
	}
}

// Upstream's Red Hat converter drops a "** REJECT **" copy before its
// first-wins check, so a REJECT copy seen first must not shadow a valid one
// in a later file.
func TestCaptureSourcesRedHatRejectDoesNotShadow(t *testing.T) {
	const valid = `<definition id="x"><metadata><description>fine</description></metadata><criteria/></definition>`
	const rejected = `<definition id="x"><metadata><description>** REJECT ** do not use</description></metadata></definition>`
	const onlyRejected = `<definition id="y"><metadata><title>t</title><description>** REJECT **</description></metadata></definition>`
	wrap := func(defs string) []byte {
		return []byte(`<oval_definitions><definitions>` + defs + `</definitions></oval_definitions>`)
	}
	fetched := Fetched{Files: []fetchFile{
		// The fetcher's order (v1 first) differs from redhatFiles order, so the
		// REJECT copy in the v2 file is read first.
		{URL: "https://example.invalid/com.redhat.rhsa-RHEL9.xml", Body: wrap(valid)},
		{URL: "https://example.invalid/rhel-9-including-unpatched.oval.xml.bz2", Body: wrap(rejected + onlyRejected)},
	}}
	recs, err := captureSources(familyByName("redhat"), "9", fetched)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := store.Decompress(recs["x"].zstd)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != valid {
		t.Errorf("x = %q, want the second copy %q", raw, valid)
	}
	if _, ok := recs["y"]; ok {
		t.Error("a definition whose only copy is REJECT has a record")
	}
}

// The REJECT rule is Red Hat's; another family keeps the text as it is.
func TestCaptureSourcesRejectOnlyForRedHat(t *testing.T) {
	body := []byte(`<r><definitions><definition id="x"><metadata><description>** REJECT **</description></metadata></definition></definitions></r>`)
	recs, err := captureSources(familyByName("debian"), "12", Fetched{Files: []fetchFile{{URL: "https://example.invalid/d.xml", Body: body}}})
	if err != nil || recs["x"].zstd == nil {
		t.Errorf("recs = %v, err = %v, want a record for x", recs, err)
	}
}

// What cannot be captured as published is errNoSource, which the caller turns
// into a NULL source; malformed XML and an empty body stay errors.
func TestCaptureSourcesErrorKinds(t *testing.T) {
	const url = "https://example.invalid/d.xml"
	tests := []struct {
		name      string
		family    string
		body      string
		wantNoSrc bool // the error satisfies errors.Is(err, errNoSource)
		wantErr   bool
	}{
		{"declared ISO-8859-1", "debian", `<?xml version="1.0" encoding="ISO-8859-1"?><r><definitions><definition id="x"/></definitions></r>`, true, true},
		{"declared UTF-8 in lower case", "debian", `<?xml version="1.0" encoding="utf-8"?><r><definitions><definition id="x"/></definitions></r>`, false, false},
		{"definition without id", "ubuntu", `<r><definitions><definition id="a"/><definition class="c"/></definitions></r>`, true, true},
		{"empty id", "oracle", `<r><definitions><definition id=""/></definitions></r>`, true, true},
		{"malformed", "debian", `<r><definitions><definition id="a"></definitions></r>`, false, true},
		{"empty body", "debian", ``, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recs, err := captureSources(familyByName(tt.family), "1", Fetched{Files: []fetchFile{{URL: url, Body: []byte(tt.body)}}})
			if got := errors.Is(err, errNoSource); got != tt.wantNoSrc {
				t.Errorf("errors.Is(%v, errNoSource) = %v, want %v", err, got, tt.wantNoSrc)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error: %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if recs["x"].zstd == nil {
					t.Errorf("recs = %v, want a record for x", recs)
				}
				return
			}
			if recs != nil {
				t.Errorf("recs = %v, want nil on error", recs)
			}
			if tt.wantNoSrc && !strings.Contains(err.Error(), url) {
				t.Errorf("err = %v, want one naming %s", err, url)
			}
		})
	}
}
