package oval

import (
	"cmp"
	"encoding/json"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// The exhaustive oracle for the package and CVE reads, replayed from a
// recording: testdata/upstream/reads.golden holds goval-dictionary's own
// GetByPackName and GetByCveID answers over every fixture root of every
// family, mapped by our DTO mapper, as goval's SQLite driver gave them to
// the recorder (TestRecordUpstreamReads, last in commit ab8406a). Our Store
// must answer every package (with and without each arch the root carries,
// every page walked at limit 1 and at the default) and every CVE the same. Only the six arrays whose order
// goval leaves unspecified compare as multisets (parityEqual). The recording
// keeps the oracle now that goval's db package cannot link beside
// modernc.org/sqlite; it changes only on a goval bump or a fixture change,
// re-recorded outside this tree as .claude/rules/upstream-oval.md
// ("Re-recording reads.golden") says. Nothing in this file uses goval's db
// package.

// readsGolden is the recording, one line per request: the request key (see
// readRequest.key), a tab, and goval's answer as a JSON []OvalDefinition.
var readsGolden = filepath.Join("testdata", "upstream", "reads.golden")

const (
	opPackage = "listOvalByPackage"
	opCve     = "listOvalByCve"
	// none stands for no arch, and for a CVE read's absent limit.
	none = "-"
)

// upstreamRoot is one fixture root as both sides hold it.
type upstreamRoot struct {
	family, release string   // our family name; the root's release, as a request names it
	gfam            string   // goval's family string
	names           []string // distinct package names, sorted
	arches          []string // distinct non-empty package arches, sorted
	cves            []string // distinct valid CVE IDs, numeric order
}

// fixtureRoots loads every parityLoads release into our published
// generations and returns our store, every root our store reaches through
// its own item, and every built root, which the recorder (outside this tree)
// inserts into goval.
func fixtureRoots(t *testing.T) (*Store, []upstreamRoot, []*models.Root) {
	t.Helper()
	s := NewStore(publishParity(t), parityOVAL, slog.New(slog.DiscardHandler))
	t.Cleanup(s.Close)

	var out []upstreamRoot
	var built []*models.Root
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
		for i := range roots {
			r := &roots[i]
			// A root our store reaches through another item (Oracle's one
			// file holds every release) is compared with that item's load.
			if tg, err := s.resolve(l.Family, r.OSVersion); err == nil && tg.item == storeItem(l.Family, l.Release) {
				out = append(out, newUpstreamRoot(l.Family, r))
			}
			built = append(built, r)
		}
	}
	return s, out, built
}

func newUpstreamRoot(family string, r *models.Root) upstreamRoot {
	ur := upstreamRoot{family: family, release: r.OSVersion, gfam: r.Family}
	names, arches, cves := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range r.Definitions {
		for _, p := range d.AffectedPacks {
			names[p.Name] = true
			if p.Arch != "" {
				arches[p.Arch] = true
			}
		}
		for _, c := range d.Advisory.Cves {
			// Our store keeps only CVE IDs of the API's form, the only ones
			// the API accepts (Task 9).
			if cveid.Valid(c.CveID) {
				cves[c.CveID] = true
			}
		}
	}
	ur.names = slices.Sorted(maps.Keys(names))
	ur.arches = slices.Sorted(maps.Keys(arches))
	ur.cves = slices.Collect(maps.Keys(cves))
	cveid.Sort(ur.cves)
	return ur
}

// readRequest is one read the oracle compares.
type readRequest struct {
	family, release string
	gfam            string // goval's family string, for the recorder outside this tree
	op              string // opPackage or opCve
	key             string // the package name or the CVE ID
	arch            string // "" for none
	limit           int    // the page size of a package read; 0 for a CVE read
}

// String is the request's golden key:
// <family>/<release>\t<op>\t<key>\t<arch>\t<limit>, with none for no arch
// and for a CVE read's limit.
func (r readRequest) String() string {
	arch, limit := cmp.Or(r.arch, none), none
	if r.op == opPackage {
		limit = strconv.Itoa(r.limit)
	}
	return strings.Join([]string{r.family + "/" + r.release, r.op, r.key, arch, limit}, "\t")
}

// readRequests is every request the oracle makes of roots, in golden order:
// every package of every root, with no arch and with each arch the root
// carries, at limit 1 and at the default page size; then every CVE of every
// root, with no arch and with each arch. A field holding a tab or a newline
// would make the golden ambiguous, so it fails t.
func readRequests(t *testing.T, roots []upstreamRoot) []readRequest {
	t.Helper()
	var out []readRequest
	add := func(r readRequest) {
		for _, f := range []string{r.family, r.release, r.key, r.arch} {
			if strings.ContainsAny(f, "\t\n") || f == none {
				t.Fatalf("request %q: a field the golden cannot hold", r)
			}
		}
		out = append(out, r)
	}
	for _, r := range roots {
		for _, name := range r.names {
			for _, arch := range append([]string{""}, r.arches...) {
				for _, limit := range []int{1, api.ObjectPageSize} {
					add(readRequest{r.family, r.release, r.gfam, opPackage, name, arch, limit})
				}
			}
		}
	}
	for _, r := range roots {
		for _, id := range r.cves {
			for _, arch := range append([]string{""}, r.arches...) {
				add(readRequest{r.family, r.release, r.gfam, opCve, id, arch, 0})
			}
		}
	}
	return out
}

// readsGoldenLines reads the recording into a map from request key to
// goval's answer, failing t on a malformed or repeated line.
func readsGoldenLines(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	b, err := os.ReadFile(readsGolden) //nolint:gosec // G304: this package's own testdata file
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]json.RawMessage{}
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		cut := strings.LastIndexByte(l, '\t')
		if cut < 0 || strings.Count(l, "\t") != 5 {
			t.Fatalf("%s line %d: not 6 tab-separated fields", readsGolden, i+1)
		}
		key := l[:cut]
		if _, dup := out[key]; dup {
			t.Fatalf("%s line %d: %q recorded twice", readsGolden, i+1, key)
		}
		out[key] = json.RawMessage(l[cut+1:])
	}
	return out
}

// walkPages returns every page of s.PackagePage at limit, concatenated.
func walkPages(t *testing.T, s *Store, family, release, name, arch string, limit int) []OvalDefinition {
	t.Helper()
	out := []OvalDefinition{}
	cursor := ""
	for range 100_000 {
		p, err := s.PackagePage(t.Context(), family, release, name, arch, cursor, limit)
		if err != nil {
			t.Fatalf("%s/%s %q arch %q limit %d: %v", family, release, name, arch, limit, err)
		}
		if len(p.Items) > limit {
			t.Fatalf("%s/%s %q: a page of %d items at limit %d", family, release, name, len(p.Items), limit)
		}
		out = append(out, p.Items...)
		if cursor = p.NextCursor; cursor == "" {
			return out
		}
	}
	t.Fatal("the walk did not end")
	return nil
}

// sameDefinitions compares got with want as op's 200 body, through
// parityEqual.
func sameDefinitions(t *testing.T, op string, got, want []OvalDefinition) (bool, string, string) {
	t.Helper()
	wrap := func(defs []OvalDefinition) []byte {
		var v any = api.Page[OvalDefinition]{Items: defs}
		if op == opCve {
			v = OvalDefinitions{Definitions: defs}
		}
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	g, w := wrap(got), wrap(want)
	return parityEqual(op, g, w), clip(g), clip(w)
}

// replayReads answers every op request of the fixture through our Store and
// compares each with goval's recorded answer.
func replayReads(t *testing.T, op string) {
	t.Helper()
	s, roots, _ := fixtureRoots(t)
	golden := readsGoldenLines(t)
	recorded := 0
	for k := range golden {
		if strings.Split(k, "\t")[1] == op {
			recorded++
		}
	}
	compared, nonEmpty := map[string]int{}, map[string]int{}
	for _, rq := range readRequests(t, roots) {
		if rq.op != op {
			continue
		}
		raw, ok := golden[rq.String()]
		if !ok {
			t.Errorf("%q is not in %s: the fixture changed, so re-record goval's answers", rq, readsGolden)
			continue
		}
		var want []OvalDefinition
		if err := json.Unmarshal(raw, &want); err != nil {
			t.Fatalf("%q: %v", rq, err)
		}
		var got []OvalDefinition
		if op == opPackage {
			got = walkPages(t, s, rq.family, rq.release, rq.key, rq.arch, rq.limit)
		} else {
			var err error
			if got, err = s.ByCve(t.Context(), rq.family, rq.release, rq.key, rq.arch); err != nil {
				t.Fatalf("%q: %v", rq, err)
			}
			if len(want) == 0 {
				t.Errorf("%q: goval found nothing for a CVE the root names", rq)
			}
		}
		if ok, g, w := sameDefinitions(t, op, got, want); !ok {
			t.Errorf("%q:\n got %s\nwant %s", rq, g, w)
		}
		compared[rq.family]++
		if len(want) > 0 {
			nonEmpty[rq.family]++
		}
	}
	matched := 0
	for _, n := range compared {
		matched += n
	}
	if recorded != matched {
		t.Errorf("%s holds %d %s requests, the fixture makes %d of them: re-record goval's answers", readsGolden, recorded, op, matched)
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no %s request of %s was compared", op, families[i].name)
		}
		// Two empty answers agree, so a family where goval found nothing
		// would pass without checking a single definition.
		if nonEmpty[families[i].name] == 0 {
			t.Errorf("goval answered every %s request of %s with no definitions", op, families[i].name)
		}
	}
	t.Logf("compared %v %s requests per family, %v with definitions", compared, op, nonEmpty)
}

// Every package of every fixture root, with no arch and with each arch the
// root carries, walked at limit 1 and at the default page size, equals
// goval's recorded GetByPackName.
func TestPackageReadsMatchRecorded(t *testing.T) { replayReads(t, opPackage) }

// Every CVE of every fixture root, with no arch and with each arch the root
// carries, equals goval's recorded GetByCveID.
func TestCveReadsMatchRecorded(t *testing.T) { replayReads(t, opCve) }
