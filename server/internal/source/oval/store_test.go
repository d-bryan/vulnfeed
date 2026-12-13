package oval

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// testStore returns a store over root, closed when the test ends.
func testStore(t *testing.T, root string, cfg config.OVALSource, logger *slog.Logger) *Store {
	t.Helper()
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	s := NewStore(root, cfg, logger)
	t.Cleanup(s.Close)
	return s
}

// testRoot is a root of goval family gfam and release osVer with n
// definitions, oval:test:def:000 onwards, each titled "<title> <i>". Each
// affects pkg on two arches, names CVE-2024-<i+1>, and carries a DSA and a
// SUSE-SU reference, so debian and the SUSE families give one advisory per
// definition.
func testRoot(gfam, osVer, title string, n int) models.Root {
	r := models.Root{Family: gfam, OSVersion: osVer}
	for i := range n {
		r.Definitions = append(r.Definitions, models.Definition{
			DefinitionID: fmt.Sprintf("oval:test:def:%03d", i),
			Title:        fmt.Sprintf("%s %d", title, i),
			Advisory:     models.Advisory{Cves: []models.Cve{{CveID: fmt.Sprintf("CVE-2024-%04d", i+1)}}},
			AffectedPacks: []models.Package{
				{Name: "pkg", Version: "1.0", Arch: "x86_64"},
				{Name: "pkg", Version: "1.0", Arch: "aarch64"},
			},
			References: []models.Reference{{Source: "SUSE-SU", RefID: fmt.Sprintf("SUSE-SU-2024:%d-1", i)}},
			Debian:     &models.Debian{DSA: fmt.Sprintf("DSA-%d", 1000+i)},
		})
	}
	return r
}

// publishRoots writes roots into a new generation of family/rel's item under
// root, as LoadFile does after its checks, and publishes it with schema as
// the meta's schema version.
func publishRoots(t *testing.T, root, family, rel string, schema int, roots ...models.Root) {
	t.Helper()
	ctx := context.Background()
	item := storeItem(family, rel)
	b, err := store.NewBuild(ctx, root, Name, item)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	n, err := writeRoots(ctx, b.DB, roots, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(ctx, store.Meta{Module: Name, Item: item, SchemaVersion: schema, CodeVersion: "test", Records: n}); err != nil {
		t.Fatal(err)
	}
}

// titles lists the definitions' titles.
func titles(defs []OvalDefinition) []string {
	out := make([]string, len(defs))
	for i, d := range defs {
		out[i] = d.Title
	}
	return out
}

// wantStatus checks that every path answers code through r; for a 503 the
// body must carry today's text.
func wantStatus(t *testing.T, r Reader, code int, when string, paths ...string) {
	t.Helper()
	h := ovalHandler(t, r)
	for _, p := range paths {
		got, body := parityGet(t, h, p)
		if got != code {
			t.Errorf("%s: GET %s = %d %s, want %d", when, p, got, body, code)
			continue
		}
		if code == http.StatusServiceUnavailable && !bytes.Contains(body, []byte(`"detail":"`+ErrUnavailable.Error()+`"`)) {
			t.Errorf("%s: GET %s body %s, want the detail %q", when, p, body, ErrUnavailable)
		}
	}
}

// debianPaths are the three operations on debian/12.
var debianPaths = []string{
	"/v1/oval/debian/12/packages/pkg",
	"/v1/oval/debian/12/cves/CVE-2024-0001",
	"/v1/oval/debian/12/advisories",
}

// Spec oval-source, "Only configured releases are served" (design D8, owner
// decision O1 a), and spec section 5's overlap rule: a configured release
// names its own item; a service pack with no item of its own names its
// configured base's.
func TestResolve(t *testing.T) {
	emptied := defaultOVAL
	emptied.Fedora = nil
	overlap := defaultOVAL
	overlap.SUSE.SUSEEnterpriseServer = []string{"15", "15.6"}
	for _, tc := range []struct {
		cfg              config.OVALSource
		family, release  string
		want             target
		notConfiguredMsg string
	}{
		{defaultOVAL, "debian", "12", target{ovalconfig.Debian, "debian-12", "12"}, ""},
		{defaultOVAL, "debian", "11", target{}, `release "11" of debian is not configured; configured: 13, 12`},
		{defaultOVAL, "gentoo", "1", target{}, `"gentoo" is not an OVAL family`},
		{defaultOVAL, "ubuntu", "24.04", target{ovalconfig.Ubuntu, "ubuntu-24.04", "24.04"}, ""},
		{defaultOVAL, "amazon", "2023", target{ovalconfig.Amazon, "amazon-2023", "2023"}, ""},
		{defaultOVAL, "suse-enterprise-server", "15", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-15", "15"}, ""},
		{defaultOVAL, "suse-enterprise-server", "15.7", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-15", "15.7"}, ""},
		{defaultOVAL, "suse-enterprise-server", "12.5", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-12", "12.5"}, ""},
		{overlap, "suse-enterprise-server", "15.6", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-15.6", "15.6"}, ""},
		{overlap, "suse-enterprise-server", "15.7", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-15", "15.7"}, ""},
		{overlap, "suse-enterprise-server", "15", target{ovalconfig.SUSEEnterpriseServer, "suse-enterprise-server-15", "15"}, ""},
		{defaultOVAL, "suse-enterprise-server", "15.x", target{}, "not configured"},
		{defaultOVAL, "suse-enterprise-server", "16.1", target{}, "not configured"},
		{defaultOVAL, "opensuse-leap", "16.0", target{ovalconfig.OpenSUSELeap, "opensuse-leap-16.0", "16.0"}, ""},
		{defaultOVAL, "opensuse-leap", "16.0.1", target{}, "not configured"},
		{defaultOVAL, "opensuse-leap", "16", target{}, "not configured"},
		{defaultOVAL, "redhat", "9.1", target{}, "not configured"}, // service packs are SUSE's only
		// A release is refused before it is normalized: normalizeRelease takes the
		// first field of an Amazon release, which a blank one does not have.
		{defaultOVAL, "amazon", " ", target{}, "not configured"},
		{defaultOVAL, "amazon", "\t", target{}, "not configured"},
		{defaultOVAL, "amazon", "", target{}, "not configured"},
		{defaultOVAL, "debian", " ", target{}, "not configured"},
		{defaultOVAL, "amazon", "1.2.3.4.5", target{}, "not configured"},
		{defaultOVAL, "suse-enterprise-server", "1.2.3.4.5", target{}, "not configured"},
		{defaultOVAL, "amazon", strings.Repeat("9", 300), target{}, "not configured"},
		{defaultOVAL, "suse-enterprise-server", strings.Repeat("9", 300), target{}, "not configured"},
		{defaultOVAL, "suse-enterprise-server", "15." + strings.Repeat("9.", 150), target{}, "not configured"},
		{emptied, "fedora", "45", target{}, "fedora has no configured release"},
		{defaultOVAL, "suse.linux.enterprise.server", "15", target{}, "is not an OVAL family"}, // goval's name is not ours
	} {
		s := testStore(t, t.TempDir(), tc.cfg, nil)
		got, err := s.resolve(tc.family, tc.release)
		if tc.notConfiguredMsg == "" {
			if err != nil || got != tc.want {
				t.Errorf("resolve(%s, %s) = %+v, %v; want %+v", tc.family, tc.release, got, err, tc.want)
			}
			continue
		}
		var nc *NotConfiguredError
		if !errors.As(err, &nc) || !strings.Contains(err.Error(), tc.notConfiguredMsg) {
			t.Errorf("resolve(%s, %s) error = %v, want NotConfiguredError containing %q", tc.family, tc.release, err, tc.notConfiguredMsg)
		}
	}
}

// Spec section 5, "No CURRENT": before the first publish, with storage.dir
// empty or not created yet, every operation answers today's empty body and
// the store is ready. Nothing is cached for an unpublished release.
func TestStoreNotPublished(t *testing.T) {
	want := map[string]string{
		debianPaths[0]: `{"items":[]}`,
		debianPaths[1]: `{"definitions":[]}`,
		debianPaths[2]: `{"items":[]}`,
	}
	for name, root := range map[string]func(t *testing.T) string{
		"empty storage.dir":   func(t *testing.T) string { return t.TempDir() },
		"missing storage.dir": func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent") },
	} {
		t.Run(name, func(t *testing.T) {
			dir := root(t)
			s := testStore(t, dir, defaultOVAL, nil)
			h := ovalHandler(t, s)
			for _, p := range debianPaths {
				if code, body := parityGet(t, h, p); code != http.StatusOK || string(body) != want[p] {
					t.Errorf("GET %s = %d %s, want 200 %s", p, code, body, want[p])
				}
			}
			if err := s.Ready(t.Context()); err != nil {
				t.Errorf("Ready = %v, want nil", err)
			}
			if n := s.advisories.len(); n != 0 {
				t.Errorf("%d cached advisory lists, want none", n)
			}
			if _, err := os.Stat(filepath.Join(dir, Name)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("serve created %s: %v", filepath.Join(dir, Name), err)
			}
		})
	}
}

// Review focus 3 (spec section 5, "Schema version not this binary's"): a
// generation of another schema version answers 503 with today's text, for
// its own item only, and /readyz is told why.
func TestStoreSchemaMismatch(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion+1, testRoot(ovalconfig.Debian, "12", "debian", 2))
	publishRoots(t, root, "alpine", "3.24", storeSchemaVersion, testRoot(ovalconfig.Alpine, "3.24", "alpine", 2))
	var logs bytes.Buffer
	s := testStore(t, root, defaultOVAL, slog.New(slog.NewJSONHandler(&logs, nil)))
	wantStatus(t, s, http.StatusServiceUnavailable, "schema version 2", debianPaths...)
	wantStatus(t, s, http.StatusOK, "another item", "/v1/oval/alpine/3.24/packages/pkg",
		"/v1/oval/alpine/3.24/cves/CVE-2024-0001", "/v1/oval/alpine/3.24/advisories")
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || !strings.Contains(logs.String(), "data schema version 2") {
		t.Errorf("logs lack an ERROR line naming the schema version:\n%s", logs.String())
	}
	var se *store.SchemaError
	if err := s.Ready(t.Context()); !errors.As(err, &se) || se.Have != storeSchemaVersion+1 || se.Want != storeSchemaVersion {
		t.Errorf("Ready = %v, want *store.SchemaError have %d, want %d", err, storeSchemaVersion+1, storeSchemaVersion)
	}
}

// Spec section 5: CURRENT names a generation deleted or damaged by hand.
// Reads answer 503 and the store keeps running; the next publish recovers it
// with no restart.
func TestStoreMissingGeneration(t *testing.T) {
	for name, damage := range map[string]func(t *testing.T, path string){
		"deleted": func(t *testing.T, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		},
		"corrupt": func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte("not a database"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "debian", 2))
			damage(t, filepath.Join(store.ItemDir(root, Name, storeItem("debian", "12")), generation(t, root, "debian", "12")))

			s := testStore(t, root, defaultOVAL, nil)
			wantStatus(t, s, http.StatusServiceUnavailable, "generation "+name, debianPaths...)
			if err := s.Ready(t.Context()); err == nil {
				t.Error("Ready = nil with the generation " + name + ", want an error")
			}

			publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "debian", 2))
			wantStatus(t, s, http.StatusOK, "after the next publish", debianPaths...)
			if err := s.Ready(t.Context()); err != nil {
				t.Errorf("Ready after the next publish = %v, want nil", err)
			}
		})
	}
}

// A request whose client left answers 499, not the 503 of data that cannot
// be read.
func TestStoreCancelledRequest(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "debian", 2))
	s := testStore(t, root, defaultOVAL, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, read := range []func() error{
		func() error {
			_, err := s.PackagePage(ctx, "debian", "12", "pkg", "", "", api.ObjectPageSize)
			return err
		},
		func() error { _, err := s.ByCve(ctx, "debian", "12", "CVE-2024-0001", ""); return err },
		func() error { _, err := s.Advisories(ctx, "debian", "12"); return err },
	} {
		if err := read(); !errors.Is(err, context.Canceled) || errors.Is(err, ErrUnavailable) {
			t.Errorf("read with the client gone = %v, want context.Canceled", err)
		}
	}
}

// Review focus 1 (spec section 5, "Overlapping OVAL releases"): with SLES 15
// and 15.6 both configured, 15.6 answers from its own item only, empty
// until that item is loaded, while 15.7 and 15 answer from item 15.
func TestOverlappingServicePackItem(t *testing.T) {
	cfg := config.OVALSource{SUSE: config.OVALSUSE{SUSEEnterpriseServer: []string{"15", "15.6"}}}
	sles := ovalconfig.SUSEEnterpriseServer
	root := t.TempDir()
	publishRoots(t, root, "suse-enterprise-server", "15", storeSchemaVersion,
		testRoot(sles, "15", "base", 2), testRoot(sles, "15.6", "base", 2), testRoot(sles, "15.7", "base", 2))
	s := testStore(t, root, cfg, nil)
	ctx := t.Context()

	read := func(rel string) (pkg, cve []string, advisories int) {
		t.Helper()
		page, err := s.PackagePage(ctx, "suse-enterprise-server", rel, "pkg", "", "", api.ObjectPageSize)
		if err != nil {
			t.Fatal(err)
		}
		defs, err := s.ByCve(ctx, "suse-enterprise-server", rel, "CVE-2024-0001", "")
		if err != nil {
			t.Fatal(err)
		}
		adv, err := s.Advisories(ctx, "suse-enterprise-server", rel)
		if err != nil {
			t.Fatal(err)
		}
		return titles(page.Items), titles(defs), len(adv)
	}
	check := func(rel string, wantPkg, wantCve []string, wantAdv int, when string) {
		t.Helper()
		pkg, cve, adv := read(rel)
		if !slices.Equal(pkg, wantPkg) || !slices.Equal(cve, wantCve) || adv != wantAdv {
			t.Errorf("%s: %s = packages %v, CVE %v, %d advisories; want %v, %v, %d", when, rel, pkg, cve, adv, wantPkg, wantCve, wantAdv)
		}
	}
	base := []string{"base 0", "base 1"}
	check("15.6", []string{}, []string{}, 0, "item 15.6 not loaded")
	check("15.7", base, base[:1], 2, "item 15.6 not loaded")
	check("15", base, base[:1], 2, "item 15.6 not loaded")

	publishRoots(t, root, "suse-enterprise-server", "15.6", storeSchemaVersion, testRoot(sles, "15.6", "retitled", 3))
	retitled := []string{"retitled 0", "retitled 1", "retitled 2"}
	check("15.6", retitled, retitled[:1], 3, "item 15.6 loaded")
	check("15.7", base, base[:1], 2, "item 15.6 loaded")
}

// The package table holds one row per arch, so a read without an arch must
// still give each definition once.
func TestPackagePageDistinctAcrossArches(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "amazon", "2023", storeSchemaVersion, testRoot(ovalconfig.Amazon, "2023", "amzn", 3))
	s := testStore(t, root, defaultOVAL, nil)
	for _, arch := range []string{"", "x86_64"} {
		page, err := s.PackagePage(t.Context(), "amazon", "2023", "pkg", arch, "", api.ObjectPageSize)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := titles(page.Items), []string{"amzn 0", "amzn 1", "amzn 2"}; !slices.Equal(got, want) {
			t.Errorf("arch %q: titles %v, want %v", arch, got, want)
		}
		for _, d := range page.Items {
			if arch != "" && (len(d.AffectedPackages) != 1 || d.AffectedPackages[0].Arch != arch) {
				t.Errorf("arch %q: %s packages %+v, want the %s one only", arch, d.DefinitionID, d.AffectedPackages, arch)
			}
			if arch == "" && len(d.AffectedPackages) != 2 {
				t.Errorf("no arch: %s packages %+v, want both", d.DefinitionID, d.AffectedPackages)
			}
		}
	}
	// Paging walks each definition once too.
	var walked []string
	cursor := ""
	for {
		page, err := s.PackagePage(t.Context(), "amazon", "2023", "pkg", "", cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		walked = append(walked, titles(page.Items)...)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if want := []string{"amzn 0", "amzn 1", "amzn 2"}; !slices.Equal(walked, want) {
		t.Errorf("page walk %v, want %v", walked, want)
	}
}

// fix-oval-read-consistency D1, now spec section 5's "one handle per
// request": a publish between a request's ID read and its definition reads
// is wholly outside that request; the next request sees it whole.
func TestPackagePageDuringRepublish(t *testing.T) {
	testDuringRepublish(t, func(s *Store) ([]OvalDefinition, error) {
		page, err := s.PackagePage(t.Context(), "debian", "12", "pkg", "", "", api.ObjectPageSize)
		return page.Items, err
	})
}

// The same for the CVE lookup.
func TestCveLookupDuringRepublish(t *testing.T) {
	testDuringRepublish(t, func(s *Store) ([]OvalDefinition, error) {
		return s.ByCve(t.Context(), "debian", "12", "CVE-2024-0001", "")
	})
}

func testDuringRepublish(t *testing.T, read func(*Store) ([]OvalDefinition, error)) {
	t.Helper()
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "first", 3))
	s := testStore(t, root, defaultOVAL, nil)
	published := 0
	s.betweenReads = func() {
		if published == 0 {
			publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "second", 3))
		}
		published++
	}
	defs, err := read(s)
	if err != nil {
		t.Fatal(err)
	}
	if published != 1 || len(defs) == 0 {
		t.Fatalf("betweenReads ran %d times, %d definitions; want once, some", published, len(defs))
	}
	for _, d := range defs {
		if !strings.HasPrefix(d.Title, "first ") {
			t.Errorf("during the publish: %s titled %q, want the first generation's", d.DefinitionID, d.Title)
		}
	}
	defs, err = read(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range defs {
		if !strings.HasPrefix(d.Title, "second ") {
			t.Errorf("after the publish: %s titled %q, want the second generation's", d.DefinitionID, d.Title)
		}
	}
}

// Spec section 5, "List caches": a cached list belongs to its generation. A
// publish replaces the release's one entry with the new generation's list.
func TestAdvisoryCacheFollowsGeneration(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "g1", 3))
	s := testStore(t, root, defaultOVAL, nil)
	ids := func() []string {
		t.Helper()
		list, err := s.Advisories(t.Context(), "debian", "12")
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, a := range list {
			out = append(out, a.AdvisoryID+" "+strings.Join(a.CveIDs, ","))
		}
		return out
	}
	g1 := []string{"DSA-1000 CVE-2024-0001", "DSA-1001 CVE-2024-0002", "DSA-1002 CVE-2024-0003"}
	if got := ids(); !slices.Equal(got, g1) {
		t.Fatalf("g1 advisories %v, want %v", got, g1)
	}
	if got := ids(); !slices.Equal(got, g1) || s.advisories.len() != 1 {
		t.Fatalf("g1 again: %v with %d cached lists, want %v and 1", got, s.advisories.len(), g1)
	}

	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "g2", 2))
	if got := ids(); !slices.Equal(got, g1[:2]) {
		t.Errorf("after publishing g2: %v, want %v", got, g1[:2])
	}
	if n := s.advisories.len(); n != 1 {
		t.Errorf("%d cached lists, want 1 (g2's replaced g1's)", n)
	}
}

// Spec section 5: readers never see a torn generation and never fail while
// generations publish. Run with -race.
func TestStoreConcurrentReads(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "g0", 3))
	s := testStore(t, root, defaultOVAL, nil)
	ctx := t.Context()
	deadline := time.Now().Add(2 * time.Second)

	// oneGeneration fails a read whose titles mix generations.
	oneGeneration := func(defs []OvalDefinition) error {
		var gen string
		for _, d := range defs {
			g, _, _ := strings.Cut(d.Title, " ")
			if gen != "" && g != gen {
				return fmt.Errorf("titles of two generations: %v", titles(defs))
			}
			gen = g
		}
		return nil
	}
	errs := make(chan error, 16)
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for time.Now().Before(deadline) {
				page, err := s.PackagePage(ctx, "debian", "12", "pkg", "", "", api.ObjectPageSize)
				if err == nil {
					err = oneGeneration(page.Items)
				}
				if err == nil {
					var defs []OvalDefinition
					defs, err = s.ByCve(ctx, "debian", "12", "CVE-2024-0001", "")
					if err == nil && len(defs) != 1 {
						err = fmt.Errorf("ByCve gave %d definitions, want 1", len(defs))
					}
				}
				if err == nil {
					var list []OvalAdvisoryCves
					list, err = s.Advisories(ctx, "debian", "12")
					if err == nil && len(list) != 3 {
						err = fmt.Errorf("Advisories gave %d, want 3", len(list))
					}
				}
				if err != nil {
					errs <- err
					return
				}
			}
		})
	}
	for i := 1; i <= 10; i++ {
		publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", fmt.Sprintf("g%d", i), 3))
		time.Sleep(150 * time.Millisecond)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// goval applies ?arch only to amazon, oracle and fedora (GetByPackName,
// GetByCveID): for any other family an arch none of the packages carries
// changes nothing, on either read.
func TestNonArchFamilyIgnoresArch(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "deb", 3))
	s := testStore(t, root, defaultOVAL, nil)
	ctx := t.Context()
	for _, limit := range []int{1, api.ObjectPageSize} {
		want, err := s.PackagePage(ctx, "debian", "12", "pkg", "", "", limit)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.PackagePage(ctx, "debian", "12", "pkg", "s390x", "", limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(want.Items) == 0 || mustJSON(t, got) != mustJSON(t, want) {
			t.Errorf("PackagePage limit %d with arch s390x = %s, want the answer without arch %s", limit, mustJSON(t, got), mustJSON(t, want))
		}
	}
	want, err := s.ByCve(ctx, "debian", "12", "CVE-2024-0001", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.ByCve(ctx, "debian", "12", "CVE-2024-0001", "s390x")
	if err != nil {
		t.Fatal(err)
	}
	if len(want) == 0 || mustJSON(t, got) != mustJSON(t, want) {
		t.Errorf("ByCve with arch s390x = %s, want the answer without arch %s", mustJSON(t, got), mustJSON(t, want))
	}
}

// Every definition maps through applyReadRules: Debian's field only for
// Debian, as GetByPackName preloads it.
func TestReadRulesApplied(t *testing.T) {
	root := t.TempDir()
	publishRoots(t, root, "debian", "12", storeSchemaVersion, testRoot(ovalconfig.Debian, "12", "deb", 1))
	publishRoots(t, root, "ubuntu", "24.04", storeSchemaVersion, testRoot(ovalconfig.Ubuntu, "24.04", "ubu", 1))
	s := testStore(t, root, defaultOVAL, nil)
	deb, err := s.ByCve(t.Context(), "debian", "12", "CVE-2024-0001", "")
	if err != nil || len(deb) != 1 || deb[0].Debian == nil || deb[0].Debian.Dsa != "DSA-1000" {
		t.Errorf("debian ByCve = %s, %v; want one definition with DSA-1000", mustJSON(t, deb), err)
	}
	ubu, err := s.ByCve(t.Context(), "ubuntu", "24.04", "CVE-2024-0001", "")
	if err != nil || len(ubu) != 1 || ubu[0].Debian != nil {
		t.Errorf("ubuntu ByCve = %s, %v; want one definition with no debian field", mustJSON(t, ubu), err)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// defKeyOrder keeps the PostgreSQL order's cursor rules: a cursor key is a
// non-empty definitionId, in byte order.
func TestDefKeyOrder(t *testing.T) {
	ids := []string{"oval:a", "oval:b", "oval:c"}
	page, err := api.Paginate(ids, defKeyOrder, "", 2)
	if err != nil || !slices.Equal(page.Items, ids[:2]) || page.NextCursor == "" {
		t.Fatalf("first page = %+v, %v", page, err)
	}
	page, err = api.Paginate(ids, defKeyOrder, page.NextCursor, 2)
	if err != nil || !slices.Equal(page.Items, ids[2:]) || page.NextCursor != "" {
		t.Errorf("second page = %+v, %v", page, err)
	}
	if defKeyOrder.Valid("") || !defKeyOrder.Valid("x") || defKeyOrder.Compare("a", "b") >= 0 {
		t.Error("defKeyOrder's Valid or Compare differ from the PostgreSQL order's")
	}
}
