package cve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// newTestStore returns a store over root with the given switches, closed
// when t ends.
func newTestStore(t *testing.T, root string, feeds config.CVESource) *Store {
	t.Helper()
	s := NewStore(root, feeds, slogDiscard())
	t.Cleanup(s.Close)
	return s
}

// loggedStore is newTestStore with its log lines in a buffer.
func loggedStore(t *testing.T, root string, feeds config.CVESource) (*Store, *syncBuffer) {
	t.Helper()
	logs := &syncBuffer{}
	s := NewStore(root, feeds, slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(s.Close)
	return s, logs
}

// publishParity publishes the parity fixtures of each feed into root.
func publishParity(t *testing.T, root string, feeds ...string) {
	t.Helper()
	for _, f := range feeds {
		publishFeed(t, root, f, nil)
	}
}

// publishSchema publishes an empty generation of feed that records schema
// as its schema version, as a build of another vulnfeed would.
func publishSchema(t *testing.T, root, feed string, schema int) {
	t.Helper()
	b, err := store.NewBuild(t.Context(), root, Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: Name, Item: storeItem(feed), SchemaVersion: schema}); err != nil {
		t.Fatal(err)
	}
}

// pickFirst is a CpePage pick of the first page of 25.
func pickFirst(ids []string) (api.Page[string], error) {
	return api.Paginate(ids, cveOrder, "", api.ObjectPageSize)
}

// panOS is a CPE every scenario that loads paloalto matches.
const panOS = "cpe:/o:paloaltonetworks:pan-os"

// operations runs the six store operations and returns their errors.
func operations(ctx context.Context, s *Store) []error {
	_, _, err1 := s.Get(ctx, "CVE-2024-3400")
	_, err2 := s.Batch(ctx, []string{"CVE-2024-3400", "CVE-2024-20353"})
	_, err3 := s.ListIDs(ctx, "")
	_, err4 := s.ListIDs(ctx, panOS)
	_, err5 := s.CpePage(ctx, panOS, pickFirst)
	_, err6 := s.ListAdvisories(ctx, FeedPaloAlto)
	return []error{err1, err2, err3, err4, err5, err6}
}

// Readers exist for the enabled feeds only, in feed order: a disabled feed
// is never read (BR-002).
func TestEnabledFeeds(t *testing.T) {
	for _, tc := range []struct {
		cfg  config.CVESource
		want []string
	}{
		{parityAll, parityFeedOrder},
		{defaultCVE, []string{FeedNVD, FeedVulnCheck, FeedEUVD, FeedCisco, FeedPaloAlto, FeedMitre, FeedFortinet}},
		{config.CVESource{JVN: true, Cisco: true, NVD: true}, []string{FeedNVD, FeedCisco, FeedJVN}},
		{config.CVESource{}, nil},
	} {
		s := newTestStore(t, t.TempDir(), tc.cfg)
		if !slices.Equal(s.feeds, tc.want) || len(s.readers) != len(tc.want) {
			t.Errorf("NewStore(%+v): feeds %v with %d readers, want %v", tc.cfg, s.feeds, len(s.readers), tc.want)
		}
	}
}

// treeState lists every path under root with its size and modification
// time; an absent root lists nothing.
func treeState(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == root {
			return filepath.SkipDir
		}
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s %d %s", p, info.Size(), info.ModTime().Format(time.RFC3339Nano)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Spec cve-source, "CVE endpoints before the first load": with nothing
// published, the operations answer as never loaded, with the bodies the
// PostgreSQL path gave (the parity goldens: items [] for the lists, cves
// null for a batch), serve is ready, and nothing is created under
// storage.dir.
func TestStoreNeverLoaded(t *testing.T) {
	for name, root := range map[string]string{
		"empty storage.dir":   t.TempDir(),
		"missing storage.dir": filepath.Join(t.TempDir(), "absent"),
	} {
		t.Run(name, func(t *testing.T) {
			before := treeState(t, root)
			s := newTestStore(t, root, parityAll)
			ctx := t.Context()
			if _, found, err := s.Get(ctx, "CVE-2024-3400"); err != nil || found {
				t.Errorf("Get = found %v, %v; want not found", found, err)
			}
			if got, err := s.Batch(ctx, []string{"CVE-2024-3400"}); err != nil || got != nil {
				t.Errorf("Batch = %v, %v; want nil", got, err)
			}
			for _, cpe := range []string{"", panOS} {
				if got, err := s.ListIDs(ctx, cpe); err != nil || got == nil || len(got) != 0 {
					t.Errorf("ListIDs(%q) = %#v, %v; want an empty list", cpe, got, err)
				}
			}
			if got, err := s.ListAdvisories(ctx, FeedCisco); err != nil || got == nil || len(got) != 0 {
				t.Errorf("ListAdvisories(cisco) = %#v, %v; want an empty list", got, err)
			}
			if p, err := s.CpePage(ctx, panOS, pickFirst); err != nil || p.Items == nil || len(p.Items) != 0 || p.NextCursor != "" {
				t.Errorf("CpePage = %#v, %v; want an empty page", p, err)
			}
			if err := s.Ready(ctx); err != nil {
				t.Errorf("Ready = %v, want nil", err)
			}
			h := cveHandler(t, s)
			for line, want := range map[string]string{
				"GET /v1/cves/ids": `{"items":[]}`,
				"GET /v1/cves/by-cpe?cpe=" + url.QueryEscape(panOS): `{"items":[]}`,
				"GET /v1/cves/advisories/cisco":                     `{"items":[]}`,
				`POST /v1/cves/batch {"cveIds":["CVE-2024-3400"]}`:  `{"cves":null}`,
			} {
				if status, body := parityDo(t, h, line); status != http.StatusOK || string(body) != want {
					t.Errorf("%s = %d %s, want 200 %s", line, status, body, want)
				}
			}
			if status, _ := parityDo(t, h, "GET /v1/cves/CVE-2024-3400"); status != http.StatusNotFound {
				t.Errorf("getCve = %d, want 404", status)
			}
			if after := treeState(t, root); !slices.Equal(before, after) {
				t.Errorf("storage.dir changed: before %v, after %v", before, after)
			}
		})
	}
}

// Review focus 2: a disabled feed's file is never opened, so a bad one
// changes nothing, and its records never show (BR-002).
func TestStoreDisabledFeedNotRead(t *testing.T) {
	root := t.TempDir()
	publishSchema(t, root, FeedNVD, storeSchemaVersion+1)
	publishParity(t, root, FeedCisco, FeedPaloAlto)
	feeds := parityAll
	feeds.NVD = false
	s := newTestStore(t, root, feeds)
	for i, err := range operations(t.Context(), s) {
		if err != nil {
			t.Errorf("operation %d: %v", i, err)
		}
	}
	h := cveHandler(t, s)
	for _, line := range []string{
		"GET /v1/cves/CVE-2024-3400", "GET /v1/cves/ids", "GET /v1/cves/by-cpe?cpe=" + url.QueryEscape(panOS),
		"GET /v1/cves/advisories/cisco", `POST /v1/cves/batch {"cveIds":["CVE-2024-3400"]}`,
	} {
		if status, body := parityDo(t, h, line); status != http.StatusOK {
			t.Errorf("%s = %d %s, want 200", line, status, body)
		}
	}
	d, found, err := s.Get(t.Context(), "CVE-2024-3400")
	if err != nil || !found || d.Nvd != nil || d.Paloalto == nil {
		t.Errorf("Get = nvd %v, paloalto %v, found %v, %v; want paloalto's records only", d.Nvd, d.Paloalto, found, err)
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Errorf("Ready = %v, want nil", err)
	}
}

// Review focus 2: one enabled feed's generation has another schema version
// while the others are fine. Every operation answers 503 with the fixed
// text, Ready reports the *store.SchemaError, and the Reader keeps the
// failure instead of opening the file again on every request.
func TestStoreSchemaMismatch(t *testing.T) {
	root := t.TempDir()
	publishSchema(t, root, FeedCisco, storeSchemaVersion+1)
	publishParity(t, root, FeedPaloAlto, FeedFortinet)
	s, logs := loggedStore(t, root, parityAll)

	var first *store.SchemaError
	for i := range 10 {
		for j, err := range operations(t.Context(), s) {
			var se *store.SchemaError
			if !errors.Is(err, ErrUnavailable) || !errors.As(err, &se) {
				t.Fatalf("request %d, operation %d: err = %v, want ErrUnavailable wrapping a *store.SchemaError", i, j, err)
			}
			if first == nil {
				first = se
			}
			if se != first {
				t.Errorf("request %d: a new *store.SchemaError %p, want the Reader's remembered %p (the file was opened again)", i, se, first)
			}
		}
	}
	var se *store.SchemaError
	if err := s.Ready(t.Context()); !errors.As(err, &se) || se.Item != FeedCisco {
		t.Errorf("Ready = %v, want cisco's *store.SchemaError", err)
	}
	if n := strings.Count(logs.String(), "the cve data cannot be read; CVE requests answer 503 until the next ingest cve"); n != 60 {
		t.Errorf("logged the read failure %d times for 60 failed operations, want once each", n)
	}
	if !strings.Contains(logs.String(), `"feed":"cisco"`) {
		t.Errorf("the failure log does not name the feed:\n%s", logs.String())
	}

	h := cveHandler(t, s)
	for _, line := range []string{
		"GET /v1/cves/CVE-2024-3400", "GET /v1/cves/ids", "GET /v1/cves/ids?cpe=" + url.QueryEscape(panOS),
		"GET /v1/cves/by-cpe?cpe=" + url.QueryEscape(panOS), "GET /v1/cves/advisories/paloalto",
		`POST /v1/cves/batch {"cveIds":["CVE-2024-3400"]}`,
	} {
		status, body := parityDo(t, h, line)
		if status != http.StatusServiceUnavailable || !strings.Contains(string(body), `"detail":"the CVE database is unavailable"`) {
			t.Errorf("%s = %d %s, want 503 with the fixed text", line, status, body)
		}
		for _, leak := range []string{root, ".sqlite"} {
			if strings.Contains(string(body), leak) {
				t.Errorf("%s: body names %q: %s", line, leak, body)
			}
		}
	}
}

// A generation deleted by hand answers 503 until the next publish, which
// is then read.
func TestStoreMissingGeneration(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedPaloAlto)
	if err := os.Remove(filepath.Join(store.ItemDir(root, Name, storeItem(FeedPaloAlto)), currentGeneration(t, root, FeedPaloAlto))); err != nil {
		t.Fatal(err)
	}
	s := newTestStore(t, root, parityAll)
	h := cveHandler(t, s)
	if status, body := parityDo(t, h, "GET /v1/cves/CVE-2024-3400"); status != http.StatusServiceUnavailable {
		t.Fatalf("getCve with paloalto's generation gone = %d %s, want 503", status, body)
	}
	if err := s.Ready(t.Context()); err == nil {
		t.Error("Ready = nil with paloalto's generation gone")
	}

	publishFeed(t, root, FeedPaloAlto, []any{markedPaloalto("CVE-2024-3400", 7)})
	status, body := parityDo(t, h, "GET /v1/cves/CVE-2024-3400")
	if status != http.StatusOK || !strings.Contains(string(body), `"title":"g7"`) {
		t.Errorf("getCve after a new publish = %d %s, want 200 with the new record", status, body)
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Errorf("Ready after a new publish = %v", err)
	}
}

// builds counts the list-cache build log lines for entry.
func builds(logs *syncBuffer, entry string) int {
	return strings.Count(logs.String(), `"entry":"`+entry+`"`)
}

// syncBuffer is a log sink safe for concurrent writes.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// fortinetRecord is a Fortinet advisory of cveID.
func fortinetRecord(cveID string) models.Fortinet {
	return models.Fortinet{AdvisoryID: "FG-IR-" + cveID, CveID: cveID, Title: "Fortinet " + cveID}
}

// Spec section 5, "List caches": the lists are stamped by the generations
// they read, so a republish is seen on the next request and each list is
// built once per generation tuple.
func TestListsFollowGeneration(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedPaloAlto, []any{markedPaloalto("CVE-2024-3400", 1)})
	publishFeed(t, root, FeedFortinet, []any{fortinetRecord("CVE-2024-21762")})
	s, logs := loggedStore(t, root, parityAll)

	ids, err := s.ListIDs(t.Context(), "")
	if want := []string{"CVE-2024-3400", "CVE-2024-21762"}; err != nil || !slices.Equal(ids, want) {
		t.Fatalf("ListIDs = %v, %v; want %v", ids, err, want)
	}
	if _, err := s.ListIDs(t.Context(), ""); err != nil || builds(logs, idsKey) != 1 {
		t.Fatalf("two ListIDs on one generation built the IDs %d times (err %v), want 1", builds(logs, idsKey), err)
	}

	publishFeed(t, root, FeedFortinet, []any{fortinetRecord("CVE-2024-21762"), fortinetRecord("CVE-2025-0001")})
	ids, err = s.ListIDs(t.Context(), "")
	if err != nil || !slices.Contains(ids, "CVE-2025-0001") {
		t.Errorf("ListIDs after the republish = %v, %v; want CVE-2025-0001", ids, err)
	}
	if n := builds(logs, idsKey); n != 2 {
		t.Errorf("the IDs were built %d times after the republish, want 2", n)
	}
	if _, err := s.ListIDs(t.Context(), ""); err != nil || builds(logs, idsKey) != 2 {
		t.Errorf("a third ListIDs built the IDs again (%d builds, err %v)", builds(logs, idsKey), err)
	}
}

// Phase 3 final review, finding 1 (ruling F5): one ingest cve run
// publishes its feeds one after another. A request whose view was taken
// between two of them holds a tuple (fortinet new, paloalto old) the cache
// never saw, and asks only after the full new tuple was built. It gets a
// value built for it alone; the cache stays on the new tuple, so later
// requests get its lists, with no rebuild.
func TestListsIgnoreIntermediateView(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedPaloAlto, []any{markedPaloalto("CVE-2024-3400", 1)})
	publishFeed(t, root, FeedFortinet, []any{fortinetRecord("CVE-2024-21762")})
	s, logs := loggedStore(t, root, parityAll)
	cpeBuilds := func() int { return strings.Count(logs.String(), `"entry":"`+cpePrefix) }

	if _, err := s.ListIDs(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListIDs(t.Context(), panOS); err != nil {
		t.Fatal(err)
	}

	publishFeed(t, root, FeedFortinet, []any{fortinetRecord("CVE-2024-21762")})
	mid, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer mid.release()
	publishFeed(t, root, FeedPaloAlto, []any{markedPaloalto("CVE-2024-3400", 2)})
	ids, err := s.ListIDs(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListIDs(t.Context(), panOS); err != nil {
		t.Fatal(err)
	}
	if builds(logs, idsKey) != 2 || cpeBuilds() != 2 {
		t.Fatalf("builds over two tuples: ids %d, cpe lists %d; want 2 each", builds(logs, idsKey), cpeBuilds())
	}

	marker := []string{"CVE-1999-0001"}
	v, built, err := s.lists.GetAt(t.Context(), mid.stamp(), idsKey, func(context.Context) (any, int, error) {
		return marker, 1, nil
	})
	if err != nil || !slices.Equal(v.([]string), marker) || !built.Equal(mid.stamp()) {
		t.Fatalf("GetAt on the intermediate view = %v at %v, %v; want its own build", v, built, err)
	}

	for range 3 {
		got, err := s.ListIDs(t.Context(), "")
		if err != nil || !slices.Equal(got, ids) {
			t.Errorf("ListIDs after the intermediate view = %v, %v; want the new tuple's IDs", got, err)
		}
		if _, err := s.ListIDs(t.Context(), panOS); err != nil {
			t.Error(err)
		}
	}
	if n := builds(logs, idsKey); n != 3 {
		t.Errorf("IDs built %d times, want 3: two tuples and the intermediate view's own", n)
	}
	if n := cpeBuilds(); n != 2 {
		t.Errorf("cpe lists built %d times, want 2: the new tuple's list was not kept", n)
	}
}

// Each feed's install number sits at its index in the enabled feeds, and a
// feed with nothing published has 0.
func TestViewStampOrder(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, []any{markedCisco("CVE-2024-20353", 1)})
	s := newTestStore(t, root, config.CVESource{NVD: true, Cisco: true, JVN: true})
	v, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer v.release()
	if got, want := v.stamp().Order, []uint64{0, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("stamp Order = %v, want %v", got, want)
	}
	if got, want := v.stamp().Gen, `cisco="`+currentGeneration(t, root, FeedCisco)+`"`; got != want {
		t.Errorf("stamp Gen = %s, want %s", got, want)
	}
}

// toolCpe is the CPE the by-CPE republish tests ask for, and otherCpe the
// one generation 2 moves the record to.
const (
	toolCpe  = "cpe:/a:acme:tool:1.0"
	otherCpe = "cpe:/a:acme:other:1.0"
)

// nvdWith is an NVD record of cveID whose only CPE is cpe.
func nvdWith(cveID, cpe string) models.Nvd {
	return models.Nvd{CveID: cveID, Cpes: []models.NvdCpe{{CpeBase: parityCpe(cpe, "", "")}}}
}

// cpeIDsOfPage returns the IDs of a CpePage.
func cpeIDsOfPage(p api.Page[CveDetail]) []string {
	out := make([]string, len(p.Items))
	for i, d := range p.Items {
		out[i] = d.CveID
	}
	return out
}

// Review focus 2: nvd republishes, dropping the matching CPE, between the
// read of the ID list and the detail reads. That response's page and its
// details both come from generation 1; the next comes from generation 2.
func TestByCpeDuringRepublish(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, []any{nvdWith("CVE-2025-20001", toolCpe)})
	s := newTestStore(t, root, parityAll)
	g1 := currentGeneration(t, root, FeedNVD)
	s.betweenReads = func() {
		s.betweenReads = nil
		publishFeed(t, root, FeedNVD, []any{nvdWith("CVE-2025-20001", otherCpe)})
	}

	p, err := s.CpePage(t.Context(), toolCpe, pickFirst)
	if err != nil || !slices.Equal(cpeIDsOfPage(p), []string{"CVE-2025-20001"}) || len(p.Items[0].Nvd) != 1 {
		t.Fatalf("the page across the republish = %+v, %v; want generation 1's CVE with its NVD record", p, err)
	}
	if currentGeneration(t, root, FeedNVD) == g1 {
		t.Fatal("betweenReads did not republish nvd")
	}
	if p, err := s.CpePage(t.Context(), toolCpe, pickFirst); err != nil || len(p.Items) != 0 {
		t.Errorf("the next page = %+v, %v; want generation 2's empty page", p, err)
	}
}

// Review focus 2 (carry e): a request holding generation 1 asks the cpe
// list cache after another request has built generation 2's list. The cache
// answers with generation 2's list, so the first request computes its own
// generation's list uncached, and its details agree with it.
func TestByCpeRebuiltOnStaleStamp(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedNVD, []any{nvdWith("CVE-2025-20001", toolCpe)})
	s, logs := loggedStore(t, root, parityAll)
	if _, err := s.CpePage(t.Context(), toolCpe, pickFirst); err != nil { // the cache now holds generation 1's list
		t.Fatal(err)
	}

	v1, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer v1.release()
	publishFeed(t, root, FeedNVD, []any{nvdWith("CVE-2025-20001", otherCpe)})
	if ids, err := s.ListIDs(t.Context(), toolCpe); err != nil || len(ids) != 0 { // builds generation 2's list
		t.Fatalf("ListIDs on generation 2 = %v, %v; want none", ids, err)
	}
	if n := builds(logs, cpeKey(toolCpe)); n != 2 {
		t.Fatalf("cpe list built %d times, want once per generation", n)
	}

	p, err := s.cpePage(t.Context(), v1, toolCpe, pickFirst)
	if err != nil || !slices.Equal(cpeIDsOfPage(p), []string{"CVE-2025-20001"}) {
		t.Errorf("generation 1's page after generation 2's list was cached = %+v, %v; want generation 1's CVE", p, err)
	}
	if n := builds(logs, cpeKey(toolCpe)); n != 2 {
		t.Errorf("the uncached list was kept in the cache (%d builds)", n)
	}
	if ids, err := s.ListIDs(t.Context(), toolCpe); err != nil || len(ids) != 0 {
		t.Errorf("ListIDs on generation 2 afterwards = %v, %v; want generation 2's empty list", ids, err)
	}
}

// markedCisco is a Cisco advisory of cveID whose title carries generation
// marker n.
func markedCisco(cveID string, n int) models.Cisco {
	return models.Cisco{AdvisoryID: "cisco-sa-" + cveID, CveID: cveID, Title: fmt.Sprintf("g%d", n)}
}

// markedPaloalto is a Palo Alto advisory of cveID, affecting pan-os, whose
// advisory ID and title carry generation marker n.
func markedPaloalto(cveID string, n int) models.Paloalto {
	return models.Paloalto{
		AdvisoryID: fmt.Sprintf("PAN-SA-g%d", n), CveID: cveID, Title: fmt.Sprintf("g%d", n),
		Affected: []models.PaloaltoProduct{{CpeBase: parityCpe(panOS, "", "")}},
	}
}

// batchIDs are the 50 IDs TestBatchOneGeneration asks for.
func batchIDs() []string {
	out := make([]string, 50)
	for i := range out {
		out[i] = fmt.Sprintf("CVE-2025-%05d", 30000+i)
	}
	return out
}

// ciscoGeneration is cisco's records of generation n: one per batchIDs.
func ciscoGeneration(n int) []any {
	var out []any
	for _, id := range batchIDs() {
		out = append(out, markedCisco(id, n))
	}
	return out
}

// A batch of 50 is read on one view: while cisco republishes ten times,
// every cisco record of one answer carries the same generation marker.
func TestBatchOneGeneration(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedCisco, ciscoGeneration(0))
	s := newTestStore(t, root, parityAll)

	var stop atomic.Bool
	var batches atomic.Int64
	errs := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Go(func() {
		for !stop.Load() {
			got, err := s.Batch(t.Context(), batchIDs())
			if err == nil && len(got) != 50 {
				err = fmt.Errorf("batch of 50 answered %d", len(got))
			}
			markers := map[string]bool{}
			for _, d := range got {
				for _, c := range d.Cisco {
					markers[c.Title] = true
				}
			}
			if err == nil && len(markers) != 1 {
				err = fmt.Errorf("one batch holds cisco generations %v", slices.Sorted(maps.Keys(markers)))
			}
			if err != nil {
				errs <- err
				return
			}
			batches.Add(1)
		}
	})
	for n := 1; n <= 10; n++ {
		publishFeed(t, root, FeedCisco, ciscoGeneration(n))
	}
	stop.Store(true)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if batches.Load() == 0 {
		t.Error("no batch completed")
	}
}

// Review focus 4: a listCveIds walk at limit 1 is paused at page 3, and
// fortinet republishes with an ID that sorts before the cursor. The next
// page is the ID after the cursor's key, with no 422 and no repeat.
func TestCursorAcrossRepublish(t *testing.T) {
	root := t.TempDir()
	recs := []any{
		fortinetRecord("CVE-2024-0010"), fortinetRecord("CVE-2024-0020"), fortinetRecord("CVE-2024-0030"),
		fortinetRecord("CVE-2024-0040"), fortinetRecord("CVE-2024-0050"),
	}
	publishFeed(t, root, FeedFortinet, recs)
	h := cveHandler(t, newTestStore(t, root, parityAll))

	var page api.Page[string]
	get := func(line string) {
		t.Helper()
		status, body := parityDo(t, h, line)
		if status != http.StatusOK {
			t.Fatalf("%s = %d %s", line, status, body)
		}
		page = api.Page[string]{}
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatal(err)
		}
	}
	const path = "GET /v1/cves/ids?limit=1"
	get(path)
	for range 2 {
		get(path + "&cursor=" + page.NextCursor)
	}
	if !slices.Equal(page.Items, []string{"CVE-2024-0030"}) {
		t.Fatalf("page 3 = %v, want CVE-2024-0030", page.Items)
	}
	cursor := page.NextCursor

	publishFeed(t, root, FeedFortinet, append([]any{fortinetRecord("CVE-2024-0015")}, recs...))
	get(path + "&cursor=" + cursor)
	if !slices.Equal(page.Items, []string{"CVE-2024-0040"}) {
		t.Errorf("the page after the republish = %v, want CVE-2024-0040 (the ID after the cursor)", page.Items)
	}
}

// markerID is the CVE ID only generation n of the concurrency test has.
func markerID(n int) string { return fmt.Sprintf("CVE-2031-%05d", 10000+n) }

// paloaltoGeneration is paloalto's records of generation n: two fixed CVEs
// and generation n's own CVE, each marked n.
func paloaltoGeneration(n int) []any {
	return []any{
		markedPaloalto("CVE-2024-3400", n), markedPaloalto("CVE-2024-3401", n), markedPaloalto(markerID(n), n),
	}
}

// generationMarkers collects the generation markers a response holds: the
// n of every marker ID, "g<n>" title and "PAN-SA-g<n>" advisory.
func generationMarkers(out map[string]bool, ids []string, details []CveDetail, advs []AdvisoryCves) {
	for _, id := range ids {
		var n int
		if _, err := fmt.Sscanf(id, "CVE-2031-%d", &n); err == nil {
			out[strconv.Itoa(n-10000)] = true
		}
	}
	for _, d := range details {
		generationMarkers(out, []string{d.CveID}, nil, nil)
		for _, p := range d.Paloalto {
			out[strings.TrimPrefix(p.Title, "g")] = true
		}
	}
	for _, a := range advs {
		out[strings.TrimPrefix(a.AdvisoryID, "PAN-SA-g")] = true
	}
}

// Spec Verification, "Generation safety" (phase 3 ruling F17): requests
// read continuously while paloalto publishes ten generations. No read
// fails, and every response holds exactly one generation's marker.
func TestStoreConcurrentReads(t *testing.T) {
	root := t.TempDir()
	publishFeed(t, root, FeedPaloAlto, paloaltoGeneration(0))
	s := newTestStore(t, root, parityAll)

	ctx := t.Context()
	var stop atomic.Bool
	var reads atomic.Int64
	var seenMu sync.Mutex
	seen := map[string]bool{}
	errs := make(chan error, 64)
	report := func(err error) {
		select {
		case errs <- err:
		default:
		}
	}
	type response struct {
		what    string
		ids     []string
		details []CveDetail
		advs    []AdvisoryCves
	}
	read := func() ([]response, error) {
		d, found, err := s.Get(ctx, "CVE-2024-3400")
		if err != nil {
			return nil, fmt.Errorf("Get: %w", err)
		}
		if !found {
			return nil, errors.New("Get: not found")
		}
		batch, err := s.Batch(ctx, []string{"CVE-2024-3400", "CVE-2024-3401"})
		if err != nil {
			return nil, fmt.Errorf("Batch: %w", err)
		}
		ids, err := s.ListIDs(ctx, "")
		if err != nil {
			return nil, fmt.Errorf("ListIDs: %w", err)
		}
		cpeIDs, err := s.ListIDs(ctx, panOS)
		if err != nil {
			return nil, fmt.Errorf("ListIDs(cpe): %w", err)
		}
		page, err := s.CpePage(ctx, panOS, pickFirst)
		if err != nil {
			return nil, fmt.Errorf("CpePage: %w", err)
		}
		advs, err := s.ListAdvisories(ctx, FeedPaloAlto)
		if err != nil {
			return nil, fmt.Errorf("ListAdvisories: %w", err)
		}
		return []response{
			{what: "Get", details: []CveDetail{d}},
			{what: "Batch", details: batch},
			{what: "ListIDs", ids: ids},
			{what: "ListIDs(cpe)", ids: cpeIDs},
			{what: "CpePage", ids: cpeIDsOfPage(page), details: page.Items},
			{what: "ListAdvisories", advs: advs},
		}, nil
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for !stop.Load() {
				rs, err := read()
				if err != nil {
					report(err)
					return
				}
				for _, r := range rs {
					m := map[string]bool{}
					generationMarkers(m, r.ids, r.details, r.advs)
					if len(m) != 1 {
						report(fmt.Errorf("a %s response holds generation markers %v, want exactly one", r.what, m))
						return
					}
					seenMu.Lock()
					maps.Copy(seen, m)
					seenMu.Unlock()
				}
				reads.Add(1)
			}
		})
	}
	start := time.Now()
	for n := 1; n <= 10; n++ {
		time.Sleep(time.Until(start.Add(time.Duration(n) * 180 * time.Millisecond)))
		publishFeed(t, root, FeedPaloAlto, paloaltoGeneration(n))
	}
	time.Sleep(time.Until(start.Add(2 * time.Second)))
	stop.Store(true)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if reads.Load() == 0 {
		t.Error("no read completed")
	}
	if len(seen) < 3 {
		t.Errorf("responses came from generations %v, want reads across the republishes", seen)
	}
	t.Logf("%d rounds of six reads, from generations %v", reads.Load(), slices.Sorted(maps.Keys(seen)))
}

// TEST-004 for cve: serve's reads write nothing under storage.dir.
func TestStoreWritesNothing(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	publishSchema(t, root, FeedJVN, storeSchemaVersion+1) // a disabled feed's file
	before := treeState(t, root)
	s := newTestStore(t, root, defaultCVE)
	if err := errors.Join(operations(t.Context(), s)...); err != nil {
		t.Fatal(err)
	}
	for _, feed := range []string{FeedEUVD, FeedFortinet, FeedCisco} {
		if _, err := s.ListAdvisories(t.Context(), feed); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if after := treeState(t, root); !slices.Equal(before, after) {
		t.Errorf("storage.dir changed under serve's reads:\nbefore %v\nafter  %v", before, after)
	}
}
