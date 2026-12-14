package oval

import (
	"strings"
	"testing"
)

// The Alpine samples are v3.24's main.yaml and community.yaml, trimmed to
// three packages each (testdata/feeds/README.md).
const (
	alpineMainURL      = "https://secdb.alpinelinux.org/v3.24/main.yaml"
	alpineCommunityURL = "https://secdb.alpinelinux.org/v3.24/community.yaml"
)

func alpineSamples(t *testing.T) Fetched {
	t.Helper()
	return Fetched{Files: []fetchFile{
		sample(t, "alpine/v3.24-main.yaml", "3.24", alpineMainURL),
		sample(t, "alpine/v3.24-community.yaml", "3.24", alpineCommunityURL),
	}}
}

// TEST-009, Alpine: main.yaml and community.yaml merge into one root
// alpine/3.24, definition IDs def-<repo>-<ver>-<CVE>; non-CVE secfixes
// (ALPINE-13661, GHSA-...) make no definition.
func TestBuildAlpine(t *testing.T) {
	roots, err := buildAlpine("3.24", alpineSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || roots[0].Family != "alpine" || roots[0].OSVersion != "3.24" {
		t.Fatalf("roots = %+v, want one alpine/3.24", summarize(roots))
	}
	var main, community int
	for _, d := range roots[0].Definitions {
		switch {
		case strings.HasPrefix(d.DefinitionID, "def-main-v3.24-CVE-"):
			main++
		case strings.HasPrefix(d.DefinitionID, "def-community-v3.24-CVE-"):
			community++
		default:
			t.Errorf("definition ID %q is not def-<repo>-v3.24-CVE-...", d.DefinitionID)
		}
	}
	if main == 0 || community == 0 {
		t.Errorf("%d main and %d community definitions, want both", main, community)
	}
	golden(t, "build/alpine", summarize(roots))
}

func TestBuildAlpineBadYAML(t *testing.T) {
	f := alpineSamples(t)
	f.Files[1] = withBody(t, f.Files[1], "packages:", "packages: [")
	if _, err := buildAlpine("3.24", f); err == nil || !strings.Contains(err.Error(), "Failed to unmarshal") {
		t.Fatalf("error = %v, want an unmarshal error", err)
	}
}
