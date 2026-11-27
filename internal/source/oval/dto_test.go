package oval

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/vulsio/goval-dictionary/models"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

// Hand-built definitions, one per family, shaped as each family's build
// stores them (design D10). Together they set every mapped field.
var dtoFixtures = map[string]models.Definition{
	"debian": {
		DefinitionID: "oval:org.debian:def:308403140093947596691164943818862535379",
		Title:        "CVE-2006-10003 libxml-parser-perl",
		Description:  "security update",
		Advisory: models.Advisory{
			Cves:    []models.Cve{{CveID: "CVE-2006-10003", Href: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2006-10003"}},
			Issued:  placeholderDate,
			Updated: placeholderDate,
		},
		Debian:        &models.Debian{DSA: "DSA-6182", MoreInfo: "no info", Date: day("2026-03-20")},
		AffectedPacks: []models.Package{{Name: "libxml-parser-perl", Version: "2.46-4+deb12u1"}},
		References:    []models.Reference{{Source: "CVE", RefID: "CVE-2006-10003", RefURL: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2006-10003"}},
	},
	"ubuntu": {
		DefinitionID: "oval:com.ubuntu.noble:def:200224390000000",
		Title:        "CVE-2002-2439 on Ubuntu 24.04 LTS (noble) - low",
		Description:  "operator new[] sometimes returns pointers to heap blocks which are too small.",
		Advisory: models.Advisory{
			Severity: "Low",
			Cves:     []models.Cve{{CveID: "CVE-2002-2439", Href: "https://www.cve.org/CVERecord?id=CVE-2002-2439"}},
			Issued:   day("2019-10-23"),
			Updated:  day("2019-10-23"),
		},
		AffectedPacks: []models.Package{{Name: "gcc-mingw-w64", NotFixedYet: true}},
		References: []models.Reference{
			{Source: "CVE", RefID: "CVE-2002-2439", RefURL: "https://www.cve.org/CVERecord?id=CVE-2002-2439"},
			{Source: "Ref", RefURL: "https://ubuntu.com/security/CVE-2002-2439"},
		},
	},
	"alpine": {
		DefinitionID: "def-main-v3.24-CVE-2026-48092",
		Title:        "CVE-2026-48092",
		Advisory: models.Advisory{
			Cves:    []models.Cve{{CveID: "CVE-2026-48092", Href: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2026-48092"}},
			Issued:  placeholderDate,
			Updated: placeholderDate,
		},
		AffectedPacks: []models.Package{{Name: "7zip", Version: "26.01-r0"}},
		References:    []models.Reference{{Source: "CVE", RefID: "CVE-2026-48092", RefURL: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2026-48092"}},
	},
	"redhat": {
		DefinitionID: "oval:com.redhat.cve:def:20052541",
		Title:        "tar: does not properly warn the user when extracting setuid or setgid files (moderate)",
		Description:  "Tar 1.15.1 does not properly warn the user when extracting setuid or setgid files.",
		Advisory: models.Advisory{
			Severity: "Moderate",
			Cves: []models.Cve{{
				CveID: "CVE-2005-2541", Cvss3: "7.0/CVSS:3.1/AV:L/AC:H/PR:L/UI:N/S:U/C:H/I:H/A:H", Cvss2: "10.0/AV:N/AC:L/Au:N/C:C/I:C/A:C",
				Cwe: "CWE-732", Impact: "moderate", Href: "https://access.redhat.com/security/cve/CVE-2005-2541", Public: "20050810",
			}},
			Bugzillas:          []models.Bugzilla{{BugzillaID: "2208447", URL: "https://bugzilla.redhat.com/2208447", Title: "CVE-2005-2541 tar: does not properly warn the user"}},
			AffectedResolution: []models.Resolution{{State: "Will not fix", Components: []models.Component{{Component: "tar"}}}},
			AffectedCPEList:    []models.Cpe{{Cpe: "cpe:/o:redhat:enterprise_linux:9"}},
			Issued:             placeholderDate,
			Updated:            day("2026-03-16"),
		},
		AffectedPacks: []models.Package{{Name: "tar", NotFixedYet: true}, {Name: "nodejs", Version: "1:20.11.1-1.module+el9.3.0+21304+5a44a1e8", ModularityLabel: "nodejs:20"}},
		References:    []models.Reference{{Source: "RHSA", RefID: "RHSA-2022:1728", RefURL: "https://access.redhat.com/errata/RHSA-2022:1728"}},
	},
	"oracle": {
		DefinitionID: "oval:com.oracle.elsa:def:20257043",
		Title:        "ELSA-2025-7043:  microcode_ctl security update (MODERATE)",
		Description:  "[4:20250211-1.0.1]",
		Advisory: models.Advisory{
			Severity: "MODERATE",
			Cves:     []models.Cve{{CveID: "CVE-2024-28047", Href: "https://linux.oracle.com/cve/CVE-2024-28047.html"}},
			Issued:   placeholderDate,
			Updated:  placeholderDate,
		},
		AffectedPacks: []models.Package{{Name: "microcode_ctl", Version: "4:20250211-1.0.1.el9_6", Arch: "x86_64"}},
		References:    []models.Reference{{Source: "elsa", RefID: "ELSA-2025-7043", RefURL: "https://linux.oracle.com/errata/ELSA-2025-7043.html"}},
	},
	"amazon": {
		DefinitionID: "def-ALAS2NGINX1-2023-002",
		Title:        "ALAS2NGINX1-2023-002",
		Description:  "Package updates are available for Amazon Linux 2 that fix the following vulnerabilities.",
		Advisory: models.Advisory{
			Severity:           "medium",
			Cves:               []models.Cve{{CveID: "CVE-2021-3618"}},
			AffectedRepository: "amzn2extra-nginx1",
			Issued:             day("2023-08-07"),
			Updated:            day("2023-09-25"),
		},
		AffectedPacks: []models.Package{{Name: "nginx", Version: "1:1.20.0-2.amzn2.0.4", Arch: "aarch64"}, {Name: "nginx", Version: "1:1.20.0-2.amzn2.0.4", Arch: "x86_64"}},
		References:    []models.Reference{{Source: "cve", RefID: "CVE-2021-3618", RefURL: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2021-3618"}},
	},
	"fedora": {
		DefinitionID: "FEDORA-2026-9ff6e78b75",
		Title:        "asahi-installer-0.7.9-12.fc45",
		Description:  "Update to fix CVEs in vendored Python.",
		Advisory: models.Advisory{
			Severity:  "Moderate",
			Cves:      []models.Cve{{CveID: "CVE-2026-2297"}},
			Bugzillas: []models.Bugzilla{{BugzillaID: "2444701", URL: "https://bugzilla.redhat.com/show_bug.cgi?id=2444701", Title: "CVE-2026-2297 asahi-installer: CPython: Logging Bypass [fedora-all]"}},
			Issued:    day("2026-11-04"),
			Updated:   day("2026-11-13"),
		},
		AffectedPacks: []models.Package{{Name: "asahi-installer", Version: "0.7.9-12.fc45", Arch: "noarch"}},
		References:    []models.Reference{},
	},
	"suse-enterprise-server": {
		DefinitionID: "oval:org.opensuse.security:def:20153644",
		Title:        "CVE-2015-3644",
		Description:  "stunnel 5.00 through 5.13, when using the redirect option, does not redirect client connections.",
		Advisory: models.Advisory{
			Severity:        "Moderate",
			Cves:            []models.Cve{{CveID: "CVE-2015-3644", Cvss3: "5.3/CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:L/A:N", Impact: "moderate", Href: "https://www.suse.com/security/cve/CVE-2015-3644/"}},
			Bugzillas:       []models.Bugzilla{{URL: "https://bugzilla.suse.com/931517", Title: "VUL-0: CVE-2015-3644: stunnel"}},
			AffectedCPEList: []models.Cpe{{Cpe: "cpe:/o:suse:sles:15:sp7"}},
			Issued:          placeholderDate,
			Updated:         placeholderDate,
		},
		AffectedPacks: []models.Package{{Name: "stunnel", Version: "0:5.62-150000.3.6.1"}},
		References:    []models.Reference{{Source: "SUSE CVE", RefID: "CVE-2015-3644", RefURL: "https://www.suse.com/security/cve/CVE-2015-3644/"}},
	},
	// The first definition of the Leap 16.0 build
	// (testdata/build/opensuse-leap-16.0.golden.json), with its first
	// paragraph of description and fewer bugzillas and references. Leap
	// lists a CVE twice, with SUSE's and NVD's scores, and no CPEs.
	"opensuse-leap": {
		DefinitionID: "oval:org.opensuse.security:def:200610002",
		Title:        "CVE-2006-10002",
		Description:  "XML::Parser versions through 2.45 for Perl could overflow the pre-allocated buffer size cause a heap corruption (double free or corruption) and crashes.",
		Advisory: models.Advisory{
			Severity: "Important",
			Cves: []models.Cve{
				{CveID: "CVE-2006-10002", Cvss3: "8.6/CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:L/I:L/A:H", Impact: "high", Href: "https://www.suse.com/security/cve/CVE-2006-10002/"},
				{CveID: "CVE-2006-10002", Cvss3: "7.5/CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:H", Impact: "high", Href: "https://nvd.nist.gov/vuln/detail/CVE-2006-10002"},
			},
			Bugzillas: []models.Bugzilla{
				{URL: "https://bugzilla.suse.com/1259901", Title: "SUSE bug 1259901"},
				{URL: "https://bugzilla.suse.com/1262588", Title: "SUSE bug 1262588"},
			},
			AffectedCPEList: []models.Cpe{},
			Issued:          placeholderDate,
			Updated:         placeholderDate,
		},
		AffectedPacks: []models.Package{{Name: "perl-XML-Parser", Version: "0:2.470.0-160000.3.1"}},
		References: []models.Reference{
			{Source: "CVE", RefID: "Mitre CVE-2006-10002", RefURL: "https://cve.mitre.org/cgi-bin/cvename.cgi?name=CVE-2006-10002"},
			{Source: "SUSE CVE", RefID: "SUSE CVE-2006-10002", RefURL: "https://www.suse.com/security/cve/CVE-2006-10002"},
			{Source: "SUSE-SU", RefID: "SUSE-SU-2026:1152-1", RefURL: "https://lists.suse.com/pipermail/sle-updates/2026-March/045201.html"},
		},
	},
}

// TEST-008, OVAL (design D10): each family's fixture maps to its golden
// JSON; only Debian's carries "debian" (spec oval-source, "OVAL definition
// fields": scenarios "Golden output" and "Debian record").
func TestOvalGolden(t *testing.T) {
	// One fixture per family the module knows, no more and no fewer
	// (CR-056; strengthen-test-suite design D7).
	var names []string
	for _, f := range families {
		names = append(names, f.name)
	}
	if got := slices.Sorted(maps.Keys(dtoFixtures)); !slices.Equal(got, slices.Sorted(slices.Values(names))) {
		t.Errorf("dtoFixtures families = %v, want one per family: %v", got, names)
	}
	for name, def := range dtoFixtures {
		got := mapDefinition(&def)
		if (got.Debian != nil) != (name == "debian") {
			t.Errorf("%s: debian = %+v, want it on Debian definitions only", name, got.Debian)
		}
		golden(t, "dto-"+name, OvalDefinitions{Definitions: []OvalDefinition{got}})
	}
	golden(t, "dto-advisories", []OvalAdvisoryCves{
		{AdvisoryID: "DSA-5527", CveIDs: []string{"CVE-2014-1745"}},
		{AdvisoryID: "DSA-6182", CveIDs: []string{"CVE-2006-10002", "CVE-2006-10003"}},
	})
}

// Design D10: goval's zero and 1000-01-01 placeholder dates are absent;
// others are kept, in UTC.
func TestDatePlaceholdersOmitted(t *testing.T) {
	d := mapDefinition(&models.Definition{
		Advisory: models.Advisory{Issued: placeholderDate, Updated: time.Time{}},
		Debian:   &models.Debian{Date: placeholderDate},
	})
	if d.Advisory.Issued != nil || d.Advisory.Updated != nil || d.Debian.Date != nil {
		t.Errorf("placeholder dates kept: %+v, %+v", d.Advisory, d.Debian)
	}
	cet := time.FixedZone("CET", 3600)
	d = mapDefinition(&models.Definition{Advisory: models.Advisory{Issued: time.Date(2026, 3, 19, 13, 16, 0, 0, cet)}})
	if d.Advisory.Issued == nil || !d.Advisory.Issued.Equal(time.Date(2026, 3, 19, 12, 16, 0, 0, time.UTC)) || d.Advisory.Issued.Location() != time.UTC {
		t.Errorf("issued = %v, want 2026-03-19T12:16:00Z", d.Advisory.Issued)
	}
	if d.AffectedPackages == nil || d.References == nil || d.Advisory.Cves == nil || d.Advisory.AffectedCpes == nil {
		t.Error("an empty list maps to nil; want an empty array")
	}
}

// ovalLeafPaths lists every leaf field path of t as dotted Go field names,
// such as "Definitions.Advisory.Cves.CveID": struct fields are walked
// through pointers and slices; time.Time is a leaf.
func ovalLeafPaths(t reflect.Type) []string {
	timeType := reflect.TypeFor[time.Time]()
	var out []string
	var walk func(t reflect.Type, prefix string)
	walk = func(t reflect.Type, prefix string) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		for i := range t.NumField() {
			f := t.Field(i)
			ft := f.Type
			for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
				ft = ft.Elem()
			}
			// An embedded struct of an unexported type still promotes its
			// exported fields, so it is walked; other unexported fields
			// are skipped (CR-056).
			if !f.IsExported() && (!f.Anonymous || ft.Kind() != reflect.Struct) {
				continue
			}
			path := f.Name
			if prefix != "" {
				path = prefix + "." + f.Name
			}
			if ft.Kind() == reflect.Struct && ft != timeType {
				walk(ft, path)
				continue
			}
			out = append(out, path)
		}
	}
	walk(t, "")
	return out
}

// ovalNonZeroAt reports whether v has a non-zero value at path, looking
// through pointers and into every slice element.
func ovalNonZeroAt(v reflect.Value, path []string) bool {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice && len(path) > 0 {
		for i := range v.Len() {
			if ovalNonZeroAt(v.Index(i), path) {
				return true
			}
		}
		return false
	}
	if len(path) == 0 {
		return !v.IsZero()
	}
	return ovalNonZeroAt(v.FieldByName(path[0]), path[1:])
}

// definitionMapped is every Definition field the mapper reads.
var definitionMapped = []string{
	"DefinitionID", "Title", "Description",
	"Advisory.Severity",
	"Advisory.Cves.CveID", "Advisory.Cves.Cvss2", "Advisory.Cves.Cvss3", "Advisory.Cves.Cwe",
	"Advisory.Cves.Impact", "Advisory.Cves.Href", "Advisory.Cves.Public",
	"Advisory.Bugzillas.BugzillaID", "Advisory.Bugzillas.URL", "Advisory.Bugzillas.Title",
	"Advisory.AffectedResolution.State", "Advisory.AffectedResolution.Components.Component",
	"Advisory.AffectedCPEList.Cpe", "Advisory.AffectedRepository", "Advisory.Issued", "Advisory.Updated",
	"Debian.DSA", "Debian.MoreInfo", "Debian.Date",
	"AffectedPacks.Name", "AffectedPacks.Version", "AffectedPacks.Arch", "AffectedPacks.NotFixedYet", "AffectedPacks.ModularityLabel",
	"References.Source", "References.RefID", "References.RefURL",
}

// rootOmitted names every Root field not mapped, with the reason.
var rootOmitted = map[string]string{
	"ID":        "row ID",
	"Family":    "the path's {family} gives it",
	"OSVersion": "the path's {release} gives it",
	"Timestamp": "the load time, not data; the advisory cache stamps by it (design D9)",
}

// rowLinks are the row IDs and foreign keys goval keeps on every table:
// storage, not data (design D10, "Not exposed: row IDs").
var rowLinks = []string{
	"ID", "RootID", "Advisory.ID", "Advisory.DefinitionID",
	"Advisory.Cves.ID", "Advisory.Cves.AdvisoryID",
	"Advisory.Bugzillas.ID", "Advisory.Bugzillas.AdvisoryID",
	"Advisory.AffectedResolution.ID", "Advisory.AffectedResolution.AdvisoryID",
	"Advisory.AffectedResolution.Components.ID", "Advisory.AffectedResolution.Components.ResolutionID",
	"Advisory.AffectedCPEList.ID", "Advisory.AffectedCPEList.AdvisoryID",
	"Debian.ID", "Debian.DefinitionID",
	"AffectedPacks.ID", "AffectedPacks.DefinitionID",
	"References.ID", "References.DefinitionID",
}

// TestOvalFieldCoverage fails when goval's models (Root and the ten
// structs a Definition holds: Definition, Advisory, Cve, Bugzilla,
// Resolution, Component, Cpe, Package, Reference, Debian) gain or lose a
// field: every leaf is mapped or omitted with a reason, nothing listed is
// stale, and the fixtures set every mapped field (TEST-008; design D10).
func TestOvalFieldCoverage(t *testing.T) {
	omitted := maps.Clone(rootOmitted)
	for _, p := range rowLinks {
		omitted["Definitions."+p] = "row ID or row link (storage, not data)"
	}
	mapped := make([]string, len(definitionMapped))
	for i, p := range definitionMapped {
		mapped[i] = "Definitions." + p
	}

	leaves := ovalLeafPaths(reflect.TypeFor[models.Root]())
	for _, p := range leaves {
		if _, ok := omitted[p]; !slices.Contains(mapped, p) && !ok {
			t.Errorf("Root.%s is neither mapped nor omitted with a reason", p)
		}
	}
	for _, p := range mapped {
		if !slices.Contains(leaves, p) {
			t.Errorf("mapped path Root.%s no longer exists upstream", p)
		}
	}
	for p, why := range omitted {
		if !slices.Contains(leaves, p) {
			t.Errorf("omitted path Root.%s no longer exists upstream", p)
		}
		if strings.TrimSpace(why) == "" {
			t.Errorf("Root.%s is omitted without a reason", p)
		}
	}

	fixtures := make([]models.Definition, 0, len(dtoFixtures))
	for _, d := range dtoFixtures {
		fixtures = append(fixtures, d)
	}
	for _, p := range definitionMapped {
		if !ovalNonZeroAt(reflect.ValueOf(fixtures), strings.Split(p, ".")) {
			t.Errorf("no fixture sets mapped field %s", p)
		}
	}
}

// Design D10, task 8.1: every schema the OVAL types produce is named Oval…,
// so none can collide with another module's (internal/api rejects a
// duplicate when the whole API is built).
func TestSchemaNamesStartWithOval(t *testing.T) {
	reg := huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer)
	reg.Schema(reflect.TypeFor[OvalDefinitions](), true, "")
	reg.Schema(reflect.TypeFor[OvalAdvisoryCves](), true, "")
	names := slices.Sorted(maps.Keys(reg.Map()))
	if len(names) < 10 {
		t.Fatalf("registered %v, want every Oval type", names)
	}
	for _, n := range names {
		if !strings.HasPrefix(n, "Oval") {
			t.Errorf("schema %s does not start with Oval", n)
		}
	}
}

// The walker: an embedded struct of an unexported type is walked, since it
// promotes its exported fields; other unexported fields are skipped
// (CR-056).
func TestOvalLeafPaths(t *testing.T) {
	type hidden struct{ B string }
	type inner struct {
		A string
		c string //nolint:unused // proves unexported fields are skipped
	}
	type outer struct {
		ID int64
		hidden
		Items []inner
		Ptr   *inner
	}
	if got, want := ovalLeafPaths(reflect.TypeFor[outer]()), []string{"ID", "hidden.B", "Items.A", "Ptr.A"}; !slices.Equal(got, want) {
		t.Errorf("ovalLeafPaths = %v, want %v", got, want)
	}
}
