package msrc

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Spec msrc-source, "MSRC redirects stay on GitHub over HTTPS"
// (harden-ingest-fetch design D7): a redirect is followed only to the
// first request's scheme and host, and at most 10 times.
func TestCheckRedirect(t *testing.T) {
	req := func(raw string) *http.Request {
		r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := req("https://raw.githubusercontent.com/vulsio/windows-vuln-feed/x/file")
	chain := func(n int) []*http.Request {
		via := []*http.Request{first}
		for len(via) < n {
			via = append(via, req("https://raw.githubusercontent.com/hop"))
		}
		return via
	}
	for name, tc := range map[string]struct {
		target string
		via    int
		ok     bool
	}{
		"https to http on the same host":  {"http://raw.githubusercontent.com/vulsio/windows-vuln-feed/x/file", 1, false},
		"https to another host":           {"https://example.com/", 1, false},
		"https to another port":           {"https://raw.githubusercontent.com:8443/file", 1, false},
		"same host, another path":         {"https://raw.githubusercontent.com/other/path", 1, true},
		"same host, upper-case":           {"https://RAW.githubusercontent.com/other/path", 1, true},
		"10th redirect on the same host":  {"https://raw.githubusercontent.com/other/path", 9, true},
		"11th redirect, even on the host": {"https://raw.githubusercontent.com/other/path", 10, false},
		"another host deep in the chain":  {"https://evil.example/", 5, false},
	} {
		t.Run(name, func(t *testing.T) {
			err := checkRedirect(req(tc.target), chain(tc.via))
			if tc.ok != (err == nil) {
				t.Fatalf("checkRedirect = %v, want followed %v", err, tc.ok)
			}
			if err != nil && (strings.Contains(err.Error(), "/path") || strings.Contains(err.Error(), "/file")) {
				t.Errorf("error %q names more than the target's scheme and host", err)
			}
		})
	}
}

// countingServer counts the requests it receives.
func countingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		_, _ = io.WriteString(w, "x")
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

// Spec msrc-source, "MSRC redirects stay on GitHub over HTTPS": scenarios
// "Redirect to plain HTTP" and "Redirect to another host". The raw server
// redirects a file to a second server, on another host; the fetch fails
// and the second server is never asked.
func TestDownloadRedirectRefused(t *testing.T) {
	other, asked := countingServer(t)
	raw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/vulsio/windows-vuln-feed/x", http.StatusFound)
	}))
	t.Cleanup(raw.Close)
	_, err := newTestFetcher(t, raw, "").download(context.Background(), shaA, vulnerabilityFile, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "redirect") || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("download error = %v, want the redirect refused", err)
	}
	if n := asked.Load(); n != 0 {
		t.Errorf("the redirect target got %d requests, want 0", n)
	}
}

// Spec msrc-source, "MSRC redirects stay on GitHub over HTTPS": scenario
// "Redirect on the same host". The API redirects the ref call to another
// path on itself, and the ref resolves.
func TestResolveRedirectSameHost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/vulsio/windows-vuln-feed/commits/main" {
			http.Redirect(w, r, "/repositories/1/commits/main", http.StatusMovedPermanently)
			return
		}
		if r.URL.Path == "/repositories/1/commits/main" {
			_, _ = io.WriteString(w, shaA)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	if sha, err := newTestFetcher(t, srv, "").resolve(context.Background(), "main"); err != nil || sha != shaA {
		t.Errorf("resolve through a same-host redirect = %q, %v; want %s", sha, err, shaA)
	}
}
