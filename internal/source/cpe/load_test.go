package cpe

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vulsio/go-cpe-dictionary/fetcher/jvn"
	"github.com/vulsio/go-cpe-dictionary/fetcher/nvd"
	"github.com/vulsio/go-cpe-dictionary/fetcher/vuls"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

var _ ingest.FileSource = (*Source)(nil)

// allCPEFeeds is sources.cpe with every feed on.
var allCPEFeeds = config.CPESource{NVD: true, Vuls: true, JVN: true}

// discard is a logger for ingest.Run that drops every line.
var discard = slog.New(slog.DiscardHandler)

// cloneStep is a fetch step that returns cpes. Each call returns its own
// copies of both lists, as a real fetch does: convertChunks zeroes the
// entries it has read, and a FetchedCPEs copy shares them (phase 2 F12,
// phase 3 F1).
func cloneStep(cpes models.FetchedCPEs) FetchStep {
	return func() (models.FetchedCPEs, error) {
		return models.FetchedCPEs{CPEs: slices.Clone(cpes.CPEs), Deprecated: slices.Clone(cpes.Deprecated)}, nil
	}
}

// failStep is a fetch step that fails with msg.
func failStep(msg string) FetchStep {
	return func() (models.FetchedCPEs, error) { return models.FetchedCPEs{}, errors.New(msg) }
}

// currentCPEs is a fetch result holding entries as current CPEs.
func currentCPEs(entries ...parityEntry) models.FetchedCPEs {
	out := make([]models.FetchedCPE, len(entries))
	for i, e := range entries {
		out[i] = models.FetchedCPE{Title: e.title, CPEs: []string{e.cpe}}
	}
	return models.FetchedCPEs{CPEs: out}
}

// loadFileWith does for one feed of src what ingest.Run does: a build,
// LoadFile, then Publish on success and Discard otherwise. It returns
// LoadFile's error.
func loadFileWith(ctx context.Context, t *testing.T, root string, src *Source, feed string) error {
	t.Helper()
	it := ingest.Item{Feed: feed, Enabled: true}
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

// loadFeedFile loads cpes as feed into root, through LoadFile and a step
// that returns cpes, and returns LoadFile's error.
func loadFeedFile(t *testing.T, root, feed string, cpes models.FetchedCPEs) error {
	t.Helper()
	upstreamSettings(t)
	src := NewSource(allCPEFeeds, WithFetchSteps(map[string]FetchStep{feed: cloneStep(cpes)}))
	return loadFileWith(context.Background(), t, root, src, feed)
}

// publishFeed loads cpes as feed into root and publishes it, as ingest.Run
// does without its lock and status records, and returns the published meta.
func publishFeed(t *testing.T, root, feed string, cpes models.FetchedCPEs) store.Meta {
	t.Helper()
	if err := loadFeedFile(t, root, feed, cpes); err != nil {
		t.Fatalf("load %s: %v", feed, err)
	}
	m, err := store.Current(context.Background(), root, Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// runFeed runs ingest for feed alone, with its fetch step replaced by step.
func runFeed(t *testing.T, root, feed string, step FetchStep) ingest.Result {
	t.Helper()
	upstreamSettings(t)
	res, err := ingestFeed(root, feed, step)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// ingestFeed is runFeed's ingest run, with upstream settings already set.
// It returns its error rather than failing a test, so it can run off the
// test goroutine (withinTimeout).
func ingestFeed(root, feed string, step FetchStep) (ingest.Result, error) {
	src := NewSource(allCPEFeeds, WithFetchSteps(map[string]FetchStep{feed: step}))
	items, err := ingest.Select(src, ingest.Selection{Feed: feed})
	if err != nil {
		return ingest.Result{}, err
	}
	return ingest.Run(context.Background(), src, items, ingest.Options{StorageDir: root, CodeVersion: "test", Logger: discard})
}

// generation is the file CURRENT names for feed, or "" when nothing is
// published.
func generation(t *testing.T, root, feed string) string {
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

// openFeed opens feed's published generation read-only.
func openFeed(t *testing.T, root, feed string) *sql.DB {
	t.Helper()
	gen := generation(t, root, feed)
	if gen == "" {
		t.Fatalf("%s: nothing published", feed)
	}
	path := filepath.Join(store.ItemDir(root, Name, storeItem(feed)), gen)
	db, err := sql.Open(store.Driver, "file:"+path+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// storedCpe is one row of a generation's cpe table.
type storedCpe struct {
	vendor, product, uri, fs, title string
	deprecated                      bool
}

func compareStored(a, b storedCpe) int {
	return cmp.Or(
		strings.Compare(a.vendor, b.vendor), strings.Compare(a.product, b.product),
		strings.Compare(a.uri, b.uri), strings.Compare(a.fs, b.fs),
		strings.Compare(a.title, b.title), compareBool(a.deprecated, b.deprecated),
	)
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case !a:
		return -1
	}
	return 1
}

// storedRows is every row of feed's published generation, sorted.
func storedRows(t *testing.T, root, feed string) []storedCpe {
	t.Helper()
	rows, err := openFeed(t, root, feed).QueryContext(context.Background(),
		`SELECT vendor, product, cpe_uri, cpe_fs, title, deprecated FROM cpe`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }() // read-only: a close error loses nothing
	var out []storedCpe
	for rows.Next() {
		var r storedCpe
		var dep int64
		if err := rows.Scan(&r.vendor, &r.product, &r.uri, &r.fs, &r.title, &dep); err != nil {
			t.Fatal(err)
		}
		r.deprecated = dep == 1
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(out, compareStored)
	return out
}

// convertedRows is what upstream's ConvertToModels makes of both lists of
// cpes as feed, as stored rows, sorted.
func convertedRows(t *testing.T, feed string, cpes models.FetchedCPEs) []storedCpe {
	t.Helper()
	upstreamSettings(t)
	var out []storedCpe
	for _, l := range []struct {
		entries    []models.FetchedCPE
		deprecated bool
	}{{cpes.CPEs, false}, {cpes.Deprecated, true}} {
		for _, c := range models.ConvertToModels(l.entries, fetchTypes[feed], l.deprecated) {
			out = append(out, storedCpe{c.Vendor, c.Product, c.CpeURI, c.CpeFS, c.Title, c.Deprecated})
		}
	}
	slices.SortFunc(out, compareStored)
	return out
}

// tempFiles lists the build files left in feed's item directory.
func tempFiles(t *testing.T, root, feed string) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(store.ItemDir(root, Name, storeItem(feed)), ".*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// feedRecord returns feed's status record under root.
func feedRecord(t *testing.T, root, feed string) (status.Record, bool) {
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

// withConvert replaces the convert seam with f until the test ends.
func withConvert(t *testing.T, f func([]models.FetchedCPE, models.FetchType, bool) []models.CategorizedCpe) {
	t.Helper()
	saved := convert
	convert = f
	t.Cleanup(func() { convert = saved })
}

// withConvertChunk sets the convert seam's chunk size until the test ends.
func withConvertChunk(t *testing.T, n int) {
	t.Helper()
	saved := convertChunk
	convertChunk = n
	t.Cleanup(func() { convertChunk = saved })
}

// Phase 3 ruling F16 (design D3 table): every CPE feed item fetches through
// upstream's fetcher for it, with its fetch type, and nothing else does.
func TestEveryItemHasAStep(t *testing.T) {
	want := map[string]struct {
		fetch     any
		fetchType models.FetchType
	}{
		FeedNVD:  {nvd.FetchNVD, models.NVD},
		FeedVuls: {vuls.FetchVuls, models.Vuls},
		FeedJVN:  {jvn.FetchJVN, models.JVN},
	}
	src := NewSource(allCPEFeeds)
	items := src.Items()
	for _, it := range items {
		w, ok := want[it.Feed]
		if !ok {
			t.Errorf("feed %s is not in the design's table", it.Feed)
			continue
		}
		step, err := src.step(it.Feed)
		if err != nil {
			t.Errorf("feed %s: %v", it.Feed, err)
			continue
		}
		if reflect.ValueOf(step).Pointer() != reflect.ValueOf(w.fetch).Pointer() {
			t.Errorf("feed %s does not fetch with upstream's fetcher for it", it.Feed)
		}
		if fetchTypes[it.Feed] != w.fetchType {
			t.Errorf("feed %s fetch type = %q, want %q", it.Feed, fetchTypes[it.Feed], w.fetchType)
		}
	}
	if len(fetchers) != len(items) || len(fetchTypes) != len(items) {
		t.Errorf("%d fetchers, %d fetch types for %d feeds", len(fetchers), len(fetchTypes), len(items))
	}
	if _, err := src.step("nope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("step(nope) = %v, want an error naming the feed", err)
	}
}

// The file source identity (global constraints, "Item names"): each feed is
// its own item file, and ingest refuses a source that is both kinds.
func TestFileSourceIdentity(t *testing.T) {
	var src ingest.Source = NewSource(defaultCPE)
	fs, ok := src.(ingest.FileSource)
	if !ok {
		t.Fatal("*Source is not an ingest.FileSource")
	}
	if _, ok := src.(ingest.DBSource); ok {
		t.Error("*Source is an ingest.DBSource, want a file source only")
	}
	if err := ingest.CheckSources([]ingest.Source{src}); err != nil {
		t.Error(err)
	}
	if got := fs.StoreItem(ingest.Item{Feed: FeedVuls}); got != "vuls" {
		t.Errorf("StoreItem(vuls) = %q, want vuls", got)
	}
	if got := fs.SchemaVersion(); got != 1 {
		t.Errorf("SchemaVersion() = %d, want 1", got)
	}
}

// Spec section 3 and the global constraints' meta: a feed load publishes one
// generation in cpe/<feed> whose meta names the module, the feed, go-cpe's
// version, no revision, and the rows written.
func TestLoadFilePublishesFeed(t *testing.T) {
	root := t.TempDir()
	if res := runFeed(t, root, FeedNVD, cloneStep(parityFeed(FeedNVD))); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("run = %+v, want one item loaded", res)
	}
	m, err := store.Current(context.Background(), root, Name, "nvd")
	if err != nil {
		t.Fatal(err)
	}
	var rows int64
	if err := openFeed(t, root, FeedNVD).QueryRowContext(context.Background(), `SELECT count(*) FROM cpe`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if fetched := int64(fetchedTotal(parityFeed(FeedNVD))); rows != fetched {
		t.Errorf("%d rows stored, want the %d fetched", rows, fetched)
	}
	if m.Module != "cpe" || m.Item != "nvd" || m.SchemaVersion != storeSchemaVersion ||
		m.UpstreamVersion != upstreamVersion() || m.UpstreamRevision != "" || m.Records != rows {
		t.Errorf("meta = %+v; want module cpe, item nvd, schema %d, upstream %s, no revision, %d records",
			m, storeSchemaVersion, upstreamVersion(), rows)
	}
}

// Spec section 3: each feed's rows are what upstream's ConvertToModels makes
// of both fetched lists, current then deprecated, as InsertCpes stored them.
func TestLoadFileStoresConvertedRows(t *testing.T) {
	root := t.TempDir()
	for _, feed := range parityFeedOrder {
		t.Run(feed, func(t *testing.T) {
			publishFeed(t, root, feed, parityFeed(feed))
			got, want := storedRows(t, root, feed), convertedRows(t, feed, parityFeed(feed))
			if len(want) == 0 {
				t.Fatal("the fixture converts to nothing")
			}
			if !slices.Equal(got, want) {
				t.Errorf("stored rows:\n got %v\nwant %v", got, want)
			}
		})
	}
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Reload" (TestLoadReplacesOnlyItsFeed). Reloading vuls replaces its rows
// and leaves nvd's generation untouched.
func TestLoadFileFeedsAreSeparate(t *testing.T) {
	root := t.TempDir()
	kernel := currentCPEs(parityEntry{"Linux Kernel 6.1", "cpe:2.3:o:linux:linux_kernel:6.1:*:*:*:*:*:*:*"})
	publishFeed(t, root, FeedNVD, kernel)
	publishFeed(t, root, FeedVuls, currentCPEs(parityEntry{"Go 1.3rc1", "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"}))
	nvdGen, nvdRows := generation(t, root, FeedNVD), storedRows(t, root, FeedNVD)

	go14 := currentCPEs(parityEntry{"Go 1.4", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"})
	publishFeed(t, root, FeedVuls, go14)

	if got, want := storedRows(t, root, FeedVuls), convertedRows(t, FeedVuls, go14); !slices.Equal(got, want) {
		t.Errorf("vuls rows after the reload = %v, want only %v", got, want)
	}
	if g := generation(t, root, FeedNVD); g != nvdGen {
		t.Errorf("nvd CURRENT names %s after a vuls reload, want %s", g, nvdGen)
	}
	if got := storedRows(t, root, FeedNVD); !slices.Equal(got, nvdRows) {
		t.Errorf("nvd rows = %v, want %v (untouched)", got, nvdRows)
	}
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Unreachable feed" (TestLoadFetchFailureKeepsRows). The item fails, the
// published generation stays, and the status record names the fetch.
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	if res := runFeed(t, root, FeedVuls, cloneStep(parityFeed(FeedVuls))); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("first run = %+v", res)
	}
	gen := generation(t, root, FeedVuls)

	if res := runFeed(t, root, FeedVuls, failStep("download failed: connection refused")); res != (ingest.Result{Failed: 1}) {
		t.Fatalf("failing run = %+v, want one item failed", res)
	}
	if g := generation(t, root, FeedVuls); g != gen {
		t.Errorf("CURRENT names %s after a failed fetch, want %s", g, gen)
	}
	rec, ok := feedRecord(t, root, FeedVuls)
	if !ok || !strings.Contains(rec.LastError, "fetch") || !strings.Contains(rec.LastError, "connection refused") {
		t.Errorf("record = %+v, %v; want a lastError naming the fetch and its error", rec, ok)
	}
	if left := tempFiles(t, root, FeedVuls); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
}

// Spec cpe-source, "An empty CPE fetch fails before writing" (design D2;
// TestFetchStepEmptyFails, TestLoadEmptyFetchKeepsRows): a fetch that
// yields no CPE string fails with errNoCPEs, leaves no build file and keeps
// the published generation, over earlier data and on a first load. A feed
// holding only deprecated CPEs is not empty.
func TestLoadFileEmptyFetchFails(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedVuls, parityFeed(FeedVuls))
	gen := generation(t, root, FeedVuls)

	for name, cpes := range map[string]models.FetchedCPEs{
		"nothing":           {},
		"entries without":   {CPEs: []models.FetchedCPE{{Title: "a"}}, Deprecated: []models.FetchedCPE{{Title: "b"}}},
		"empty collections": {CPEs: []models.FetchedCPE{}, Deprecated: []models.FetchedCPE{}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, feed := range []string{FeedVuls, FeedNVD} {
				err := loadFeedFile(t, root, feed, cpes)
				if !errors.Is(err, errNoCPEs) || !strings.Contains(err.Error(), "no CPEs fetched") {
					t.Errorf("%s: error = %v, want errNoCPEs", feed, err)
				}
				if left := tempFiles(t, root, feed); len(left) > 0 {
					t.Errorf("%s: build files left: %v", feed, left)
				}
			}
			if g := generation(t, root, FeedVuls); g != gen {
				t.Errorf("vuls CURRENT names %s, want %s", g, gen)
			}
			if g := generation(t, root, FeedNVD); g != "" {
				t.Errorf("nvd published %s on an empty first load", g)
			}
		})
	}

	deprecated := models.FetchedCPEs{Deprecated: []models.FetchedCPE{{Title: "Go 1.4", CPEs: []string{"cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"}}}}
	if m := publishFeed(t, root, FeedNVD, deprecated); m.Records != 1 {
		t.Errorf("deprecated only: %d records, want 1", m.Records)
	}
}

// Spec cpe-source, "A short CPE insert is reported" (design D3, CR-035), at
// conversion: nvd and vuls need every fetched CPE converted, jvn at least
// one. A short vuls conversion fails before publish and keeps the earlier
// generation; jvn with one of two passes.
func TestLoadFileShortConvertFails(t *testing.T) {
	upstreamSettings(t)
	root := t.TempDir()
	publishFeed(t, root, FeedVuls, parityFeed(FeedVuls))
	gen := generation(t, root, FeedVuls)

	withConvert(t, func(c []models.FetchedCPE, ft models.FetchType, dep bool) []models.CategorizedCpe {
		rows := models.ConvertToModels(c, ft, dep)
		return rows[:len(rows)-1]
	})
	two := currentCPEs(
		parityEntry{"Go 1.3rc1", "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"},
		parityEntry{"Go 1.4", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
	)
	err := loadFeedFile(t, root, FeedVuls, two)
	var short *shortConvertError
	if !errors.As(err, &short) || !strings.Contains(err.Error(), "only part of the fetched CPEs converted: 1 of 2 CPEs") {
		t.Fatalf("vuls error = %v, want a shortConvertError of 1 of 2", err)
	}
	if g := generation(t, root, FeedVuls); g != gen {
		t.Errorf("vuls CURRENT names %s, want %s", g, gen)
	}
	if left := tempFiles(t, root, FeedVuls); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}

	jvnTwo := currentCPEs(parityEntry{"Go 1.3", "cpe:/a:golang:go:1.3"}, parityEntry{"Go 1.4", "cpe:/a:golang:go:1.4"})
	if m := publishFeed(t, root, FeedJVN, jvnTwo); m.Records != 1 {
		t.Errorf("jvn published %d records, want 1", m.Records)
	}
}

// unparseable marks a fixture entry whose CPE string upstream's converter
// cannot unbind.
const unparseable = "unparseable"

// convertParseable stands in for a converter that drops the entries marked
// unparseable, as upstream drops a nil result. Their strings do parse, so
// checkConvertible lets them through: with that check in front, upstream's
// converter returns no row only through this seam, but the empty-chunk rule
// stays as upstream's gorm rule (and in case the check ever misses one).
func convertParseable(c []models.FetchedCPE, ft models.FetchType, dep bool) []models.CategorizedCpe {
	var ok []models.FetchedCPE
	for _, e := range c {
		if e.Title != unparseable {
			ok = append(ok, e)
		}
	}
	if len(ok) == 0 {
		return nil
	}
	return models.ConvertToModels(ok, ft, dep)
}

// entries is a fetch result holding one current entry per CPE list given,
// all titled title.
func entries(title string, lists ...[]string) models.FetchedCPEs {
	var out models.FetchedCPEs
	for _, l := range lists {
		out.CPEs = append(out.CPEs, models.FetchedCPE{Title: title, CPEs: l})
	}
	return out
}

// Before any conversion, every entry must hold exactly one CPE string, and
// each string must unbind by the parser upstream's converter uses for its
// fetch type: formatted strings for nvd and vuls, 2.2 URIs for jvn, in both
// lists. The first entry or string that fails is named, truncated, as is
// the parser's error (it repeats the string).
func TestCheckConvertible(t *testing.T) {
	long := "cpe:2.3:a:" + strings.Repeat("x", 5000)
	const go13, go14 = "cpe:2.3:a:golang:go:1.3:*:*:*:*:*:*:*", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"
	for _, tc := range []struct {
		name      string
		fetchType models.FetchType
		cpes      models.FetchedCPEs
		want      error    // nil when the check passes
		names     []string // what the error must contain
	}{
		{"nvd formatted strings", models.NVD, parityFeed(FeedNVD), nil, nil},
		{"vuls formatted strings", models.Vuls, parityFeed(FeedVuls), nil, nil},
		{"jvn URIs", models.JVN, parityFeed(FeedJVN), nil, nil},
		{"vuls missing components", models.Vuls, currentCPEs(parityEntry{"t", "cpe:2.3:a:golang"}), errUnparseable, []string{"cpe:2.3:a:golang"}},
		{"vuls URI form", models.Vuls, currentCPEs(parityEntry{"t", "cpe:/a:golang:go:1.3"}), errUnparseable, []string{"cpe:/a:golang:go:1.3"}},
		{"jvn formatted string", models.JVN, currentCPEs(parityEntry{"t", go13}), errUnparseable, []string{"cpe:2.3:a:golang:go:1.3"}},
		{"jvn not a CPE", models.JVN, currentCPEs(parityEntry{"t", "not a uri"}), errUnparseable, []string{"not a uri"}},
		{"deprecated list", models.NVD, models.FetchedCPEs{
			CPEs:       parityFeed(FeedNVD).CPEs,
			Deprecated: currentCPEs(parityEntry{"t", "cpe:2.3:a:bad"}).CPEs,
		}, errUnparseable, []string{"cpe:2.3:a:bad"}},
		{"long string", models.Vuls, currentCPEs(parityEntry{"t", long}), errUnparseable, []string{"cpe:2.3:a:xxx", "…"}},
		{"vuls two strings", models.Vuls, entries("Two Tool", []string{go13, go14}), errNotOneCPE, []string{`"Two Tool"`, "2 CPE strings"}},
		{"nvd no string", models.NVD, entries("Empty Tool", nil), errNotOneCPE, []string{`"Empty Tool"`, "0 CPE strings"}},
		{"jvn two strings", models.JVN, entries("Two", []string{"cpe:/a:a:b:1", "cpe:/a:a:b:2"}), errNotOneCPE, []string{"2 CPE strings"}},
		{"deprecated without a string", models.NVD, models.FetchedCPEs{
			CPEs:       parityFeed(FeedNVD).CPEs,
			Deprecated: []models.FetchedCPE{{Title: "Gone"}},
		}, errNotOneCPE, []string{`"Gone"`, "0 CPE strings"}},
		{"long title", models.Vuls, entries(strings.Repeat("t", 5000), []string{go13, go14}), errNotOneCPE, []string{"ttt…"}},
		{"shape before parse", models.Vuls, entries("Both", []string{"bad", "worse"}), errNotOneCPE, []string{`"Both"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkConvertible(&tc.cpes, tc.fetchType)
			if tc.want == nil {
				if err != nil {
					t.Errorf("checkConvertible = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("checkConvertible = %v, want %v", err, tc.want)
			}
			for _, s := range tc.names {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("checkConvertible = %v, want it to name %q", err, s)
				}
			}
			if n := len(err.Error()); n > 400 {
				t.Errorf("error is %d bytes, want values and the parser's error truncated: %.200s", n, err)
			}
		})
	}
}

// shorten keeps an error message's repeat of a fetched value to shortenAt
// bytes, cutting at a rune boundary; a prefix with no rune start (invalid
// UTF-8, which checkStorable refuses) is cut at shortenAt rather than
// dropped.
func TestShorten(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"short", "abc", "abc"},
		{"at the limit", strings.Repeat("v", shortenAt), strings.Repeat("v", shortenAt)},
		{"over the limit", strings.Repeat("v", shortenAt+1), strings.Repeat("v", shortenAt) + "…"},
		{"rune across the cut", strings.Repeat("v", shortenAt-1) + "é" + "v", strings.Repeat("v", shortenAt-1) + "…"},
		{"no rune start", strings.Repeat("\x80", shortenAt+10), strings.Repeat("\x80", shortenAt) + "…"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shorten(tt.in); got != tt.want {
				t.Errorf("shorten(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// withinTimeout runs f and fails the test if it does not return within d:
// a load that reaches upstream's converter with an entry holding no CPE
// string never returns. f runs off the test goroutine, so it must not call
// t.Fatal; its error is reported here instead.
func withinTimeout[T any](t *testing.T, d time.Duration, f func() (T, error)) T {
	t.Helper()
	type result struct {
		v   T
		err error
	}
	done := make(chan result, 1)
	go func() {
		v, err := f()
		done <- result{v, err}
	}()
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatal(r.err)
		}
		return r.v
	case <-time.After(d):
		t.Fatalf("still running after %s", d)
		var zero T
		return zero
	}
}

// Controller ruling on Task 4 (owner default A, ADR-006): upstream's
// converter panics the process on an entry with two CPE strings (send on
// closed channel) and never returns on one with none, so such an entry is
// refused before any conversion, in every feed, as an ordinary item failure
// naming the feed, the title and the count. The earlier generation stays,
// the item reads unavailable, and the parity feed reloads afterwards.
func TestLoadFileRejectsEntryWithoutOneCPE(t *testing.T) {
	for _, tc := range []struct {
		name  string
		entry models.FetchedCPE
		names []string
	}{
		{"two strings", models.FetchedCPE{Title: "Two Tool", CPEs: []string{
			"cpe:2.3:a:vulsio:two:1.0:*:*:*:*:*:*:*", "cpe:2.3:a:vulsio:two:2.0:*:*:*:*:*:*:*",
		}}, []string{"cpe feed vuls", `"Two Tool"`, "2 CPE strings"}},
		{"no string", models.FetchedCPE{Title: "Empty Tool"}, []string{"cpe feed vuls", `"Empty Tool"`, "0 CPE strings"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if res := runFeed(t, root, FeedVuls, cloneStep(parityFeed(FeedVuls))); res != (ingest.Result{Succeeded: 1}) {
				t.Fatalf("first run = %+v", res)
			}
			gen := generation(t, root, FeedVuls)

			bad := parityFeed(FeedVuls)
			bad.CPEs = append(bad.CPEs, tc.entry)
			upstreamSettings(t)
			res := withinTimeout(t, 30*time.Second, func() (ingest.Result, error) { return ingestFeed(root, FeedVuls, cloneStep(bad)) })
			if res != (ingest.Result{Failed: 1}) {
				t.Fatalf("run = %+v, want one item failed", res)
			}
			if g := generation(t, root, FeedVuls); g != gen {
				t.Errorf("CURRENT names %s, want the earlier %s", g, gen)
			}
			if left := tempFiles(t, root, FeedVuls); len(left) > 0 {
				t.Errorf("build files left: %v", left)
			}
			rec, ok := feedRecord(t, root, FeedVuls)
			for _, s := range tc.names {
				if !ok || !strings.Contains(rec.LastError, s) {
					t.Errorf("record = %+v, %v; want an error naming %q", rec, ok, s)
				}
			}
			item := status.Item{Source: Name, Feed: FeedVuls, Enabled: true}
			if st := status.Derive(t.Context(), item, &rec, time.Hour, time.Now()); st != status.Unavailable {
				t.Errorf("status = %s, want %s", st, status.Unavailable)
			}

			if res := runFeed(t, root, FeedVuls, cloneStep(parityFeed(FeedVuls))); res != (ingest.Result{Succeeded: 1}) {
				t.Fatalf("parity reload = %+v", res)
			}
			if got, want := storedRows(t, root, FeedVuls), convertedRows(t, FeedVuls, parityFeed(FeedVuls)); !slices.Equal(got, want) {
				t.Errorf("stored rows after the parity reload:\n got %v\nwant %v", got, want)
			}
		})
	}
}

// Controller ruling on Task 4 (owner default A, ADR-006): a string that
// upstream's converter cannot unbind would panic the whole process inside
// it (send on closed channel on a worker goroutine). It is refused before
// any conversion, through the real converter path, as an ordinary item
// failure: the earlier generation stays, the item reads unavailable with an
// error naming the feed and the string, and the test process lives on. A
// reload of parseable strings then publishes the converter's rows.
func TestLoadFileRejectsUnparseableCPE(t *testing.T) {
	for _, tc := range []struct{ feed, bad string }{
		{FeedVuls, "cpe:2.3:a:golang:go"},
		{FeedJVN, "cpe:/a:golang:go:1.3:x:y:z:extra"},
	} {
		t.Run(tc.feed, func(t *testing.T) {
			root := t.TempDir()
			if res := runFeed(t, root, tc.feed, cloneStep(parityFeed(tc.feed))); res != (ingest.Result{Succeeded: 1}) {
				t.Fatalf("first run = %+v", res)
			}
			gen := generation(t, root, tc.feed)

			bad := parityFeed(tc.feed)
			bad.CPEs = append(bad.CPEs, models.FetchedCPE{Title: "Bad", CPEs: []string{tc.bad}})
			if res := runFeed(t, root, tc.feed, cloneStep(bad)); res != (ingest.Result{Failed: 1}) {
				t.Fatalf("run with an unparseable CPE = %+v, want one item failed", res)
			}
			if g := generation(t, root, tc.feed); g != gen {
				t.Errorf("CURRENT names %s, want the earlier %s", g, gen)
			}
			if left := tempFiles(t, root, tc.feed); len(left) > 0 {
				t.Errorf("build files left: %v", left)
			}
			rec, ok := feedRecord(t, root, tc.feed)
			if !ok || !strings.Contains(rec.LastError, "cpe feed "+tc.feed) || !strings.Contains(rec.LastError, tc.bad) {
				t.Fatalf("record = %+v, %v; want an error naming %s and %q", rec, ok, tc.feed, tc.bad)
			}
			item := status.Item{Source: Name, Feed: tc.feed, Enabled: true}
			if st := status.Derive(t.Context(), item, &rec, time.Hour, time.Now()); st != status.Unavailable {
				t.Errorf("status = %s, want %s", st, status.Unavailable)
			}

			if res := runFeed(t, root, tc.feed, cloneStep(parityFeed(tc.feed))); res != (ingest.Result{Succeeded: 1}) {
				t.Fatalf("parseable reload = %+v", res)
			}
			if got, want := storedRows(t, root, tc.feed), convertedRows(t, tc.feed, parityFeed(tc.feed)); !slices.Equal(got, want) {
				t.Errorf("stored rows after the parseable reload:\n got %v\nwant %v", got, want)
			}
		})
	}
}

// Controller ruling on Task 4 (owner default A): upstream's
// tx.Create(ConvertToModels(chunk)) fails the whole load when a chunk
// converts to no rows (gorm v1.25.7 ErrEmptySlice), so the port fails the
// item too, naming the feed and the chunk: nothing is published, the
// earlier generation stays and the item reads unavailable. A chunk where
// some entries convert still loads.
func TestLoadFileEmptyChunkFails(t *testing.T) {
	root := t.TempDir()
	if res := runFeed(t, root, FeedJVN, cloneStep(parityFeed(FeedJVN))); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("first run = %+v", res)
	}
	gen := generation(t, root, FeedJVN)
	withConvert(t, convertParseable)

	allBad := currentCPEs(parityEntry{unparseable, "cpe:/a:bad"}, parityEntry{unparseable, "cpe:/a:worse"})
	if res := runFeed(t, root, FeedJVN, cloneStep(allBad)); res != (ingest.Result{Failed: 1}) {
		t.Fatalf("run with an unparseable chunk = %+v, want one item failed", res)
	}
	if g := generation(t, root, FeedJVN); g != gen {
		t.Errorf("CURRENT names %s, want the earlier %s", g, gen)
	}
	if left := tempFiles(t, root, FeedJVN); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
	rec, ok := feedRecord(t, root, FeedJVN)
	if !ok || !strings.Contains(rec.LastError, "cpe feed jvn") || !strings.Contains(rec.LastError, "chunk 1 of the current CPEs") {
		t.Fatalf("record = %+v, %v; want an error naming jvn and chunk 1", rec, ok)
	}
	item := status.Item{Source: Name, Feed: FeedJVN, Enabled: true}
	if st := status.Derive(t.Context(), item, &rec, time.Hour, time.Now()); st != status.Unavailable {
		t.Errorf("status = %s, want %s", st, status.Unavailable)
	}

	// The chunk is named by its place in its list.
	defaultChunk := convertChunk
	withConvertChunk(t, 1)
	secondBad := models.FetchedCPEs{
		CPEs:       currentCPEs(parityEntry{"Go 1.3", "cpe:/a:golang:go:1.3"}).CPEs,
		Deprecated: currentCPEs(parityEntry{"Go 1.4", "cpe:/a:golang:go:1.4"}, parityEntry{unparseable, "cpe:/a:bad"}).CPEs,
	}
	err := loadFeedFile(t, root, FeedJVN, secondBad)
	if !errors.Is(err, errEmptyChunk) || !strings.Contains(err.Error(), "chunk 2 of the deprecated CPEs") {
		t.Errorf("error = %v, want errEmptyChunk naming chunk 2 of the deprecated CPEs", err)
	}
	withConvertChunk(t, defaultChunk) // back to one chunk per list below

	mixed := currentCPEs(parityEntry{unparseable, "cpe:/a:bad"}, parityEntry{"Go 1.3", "cpe:/a:golang:go:1.3"})
	if m := publishFeed(t, root, FeedJVN, mixed); m.Records != 1 {
		t.Errorf("mixed chunk published %d records, want 1", m.Records)
	}
}

// Review focus 5: a NUL byte or invalid UTF-8 in a stored text column would
// break keySep (order.go) and impossibleValue (api.go), so it fails the row,
// naming the column. Valid non-ASCII text passes.
func TestCheckStorable(t *testing.T) {
	ok := sqlitedb.InsertCpeParams{Vendor: "v", Product: "p", CpeUri: "cpe:/a:v:p", CpeFs: "cpe:2.3:a:v:p:*:*:*:*:*:*:*:*", Title: "t"}
	columns := []struct {
		name string
		set  func(*sqlitedb.InsertCpeParams, string)
	}{
		{"vendor", func(r *sqlitedb.InsertCpeParams, v string) { r.Vendor = v }},
		{"product", func(r *sqlitedb.InsertCpeParams, v string) { r.Product = v }},
		{"cpe_uri", func(r *sqlitedb.InsertCpeParams, v string) { r.CpeUri = v }},
		{"cpe_fs", func(r *sqlitedb.InsertCpeParams, v string) { r.CpeFs = v }},
		{"title", func(r *sqlitedb.InsertCpeParams, v string) { r.Title = v }},
	}
	for _, c := range columns {
		for _, bad := range []struct{ kind, value string }{{"NUL", "a\x00b"}, {"invalid UTF-8", "a\xffb"}} {
			t.Run(c.name+" "+bad.kind, func(t *testing.T) {
				row := ok
				c.set(&row, bad.value)
				err := checkStorable(row)
				if err == nil || !strings.Contains(err.Error(), c.name) {
					t.Errorf("checkStorable(%s %q) = %v, want an error naming %s", c.name, bad.value, err, c.name)
				}
			})
		}
	}
	row := ok
	row.Title = "日本語 製品"
	if err := checkStorable(row); err != nil {
		t.Errorf("checkStorable(title 日本語 製品) = %v, want nil", err)
	}
}

// hucommerce is the one NVD CPE of 2,123,952 on 2026-12-05 whose product is
// not ASCII. go-cpe's UnbindFS escapes it byte by byte, so the converted
// product and formatted string are not valid UTF-8; its title and URI are.
var hucommerce = parityEntry{
	"HuCommerce Magyar kiegészítések WooCommerce webáruházakhoz 2024.6.3 for WordPress",
	"cpe:2.3:a:hucommerce:magyar_kiegészítések_woocommerce_webáruházakhoz:2024.6.3:*:*:*:*:wordpress:*:*",
}

// hucommerceProduct is the product go-cpe converts hucommerce to: each byte
// of a non-ASCII letter escaped on its own.
const hucommerceProduct = `magyar_kieg\` + "\xc3" + `\` + "\xa9" + `sz\` + "\xc3" + `\` + "\xad" + `t\` + "\xc3" + `\` + "\xa9" +
	`sek_woocommerce_web\` + "\xc3" + `\` + "\xa1" + `ruh\` + "\xc3" + `\` + "\xa1" + `zakhoz`

// unstorable holds one entry for each way a converted row can fail
// checkStorable: hucommerce through go-cpe's real conversion, and a title
// with invalid UTF-8 or a NUL byte (titles pass through ConvertToModels
// unchanged).
var unstorable = []parityEntry{
	hucommerce,
	{"Bad \xff Title 1.0", "cpe:2.3:a:bad_title:utf8:1.0:*:*:*:*:*:*:*"},
	{"Nul \x00 Title 1.0", "cpe:2.3:a:nul_title:nul:1.0:*:*:*:*:*:*:*"},
}

// The fixture converts as go-cpe converts the real entry: only the product
// and the formatted string are invalid UTF-8.
func TestHucommerceConvertsUnstorable(t *testing.T) {
	rows := convertedRows(t, FeedNVD, currentCPEs(hucommerce))
	if len(rows) != 1 {
		t.Fatalf("converted %d rows, want 1", len(rows))
	}
	r := rows[0]
	if r.product != hucommerceProduct {
		t.Errorf("product = %q, want %q", r.product, hucommerceProduct)
	}
	if utf8.ValidString(r.product) || utf8.ValidString(r.fs) {
		t.Errorf("product %q and formatted string %q, want both invalid UTF-8", r.product, r.fs)
	}
	if !utf8.ValidString(r.title) || !utf8.ValidString(r.uri) {
		t.Errorf("title %q and URI %q, want both valid UTF-8", r.title, r.uri)
	}
	err := checkStorable(sqlitedb.InsertCpeParams{Vendor: r.vendor, Product: r.product, CpeUri: r.uri, CpeFs: r.fs, Title: r.title})
	if err == nil || !strings.Contains(err.Error(), "product") {
		t.Errorf("checkStorable = %v, want an error naming the product", err)
	}
}

// Owner decision 2026-12-05 (skip and count): a converted row that
// checkStorable refuses is skipped, not stored, and counted; the item
// publishes with every other row. The skipped rows reach no read: no pair,
// no pair's CPEs, no title search. The load logs one warning with a sample
// and the count in its summary line.
func TestLoadFileSkipsUnstorableRows(t *testing.T) {
	logs := captureLog(t)
	root := t.TempDir()
	good := parityFeed(FeedNVD)
	feed := good
	feed.CPEs = append(slices.Clone(good.CPEs), currentCPEs(unstorable...).CPEs...)

	if res := runFeed(t, root, FeedNVD, cloneStep(feed)); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("run = %+v, want one item succeeded", res)
	}
	want := convertedRows(t, FeedNVD, good)
	if got := storedRows(t, root, FeedNVD); !slices.Equal(got, want) {
		t.Errorf("stored %d rows, want the %d storable rows", len(got), len(want))
	}
	m, err := store.Current(t.Context(), root, Name, storeItem(FeedNVD))
	if err != nil {
		t.Fatal(err)
	}
	if m.Records != int64(len(want)) {
		t.Errorf("meta records = %d, want %d", m.Records, len(want))
	}
	rec, ok := feedRecord(t, root, FeedNVD)
	if !ok || rec.LastError != "" {
		t.Fatalf("record = %+v, %v; want a success", rec, ok)
	}

	var warned, summary bool
	for line := range strings.SplitSeq(logs.String(), "\n") {
		switch {
		case strings.Contains(line, `"level":"WARN"`) && strings.Contains(line, `"skipped_unstorable":3`) &&
			strings.Contains(line, `"feed":"nvd"`) && strings.Contains(line, "hucommerce"):
			warned = true
		case strings.Contains(line, `"level":"INFO"`) && strings.Contains(line, loadSummaryMsg) &&
			strings.Contains(line, `"skipped_unstorable":3`) && strings.Contains(line, fmt.Sprintf(`"rows":%d`, len(want))):
			summary = true
		}
	}
	if !warned || !summary {
		t.Errorf("warning %v, summary %v; want a WARN line with a sample and an INFO line counting 3 skipped:\n%s", warned, summary, logs)
	}

	s := newTestStore(t, root, allCPEFeeds)
	pairs, err := s.ListPairs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pairs {
		if p.Vendor == "hucommerce" || p.Vendor == "bad_title" || p.Vendor == "nul_title" {
			t.Errorf("pair %+v of a skipped row is listed", p)
		}
	}
	if !slices.Contains(pairs, CpeVendorProduct{Vendor: "linux", Product: "linux_kernel"}) {
		t.Errorf("pairs %v lack linux/linux_kernel", pairs)
	}
	for _, p := range [][2]string{{"hucommerce", hucommerceProduct}, {"bad_title", "utf8"}, {"nul_title", "nul"}} {
		got, err := s.ListEntries(t.Context(), p[0], p[1])
		if err != nil || len(got) != 0 {
			t.Errorf("ListEntries(%q, %q) = %v, %v; want none", p[0], p[1], got, err)
		}
	}
	for _, q := range []string{hucommerce.title, "Bad Title 1.0", "Nul Title 1.0"} {
		got, err := s.Search(t.Context(), q, 1000)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range got {
			if strings.Contains(m.URI, "hucommerce") || strings.Contains(m.URI, "bad_title") || strings.Contains(m.URI, "nul_title") {
				t.Errorf("Search(%q) returned skipped row %+v", q, m)
			}
		}
	}
}

// Owner decision 2026-12-05: skipping never publishes an empty generation.
// A load whose every converted row is skipped fails by the empty-load rule
// (guard-empty-loads D2): nothing is published, the earlier generation
// stays, and the item reads unavailable with an error naming the feed and
// the count.
func TestLoadFileOnlyUnstorableFails(t *testing.T) {
	root := t.TempDir()
	if res := runFeed(t, root, FeedNVD, cloneStep(parityFeed(FeedNVD))); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("first run = %+v", res)
	}
	gen := generation(t, root, FeedNVD)

	if res := runFeed(t, root, FeedNVD, cloneStep(currentCPEs(unstorable...))); res != (ingest.Result{Failed: 1}) {
		t.Fatalf("reload = %+v, want one item failed", res)
	}
	if g := generation(t, root, FeedNVD); g != gen {
		t.Errorf("CURRENT names %s, want the earlier %s", g, gen)
	}
	if left := tempFiles(t, root, FeedNVD); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
	rec, ok := feedRecord(t, root, FeedNVD)
	if !ok || !strings.Contains(rec.LastError, "cpe feed nvd") || !strings.Contains(rec.LastError, "3 skipped") {
		t.Fatalf("record = %+v, %v; want an error naming nvd and 3 skipped", rec, ok)
	}
	item := status.Item{Source: Name, Feed: FeedNVD, Enabled: true}
	if st := status.Derive(t.Context(), item, &rec, time.Hour, time.Now()); st != status.Unavailable {
		t.Errorf("status = %s, want %s", st, status.Unavailable)
	}

	err := loadFeedFile(t, t.TempDir(), FeedVuls, currentCPEs(parityEntry{"a\x00b", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"}))
	if !errors.Is(err, errNoStorableCPEs) {
		t.Errorf("error = %v, want errNoStorableCPEs", err)
	}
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

// Cancelling stops the load at the next chunk: nothing after the chunk in
// progress is converted, the build is discarded and CURRENT is unchanged.
func TestLoadFileCancelledBetweenChunks(t *testing.T) {
	root := t.TempDir()
	three := currentCPEs(
		parityEntry{"Go 1.3rc1", "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"},
		parityEntry{"Go 1.4", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
		parityEntry{"Go 1.5", "cpe:2.3:a:golang:go:1.5:*:*:*:*:*:*:*"},
	)
	publishFeed(t, root, FeedVuls, three)
	gen := generation(t, root, FeedVuls)

	withConvertChunk(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	withConvert(t, func(c []models.FetchedCPE, ft models.FetchType, dep bool) []models.CategorizedCpe {
		calls++
		if calls == 1 {
			cancel()
		}
		return models.ConvertToModels(c, ft, dep)
	})
	src := NewSource(allCPEFeeds, WithFetchSteps(map[string]FetchStep{FeedVuls: cloneStep(three)}))
	if err := loadFileWith(ctx, t, root, src, FeedVuls); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Errorf("%d chunks converted, want 1 of 3", calls)
	}
	if g := generation(t, root, FeedVuls); g != gen {
		t.Errorf("CURRENT names %s, want %s", g, gen)
	}
	if left := tempFiles(t, root, FeedVuls); len(left) > 0 {
		t.Errorf("build files left: %v", left)
	}
}

// fetchedTotal counts the CPE strings of both lists.
func fetchedTotal(cpes models.FetchedCPEs) int {
	n := 0
	for _, l := range [][]models.FetchedCPE{cpes.CPEs, cpes.Deprecated} {
		for _, c := range l {
			n += len(c.CPEs)
		}
	}
	return n
}

// bound-ingest-memory D3, applied to NVD: every entry convertChunks read is
// zeroed once its chunk is written, so the fetched strings can be collected
// while the load goes on. It converts every fetched CPE, and marks
// deprecated only the rows of the Deprecated list.
func TestConvertChunksDropsFetched(t *testing.T) {
	upstreamSettings(t)
	withConvertChunk(t, 7)
	cpes := parityFeed(FeedNVD)
	current, deprecated := cpes.CPEs, cpes.Deprecated
	fetched := fetchedTotal(cpes)

	var rows []models.CategorizedCpe
	converted, err := convertChunks(context.Background(), &cpes, models.NVD, func(c []models.CategorizedCpe) error {
		rows = append(rows, c...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if converted != fetched || len(rows) != fetched {
		t.Errorf("converted %d, yielded %d rows; want the %d fetched", converted, len(rows), fetched)
	}
	for i, list := range [][]models.FetchedCPE{current, deprecated} {
		for j, e := range list {
			if !reflect.DeepEqual(e, models.FetchedCPE{}) {
				t.Errorf("list %d entry %d = %+v after convertChunks, want the zero FetchedCPE", i, j, e)
			}
		}
	}
	var gotDeprecated, wantDeprecated []string
	for _, r := range rows {
		if r.Deprecated {
			gotDeprecated = append(gotDeprecated, r.Title)
		}
	}
	for _, e := range parityFeed(FeedNVD).Deprecated {
		wantDeprecated = append(wantDeprecated, e.Title)
	}
	slices.Sort(gotDeprecated)
	slices.Sort(wantDeprecated)
	if !slices.Equal(gotDeprecated, wantDeprecated) {
		t.Errorf("deprecated rows %v, want the Deprecated list's %v", gotDeprecated, wantDeprecated)
	}
}

// go-cpe's insert loop order, at convertChunk entries a chunk: every chunk
// of CPEs before any chunk of Deprecated, each list cut 5000, 5000, ...,
// then the rest.
func TestConvertChunksOrder(t *testing.T) {
	entries := func(n int) []models.FetchedCPE {
		out := make([]models.FetchedCPE, n)
		for i := range out {
			out[i] = models.FetchedCPE{Title: fmt.Sprint(i), CPEs: []string{"x"}}
		}
		return out
	}
	type call struct {
		n          int
		deprecated bool
	}
	var calls, yields []call
	withConvert(t, func(c []models.FetchedCPE, ft models.FetchType, dep bool) []models.CategorizedCpe {
		calls = append(calls, call{len(c), dep})
		out := make([]models.CategorizedCpe, len(c))
		for i, e := range c {
			out[i] = models.CategorizedCpe{FetchType: ft, Title: e.Title, Deprecated: dep}
		}
		return out
	})
	cpes := models.FetchedCPEs{CPEs: entries(12345), Deprecated: entries(5001)}
	converted, err := convertChunks(context.Background(), &cpes, models.Vuls, func(c []models.CategorizedCpe) error {
		yields = append(yields, call{len(c), c[0].Deprecated})
		return nil
	})
	if err != nil || converted != 12345+5001 {
		t.Fatalf("convertChunks = %d, %v; want %d, nil", converted, err, 12345+5001)
	}
	want := []call{{5000, false}, {5000, false}, {2345, false}, {5000, true}, {1, true}}
	if !slices.Equal(calls, want) || !slices.Equal(yields, want) {
		t.Errorf("converts %v, yields %v; want %v each", calls, yields, want)
	}
}

// A cancel inside chunk 1's yield stops convertChunks before chunk 2, and a
// failing yield stops it with the yield's error.
func TestConvertChunksCancelled(t *testing.T) {
	withConvertChunk(t, 1)
	withConvert(t, func(c []models.FetchedCPE, ft models.FetchType, dep bool) []models.CategorizedCpe {
		return make([]models.CategorizedCpe, len(c))
	})
	three := func() models.FetchedCPEs {
		return models.FetchedCPEs{CPEs: []models.FetchedCPE{{CPEs: []string{"a"}}, {CPEs: []string{"b"}}, {CPEs: []string{"c"}}}}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	yields := 0
	cpes := three()
	_, err := convertChunks(ctx, &cpes, models.Vuls, func([]models.CategorizedCpe) error {
		yields++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || yields != 1 {
		t.Errorf("cancelled in chunk 1: %v after %d yields, want context.Canceled after 1", err, yields)
	}

	boom := errors.New("disk full")
	cpes = three()
	n, err := convertChunks(context.Background(), &cpes, models.Vuls, func([]models.CategorizedCpe) error { return boom })
	if !errors.Is(err, boom) || n != 0 {
		t.Errorf("failing yield: %d, %v; want 0, the yield's error", n, err)
	}
	if cpes.CPEs[0].CPEs == nil {
		t.Error("a chunk whose yield failed was zeroed")
	}
}
