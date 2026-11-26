package msrc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
)

// fakeReader answers from its maps, or fails with err, and counts reads.
type fakeReader struct {
	vulns map[string]MsrcVulnerability
	kbs   map[string]KbSupersedence
	err   error
	reads int
}

func (f *fakeReader) Vulnerability(_ context.Context, id string) (MsrcVulnerability, bool, error) {
	f.reads++
	v, ok := f.vulns[id]
	return v, ok, f.err
}

func (f *fakeReader) Supersedence(_ context.Context, kb string) (KbSupersedence, bool, error) {
	f.reads++
	v, ok := f.kbs[kb]
	return v, ok, f.err
}

func msrcAPI(t *testing.T, r Reader) *api.API {
	t.Helper()
	a, err := api.New(Register(r, slog.New(slog.DiscardHandler)))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func get(t *testing.T, a *api.API, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}

func isProblem(rec *httptest.ResponseRecorder) bool {
	return strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json")
}

func detail(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var p struct{ Detail string }
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode %s: %v", rec.Body, err)
	}
	return p.Detail
}

func newFake() *fakeReader {
	return &fakeReader{
		vulns: map[string]MsrcVulnerability{"CVE-2024-38063": mapVulnerability(&fixtureVulnerability)},
		kbs:   map[string]KbSupersedence{"4503327": mapSupersedence("4503327", []string{"4507469", "4511553", "4512578"})},
	}
}

// Spec msrc-source, "Get an MSRC vulnerability": scenarios "Known CVE" and
// "Unknown CVE".
func TestGetMsrcVulnerability(t *testing.T) {
	a := msrcAPI(t, newFake())
	rec := get(t, a, "/v1/msrc/vulnerabilities/CVE-2024-38063")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	var v MsrcVulnerability
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil || len(v.Products) == 0 || len(v.Products[0].Kbs) == 0 {
		t.Errorf("body %s (%v), want the record with products and KBs", rec.Body, err)
	}

	rec = get(t, a, "/v1/msrc/vulnerabilities/CVE-2099-99999")
	if rec.Code != http.StatusNotFound || !isProblem(rec) || !strings.Contains(detail(t, rec), "CVE-2099-99999") {
		t.Errorf("unknown CVE: status %d, body %s; want 404 problem+json naming it", rec.Code, rec.Body)
	}
}

// Spec msrc-source, "Get KB supersedence": scenarios "Superseded KB" and "No
// entry" (O4).
func TestGetKbSupersedence(t *testing.T) {
	a := msrcAPI(t, newFake())
	rec := get(t, a, "/v1/msrc/kbs/4503327/supersedence")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	var k KbSupersedence
	if err := json.Unmarshal(rec.Body.Bytes(), &k); err != nil || k.KbID != "4503327" || len(k.SupersededBy.KbIDs) != 3 {
		t.Errorf("body %s (%v), want 4503327 with three successors", rec.Body, err)
	}

	rec = get(t, a, "/v1/msrc/kbs/5040442/supersedence")
	if rec.Code != http.StatusNotFound || !isProblem(rec) {
		t.Fatalf("no entry: status %d, body %s; want 404 problem+json", rec.Code, rec.Body)
	}
	if d := detail(t, rec); !strings.Contains(d, "no supersedence recorded") || !strings.Contains(d, "5040442") {
		t.Errorf("detail %q, want it to say no supersedence is recorded for 5040442", d)
	}
}

// Spec msrc-source, "MSRC ID formats" (O5): malformed IDs are 422 before
// any read.
func TestMsrcIDFormats(t *testing.T) {
	f := newFake()
	a := msrcAPI(t, f)
	for _, path := range []string{
		"/v1/msrc/vulnerabilities/ADV190017",
		"/v1/msrc/vulnerabilities/cve-2024-38063",
		"/v1/msrc/vulnerabilities/CVE-2024-123",
		"/v1/msrc/vulnerabilities/CAN-2024-38063",
		"/v1/msrc/kbs/KB4503327/supersedence",
		"/v1/msrc/kbs/123/supersedence",
		"/v1/msrc/kbs/1234/supersedence",
		"/v1/msrc/kbs/123456789/supersedence",
		"/v1/msrc/kbs/45033a7/supersedence",
	} {
		rec := get(t, a, path)
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) {
			t.Errorf("%s: status %d, body %s; want 422 problem+json", path, rec.Code, rec.Body)
		}
	}
	if f.reads != 0 {
		t.Errorf("%d reads for malformed IDs, want none", f.reads)
	}
	for _, path := range []string{"/v1/msrc/kbs/12345/supersedence", "/v1/msrc/kbs/12345678/supersedence", "/v1/msrc/vulnerabilities/CVE-2024-1234567"} {
		if rec := get(t, a, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404 (well-formed)", path, rec.Code)
		}
	}
}

// Spec msrc-source, "MSRC endpoints need the database": unreachable is 503
// naming no host, role or password; any other error is a 500 that hides
// its cause (design D8). A nil reader (spec) answers 503.
func TestMsrcErrors(t *testing.T) {
	secret := errors.New("connect to vulnfeed_serve@db.internal:5432 password=hunter2")
	for name, tc := range map[string]struct {
		r    Reader
		want int
	}{
		"unreachable": {&fakeReader{err: fmt.Errorf("query: %w", ErrUnavailable)}, http.StatusServiceUnavailable},
		"other error": {&fakeReader{err: secret}, http.StatusInternalServerError},
		"no reader":   {nil, http.StatusServiceUnavailable},
	} {
		a := msrcAPI(t, tc.r)
		for _, path := range []string{"/v1/msrc/vulnerabilities/CVE-2024-38063", "/v1/msrc/kbs/4503327/supersedence"} {
			rec := get(t, a, path)
			body := rec.Body.String()
			if rec.Code != tc.want || !isProblem(rec) {
				t.Errorf("%s %s: status %d, body %s; want %d problem+json", name, path, rec.Code, body, tc.want)
			}
			for _, leak := range []string{"db.internal", "vulnfeed_serve", "hunter2", "5432"} {
				if strings.Contains(body, leak) {
					t.Errorf("%s %s: body leaks %q: %s", name, path, leak, body)
				}
			}
		}
	}
}

// Spec msrc-source, "Disabled MSRC source looks empty": with
// sources.msrc.enabled false the store answers not found without reading,
// so the operations answer 404 (design D8).
func TestMsrcDisabled(t *testing.T) {
	// Port 1 refuses connections: any read would fail, not answer 404.
	s, err := NewStore("postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed?connect_timeout=1", config.MSRCSource{Enabled: false}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := msrcAPI(t, s)
	for _, path := range []string{"/v1/msrc/vulnerabilities/CVE-2024-38063", "/v1/msrc/kbs/4503327/supersedence"} {
		if rec := get(t, a, path); rec.Code != http.StatusNotFound || !isProblem(rec) {
			t.Errorf("%s: status %d, body %s; want 404 problem+json", path, rec.Code, rec.Body)
		}
	}
	if s.pool.Opened() {
		t.Error("a disabled store opened its pool")
	}
}

// Design D8: the store maps an unreachable database to ErrUnavailable, a
// missing table (never migrated) to not found, and other errors to
// themselves.
func TestStoreReadFailure(t *testing.T) {
	s, err := NewStore("postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed?connect_timeout=1", defaultMSRC, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, _, err := s.Vulnerability(context.Background(), "CVE-2024-38063"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("unreachable: err = %v, want ErrUnavailable", err)
	}
	if _, _, err := s.Supersedence(context.Background(), "4503327"); !errors.Is(err, ErrUnavailable) {
		t.Errorf("unreachable: err = %v, want ErrUnavailable", err)
	}
}
