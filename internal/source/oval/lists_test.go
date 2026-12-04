package oval

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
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

// countingBuild returns a build giving list, and counts its calls in n.
func countingBuild(n *int, list []OvalAdvisoryCves) func(context.Context) ([]OvalAdvisoryCves, error) {
	return func(context.Context) ([]OvalAdvisoryCves, error) {
		*n++
		return list, nil
	}
}

// Design D9, spec section 5 "List caches": a cached list is kept while its
// release's generation holds; another generation rebuilds that key only.
func TestAdvisoryCacheStamp(t *testing.T) {
	c := newAdvisoryCache(slog.New(slog.DiscardHandler))
	ctx := context.Background()
	rh := []OvalAdvisoryCves{{AdvisoryID: "RHSA-2022:1728", CveIDs: []string{"CVE-2022-21426"}}}
	ol := []OvalAdvisoryCves{{AdvisoryID: "ELSA-2025-7043", CveIDs: []string{"CVE-2024-28047"}}}
	const g1, g2 = "20261126T090000Z-aaaaaaaa.sqlite", "20261126T100000Z-bbbbbbbb.sqlite"
	builds := 0
	get := func(key, gen string, list []OvalAdvisoryCves) []OvalAdvisoryCves {
		t.Helper()
		got, err := c.get(ctx, key, gen, countingBuild(&builds, list))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	for range 2 {
		get("redhat-9/9", g1, rh)
		get("oracle-9/9", g1, ol)
	}
	if builds != 2 {
		t.Fatalf("%d builds for two keys read twice, want 2", builds)
	}
	fresh := []OvalAdvisoryCves{{AdvisoryID: "RHSA-2026:0001", CveIDs: []string{"CVE-2026-0001"}}}
	if got := get("redhat-9/9", g2, fresh); !reflect.DeepEqual(got, fresh) {
		t.Errorf("after a publish: %+v, want the new list (scenario \"Cache follows a reload\")", got)
	}
	get("oracle-9/9", g1, ol)
	if builds != 3 {
		t.Errorf("%d builds after one release's generation changed, want 3 (that key only)", builds)
	}
	if n := c.len(); n != 2 {
		t.Errorf("%d cached lists, want 2 (one per key)", n)
	}
}

// A failed build keeps nothing: the next request builds again.
func TestAdvisoryCacheFailedBuild(t *testing.T) {
	c := newAdvisoryCache(slog.New(slog.DiscardHandler))
	boom := errors.New("boom")
	if _, err := c.get(context.Background(), "k", "g", func(context.Context) ([]OvalAdvisoryCves, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatalf("get = %v, want the build's error", err)
	}
	if n := c.len(); n != 0 {
		t.Errorf("%d cached lists after a failed build, want none", n)
	}
	builds := 0
	if _, err := c.get(context.Background(), "k", "g", countingBuild(&builds, []OvalAdvisoryCves{})); err != nil || builds != 1 {
		t.Errorf("after a failed build: %d builds, %v; want one, nil", builds, err)
	}
}

// Design D9: at most 64 releases' lists are kept; the least recently used
// goes first.
func TestAdvisoryCacheLRU(t *testing.T) {
	c := newAdvisoryCache(slog.New(slog.DiscardHandler))
	ctx := context.Background()
	builds := 0
	get := func(i int) {
		t.Helper()
		if _, err := c.get(ctx, fmt.Sprintf("suse-enterprise-server-15/15.%d", i), "g", countingBuild(&builds, []OvalAdvisoryCves{})); err != nil {
			t.Fatal(err)
		}
	}
	for i := range advisoryListsMax + 1 {
		get(i)
	}
	if n := c.len(); n != advisoryListsMax {
		t.Errorf("%d cached lists, want %d", n, advisoryListsMax)
	}
	before := builds
	get(0)                // evicted first
	get(advisoryListsMax) // still cached
	if n := builds - before; n != 1 {
		t.Errorf("%d rebuilds, want 1 (the evicted 15.0 only)", n)
	}
}

// Design D9: alpine names no advisories, so a published alpine release
// answers an empty list. An unconfigured release is a NotConfiguredError,
// read nowhere.
func TestAdvisoriesEdges(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "alpine", "3.24", storeSchemaVersion, testRoot(ovalconfig.Alpine, "3.24", "alpine", 2))
	s := testStore(t, root, defaultOVAL, nil)
	got, err := s.Advisories(context.Background(), "alpine", "3.24")
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("alpine = %#v, %v; want an empty list", got, err)
	}
	var nc *NotConfiguredError
	if _, err := s.Advisories(context.Background(), "debian", "11"); !errors.As(err, &nc) {
		t.Errorf("debian/11 err = %v, want NotConfiguredError", err)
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
	const g1, g2 = "g1", "g2"
	c.keep("a", g1, list)
	c.keep("b", g1, list[:1])
	if got, want := c.bytes(), advisoryListBytes(list)+advisoryListBytes(list[:1]); got != want {
		t.Errorf("after two builds: %d bytes, want %d", got, want)
	}
	c.keep("a", g2, list[1:]) // a rebuild replaces
	if got, want := c.bytes(), advisoryListBytes(list[1:])+advisoryListBytes(list[:1]); got != want {
		t.Errorf("after a rebuild: %d bytes, want %d", got, want)
	}
	for i := range advisoryListsMax {
		c.keep(fmt.Sprintf("k%d", i), g1, nil) // evicts a and b
	}
	if got := c.bytes(); got != 0 {
		t.Errorf("after evicting every sized list: %d bytes, want 0", got)
	}
}
