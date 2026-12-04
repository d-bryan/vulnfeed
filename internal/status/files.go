package status

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Files keeps the status records of sources whose data lives in storage.dir,
// one JSON file per source. Dir is <storage.dir>/status.
//
// The caller holds the source's lock while it records, so a read-modify-write
// of one file never races another writer. A reader (serve) may list at any
// time: the rename below means it sees the old file or the new one, whole.
type Files struct {
	Dir string
}

// fileRecord is one record as written to disk. LastSuccessAt is a pointer so
// that a source that never succeeded omits it.
type fileRecord struct {
	Source          string     `json:"source"`
	Feed            string     `json:"feed"`
	Release         string     `json:"release"`
	LastAttemptAt   time.Time  `json:"lastAttemptAt"`
	LastSuccessAt   *time.Time `json:"lastSuccessAt,omitempty"`
	LastError       string     `json:"lastError"`
	UpstreamVersion string     `json:"upstreamVersion"`
}

func (r fileRecord) record() Record {
	out := Record{
		Source: r.Source, Feed: r.Feed, Release: r.Release,
		LastAttemptAt:   r.LastAttemptAt.UTC(),
		LastError:       r.LastError,
		UpstreamVersion: r.UpstreamVersion,
	}
	if r.LastSuccessAt != nil {
		out.LastSuccessAt = r.LastSuccessAt.UTC()
	}
	return out
}

func newFileRecord(r Record) fileRecord {
	out := fileRecord{
		Source: r.Source, Feed: r.Feed, Release: r.Release,
		LastAttemptAt:   r.LastAttemptAt.UTC(),
		LastError:       r.LastError,
		UpstreamVersion: r.UpstreamVersion,
	}
	if !r.LastSuccessAt.IsZero() {
		success := r.LastSuccessAt.UTC()
		out.LastSuccessAt = &success
	}
	return out
}

// RecordSuccess records a successful load finished at at, as the PostgreSQL
// RecordSuccess does: both times, the version, and no error.
func (f Files) RecordSuccess(k Key, at time.Time, version string) error {
	return f.update(k, func(r *Record) {
		r.LastAttemptAt = at
		r.LastSuccessAt = at
		r.LastError = ""
		r.UpstreamVersion = version
	})
}

// RecordFailure records a failed load finished at at with errText, keeping
// the last success time and the version, as the PostgreSQL RecordFailure
// does: the earlier data is still what is served. errText must already be
// free of secrets.
func (f Files) RecordFailure(k Key, at time.Time, errText string) error {
	if errText == "" {
		errText = "unknown error"
	}
	return f.update(k, func(r *Record) {
		r.LastAttemptAt = at
		r.LastError = errText
	})
}

// update reads k's source file, applies change to k's record (a zero record
// when it has none) and writes the file back.
func (f Files) update(k Key, change func(*Record)) error {
	if err := checkSource(k.Source); err != nil {
		return fmt.Errorf("record status for %s: %w", k, err)
	}
	path := f.path(k.Source)
	// A file that does not parse is replaced, not an obstacle: a hand edit or
	// a torn write must not stop ingest from recording its next outcome. List
	// is where the damage is reported.
	recs, err := readFile(path)
	if err != nil && !errors.Is(err, errCorrupt) {
		return fmt.Errorf("record status for %s: %w", k, err)
	}
	i := slices.IndexFunc(recs, func(r Record) bool {
		return r.Feed == k.Feed && r.Release == k.Release
	})
	if i < 0 {
		recs = append(recs, Record{Source: k.Source, Feed: k.Feed, Release: k.Release})
		i = len(recs) - 1
	}
	change(&recs[i])
	sortRecords(recs)
	if err := f.write(path, recs); err != nil {
		return fmt.Errorf("record status for %s: %w", k, err)
	}
	return nil
}

// List returns every record in every source file, sorted by source, feed and
// release. A missing Dir is no records. A file that does not parse is an
// error naming it.
func (f Files) List() ([]Record, error) {
	entries, err := os.ReadDir(f.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read status directory: %w", err)
	}
	var out []Record
	for _, e := range entries {
		// A leftover <source>.json.tmp from a killed write ends in .tmp and
		// is skipped here.
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		recs, err := readFile(filepath.Join(f.Dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, recs...)
	}
	sortRecords(out)
	return out, nil
}

// Merge returns every file record, plus each db record whose key has no file
// record, sorted by source, feed and release. A source's file record wins
// because once a source moves, ingest stops writing its PostgreSQL record.
func Merge(files, db []Record) []Record {
	have := make(map[Key]bool, len(files))
	out := make([]Record, 0, len(files)+len(db))
	for _, r := range files {
		have[Key{r.Source, r.Feed, r.Release}] = true
		out = append(out, r)
	}
	for _, r := range db {
		if !have[Key{r.Source, r.Feed, r.Release}] {
			out = append(out, r)
		}
	}
	sortRecords(out)
	return out
}

func sortRecords(recs []Record) {
	slices.SortFunc(recs, func(a, b Record) int {
		return cmp.Or(
			strings.Compare(a.Source, b.Source),
			strings.Compare(a.Feed, b.Feed),
			strings.Compare(a.Release, b.Release),
		)
	})
}

func (f Files) path(source string) string {
	return filepath.Join(f.Dir, source+".json")
}

// checkSource refuses a source name that is not one plain file name. Sources
// are constants of this program, so this is defence in depth against a name
// escaping Dir.
func checkSource(source string) error {
	if source == "" || strings.ContainsAny(source, `/\`) || strings.Contains(source, "..") ||
		strings.ContainsRune(source, filepath.Separator) {
		return fmt.Errorf("source name %q is not a plain file name", source)
	}
	return nil
}

// errCorrupt marks a status file that exists but does not parse.
var errCorrupt = errors.New("status file does not parse")

// readFile reads one source file. A missing file is no records.
func readFile(path string) ([]Record, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a source file under the storage status directory
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read status file %s: %w", path, err)
	}
	var raw []fileRecord
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("read status file %s: %w: %w", path, errCorrupt, err)
	}
	recs := make([]Record, len(raw))
	for i, r := range raw {
		recs[i] = r.record()
	}
	return recs, nil
}

// write replaces path with recs through path.tmp: written, synced, renamed,
// then the directory synced, so a crash leaves the old file or the new one.
func (f Files) write(path string, recs []Record) error {
	raw := make([]fileRecord, len(recs))
	for i, r := range recs {
		raw[i] = newFileRecord(r)
	}
	// Indented, because the file is meant to be readable and may be edited
	// by hand.
	b, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	b = append(b, '\n')

	if err := os.MkdirAll(f.Dir, 0o750); err != nil {
		return fmt.Errorf("create status directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := writeSynced(tmp, b); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename %s: %w", tmp, err)
	}
	return syncDir(f.Dir)
}

// writeSynced writes data to path and fsyncs it.
func writeSynced(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // G304: a path under the storage status directory
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close() // The write error is the one to report.
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close() // The sync error is the one to report.
		return fmt.Errorf("sync %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

// syncDir fsyncs dir. Windows cannot sync a directory, so a sync error is
// ignored there. It repeats internal/store's helper because importing the
// store package for ten lines would tie status to SQLite code.
func syncDir(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // G304: the status directory under the storage root
	if err != nil {
		return fmt.Errorf("open %s to sync: %w", dir, err)
	}
	defer func() { _ = d.Close() }() // read-only: a close error loses nothing
	if err := d.Sync(); err != nil && runtime.GOOS != "windows" {
		return fmt.Errorf("sync %s: %w", dir, err)
	}
	return nil
}
