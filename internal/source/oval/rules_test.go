package oval

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
)

// Owned-sqlite-storage phase 2, Task 8: the read and advisory rules of
// goval's RDBDriver are held to upstream by the hashes of the three methods
// rules.go restates.
func TestReadRulesMatchUpstream(t *testing.T) {
	checkPort(t, upstreamDecls(t, filepath.Join(upstreamDir(t), "db"), "rdb.go"), readRuleHashes, "rules.go", "readRuleHashes")
}

func pack(name, version, arch string, notFixed bool) models.Package {
	return models.Package{Name: name, Version: version, Arch: arch, NotFixedYet: notFixed}
}

func packNames(ps []models.Package) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Name)
	}
	return out
}

// applyReadRules restates the preloads of GetByPackName and GetByCveID:
// Debian's field only for debian, the arch filter only for the arch
// families, and Red Hat's major filter.
func TestApplyReadRules(t *testing.T) {
	packs := func() []models.Package {
		return []models.Package{
			pack("a", "1-1.el8", "x86_64", false),
			pack("b", "1-1.el9", "aarch64", false),
			pack("c", "", "x86_64", true),
			pack("d", "1", "", false),
		}
	}
	for _, tc := range []struct {
		name         string
		gfam, osVer  string
		arch         string
		debian       *models.Debian
		wantDebian   bool
		wantPackages []string
	}{
		{"debian keeps its field", ovalconfig.Debian, "12", "", &models.Debian{DSA: "DSA-1"}, true, []string{"a", "b", "c", "d"}},
		{"debian ignores arch", ovalconfig.Debian, "12", "x86_64", &models.Debian{DSA: "DSA-1"}, true, []string{"a", "b", "c", "d"}},
		{"ubuntu drops a Debian field", ovalconfig.Ubuntu, "24.04", "", &models.Debian{DSA: "DSA-1"}, false, []string{"a", "b", "c", "d"}},
		{"amazon arch keeps that arch", ovalconfig.Amazon, "2023", "x86_64", nil, false, []string{"a", "c"}},
		{"amazon without arch keeps all", ovalconfig.Amazon, "2023", "", nil, false, []string{"a", "b", "c", "d"}},
		{"oracle arch", ovalconfig.Oracle, "9", "aarch64", nil, false, []string{"b"}},
		{"fedora arch with no match", ovalconfig.Fedora, "45", "s390x", nil, false, []string{}},
		{"alpine ignores arch", ovalconfig.Alpine, "3.24", "x86_64", nil, false, []string{"a", "b", "c", "d"}},
		{"suse ignores arch", ovalconfig.SUSEEnterpriseServer, "15.7", "x86_64", nil, false, []string{"a", "b", "c", "d"}},
		{"redhat 9 drops the el8 pack, keeps NotFixedYet", ovalconfig.RedHat, "9", "", nil, false, []string{"b", "c"}},
		{"redhat uses the major of a dotted release", ovalconfig.RedHat, "8.4", "", nil, false, []string{"a", "c"}},
		{"redhat ignores arch", ovalconfig.RedHat, "9", "x86_64", nil, false, []string{"b", "c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := models.Definition{Debian: tc.debian, AffectedPacks: packs()}
			applyReadRules(tc.gfam, tc.osVer, tc.arch, &d)
			if (d.Debian != nil) != tc.wantDebian {
				t.Errorf("Debian = %+v, want kept: %v", d.Debian, tc.wantDebian)
			}
			if got := packNames(d.AffectedPacks); !slices.Equal(got, tc.wantPackages) {
				t.Errorf("packages = %v, want %v", got, tc.wantPackages)
			}
		})
	}
}

// adv builds a definition for TestAdvisoryRows.
func adv(id, title string, cves []string, refs []models.Reference, debian *models.Debian) models.Definition {
	d := models.Definition{DefinitionID: id, Title: title, References: refs, Debian: debian}
	for _, c := range cves {
		d.Advisory.Cves = append(d.Advisory.Cves, models.Cve{CveID: c})
	}
	return d
}

func ref(source, id, url string) models.Reference {
	return models.Reference{Source: source, RefID: id, RefURL: url}
}

// advisoryRows restates GetAdvisories' joins and per-family rules.
func TestAdvisoryRows(t *testing.T) {
	const usn = "https://ubuntu.com/security/notices/"
	for _, tc := range []struct {
		name string
		gfam string
		defs []models.Definition
		want map[string][]string
	}{
		{"debian: DSA keyed, empty DSA skipped", ovalconfig.Debian, []models.Definition{
			adv("d1", "", []string{"CVE-1", "CVE-2"}, nil, &models.Debian{DSA: "DSA-1"}),
			adv("d2", "", []string{"CVE-3"}, nil, &models.Debian{DSA: ""}),
			adv("d3", "", []string{"CVE-4"}, nil, nil),
			adv("d4", "", nil, nil, &models.Debian{DSA: "DSA-9"}),
		}, map[string][]string{"DSA-1": {"CVE-1", "CVE-2"}}},
		{"ubuntu: non-USN ref skipped, key trimmed", ovalconfig.Ubuntu, []models.Definition{
			adv("u1", "", []string{"CVE-1", "CVE-2"}, []models.Reference{
				ref("USN", "USN-1-1", usn+"USN-1-1"),
				ref("CVE", "CVE-1", "https://ubuntu.com/security/CVE-1"),
				ref("x", "y", "https://example.com/security/notices/USN-5"),
			}, nil),
			adv("u2", "", []string{"CVE-3"}, []models.Reference{ref("USN", "USN-2-1", usn+"USN-2-1"), ref("USN", "USN-1-1", usn+"USN-1-1")}, nil),
			adv("u3", "", nil, []models.Reference{ref("USN", "USN-3-1", usn+"USN-3-1")}, nil),
		}, map[string][]string{"USN-1-1": {"CVE-1", "CVE-2", "CVE-3"}, "USN-2-1": {"CVE-3"}}},
		{"ubuntu: the prefix is case sensitive", ovalconfig.Ubuntu, []models.Definition{
			adv("u1", "", []string{"CVE-1"}, []models.Reference{ref("USN", "x", usn+"usn-1-1")}, nil),
		}, map[string][]string{}},
		{"redhat: RHSA refs keyed by RefID, cve defs skipped", ovalconfig.RedHat, []models.Definition{
			adv("oval:com.redhat.rhsa:def:20221728", "", []string{"CVE-1"}, []models.Reference{
				ref("RHSA", "RHSA-2022:1728", "u"), ref("CVE", "CVE-1", "u"),
			}, nil),
			adv("oval:com.redhat.cve:def:20211", "", []string{"CVE-2"}, []models.Reference{ref("RHSA", "RHSA-X", "u")}, nil),
			adv("oval:com.redhat.rhsa:def:3", "", nil, []models.Reference{ref("RHSA", "RHSA-NOCVE", "u")}, nil),
		}, map[string][]string{"RHSA-2022:1728": {"CVE-1"}}},
		{"oracle: elsa refs", ovalconfig.Oracle, []models.Definition{
			adv("o1", "", []string{"CVE-1"}, []models.Reference{ref("elsa", "ELSA-2024-1", "u"), ref("RHSA", "RHSA-1", "u"), ref("ELSA", "ELSA-UP", "u")}, nil),
			adv("oval:com.redhat.cve:def:1", "", []string{"CVE-2"}, []models.Reference{ref("elsa", "ELSA-2", "u")}, nil),
		}, map[string][]string{"ELSA-2024-1": {"CVE-1"}, "ELSA-2": {"CVE-2"}}},
		{"amazon: keyed by title, repeats kept", ovalconfig.Amazon, []models.Definition{
			adv("a1", "ALAS-1", []string{"CVE-1", "CVE-2"}, []models.Reference{ref("elsa", "ignored", "u")}, nil),
			adv("a2", "ALAS-1", []string{"CVE-1"}, nil, nil),
			adv("a3", "ALAS-2", nil, nil, nil),
		}, map[string][]string{"ALAS-1": {"CVE-1", "CVE-2", "CVE-1"}}},
		{"fedora: keyed by title", ovalconfig.Fedora, []models.Definition{
			adv("f1", "FEDORA-2024-a", []string{"CVE-1"}, nil, nil),
		}, map[string][]string{"FEDORA-2024-a": {"CVE-1"}}},
		{"alpine: none", ovalconfig.Alpine, []models.Definition{
			adv("al1", "t", []string{"CVE-1"}, []models.Reference{ref("RHSA", "x", "u")}, nil),
		}, nil},
		{"an unknown family: none", "nosuchfamily", []models.Definition{
			adv("x1", "t", []string{"CVE-1"}, nil, nil),
		}, nil},
		{"sles: SUSE-SU refs", ovalconfig.SUSEEnterpriseServer, []models.Definition{
			adv("s1", "", []string{"CVE-1"}, []models.Reference{ref("SUSE-SU", "SUSE-SU-2024:1-1", "u"), ref("SUSE-RU", "SUSE-RU-2024:1-1", "u"), ref("CVE", "CVE-1", "u")}, nil),
			adv("s2", "", nil, []models.Reference{ref("SUSE-SU", "SUSE-SU-2024:2-1", "u")}, nil),
		}, map[string][]string{"SUSE-SU-2024:1-1": {"CVE-1"}}},
		{"leap: SUSE-SU refs", ovalconfig.OpenSUSELeap, []models.Definition{
			adv("l1", "", []string{"CVE-1", "CVE-2"}, []models.Reference{ref("SUSE-SU", "SUSE-SU-2024:3-1", "u")}, nil),
		}, map[string][]string{"SUSE-SU-2024:3-1": {"CVE-1", "CVE-2"}}},
		{"a definition with refs but no CVEs is absent", ovalconfig.Ubuntu, []models.Definition{
			adv("u1", "", nil, []models.Reference{ref("USN", "x", usn+"USN-1-1")}, nil),
		}, map[string][]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := advisoryRows(tc.gfam, tc.defs)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("advisoryRows = %v, want nil", got)
				}
				return
			}
			if got == nil {
				got = map[string][]string{}
			}
			// Order within a key is not specified; the writer sorts.
			for _, v := range got {
				slices.Sort(v)
			}
			want := map[string][]string{}
			for k, v := range tc.want {
				want[k] = slices.Sorted(slices.Values(v))
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("advisoryRows = %v, want %v", got, want)
			}
		})
	}
}

// builtDefinitions builds every parityLoads release and returns the
// definitions of each root, by "<family>/<root release>".
func builtDefinitions(t *testing.T) map[string][]models.Definition {
	t.Helper()
	out := map[string][]models.Definition{}
	for _, l := range parityLoads {
		f := familyByName(l.Family)
		fetched, err := l.Step(t)(l.Release)
		if err != nil {
			t.Fatalf("fetch %s/%s: %v", l.Family, l.Release, err)
		}
		roots, err := f.build(l.Release, fetched)
		if err != nil {
			t.Fatalf("build %s/%s: %v", l.Family, l.Release, err)
		}
		for _, r := range roots {
			key := l.Family + "/" + r.OSVersion
			out[key] = append(out[key], r.Definitions...)
		}
	}
	return out
}

// The advisory lists the API recorded from PostgreSQL (goval's
// GetAdvisories, and our own read for Debian) equal what advisoryRows gives
// for the same build: sortAdvisories(advisoryRows(...)) is every recorded
// listOvalAdvisories page of a release, concatenated.
func TestAdvisoryRowsMatchStoredParity(t *testing.T) {
	defs := builtDefinitions(t)
	nonEmpty := map[string]int{}
	checked := map[string]int{}
	for _, it := range NewSource(parityOVAL).Items() {
		f := familyByName(it.Family)
		pages := map[string][]OvalAdvisoryCves{} // by release in the path
		for _, l := range readParityGolden(t, it.Family+"-"+it.Release) {
			if parityOp(l.Path) != "listOvalAdvisories" {
				continue
			}
			// A bad cursor is a 422 problem body, which has no items.
			if l.Status != 200 {
				continue
			}
			var body struct {
				Items []OvalAdvisoryCves `json:"items"`
			}
			if err := json.Unmarshal(l.Body, &body); err != nil {
				t.Fatalf("%s: %v", l.Path, err)
			}
			rel := strings.Split(strings.SplitN(l.Path, "?", 2)[0], "/")[4]
			pages[rel] = append(pages[rel], body.Items...)
		}
		for rel, recorded := range pages {
			got := sortAdvisories(advisoryRows(f.goval, defs[it.Family+"/"+rel]))
			if recorded == nil {
				recorded = []OvalAdvisoryCves{}
			}
			if !reflect.DeepEqual(got, recorded) {
				t.Errorf("%s/%s: advisories differ from the recorded pages\n got %v\nwant %v", it.Family, rel, got, recorded)
			}
			checked[it.Family]++
			if len(recorded) > 0 {
				nonEmpty[it.Family]++
			}
		}
	}
	// A family with advisories must have been compared on some, so the test
	// cannot pass by comparing empty lists only.
	for _, fam := range []string{"debian", "ubuntu", "redhat", "oracle", "amazon", "fedora", "suse-enterprise-server", "opensuse-leap"} {
		if fam == "fedora" && nonEmpty[fam] == 0 {
			t.Logf("fedora recorded no advisories")
			continue
		}
		if nonEmpty[fam] == 0 {
			t.Errorf("%s: no recorded advisory list had items (%d compared)", fam, checked[fam])
		}
	}
	if checked["alpine"] == 0 {
		t.Error("alpine: nothing compared")
	}
}
