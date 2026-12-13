package oval

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// The storage-move parity check of owned-sqlite-storage phase 2. The goldens
// in testdata/parity record what the API answered with the data in
// PostgreSQL; the SQLite read path must answer each line the same
// (parityEqual).

// parityOVAL is sources.oval for the parity check: every family, with
// debian/13 configured but never loaded.
var parityOVAL = config.OVALSource{
	Debian: []string{"12", "13"},
	Ubuntu: []string{"24.04"},
	Alpine: []string{"3.24"},
	RedHat: []string{"9"},
	Oracle: []string{"10", "9"},
	Amazon: []string{"2023", "2"},
	Fedora: []string{"45"},
	SUSE: config.OVALSUSE{
		SUSEEnterpriseServer: []string{"15"},
		OpenSUSELeap:         []string{"16.0"},
	},
}

// parityLoad is one release the parity check loads. Step returns the fetch
// step for it; fedora's starts the sample server.
type parityLoad struct {
	Family, Release string
	Step            func(t *testing.T) FetchStep
}

// samplesStep is a fetch step that reads its samples afresh on every call:
// a build step may clear a parsed file's body, which must not reach the next
// load or build (bound-ingest-memory design D2).
func samplesStep(read func(t *testing.T) Fetched) func(t *testing.T) FetchStep {
	return func(t *testing.T) FetchStep {
		return func(string) (Fetched, error) { return read(t), nil }
	}
}

// filesSample is samplesStep over one sample file.
func filesSample(rel, target, url string) func(t *testing.T) FetchStep {
	return samplesStep(func(t *testing.T) Fetched {
		return Fetched{Files: []fetchFile{sample(t, rel, target, url)}}
	})
}

// parityLoads is every configured release of parityOVAL but debian/13.
var parityLoads = []parityLoad{
	{"debian", "12", filesSample("debian/oval-definitions-bookworm.xml", "12", debianURL)},
	{"ubuntu", "24.04", filesSample("ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)},
	{"alpine", "3.24", samplesStep(alpineSamples)},
	{"redhat", "9", samplesStep(redhatSamples)},
	{"oracle", "10", samplesStep(oracleSamples)},
	{"oracle", "9", samplesStep(oracleSamples)},
	{"amazon", "2023", samplesStep(func(t *testing.T) Fetched { return amazonSamples(t, "2023") })},
	{"amazon", "2", samplesStep(func(t *testing.T) Fetched { return amazonSamples(t, "2") })},
	{"fedora", "45", func(t *testing.T) FetchStep {
		newFedoraServer(t, "pub", "45")
		return fedoraFetch
	}},
	{"suse-enterprise-server", "15", samplesStep(slesSamples)},
	{"opensuse-leap", "16.0", filesSample("suse/opensuse.leap.16.0.xml", "16.0", leapURL)},
}

// parityArchFamilies are the families whose reads honour ?arch.
var parityArchFamilies = []string{"amazon", "oracle", "fedora"}

// parityCap is the most package names, and CVE IDs, a root asks for.
const parityCap = 60

// everyKth keeps at most parityCap of sorted, taking every k-th.
func everyKth(sorted []string) []string {
	k := (len(sorted) + parityCap - 1) / parityCap
	if k <= 1 {
		return sorted
	}
	var out []string
	for i := 0; i < len(sorted); i += k {
		out = append(out, sorted[i])
	}
	return out
}

// parityRoot is what the seeds take from one built root.
type parityRoot struct {
	family, release string
	names           []string            // distinct package names, sorted, capped
	nameArch        map[string]string   // a name's least non-empty arch
	cves            []string            // distinct valid CVE IDs, numeric order, capped
	cveArches       map[string][]string // the arches of the packages of the definitions naming a CVE
	arches          []string            // every non-empty arch of the root, sorted
	firstDefinition string              // the least definition ID
}

func newParityRoot(family string, r models.Root) parityRoot {
	pr := parityRoot{family: family, release: r.OSVersion, nameArch: map[string]string{}, cveArches: map[string][]string{}}
	names, cves, arches := map[string]bool{}, map[string]bool{}, map[string]bool{}
	var defIDs []string
	for _, d := range r.Definitions {
		defIDs = append(defIDs, d.DefinitionID)
		var defArches []string
		for _, p := range d.AffectedPacks {
			names[p.Name] = true
			if p.Arch == "" {
				continue
			}
			arches[p.Arch] = true
			defArches = append(defArches, p.Arch)
			if a, ok := pr.nameArch[p.Name]; !ok || p.Arch < a {
				pr.nameArch[p.Name] = p.Arch
			}
		}
		for _, c := range d.Advisory.Cves {
			if cveid.Valid(c.CveID) {
				cves[c.CveID] = true
				pr.cveArches[c.CveID] = append(pr.cveArches[c.CveID], defArches...)
			}
		}
	}
	pr.names = everyKth(slices.Sorted(maps.Keys(names)))
	ids := slices.Collect(maps.Keys(cves))
	cveid.Sort(ids)
	pr.cves = everyKth(ids)
	pr.arches = slices.Sorted(maps.Keys(arches))
	slices.Sort(defIDs)
	if len(defIDs) > 0 {
		pr.firstDefinition = defIDs[0]
	}
	return pr
}

// cveArch is the arch the seeds ask a CVE with: the least arch of the
// packages of the definitions naming it, else the root's least.
func (pr parityRoot) cveArch(id string) string {
	if a := pr.cveArches[id]; len(a) > 0 {
		return slices.Min(a)
	}
	if len(pr.arches) > 0 {
		return pr.arches[0]
	}
	return ""
}

// parityRoots builds every parityLoads release with today's build steps
// and returns its roots, in load order.
func parityRoots(t *testing.T) []parityRoot {
	t.Helper()
	var out []parityRoot
	for _, l := range parityLoads {
		f := familyByName(l.Family)
		if f == nil {
			t.Fatalf("parity load %s/%s: no such family", l.Family, l.Release)
		}
		fetched, err := l.Step(t)(l.Release)
		if err != nil {
			t.Fatalf("fetch %s/%s: %v", l.Family, l.Release, err)
		}
		roots, err := f.build(l.Release, fetched)
		if err != nil {
			t.Fatalf("build %s/%s: %v", l.Family, l.Release, err)
		}
		if len(roots) == 0 {
			t.Fatalf("build %s/%s: no root", l.Family, l.Release)
		}
		for _, r := range roots {
			out = append(out, newParityRoot(l.Family, r))
		}
	}
	return out
}

// paritySeeds returns the request paths the parity check starts from,
// derived only from the build steps' output. The recorder walks each one's
// pages; see the brief of owned-sqlite-storage phase 2, Task 5.
func paritySeeds(t *testing.T) []string {
	t.Helper()
	roots := parityRoots(t)
	var out []string
	add := func(format string, a ...any) {
		out = append(out, fmt.Sprintf(format, a...))
	}
	for i, r := range roots {
		base := "/v1/oval/" + r.family + "/" + r.release
		arch := slices.Contains(parityArchFamilies, r.family)
		add("%s/advisories?limit=2", base)
		for _, n := range r.names {
			add("%s/packages/%s", base, url.PathEscape(n))
		}
		for _, n := range r.names[:min(3, len(r.names))] {
			add("%s/packages/%s?limit=1", base, url.PathEscape(n))
		}
		if arch {
			for _, n := range r.names[:min(3, len(r.names))] {
				if a := r.nameArch[n]; a != "" {
					add("%s/packages/%s?arch=%s", base, url.PathEscape(n), url.QueryEscape(a))
				}
			}
			if len(r.names) > 0 {
				add("%s/packages/%s?arch=nosucharch", base, url.PathEscape(r.names[0]))
			}
		}
		add("%s/packages/nosuchpackage", base)
		for _, id := range r.cves {
			add("%s/cves/%s", base, id)
		}
		if arch {
			for _, id := range r.cves[:min(3, len(r.cves))] {
				if a := r.cveArch(id); a != "" {
					add("%s/cves/%s?arch=%s", base, id, url.QueryEscape(a))
				}
			}
		}
		add("%s/cves/CVE-2099-0001", base)
		add("%s/cves/cve-2024-0001", base)
		if len(r.names) > 0 {
			first := url.PathEscape(r.names[0])
			// AAAA decodes to three NUL bytes, a key that sorts first: a
			// full first page. !! does not decode: 422. A key from another
			// root resumes after it, as a cursor whose key is gone does.
			add("%s/packages/%s?cursor=AAAA", base, first)
			add("%s/packages/%s?cursor=!!", base, first)
			other := roots[(i+1)%len(roots)].firstDefinition
			add("%s/packages/%s?cursor=%s", base, first, base64.RawURLEncoding.EncodeToString([]byte(other)))
		}
	}

	find := func(family, release string) parityRoot {
		for _, r := range roots {
			if r.family == family && r.release == release {
				return r
			}
		}
		t.Fatalf("no built root %s/%s", family, release)
		return parityRoot{}
	}
	// debian/13 is configured and never loaded: asked with debian/12's
	// first package and CVE, every operation answers empty.
	d12 := find("debian", "12")
	for _, q := range []string{"", "?limit=1", "?cursor=AAAA", "?cursor=!!"} {
		add("/v1/oval/debian/13/packages/%s%s", url.PathEscape(d12.names[0]), q)
	}
	add("/v1/oval/debian/13/cves/%s", d12.cves[0])
	add("/v1/oval/debian/13/cves/cve-2024-0001")
	for _, q := range []string{"?limit=2", "?cursor=AAAA", "?cursor=!!"} {
		add("/v1/oval/debian/13/advisories%s", q)
	}
	// Not configured: 404.
	for _, base := range []string{"/v1/oval/debian/11", "/v1/oval/nosuchfamily/1", "/v1/oval/suse-enterprise-server/12"} {
		add("%s/packages/%s", base, url.PathEscape(d12.names[0]))
		add("%s/cves/%s", base, d12.cves[0])
		add("%s/advisories", base)
	}
	// A service pack of a configured release with no root: empty.
	sles := find("suse-enterprise-server", "15")
	add("/v1/oval/suse-enterprise-server/15.99/packages/%s", url.PathEscape(sles.names[0]))
	add("/v1/oval/suse-enterprise-server/15.99/cves/%s", sles.cves[0])
	add("/v1/oval/suse-enterprise-server/15.99/advisories?limit=2")
	return out
}

// parityFile is the golden file, without .golden, that holds path's answer:
// <family>-<configured release> for a release parityOVAL serves (a service
// pack under its configured base), else misc.
func parityFile(path string) string {
	seg := strings.Split(strings.SplitN(path, "?", 2)[0], "/")
	if len(seg) < 5 || seg[1] != "v1" || seg[2] != "oval" {
		return "misc"
	}
	f := familyByName(seg[3])
	if f == nil {
		return "misc"
	}
	configured := f.releases(parityOVAL)
	if slices.Contains(configured, seg[4]) {
		return f.name + "-" + seg[4]
	}
	if f.servicePacks {
		for _, base := range configured {
			if isServicePackOf(seg[4], base) {
				return f.name + "-" + base
			}
		}
	}
	return "misc"
}

// parityOp is the operation ID that serves path, or "" for none of oval's.
func parityOp(path string) string {
	seg := strings.Split(strings.SplitN(path, "?", 2)[0], "/")
	if len(seg) < 6 || seg[1] != "v1" || seg[2] != "oval" {
		return ""
	}
	switch {
	case seg[5] == "packages" && len(seg) == 7:
		return "listOvalByPackage"
	case seg[5] == "cves" && len(seg) == 7:
		return "listOvalByCve"
	case seg[5] == "advisories" && len(seg) == 6:
		return "listOvalAdvisories"
	}
	return ""
}

// ovalHandler serves r through the full API, as serve does.
func ovalHandler(t *testing.T, r Reader) http.Handler {
	t.Helper()
	a, err := api.New(Register(r, slog.New(slog.DiscardHandler)))
	if err != nil {
		t.Fatal(err)
	}
	return a.Handler()
}

// parityGet asks h for path and returns the status and the body without
// its trailing newline. A body must be one line, so a golden line holds it
// whole.
func parityGet(t *testing.T, h http.Handler, path string) (status int, body []byte) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	b := rec.Body.Bytes()
	if len(b) > 0 {
		trimmed, ok := bytes.CutSuffix(b, []byte("\n"))
		if !ok || bytes.ContainsAny(trimmed, "\n\r\t") {
			t.Fatalf("GET %s: body %q is not one line ending in a newline", path, b)
		}
		b = trimmed
	}
	return rec.Code, slices.Clone(b)
}

// parityLine is one recorded answer.
type parityLine struct {
	Path   string
	Status int
	Body   []byte
}

// readParityGolden reads testdata/parity/<name>.golden: one
// "<path>\t<status>\t<body>" line per answer, in request order.
func readParityGolden(t *testing.T, name string) []parityLine {
	t.Helper()
	path := filepath.Join("testdata", "parity", name+".golden")
	b, err := os.ReadFile(path) //nolint:gosec // G304: a golden name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	var out []parityLine
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 64<<20)
	for n := 1; sc.Scan(); n++ {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			t.Fatalf("%s:%d: not <path>\\t<status>\\t<body>", path, n)
		}
		status, err := strconv.Atoi(parts[1])
		if err != nil || len(parts[1]) != 3 {
			t.Fatalf("%s:%d: status %q", path, n, parts[1])
		}
		out = append(out, parityLine{Path: parts[0], Status: status, Body: []byte(parts[2])})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// parityGoldenNames is every golden file the check expects, without
// .golden: one per configured item, and misc.
func parityGoldenNames() []string {
	var out []string
	for _, it := range NewSource(parityOVAL).Items() {
		out = append(out, it.Family+"-"+it.Release)
	}
	return append(out, "misc")
}

// parityEqual reports whether got answers as want did. Bytes must match,
// except that in a 200 of listOvalByPackage or listOvalByCve the arrays
// inside a definition whose order is unspecified today (goval's preloads
// read them with no ORDER BY) compare as multisets. The comparison decodes
// into generic JSON rather than the DTOs, so an unknown or dropped field,
// or a time written another way, still differs; the order of the
// definitions themselves, and of every other array, counts. The order of an
// object's keys does not, as with a re-marshal of the DTOs.
func parityEqual(op string, got, want []byte) bool {
	if bytes.Equal(got, want) {
		return true
	}
	if op != "listOvalByPackage" && op != "listOvalByCve" {
		return false
	}
	g, ok := canonicalDefinitions(op, got)
	if !ok {
		return false
	}
	w, ok := canonicalDefinitions(op, want)
	return ok && bytes.Equal(g, w)
}

// canonicalDefinitions re-marshals a 200 body of op with every
// unspecified-order array sorted by its elements' JSON.
func canonicalDefinitions(op string, body []byte) ([]byte, bool) {
	var v any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil || dec.More() {
		return nil, false
	}
	top, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	// Only the body of a 200 has these keys and no other, so a problem
	// body compares as bytes.
	key, allowed := "items", []string{"items", "nextCursor"}
	if op == "listOvalByCve" {
		key, allowed = "definitions", []string{"definitions"}
	}
	if _, ok := top[key]; !ok {
		return nil, false
	}
	for k := range top {
		if !slices.Contains(allowed, k) {
			return nil, false
		}
	}
	defs, ok := top[key].([]any)
	if !ok && top[key] != nil {
		return nil, false
	}
	for _, d := range defs {
		def, ok := d.(map[string]any)
		if !ok {
			return nil, false
		}
		sortJSONArray(def, "affectedPackages")
		sortJSONArray(def, "references")
		if adv, ok := def["advisory"].(map[string]any); ok {
			sortJSONArray(adv, "cves")
			sortJSONArray(adv, "bugzillas")
			if res, ok := adv["affectedResolutions"].([]any); ok {
				for _, r := range res {
					if m, ok := r.(map[string]any); ok {
						sortJSONArray(m, "components")
					}
				}
			}
			sortJSONArray(adv, "affectedResolutions")
			sortJSONArray(adv, "affectedCpes")
		}
	}
	out, err := json.Marshal(v)
	return out, err == nil
}

// sortJSONArray sorts m[key], when it is an array, by each element's JSON.
func sortJSONArray(m map[string]any, key string) {
	l, ok := m[key].([]any)
	if !ok {
		return
	}
	type elem struct {
		json string
		v    any
	}
	es := make([]elem, len(l))
	for i, v := range l {
		b, _ := json.Marshal(v) //nolint:errchkjson // decoded JSON always re-marshals
		es[i] = elem{string(b), v}
	}
	slices.SortFunc(es, func(a, b elem) int { return strings.Compare(a.json, b.json) })
	for i := range es {
		l[i] = es[i].v
	}
}

// The recorded goldens are exactly one file per configured item and misc,
// every line is well formed and in its item's file, and every seed was
// recorded in order, each followed only by its walk's further pages. Task 10
// replays every line, so this keeps the goldens and the seeds in step.
func TestParityGoldens(t *testing.T) {
	names := parityGoldenNames()
	files, err := filepath.Glob(filepath.Join("testdata", "parity", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimSuffix(filepath.Base(f), ".golden"))
	}
	if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(names))) {
		t.Fatalf("golden files %v, want %v", got, names)
	}

	want := map[string][]string{}
	for _, s := range paritySeeds(t) {
		want[parityFile(s)] = append(want[parityFile(s)], s)
	}
	for _, name := range names {
		seeds := want[name]
		lines := readParityGolden(t, name)
		if len(lines) == 0 {
			t.Errorf("%s.golden is empty", name)
		}
		next := 0
		for _, l := range lines {
			if f := parityFile(l.Path); f != name {
				t.Errorf("%s.golden holds %s, which belongs in %s.golden", name, l.Path, f)
			}
			if parityOp(l.Path) == "" && name != "misc" {
				t.Errorf("%s.golden: %s is no oval operation", name, l.Path)
			}
			if next < len(seeds) && l.Path == seeds[next] {
				next++
				continue
			}
			// A further page is the last seed's path with a cursor.
			path, query, _ := strings.Cut(l.Path, "?")
			if next == 0 || path != strings.SplitN(seeds[next-1], "?", 2)[0] || !strings.Contains(query, "cursor=") {
				t.Errorf("%s.golden: %s is neither the next seed nor a further page of the last", name, l.Path)
			}
		}
		if next != len(seeds) {
			t.Errorf("%s.golden recorded %d of its %d seeds; the next is %s", name, next, len(seeds), seeds[next])
		}
	}
}

// parityEqual compares the unspecified-order arrays inside a definition as
// multisets, and everything else, the order of definitions and of an
// advisory's cveIds included, byte for byte.
func TestParityEqual(t *testing.T) {
	def := func(id, pkgs, comps string) string {
		return `{"definitionId":"` + id + `","advisory":{"cves":[{"cveId":"CVE-2024-0001"},{"cveId":"CVE-2024-0002"}],` +
			`"bugzillas":[{"bugzillaId":"1"},{"bugzillaId":"2"}],` +
			`"affectedResolutions":[{"state":"Affected","components":[` + comps + `]},{"state":"Will not fix","components":["z","w"]}],` +
			`"affectedCpes":["a","b"]},` +
			`"affectedPackages":[` + pkgs + `],"references":[{"source":"CVE","refId":"CVE-2024-0001"},{"source":"RHSA","refId":"RHSA-1"}]}`
	}
	const (
		pa = `{"name":"a","version":"1","notFixedYet":false}`
		pb = `{"name":"b","version":"2","notFixedYet":false}`
	)
	page := func(defs ...string) []byte {
		return []byte(`{"items":[` + strings.Join(defs, ",") + `],"nextCursor":"x"}`)
	}
	cve := func(defs ...string) []byte {
		return []byte(`{"definitions":[` + strings.Join(defs, ",") + `]}`)
	}
	d1 := def("d1", pa+","+pb, `"x","y"`)
	d1Reordered := strings.NewReplacer(
		`{"cveId":"CVE-2024-0001"},{"cveId":"CVE-2024-0002"}`, `{"cveId":"CVE-2024-0002"},{"cveId":"CVE-2024-0001"}`,
		`["a","b"]`, `["b","a"]`,
		`{"bugzillaId":"1"},{"bugzillaId":"2"}`, `{"bugzillaId":"2"},{"bugzillaId":"1"}`,
		// The resolutions swap, and each one's components are reordered.
		`{"state":"Affected","components":["y","x"]},{"state":"Will not fix","components":["z","w"]}`,
		`{"state":"Will not fix","components":["w","z"]},{"state":"Affected","components":["y","x"]}`,
		`{"source":"CVE","refId":"CVE-2024-0001"},{"source":"RHSA","refId":"RHSA-1"}`, `{"source":"RHSA","refId":"RHSA-1"},{"source":"CVE","refId":"CVE-2024-0001"}`,
	).Replace(def("d1", pb+","+pa, `"y","x"`))
	d1Version := def("d1", pa+","+strings.Replace(pb, `"2"`, `"3"`, 1), `"x","y"`)
	d1Dup := def("d1", pa+","+pa, `"x","y"`)
	d2 := def("d2", pa, `"x"`)

	for _, tc := range []struct {
		name      string
		op        string
		got, want []byte
		equal     bool
	}{
		{"identical bytes", "listOvalAdvisories", []byte(`{"items":[]}`), []byte(`{"items":[]}`), true},
		{"every unspecified-order array reordered", "listOvalByPackage", page(d1Reordered, d2), page(d1, d2), true},
		{"the same reordered, by CVE", "listOvalByCve", cve(d2, d1Reordered), cve(d2, d1), true},
		{"a package's version changed", "listOvalByPackage", page(d1Version, d2), page(d1, d2), false},
		{"a member replaced by a duplicate", "listOvalByPackage", page(d1Dup, d2), page(d1, d2), false},
		{"definitions reordered", "listOvalByPackage", page(d2, d1), page(d1, d2), false},
		{"definitions reordered, by CVE", "listOvalByCve", cve(d2, d1), cve(d1, d2), false},
		{"nextCursor changed", "listOvalByPackage", []byte(strings.Replace(string(page(d1)), `"x"}`, `"y"}`, 1)), page(d1), false},
		{"an extra field", "listOvalByPackage", page(strings.Replace(d1Reordered, `"definitionId"`, `"extra":1,"definitionId"`, 1)), page(d1), false},
		{
			"advisory cveIds reordered", "listOvalAdvisories",
			[]byte(`{"items":[{"advisoryId":"A","cveIds":["CVE-2024-0002","CVE-2024-0001"]}]}`),
			[]byte(`{"items":[{"advisoryId":"A","cveIds":["CVE-2024-0001","CVE-2024-0002"]}]}`), false,
		},
		{"a problem body's fields reordered", "listOvalByPackage", []byte(`{"status":404,"title":"Not Found"}`), []byte(`{"title":"Not Found","status":404}`), false},
		{"a body with items and a status", "listOvalByCve", []byte(`{"definitions":[],"status":422}`), []byte(`{"status":422,"definitions":[]}`), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parityEqual(tc.op, tc.got, tc.want); got != tc.equal {
				t.Errorf("parityEqual(%q, %s, %s) = %v, want %v", tc.op, tc.got, tc.want, got, tc.equal)
			}
		})
	}
}

// parityOp names the operation a recorded path asks.
func TestParityOp(t *testing.T) {
	for path, want := range map[string]string{
		"/v1/oval/debian/12/packages/openssl?limit=1":   "listOvalByPackage",
		"/v1/oval/debian/12/cves/CVE-2024-0001?arch=x":  "listOvalByCve",
		"/v1/oval/debian/12/advisories?limit=2":         "listOvalAdvisories",
		"/v1/oval/debian/12/advisories/x":               "",
		"/v1/msrc/vulnerabilities/CVE-2024-0001":        "",
		"/v1/oval/suse-enterprise-server/15.7/packages": "",
	} {
		if got := parityOp(path); got != want {
			t.Errorf("parityOp(%q) = %q, want %q", path, got, want)
		}
	}
}
