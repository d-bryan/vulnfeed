package cve

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/fetcher/cisco"
	"github.com/vulsio/go-cve-dictionary/fetcher/euvd"
	"github.com/vulsio/go-cve-dictionary/fetcher/fortinet"
	"github.com/vulsio/go-cve-dictionary/fetcher/jvn"
	"github.com/vulsio/go-cve-dictionary/fetcher/mitre"
	"github.com/vulsio/go-cve-dictionary/fetcher/nvd"
	"github.com/vulsio/go-cve-dictionary/fetcher/paloalto"
	"github.com/vulsio/go-cve-dictionary/fetcher/vulncheck"
	"github.com/vulsio/go-cve-dictionary/models"
)

// fetchFeeds is every cve feed, in source.go's order.
var fetchFeeds = []string{FeedNVD, FeedVulnCheck, FeedEUVD, FeedCisco, FeedPaloAlto, FeedMitre, FeedFortinet, FeedJVN}

// fetchSwap sets *p to v until t ends.
func fetchSwap[T any](t *testing.T, p *T, v T) {
	t.Helper()
	old := *p
	*p = v
	t.Cleanup(func() { *p = old })
}

// fetched is one call of an Emit.
type fetched struct {
	rec    any
	source []byte
}

// collect returns an Emit that records each call in *out.
func collect(out *[]fetched) Emit {
	return func(rec any, source []byte) error {
		*out = append(*out, fetched{rec, source})
		return nil
	}
}

// fixtureIDs reads every JSON file under dir and returns each file's bytes,
// keyed by the ID id finds in it, skipping the files keep refuses.
func fixtureIDs(t *testing.T, dir string, id func(map[string]any) string, keep func(map[string]any) bool) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path) //nolint:gosec // G304: a fixture under testdata/
		if err != nil {
			return err
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return err
		}
		if keep(m) {
			out[id(m)] = b
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func nvdFixtures(t *testing.T) map[string][]byte {
	t.Helper()
	return fixtureIDs(t, filepath.Join("testdata", "nvd"),
		func(m map[string]any) string { return m["id"].(string) },
		func(m map[string]any) bool { return m["vulnStatus"] != "Rejected" })
}

func mitreFixtures(t *testing.T) map[string][]byte {
	t.Helper()
	meta := func(m map[string]any) map[string]any { return m["cveMetadata"].(map[string]any) }
	return fixtureIDs(t, filepath.Join("testdata", "mitre"),
		func(m map[string]any) string { return meta(m)["cveId"].(string) },
		func(m map[string]any) bool { return meta(m)["state"] != "REJECTED" })
}

// Each converted NVD record is emitted once with its published bytes, and
// the downloaded tree is gone once the step returns.
func TestNvdYearsEmitsConvertedWithSource(t *testing.T) {
	upstreamSettings(t)
	tree := nvdTree(t)
	fetchSwap(t, &nvdFetch, func() (string, error) { return tree, nil })

	var got []fetched
	if err := nvdYears(t.Context(), collect(&got)); err != nil {
		t.Fatal(err)
	}
	want := nvdFixtures(t)
	seen := map[string]bool{}
	for _, f := range got {
		rec, ok := f.rec.(models.Nvd)
		if !ok {
			t.Fatalf("emitted %T, want models.Nvd", f.rec)
		}
		if seen[rec.CveID] {
			t.Errorf("%s emitted twice", rec.CveID)
		}
		seen[rec.CveID] = true
		b, ok := want[rec.CveID]
		switch {
		case !ok:
			t.Errorf("emitted %s, which is no non-Rejected fixture", rec.CveID)
		case string(f.source) != string(b):
			t.Errorf("%s: source is not the file's bytes", rec.CveID)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("emitted %v, want %v", slices.Sorted(maps.Keys(seen)), slices.Sorted(maps.Keys(want)))
	}
	if _, err := os.Stat(tree); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("tree %s still exists after the step (stat: %v)", tree, err)
	}
}

// Review focus 5: a record whose file is not at <year>/<CveID>.json is
// emitted with nil source, and the load goes on. A CveID that would lead
// out of its year's directory reads nothing either.
func TestNvdYearsSourceMissing(t *testing.T) {
	upstreamSettings(t)
	tree := nvdTree(t)
	fetchSwap(t, &nvdFetch, func() (string, error) { return tree, nil })
	renamed := map[string]string{
		"CVE-2024-3400":  "CVE-2024-3400-renamed",
		"CVE-2025-10001": "../2024/CVE-2024-3400",
	}
	fetchSwap(t, &nvdConvert, func(dir, year string) ([]models.Nvd, error) {
		cves, err := nvd.Convert(dir, year)
		for i := range cves {
			if to, ok := renamed[cves[i].CveID]; ok {
				cves[i].CveID = to
			}
		}
		return cves, err
	})

	var got []fetched
	if err := nvdYears(t.Context(), collect(&got)); err != nil {
		t.Fatal(err)
	}
	want := nvdFixtures(t)
	if len(got) != len(want) {
		t.Fatalf("emitted %d records, want %d", len(got), len(want))
	}
	for _, f := range got {
		id := f.rec.(models.Nvd).CveID
		if slices.Contains(slices.Collect(maps.Values(renamed)), id) {
			if f.source != nil {
				t.Errorf("%s: source = %d bytes, want nil", id, len(f.source))
			}
			continue
		}
		if string(f.source) != string(want[id]) {
			t.Errorf("%s: source is not the file's bytes", id)
		}
	}
}

// The NVD loop converts every year from 1999 to thisYear, in order, as
// InsertNvd's does with no years given.
func TestNvdYearsRange(t *testing.T) {
	fetchSwap(t, &thisYear, func() int { return 2001 })
	fetchSwap(t, &nvdFetch, func() (string, error) { return t.TempDir(), nil })
	var years []string
	fetchSwap(t, &nvdConvert, func(_, year string) ([]models.Nvd, error) {
		years = append(years, year)
		return nil, nil
	})
	if err := nvdYears(t.Context(), collect(new([]fetched))); err != nil {
		t.Fatal(err)
	}
	if want := []string{"1999", "2000", "2001"}; !slices.Equal(years, want) {
		t.Errorf("converted %v, want %v", years, want)
	}
}

func TestMitreYearsEmitsConverted(t *testing.T) {
	upstreamSettings(t)
	tree := mitreTree(t)
	fetchSwap(t, &mitreFetch, func() (string, error) { return tree, nil })

	var got []fetched
	if err := mitreYears(t.Context(), collect(&got)); err != nil {
		t.Fatal(err)
	}
	want := mitreFixtures(t)
	var ids []string
	for _, f := range got {
		rec, ok := f.rec.(models.Mitre)
		if !ok {
			t.Fatalf("emitted %T, want models.Mitre", f.rec)
		}
		if f.source != nil {
			t.Errorf("%s: source = %d bytes, want nil", rec.CVEMetadata.CVEID, len(f.source))
		}
		ids = append(ids, rec.CVEMetadata.CVEID)
	}
	slices.Sort(ids)
	if w := slices.Sorted(maps.Keys(want)); !slices.Equal(ids, w) {
		t.Errorf("emitted %v, want %v", ids, w)
	}
	if _, err := os.Stat(tree); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("tree %s still exists after the step (stat: %v)", tree, err)
	}
}

func TestMitreYearsRange(t *testing.T) {
	fetchSwap(t, &thisYear, func() int { return 2001 })
	fetchSwap(t, &mitreFetch, func() (string, error) { return t.TempDir(), nil })
	var years []string
	fetchSwap(t, &mitreConvert, func(_, year string) ([]models.Mitre, error) {
		years = append(years, year)
		return nil, nil
	})
	if err := mitreYears(t.Context(), collect(new([]fetched))); err != nil {
		t.Fatal(err)
	}
	if want := []string{"1999", "2000", "2001"}; !slices.Equal(years, want) {
		t.Errorf("converted %v, want %v", years, want)
	}
}

// jvnEntry is a JVN record of year 2000 keyed as upstream's
// distributeCvesByYear keys it ("JVNID#CVE-ID").
func jvnEntry(n int, title string, modified time.Time) (string, models.Jvn) {
	id := "JVNDB-2000-00000" + strconv.Itoa(n)
	cve := "CVE-2000-000" + strconv.Itoa(n)
	return id + "#" + cve, models.Jvn{JvnID: id, CveID: cve, Title: title, LastModifiedDate: modified}
}

// The JVN loop merges the recent and modified feeds into each year's
// entries before it emits them: an entry fetched from both is emitted once,
// in the version upstream's merge keeps, and a year's entries come in key
// order. Entries are emitted only after their year is fetched.
func TestJvnYearsMergesRecentAndYear(t *testing.T) {
	upstreamSettings(t)
	fetchSwap(t, &thisYear, func() int { return 2001 })
	newer := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	older := newer.AddDate(-1, 0, 0)
	var calls [][]string
	var emittedAtCall []int
	var got []fetched
	// The fake merges as distributeCvesByYear does: a key already held is
	// replaced only by a later LastModifiedDate.
	put := func(uniq map[string]map[string]models.Jvn, key string, rec models.Jvn) {
		y := strings.Split(rec.JvnID, "-")[1]
		if uniq[y] == nil {
			uniq[y] = map[string]models.Jvn{}
		}
		if have, ok := uniq[y][key]; !ok || rec.LastModifiedDate.After(have.LastModifiedDate) {
			uniq[y][key] = rec
		}
	}
	fetchSwap(t, &jvnFetchConvert, func(uniq map[string]map[string]models.Jvn, years []string) error {
		calls = append(calls, years)
		emittedAtCall = append(emittedAtCall, len(got))
		switch {
		case slices.Equal(years, []string{"recent", "modified"}):
			k, a := jvnEntry(1, "recent", newer)
			put(uniq, k, a)
		case slices.Equal(years, []string{"2000"}):
			k, a := jvnEntry(1, "year", older)
			put(uniq, k, a)
			for _, n := range []int{5, 2, 4, 3} {
				k, b := jvnEntry(n, "year", older)
				put(uniq, k, b)
			}
		}
		return nil
	})

	if err := jvnYears(t.Context(), collect(&got)); err != nil {
		t.Fatal(err)
	}
	var wantCalls [][]string
	wantCalls = append(wantCalls, []string{"recent", "modified"})
	for y := 1998; y <= 2001; y++ {
		wantCalls = append(wantCalls, []string{strconv.Itoa(y)})
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Errorf("fetched %v, want %v", calls, wantCalls)
	}
	// Nothing is emitted before year 2000's fetch returns (call index 3).
	if emittedAtCall[3] != 0 {
		t.Errorf("%d records emitted before year 2000 was fetched", emittedAtCall[3])
	}
	var ids []string
	title := map[string]string{}
	for _, f := range got {
		rec := f.rec.(models.Jvn)
		if f.source != nil {
			t.Errorf("%s: source = %d bytes, want nil", rec.JvnID, len(f.source))
		}
		ids = append(ids, rec.JvnID)
		title[rec.JvnID] = rec.Title
	}
	wantIDs := []string{"JVNDB-2000-000001", "JVNDB-2000-000002", "JVNDB-2000-000003", "JVNDB-2000-000004", "JVNDB-2000-000005"}
	if !slices.Equal(ids, wantIDs) {
		t.Errorf("emitted %v, want %v", ids, wantIDs)
	}
	if got := title["JVNDB-2000-000001"]; got != "recent" {
		t.Errorf("JVNDB-2000-000001 emitted as %q, want the recent version", got)
	}
}

// fakeSteps replaces every seam with a fake that yields two records per
// feed (iterator feeds: rec, then each of after), so the steps run without
// the network. nvd and mitre convert both records in 1999, jvn fetches both
// in 1998, and thisYear is 2000.
func fakeSteps(t *testing.T, after ...error) {
	t.Helper()
	fetchSwap(t, &thisYear, func() int { return 2000 })
	dir := t.TempDir()
	fetchSwap(t, &nvdFetch, func() (string, error) { return dir, nil })
	fetchSwap(t, &nvdConvert, func(_, year string) ([]models.Nvd, error) {
		if year != "1999" {
			return nil, nil
		}
		return []models.Nvd{{CveID: "CVE-1999-0001"}, {CveID: "CVE-1999-0002"}}, nil
	})
	fetchSwap(t, &mitreFetch, func() (string, error) { return dir, nil })
	fetchSwap(t, &mitreConvert, func(_, year string) ([]models.Mitre, error) {
		if year != "1999" {
			return nil, nil
		}
		return []models.Mitre{{DataType: "a"}, {DataType: "b"}}, nil
	})
	fetchSwap(t, &jvnFetchConvert, func(uniq map[string]map[string]models.Jvn, years []string) error {
		if slices.Equal(years, []string{"1998"}) {
			uniq["1998"] = map[string]models.Jvn{"a": {JvnID: "a"}, "b": {JvnID: "b"}}
		}
		return nil
	})
	fetchSwap(t, &vulncheckFetch, func([]string) (iter.Seq2[models.Vulncheck, error], error) {
		return fakeSeq(models.Vulncheck{CveID: "CVE-2000-0001"}, after), nil
	})
	fetchSwap(t, &euvdFetch, func([]string) (iter.Seq2[models.Euvd, error], error) {
		return fakeSeq(models.Euvd{EuvdID: "EUVD-1"}, after), nil
	})
	fetchSwap(t, &ciscoFetch, func() (iter.Seq2[models.Cisco, error], error) {
		return fakeSeq(models.Cisco{AdvisoryID: "cisco-1"}, after), nil
	})
	fetchSwap(t, &paloaltoFetch, func() (iter.Seq2[models.Paloalto, error], error) {
		return fakeSeq(models.Paloalto{AdvisoryID: "PAN-1"}, after), nil
	})
	fetchSwap(t, &fortinetFetch, func() ([]models.Fortinet, error) {
		return []models.Fortinet{{AdvisoryID: "FG-1"}, {AdvisoryID: "FG-2"}}, nil
	})
}

// fakeSeq yields rec, then for each of after a zero record with that error
// (nil: rec again).
func fakeSeq[T any](rec T, after []error) iter.Seq2[T, error] {
	if len(after) == 0 {
		after = []error{nil}
	}
	return func(yield func(T, error) bool) {
		if !yield(rec, nil) {
			return
		}
		for _, err := range after {
			var v T
			if err == nil {
				v = rec
			}
			if !yield(v, err) {
				return
			}
		}
	}
}

// Each iterator feed stops at the first error its sequence yields, after
// emitting what came before, and returns an error wrapping it.
func TestIteratorStepsStopOnError(t *testing.T) {
	boom := errors.New("boom")
	fakeSteps(t, boom, nil)
	for _, feed := range []string{FeedVulnCheck, FeedEUVD, FeedCisco, FeedPaloAlto} {
		t.Run(feed, func(t *testing.T) {
			var got []fetched
			err := defaultSteps[feed](t.Context(), collect(&got))
			if !errors.Is(err, boom) {
				t.Errorf("err = %v, want one wrapping %v", err, boom)
			}
			if len(got) != 1 {
				t.Errorf("emitted %d records, want 1", len(got))
			}
		})
	}
}

// A fetch that fails before any record fails every step, wrapping its
// error, with nothing emitted.
func TestStepsFetchError(t *testing.T) {
	fakeSteps(t)
	boom := errors.New("boom")
	fetchSwap(t, &nvdFetch, func() (string, error) { return "", boom })
	fetchSwap(t, &mitreFetch, func() (string, error) { return "", boom })
	fetchSwap(t, &jvnFetchConvert, func(map[string]map[string]models.Jvn, []string) error { return boom })
	fetchSwap(t, &vulncheckFetch, func([]string) (iter.Seq2[models.Vulncheck, error], error) { return nil, boom })
	fetchSwap(t, &euvdFetch, func([]string) (iter.Seq2[models.Euvd, error], error) { return nil, boom })
	fetchSwap(t, &ciscoFetch, func() (iter.Seq2[models.Cisco, error], error) { return nil, boom })
	fetchSwap(t, &paloaltoFetch, func() (iter.Seq2[models.Paloalto, error], error) { return nil, boom })
	fetchSwap(t, &fortinetFetch, func() ([]models.Fortinet, error) { return nil, boom })
	for _, feed := range fetchFeeds {
		t.Run(feed, func(t *testing.T) {
			var got []fetched
			if err := defaultSteps[feed](t.Context(), collect(&got)); !errors.Is(err, boom) {
				t.Errorf("err = %v, want one wrapping %v", err, boom)
			}
			if len(got) != 0 {
				t.Errorf("emitted %d records, want 0", len(got))
			}
		})
	}
}

// A converter error in a year fails the nvd and mitre steps.
func TestYearsConvertError(t *testing.T) {
	fakeSteps(t)
	boom := errors.New("boom")
	fetchSwap(t, &nvdConvert, func(string, string) ([]models.Nvd, error) { return nil, boom })
	fetchSwap(t, &mitreConvert, func(string, string) ([]models.Mitre, error) { return nil, boom })
	for _, feed := range []string{FeedNVD, FeedMitre} {
		if err := defaultSteps[feed](t.Context(), collect(new([]fetched))); !errors.Is(err, boom) {
			t.Errorf("%s: err = %v, want one wrapping %v", feed, err, boom)
		}
	}
}

// An emit error stops every step at once and is returned.
func TestStepsStopOnEmitError(t *testing.T) {
	fakeSteps(t)
	boom := errors.New("boom")
	for _, feed := range fetchFeeds {
		t.Run(feed, func(t *testing.T) {
			n := 0
			err := defaultSteps[feed](t.Context(), func(any, []byte) error {
				n++
				return boom
			})
			if !errors.Is(err, boom) {
				t.Errorf("err = %v, want one wrapping %v", err, boom)
			}
			if n != 1 {
				t.Errorf("emit called %d times, want 1", n)
			}
		})
	}
}

// A context cancelled after the first emit stops every step before its
// second record, with context.Canceled.
func TestStepsCancelled(t *testing.T) {
	fakeSteps(t)
	for _, feed := range fetchFeeds {
		t.Run(feed, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			n := 0
			err := defaultSteps[feed](ctx, func(any, []byte) error {
				n++
				cancel()
				return nil
			})
			if !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v, want context.Canceled", err)
			}
			if n != 1 {
				t.Errorf("emit called %d times, want 1", n)
			}
		})
	}
}

// feedSeam is the seam each feed's step reaches first.
var feedSeam = map[string]string{
	FeedNVD:       "nvdFetch",
	FeedVulnCheck: "vulncheckFetch",
	FeedEUVD:      "euvdFetch",
	FeedCisco:     "ciscoFetch",
	FeedPaloAlto:  "paloaltoFetch",
	FeedMitre:     "mitreFetch",
	FeedFortinet:  "fortinetFetch",
	FeedJVN:       "jvnFetchConvert",
}

// recordSeams replaces every fetch seam with a fake that appends its name to
// *called and returns err (nil: an empty, successful fetch).
func recordSeams(t *testing.T, called *[]string, err error) {
	t.Helper()
	rec := func(name string) { *called = append(*called, name) }
	fetchSwap(t, &nvdFetch, func() (string, error) { rec("nvdFetch"); return t.TempDir(), err })
	fetchSwap(t, &mitreFetch, func() (string, error) { rec("mitreFetch"); return t.TempDir(), err })
	fetchSwap(t, &jvnFetchConvert, func(map[string]map[string]models.Jvn, []string) error { rec("jvnFetchConvert"); return err })
	fetchSwap(t, &vulncheckFetch, func([]string) (iter.Seq2[models.Vulncheck, error], error) {
		rec("vulncheckFetch")
		return fakeSeq(models.Vulncheck{}, nil), err
	})
	fetchSwap(t, &euvdFetch, func([]string) (iter.Seq2[models.Euvd, error], error) {
		rec("euvdFetch")
		return fakeSeq(models.Euvd{}, nil), err
	})
	fetchSwap(t, &ciscoFetch, func() (iter.Seq2[models.Cisco, error], error) {
		rec("ciscoFetch")
		return fakeSeq(models.Cisco{}, nil), err
	})
	fetchSwap(t, &paloaltoFetch, func() (iter.Seq2[models.Paloalto, error], error) {
		rec("paloaltoFetch")
		return fakeSeq(models.Paloalto{}, nil), err
	})
	fetchSwap(t, &fortinetFetch, func() ([]models.Fortinet, error) { rec("fortinetFetch"); return nil, err })
}

// Each feed's default step calls its own upstream seam and no other, so
// swapping two feeds' entries in defaultSteps fails here.
func TestDefaultStepsMapFeedToSeam(t *testing.T) {
	var called []string
	recordSeams(t, &called, errors.New("stop"))
	for _, feed := range fetchFeeds {
		t.Run(feed, func(t *testing.T) {
			called = nil
			if err := defaultSteps[feed](t.Context(), collect(new([]fetched))); err == nil {
				t.Error("step returned nil, want the seam's error")
			}
			if want := []string{feedSeam[feed]}; !slices.Equal(called, want) {
				t.Errorf("step called %v, want %v", called, want)
			}
		})
	}
}

// A step started with a cancelled context returns it before it downloads
// anything: the upstream fetchers take no ctx, so only the step can stop.
func TestStepsCancelledBeforeFetch(t *testing.T) {
	var called []string
	recordSeams(t, &called, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, feed := range fetchFeeds {
		t.Run(feed, func(t *testing.T) {
			called = nil
			if err := defaultSteps[feed](ctx, collect(new([]fetched))); err != context.Canceled { //nolint:errorlint // the step must return ctx.Err() itself, as the other cancellation paths do
				t.Errorf("err = %v, want context.Canceled unwrapped", err)
			}
			if len(called) != 0 {
				t.Errorf("fetch seams called: %v, want none", called)
			}
		})
	}
}

// Every feed has a default step, and every seam starts as the upstream
// function it stands for (phase 3 F16), so a test swap cannot leak into
// ingest unnoticed.
func TestDefaultStepsAreUpstream(t *testing.T) {
	if got := slices.Sorted(maps.Keys(defaultSteps)); !slices.Equal(got, slices.Sorted(slices.Values(fetchFeeds))) {
		t.Errorf("defaultSteps feeds = %v, want %v", got, fetchFeeds)
	}
	for _, s := range []struct {
		name     string
		got, ups any
	}{
		{"nvdFetch", nvdFetch, nvd.Fetch},
		{"nvdConvert", nvdConvert, nvd.Convert},
		{"mitreFetch", mitreFetch, mitre.Fetch},
		{"mitreConvert", mitreConvert, mitre.Convert},
		{"jvnFetchConvert", jvnFetchConvert, jvn.FetchConvert},
		{"vulncheckFetch", vulncheckFetch, vulncheck.FetchConvert},
		{"euvdFetch", euvdFetch, euvd.FetchConvert},
		{"ciscoFetch", ciscoFetch, cisco.FetchConvert},
		{"paloaltoFetch", paloaltoFetch, paloalto.FetchConvert},
		{"fortinetFetch", fortinetFetch, fortinet.FetchConvert},
	} {
		if reflect.ValueOf(s.got).Pointer() != reflect.ValueOf(s.ups).Pointer() {
			t.Errorf("%s is not its upstream function", s.name)
		}
	}
	if got, want := thisYear(), time.Now().Year(); got != want {
		t.Errorf("thisYear() = %d, want %d", got, want)
	}
}

// bound-ingest-memory D3: a slice step holds no record once it is emitted,
// so the writer's flushed records can be collected while a year goes on.
func TestStepsZeroEmitted(t *testing.T) {
	fakeSteps(t)
	nvds := []models.Nvd{{CveID: "CVE-1999-0001"}, {CveID: "CVE-1999-0002"}}
	fetchSwap(t, &nvdConvert, func(_, year string) ([]models.Nvd, error) {
		if year != "1999" {
			return nil, nil
		}
		return nvds, nil
	})
	advs := []models.Fortinet{{AdvisoryID: "FG-1"}, {AdvisoryID: "FG-2"}}
	fetchSwap(t, &fortinetFetch, func() ([]models.Fortinet, error) { return advs, nil })

	var got []fetched
	for _, feed := range []string{FeedNVD, FeedFortinet} {
		if err := defaultSteps[feed](t.Context(), collect(&got)); err != nil {
			t.Fatalf("%s: %v", feed, err)
		}
	}
	if len(got) != 4 || got[0].rec.(models.Nvd).CveID != "CVE-1999-0001" || got[3].rec.(models.Fortinet).AdvisoryID != "FG-2" {
		t.Errorf("emitted %v, want each record by value before it was zeroed", got)
	}
	if !reflect.DeepEqual(nvds, make([]models.Nvd, 2)) || !reflect.DeepEqual(advs, make([]models.Fortinet, 2)) {
		t.Errorf("records still held after emit: %v, %v", nvds, advs)
	}
}
