package ingest

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// withFetchTimeouts lowers the fetch limits for one test and restores
// them, and Go's own default transport, when it ends.
func withFetchTimeouts(t *testing.T, idle, header time.Duration) {
	t.Helper()
	oldIdle, oldHeader := idleTimeout, headerTimeout
	idleTimeout, headerTimeout = idle, header
	t.Cleanup(func() {
		idleTimeout, headerTimeout = oldIdle, oldHeader
		http.DefaultTransport = goDefaultTransport
	})
}

// stallServer answers every request with the headers and part of the body,
// then stops sending without closing the connection until the test ends.
func stallServer(t *testing.T, headers bool) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if headers {
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "part of the body")
			w.(http.Flusher).Flush()
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	// Cleanups run last in, first out: release the handlers, then close.
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	return srv
}

func get(t *testing.T, rawURL string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	return http.DefaultClient.Do(req)
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, os.ErrDeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

// Spec ingest-runs, "The default HTTP transport is set by ingest only"
// (design D1): the transport stays an *http.Transport, which go-cve's GHCR
// proxy branch and the MSRC fetcher type-assert and clone.
func TestSetUpstreamSettingsInstallsTransport(t *testing.T) {
	withFetchTimeouts(t, idleTimeout, headerTimeout)
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatalf("http.DefaultTransport is %T, want *http.Transport", http.DefaultTransport)
	}
	if http.DefaultTransport == goDefaultTransport {
		t.Fatal("http.DefaultTransport is still Go's own")
	}
	if tr.Clone() == nil {
		t.Fatal("Clone returned nil")
	}
	if tr.ResponseHeaderTimeout != fetchHeaderTimeout {
		t.Errorf("ResponseHeaderTimeout = %v, want %v", tr.ResponseHeaderTimeout, fetchHeaderTimeout)
	}
	if fetchIdleTimeout != 2*time.Minute || fetchHeaderTimeout != 60*time.Second {
		t.Errorf("limits = %v idle, %v headers; want 2m and 60s (owner decision O2 a)", fetchIdleTimeout, fetchHeaderTimeout)
	}
	if tr.DialContext == nil {
		t.Error("no DialContext: the idle deadline is not installed")
	}
	// Go's own settings stay (design D1).
	g := goDefaultTransport.(*http.Transport)
	if tr.TLSHandshakeTimeout != g.TLSHandshakeTimeout || tr.IdleConnTimeout != g.IdleConnTimeout ||
		tr.ForceAttemptHTTP2 != g.ForceAttemptHTTP2 || tr.MaxIdleConns != g.MaxIdleConns {
		t.Error("the transport changed one of Go's own default settings")
	}
	// Calling it twice starts again from Go's transport.
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	if http.DefaultTransport == tr {
		t.Error("a second call kept the first transport")
	}
}

// Spec ingest-runs, "A stalled fetch fails its item": scenario "Server
// stops sending mid-body".
func TestStallMidBodyFails(t *testing.T) {
	withFetchTimeouts(t, 200*time.Millisecond, 5*time.Second)
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	srv := stallServer(t, true)
	start := time.Now()
	resp, err := get(t, srv.URL)
	if err != nil {
		t.Fatalf("headers: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, err = io.ReadAll(resp.Body)
	if err == nil || !isTimeout(err) {
		t.Fatalf("body read error = %v, want a timeout", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("the stall failed after %v, want about the idle timeout", d)
	}
}

// Spec ingest-runs, "A stalled fetch fails its item": scenario "Server
// never answers".
func TestNoHeadersFails(t *testing.T) {
	withFetchTimeouts(t, 5*time.Second, 200*time.Millisecond)
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	srv := stallServer(t, false)
	start := time.Now()
	resp, err := get(t, srv.URL)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("the request succeeded, want a header timeout")
	}
	if !isTimeout(err) || !strings.Contains(err.Error(), "timeout awaiting response headers") {
		t.Fatalf("error = %v, want the response-header timeout", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("failed after %v, want about the header timeout", d)
	}
}

// Spec ingest-runs, "A stalled fetch fails its item": scenario "Slow but
// steady transfer".
func TestSlowSteadyTransferCompletes(t *testing.T) {
	withFetchTimeouts(t, 300*time.Millisecond, 5*time.Second)
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	const chunks = 8
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		for range chunks {
			_, _ = io.WriteString(w, "chunk;")
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	}))
	t.Cleanup(srv.Close)
	resp, err := get(t, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("a transfer longer than the idle timeout, with data more often, failed: %v", err)
	}
	if got := strings.Count(string(body), "chunk;"); got != chunks {
		t.Errorf("got %d chunks, want %d", got, chunks)
	}
}

// Design D1: a write moves the deadline too. A pooled HTTP/1 connection
// whose idle read began just under the idle timeout ago still gets the
// response to a request sent on it, though that response arrives after the
// idle read's own deadline.
func TestPooledConnectionReuseNearDeadline(t *testing.T) {
	const idle = 400 * time.Millisecond
	withFetchTimeouts(t, idle, 5*time.Second)
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	var conns atomic.Int32
	var calls atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 2 {
			time.Sleep(idle / 2)
		}
		_, _ = io.WriteString(w, "ok")
	}))
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)

	fetch := func() (reused bool) {
		t.Helper()
		trace := &httptrace.ClientTrace{GotConn: func(i httptrace.GotConnInfo) { reused = i.Reused }}
		ctx := httptrace.WithClientTrace(t.Context(), trace)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if _, err := io.ReadAll(resp.Body); err != nil {
			t.Fatalf("body: %v", err)
		}
		return reused
	}
	fetch()
	time.Sleep(idle * 3 / 4)
	if !fetch() {
		t.Fatal("the second request did not reuse the pooled connection")
	}
	if n := conns.Load(); n != 1 {
		t.Errorf("server saw %d connections, want 1", n)
	}
}

// proxyServer acts as an HTTP proxy for plain-http targets: it records the
// host of each request it receives and answers it itself.
type proxyServer struct {
	*httptest.Server
	mu    sync.Mutex
	hosts []string
}

func (p *proxyServer) seen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.hosts...)
}

// Spec ingest-runs, "A stalled fetch fails its item": scenario "Stall
// through the proxy"; and "The default HTTP transport is set by ingest
// only": the transport carries ingest.http_proxy (design D1, D3).
func TestProxyCarriesRequestsAndStalls(t *testing.T) {
	withFetchTimeouts(t, 200*time.Millisecond, 5*time.Second)
	release := make(chan struct{})
	p := &proxyServer{}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.hosts = append(p.hosts, r.URL.Host)
		p.mu.Unlock()
		if r.URL.Path == "/stall" {
			w.Header().Set("Content-Length", "1000")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "part")
			w.(http.Flusher).Flush()
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		_, _ = io.WriteString(w, "via proxy")
	}))
	t.Cleanup(p.Close)
	t.Cleanup(func() { close(release) })

	if err := SetUpstreamSettings(p.URL); err != nil {
		t.Fatal(err)
	}
	resp, err := get(t, "http://feed.example.invalid/file")
	if err != nil {
		t.Fatalf("through the proxy: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || string(body) != "via proxy" {
		t.Fatalf("body = %q, %v; want the proxy's answer", body, err)
	}

	resp, err = get(t, "http://feed.example.invalid/stall")
	if err != nil {
		t.Fatalf("headers through the proxy: %v", err)
	}
	_, err = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err == nil || !isTimeout(err) {
		t.Fatalf("body read through a stalled proxy: error = %v, want a timeout", err)
	}
	if got := p.seen(); len(got) != 2 || got[0] != "feed.example.invalid" || got[1] != "feed.example.invalid" {
		t.Errorf("proxy saw %v, want feed.example.invalid twice", got)
	}
}

// Design D10: a proxy URL that does not parse is an error that does not
// repeat the value, which may hold credentials; nothing is changed.
func TestSetUpstreamSettingsBadProxy(t *testing.T) {
	withFetchTimeouts(t, idleTimeout, headerTimeout)
	err := SetUpstreamSettings("://user:secret@proxy.internal:3128")
	if err == nil {
		t.Fatal("an unparsable proxy URL was accepted")
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "proxy.internal") {
		t.Errorf("error repeats the proxy URL: %v", err)
	}
	if http.DefaultTransport != goDefaultTransport {
		t.Error("the transport changed although the proxy was refused")
	}
}
