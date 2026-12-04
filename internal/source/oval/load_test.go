package oval

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

var _ ingest.FileSource = (*Source)(nil)

func roots(rels ...string) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{DefinitionID: r}}}
	}
	return out
}

// Design D6: the definitions a load holds for its release, counting a SUSE
// release's service packs.
func TestDefinitionsFor(t *testing.T) {
	sles, oracle := familyByName("suse-enterprise-server"), familyByName("oracle")
	for _, tc := range []struct {
		f    *family
		rel  string
		in   []models.Root
		want int
	}{
		{oracle, "9", roots("9"), 1},
		{oracle, "8.9", roots("9"), 0},
		{oracle, "8.9", nil, 0},
		{oracle, "9", roots("9.1"), 0}, // no service packs outside SUSE
		{sles, "15", roots("15", "15.1", "15.7"), 3},
		{sles, "15", roots("15.7"), 1}, // a file holding only service packs
		{sles, "15", roots("15.x", "150", "16.1"), 0},
		{sles, "15.6", roots("15", "15.6", "15.6.1"), 1},
	} {
		if got := definitionsFor(tc.f, tc.rel, tc.in); got != tc.want {
			t.Errorf("definitionsFor(%s, %s, %d roots) = %d, want %d", tc.f.name, tc.rel, len(tc.in), got, tc.want)
		}
	}
}

// packRoots is a root per release, each with one definition holding n[i]
// affected packages.
func packRoots(rels []string, n []int) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{
			DefinitionID: r, AffectedPacks: make([]models.Package, n[i]),
		}}}
	}
	return out
}

// Design D7: the affected packages a load holds for its release, over the
// same roots definitionsFor selects.
func TestPackagesFor(t *testing.T) {
	sles, ubuntu := familyByName("suse-enterprise-server"), familyByName("ubuntu")
	for _, tc := range []struct {
		name string
		f    *family
		rel  string
		rels []string
		n    []int
		want int
	}{
		{"one root", ubuntu, "24.04", []string{"24.04"}, []int{3}, 3},
		{"definitions without packages", ubuntu, "24.04", []string{"24.04"}, []int{0}, 0},
		{"other releases are ignored", ubuntu, "24.04", []string{"22.04"}, []int{5}, 0},
		{"no roots", ubuntu, "24.04", nil, nil, 0},
		{"service packs are summed", sles, "15", []string{"15", "15.1", "15.7"}, []int{1, 2, 4}, 7},
		{"only service packs", sles, "15", []string{"15.7"}, []int{2}, 2},
		{"service packs of other releases", sles, "15", []string{"15.x", "150", "16.1"}, []int{1, 1, 1}, 0},
		{"no service packs outside SUSE", ubuntu, "24", []string{"24.04"}, []int{4}, 0},
	} {
		in := packRoots(tc.rels, tc.n)
		if got := packagesFor(tc.f, tc.rel, in); got != tc.want {
			t.Errorf("%s: packagesFor(%s, %s) = %d, want %d", tc.name, tc.f.name, tc.rel, got, tc.want)
		}
	}
}

// fix-oval-read-consistency design D4: a root holding one definition ID
// twice fails the load, naming the family, the release and the ID; the same
// ID in two roots, and no repeat at all, pass.
func TestUniqueDefinitionIDs(t *testing.T) {
	sles, debian := familyByName("suse-enterprise-server"), familyByName("debian")
	root := func(rel string, ids ...string) models.Root {
		r := models.Root{OSVersion: rel}
		for _, id := range ids {
			r.Definitions = append(r.Definitions, models.Definition{DefinitionID: id})
		}
		return r
	}

	err := uniqueDefinitionIDs(debian, "12", []models.Root{root("12", "oval:a", "oval:b", "oval:a")})
	if err == nil {
		t.Fatal("a repeat in one root passed")
	}
	for _, want := range []string{"debian", "12", "oval:a"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}

	err = uniqueDefinitionIDs(sles, "15", []models.Root{root("15", "oval:a"), root("15.6", "oval:a", "oval:b"), root("15.7", "oval:b", "oval:b")})
	if err == nil || !strings.Contains(err.Error(), "oval:b") || !strings.Contains(err.Error(), "15.7") {
		t.Errorf("a repeat in service pack 15.7: %v, want an error naming oval:b and 15.7", err)
	}

	if err := uniqueDefinitionIDs(sles, "15", []models.Root{root("15", "oval:a"), root("15.6", "oval:a")}); err != nil {
		t.Errorf("the same ID in two roots: %v, want nil", err)
	}
	if err := uniqueDefinitionIDs(debian, "12", []models.Root{root("12", "oval:a", "oval:b")}); err != nil {
		t.Errorf("no repeats: %v, want nil", err)
	}
	if err := uniqueDefinitionIDs(debian, "12", nil); err != nil {
		t.Errorf("no roots: %v, want nil", err)
	}
}

// fakeInserter records, at each InsertOval, whether every earlier root was
// already dropped and whether the current one is whole, and fails on the
// call numbered failAt (1-based; 0 never).
type fakeInserter struct {
	all     []models.Root
	failAt  int
	calls   []string
	stale   []string
	partial []string
}

func (f *fakeInserter) InsertOval(r *models.Root) error {
	f.calls = append(f.calls, r.OSVersion)
	n := len(f.calls)
	for i := range n - 1 {
		if !reflect.DeepEqual(f.all[i], models.Root{}) {
			f.stale = append(f.stale, fmt.Sprintf("root %d still held at call %d", i, n))
		}
	}
	if len(r.Definitions) != 1 || r.Definitions[0].DefinitionID != r.OSVersion {
		f.partial = append(f.partial, r.OSVersion)
	}
	if n == f.failAt {
		return errors.New("boom")
	}
	return nil
}

// bound-ingest-memory D3: insertRoots stores the roots in order and drops
// each once stored, so an inserted service pack can be collected while the
// next one inserts; a failure stops it and leaves the rest untouched.
func TestInsertRootsDropsStored(t *testing.T) {
	sles := familyByName("suse-enterprise-server")
	rels := []string{"15", "15.1", "15.2", "15.3", "15.4"}

	t.Run("all stored", func(t *testing.T) {
		rs := roots(rels...)
		f := &fakeInserter{all: rs}
		if err := insertRoots(f, sles, "15", rs); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(f.calls, rels) {
			t.Errorf("inserted %v, want %v in order", f.calls, rels)
		}
		if len(f.stale) > 0 || len(f.partial) > 0 {
			t.Errorf("stale %v, partial %v; want every earlier root dropped and each root whole", f.stale, f.partial)
		}
		for i, r := range rs {
			if !reflect.DeepEqual(r, models.Root{}) {
				t.Errorf("root %d (%s) still held after the inserts", i, rels[i])
			}
		}
	})

	t.Run("third root fails", func(t *testing.T) {
		rs := roots(rels...)
		f := &fakeInserter{all: rs, failAt: 3}
		err := insertRoots(f, sles, "15", rs)
		if err == nil {
			t.Fatal("a failed insert returned nil")
		}
		for _, want := range []string{"suse-enterprise-server", "release 15.2", "boom"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not name %s", err, want)
			}
		}
		if !slices.Equal(f.calls, rels[:3]) {
			t.Errorf("inserted %v, want %v", f.calls, rels[:3])
		}
		if len(f.stale) > 0 {
			t.Errorf("stale: %v", f.stale)
		}
		for i := 2; i < len(rs); i++ {
			if rs[i].OSVersion != rels[i] {
				t.Errorf("root %d = %+v, want %s untouched", i, rs[i], rels[i])
			}
		}
	})
}

// filesStep is a fetch step that returns files, whatever the release. Each
// call returns its own slice, as a real fetch does: a build step may clear a
// parsed file's Body (bound-ingest-memory design D2), which must not reach
// the next call.
func filesStep(files ...fetchFile) FetchStep {
	return func(string) (Fetched, error) { return Fetched{Files: slices.Clone(files)}, nil }
}

// failStep is a fetch step that fails as a missing URL does.
func failStep(msg string) FetchStep {
	return func(string) (Fetched, error) { return Fetched{}, errors.New(msg) }
}

// discard is a logger for ingest.Run that drops every line.
var discard = slog.New(slog.DiscardHandler)

// slesOnly is sources.oval with SUSE Linux Enterprise Server 15 alone.
var slesOnly = config.OVALSource{SUSE: config.OVALSUSE{SUSEEnterpriseServer: []string{"15"}}}

// loadWith does for one item of src what ingest.Run does: a build, LoadFile,
// then Publish on success and Discard otherwise. It returns LoadFile's error.
func loadWith(t *testing.T, root string, src *Source, family, rel string) error {
	t.Helper()
	ctx := context.Background()
	it := ingest.Item{Family: family, Release: rel, Enabled: true}
	b, err := store.NewBuild(ctx, root, Name, src.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	m, err := src.LoadFile(ctx, b, it)
	if err != nil {
		if derr := b.Discard(); derr != nil {
			t.Fatal(derr)
		}
		return err
	}
	m.Module, m.Item, m.SchemaVersion, m.CodeVersion = Name, src.StoreItem(it), src.SchemaVersion(), "test"
	if err := b.Publish(ctx, m); err != nil {
		t.Fatal(err)
	}
	return nil
}

// loadFile loads family/rel into root with family's fetch step replaced by
// step.
func loadFile(t *testing.T, root, family, rel string, step FetchStep) error {
	t.Helper()
	return loadWith(t, root, NewSource(defaultOVAL, WithFetchSteps(map[string]FetchStep{family: step})), family, rel)
}

func mustLoadFile(t *testing.T, root, family, rel string, step FetchStep) {
	t.Helper()
	if err := loadFile(t, root, family, rel, step); err != nil {
		t.Fatalf("load %s/%s: %v", family, rel, err)
	}
}

// publishParity loads every parityLoads release through LoadFile into a new
// temporary storage.dir, publishes each as ingest does, and returns the
// directory: <dir>/oval/<family>-<release> holds each release's generation.
func publishParity(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, l := range parityLoads {
		src := NewSource(parityOVAL, WithFetchSteps(map[string]FetchStep{l.Family: l.Step(t)}))
		if err := loadWith(t, root, src, l.Family, l.Release); err != nil {
			t.Fatalf("load %s/%s: %v", l.Family, l.Release, err)
		}
	}
	return root
}

// generation is the file CURRENT names for family/rel, or "" when nothing is
// published.
func generation(t *testing.T, root, family, rel string) string {
	t.Helper()
	m, err := store.Current(context.Background(), root, Name, storeItem(family, rel))
	if errors.Is(err, store.ErrNotPublished) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return m.Generation
}

// openItem opens family/rel's published generation read-only.
func openItem(t *testing.T, root, family, rel string) *sql.DB {
	t.Helper()
	gen := generation(t, root, family, rel)
	if gen == "" {
		t.Fatalf("%s/%s: nothing published", family, rel)
	}
	path := filepath.Join(store.ItemDir(root, Name, storeItem(family, rel)), gen)
	db, err := sql.Open(store.Driver, "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// eachRow runs query on db and calls scan for each row.
func eachRow(t *testing.T, db *sql.DB, query string, scan func(*sql.Rows)) {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }() // read-only: a close error loses nothing
	for rows.Next() {
		scan(rows)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

// storedModels is every definition row of db, decompressed, by (os_version,
// def_id).
func storedModels(t *testing.T, db *sql.DB) map[[2]string][]byte {
	t.Helper()
	out := map[[2]string][]byte{}
	eachRow(t, db, `SELECT os_version, def_id, model FROM definition`, func(rows *sql.Rows) {
		var rel, id string
		var model []byte
		if err := rows.Scan(&rel, &id, &model); err != nil {
			t.Fatal(err)
		}
		raw, err := store.Decompress(model)
		if err != nil {
			t.Fatalf("%s %s: %v", rel, id, err)
		}
		out[[2]string{rel, id}] = raw
	})
	return out
}

// storedDefs lists family/rel's published definitions as "def_id title", by
// os_version, sorted.
func storedDefs(t *testing.T, root, family, rel string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for k, raw := range storedModels(t, openItem(t, root, family, rel)) {
		var d struct{ Title string }
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatalf("%v: %v", k, err)
		}
		out[k[0]] = append(out[k[0]], k[1]+" "+d.Title)
	}
	for _, v := range out {
		slices.Sort(v)
	}
	return out
}

// tempFiles lists the build files left in family/rel's item directory.
func tempFiles(t *testing.T, root, family, rel string) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(store.ItemDir(root, Name, storeItem(family, rel)), ".*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// records returns every status record ingest wrote under storageDir, by
// source/family/release.
func records(t *testing.T, storageDir string) map[string]status.Record {
	t.Helper()
	recs, err := status.Files{Dir: filepath.Join(storageDir, "status")}.List()
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]status.Record, len(recs))
	for _, r := range recs {
		out[strings.Join([]string{r.Source, r.Feed, r.Release}, "/")] = r
	}
	return out
}

// countRoots records each afterRootWritten call in calls, and fails the call
// for failAt (never when empty).
func countRoots(t *testing.T, calls *[]string, failAt string) {
	t.Helper()
	afterRootWritten = func(osVersion string) error {
		*calls = append(*calls, osVersion)
		if osVersion == failAt {
			return errors.New("disk full")
		}
		return nil
	}
	t.Cleanup(func() { afterRootWritten = nil })
}

// captureLog sends slog.Default's lines to the returned buffer, as JSON,
// until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	saved := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(saved) })
	return &buf
}

// definitionCount is the number of definitions roots hold.
func definitionCount(roots []models.Root) int64 {
	var n int64
	for _, r := range roots {
		n += int64(len(r.Definitions))
	}
	return n
}

// The file source identity: ingest refuses a source that is both kinds.
func TestFileSourceIdentity(t *testing.T) {
	src := NewSource(defaultOVAL)
	if _, ok := any(src).(ingest.DBSource); ok {
		t.Error("*Source is an ingest.DBSource, want a file source only")
	}
	if err := ingest.CheckSources([]ingest.Source{src}); err != nil {
		t.Error(err)
	}
	it := ingest.Item{Family: "suse-enterprise-server", Release: "15"}
	if src.StoreItem(it) != "suse-enterprise-server-15" || src.SchemaVersion() != storeSchemaVersion {
		t.Errorf("StoreItem, SchemaVersion = %q, %d; want suse-enterprise-server-15, %d", src.StoreItem(it), src.SchemaVersion(), storeSchemaVersion)
	}
}

// Spec section 3 and O4: a configured SUSE release is one item holding every
// root its glue builds, published as one generation whose meta names the
// module, the item, goval's version and the definitions written.
func TestLoadFilePublishesEveryRoot(t *testing.T) {
	root := t.TempDir()
	src := NewSource(slesOnly, WithFetchSteps(map[string]FetchStep{
		"suse-enterprise-server": func(string) (Fetched, error) { return slesSamples(t), nil },
	}))
	res, err := ingest.Run(context.Background(), src, src.Items(), ingest.Options{StorageDir: root, CodeVersion: "test", Logger: discard})
	if err != nil || res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("run = %+v, %v; want one item loaded", res, err)
	}
	roots, err := familyByName("suse-enterprise-server").build("15", slesSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	m, err := store.Current(context.Background(), root, Name, "suse-enterprise-server-15")
	if err != nil {
		t.Fatal(err)
	}
	if m.Module != "oval" || m.Item != "suse-enterprise-server-15" || m.SchemaVersion != storeSchemaVersion ||
		m.UpstreamVersion != upstreamVersion() || m.Records != definitionCount(roots) {
		t.Errorf("meta = %+v; want module oval, item suse-enterprise-server-15, schema %d, upstream %s, %d records",
			m, storeSchemaVersion, upstreamVersion(), definitionCount(roots))
	}
	if got := slices.Sorted(maps.Keys(storedDefs(t, root, "suse-enterprise-server", "15"))); !slices.Equal(got, []string{"15", "15.6", "15.7"}) {
		t.Errorf("os_versions = %v, want [15 15.6 15.7]", got)
	}
}

// Spec section 2: each row's model is json.Marshal of the definition the
// build returned, in canonical order, for every parity release.
func TestLoadFileStoresModels(t *testing.T) {
	root := publishParity(t)
	for _, l := range parityLoads {
		t.Run(l.Family+"-"+l.Release, func(t *testing.T) {
			fetched, err := l.Step(t)(l.Release)
			if err != nil {
				t.Fatal(err)
			}
			roots, err := familyByName(l.Family).build(l.Release, fetched)
			if err != nil {
				t.Fatal(err)
			}
			got := storedModels(t, openItem(t, root, l.Family, l.Release))
			if int64(len(got)) != definitionCount(roots) {
				t.Errorf("%d rows, want %d", len(got), definitionCount(roots))
			}
			for _, r := range roots {
				for i := range r.Definitions {
					d := &r.Definitions[i]
					canonicalOrder(r.Family, d)
					want, err := json.Marshal(d)
					if err != nil {
						t.Fatal(err)
					}
					if g := got[[2]string{r.OSVersion, d.DefinitionID}]; !bytes.Equal(g, want) {
						t.Errorf("%s %s: model\n got %s\nwant %s", r.OSVersion, d.DefinitionID, g, want)
					}
				}
			}
		})
	}
}

// capturing are the families whose definitions keep their published element
// (spec section 3, "Source records").
var capturing = []string{"debian", "ubuntu", "redhat", "oracle", "suse-enterprise-server", "opensuse-leap"}

// Spec section 3: the OVAL-format families store each definition's element
// as published, with its SHA-256; alpine, amazon and fedora store NULL for
// both.
func TestLoadFileStoresSources(t *testing.T) {
	root := publishParity(t)
	for _, l := range parityLoads {
		t.Run(l.Family+"-"+l.Release, func(t *testing.T) {
			want := slices.Contains(capturing, l.Family)
			n := 0
			eachRow(t, openItem(t, root, l.Family, l.Release), `SELECT def_id, source, source_sha256 FROM definition`, func(rows *sql.Rows) {
				var id string
				var src []byte
				var sum sql.NullString
				if err := rows.Scan(&id, &src, &sum); err != nil {
					t.Fatal(err)
				}
				n++
				if !want {
					if src != nil || sum.Valid {
						t.Errorf("%s: source %d bytes, sha %v; want NULL for both", id, len(src), sum)
					}
					return
				}
				raw, err := store.Decompress(src)
				if err != nil {
					t.Fatalf("%s: %v", id, err)
				}
				h := sha256.Sum256(raw)
				if !sum.Valid || sum.String != hex.EncodeToString(h[:]) {
					t.Errorf("%s: source_sha256 %v does not match the stored element", id, sum)
				}
				if !bytes.Contains(raw, []byte(`id="`+id+`"`)) {
					t.Errorf("%s: stored element is not this definition's: %.80s", id, raw)
				}
			})
			if n == 0 {
				t.Fatal("no definition rows")
			}
		})
	}
}

// Task 7's contract: a body whose definitions cannot be captured as
// published (here a declared ISO-8859-1, which the Debian build reads
// through a charset reader) still loads, with NULL sources and a warning
// naming the item.
func TestLoadFileWithoutSourcesStoresNull(t *testing.T) {
	logs := captureLog(t)
	root := t.TempDir()
	f := withBody(t, sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL),
		"<?xml version='1.0' encoding='utf-8'?>", "<?xml version='1.0' encoding='ISO-8859-1'?>")
	mustLoadFile(t, root, "debian", "12", filesStep(f))
	n := 0
	eachRow(t, openItem(t, root, "debian", "12"), `SELECT def_id FROM definition WHERE source IS NULL AND source_sha256 IS NULL`, func(*sql.Rows) { n++ })
	if n != 5 {
		t.Errorf("%d definitions with NULL sources, want all 5", n)
	}
	var warned bool
	for line := range strings.SplitSeq(logs.String(), "\n") {
		if strings.Contains(line, `"level":"WARN"`) && strings.Contains(line, `"item":"debian/12"`) && strings.Contains(line, "ISO-8859-1") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("no warning naming debian/12 and the encoding:\n%s", logs)
	}
}

// Task 7's contract: any other capture error fails the item. Trailing bytes
// after the document end pass the build, which decodes one element, but not
// the capture, which reads to the end.
func TestLoadFileCaptureErrorFails(t *testing.T) {
	root := t.TempDir()
	f := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	f.Body = append(slices.Clone(f.Body), []byte("\n<oops")...)
	if _, err := familyByName("debian").build("12", Fetched{Files: []fetchFile{f}}); err != nil {
		t.Fatalf("the build rejects the body too (%v); the test proves nothing", err)
	}
	err := loadFile(t, root, "debian", "12", filesStep(f))
	if err == nil || !strings.Contains(err.Error(), "capture") || !strings.Contains(err.Error(), "debian 12") {
		t.Fatalf("error = %v, want a capture failure naming debian 12", err)
	}
	if g := generation(t, root, "debian", "12"); g != "" {
		t.Errorf("a failed capture published %s", g)
	}
}

// Owner decision O4 (Review focus 2): a reload that fails on its last root,
// after every earlier root's rows are in the build, publishes nothing. Every
// root keeps the first load's titles, CURRENT is unchanged, and the item is
// recorded unavailable with an error naming the root.
func TestLoadFileFailingRootKeepsEveryRoot(t *testing.T) {
	root := t.TempDir()
	good := slesSamples(t).Files[0]
	run := func(f fetchFile) ingest.Result {
		t.Helper()
		src := NewSource(slesOnly, WithFetchSteps(map[string]FetchStep{"suse-enterprise-server": filesStep(f)}))
		res, err := ingest.Run(context.Background(), src, src.Items(), ingest.Options{StorageDir: root, CodeVersion: "test", Logger: discard})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := run(good); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("first run = %+v", res)
	}
	before, gen := storedDefs(t, root, "suse-enterprise-server", "15"), generation(t, root, "suse-enterprise-server", "15")

	reload := withBody(t, good, `<title>CVE-2011-2513</title>`, `<title>NEW CVE-2011-2513</title>`)
	reload = withBody(t, reload, `<title>CVE-2017-15612</title>`, `<title>NEW CVE-2017-15612</title>`)
	var calls []string
	countRoots(t, &calls, "15.7")
	if res := run(reload); res != (ingest.Result{Failed: 1}) {
		t.Fatalf("reload = %+v, want one item failed", res)
	}
	if !slices.Equal(calls, []string{"15", "15.6", "15.7"}) {
		t.Errorf("roots written before the failure = %v, want [15 15.6 15.7]", calls)
	}
	if g := generation(t, root, "suse-enterprise-server", "15"); g != gen {
		t.Errorf("CURRENT names %s, want the first load's %s", g, gen)
	}
	if after := storedDefs(t, root, "suse-enterprise-server", "15"); !maps.EqualFunc(after, before, slices.Equal) {
		t.Errorf("published definitions changed:\n got %v\nwant %v", after, before)
	}
	if left := tempFiles(t, root, "suse-enterprise-server", "15"); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
	rec, ok := records(t, root)["oval/suse-enterprise-server/15"]
	if !ok || !strings.Contains(rec.LastError, "15.7") || !strings.Contains(rec.LastError, "disk full") {
		t.Fatalf("record = %+v, %v; want an error naming 15.7", rec, ok)
	}
	item := status.Item{Source: Name, Feed: "suse-enterprise-server", Release: "15", Enabled: true}
	if st := status.Derive(t.Context(), item, &rec, time.Hour, time.Now()); st != status.Unavailable {
		t.Errorf("status = %s, want %s", st, status.Unavailable)
	}
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Missing URL", at the store. A failed fetch keeps
// the published generation.
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	mustLoadFile(t, root, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	gen := generation(t, root, "debian", "12")
	err := loadFile(t, root, "debian", "12", failStep("Failed to HTTP GET. url: https://www.debian.org/..., response: 404"))
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("error = %v, want the fetch's 404", err)
	}
	if g := generation(t, root, "debian", "12"); g != gen {
		t.Errorf("CURRENT names %s after a failed fetch, want %s", g, gen)
	}
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Release the feed does not hold" (design D6). Oracle's file holds no 8.9,
// so the load fails before writing a row: nothing is published for 8.9, no
// build file is left, and the other items keep their generations.
func TestLoadFileEmptyFailsBeforeWrite(t *testing.T) {
	root := t.TempDir()
	step := filesStep(oracleSamples(t).Files...)
	mustLoadFile(t, root, "oracle", "9", step)
	mustLoadFile(t, root, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	oracle9, debian12 := generation(t, root, "oracle", "9"), generation(t, root, "debian", "12")

	var calls []string
	countRoots(t, &calls, "")
	err := loadFile(t, root, "oracle", "8.9", step)
	if err == nil || !strings.Contains(err.Error(), "no definitions loaded for oracle 8.9") {
		t.Fatalf("error = %v, want \"no definitions loaded for oracle 8.9\"", err)
	}
	if len(calls) > 0 {
		t.Errorf("roots written before the check failed: %v", calls)
	}
	if g := generation(t, root, "oracle", "8.9"); g != "" {
		t.Errorf("oracle/8.9 published %s", g)
	}
	if left := tempFiles(t, root, "oracle", "8.9"); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
	if generation(t, root, "oracle", "9") != oracle9 || generation(t, root, "debian", "12") != debian12 {
		t.Error("an empty load changed another item's generation")
	}
}

// unknownPhraseUbuntu is the Ubuntu sample with every criterion's
// package phrase replaced by one the converter does not know, as a change in
// Canonical's wording would.
func unknownPhraseUbuntu(t *testing.T) fetchFile {
	t.Helper()
	f := sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)
	for _, phrase := range []string{
		"source package in noble, might be affected and may need fixing.",
		"source package in noble, is affected and has been fixed",
		"source package in noble, is affected and may need fixing.",
	} {
		f.Body = bytes.ReplaceAll(f.Body, []byte(phrase), []byte("package in noble, is subject to a new phrase"))
	}
	return f
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Definitions without packages" (design D7, CR-013). Over a published
// ubuntu/24.04, a feed whose criteria all use an unknown phrase builds
// definitions with no package, so the load fails before any write.
func TestLoadFileNoPackagesFails(t *testing.T) {
	root := t.TempDir()
	mustLoadFile(t, root, "ubuntu", "24.04", filesStep(sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)))
	gen := generation(t, root, "ubuntu", "24.04")
	var calls []string
	countRoots(t, &calls, "")
	err := loadFile(t, root, "ubuntu", "24.04", filesStep(unknownPhraseUbuntu(t)))
	if err == nil || !strings.Contains(err.Error(), "no affected packages loaded for ubuntu 24.04") {
		t.Fatalf("error = %v, want \"no affected packages loaded for ubuntu 24.04\"", err)
	}
	if len(calls) > 0 {
		t.Errorf("roots written before the check failed: %v", calls)
	}
	if g := generation(t, root, "ubuntu", "24.04"); g != gen {
		t.Errorf("CURRENT names %s, want %s", g, gen)
	}
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario "Some
// definitions without packages". The Debian 12 sample has one definition
// without a package among its five; the load stores all five, and package
// rows for the other four.
func TestLoadFileKeepsDefinitionsWithoutPackages(t *testing.T) {
	root := t.TempDir()
	mustLoadFile(t, root, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	if got := len(storedDefs(t, root, "debian", "12")["12"]); got != 5 {
		t.Errorf("debian/12 stored %d definitions, want 5", got)
	}
	var withPackages int
	if err := openItem(t, root, "debian", "12").QueryRowContext(context.Background(), `SELECT count(DISTINCT def_id) FROM package`).Scan(&withPackages); err != nil {
		t.Fatal(err)
	}
	if withPackages != 4 {
		t.Errorf("%d definitions have package rows, want 4", withPackages)
	}
}

// repeatedDefinitionID is the first definition of debian/12's sample, which
// withRepeatedDefinition repeats.
const repeatedDefinitionID = "oval:org.debian:def:71475824035904533640313774911074609996"

// withRepeatedDefinition returns r with its first <definition> element
// written twice, one after the other.
func withRepeatedDefinition(t *testing.T, r fetchFile) fetchFile {
	t.Helper()
	body := string(r.Body)
	start := strings.Index(body, `<definition id="`+repeatedDefinitionID+`"`)
	end := strings.Index(body, "</definition>")
	if start < 0 || end < start {
		t.Fatalf("%s has no definition %s first", r.URL, repeatedDefinitionID)
	}
	end += len("</definition>")
	r.Body = []byte(body[:end] + "\n" + body[start:end] + body[end:])
	return r
}

// Spec oval-source, "An OVAL load with a repeated definition ID fails":
// scenario "Repeated definition ID" (fix-oval-read-consistency design D4).
// A reload of debian/12 whose feed repeats a definition fails before any
// write, naming debian, 12 and the ID; CURRENT is unchanged.
func TestLoadFileRepeatedDefinitionIDFails(t *testing.T) {
	root := t.TempDir()
	good := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	mustLoadFile(t, root, "debian", "12", filesStep(good))
	gen := generation(t, root, "debian", "12")
	err := loadFile(t, root, "debian", "12", filesStep(withRepeatedDefinition(t, good)))
	if err == nil {
		t.Fatal("a load with a repeated definition ID succeeded")
	}
	for _, want := range []string{"debian", "12", repeatedDefinitionID} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
	if g := generation(t, root, "debian", "12"); g != gen {
		t.Errorf("CURRENT names %s, want %s", g, gen)
	}
}

// Spec section 2: a CVE ID outside the API's form gets no cve row, which no
// lookup could reach, and is counted in the load log. The advisory row and
// the model keep it, as goval's GetAdvisories and preloads do.
func TestLoadFileSkipsInvalidCveIDs(t *testing.T) {
	logs := captureLog(t)
	ctx, _, b := newSchemaDB(t)
	roots := []models.Root{{Family: ovalconfig.Debian, OSVersion: "12", Definitions: []models.Definition{{
		DefinitionID:  "oval:test:def:1",
		AffectedPacks: []models.Package{{Name: "p"}},
		Advisory:      models.Advisory{Cves: []models.Cve{{CveID: "CVE-2024-XXXX"}, {CveID: "CVE-2024-1234"}, {CveID: "CVE-2024-1234"}}},
		Debian:        &models.Debian{DSA: "DSA-1"},
	}}}}
	n, err := writeRoots(ctx, b.DB, roots, nil)
	if err != nil || n != 1 {
		t.Fatalf("writeRoots = %d, %v; want 1 definition", n, err)
	}
	var cves, advisories []string
	eachRow(t, b.DB, `SELECT cve_id FROM cve ORDER BY 1`, func(rows *sql.Rows) {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		cves = append(cves, id)
	})
	eachRow(t, b.DB, `SELECT advisory_id || ' ' || cve_id FROM advisory ORDER BY 1`, func(rows *sql.Rows) {
		var a string
		if err := rows.Scan(&a); err != nil {
			t.Fatal(err)
		}
		advisories = append(advisories, a)
	})
	if !slices.Equal(cves, []string{"CVE-2024-1234"}) {
		t.Errorf("cve rows = %v, want [CVE-2024-1234]", cves)
	}
	if want := []string{"DSA-1 CVE-2024-1234", "DSA-1 CVE-2024-XXXX"}; !slices.Equal(advisories, want) {
		t.Errorf("advisory rows = %v, want %v", advisories, want)
	}
	var d models.Definition
	if err := json.Unmarshal(storedModels(t, b.DB)[[2]string{"12", "oval:test:def:1"}], &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Advisory.Cves) != 3 || !slices.ContainsFunc(d.Advisory.Cves, func(c models.Cve) bool { return c.CveID == "CVE-2024-XXXX" }) {
		t.Errorf("model CVEs = %+v, want all three as built", d.Advisory.Cves)
	}
	var summary bool
	for line := range strings.SplitSeq(logs.String(), "\n") {
		if strings.Contains(line, `"level":"INFO"`) && strings.Contains(line, `"skipped_cves":1`) {
			summary = true
		}
	}
	if !summary {
		t.Errorf("no INFO line counting one skipped CVE:\n%s", logs)
	}
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Reload". Each item is its own file: reloading
// debian/12 publishes a new generation holding the reload's definitions, and
// leaves oracle/9's directory as it was.
func TestLoadFileItemsAreSeparate(t *testing.T) {
	root := t.TempDir()
	good := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	debian := filesStep(withBody(t, good, "<title>CVE-2001-1534 apache2</title>", "<title>NEW CVE-2001-1534 apache2</title>"))
	mustLoadFile(t, root, "debian", "12", filesStep(good))
	mustLoadFile(t, root, "oracle", "9", filesStep(oracleSamples(t).Files...))
	dir := func() []string {
		entries, err := os.ReadDir(store.ItemDir(root, Name, "oracle-9"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}
	debianGen, oracleFiles := generation(t, root, "debian", "12"), dir()
	mustLoadFile(t, root, "debian", "12", debian)
	if generation(t, root, "debian", "12") == debianGen {
		t.Error("the reload published no new debian/12 generation")
	}
	if defs := storedDefs(t, root, "debian", "12")["12"]; len(defs) != 5 || !slices.ContainsFunc(defs, func(d string) bool { return strings.HasSuffix(d, " NEW CVE-2001-1534 apache2") }) {
		t.Errorf("debian/12 after the reload = %v, want the reload's five definitions", defs)
	}
	if got := dir(); !slices.Equal(got, oracleFiles) {
		t.Errorf("oracle-9 holds %v after reloading debian/12, want %v", got, oracleFiles)
	}
}

// bound-ingest-memory D3: writeRoots writes the roots in order and drops
// each once written, so a written service pack can be collected while the
// next one is written; a failure stops it and leaves the rest untouched.
func TestWriteRootsDropsStored(t *testing.T) {
	rels := []string{"15", "15.1", "15.2", "15.3", "15.4"}
	write := func(t *testing.T, failAt string) ([]models.Root, []string, []string, error) {
		t.Helper()
		ctx, _, b := newSchemaDB(t)
		rs := roots(rels...)
		var calls, stale []string
		afterRootWritten = func(v string) error {
			calls = append(calls, v)
			n := len(calls)
			for i := range n - 1 {
				if !reflect.DeepEqual(rs[i], models.Root{}) {
					stale = append(stale, fmt.Sprintf("root %d still held at call %d", i, n))
				}
			}
			if rs[n-1].OSVersion != v || len(rs[n-1].Definitions) != 1 {
				stale = append(stale, fmt.Sprintf("root %d is not whole at its call", n-1))
			}
			if v == failAt {
				return errors.New("boom")
			}
			return nil
		}
		t.Cleanup(func() { afterRootWritten = nil })
		_, err := writeRoots(ctx, b.DB, rs, nil)
		return rs, calls, stale, err
	}

	t.Run("all written", func(t *testing.T) {
		rs, calls, stale, err := write(t, "")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(calls, rels) || len(stale) > 0 {
			t.Errorf("written %v, stale %v; want %v in order, each dropped once written", calls, stale, rels)
		}
		for i, r := range rs {
			if !reflect.DeepEqual(r, models.Root{}) {
				t.Errorf("root %d (%s) still held after the writes", i, rels[i])
			}
		}
	})

	t.Run("third root fails", func(t *testing.T) {
		rs, calls, stale, err := write(t, "15.2")
		if err == nil || !strings.Contains(err.Error(), "release 15.2") || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("error = %v, want one naming release 15.2 and boom", err)
		}
		if !slices.Equal(calls, rels[:3]) || len(stale) > 0 {
			t.Errorf("written %v, stale %v; want %v", calls, stale, rels[:3])
		}
		for i := 2; i < len(rs); i++ {
			if rs[i].OSVersion != rels[i] {
				t.Errorf("root %d = %+v, want %s untouched", i, rs[i], rels[i])
			}
		}
	})
}

// tableRows is every row of the four tables of db, as text, sorted.
func tableRows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	var out []string
	for _, q := range []string{
		`SELECT 'definition', os_version, def_id, hex(model), coalesce(source_sha256, '') FROM definition`,
		`SELECT 'package', os_version, name, def_id, arch FROM package`,
		`SELECT 'cve', os_version, cve_id, def_id, '' FROM cve`,
		`SELECT 'advisory', os_version, advisory_id, cve_id, '' FROM advisory`,
	} {
		eachRow(t, db, q, func(rows *sql.Rows) {
			var a, b, c, d, e string
			if err := rows.Scan(&a, &b, &c, &d, &e); err != nil {
				t.Fatal(err)
			}
			out = append(out, strings.Join([]string{a, b, c, d, e}, " "))
		})
	}
	slices.Sort(out)
	return out
}

// Every row is stored whatever the insert batch size: a batch per row, and
// batches that end inside a definition's packages.
func TestLoadFileAcrossBatches(t *testing.T) {
	saved := insertBatch
	t.Cleanup(func() { insertBatch = saved })
	var want []string
	for _, size := range []int{saved, 1, 7} {
		insertBatch = size
		root := t.TempDir()
		mustLoadFile(t, root, "suse-enterprise-server", "15", filesStep(slesSamples(t).Files[0]))
		got := tableRows(t, openItem(t, root, "suse-enterprise-server", "15"))
		if size == saved {
			want = got
			continue
		}
		if !slices.Equal(got, want) {
			t.Errorf("batch size %d stored %d rows that differ from the default size's %d", size, len(got), len(want))
		}
	}
}

// deterministicBuilds is how often TestBuildDeterministic builds each
// release: map iteration order is random per range, so a pass by chance must
// be unlikely, not merely possible.
const deterministicBuilds = 25

// The stored model must not depend on map iteration order in the build:
// every parity release, built deterministicBuilds times, marshals each
// definition to the same bytes after canonicalOrder.
func TestBuildDeterministic(t *testing.T) {
	for _, l := range parityLoads {
		t.Run(l.Family+"-"+l.Release, func(t *testing.T) {
			step := l.Step(t)
			f := familyByName(l.Family)
			var first map[[2]string][]byte
			for i := range deterministicBuilds {
				fetched, err := step(l.Release)
				if err != nil {
					t.Fatal(err)
				}
				roots, err := f.build(l.Release, fetched)
				if err != nil {
					t.Fatal(err)
				}
				got := map[[2]string][]byte{}
				for _, r := range roots {
					for j := range r.Definitions {
						canonicalOrder(r.Family, &r.Definitions[j])
						raw, err := json.Marshal(&r.Definitions[j])
						if err != nil {
							t.Fatal(err)
						}
						got[[2]string{r.OSVersion, r.Definitions[j].DefinitionID}] = raw
					}
				}
				if i == 0 {
					first = got
					continue
				}
				if len(got) != len(first) {
					t.Fatalf("build %d: %d definitions, first build %d", i, len(got), len(first))
				}
				for k, want := range first {
					if !bytes.Equal(got[k], want) {
						t.Fatalf("build %d: %v differs from the first build\n got %s\nwant %s", i, k, got[k], want)
					}
				}
			}
		})
	}
}

// Spec section 6: a list whose order is unspecified keeps the converter's
// order, and is sorted by its natural key only where that order also varies.
// Red Hat's converter fills AffectedPacks through a map, and the Fedora port
// fills AffectedPacks and Advisory.Cves through maps (TestBuildDeterministic);
// canonicalOrder sorts exactly those, by every field, and leaves every other
// family's lists, and every other list, in the order given.
func TestCanonicalOrder(t *testing.T) {
	packs := []models.Package{
		{Name: "a", Version: "1"},
		{Name: "a", Version: "1", NotFixedYet: true},
		{Name: "a", Arch: "x86_64", Version: "0"},
		{Name: "a", ModularityLabel: "m:1", Version: "0"},
		{Name: "b", Version: "0"},
	}
	cves := []models.Cve{
		{CveID: "CVE-2024-1", Href: "a"},
		{CveID: "CVE-2024-1", Href: "b"},
		{CveID: "CVE-2024-1", Href: "b", Cvss3: "9.8"},
		{CveID: "CVE-2024-2", Impact: "high"},
		{CveID: "CVE-2025-1"},
	}
	refs := []models.Reference{{RefID: "z"}, {RefID: "a"}}
	for _, tc := range []struct {
		gfam                string
		sortPacks, sortCves bool
	}{
		{ovalconfig.RedHat, true, false},
		{ovalconfig.Fedora, true, true},
		{ovalconfig.Debian, false, false},
		{ovalconfig.Ubuntu, false, false},
		{ovalconfig.Alpine, false, false},
		{ovalconfig.Oracle, false, false},
		{ovalconfig.Amazon, false, false},
		{ovalconfig.SUSEEnterpriseServer, false, false},
		{ovalconfig.OpenSUSELeap, false, false},
	} {
		for _, perm := range [][]int{{4, 3, 2, 1, 0}, {1, 0, 3, 2, 4}, {2, 4, 0, 3, 1}} {
			d := models.Definition{References: slices.Clone(refs)}
			for _, i := range perm {
				d.AffectedPacks = append(d.AffectedPacks, packs[i])
				d.Advisory.Cves = append(d.Advisory.Cves, cves[i])
			}
			givenPacks, givenCves := slices.Clone(d.AffectedPacks), slices.Clone(d.Advisory.Cves)
			canonicalOrder(tc.gfam, &d)
			wantPacks, wantCves := givenPacks, givenCves
			if tc.sortPacks {
				wantPacks = packs
			}
			if tc.sortCves {
				wantCves = cves
			}
			if !reflect.DeepEqual(d.AffectedPacks, wantPacks) {
				t.Errorf("%s, permutation %v: packages = %+v, want %+v", tc.gfam, perm, d.AffectedPacks, wantPacks)
			}
			if !reflect.DeepEqual(d.Advisory.Cves, wantCves) {
				t.Errorf("%s, permutation %v: CVEs = %+v, want %+v", tc.gfam, perm, d.Advisory.Cves, wantCves)
			}
			if !reflect.DeepEqual(d.References, refs) {
				t.Errorf("%s: references = %+v, want the converter's order %+v", tc.gfam, d.References, refs)
			}
		}
	}
}

// A Debian root's packages, deliberately out of order, are stored in the
// converter's order: only the families whose order varies are sorted.
func TestWriteRootsKeepsConverterOrder(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	unsorted := []models.Package{{Name: "zlib"}, {Name: "apache2"}, {Name: "m4"}}
	roots := []models.Root{{Family: ovalconfig.Debian, OSVersion: "12", Definitions: []models.Definition{{
		DefinitionID: "oval:test:def:1", AffectedPacks: slices.Clone(unsorted),
	}}}}
	if _, err := writeRoots(ctx, b.DB, roots, nil); err != nil {
		t.Fatal(err)
	}
	var d models.Definition
	if err := json.Unmarshal(storedModels(t, b.DB)[[2]string{"12", "oval:test:def:1"}], &d); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d.AffectedPacks, unsorted) {
		t.Errorf("stored packages = %+v, want the converter's order %+v", d.AffectedPacks, unsorted)
	}
}

// The task 7 deferred note (bound-ingest-memory): Oracle's one file holds
// every Oracle Linux release, so its capture holds records for definitions
// the build drops. keepBuiltSources keeps the records of the built roots'
// definitions only, before the rows are written.
func TestKeepBuiltSources(t *testing.T) {
	f := familyByName("oracle")
	recs, err := captureSources(f, "9", oracleSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	roots, err := f.build("9", oracleSamples(t))
	if err != nil {
		t.Fatal(err)
	}
	built := map[string]bool{}
	for _, r := range roots {
		for _, d := range r.Definitions {
			built[d.DefinitionID] = true
		}
	}
	captured := len(recs)
	keepBuiltSources(recs, roots)
	if captured <= len(built) {
		t.Fatalf("captured %d records for %d built definitions; the sample proves nothing", captured, len(built))
	}
	if got := slices.Sorted(maps.Keys(recs)); !slices.Equal(got, slices.Sorted(maps.Keys(built))) {
		t.Errorf("kept %d records, want the %d built definitions'", len(got), len(built))
	}
	keepBuiltSources(nil, roots) // a family that captures nothing
}

// Spec ingest-runs, "A stalled fetch fails its item": scenarios "Server
// stops sending mid-body" and "Hold released after a stalled fetch"
// (TEST-011, TEST-016; harden-ingest-fetch design D1). The Fedora port's
// real fetch step reads from a server that sends the headers and part of
// the body, then stops. With the limits lowered, the item fails with a
// timeout and is recorded unavailable, fedora/45's published generation
// stays, the next item loads, and a second run right after is not busy.
func TestStalledFetchFailsItem(t *testing.T) {
	root := t.TempDir()
	cfg := config.OVALSource{Fedora: []string{"45"}, SUSE: config.OVALSUSE{SUSEEnterpriseServer: []string{"15"}}}
	src := NewSource(cfg, WithFetchSteps(map[string]FetchStep{
		"suse-enterprise-server": filesStep(slesSamples(t).Files[0]),
	}))
	items := src.Items()
	if len(items) != 2 || items[0].Family != "fedora" || items[1].Family != "suse-enterprise-server" {
		t.Fatalf("items = %+v, want fedora/45 then suse-enterprise-server/15", items)
	}
	opts := ingest.Options{StorageDir: root, Logger: discard}

	// The published generation: fedora/45 from the sample feed.
	newFedoraServer(t, "pub", "45")
	if res, err := ingest.Run(context.Background(), src, items[:1], opts); err != nil || res.Succeeded != 1 {
		t.Fatalf("sample load = %+v, %v", res, err)
	}
	before := generation(t, root, "fedora", "45")

	release := make(chan struct{})
	stall := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100000")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><repomd`)
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(stall.Close)
	t.Cleanup(func() { close(release) })
	saved := fedoraPubUpdateURL
	fedoraPubUpdateURL = stall.URL + "/pub/%s/Everything/%s/repodata/repomd.xml"
	t.Cleanup(func() { fedoraPubUpdateURL = saved })

	const idle = 300 * time.Millisecond
	t.Cleanup(ingest.SetFetchLimitsForTest(idle, 5*time.Second))
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	res, err := ingest.Run(context.Background(), src, items, opts)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res != (ingest.Result{Succeeded: 1, Failed: 1}) {
		t.Errorf("result = %+v, want one item failed and one loaded", res)
	}
	if d := time.Since(start); d > 30*time.Second {
		t.Errorf("the run took %v; the stall should fail in about %v", d, idle)
	}

	recs := records(t, root)
	fedora, ok := recs["oval/fedora/45"]
	if !ok {
		t.Fatalf("no record for fedora/45: %v", slices.Sorted(maps.Keys(recs)))
	}
	item := status.Item{Source: Name, Feed: "fedora", Release: "45", Enabled: true}
	if st := status.Derive(t.Context(), item, &fedora, time.Hour, time.Now()); st != status.Unavailable {
		t.Errorf("fedora/45 is %s, want %s", st, status.Unavailable)
	}
	if !strings.Contains(fedora.LastError, "timeout") {
		t.Errorf("fedora/45 error = %q, want one naming a timeout", fedora.LastError)
	}
	if sles, ok := recs["oval/suse-enterprise-server/15"]; !ok || sles.LastError != "" {
		t.Errorf("suse-enterprise-server/15 record = %+v, %v; want a success after the stalled item", sles, ok)
	}
	if g := generation(t, root, "fedora", "45"); g != before {
		t.Errorf("fedora/45 CURRENT names %s after the stalled fetch, want %s", g, before)
	}
	if left := tempFiles(t, root, "fedora", "45"); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}

	// The hold ended with the run (TEST-016).
	res, err = ingest.Run(context.Background(), src, items[1:], opts)
	if err != nil || res.Busy != 0 || res.Succeeded != 1 {
		t.Errorf("second run = %+v, %v; want it to load, not be busy", res, err)
	}
}
