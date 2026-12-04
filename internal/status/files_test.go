package status_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/status"
)

var (
	fileT1 = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	fileT2 = time.Date(2026, 12, 2, 3, 0, 0, 0, time.UTC)
)

func files(t *testing.T) status.Files {
	t.Helper()
	return status.Files{Dir: filepath.Join(t.TempDir(), "status")}
}

// sameRecords compares records with Time.Equal: slices.Equal would compare
// time.Time with ==, which also compares the location pointer.
func sameRecords(a, b []status.Record) bool {
	return slices.EqualFunc(a, b, func(x, y status.Record) bool {
		return x.Source == y.Source && x.Feed == y.Feed && x.Release == y.Release &&
			x.LastAttemptAt.Equal(y.LastAttemptAt) && x.LastSuccessAt.Equal(y.LastSuccessAt) &&
			x.LastError == y.LastError && x.UpstreamVersion == y.UpstreamVersion && x.InFile == y.InFile
	})
}

// releaseJSON returns the bytes of the JSON object for release in source's
// file, as written to disk.
func releaseJSON(t *testing.T, f status.Files, source, release string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.Dir, source+".json")) //nolint:gosec // G304: a path in the test's temp directory
	if err != nil {
		t.Fatal(err)
	}
	var items []json.RawMessage
	if err := json.Unmarshal(b, &items); err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		var head struct{ Release string }
		if err := json.Unmarshal(it, &head); err != nil {
			t.Fatal(err)
		}
		if head.Release == release {
			return string(it)
		}
	}
	t.Fatalf("no release %q in %s", release, b)
	return ""
}

func TestFilesRecordSuccessThenFailure(t *testing.T) {
	f := files(t)
	k := status.Key{Source: "msrc"}
	if err := f.RecordSuccess(k, fileT1, "a"); err != nil {
		t.Fatal(err)
	}
	if err := f.RecordFailure(k, fileT2, "boom"); err != nil {
		t.Fatal(err)
	}
	got, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []status.Record{{Source: "msrc", LastAttemptAt: fileT2, LastSuccessAt: fileT1, LastError: "boom", UpstreamVersion: "a", InFile: true}}
	if !sameRecords(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}

	// A later success clears the error and replaces the version.
	if err := f.RecordSuccess(k, fileT2, "b"); err != nil {
		t.Fatal(err)
	}
	got, _ = f.List()
	want = []status.Record{{Source: "msrc", LastAttemptAt: fileT2, LastSuccessAt: fileT2, UpstreamVersion: "b", InFile: true}}
	if !sameRecords(got, want) {
		t.Errorf("List after success = %+v, want %+v", got, want)
	}
}

func TestFilesFailureBeforeAnySuccess(t *testing.T) {
	f := files(t)
	if err := f.RecordFailure(status.Key{Source: "msrc"}, fileT1, ""); err != nil {
		t.Fatal(err)
	}
	got, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []status.Record{{Source: "msrc", LastAttemptAt: fileT1, LastError: "unknown error", InFile: true}}
	if !sameRecords(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}
	if !got[0].LastSuccessAt.IsZero() || got[0].UpstreamVersion != "" {
		t.Errorf("a failure before any success has a success time or version: %+v", got[0])
	}
	b, err := os.ReadFile(filepath.Join(f.Dir, "msrc.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "lastSuccessAt") {
		t.Errorf("zero lastSuccessAt is written: %s", b)
	}
}

func TestFilesKeepsOtherItems(t *testing.T) {
	f := files(t)
	a := status.Key{Source: "oval", Feed: "debian", Release: "12"}
	b := status.Key{Source: "oval", Feed: "debian", Release: "13"}
	if err := f.RecordSuccess(b, fileT1, "v13"); err != nil {
		t.Fatal(err)
	}
	if err := f.RecordSuccess(a, fileT1, "v12"); err != nil {
		t.Fatal(err)
	}
	before := releaseJSON(t, f, "oval", "13")
	if err := f.RecordFailure(a, fileT2, "boom"); err != nil {
		t.Fatal(err)
	}
	after, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 2 {
		t.Fatalf("List = %+v, want two records", after)
	}
	// Sorted by release, whatever the order they were recorded in.
	if after[0].Release != "12" || after[1].Release != "13" {
		t.Errorf("order = %q, %q, want 12, 13", after[0].Release, after[1].Release)
	}
	if got := releaseJSON(t, f, "oval", "13"); got != before {
		t.Errorf("release 13 changed:\n got %s\nwant %s", got, before)
	}
	if after[0].LastError != "boom" || after[0].UpstreamVersion != "v12" || !after[0].LastSuccessAt.Equal(fileT1) {
		t.Errorf("release 12 = %+v, want the failure with the earlier success and version", after[0])
	}
}

// A record is found by its whole key: one that a hand edit gave another
// source is not taken for this source's record.
func TestFilesMatchesWholeKey(t *testing.T) {
	f := files(t)
	if err := os.MkdirAll(f.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	stray := `[{"source":"other","feed":"","release":"","lastAttemptAt":"2026-12-01T03:00:00Z","lastError":"x","upstreamVersion":"keep"}]`
	if err := os.WriteFile(filepath.Join(f.Dir, "msrc.json"), []byte(stray), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := f.RecordSuccess(status.Key{Source: "msrc"}, fileT2, "v"); err != nil {
		t.Fatal(err)
	}
	got, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []status.Record{
		{Source: "msrc", LastAttemptAt: fileT2, LastSuccessAt: fileT2, UpstreamVersion: "v", InFile: true},
		{Source: "other", LastAttemptAt: fileT1, LastError: "x", UpstreamVersion: "keep", InFile: true},
	}
	if !sameRecords(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}
}

func TestFilesListMissingDir(t *testing.T) {
	recs, err := files(t).List()
	if recs != nil || err != nil {
		t.Errorf("List = %v, %v, want nil, nil", recs, err)
	}
}

func TestFilesListMergesSourcesInOrder(t *testing.T) {
	f := files(t)
	for _, s := range []string{"oval", "cve", "msrc"} {
		if err := f.RecordSuccess(status.Key{Source: s}, fileT1, ""); err != nil {
			t.Fatal(err)
		}
	}
	// A leftover temp file of a killed write is not a record file.
	if err := os.WriteFile(filepath.Join(f.Dir, "cpe.json.tmp"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	recs, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range recs {
		got = append(got, r.Source)
	}
	if !slices.Equal(got, []string{"cve", "msrc", "oval"}) {
		t.Errorf("sources = %v", got)
	}
}

// Review focus 5: a corrupt or hand-edited file is reported by List and
// replaced by the next record; Record never fails on it.
func TestFilesListCorrupt(t *testing.T) {
	for name, content := range map[string]string{
		"truncated":  "{",
		"wrong type": `{"source":"msrc"}`,
		"bad time":   `[{"source":"msrc","lastAttemptAt":"yesterday"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			f := files(t)
			if err := os.MkdirAll(f.Dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(f.Dir, "msrc.json"), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := f.List(); err == nil || !strings.Contains(err.Error(), "msrc.json") {
				t.Fatalf("List error = %v, want one naming msrc.json", err)
			}
			if err := f.RecordFailure(status.Key{Source: "msrc"}, fileT1, "boom"); err != nil {
				t.Fatalf("RecordFailure on a corrupt file: %v", err)
			}
			if err := f.RecordSuccess(status.Key{Source: "msrc"}, fileT2, "v"); err != nil {
				t.Fatalf("RecordSuccess on a corrupt file: %v", err)
			}
			recs, err := f.List()
			if err != nil || len(recs) != 1 || recs[0].UpstreamVersion != "v" {
				t.Errorf("List after rewrite = %+v, %v", recs, err)
			}
		})
	}
}

func TestFilesRejectsBadSourceName(t *testing.T) {
	f := files(t)
	for _, s := range []string{"", "..", "../x", "a/b", `a\b`, "a..b"} {
		if err := f.RecordSuccess(status.Key{Source: s}, fileT1, "v"); err == nil {
			t.Errorf("RecordSuccess(%q) = nil, want an error", s)
		}
		if err := f.RecordFailure(status.Key{Source: s}, fileT1, "boom"); err == nil {
			t.Errorf("RecordFailure(%q) = nil, want an error", s)
		}
	}
	if entries, err := os.ReadDir(f.Dir); err == nil && len(entries) != 0 {
		t.Errorf("a rejected name left files: %v", entries)
	}
}

func TestFilesLeavesNoTempFile(t *testing.T) {
	f := files(t)
	if err := f.RecordSuccess(status.Key{Source: "cve"}, fileT1, "v"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(f.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "cve.json" {
		t.Errorf("directory = %v, want only cve.json", entries)
	}
}

func TestMerge(t *testing.T) {
	file := []status.Record{{Source: "msrc", LastError: "from file", InFile: true}, {Source: "oval", Feed: "debian", Release: "13", LastError: "file", InFile: true}}
	db := []status.Record{
		{Source: "oval", Feed: "debian", Release: "13", LastError: "db"},
		{Source: "oval", Feed: "debian", Release: "12", LastError: "db only"},
		{Source: "cve", LastError: "db only"},
		{Source: "msrc", LastError: "from db"},
	}
	got := status.Merge(file, db)
	want := []status.Record{
		{Source: "cve", LastError: "db only"},
		{Source: "msrc", LastError: "from file", InFile: true},
		{Source: "oval", Feed: "debian", Release: "12", LastError: "db only"},
		{Source: "oval", Feed: "debian", Release: "13", LastError: "file", InFile: true},
	}
	if !sameRecords(got, want) {
		t.Errorf("Merge = %+v, want %+v", got, want)
	}
	if got := status.Merge(nil, nil); len(got) != 0 {
		t.Errorf("Merge(nil, nil) = %v", got)
	}
}

// Final review finding 4: serve may run as another user than ingest, so the
// status directory and files are readable by all. The reference directory
// and file take the same umask, so the test holds whatever umask it runs
// under.
func TestFilesModes(t *testing.T) {
	f := files(t)
	if err := f.RecordSuccess(status.Key{Source: "msrc"}, fileT1, "v"); err != nil {
		t.Fatal(err)
	}
	refDir := filepath.Join(t.TempDir(), "ref")
	if err := os.Mkdir(refDir, 0o755); err != nil { //nolint:gosec // G301: the reference for a world-readable directory
		t.Fatal(err)
	}
	refFile := filepath.Join(refDir, "f")
	if err := os.WriteFile(refFile, nil, 0o644); err != nil { //nolint:gosec // G306: the reference for a world-readable file
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, ref string }{
		{f.Dir, refDir},
		{filepath.Join(f.Dir, "msrc.json"), refFile},
	} {
		got, err := os.Stat(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.Stat(tc.ref)
		if err != nil {
			t.Fatal(err)
		}
		if got.Mode().Perm() != want.Mode().Perm() {
			t.Errorf("mode of %s = %v, want %v", filepath.Base(tc.path), got.Mode().Perm(), want.Mode().Perm())
		}
	}
}
