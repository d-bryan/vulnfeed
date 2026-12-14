package oval

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"

	amazonmodels "github.com/vulsio/goval-dictionary/models/amazon"
)

// The Amazon samples are updateinfo.xml files reached through each
// repository's mirror.list and repomd.xml, trimmed (testdata/feeds/README.md).

// updateInfo decodes one sample as goval's fetcher/amazon fetchUpdateInfo
// does (v0.15.3, a test copy: production calls upstream's fetcher), sets
// CVEIDs from the cve references, and labels each update with repository
// when given, as FetchFiles does for livepatch and extras.
func updateInfo(t *testing.T, name, repository string) *amazonmodels.Updates {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "feeds", "amazon", name)) //nolint:gosec // G304: a test-chosen name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	var u amazonmodels.Updates
	if err := xml.Unmarshal(b, &u); err != nil {
		t.Fatal(err)
	}
	for i, alas := range u.UpdateList {
		cveIDs := []string{}
		for _, ref := range alas.References {
			if ref.Type == "cve" {
				cveIDs = append(cveIDs, ref.ID)
			}
		}
		u.UpdateList[i].CVEIDs = cveIDs
		if repository != "" {
			u.UpdateList[i].Repository = repository
		}
	}
	return &u
}

// amazonSamples merges a release's samples as upstream's FetchFiles does:
// 2023 is core plus kernel-livepatch, 2 is core plus each extras topic.
func amazonSamples(t *testing.T, rel string) Fetched {
	t.Helper()
	switch rel {
	case "2023":
		u := updateInfo(t, "al2023-core-updateinfo.xml", "")
		u.UpdateList = append(u.UpdateList, updateInfo(t, "al2023-livepatch-updateinfo.xml", "kernel-livepatch").UpdateList...)
		return Fetched{Amazon: u}
	case "2":
		u := updateInfo(t, "al2-core-updateinfo.xml", "")
		u.UpdateList = append(u.UpdateList, updateInfo(t, "al2-extras-nginx1-updateinfo.xml", "amzn2extra-nginx1").UpdateList...)
		return Fetched{Amazon: u}
	}
	return Fetched{}
}

// TEST-009, Amazon: 2023 (core and livepatch) and 2 (core and one extras
// topic) give roots amazon/2023 and amazon/2 with arch-bearing packages.
func TestBuildAmazon(t *testing.T) {
	for _, rel := range []string{"2023", "2"} {
		roots, err := buildAmazon(rel, amazonSamples(t, rel))
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != 1 || roots[0].Family != "amazon" || roots[0].OSVersion != rel {
			t.Fatalf("%s: roots = %+v, want one amazon/%s", rel, summarize(roots), rel)
		}
		arches := map[string]bool{}
		for _, d := range roots[0].Definitions {
			for _, p := range d.AffectedPacks {
				if p.Arch == "" {
					t.Errorf("%s: package %s of %s has no arch", rel, p.Name, d.DefinitionID)
				}
				arches[p.Arch] = true
			}
		}
		if rel == "2023" && (!arches["x86_64"] || !arches["aarch64"]) {
			t.Errorf("2023: arches %v, want x86_64 and aarch64", arches)
		}
		golden(t, "build/amazon-"+rel, summarize(roots))
	}
}

// Upstream's fetcher skips an unknown release, so nothing is built.
func TestBuildAmazonNothingFetched(t *testing.T) {
	roots, err := buildAmazon("2024", Fetched{})
	if err != nil || len(roots) != 0 {
		t.Errorf("roots, err = %+v, %v; want none", roots, err)
	}
}

// The repository labels FetchFiles adds reach the definitions.
func TestBuildAmazonRepositories(t *testing.T) {
	for rel, want := range map[string]string{"2023": "kernel-livepatch", "2": "amzn2extra-nginx1"} {
		roots, err := buildAmazon(rel, amazonSamples(t, rel))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, d := range roots[0].Definitions {
			if d.Advisory.AffectedRepository == want {
				found = true
			}
			if strings.Contains(d.DefinitionID, "LIVEPATCH") && d.Advisory.AffectedRepository != "kernel-livepatch" {
				t.Errorf("%s: livepatch definition %s in repository %q", rel, d.DefinitionID, d.Advisory.AffectedRepository)
			}
		}
		if !found {
			t.Errorf("%s: no definition in repository %s", rel, want)
		}
	}
}
