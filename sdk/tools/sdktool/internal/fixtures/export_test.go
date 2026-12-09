package fixtures

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

var enabled = []string{"cve/nvd", "cve/paloalto", "cpe/nvd", "oval/debian-12", "msrc/msrc"}

// makeExport writes a server export at dir: the five enabled items, an older
// generation of cve/nvd, the disabled item cve/mitre and four status files.
func makeExport(t *testing.T, dir string) string {
	t.Helper()
	for _, it := range append([]string{"cve/mitre"}, enabled...) {
		publish(t, dir, it)
	}
	write(t, dir, "cve/nvd/20261201T000000Z-0000aaaa.sqlite", "older generation")
	for _, src := range []string{"cve", "cpe", "oval", "msrc"} {
		write(t, dir, "status/"+src+".json", "[]\n")
	}
	return dir
}

// meta is what sqlite3 prints for a generation's meta row.
func metaRow(schema int, code, revision string) string {
	return fmt.Sprintf(`[{"schema_version":%d,"code_version":%q,"upstream_version":"v0.16.2","upstream_revision":%q}]`, schema, code, revision)
}

// exportRunner answers sqlite3 for every enabled generation of the export at
// dir; rows overrides the answer for an item.
func exportRunner(t *testing.T, root, dir string, rows map[string]string) *runner {
	t.Helper()
	r := &runner{}
	r.on("sqlite3 -version", "3.51.0\n", nil)
	for _, it := range enabled {
		row, ok := rows[it]
		if !ok {
			rev := ""
			if it == "msrc/msrc" {
				rev = msrcRef
			}
			row = metaRow(1, "(devel)", rev)
		}
		r.on("sqlite3 -json file:"+filepath.Join(dir, it, generation(it))+"?mode=ro&immutable=1 ", row, nil)
	}
	r.rules = append(r.rules, goodRunner(t, root, "podman").rules...)
	return r
}

func fromOptions(root, from string) Options {
	o := options(root, sourcesOK)
	o.From = from
	return o
}

func sqliteMetaCalls(r *runner) int {
	n := 0
	for _, c := range r.calls {
		if strings.HasPrefix(c, "sqlite3 -json") {
			n++
		}
	}
	return n
}

// Scenario: First build from an export; Review Focus 2
func TestExportBuildCopiesOnlyEnabledItems(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	before, err := Manifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := exportRunner(t, root, dir, nil)
	var out strings.Builder
	o := fromOptions(root, dir)
	o.Out = &out
	if err := Build(r, o); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.started() {
		if strings.Contains(c, ingestName) {
			t.Errorf("ran an ingest while copying from an export: %s", c)
		}
	}
	r.index(t, "--name vulnfeed-sdk-fixtures-serve")
	want := map[string]bool{}
	for _, it := range enabled {
		want[it+"/CURRENT"] = true
		want[it+"/"+generation(it)] = true
	}
	for _, src := range []string{"cve", "cpe", "oval", "msrc"} {
		want["status/"+src+".json"] = true
	}
	got := map[string]bool{}
	if err := copyTree(filepath.Join(root, FullDir), t.TempDir(), func(rel string) bool { got[rel] = true; return false }, nil); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Errorf("data/full holds %d files, want %d: %v", len(got), len(want), got)
	}
	for f := range want {
		if !got[f] {
			t.Errorf("data/full lacks %s", f)
		}
	}
	s := readSnapshot(t, root)
	if s.BuiltBy != "export" || s.From != dir || len(s.Items) != len(enabled) {
		t.Fatalf("snapshot.json = %+v", s)
	}
	for i, it := range s.Items {
		if it.Item != enabled[i] || it.Generation != generation(enabled[i]) || it.SchemaVersion != 1 || it.CodeVersion != "(devel)" || it.UpstreamVersion != "v0.16.2" {
			t.Errorf("item %d = %+v", i, it)
		}
	}
	if last := s.Items[len(s.Items)-1]; last.UpstreamRevision != msrcRef {
		t.Errorf("msrc upstreamRevision = %q", last.UpstreamRevision)
	}
	after, err := Manifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Error("the build changed the export")
	}
	if !strings.Contains(out.String(), "(devel)") {
		t.Errorf("no line names the code version (devel):\n%s", out.String())
	}
	cleanedUp(t, r)
}

// Review Focus 1
func TestRelativeFromIsRecordedAbsolute(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(filepath.Dir(root), "export"))
	if err := Build(exportRunner(t, root, dir, nil), fromOptions(root, "../export")); err != nil {
		t.Fatal(err)
	}
	if s := readSnapshot(t, root); s.From != dir {
		t.Errorf("from = %q, want %q", s.From, dir)
	}
}

func TestFromMustBeADirectory(t *testing.T) {
	root := repo(t, nil)
	missing := filepath.Join(t.TempDir(), "missing")
	err := Build(exportRunner(t, root, missing, nil), fromOptions(root, missing))
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("Build = %v, want the path named", err)
	}
	nothingKept(t, root)
}

// Scenario: Missing item
func TestMissingItemStopsBeforeAnything(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	if err := os.RemoveAll(filepath.Join(dir, "oval")); err != nil {
		t.Fatal(err)
	}
	r := exportRunner(t, root, dir, nil)
	err := Build(r, fromOptions(root, dir))
	if err == nil || !strings.Contains(err.Error(), "oval/debian-12") {
		t.Fatalf("Build = %v, want oval/debian-12 named", err)
	}
	if n := sqliteMetaCalls(r); n != 0 {
		t.Errorf("read %d meta rows before refusing", n)
	}
	if s := r.started(); len(s) != 0 {
		t.Errorf("started %v", s)
	}
	nothingKept(t, root)
}

func TestCurrentNamesAMissingGeneration(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	write(t, dir, "cpe/nvd/CURRENT", "20261208T000000Z-deadbeef.sqlite\n")
	err := Build(exportRunner(t, root, dir, nil), fromOptions(root, dir))
	if err == nil || !strings.Contains(err.Error(), "cpe/nvd") || !strings.Contains(err.Error(), "20261208T000000Z-deadbeef.sqlite") {
		t.Fatalf("Build = %v, want the item and the generation named", err)
	}
	nothingKept(t, root)
}

// Scenario: Mixed schema versions
func TestMixedSchemaVersionsStop(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	r := exportRunner(t, root, dir, map[string]string{"cve/paloalto": metaRow(2, "(devel)", "")})
	err := Build(r, fromOptions(root, dir))
	if err == nil {
		t.Fatal("Build accepted mixed schema versions")
	}
	for _, want := range []string{"cve/nvd", "cve/paloalto", "1", "2"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q: %v", want, err)
		}
	}
	if s := r.started(); len(s) != 0 {
		t.Errorf("started %v", s)
	}
	nothingKept(t, root)
}

// Scenario: MSRC commit other than the pin
func TestMsrcCommitOtherThanThePinStops(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	other := "be0cda9a1595f6a83bfaa57ca6efa47dbc52a506"
	r := exportRunner(t, root, dir, map[string]string{"msrc/msrc": metaRow(1, "(devel)", other)})
	err := Build(r, fromOptions(root, dir))
	if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), msrcRef) {
		t.Fatalf("Build = %v, want both SHAs", err)
	}
	if s := r.started(); len(s) != 0 {
		t.Errorf("started %v", s)
	}
	nothingKept(t, root)
}

func TestMissingSqlite3IsNamed(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	r := exportRunner(t, root, dir, nil)
	r.rules = append([]rule{{prefix: "sqlite3 -version", err: errors.New(`exec: "sqlite3": executable file not found in $PATH`)}}, r.rules...)
	err := Build(r, fromOptions(root, dir))
	if err == nil || !strings.Contains(err.Error(), "sqlite3") {
		t.Fatalf("Build = %v, want sqlite3 named", err)
	}
	nothingKept(t, root)
}

// Review Focus 4: a copy that fails part way keeps nothing.
func TestCopyFailureKeepsNothing(t *testing.T) {
	root := repo(t, nil)
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	r := exportRunner(t, root, dir, nil)
	o := fromOptions(root, dir)
	calls := 0
	o.Copy = func(src, dst string) error {
		calls++
		if calls == 3 {
			return errors.New("no space left on device")
		}
		return plainCopy(src, dst)
	}
	err := Build(r, o)
	if err == nil || !strings.Contains(err.Error(), "no space left on device") {
		t.Fatalf("Build = %v", err)
	}
	nothingKept(t, root)
	cleanedUp(t, r)
}

// Scenario: Local pin without an ingest image (an export needs no ingest image)
func TestExportNeedsNoIngestImage(t *testing.T) {
	root := repo(t, func(l *lock.Lock) {
		l.Server.Source = "local"
		l.Images = &lock.Images{Serve: &lock.Image{Name: "localhost/vulnfeed:local", ID: "sha256:33"}}
	})
	dir := makeExport(t, filepath.Join(t.TempDir(), "export"))
	if err := Build(exportRunner(t, root, dir, nil), fromOptions(root, dir)); err != nil {
		t.Fatal(err)
	}
}
