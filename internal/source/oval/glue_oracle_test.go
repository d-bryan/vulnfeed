package oval

import (
	"strings"
	"testing"
)

// The Oracle sample is com.oracle.elsa-2025.xml, trimmed to four
// definitions naming Oracle Linux 7 to 10 (testdata/feeds/README.md). Its
// format is elsa-all's, which the fetch step reads; the per-year file is
// smaller.
const oracleURL = "https://linux.oracle.com/security/oval/com.oracle.elsa-all.xml.bz2"

func oracleSamples(t *testing.T) Fetched {
	t.Helper()
	return Fetched{Files: []fetchFile{sample(t, "oracle/com.oracle.elsa-2025.xml", "", oracleURL)}}
}

// TEST-009, "Oracle filter by release correct": a file naming Oracle Linux
// 9 and 10 yields only the requested release's root, and a release the file
// lacks yields none.
func TestBuildOracle(t *testing.T) {
	for _, rel := range []string{"9", "10"} {
		roots, err := buildOracle(rel, oracleSamples(t))
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != 1 || roots[0].Family != "oracle" || roots[0].OSVersion != rel {
			t.Fatalf("%s: roots = %+v, want one oracle/%s", rel, summarize(roots), rel)
		}
		golden(t, "build/oracle-"+rel, summarize(roots))
	}

	roots, err := buildOracle("8.9", oracleSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 0 {
		t.Errorf("8.9: roots = %+v, want none", summarize(roots))
	}
}

func TestBuildOracleBadTimestamp(t *testing.T) {
	f := oracleSamples(t)
	f.Files[0] = withBody(t, f.Files[0], "2026-04-02T11:27:42", "yesterday")
	if _, err := buildOracle("9", f); err == nil || !strings.Contains(err.Error(), "Failed to parse timestamp") {
		t.Fatalf("error = %v, want a timestamp parse error", err)
	}
}
