//go:build integration

package msrc

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/buildinfo"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
)

// Commit A and commit B of a fake upstream (hand-built, design D11).
const (
	vulnsA = `[{"CVEID":"CVE-2099-0001","Title":"A one","Products":[{"Name":"Windows","KBs":[{"Article":"5000001"}]}]},
	           {"CVEID":"CVE-2099-0002","Title":"A two","Products":null},
	           {"CVEID":"ADV990001","Title":"An advisory"}]`
	supA   = `[{"KBID":"4000001","Supersededby":{"KBIDs":["4000002","4000003"]}}]`
	vulnsB = `[{"CVEID":"CVE-2099-0001","Title":"B one","Products":[]},
	           {"CVEID":"CVE-2099-0003","Title":"B three"}]`
	supB = `[{"KBID":"4000002","Supersededby":{"KBIDs":["4000003"]}},{"KBID":"4000009","Supersededby":{"KBIDs":["4000010"]}}]`
)

// loadEnv is a prepared database plus a fake upstream with commit A on main.
type loadEnv struct {
	pg       *dbtest.Postgres
	ingest   string
	serve    string
	upstream *msrctest.Upstream
}

func newLoadEnv(t *testing.T) *loadEnv {
	t.Helper()
	pg := preparedDB(t)
	up := msrctest.New(t)
	up.Publish(t, "main", shaA, vulnsA, supA)
	in, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return &loadEnv{pg: pg, ingest: in, serve: pg.ServeDSN, upstream: up}
}

// source returns an msrc source reading from the fake upstream, with any
// further options after the base URLs.
func (e *loadEnv) source(ref string, opts ...Option) *Source {
	opts = append([]Option{WithBaseURLs(e.upstream.URL, e.upstream.URL)}, opts...)
	return NewSource(config.MSRCSource{Enabled: true, Ref: ref}, "", opts...)
}

func (e *loadEnv) load(t *testing.T, s *Source) error {
	t.Helper()
	return s.Load(context.Background(), e.ingest, s.Items()[0])
}

// snapshot is every MSRC row: CVE ID -> title, KB -> successors, and the
// recorded commit.
type snapshot struct {
	titles map[string]string
	kbs    map[string][]string
	commit string
}

func (e *loadEnv) snapshot(t *testing.T) snapshot {
	t.Helper()
	conn := connect(t, e.serve)
	ctx := context.Background()
	snap := snapshot{titles: map[string]string{}, kbs: map[string][]string{}}
	rows, err := conn.Query(ctx, `SELECT cve_id, record FROM vulnerabilities`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		var rec map[string]any
		if err := rows.Scan(&id, &rec); err != nil {
			t.Fatal(err)
		}
		title, _ := rec["Title"].(string)
		snap.titles[id] = title
	}
	rows.Close()
	rows, err = conn.Query(ctx, `SELECT kb_id, superseded_by FROM kb_supersedence`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var kb string
		var by []string
		if err := rows.Scan(&kb, &by); err != nil {
			t.Fatal(err)
		}
		snap.kbs[kb] = by
	}
	rows.Close()
	if err := conn.QueryRow(ctx, `SELECT commit_sha FROM load_meta`).Scan(&snap.commit); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	return snap
}

func (s snapshot) equal(o snapshot) bool {
	if s.commit != o.commit || len(s.titles) != len(o.titles) || len(s.kbs) != len(o.kbs) {
		return false
	}
	for k, v := range s.titles {
		if o.titles[k] != v {
			return false
		}
	}
	for k, v := range s.kbs {
		if !slices.Equal(o.kbs[k], v) {
			return false
		}
	}
	return true
}

// snapshotA is what commit A loads.
var snapshotA = snapshot{
	titles: map[string]string{"CVE-2099-0001": "A one", "CVE-2099-0002": "A two", "ADV990001": "An advisory"},
	kbs:    map[string][]string{"4000001": {"4000002", "4000003"}},
	commit: shaA,
}

// Spec msrc-source, "An MSRC load replaces all MSRC data at once": scenario
// "Reload"; and "MSRC data comes from one commit of the configured ref".
func TestLoadReplaces(t *testing.T) {
	e := newLoadEnv(t)
	s := e.source("main")
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	if got := e.snapshot(t); !got.equal(snapshotA) {
		t.Fatalf("after A: %+v, want %+v", got, snapshotA)
	}
	if s.LoadedVersion(s.Items()[0]) != shaA {
		t.Errorf("LoadedVersion = %q, want %s", s.LoadedVersion(s.Items()[0]), shaA)
	}

	e.upstream.Publish(t, "main", shaB, vulnsB, supB)
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	want := snapshot{
		titles: map[string]string{"CVE-2099-0001": "B one", "CVE-2099-0003": "B three"},
		kbs:    map[string][]string{"4000002": {"4000003"}, "4000009": {"4000010"}},
		commit: shaB,
	}
	if got := e.snapshot(t); !got.equal(want) {
		t.Errorf("after B: %+v, want exactly B's rows %+v", got, want)
	}
	if s.LoadedVersion(s.Items()[0]) != shaB {
		t.Errorf("LoadedVersion = %q, want %s", s.LoadedVersion(s.Items()[0]), shaB)
	}
}

// The stored record is upstream's shape, so the mapper can run at read
// time (design D4).
func TestLoadStoresUpstreamJSON(t *testing.T) {
	e := newLoadEnv(t)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	conn := connect(t, e.serve)
	var raw []byte
	if err := conn.QueryRow(context.Background(), `SELECT record::text FROM vulnerabilities WHERE cve_id = 'CVE-2099-0001'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var rec struct {
		CVEID    string
		Products []struct {
			Name string
			KBs  []struct{ Article string }
		}
	}
	if err := json.Unmarshal(raw, &rec); err != nil || rec.CVEID != "CVE-2099-0001" || rec.Products[0].KBs[0].Article != "5000001" {
		t.Errorf("record = %s (%v)", raw, err)
	}
}

// Spec msrc-source, "An MSRC load replaces all MSRC data at once": scenario
// "Read during a load". A reader sees commit A until B commits, never an
// empty table.
func TestLoadReadsDuringLoad(t *testing.T) {
	e := newLoadEnv(t)
	s := e.source("main")
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	e.upstream.Publish(t, "main", shaB, vulnsB, supB)

	reader := connect(t, e.serve)
	ctx := context.Background()
	var checked bool
	s.beforeCommit = func() {
		checked = true
		var title string
		var n int
		if err := reader.QueryRow(ctx, `SELECT record->>'Title' FROM vulnerabilities WHERE cve_id = 'CVE-2099-0002'`).Scan(&title); err != nil || title != "A two" {
			t.Errorf("during the load: CVE-2099-0002 = %q, %v; want commit A's record", title, err)
		}
		if err := reader.QueryRow(ctx, `SELECT count(*) FROM vulnerabilities`).Scan(&n); err != nil || n != len(snapshotA.titles) {
			t.Errorf("during the load: %d rows, %v; want A's %d", n, err, len(snapshotA.titles))
		}
	}
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	if !checked {
		t.Fatal("the hook never ran")
	}
	var n int
	if err := reader.QueryRow(ctx, `SELECT count(*) FROM vulnerabilities WHERE cve_id = 'CVE-2099-0002'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("after the commit: CVE-2099-0002 rows = %d, %v; want 0", n, err)
	}
}

// Spec msrc-source, "An unchanged commit is not reloaded" (O8).
func TestLoadSkipsUnchangedCommit(t *testing.T) {
	e := newLoadEnv(t)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	before, gets := e.snapshot(t), e.upstream.FileRequests()

	s := e.source("main") // a new run: a fresh source
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	if got := e.upstream.FileRequests(); got != gets {
		t.Errorf("file requests %d -> %d, want none", gets, got)
	}
	if got := e.snapshot(t); !got.equal(before) {
		t.Errorf("rows changed: %+v", got)
	}
	if s.LoadedVersion(s.Items()[0]) != shaA {
		t.Errorf("LoadedVersion = %q, want %s", s.LoadedVersion(s.Items()[0]), shaA)
	}
}

// loadMeta reads the three values the skip rule compares.
func (e *loadEnv) loadMeta(t *testing.T) (commit, code string, schemaVersion int) {
	t.Helper()
	conn := connect(t, e.serve)
	err := conn.QueryRow(context.Background(), `SELECT commit_sha, code_version, schema_version FROM load_meta`).Scan(&commit, &code, &schemaVersion)
	if err != nil {
		t.Fatal(err)
	}
	return commit, code, schemaVersion
}

// setLoadMeta overwrites the recorded code version and schema version, as the
// ingest role, to stand in for data loaded by another binary.
func (e *loadEnv) setLoadMeta(t *testing.T, code string, schemaVersion int) {
	t.Helper()
	conn := connect(t, e.pg.IngestDSN)
	if _, err := conn.Exec(context.Background(), `UPDATE load_meta SET code_version = $1, schema_version = $2`, code, schemaVersion); err != nil {
		t.Fatal(err)
	}
}

// reloaded runs a load with s and reports whether it downloaded both files
// and left every row as commit A's, with the item recorded at commit A.
func (e *loadEnv) reloaded(t *testing.T, s *Source) bool {
	t.Helper()
	gets := e.upstream.FileRequests()
	if err := e.load(t, s); err != nil {
		t.Fatal(err)
	}
	got := e.upstream.FileRequests() - gets
	if got != 0 && got != 2 {
		t.Fatalf("%d file requests in one load, want 0 or 2", got)
	}
	if snap := e.snapshot(t); !snap.equal(snapshotA) {
		t.Errorf("rows after the load = %+v, want commit A's", snap)
	}
	if s.LoadedVersion(s.Items()[0]) != shaA {
		t.Errorf("LoadedVersion = %q, want %s", s.LoadedVersion(s.Items()[0]), shaA)
	}
	return got == 2
}

// Spec msrc-source, "An unchanged commit is not reloaded", scenario "New code
// pin" (fix-api-data-edge-cases D5, O2): the same commit under another
// windows-vuln-feed pin is downloaded and replaced, and recorded with the pin.
func TestLoadReloadsOnNewCodePin(t *testing.T) {
	e := newLoadEnv(t)
	if !e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin1"))) {
		t.Fatal("the first load did not download")
	}
	if e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin1"))) {
		t.Error("the same pin reloaded")
	}
	if !e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin2"))) {
		t.Error("a new pin did not reload")
	}
	if commit, code, v := e.loadMeta(t); commit != shaA || code != "v0.0.0-pin2" || v != latestVersion() {
		t.Errorf("load_meta = %q, %q, %d; want %s, v0.0.0-pin2, %d", commit, code, v, shaA, latestVersion())
	}
	if e.reloaded(t, e.source("main", withCodeVersion("v0.0.0-pin2"))) {
		t.Error("the new pin reloaded twice")
	}
}

// Scenario "New schema version": data stored at an older MSRC schema version
// is reloaded, and the row then holds the binary's own.
func TestLoadReloadsOnNewSchemaVersion(t *testing.T) {
	e := newLoadEnv(t)
	e.reloaded(t, e.source("main"))
	e.setLoadMeta(t, upstreamVersion(), latestVersion()-1)
	if !e.reloaded(t, e.source("main")) {
		t.Error("data stored at an older schema version did not reload")
	}
	if _, _, v := e.loadMeta(t); v != latestVersion() {
		t.Errorf("schema_version = %d after the reload, want %d", v, latestVersion())
	}
}

// Scenario "Data stored before the pin was recorded": a row holding ” and 0
// reloads once, then the same binary skips.
func TestLoadReloadsDataStoredBeforePinOnce(t *testing.T) {
	e := newLoadEnv(t)
	e.reloaded(t, e.source("main"))
	e.setLoadMeta(t, "", 0)
	if !e.reloaded(t, e.source("main")) {
		t.Error("a row without a recorded pin did not reload")
	}
	if e.reloaded(t, e.source("main")) {
		t.Error("the row reloaded a second time")
	}
}

// A binary without build info reports its pin as buildinfo.Unknown, which
// matches nothing, so it always reloads.
func TestLoadAlwaysReloadsWithUnknownCodeVersion(t *testing.T) {
	e := newLoadEnv(t)
	for i := range 2 {
		if !e.reloaded(t, e.source("main", withCodeVersion(buildinfo.Unknown))) {
			t.Errorf("run %d with an unknown code version skipped", i+1)
		}
	}
}

// Spec msrc-source, "A failed MSRC load keeps the data" and "MSRC input is
// checked before it is stored": each failure leaves commit A's rows.
func TestLoadFailureKeepsRows(t *testing.T) {
	// oversizedLimit is the decompressed cap of the "oversized file" case
	// (fix-integration-test-budget design D2). With the 1 GiB production cap
	// the case takes over 10 minutes under -race: encoding/json keeps the
	// whole whitespace run in its buffer and re-copies it on every gzip
	// read, and the race detector instruments each copy. TestDownloadLimits
	// still drives the 1 GiB cap itself.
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
		"duplicate CVE ID": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001"},{"CVEID":"CVE-2099-0001"}]`, supB)
		}, "duplicate key"},
		"NUL in a record": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[{"CVEID":"CVE-2099-0001","Title":"a\u0000"}]`, supB)
		}, "NUL"},
		// Spec msrc-source, "An empty MSRC file fails the load" (design D10):
		// a file that stores no record would replace the source with nothing.
		"empty vulnerability file": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, `[]`, supB)
		}, vulnerabilityFile},
		"supersedence file without successors": {"main", func(t *testing.T, up *msrctest.Upstream) {
			up.Publish(t, "main", shaB, vulnsB, `[{"KBID":"4000002","Supersededby":{"KBIDs":[]}},{"KBID":"4000009"}]`)
		}, supersedenceFile},
		// Spec msrc-source, "MSRC input is checked before it is stored":
		// scenario "Oversized file". The decoder reads whitespace past the
		// source's limit, inside the transaction, so the rollback keeps A.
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
			e := newLoadEnv(t)
			if err := e.load(t, e.source("main")); err != nil {
				t.Fatal(err)
			}
			tc.prepare(t, e.upstream)
			s := e.source(tc.ref, opts[name]...)
			err := e.load(t, s)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one naming %q", err, tc.want)
			}
			if got := e.snapshot(t); !got.equal(snapshotA) {
				t.Errorf("rows changed after the failure: %+v", got)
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

// Design D2: the temporary files go under os.TempDir and are removed when
// Load returns, on success and on failure.
func TestLoadTempFilesRemoved(t *testing.T) {
	e := newLoadEnv(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	empty := func() {
		t.Helper()
		entries, err := os.ReadDir(tmp)
		if err != nil || len(entries) != 0 {
			t.Errorf("TMPDIR holds %v (%v), want nothing", entries, err)
		}
	}
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	empty()
	e.upstream.Publish(t, "main", shaB, `not json`, supB)
	if err := e.load(t, e.source("main")); err == nil {
		t.Fatal("want a failure")
	}
	empty()
}

var _ ingest.LoadedVersioner = (*Source)(nil)
