package oval

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"
	"github.com/vulsio/goval-dictionary/models"
)

// update rewrites the golden files instead of comparing against them:
//
//	go test ./internal/source/oval -run 'Golden|Build' -update
var update = flag.Bool("update", false, "rewrite testdata/**/*.golden.json")

// golden compares v's indented JSON with testdata/<name>.golden.json.
func golden(t *testing.T, name string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", name+".golden.json")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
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

// fetchFile is one fetched feed file, as upstream's fetchers return it.
type fetchFile = fetchutil.FetchResult

// sample reads testdata/feeds/<rel> as a fetched file for release target,
// with the URL upstream's fetcher would have read it from.
func sample(t *testing.T, rel, target, url string) fetchutil.FetchResult {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "feeds", rel)) //nolint:gosec // G304: a test-chosen name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	return fetchutil.FetchResult{Target: target, URL: url, Body: b}
}

// withBody returns r with old replaced by new in its body, once.
func withBody(t *testing.T, r fetchutil.FetchResult, old, new string) fetchutil.FetchResult {
	t.Helper()
	if !bytes.Contains(r.Body, []byte(old)) {
		t.Fatalf("%s does not contain %q", r.URL, old)
	}
	r.Body = bytes.Replace(slices.Clone(r.Body), []byte(old), []byte(new), 1)
	return r
}

// rootSummary is what a TEST-009 golden file records of one root: its keys
// and, per definition, what the build step derived. Everything is sorted, so
// upstream's map iteration (alpine, oracle, suse) cannot reorder it; the
// load time (Timestamp) is left out.
type rootSummary struct {
	Family      string       `json:"family"`
	OSVersion   string       `json:"osVersion"`
	Count       int          `json:"definitionCount"`
	Definitions []defSummary `json:"definitions"`
}

type defSummary struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Severity   string   `json:"severity,omitempty"`
	Issued     string   `json:"issued"`
	Updated    string   `json:"updated"`
	CVEs       []string `json:"cves"`
	Bugzillas  []string `json:"bugzillas,omitempty"`
	CPEs       int      `json:"cpes,omitempty"`
	Resolution []string `json:"resolutions,omitempty"`
	Repository string   `json:"affectedRepository,omitempty"`
	Packages   []string `json:"packages"`
	References int      `json:"references"`
	DSA        string   `json:"dsa,omitempty"`
	DebianDate string   `json:"debianDate,omitempty"`
}

// summarize reduces roots to their golden form, sorted by family and
// release, definitions by ID, and every list inside a definition.
func summarize(roots []models.Root) []rootSummary {
	out := make([]rootSummary, 0, len(roots))
	for _, r := range roots {
		s := rootSummary{Family: r.Family, OSVersion: r.OSVersion, Count: len(r.Definitions), Definitions: []defSummary{}}
		for _, d := range r.Definitions {
			ds := defSummary{
				ID:         d.DefinitionID,
				Title:      d.Title,
				Severity:   d.Advisory.Severity,
				Issued:     d.Advisory.Issued.UTC().Format("2006-01-02"),
				Updated:    d.Advisory.Updated.UTC().Format("2006-01-02"),
				CVEs:       []string{},
				Packages:   []string{},
				CPEs:       len(d.Advisory.AffectedCPEList),
				Repository: d.Advisory.AffectedRepository,
				References: len(d.References),
			}
			for _, c := range d.Advisory.Cves {
				ds.CVEs = append(ds.CVEs, c.CveID)
			}
			for _, b := range d.Advisory.Bugzillas {
				ds.Bugzillas = append(ds.Bugzillas, b.BugzillaID)
			}
			for _, res := range d.Advisory.AffectedResolution {
				var comps []string
				for _, c := range res.Components {
					comps = append(comps, c.Component)
				}
				slices.Sort(comps)
				ds.Resolution = append(ds.Resolution, res.State+": "+strings.Join(comps, ","))
			}
			for _, p := range d.AffectedPacks {
				ds.Packages = append(ds.Packages, packageLine(p))
			}
			if d.Debian != nil {
				ds.DSA = d.Debian.DSA
				ds.DebianDate = d.Debian.Date.UTC().Format("2006-01-02")
			}
			slices.Sort(ds.CVEs)
			slices.Sort(ds.Bugzillas)
			slices.Sort(ds.Resolution)
			slices.Sort(ds.Packages)
			s.Definitions = append(s.Definitions, ds)
		}
		slices.SortFunc(s.Definitions, func(a, b defSummary) int { return strings.Compare(a.ID, b.ID) })
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b rootSummary) int {
		return strings.Compare(a.Family+" "+a.OSVersion, b.Family+" "+b.OSVersion)
	})
	return out
}

// packageLine is one affected package as "name version arch", with
// "notFixedYet" and the modularity label when set.
func packageLine(p models.Package) string {
	s := strings.TrimSpace(fmt.Sprintf("%s %s %s", p.Name, p.Version, p.Arch))
	if p.NotFixedYet {
		s += " notFixedYet"
	}
	if p.ModularityLabel != "" {
		s += " module:" + p.ModularityLabel
	}
	return s
}
