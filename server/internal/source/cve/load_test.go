package cve

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/status"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

var _ ingest.FileSource = (*Source)(nil)

// cveDiscard is a logger for ingest.Run that drops every line.
var cveDiscard = slog.New(slog.DiscardHandler)

// allFeeds enables every cve feed.
var allFeeds = parityAll

// freshRecord returns a deep copy of rec, one of the eight feed models: a
// fixture built afresh, since the writer's caller zeroes what it emitted
// (phase 3 ruling F1).
func freshRecord(rec any) any {
	switch r := rec.(type) {
	case models.Nvd:
		return parityCopy(r)
	case models.Vulncheck:
		return parityCopy(r)
	case models.Euvd:
		return parityCopy(r)
	case models.Cisco:
		return parityCopy(r)
	case models.Paloalto:
		return parityCopy(r)
	case models.Mitre:
		return parityCopy(r)
	case models.Fortinet:
		return parityCopy(r)
	case models.Jvn:
		return parityCopy(r)
	}
	panic(fmt.Sprintf("freshRecord: %T is no feed model", rec))
}

// emitStep is a fetch step that emits a fresh copy of each record, with its
// source, on every call.
func emitStep(recs []fetched) FetchStep {
	return func(_ context.Context, emit Emit) error {
		for _, r := range recs {
			if err := emit(freshRecord(r.rec), r.source); err != nil {
				return err
			}
		}
		return nil
	}
}

// parityEmits returns what a load of feed's parity fixtures emits, as
// fresh copies: nvd's records converted from the NVD tree, each with its
// file's bytes; mitre's from the MITRE tree; the others' parityRecords.
func parityEmits(t *testing.T, feed string) []fetched {
	t.Helper()
	var out []fetched
	switch feed {
	case FeedNVD:
		files := nvdFixtures(t)
		for _, r := range parityNvd(t) {
			out = append(out, fetched{r, files[r.CveID]})
		}
	case FeedMitre:
		for _, r := range parityMitre(t) {
			out = append(out, fetched{r, nil})
		}
	default:
		for _, r := range parityRecords(feed) {
			out = append(out, fetched{r, nil})
		}
	}
	return out
}

// fixtureStep returns the fetch step that loads recs as feed. A nil recs
// loads feed's parity fixtures: for nvd and mitre it points the real
// default step's fetch seam at a fresh copy of Task 1's tree on every call
// and returns nil (the default step); for the others it emits
// parityRecords(feed). Otherwise the step emits a fresh copy of each of
// recs, with no source.
func fixtureStep(t *testing.T, feed string, recs []any) FetchStep {
	t.Helper()
	upstreamSettings(t)
	if recs == nil {
		switch feed {
		case FeedNVD:
			fetchSwap(t, &nvdFetch, func() (string, error) { return nvdTree(t), nil })
			return nil
		case FeedMitre:
			fetchSwap(t, &mitreFetch, func() (string, error) { return mitreTree(t), nil })
			return nil
		}
		recs = parityRecords(feed)
	}
	in := make([]fetched, len(recs))
	for i, r := range recs {
		in[i] = fetched{rec: r}
	}
	return emitStep(in)
}

// loadFileWith does for one feed what ingest.Run does without its lock and
// status records: a build, LoadFile with step (nil: the feed's default
// step), then Publish on success and Discard otherwise. warn, which may be
// nil, receives the build's warnings. It returns LoadFile's error.
func loadFileWith(ctx context.Context, t *testing.T, root, feed string, step FetchStep, warn func(string, ...any)) error {
	t.Helper()
	var steps map[string]FetchStep
	if step != nil {
		steps = map[string]FetchStep{feed: step}
	}
	src := NewSource(allFeeds, WithFetchSteps(steps))
	it := ingest.Item{Feed: feed, Enabled: true}
	b, err := store.NewBuild(ctx, root, Name, src.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	b.Warn = warn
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

// publishFeed loads recs as feed into root (see fixtureStep: nil recs
// loads feed's parity fixtures, nvd and mitre through the real default
// steps over Task 1's trees), publishes it as ingest.Run does without its
// lock and status records, and returns the published meta.
func publishFeed(t *testing.T, root, feed string, recs []any) store.Meta {
	t.Helper()
	if err := loadFileWith(context.Background(), t, root, feed, fixtureStep(t, feed, recs), nil); err != nil {
		t.Fatalf("load %s: %v", feed, err)
	}
	m, err := store.Current(context.Background(), root, Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// runFeed runs ingest for feed alone under root, with its fetch step
// replaced by step (nil: the default step).
func runFeed(t *testing.T, root, feed string, step FetchStep) ingest.Result {
	t.Helper()
	upstreamSettings(t)
	var steps map[string]FetchStep
	if step != nil {
		steps = map[string]FetchStep{feed: step}
	}
	src := NewSource(allFeeds, WithFetchSteps(steps))
	items, err := ingest.Select(src, ingest.Selection{Feed: feed})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ingest.Run(context.Background(), src, items, ingest.Options{StorageDir: root, CodeVersion: "test", Logger: cveDiscard})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// warning is one Warn call.
type warning struct {
	msg   string
	attrs map[string]string
}

// warnings returns a Warn function that records each call in *out.
func warnings(out *[]warning) func(string, ...any) {
	return func(msg string, args ...any) {
		w := warning{msg: msg, attrs: map[string]string{}}
		for i := 0; i+1 < len(args); i += 2 {
			w.attrs[fmt.Sprint(args[i])] = fmt.Sprint(args[i+1])
		}
		*out = append(*out, w)
	}
}

// warned returns the warnings in ws whose message is msg.
func warned(ws []warning, msg string) []warning {
	var out []warning
	for _, w := range ws {
		if w.msg == msg {
			out = append(out, w)
		}
	}
	return out
}

const (
	skippedMsg  = "skipped records and CPE rows outside the API's forms"
	noSourceMsg = "nvd records stored without their source"
)

// currentGeneration is the file CURRENT names for feed, or "" when nothing
// is published.
func currentGeneration(t *testing.T, root, feed string) string {
	t.Helper()
	m, err := store.Current(context.Background(), root, Name, storeItem(feed))
	if errors.Is(err, store.ErrNotPublished) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return m.Generation
}

// tempBuilds lists the build files left in feed's item directory.
func tempBuilds(t *testing.T, root, feed string) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(store.ItemDir(root, Name, storeItem(feed)), ".*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// feedStatus returns feed's status record under root.
func feedStatus(t *testing.T, root, feed string) (status.Record, bool) {
	t.Helper()
	recs, err := status.Files{Dir: filepath.Join(root, "status")}.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recs {
		if r.Source == Name && r.Feed == feed {
			return r, true
		}
	}
	return status.Record{}, false
}

// openGeneration opens feed's published generation under root read-only.
func openGeneration(t *testing.T, root, feed string) *sql.DB {
	t.Helper()
	gen := currentGeneration(t, root, feed)
	if gen == "" {
		t.Fatalf("%s: nothing published", feed)
	}
	path := filepath.Join(store.ItemDir(root, Name, storeItem(feed)), gen)
	db, err := sql.Open(store.Driver, "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// storedRow is one record row, decoded.
type storedRow struct {
	// raw is the model column as stored.
	raw []byte
	// models is the record array's elements.
	models [][]byte
	// source is the source column decompressed; nil when NULL.
	source []byte
	sha    sql.NullString
}

// storedRecords reads every record row of feed's published generation.
func storedRecords(t *testing.T, root, feed string) map[string]storedRow {
	t.Helper()
	rows, err := openGeneration(t, root, feed).QueryContext(context.Background(), "SELECT cve_id, model, source, source_sha256 FROM record")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]storedRow{}
	for rows.Next() {
		var (
			id          string
			model, srcZ []byte
			r           storedRow
		)
		if err := rows.Scan(&id, &model, &srcZ, &r.sha); err != nil {
			t.Fatal(err)
		}
		r.raw = model
		plain, err := store.Decompress(model)
		if err != nil {
			t.Fatalf("%s: model: %v", id, err)
		}
		var elems []json.RawMessage
		if err := json.Unmarshal(plain, &elems); err != nil {
			t.Fatalf("%s: model is not a JSON array: %v", id, err)
		}
		for _, e := range elems {
			r.models = append(r.models, e)
		}
		if srcZ != nil {
			if r.source, err = store.Decompress(srcZ); err != nil {
				t.Fatalf("%s: source: %v", id, err)
			}
		}
		out[id] = r
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// cpeTuple joins one cpe_row's columns, all but seq, with NUL.
func cpeTuple(cveID string, c models.CpeBase, env []byte) string {
	e := "NULL"
	if env != nil {
		e = string(env)
	}
	return strings.Join([]string{
		c.Part, c.Vendor, c.Product, cveID, c.URI, c.FormattedString, c.WellFormedName,
		c.Version, c.Update, c.Edition, c.Language, c.SoftwareEdition, c.TargetSW, c.TargetHW, c.Other,
		c.VersionStartIncluding, c.VersionStartExcluding, c.VersionEndIncluding, c.VersionEndExcluding, e,
	}, "\x00")
}

// storedCpeRows reads every cpe_row of feed's published generation as a
// cpeTuple, sorted.
func storedCpeRows(t *testing.T, root, feed string) []string {
	t.Helper()
	rows, err := openGeneration(t, root, feed).QueryContext(context.Background(), `SELECT part, vendor, product, cve_id, uri, fs, wfn,
  version, cpe_update, edition, language, software_edition, target_sw, target_hw, other,
  version_start_including, version_start_excluding, version_end_including, version_end_excluding, env FROM cpe_row`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var (
			id  string
			c   models.CpeBase
			env []byte
		)
		if err := rows.Scan(&c.Part, &c.Vendor, &c.Product, &id, &c.URI, &c.FormattedString, &c.WellFormedName,
			&c.Version, &c.Update, &c.Edition, &c.Language, &c.SoftwareEdition, &c.TargetSW, &c.TargetHW, &c.Other,
			&c.VersionStartIncluding, &c.VersionStartExcluding, &c.VersionEndIncluding, &c.VersionEndExcluding, &env); err != nil {
			t.Fatal(err)
		}
		out = append(out, cpeTuple(id, c, env))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

// storedAdvisories reads every advisory row of feed's published generation,
// in key order.
func storedAdvisories(t *testing.T, root, feed string) [][2]string {
	t.Helper()
	rows, err := openGeneration(t, root, feed).QueryContext(context.Background(), "SELECT advisory_id, cve_id FROM advisory ORDER BY advisory_id, cve_id")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out [][2]string
	for rows.Next() {
		var p [2]string
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// marshal is json.Marshal that fails t.
func marshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFileSourceIdentity(t *testing.T) {
	s := NewSource(defaultCVE)
	if got := s.StoreItem(ingest.Item{Feed: FeedEUVD}); got != "euvd" {
		t.Errorf("StoreItem(euvd) = %q, want euvd", got)
	}
	if got := s.SchemaVersion(); got != 1 {
		t.Errorf("SchemaVersion() = %d, want 1", got)
	}
	var src ingest.Source = s
	if _, ok := src.(ingest.FileSource); !ok {
		t.Error("the cve source is not an ingest.FileSource")
	}
	if err := ingest.CheckSources([]ingest.Source{src}); err != nil {
		t.Error(err)
	}
}

// Every feed publishes its own generation under cve/<feed>, with go-cve's
// version, no upstream revision, and its record rows counted.
func TestLoadFilePublishesFeed(t *testing.T) {
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			root := t.TempDir()
			m := publishFeed(t, root, feed, nil)
			if _, err := os.Stat(filepath.Join(root, Name, feed, "CURRENT")); err != nil {
				t.Errorf("no CURRENT in cve/%s: %v", feed, err)
			}
			if m.Module != "cve" || m.Item != feed || m.SchemaVersion != 1 {
				t.Errorf("meta module %q, item %q, schema %d; want cve, %s, 1", m.Module, m.Item, m.SchemaVersion, feed)
			}
			if m.UpstreamVersion != upstreamVersion() || m.UpstreamRevision != "" {
				t.Errorf("meta upstream %q revision %q; want %q and none", m.UpstreamVersion, m.UpstreamRevision, upstreamVersion())
			}
			if n := int64(len(storedRecords(t, root, feed))); m.Records != n || n == 0 {
				t.Errorf("meta records %d, record rows %d; want equal and not zero", m.Records, n)
			}
		})
	}
}

// Each CVE's row holds, as a multiset, exactly the emitted records filed
// under it.
func TestLoadFileStoresRecords(t *testing.T) {
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			root := t.TempDir()
			publishFeed(t, root, feed, nil)
			want := map[string][][]byte{}
			for _, e := range parityEmits(t, feed) {
				keys, _ := recordKeys(e.rec)
				for _, k := range keys {
					want[k] = append(want[k], marshal(t, e.rec))
				}
			}
			got := map[string][][]byte{}
			for id, r := range storedRecords(t, root, feed) {
				got[id] = r.models
			}
			sorted := func(m map[string][][]byte) map[string][][]byte {
				for k := range m {
					slices.SortFunc(m[k], bytes.Compare)
				}
				return m
			}
			if !maps.EqualFunc(sorted(got), sorted(want), func(a, b [][]byte) bool { return slices.EqualFunc(a, b, bytes.Equal) }) {
				t.Errorf("stored CVEs %v, want %v (or their records differ)", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
			}
		})
	}
}

// The cpe_row multiset is cpeRows over the stored records, with each NVD
// row's EnvCpes as JSON; euvd and mitre hold none.
func TestLoadFileCpeRows(t *testing.T) {
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			root := t.TempDir()
			publishFeed(t, root, feed, nil)
			var want []string
			for _, e := range parityEmits(t, feed) {
				keys, _ := recordKeys(e.rec)
				for _, k := range keys {
					for _, row := range cpeRows(e.rec) {
						var env []byte
						if len(row.env) > 0 {
							env = marshal(t, row.env)
						}
						want = append(want, cpeTuple(k, row.CpeBase, env))
					}
				}
			}
			slices.Sort(want)
			got := storedCpeRows(t, root, feed)
			if !slices.Equal(got, want) {
				t.Errorf("cpe_row holds %d rows, want %d:\ngot  %q\nwant %q", len(got), len(want), got, want)
			}
			if (feed == FeedEUVD || feed == FeedMitre) != (len(got) == 0) {
				t.Errorf("%s holds %d CPE rows; only euvd and mitre hold none", feed, len(got))
			}
		})
	}
}

// The advisory rows are advisoryPairs over the fixtures, each pair once,
// for the four advisory feeds; the other feeds hold none.
func TestLoadFileAdvisories(t *testing.T) {
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			root := t.TempDir()
			publishFeed(t, root, feed, nil)
			var want [][2]string
			for _, e := range parityEmits(t, feed) {
				pairs, _ := advisoryPairs(e.rec)
				want = append(want, pairs...)
			}
			slices.SortFunc(want, func(a, b [2]string) int { return strings.Compare(a[0]+"\x00"+a[1], b[0]+"\x00"+b[1]) })
			want = slices.Compact(want)
			got := storedAdvisories(t, root, feed)
			if !slices.Equal(got, want) {
				t.Errorf("advisory rows %v, want %v", got, want)
			}
			advisoryFeed := feed == FeedEUVD || feed == FeedFortinet || feed == FeedPaloAlto || feed == FeedCisco
			if advisoryFeed == (len(got) == 0) {
				t.Errorf("%s holds %d advisory rows; want some exactly for euvd, fortinet, paloalto and cisco", feed, len(got))
			}
		})
	}
	// Spot checks against the fixtures themselves.
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, nil)
	got := storedAdvisories(t, root, FeedCisco)
	for _, p := range [][2]string{
		{"cisco-sa-asaftd-persist-rce-FLsNXF4h", "CVE-2024-20353"},
		{"cisco-sa-asaftd-persist-rce-FLsNXF4h", "CVE-2024-20359"},
	} {
		if !slices.Contains(got, p) {
			t.Errorf("cisco advisory rows %v, want %v among them", got, p)
		}
	}
}

// Each NVD row's source is its tree file, compressed, with the file's
// SHA-256 in hex; no record is stored without its source.
func TestLoadFileNvdSource(t *testing.T) {
	root := t.TempDir()
	var ws []warning
	if err := loadFileWith(context.Background(), t, root, FeedNVD, fixtureStep(t, FeedNVD, nil), warnings(&ws)); err != nil {
		t.Fatal(err)
	}
	files := nvdFixtures(t)
	rows := storedRecords(t, root, FeedNVD)
	if len(rows) == 0 {
		t.Fatal("no nvd record stored")
	}
	for id, r := range rows {
		want, ok := files[id]
		if !ok {
			t.Errorf("%s: stored, but no fixture file", id)
			continue
		}
		sum := sha256.Sum256(want)
		if !bytes.Equal(r.source, want) || r.sha.String != hex.EncodeToString(sum[:]) {
			t.Errorf("%s: source %d bytes, sha256 %v; want the file's %d bytes and %x", id, len(r.source), r.sha, len(want), sum)
		}
	}
	if w := warned(ws, noSourceMsg); len(w) != 0 {
		t.Errorf("warned %v for a tree with every file", w)
	}
	// Other feeds carry no source.
	root = t.TempDir()
	publishFeed(t, root, FeedCisco, nil)
	for id, r := range storedRecords(t, root, FeedCisco) {
		if r.source != nil || r.sha.Valid {
			t.Errorf("cisco %s has a source", id)
		}
	}
}

// Review focus 5: a converted CVE whose file is not at <year>/<CveID>.json
// loads with NULL source and sha256, the item publishes, and one warning
// counts it.
func TestLoadNvdSourceMissing(t *testing.T) {
	upstreamSettings(t)
	fetchSwap(t, &nvdFetch, func() (string, error) {
		tree := nvdTree(t)
		dir := filepath.Join(tree, nvdDir, "2024")
		if err := os.Rename(filepath.Join(dir, "CVE-2024-3400.json"), filepath.Join(dir, "renamed.json")); err != nil {
			return "", err
		}
		return tree, nil
	})
	root := t.TempDir()
	var ws []warning
	if err := loadFileWith(context.Background(), t, root, FeedNVD, nil, warnings(&ws)); err != nil {
		t.Fatal(err)
	}
	rows := storedRecords(t, root, FeedNVD)
	r, ok := rows["CVE-2024-3400"]
	if !ok {
		t.Fatalf("CVE-2024-3400 not stored; rows %v", slices.Sorted(maps.Keys(rows)))
	}
	if r.source != nil || r.sha.Valid {
		t.Errorf("CVE-2024-3400: source %d bytes, sha256 %v; want both NULL", len(r.source), r.sha)
	}
	for id, r := range rows {
		if id != "CVE-2024-3400" && r.source == nil {
			t.Errorf("%s lost its source", id)
		}
	}
	w := warned(ws, noSourceMsg)
	if len(w) != 1 || w[0].attrs["count"] != "1" || w[0].attrs["feed"] != FeedNVD {
		t.Errorf("warnings %v, want one %q with feed nvd and count 1", ws, noSourceMsg)
	}
}

// Review focus 5: an NVD CVE that reaches the writer twice, within one
// flush or across two, has no single source, so it loads with NULL source
// and sha256 and is counted once; the item still publishes.
func TestLoadNvdReachedTwice(t *testing.T) {
	var three, others []fetched
	for _, e := range parityEmits(t, FeedNVD) {
		switch id := e.rec.(models.Nvd).CveID; {
		case id == "CVE-2024-3400":
			three = append(three, e)
		case cveid.Valid(id):
			others = append(others, e)
		}
	}
	if len(three) != 1 || len(others) == 0 {
		t.Fatalf("%d CVE-2024-3400 fixtures and %d others, want 1 and some", len(three), len(others))
	}
	second := parityCopy(three[0].rec.(models.Nvd))
	second.Descriptions = []models.NvdDescription{{Lang: "en", Value: "reached again"}}
	other := others[0]
	for _, batch := range []int{100, 1} {
		fetchSwap(t, &insertBatch, batch)
		root := t.TempDir()
		var ws []warning
		in := []fetched{three[0], other, {second, three[0].source}}
		if err := loadFileWith(context.Background(), t, root, FeedNVD, emitStep(in), warnings(&ws)); err != nil {
			t.Fatal(err)
		}
		rows := storedRecords(t, root, FeedNVD)
		r := rows["CVE-2024-3400"]
		if len(r.models) != 2 || r.source != nil || r.sha.Valid {
			t.Errorf("batch %d: CVE-2024-3400 holds %d records, source %d bytes, sha256 %v; want 2 and both NULL", batch, len(r.models), len(r.source), r.sha)
		}
		if id := other.rec.(models.Nvd).CveID; rows[id].source == nil {
			t.Errorf("batch %d: %s lost its source", batch, id)
		}
		if w := warned(ws, noSourceMsg); len(w) != 1 || w[0].attrs["count"] != "1" {
			t.Errorf("batch %d: warnings %v, want one %q with count 1", batch, ws, noSourceMsg)
		}
	}
}

// Review focus 5: the Rejected fixture is not stored, as today.
func TestLoadNvdRejectedSkipped(t *testing.T) {
	const rejected = "CVE-2023-99999"
	b, err := os.ReadFile(filepath.Join("testdata", "nvd", nvdDir, "2023", rejected+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"Rejected"`)) {
		t.Fatalf("fixture %s is not Rejected", rejected)
	}
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, nil)
	if _, ok := storedRecords(t, root, FeedNVD)[rejected]; ok {
		t.Errorf("Rejected %s has a record row", rejected)
	}
}

// Review focus 4: keys outside the API's CVE form get no row, an advisory
// left with no CVE gets no advisory row, and a CPE row outside part a, o,
// h is not stored; one warning per load counts them.
func TestLoadFileSkipsMalformedIDs(t *testing.T) {
	cases := []struct {
		feed          string
		absent        []string
		absentAdv     string
		records, advs string
	}{
		{FeedNVD, []string{"CVE-2024-123"}, "", "1", "0"},
		{FeedCisco, []string{"cisco-sa-acme-nocve-2025"}, "cisco-sa-acme-nocve-2025", "1", "1"},
		{FeedPaloAlto, []string{"PAN-SA-2025-0007"}, "PAN-SA-2025-0007", "1", "1"},
		// fxEuvd's GHSA-0000-0000-0000 alias is the second.
		{FeedEUVD, []string{"GHSA-xxxx-yyyy-zzzz", "GHSA-0000-0000-0000"}, "EUVD-2024-0004", "2", "0"},
	}
	for _, c := range cases {
		t.Run(c.feed, func(t *testing.T) {
			root := t.TempDir()
			var ws []warning
			if err := loadFileWith(context.Background(), t, root, c.feed, fixtureStep(t, c.feed, nil), warnings(&ws)); err != nil {
				t.Fatal(err)
			}
			rows := storedRecords(t, root, c.feed)
			for _, id := range c.absent {
				if _, ok := rows[id]; ok {
					t.Errorf("%s has a record row", id)
				}
			}
			for _, p := range storedAdvisories(t, root, c.feed) {
				if p[0] == c.absentAdv {
					t.Errorf("advisory %s, which names no CVE, has the row %v", c.absentAdv, p)
				}
			}
			w := warned(ws, skippedMsg)
			if len(w) != 1 || w[0].attrs["feed"] != c.feed || w[0].attrs["records"] != c.records ||
				w[0].attrs["cpeRows"] != "0" || w[0].attrs["advisories"] != c.advs {
				t.Errorf("warnings %v, want one %q with feed %s, records %s, cpeRows 0, advisories %s", ws, skippedMsg, c.feed, c.records, c.advs)
			}
		})
	}

	t.Run("part outside a, o, h", func(t *testing.T) {
		odd := parityCpe("cpe:/a:acme:gadget:1.0", "", "")
		odd.Part = "x"
		rec := models.Paloalto{
			AdvisoryID: "PAN-SA-2025-0100", CveID: "CVE-2025-10100",
			Affected: []models.PaloaltoProduct{{CpeBase: odd}, {CpeBase: parityCpe("cpe:/a:acme:gadget:1.0", "", "")}},
		}
		root := t.TempDir()
		var ws []warning
		if err := loadFileWith(context.Background(), t, root, FeedPaloAlto, fixtureStep(t, FeedPaloAlto, []any{rec}), warnings(&ws)); err != nil {
			t.Fatal(err)
		}
		if n := len(storedCpeRows(t, root, FeedPaloAlto)); n != 1 {
			t.Errorf("%d CPE rows, want the 1 with part a", n)
		}
		w := warned(ws, skippedMsg)
		if len(w) != 1 || w[0].attrs["records"] != "0" || w[0].attrs["cpeRows"] != "1" {
			t.Errorf("warnings %v, want one %q with records 0 and cpeRows 1", ws, skippedMsg)
		}
	})
	t.Run("nothing to skip", func(t *testing.T) {
		root := t.TempDir()
		var ws []warning
		if err := loadFileWith(context.Background(), t, root, FeedFortinet, fixtureStep(t, FeedFortinet, nil), warnings(&ws)); err != nil {
			t.Fatal(err)
		}
		if len(ws) != 0 {
			t.Errorf("warnings %v, want none", ws)
		}
	})
}

// Review focus 3, Get's alias JOIN: an EUVD record listing a CVE twice is
// in that CVE's array twice, beside the other record naming it, in EuvdID
// order.
func TestEuvdDuplicateAliasKept(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedEUVD, nil)
	var got []string
	for _, m := range storedRecords(t, root, FeedEUVD)["CVE-2024-20353"].models {
		var e models.Euvd
		if err := json.Unmarshal(m, &e); err != nil {
			t.Fatal(err)
		}
		got = append(got, e.EuvdID)
	}
	if want := []string{"EUVD-2024-0002", "EUVD-2024-0002", "EUVD-2024-0003"}; !slices.Equal(got, want) {
		t.Errorf("CVE-2024-20353's euvd array %v, want %v", got, want)
	}
}

// Review focus 3: two JVN records of one CVE from different years end in
// one row, in JvnID order, although the later year's sorts first.
func TestJvnMergeAcrossYears(t *testing.T) {
	fetchSwap(t, &insertBatch, 1)
	fetchSwap(t, &thisYear, func() int { return 2025 })
	entry := func(jvnID string, published time.Time) models.Jvn {
		return models.Jvn{
			CveID: "CVE-2024-3400", JvnID: jvnID, Title: "JVN " + jvnID,
			PublishedDate: published, LastModifiedDate: published,
		}
	}
	byYear := map[string]models.Jvn{
		"2024": entry("JVNDB-2024-000002", paritySecond(2024, 4, 15)),
		"2025": entry("JVNDB-2024-000001", paritySecond(2025, 1, 15)),
	}
	fetchSwap(t, &jvnFetchConvert, func(uniq map[string]map[string]models.Jvn, years []string) error {
		for _, y := range years {
			if j, ok := byYear[y]; ok {
				uniq[y] = map[string]models.Jvn{j.JvnID + "#" + j.CveID: parityCopy(j)}
			}
		}
		return nil
	})
	root := t.TempDir()
	if err := loadFileWith(context.Background(), t, root, FeedJVN, nil, nil); err != nil {
		t.Fatal(err)
	}
	rows := storedRecords(t, root, FeedJVN)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	var got []string
	for _, m := range rows["CVE-2024-3400"].models {
		var j models.Jvn
		if err := json.Unmarshal(m, &j); err != nil {
			t.Fatal(err)
		}
		got = append(got, j.JvnID)
	}
	if want := []string{"JVNDB-2024-000001", "JVNDB-2024-000002"}; !slices.Equal(got, want) {
		t.Errorf("CVE-2024-3400's jvn array %v, want %v", got, want)
	}
}

// buildDump is a published generation's rows: records (cve_id, model
// bytes, source, sha256) in key order, CPE rows without seq (which follows
// the emit order) sorted, and advisory rows.
func buildDump(t *testing.T, root, feed string) string {
	t.Helper()
	var b strings.Builder
	rows := storedRecords(t, root, feed)
	for _, id := range slices.Sorted(maps.Keys(rows)) {
		r := rows[id]
		fmt.Fprintf(&b, "%s %x %x %v\n", id, r.raw, r.source, r.sha)
	}
	for _, c := range storedCpeRows(t, root, feed) {
		fmt.Fprintf(&b, "%q\n", c)
	}
	for _, p := range storedAdvisories(t, root, feed) {
		fmt.Fprintf(&b, "%v\n", p)
	}
	return b.String()
}

// Phase 2 F11: every feed, built 25 times with its records emitted in a
// shuffled order and several flushes, stores the same rows.
func TestBuildDeterministic(t *testing.T) {
	fetchSwap(t, &insertBatch, 3)
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			emits := parityEmits(t, feed)
			var first string
			for i := range 25 {
				in := slices.Clone(emits)
				rand.New(rand.NewPCG(uint64(i), 7)).Shuffle(len(in), func(a, b int) { in[a], in[b] = in[b], in[a] }) //nolint:gosec // G404: a reproducible test shuffle, not a secret
				root := t.TempDir()
				if err := loadFileWith(context.Background(), t, root, feed, emitStep(in), nil); err != nil {
					t.Fatal(err)
				}
				got := buildDump(t, root, feed)
				if i == 0 {
					first = got
					continue
				}
				if got != first {
					t.Fatalf("build %d differs from build 0:\n%s\nwant\n%s", i, got, first)
				}
			}
		})
	}
}

// A feed's reload leaves every other feed's generation and rows as they
// were.
func TestLoadFileFeedsAreSeparate(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, nil)
	publishFeed(t, root, FeedCisco, nil)
	gen, rows := currentGeneration(t, root, FeedNVD), buildDump(t, root, FeedNVD)
	ciscoGen := currentGeneration(t, root, FeedCisco)

	m := publishFeed(t, root, FeedCisco, []any{models.Cisco{AdvisoryID: "cisco-sa-z", CveID: "CVE-2025-20001"}})
	if m.Generation == ciscoGen || m.Records != 1 {
		t.Errorf("cisco reload published %+v, want a new generation with 1 record", m)
	}
	if g := currentGeneration(t, root, FeedNVD); g != gen {
		t.Errorf("nvd CURRENT moved from %s to %s on a cisco reload", gen, g)
	}
	if got := buildDump(t, root, FeedNVD); got != rows {
		t.Error("nvd rows changed on a cisco reload")
	}
}

// BR-004: a failed fetch keeps the feed's published generation, records
// the failure naming the fetch, and leaves no build file.
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, nil)
	gen := currentGeneration(t, root, FeedCisco)

	res := runFeed(t, root, FeedCisco, func(context.Context, Emit) error {
		return errors.New("fetch: download cisco: connection refused")
	})
	if res.Failed != 1 || res.Succeeded != 0 {
		t.Errorf("result %+v, want 1 failed", res)
	}
	if g := currentGeneration(t, root, FeedCisco); g != gen {
		t.Errorf("CURRENT moved from %s to %s on a failed load", gen, g)
	}
	r, ok := feedStatus(t, root, FeedCisco)
	if !ok || !strings.Contains(r.LastError, "download cisco: connection refused") {
		t.Errorf("status %+v, want lastError naming the fetch", r)
	}
	if left := tempBuilds(t, root, FeedCisco); len(left) != 0 {
		t.Errorf("build files left: %v", left)
	}
}

// guard-empty-loads D2 before publish: a fetch emitting nothing fails, and
// the published generation stays.
func TestLoadFileEmptyFetchFails(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedPaloAlto, nil)
	gen := currentGeneration(t, root, FeedPaloAlto)

	err := loadFileWith(context.Background(), t, root, FeedPaloAlto, emitStep(nil), nil)
	if err == nil || !strings.Contains(err.Error(), "no paloalto records fetched") {
		t.Fatalf("error = %v, want one saying no paloalto records were fetched", err)
	}
	if left := tempBuilds(t, root, FeedPaloAlto); len(left) != 0 {
		t.Errorf("build files left: %v", left)
	}
	if g := currentGeneration(t, root, FeedPaloAlto); g != gen {
		t.Errorf("CURRENT moved from %s to %s", gen, g)
	}
}

// guard-empty-loads D5 before publish: records emitted but none stored
// (every key malformed) fails, and the published generation stays.
func TestLoadFileEmptyLoadFails(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedPaloAlto, nil)
	gen := currentGeneration(t, root, FeedPaloAlto)

	bad := models.Paloalto{AdvisoryID: "PAN-SA-2025-0007", CveID: "PAN-SA-2025-0007"}
	err := loadFileWith(context.Background(), t, root, FeedPaloAlto, fixtureStep(t, FeedPaloAlto, []any{bad}), nil)
	if err == nil || !strings.Contains(err.Error(), "paloalto holds no records after the load") {
		t.Fatalf("error = %v, want one saying paloalto holds no records after the load", err)
	}
	if g := currentGeneration(t, root, FeedPaloAlto); g != gen {
		t.Errorf("CURRENT moved from %s to %s", gen, g)
	}
}

// Ports TestLoadIteratorErrorKeepsRows: the EUVD stream breaks after three
// records; the item fails and its published generation stays.
func TestLoadFileIteratorErrorKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedEUVD, nil)
	gen := currentGeneration(t, root, FeedEUVD)

	broken := errors.New("stream broke")
	fetchSwap(t, &euvdFetch, func([]string) (iter.Seq2[models.Euvd, error], error) {
		return func(yield func(models.Euvd, error) bool) {
			for _, r := range parityEuvds()[:3] {
				if !yield(r, nil) {
					return
				}
			}
			yield(models.Euvd{}, broken)
		}, nil
	})
	res := runFeed(t, root, FeedEUVD, nil)
	if res.Failed != 1 {
		t.Errorf("result %+v, want 1 failed", res)
	}
	if g := currentGeneration(t, root, FeedEUVD); g != gen {
		t.Errorf("CURRENT moved from %s to %s", gen, g)
	}
	if r, ok := feedStatus(t, root, FeedEUVD); !ok || !strings.Contains(r.LastError, "stream broke") {
		t.Errorf("status %+v, want unavailable with the stream's error", r)
	}
}

// A load cancelled during its second flush returns context.Canceled, and
// the published generation stays.
func TestLoadFileCancelled(t *testing.T) {
	fetchSwap(t, &insertBatch, 2)
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, nil)
	gen := currentGeneration(t, root, FeedCisco)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	recs := parityCiscos()
	step := func(_ context.Context, emit Emit) error {
		for i, r := range recs[:4] {
			if i == 2 {
				cancel() // after the first flush
			}
			if err := emit(r, nil); err != nil {
				return err
			}
		}
		return nil
	}
	err := loadFileWith(ctx, t, root, FeedCisco, step, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if g := currentGeneration(t, root, FeedCisco); g != gen {
		t.Errorf("CURRENT moved from %s to %s", gen, g)
	}
}
