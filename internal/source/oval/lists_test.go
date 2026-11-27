package oval

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
)

// Design D9: advisories in byte order of advisoryId; each one's CVE IDs
// once, in numeric order (year, then number), whatever order and repeats
// the feed gives.
func TestAdvisoryOrder(t *testing.T) {
	got := sortAdvisories(map[string][]string{
		"RHSA-2022:1728": {"CVE-2022-21496", "CVE-2022-21426", "CVE-2022-21496"},
		"ELSA-2025-7043": {"CVE-2024-39279", "CVE-2024-28047", "CVE-2024-31157"},
		"DSA-6182":       {"CVE-2006-10003", "CVE-2006-9999", "CVE-2005-10000"},
		"USN-8174-1":     {},
	})
	want := []OvalAdvisoryCves{
		{AdvisoryID: "DSA-6182", CveIDs: []string{"CVE-2005-10000", "CVE-2006-9999", "CVE-2006-10003"}},
		{AdvisoryID: "ELSA-2025-7043", CveIDs: []string{"CVE-2024-28047", "CVE-2024-31157", "CVE-2024-39279"}},
		{AdvisoryID: "RHSA-2022:1728", CveIDs: []string{"CVE-2022-21426", "CVE-2022-21496"}},
		{AdvisoryID: "USN-8174-1", CveIDs: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sortAdvisories =\n %+v\nwant\n %+v", got, want)
	}
	if got := sortAdvisories(nil); got == nil || len(got) != 0 {
		t.Errorf("sortAdvisories(nil) = %#v, want an empty list", got)
	}
}

// fakeDriver is goval's DB with GetLastModified and GetAdvisories
// replaced; any other method panics (the embedded interface is nil).
type fakeDriver struct {
	ovaldb.DB
	stamps     map[string]time.Time // by "family/release"
	stampErr   error
	advisories map[string]map[string][]string
	builds     atomic.Int32
	// stampSeq, when not empty, gives the stamps of successive
	// GetLastModified calls, whatever the release; the last one repeats.
	stampSeq []time.Time
	stampN   int
}

func (f *fakeDriver) GetLastModified(family, osVer string) (time.Time, error) {
	if f.stampErr != nil {
		return time.Time{}, f.stampErr
	}
	if len(f.stampSeq) > 0 {
		at := f.stampSeq[min(f.stampN, len(f.stampSeq)-1)]
		f.stampN++
		return at, nil
	}
	if at, ok := f.stamps[family+"/"+osVer]; ok {
		return at, nil
	}
	return time.Now().AddDate(-100, 0, 0), nil // goval's answer for a missing root
}

func (f *fakeDriver) GetAdvisories(family, osVer string) (map[string][]string, error) {
	f.builds.Add(1)
	return f.advisories[family+"/"+osVer], nil
}

func fakeStore(drv *fakeDriver) *Store {
	return newStore(secretDSN, defaultOVAL, slog.New(slog.DiscardHandler), func(string) (ovaldb.DB, error) { return drv, nil })
}

// Design D9: a cached list is kept while its release's stamp holds; a
// changed stamp rebuilds that key only.
func TestAdvisoryCacheStamp(t *testing.T) {
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	drv := &fakeDriver{
		stamps: map[string]time.Time{"redhat/9": t1, "oracle/9": t1},
		advisories: map[string]map[string][]string{
			"redhat/9": {"RHSA-2022:1728": {"CVE-2022-21426"}},
			"oracle/9": {"ELSA-2025-7043": {"CVE-2024-28047"}},
		},
	}
	s := fakeStore(drv)
	ctx := context.Background()
	read := func(family string) []OvalAdvisoryCves {
		t.Helper()
		got, err := s.Advisories(ctx, family, "9")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	read("redhat")
	read("oracle")
	read("redhat")
	read("oracle")
	if n := drv.builds.Load(); n != 2 {
		t.Fatalf("%d builds for two keys read twice, want 2", n)
	}

	drv.stamps["redhat/9"] = t1.Add(time.Hour)
	drv.advisories["redhat/9"] = map[string][]string{"RHSA-2026:0001": {"CVE-2026-0001"}}
	if got := read("redhat"); len(got) != 1 || got[0].AdvisoryID != "RHSA-2026:0001" {
		t.Errorf("after a reload: %+v, want the new advisory (scenario \"Cache follows a reload\")", got)
	}
	read("oracle")
	if n := drv.builds.Load(); n != 3 {
		t.Errorf("%d builds after one release's stamp changed, want 3 (that key only)", n)
	}
}

// fix-oval-read-consistency design D3: after a build the stamp is read
// again. A stamp that moved during the build keeps nothing and builds once
// more under the new stamp; a second move answers ErrUnavailable, keeps
// nothing and logs a warning naming the release.
func TestAdvisoryStampCheck(t *testing.T) {
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	t2, t3 := t1.Add(time.Hour), t1.Add(2*time.Hour)
	advisories := map[string]map[string][]string{"redhat/9": {"RHSA-2022:1728": {"CVE-2022-21426"}}}
	for _, c := range []struct {
		name       string
		seq        []time.Time
		wantErr    error
		wantBuilds int32
		kept       []time.Time // stamps the cache must hold the list under
		notKept    []time.Time
	}{
		{"unchanged", []time.Time{t1, t1}, nil, 1, []time.Time{t1}, nil},
		{"moved once", []time.Time{t1, t2, t2}, nil, 2, []time.Time{t2}, []time.Time{t1}},
		{"moved twice", []time.Time{t1, t2, t3}, ErrUnavailable, 2, nil, []time.Time{t1, t2, t3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			drv := &fakeDriver{stampSeq: c.seq, advisories: advisories}
			var logs bytes.Buffer
			s := newStore(secretDSN, defaultOVAL, slog.New(slog.NewJSONHandler(&logs, nil)), func(string) (ovaldb.DB, error) { return drv, nil })
			got, err := s.Advisories(context.Background(), "redhat", "9")
			if !errors.Is(err, c.wantErr) || (c.wantErr == nil && len(got) != 1) {
				t.Fatalf("Advisories = %+v, %v; want %v", got, err, c.wantErr)
			}
			if n := drv.builds.Load(); n != c.wantBuilds {
				t.Errorf("%d builds, want %d", n, c.wantBuilds)
			}
			for _, at := range c.kept {
				if _, ok := s.advisories.lookup("redhat/9", at); !ok {
					t.Errorf("the list is not kept under %v", at)
				}
			}
			for _, at := range c.notKept {
				if _, ok := s.advisories.lookup("redhat/9", at); ok {
					t.Errorf("the list is kept under %v", at)
				}
			}
			warned := strings.Contains(logs.String(), `"level":"WARN"`) && strings.Contains(logs.String(), "redhat/9")
			if warned != (c.wantErr != nil) {
				t.Errorf("warning naming redhat/9 logged: %v, want %v; logs:\n%s", warned, c.wantErr != nil, logs.String())
			}
		})
	}
}

// Design D9, D11: a never-loaded schema (42P01 on the stamp) and a release
// with no root give an empty list and build nothing.
func TestAdvisoryCacheNeverLoaded(t *testing.T) {
	for name, drv := range map[string]*fakeDriver{
		"schema":  {stampErr: &pgconn.PgError{Code: "42P01", Message: `relation "roots" does not exist`}},
		"release": {stamps: map[string]time.Time{}},
	} {
		s := fakeStore(drv)
		got, err := s.Advisories(context.Background(), "redhat", "9")
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("%s never loaded: %#v, %v; want an empty list", name, got, err)
		}
		if n := drv.builds.Load(); n != 0 {
			t.Errorf("%s never loaded: %d builds, want none", name, n)
		}
		if s.advisories.len() != 0 {
			t.Errorf("%s never loaded: %d cached entries, want none", name, s.advisories.len())
		}
	}
}

// Design D9: alpine names no advisories (upstream answers nil): an empty
// list. An unconfigured release is a NotConfiguredError, read nowhere.
func TestAdvisoriesEdges(t *testing.T) {
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	drv := &fakeDriver{stamps: map[string]time.Time{"alpine/3.24": t1}}
	s := fakeStore(drv)
	got, err := s.Advisories(context.Background(), "alpine", "3.24")
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("alpine = %#v, %v; want an empty list", got, err)
	}
	var nc *NotConfiguredError
	if _, err := s.Advisories(context.Background(), "debian", "11"); !errors.As(err, &nc) {
		t.Errorf("debian/11 err = %v, want NotConfiguredError", err)
	}
}

// Design D9: at most 64 releases' lists are kept; the least recently used
// goes first.
func TestAdvisoryCacheLRU(t *testing.T) {
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	drv := &fakeDriver{stamps: map[string]time.Time{}, advisories: map[string]map[string][]string{}}
	cfg := defaultOVAL
	cfg.SUSE.SUSEEnterpriseServer = []string{"15"}
	for i := range advisoryListsMax + 1 {
		rel := fmt.Sprintf("15.%d", i)
		drv.stamps[ovalconfig.SUSEEnterpriseServer+"/"+rel] = t1
	}
	s := newStore(secretDSN, cfg, slog.New(slog.DiscardHandler), func(string) (ovaldb.DB, error) { return drv, nil })
	ctx := context.Background()
	for i := range advisoryListsMax + 1 {
		if _, err := s.Advisories(ctx, "suse-enterprise-server", fmt.Sprintf("15.%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if n := s.advisories.len(); n != advisoryListsMax {
		t.Errorf("%d cached lists, want %d", n, advisoryListsMax)
	}
	before := drv.builds.Load()
	if _, err := s.Advisories(ctx, "suse-enterprise-server", "15.0"); err != nil { // evicted first
		t.Fatal(err)
	}
	if _, err := s.Advisories(ctx, "suse-enterprise-server", fmt.Sprintf("15.%d", advisoryListsMax)); err != nil { // still cached
		t.Fatal(err)
	}
	if n := drv.builds.Load() - before; n != 1 {
		t.Errorf("%d rebuilds, want 1 (the evicted 15.0 only)", n)
	}
}

// Design D13, owner decision O10: a list's live size is estimated from its
// entries (40 bytes per advisory, a 16-byte header per string, plus the
// strings' bytes), and the cache's total follows builds, rebuilds and
// evictions.
func TestAdvisoryListBytes(t *testing.T) {
	list := []OvalAdvisoryCves{
		{AdvisoryID: "DSA-6182", CveIDs: []string{"CVE-2006-10002", "CVE-2006-10003"}},
		{AdvisoryID: "USN-8174-1", CveIDs: []string{}},
	}
	// 2 advisories x 40 (their ID's string header included), 2 CVE ID
	// string headers x 16, and the bytes 8 + 14 + 14 + 10.
	if got, want := advisoryListBytes(list), 2*40+2*16+8+14+14+10; got != want {
		t.Errorf("advisoryListBytes = %d, want %d", got, want)
	}
	if got := advisoryListBytes(nil); got != 0 {
		t.Errorf("advisoryListBytes(nil) = %d, want 0", got)
	}

	c := newAdvisoryCache(slog.New(slog.DiscardHandler))
	t1 := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	c.keep("a", t1, list)
	c.keep("b", t1, list[:1])
	if got, want := c.bytes(), advisoryListBytes(list)+advisoryListBytes(list[:1]); got != want {
		t.Errorf("after two builds: %d bytes, want %d", got, want)
	}
	c.keep("a", t1.Add(time.Hour), list[1:]) // a rebuild replaces
	if got, want := c.bytes(), advisoryListBytes(list[1:])+advisoryListBytes(list[:1]); got != want {
		t.Errorf("after a rebuild: %d bytes, want %d", got, want)
	}
	for i := range advisoryListsMax {
		c.keep(fmt.Sprintf("k%d", i), t1, nil) // evicts a and b
	}
	if got := c.bytes(); got != 0 {
		t.Errorf("after evicting every sized list: %d bytes, want 0", got)
	}
}
