package status_test

import (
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
	want := []status.Record{{Source: "msrc", LastAttemptAt: fileT2, LastSuccessAt: fileT1, LastError: "boom", UpstreamVersion: "a"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}

	// A later success clears the error and replaces the version.
	if err := f.RecordSuccess(k, fileT2, "b"); err != nil {
		t.Fatal(err)
	}
	got, _ = f.List()
	want = []status.Record{{Source: "msrc", LastAttemptAt: fileT2, LastSuccessAt: fileT2, UpstreamVersion: "b"}}
	if !slices.Equal(got, want) {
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
	want := []status.Record{{Source: "msrc", LastAttemptAt: fileT1, LastError: "unknown error"}}
	if !slices.Equal(got, want) {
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
	before, _ := f.List()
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
	if after[1] != before[1] {
		t.Errorf("release 13 changed: %+v, was %+v", after[1], before[1])
	}
	if after[0].LastError != "boom" || after[0].UpstreamVersion != "v12" || !after[0].LastSuccessAt.Equal(fileT1) {
		t.Errorf("release 12 = %+v, want the failure with the earlier success and version", after[0])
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
	file := []status.Record{{Source: "msrc", LastError: "from file"}, {Source: "oval", Feed: "debian", Release: "13", LastError: "file"}}
	db := []status.Record{
		{Source: "oval", Feed: "debian", Release: "13", LastError: "db"},
		{Source: "oval", Feed: "debian", Release: "12", LastError: "db only"},
		{Source: "cve", LastError: "db only"},
		{Source: "msrc", LastError: "from db"},
	}
	got := status.Merge(file, db)
	want := []status.Record{
		{Source: "cve", LastError: "db only"},
		{Source: "msrc", LastError: "from file"},
		{Source: "oval", Feed: "debian", Release: "12", LastError: "db only"},
		{Source: "oval", Feed: "debian", Release: "13", LastError: "file"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Merge = %+v, want %+v", got, want)
	}
	if got := status.Merge(nil, nil); len(got) != 0 {
		t.Errorf("Merge(nil, nil) = %v", got)
	}
}
