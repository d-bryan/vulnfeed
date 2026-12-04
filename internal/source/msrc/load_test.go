package msrc

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"

	"github.com/d-bryan/vulnfeed/internal/buildinfo"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

var (
	_ ingest.FileSource      = (*Source)(nil)
	_ ingest.LoadedVersioner = (*Source)(nil)
)

// Commit A and commit B of a fake upstream (hand-built, design D11). A holds
// an advisory, which the file load skips (spec section 2).
const (
	vulnsA = `[{"CVEID":"CVE-2099-0001","Title":"A one","Products":[{"Name":"Windows","KBs":[{"Article":"5000001"}]}]},
	           {"CVEID":"CVE-2099-0002","Title":"A two","Products":null},
	           {"CVEID":"ADV990001","Title":"An advisory"}]`
	supA   = `[{"KBID":"4000001","Supersededby":{"KBIDs":["4000002","4000003"]}}]`
	vulnsB = `[{"CVEID":"CVE-2099-0001","Title":"B one","Products":[]},
	           {"CVEID":"CVE-2099-0003","Title":"B three"}]`
	supB = `[{"KBID":"4000002","Supersededby":{"KBIDs":["4000003"]}},{"KBID":"4000009","Supersededby":{"KBIDs":["4000010"]}}]`
)

// fileEnv is a storage root plus a fake upstream with commit A on main.
type fileEnv struct {
	root     string
	upstream *msrctest.Upstream
}

func newFileEnv(t *testing.T) *fileEnv {
	t.Helper()
	up := msrctest.New(t)
	up.Publish(t, "main", shaA, vulnsA, supA)
	return &fileEnv{root: t.TempDir(), upstream: up}
}

// source returns an msrc source reading from the fake upstream, with any
// further options after the base URLs. Its load summary is discarded unless
// an option gives it a logger.
func (e *fileEnv) source(ref string, opts ...Option) *Source {
	opts = append([]Option{WithBaseURLs(e.upstream.URL, e.upstream.URL), withLogger(slog.New(slog.DiscardHandler))}, opts...)
	return NewSource(config.MSRCSource{Enabled: true, Ref: ref}, "", opts...)
}

// run does for s's one item what ingest.Run does: build, LoadFile, then
// publish on success and discard otherwise. edit, when set, changes the meta
// before it is published, to stand in for a generation another binary wrote.
func (e *fileEnv) run(t *testing.T, s *Source, edit func(*store.Meta)) error {
	t.Helper()
	ctx := context.Background()
	it := s.Items()[0]
	b, err := store.NewBuild(ctx, e.root, Name, s.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.LoadFile(ctx, b, it)
	if err != nil {
		if derr := b.Discard(); derr != nil {
			t.Fatal(derr)
		}
		return err
	}
	m.Module, m.Item, m.SchemaVersion, m.CodeVersion = Name, s.StoreItem(it), s.SchemaVersion(), "test"
	if edit != nil {
		edit(&m)
	}
	if err := b.Publish(ctx, m); err != nil {
		t.Fatal(err)
	}
	return nil
}

// current is the meta of the published generation.
func (e *fileEnv) current(t *testing.T) store.Meta {
	t.Helper()
	m, err := store.Current(context.Background(), e.root, Name, Name)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// open opens the published generation read-only.
func (e *fileEnv) open(t *testing.T) *sql.DB {
	t.Helper()
	dir := store.ItemDir(e.root, Name, Name)
	cur, err := os.ReadFile(filepath.Join(dir, "CURRENT")) //nolint:gosec // G304: a path under the test's temp dir
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, strings.TrimSpace(string(cur)))
	db, err := sql.Open(store.Driver, "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// snapshot is every row of the published generation: CVE ID -> title,
// KB -> successors exactly as stored, and the recorded commit.
type snapshot struct {
	Titles map[string]string
	KBs    map[string][]string
	Commit string
}

func (e *fileEnv) snapshot(t *testing.T) snapshot {
	t.Helper()
	db := e.open(t)
	snap := snapshot{Titles: map[string]string{}, KBs: map[string][]string{}, Commit: e.current(t).UpstreamRevision}
	eachRow(t, db, `SELECT cve_id, record FROM vulnerability`, func(rows *sql.Rows) {
		var id string
		var rec []byte
		if err := rows.Scan(&id, &rec); err != nil {
			t.Fatal(err)
		}
		raw, err := store.Decompress(rec)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		var v struct{ Title string }
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		snap.Titles[id] = v.Title
	})
	eachRow(t, db, `SELECT kb_id, superseded_by FROM kb_supersedence`, func(rows *sql.Rows) {
		var kb, by string
		if err := rows.Scan(&kb, &by); err != nil {
			t.Fatal(err)
		}
		var list []string
		if err := json.Unmarshal([]byte(by), &list); err != nil {
			t.Fatalf("%s: superseded_by %q: %v", kb, by, err)
		}
		snap.KBs[kb] = list
	})
	return snap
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

// snapshotA is what commit A publishes: its advisory is skipped.
var snapshotA = snapshot{
	Titles: map[string]string{"CVE-2099-0001": "A one", "CVE-2099-0002": "A two"},
	KBs:    map[string][]string{"4000001": {"4000002", "4000003"}},
	Commit: shaA,
}

// Spec msrc-source, "An MSRC load replaces all MSRC data at once": scenario
// "Reload"; "MSRC data comes from one commit of the configured ref"; and
// design D4: the stored record is upstream's JSON, zstd-compressed, so the
// mapper runs on the same input at read time.
func TestLoadFilePublishes(t *testing.T) {
	e := newFileEnv(t)
	s := e.source("main")
	if err := e.run(t, s, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := e.snapshot(t), snapshotA; !reflect.DeepEqual(got, want) {
		t.Fatalf("after A = %+v, want %+v", got, want)
	}
	m := e.current(t)
	if m.UpstreamRevision != shaA || m.UpstreamVersion != upstreamVersion() || m.Records != 2 || m.SchemaVersion != storeSchemaVersion {
		t.Errorf("meta = %+v, want revision %s, version %s, 2 records, schema %d", m, shaA, upstreamVersion(), storeSchemaVersion)
	}
	if v := s.LoadedVersion(s.Items()[0]); v != shaA {
		t.Errorf("LoadedVersion = %q, want %s", v, shaA)
	}

	var upstream []vulnmodel.Vulnerability
	if err := json.Unmarshal([]byte(vulnsA), &upstream); err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(&upstream[0])
	if err != nil {
		t.Fatal(err)
	}
	q := sqlitedb.New(e.open(t))
	rec, err := q.GetVulnerability(context.Background(), "CVE-2099-0001")
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.Decompress(rec)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("stored record = %s, want json.Marshal of upstream's %s", got, want)
	}
	if by, err := q.GetSupersedence(context.Background(), "4000001"); err != nil || by != `["4000002","4000003"]` {
		t.Errorf("superseded_by = %q, %v; want upstream's list in order", by, err)
	}

	e.upstream.Publish(t, "main", shaB, vulnsB, supB)
	if err := e.run(t, s, nil); err != nil {
		t.Fatal(err)
	}
	wantB := snapshot{
		Titles: map[string]string{"CVE-2099-0001": "B one", "CVE-2099-0003": "B three"},
		KBs:    map[string][]string{"4000002": {"4000003"}, "4000009": {"4000010"}},
		Commit: shaB,
	}
	if got, want := e.snapshot(t), wantB; !reflect.DeepEqual(got, want) {
		t.Errorf("after B, want exactly B's rows = %+v, want %+v", got, want)
	}
	if v := s.LoadedVersion(s.Items()[0]); v != shaB {
		t.Errorf("LoadedVersion = %q, want %s", v, shaB)
	}
}

// Spec msrc-source, "An unchanged commit is not reloaded" (O8): the second
// run downloads nothing, keeps the generation and still reports the commit.
func TestLoadFileSkipsUnchangedCommit(t *testing.T) {
	e := newFileEnv(t)
	if err := e.run(t, e.source("main"), nil); err != nil {
		t.Fatal(err)
	}
	before, gets := e.current(t), e.upstream.FileRequests()

	s := e.source("main") // a new run: a fresh source
	if err := e.run(t, s, nil); !errors.Is(err, ingest.ErrUnchanged) {
		t.Fatalf("second run = %v, want ErrUnchanged", err)
	}
	if got := e.upstream.FileRequests(); got != gets {
		t.Errorf("file requests %d -> %d, want none", gets, got)
	}
	if got := e.current(t); got.Generation != before.Generation {
		t.Errorf("generation %s -> %s, want it kept", before.Generation, got.Generation)
	}
	if v := s.LoadedVersion(s.Items()[0]); v != shaA {
		t.Errorf("LoadedVersion = %q, want %s", v, shaA)
	}
}

// Ruling 3: with nothing published, or a CURRENT that cannot be read, the
// load always loads; it never reports ErrUnchanged.
func TestLoadFileFirstLoadNeverUnchanged(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, e *fileEnv){
		"nothing published": func(*testing.T, *fileEnv) {},
		"CURRENT names a missing generation": func(t *testing.T, e *fileEnv) {
			dir := store.ItemDir(e.root, Name, Name)
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte("20991231T000000Z-deadbeef.sqlite\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"corrupt CURRENT": func(t *testing.T, e *fileEnv) {
			dir := store.ItemDir(e.root, Name, Name)
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte("../elsewhere\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newFileEnv(t)
			prepare(t, e)
			if err := e.run(t, e.source("main"), nil); err != nil {
				t.Fatalf("first load = %v, want a load", err)
			}
			if n := e.upstream.FileRequests(); n != 2 {
				t.Errorf("file requests = %d, want 2", n)
			}
			if got, want := e.snapshot(t), snapshotA; !reflect.DeepEqual(got, want) {
				t.Errorf("published = %+v, want %+v", got, want)
			}
		})
	}
}

// reloaded runs a load with s and reports whether it downloaded both files,
// checking that commit A is then published and reported either way.
func (e *fileEnv) reloaded(t *testing.T, s *Source, edit func(*store.Meta)) bool {
	t.Helper()
	gets := e.upstream.FileRequests()
	err := e.run(t, s, edit)
	if err != nil && !errors.Is(err, ingest.ErrUnchanged) {
		t.Fatal(err)
	}
	got := e.upstream.FileRequests() - gets
	if (err == nil) != (got == 2) || got != 0 && got != 2 {
		t.Fatalf("load = %v with %d file requests, want nil with 2 or ErrUnchanged with 0", err, got)
	}
	if got, want := e.snapshot(t), snapshotA; !reflect.DeepEqual(got, want) {
		t.Errorf("published after the load = %+v, want %+v", got, want)
	}
	if v := s.LoadedVersion(s.Items()[0]); v != shaA {
		t.Errorf("LoadedVersion = %q, want %s", v, shaA)
	}
	return got == 2
}

// Spec msrc-source, "An unchanged commit is not reloaded", scenario "New code
// pin" (fix-api-data-edge-cases D5, O2): the same commit under another
// windows-vuln-feed pin is loaded again and published with the pin.
func TestLoadFileReloadsOnNewCodePin(t *testing.T) {
	e := newFileEnv(t)
	if !e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin1")), nil) {
		t.Fatal("the first load did not download")
	}
	if e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin1")), nil) {
		t.Error("the same pin reloaded")
	}
	if !e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin2")), nil) {
		t.Error("a new pin did not reload")
	}
	if m := e.current(t); m.UpstreamRevision != shaA || m.UpstreamVersion != "v0.0.0-pin2" || m.SchemaVersion != storeSchemaVersion {
		t.Errorf("meta = %+v; want %s, v0.0.0-pin2, %d", m, shaA, storeSchemaVersion)
	}
	if e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin2")), nil) {
		t.Error("the new pin reloaded twice")
	}
}

// Scenario "New schema version": a generation written at another schema
// version is rebuilt, and the new one records the binary's own.
func TestLoadFileReloadsOnNewSchemaVersion(t *testing.T) {
	e := newFileEnv(t)
	e.reloaded(t, e.source("main"), func(m *store.Meta) { m.SchemaVersion = 0 })
	if !e.reloaded(t, e.source("main"), nil) {
		t.Error("a generation at schema version 0 did not reload")
	}
	if v := e.current(t).SchemaVersion; v != storeSchemaVersion {
		t.Errorf("schema version = %d after the reload, want %d", v, storeSchemaVersion)
	}
	if e.reloaded(t, e.source("main"), nil) {
		t.Error("the rebuilt generation reloaded again")
	}
}

// A binary without build info reports its pin as buildinfo.Unknown, which
// matches nothing, so it always reloads.
func TestLoadFileAlwaysReloadsWithUnknownCodeVersion(t *testing.T) {
	e := newFileEnv(t)
	for i := range 2 {
		if !e.reloaded(t, e.source("main", withCodeVersion(buildinfo.Unknown)), nil) {
			t.Errorf("run %d with an unknown code version skipped", i+1)
		}
	}
}

// Spec msrc-source, "A failed MSRC load keeps the data" and "MSRC input is
// checked before it is stored": each failure leaves commit A's generation
// published.
func TestLoadFileFailureKeepsCurrent(t *testing.T) {
	// oversizedLimit is the decompressed cap of the "oversized file" case
	// (fix-integration-test-budget design D2). With the 1 GiB production cap
	// the case takes over 10 minutes under -race. TestDownloadLimits still
	// drives the 1 GiB cap itself.
	const oversizedLimit = 1 << 20
	// opts are a case's further source options; the initial load and every
	// other case keep the production cap.
	opts := map[string][]Option{
		"oversized file": {withMaxDecompressed(oversizedLimit)},
		// harden-ingest-fetch design D6: a 64 KiB budget keeps the case fast.
		"record too large": {withRecordBudget(64 << 10)},
	}
	for name, tc := range map[string]struct {
		ref     string
		prepare func(t *testing.T, up *msrctest.Upstream)
		want    string
	}{
		"unknown ref": {"nope", func(*testing.T, *msrctest.Upstream) {}, `"nope"`},
		"missing supersedence file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, supB)
			up.SetFile(shaB, msrctest.SupersedenceFile, nil)
		}, "404"},
		"malformed vulnerability file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001",]`, supB)
		}, vulnerabilityFile},
		"malformed supersedence file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, `{}`)
		}, supersedenceFile},
		"not gzip": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, supB)
			up.SetFile(shaB, msrctest.VulnerabilityFile, []byte(vulnsB))
		}, "gzip"},
		"truncated gzip": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, supB)
			gz := msrctest.Gzip(t, vulnsB)
			up.SetFile(shaB, msrctest.VulnerabilityFile, gz[:len(gz)/2])
		}, vulnerabilityFile},
		"duplicate CVE ID": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001"},{"CVEID":"CVE-2099-0001"}]`, supB)
		}, "UNIQUE constraint failed"},
		"duplicate KB": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB,
				`[{"KBID":"4000002","Supersededby":{"KBIDs":["4000003"]}},{"KBID":"4000002","Supersededby":{"KBIDs":["4000004"]}}]`)
		}, "UNIQUE constraint failed"},
		"NUL in a record": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001","Title":"a\u0000"}]`, supB)
		}, "NUL"},
		// Spec msrc-source, "An empty MSRC file fails the load" (design D10):
		// a file that stores no record would replace the source with nothing.
		"empty vulnerability file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[]`, supB)
		}, vulnerabilityFile + ": no records"},
		"supersedence file without successors": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, `[{"KBID":"4000002","Supersededby":{"KBIDs":[]}},{"KBID":"4000009"}]`)
		}, supersedenceFile + ": no records"},
		// Spec section 2: a file whose every record is skipped stores nothing,
		// so it is as empty as one with no record.
		"only advisories": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"ADV990001"},{"CVEID":"cve-2099-0001"}]`, supB)
		}, vulnerabilityFile + ": no records"},
		"only invalid KB keys": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, `[{"KBID":"123456789","Supersededby":{"KBIDs":["4000003"]}}]`)
		}, supersedenceFile + ": no records"},
		// Spec msrc-source, "MSRC input is checked before it is stored":
		// scenario "Oversized file".
		"oversized file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, supB)
			up.SetFile(shaB, msrctest.VulnerabilityFile, oversizedArray(t, oversizedLimit))
		}, "size limit"},
		// Spec msrc-source, "Each MSRC record has a size budget": scenario
		// "One huge record" (TEST-011, MSRC case), at a 64 KiB budget.
		"record too large": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001"},{"CVEID":"CVE-2099-0002","Title":"`+
				strings.Repeat("x", 65<<10)+`"}]`, supB)
		}, "record too large"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newFileEnv(t)
			if err := e.run(t, e.source("main"), nil); err != nil {
				t.Fatal(err)
			}
			before := e.current(t)
			tc.prepare(t, e.upstream)
			s := e.source(tc.ref, opts[name]...)
			err := e.run(t, s, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one naming %q", err, tc.want)
			}
			if got := e.current(t); got.Generation != before.Generation {
				t.Errorf("CURRENT names %s after the failure, want %s", got.Generation, before.Generation)
			}
			if got, want := e.snapshot(t), snapshotA; !reflect.DeepEqual(got, want) {
				t.Errorf("published data changed after the failure = %+v, want %+v", got, want)
			}
			if v := s.LoadedVersion(s.Items()[0]); v != "" {
				t.Errorf("LoadedVersion after a failure = %q, want empty", v)
			}
		})
	}
}

// oversizedArray is a gzip stream of a JSON array's opening bracket
// followed by limit bytes of whitespace, so it decompresses to one byte past
// limit: valid JSON so far, so only the size limit stops it.
func oversizedArray(t *testing.T, limit int64) []byte {
	t.Helper()
	var b bytes.Buffer
	zw, err := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(zw, "["); err != nil {
		t.Fatal(err)
	}
	spaces := bytes.Repeat([]byte{' '}, 1<<20)
	for left := limit; left > 0; {
		k := min(left, int64(len(spaces)))
		if _, err := zw.Write(spaces[:k]); err != nil {
			t.Fatal(err)
		}
		left -= k
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// loadSummary is the load's one summary line, decoded.
type loadSummary struct {
	Level                  string
	Msg                    string
	Vulnerabilities        int `json:"vulnerabilities"`
	Supersedences          int `json:"supersedences"`
	SkippedVulnerabilities int `json:"skipped_vulnerabilities"`
	SkippedSupersedences   int `json:"skipped_supersedences"`
}

// summaries runs one load with a JSON logger and returns its summary lines.
func (e *fileEnv) summaries(t *testing.T) []loadSummary {
	t.Helper()
	var buf bytes.Buffer
	if err := e.run(t, e.source("main", withLogger(slog.New(slog.NewJSONHandler(&buf, nil)))), nil); err != nil {
		t.Fatal(err)
	}
	var out []loadSummary
	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		var s loadSummary
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		if s.Msg == loadSummaryMsg {
			out = append(out, s)
		}
	}
	return out
}

// Spec section 2: a vulnerability whose ID is not of the API's CVE form,
// and a supersedence entry whose KB is not 5 to 8 digits, are skipped and
// counted; no lookup could reach them, so no response changes. Successors
// are never filtered: they are stored as upstream lists them, duplicates
// included, and the mapper orders them at read time.
func TestLoadFileSkipsInvalidIDs(t *testing.T) {
	e := newFileEnv(t)
	vulns, sup := parityFixture(t)
	e.upstream.Publish(t, "main", shaB, vulns, sup)
	got := e.summaries(t)
	want := []loadSummary{{
		Level: "WARN", Msg: loadSummaryMsg,
		Vulnerabilities: 4, Supersedences: 6, SkippedVulnerabilities: 2, SkippedSupersedences: 1,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("load summary = %+v, want %+v", got, want)
	}

	snap := e.snapshot(t)
	wantIDs := map[string]bool{"CVE-2099-0001": true, "CVE-2099-0002": true, "CVE-2099-0004": true, "CVE-2099-0005": true}
	gotIDs := map[string]bool{}
	for id := range snap.Titles {
		gotIDs[id] = true
	}
	if got, want := gotIDs, wantIDs; !reflect.DeepEqual(got, want) {
		t.Errorf("stored CVE IDs = %+v, want %+v", got, want)
	}
	wantKBs := map[string][]string{
		"4000001": {"4000002", "4000003"},
		"4000009": {"4000009"},
		"4000020": {"4000021", "4000020"},
		"4100000": {"4000010", "890830", "4000002"},
		"4200000": {"4000002", "123456789"},
		"4300000": {"4000002", "4000002", "4000003"},
	}
	if got, want := snap.KBs, wantKBs; !reflect.DeepEqual(got, want) {
		t.Errorf("stored supersedence = %+v, want %+v", got, want)
	}
	if n := e.current(t).Records; n != 4 {
		t.Errorf("meta records = %d, want 4", n)
	}
}

// A load that skips nothing still logs its summary, at Info.
func TestLoadFileSummaryWithoutSkips(t *testing.T) {
	e := newFileEnv(t)
	e.upstream.Publish(t, "main", shaB, vulnsB, supB)
	want := []loadSummary{{Level: "INFO", Msg: loadSummaryMsg, Vulnerabilities: 2, Supersedences: 2}}
	if got := e.summaries(t); !reflect.DeepEqual(got, want) {
		t.Errorf("load summary = %+v, want %+v", got, want)
	}
}

// Design D2: the temporary files go under os.TempDir and are removed when
// LoadFile returns, on success and on failure.
func TestLoadFileTempFilesRemoved(t *testing.T) {
	e := newFileEnv(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	empty := func() {
		t.Helper()
		entries, err := os.ReadDir(tmp)
		if err != nil || len(entries) != 0 {
			t.Errorf("TMPDIR holds %v (%v), want nothing", entries, err)
		}
	}
	if err := e.run(t, e.source("main"), nil); err != nil {
		t.Fatal(err)
	}
	empty()
	e.upstream.Publish(t, "main", shaB, `not json`, supB)
	if err := e.run(t, e.source("main"), nil); err == nil {
		t.Fatal("want a failure")
	}
	empty()
}

// The source is a file source only: ingest refuses one that is both kinds.
func TestFileSourceIdentity(t *testing.T) {
	s := NewSource(defaultMSRC, "")
	if _, ok := any(s).(ingest.DBSource); ok {
		t.Error("*Source is an ingest.DBSource, want a file source only")
	}
	it := s.Items()[0]
	if s.StoreItem(it) != "msrc" || s.SchemaVersion() != storeSchemaVersion {
		t.Errorf("StoreItem, SchemaVersion = %q, %d; want msrc, %d", s.StoreItem(it), s.SchemaVersion(), storeSchemaVersion)
	}
}

// Every row is stored whatever the insert batch size: rows that end a batch,
// a batch left part full, and an empty last batch after an exact multiple.
// The parity fixture stores 4 of its 6 vulnerabilities and 6 of its 7
// supersedences.
func TestLoadFileAcrossBatches(t *testing.T) {
	saved := insertBatch
	t.Cleanup(func() { insertBatch = saved })
	var want snapshot
	for _, size := range []int{saved, 1, 2, 3} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			insertBatch = size
			e := newFileEnv(t)
			vulns, sup := parityFixture(t)
			e.upstream.Publish(t, "main", shaB, vulns, sup)
			if err := e.run(t, e.source("main"), nil); err != nil {
				t.Fatal(err)
			}
			got := e.snapshot(t)
			if size == saved {
				if len(got.Titles) != 4 || len(got.KBs) != 6 {
					t.Fatalf("batch size %d stored %d vulnerabilities and %d supersedences, want 4 and 6", size, len(got.Titles), len(got.KBs))
				}
				want = got
				return
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("batch size %d stored %+v, want %+v", size, got, want)
			}
		})
	}
}

// A load that fails because a file stores nothing logs no summary, so no
// success-looking line comes before the failure.
func TestLoadFileEmptyLogsNoSummary(t *testing.T) {
	for name, files := range map[string][2]string{
		"no vulnerability": {`[{"CVEID":"ADV990001"}]`, supB},
		"no supersedence":  {vulnsB, `[{"KBID":"123456789","Supersededby":{"KBIDs":["4000003"]}}]`},
	} {
		t.Run(name, func(t *testing.T) {
			e := newFileEnv(t)
			e.upstream.Publish(t, "main", shaB, files[0], files[1])
			var buf bytes.Buffer
			err := e.run(t, e.source("main", withLogger(slog.New(slog.NewJSONHandler(&buf, nil)))), nil)
			if !errors.Is(err, errNoRecords) {
				t.Fatalf("load = %v, want errNoRecords", err)
			}
			if strings.Contains(buf.String(), loadSummaryMsg) {
				t.Errorf("a load that stored nothing logged its summary:\n%s", buf.String())
			}
		})
	}
}
