package oval

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// The live half of the package and CVE read oracle: every fixture root of
// every family, inserted with goval-dictionary's own InsertOval into goval's
// SQLite driver, answers through goval's GetByPackName and GetByCveID.
// TestRecordUpstreamReads records those answers into
// testdata/upstream/reads.golden, which recorded_reads_test.go replays
// against our Store; the MatchUpstream tests compare our Store with goval's
// driver directly. goval's db package is linked into this test binary only;
// `go list -deps ./cmd/vulnfeed` shows none. Only this file uses goval's
// drivers, and it goes when they leave the test binaries: the recording then
// keeps the oracle.

// upstreamFixture loads every parityLoads release into goval's own SQLite
// driver and into our published generations, and returns goval's driver,
// our store and every root our store reaches through its own item.
func upstreamFixture(t *testing.T) (ovaldb.DB, *Store, []upstreamRoot) {
	t.Helper()
	// goval's InsertOval reads batch-size and log-json from the global viper,
	// which only ingest sets.
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	lite, err := ovaldb.NewDB("sqlite3", filepath.Join(t.TempDir(), "goval.sqlite3"), false, ovaldb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lite.CloseDB() })

	s, roots, built := fixtureRoots(t)
	for _, r := range built {
		if err := lite.InsertOval(r); err != nil {
			t.Fatalf("goval InsertOval %s/%s: %v", r.Family, r.OSVersion, err)
		}
	}
	return lite, s, roots
}

// upstreamDefinitions is goval's answer as the API gave it on PostgreSQL:
// each definition row once (goval's joins repeat one per matching package
// or CVE row), ordered by definitionId, then row ID, and mapped. The result
// is never nil.
func upstreamDefinitions(defs []models.Definition) []OvalDefinition {
	seen := map[uint]bool{}
	var unique []models.Definition
	for _, d := range defs {
		if !seen[d.ID] {
			seen[d.ID] = true
			unique = append(unique, d)
		}
	}
	slices.SortFunc(unique, func(a, b models.Definition) int {
		return cmp.Or(strings.Compare(a.DefinitionID, b.DefinitionID), cmp.Compare(a.ID, b.ID))
	})
	out := make([]OvalDefinition, len(unique))
	for i := range unique {
		out[i] = mapDefinition(&unique[i])
	}
	return out
}

// recordedAnswer is goval's answer as the golden holds it: the definitions
// array of op's 200 body with every array whose order goval leaves
// unspecified sorted (canonicalDefinitions). goval's preloads give those in
// a different order from one run to the next, and the replay compares them
// as multisets, so sorting loses nothing and a re-recording differs only
// where goval's answer does.
func recordedAnswer(t *testing.T, op string, defs []OvalDefinition) json.RawMessage {
	t.Helper()
	var body any = api.Page[OvalDefinition]{Items: defs}
	key := "items"
	if op == opCve {
		body, key = OvalDefinitions{Definitions: defs}, "definitions"
	}
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	c, ok := canonicalDefinitions(op, b)
	if !ok {
		t.Fatalf("%s: goval's answer is not a %s body", op, op)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(c, &top); err != nil {
		t.Fatal(err)
	}
	return top[key]
}

// With VULNFEED_RECORD_UPSTREAM=1 it rewrites reads.golden with goval's
// answer to every request the replays make; otherwise it skips.
func TestRecordUpstreamReads(t *testing.T) {
	if os.Getenv("VULNFEED_RECORD_UPSTREAM") != "1" {
		t.Skip("set VULNFEED_RECORD_UPSTREAM=1 to re-record " + readsGolden)
	}
	lite, _, roots := upstreamFixture(t)
	var lines []string
	for _, rq := range readRequests(t, roots) {
		var defs []models.Definition
		var err error
		if rq.op == opPackage {
			defs, err = lite.GetByPackName(rq.gfam, rq.release, rq.key, rq.arch)
		} else {
			defs, err = lite.GetByCveID(rq.gfam, rq.release, rq.key, rq.arch)
		}
		if err != nil {
			t.Fatalf("%q: %v", rq, err)
		}
		lines = append(lines, rq.String()+"\t"+string(recordedAnswer(t, rq.op, upstreamDefinitions(defs))))
	}
	if err := os.MkdirAll(filepath.Dir(readsGolden), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(readsGolden, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("recorded %d requests to %s", len(lines), readsGolden)
}

// Every package of every fixture root, with no arch and with each arch the
// root carries, walked at limit 1 and at the default page size, equals
// goval's GetByPackName.
func TestPackageReadsMatchUpstream(t *testing.T) {
	lite, s, roots := upstreamFixture(t)
	compared := map[string]int{}
	nonEmpty := map[string]int{}
	for _, r := range roots {
		for _, name := range r.names {
			for _, arch := range append([]string{""}, r.arches...) {
				defs, err := lite.GetByPackName(r.gfam, r.release, name, arch)
				if err != nil {
					t.Fatal(err)
				}
				want := upstreamDefinitions(defs)
				if len(want) > 0 {
					nonEmpty[r.family]++
				}
				for _, limit := range []int{1, api.ObjectPageSize} {
					got := walkPages(t, s, r.family, r.release, name, arch, limit)
					if ok, g, w := sameDefinitions(t, opPackage, got, want); !ok {
						t.Errorf("%s/%s %q arch %q at limit %d:\n got %s\nwant %s", r.family, r.release, name, arch, limit, g, w)
					}
				}
				compared[r.family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no package of %s was compared", families[i].name)
		}
		// Two empty answers agree, so a family where goval finds nothing
		// would pass without checking a single definition.
		if nonEmpty[families[i].name] == 0 {
			t.Errorf("goval answered every package read of %s with no definitions", families[i].name)
		}
	}
	t.Logf("compared %v package reads per family, %v with definitions", compared, nonEmpty)
}

// Every CVE of every fixture root, with no arch and with each arch the
// root carries, equals goval's GetByCveID.
func TestCveReadsMatchUpstream(t *testing.T) {
	lite, s, roots := upstreamFixture(t)
	compared := map[string]int{}
	for _, r := range roots {
		for _, id := range r.cves {
			for _, arch := range append([]string{""}, r.arches...) {
				defs, err := lite.GetByCveID(r.gfam, r.release, id, arch)
				if err != nil {
					t.Fatal(err)
				}
				want := upstreamDefinitions(defs)
				if len(want) == 0 {
					t.Fatalf("%s/%s %s arch %q: goval finds nothing for a CVE the root names", r.family, r.release, id, arch)
				}
				got, err := s.ByCve(t.Context(), r.family, r.release, id, arch)
				if err != nil {
					t.Fatalf("%s/%s %s arch %q: %v", r.family, r.release, id, arch, err)
				}
				if ok, g, w := sameDefinitions(t, opCve, got, want); !ok {
					t.Errorf("%s/%s %s arch %q:\n got %s\nwant %s", r.family, r.release, id, arch, g, w)
				}
				compared[r.family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no CVE of %s was compared", families[i].name)
		}
	}
	t.Logf("compared %v CVE reads per family", compared)
}
