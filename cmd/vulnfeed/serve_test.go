package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
)

// syncBuffer is a goroutine-safe log sink.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func newSyncBuffer() *syncBuffer { return &syncBuffer{} }

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// startServeSignals runs serve on a free loopback port and returns its base
// URL, the channel serve reads signals from, and serve's result.
func startServeSignals(t *testing.T, h http.Handler, logs io.Writer) (string, chan<- os.Signal, <-chan error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	signals := make(chan os.Signal, 2)
	done := make(chan error, 1)
	go func() { done <- serve(t.Context(), signals, ln, h, newLogger(logs)) }()
	return "http://" + ln.Addr().String(), signals, done
}

// startServe is startServeSignals with a function standing in for one
// SIGTERM.
func startServe(t *testing.T, h http.Handler, logs io.Writer) (string, context.CancelFunc, <-chan error) {
	t.Helper()
	url, signals, done := startServeSignals(t, h, logs)
	return url, func() { signals <- syscall.SIGTERM }, done
}

// stopServe stands in for SIGTERM and checks that serve returned nil.
func stopServe(t *testing.T, cancel context.CancelFunc, done <-chan error) {
	t.Helper()
	cancel()
	if err := <-done; err != nil {
		t.Errorf("serve returned %v, want nil", err)
	}
}

// Spec service-cli, "Serve starts the API": default listen address.
func TestServeDefaultListen(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "") // viper ignores an empty value
	cfg, err := loadConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != "127.0.0.1:8080" {
		t.Errorf("serve listens on %q by default, want 127.0.0.1:8080", cfg.Server.Listen)
	}
}

// Spec service-cli, "Structured logs" and "Serve starts the API".
func TestServeAnswersHealthz(t *testing.T) {
	a, err := api.New(modules(moduleDeps{})...)
	if err != nil {
		t.Fatal(err)
	}
	logs := newSyncBuffer()
	url, cancel, done := startServe(t, a.Handler(), logs)

	if code, body := get(t, url+"/healthz"); code != http.StatusOK || !strings.Contains(body, `"ok"`) {
		t.Errorf("GET /healthz = %d %s", code, body)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("serve returned %v", err)
	}

	addr := strings.TrimPrefix(url, "http://")
	var found bool
	for _, l := range decodeLogLines(t, bytes.NewBufferString(logs.String())) {
		if l["level"] == "INFO" && l["address"] == addr {
			found = true
		}
	}
	if !found {
		t.Errorf("no INFO line naming %s:\n%s", addr, logs.String())
	}
}

// Spec service-cli, "Serve starts the API": graceful shutdown finishes
// in-flight requests and returns nil, so the process exits 0.
func TestServeGracefulShutdown(t *testing.T) {
	started := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("done"))
	})
	url, cancel, done := startServe(t, slow, io.Discard)

	result := make(chan string, 1)
	go func() {
		_, body := get(t, url+"/")
		result <- body
	}()
	<-started
	cancel() // stands in for SIGTERM

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout + time.Second):
		t.Fatal("serve did not return within the shutdown deadline")
	}
	if body := <-result; body != "done" {
		t.Errorf("in-flight request got %q, want done", body)
	}
}

// Spec service-config, "Listen address setting": invalid port is a usage error.
func TestServeInvalidListen(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "127.0.0.1:70000")
	code, _, stderr := runCLI(t, "serve")
	if code != 2 || !strings.Contains(stderr, "server.listen") {
		t.Fatalf("exit code = %d, want 2 naming server.listen; stderr:\n%s", code, stderr)
	}
}

// A port already in use is a runtime failure, reported before listening.
func TestServeBindFailure(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = busy.Close() }()
	t.Setenv("VULNFEED_SERVER_LISTEN", busy.Addr().String())
	code, _, stderr := runCLI(t, "serve")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, `"msg":"listening"`) {
		t.Errorf("logged listening despite the bind failure:\n%s", stderr)
	}
}

// Spec service-cli, "Warning on a non-loopback listen address".
func TestNonLoopbackWarning(t *testing.T) {
	tests := []struct {
		ip   net.IP
		warn bool
	}{
		{net.IPv4zero, true},
		{net.IPv6unspecified, true},
		{net.ParseIP("192.168.1.10"), true},
		{net.ParseIP("127.0.0.1"), false},
		{net.ParseIP("127.0.0.2"), false},
		{net.IPv6loopback, false},
	}
	for _, tt := range tests {
		t.Run(tt.ip.String(), func(t *testing.T) {
			var buf bytes.Buffer
			warnIfExposed(newLogger(&buf), &net.TCPAddr{IP: tt.ip, Port: 8080})
			got := strings.Contains(buf.String(), `"level":"WARN"`)
			if got != tt.warn {
				t.Errorf("warned = %v, want %v; log:\n%s", got, tt.warn, buf.String())
			}
			if tt.warn && !strings.Contains(buf.String(), "no authentication") {
				t.Errorf("warning should say the API has no authentication:\n%s", buf.String())
			}
		})
	}
}

// bound-serve-database-access design D5, O1: the serve pool newServeHandler
// opens for /readyz and /v1/sources holds at most 4 connections, and its DSN
// carries the default connect_timeout (design D2). pgxpool does not connect
// on creation, so no database is needed.
func TestServePoolCapped(t *testing.T) {
	pool, err := newServePool(t.Context(), "postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if n := pool.Config().MaxConns; n != 4 {
		t.Errorf("serve pool MaxConns = %d, want 4", n)
	}
	if ct := pool.Config().ConnConfig.ConnectTimeout; ct != 5*time.Second {
		t.Errorf("serve pool ConnectTimeout = %v, want 5s", ct)
	}
	if _, err := newServePool(t.Context(), "postgres://u:s3cret@[bad"); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("newServePool of a bad DSN = %v, want an error naming no password", err)
	}
}

// Spec service-config, "Database connection settings": an invalid connection
// string is a usage error and never shows the password.
func TestServeInvalidDatabaseDSN(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", "postgres://u:s3cret@[bad")
	code, _, stderr := runCLI(t, "serve")
	if code != 2 || !strings.Contains(stderr, "database.serve_dsn") {
		t.Fatalf("exit code = %d, want 2 naming database.serve_dsn; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "s3cret") {
		t.Errorf("stderr leaks the password:\n%s", stderr)
	}
}

// Spec service-cli, "Serve limits idle and slow connections": the limits
// serve builds are fixed (harden-serve-http design D1, O3), and ReadTimeout
// stays unset because Huma bounds each body read itself.
func TestServeLimits(t *testing.T) {
	srv := newHTTPServer(http.NotFoundHandler())
	if srv.IdleTimeout != 120*time.Second {
		t.Errorf("IdleTimeout = %v, want 120s", srv.IdleTimeout)
	}
	if srv.WriteTimeout != 60*time.Second {
		t.Errorf("WriteTimeout = %v, want 60s", srv.WriteTimeout)
	}
	if srv.MaxHeaderBytes != 64<<10 {
		t.Errorf("MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, 64<<10)
	}
	if srv.ReadHeaderTimeout != 10*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 10s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 0 {
		t.Errorf("ReadTimeout = %v, want unset", srv.ReadTimeout)
	}
}

// withLimits replaces the server limits for one test and restores them.
func withLimits(t *testing.T, change func(*httpLimits)) {
	t.Helper()
	saved := limits
	t.Cleanup(func() { limits = saved })
	change(&limits)
}

// Spec service-cli, "Serve limits idle and slow connections": a header block
// above 64 KiB is refused with 431 and no operation runs. Go allows 4096
// bytes over the limit, so the test sends 80 KiB.
func TestServeOversizedHeaders(t *testing.T) {
	var calls atomic.Int32
	h := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	url, cancel, done := startServe(t, h, io.Discard)
	defer stopServe(t, cancel, done)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Big", strings.Repeat("a", 80<<10))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request with an 80 KiB header: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Errorf("status = %d, want 431", resp.StatusCode)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("handler called %d times, want 0", n)
	}
}

// Spec service-cli, "Serve limits idle and slow connections": an idle
// keep-alive connection is closed.
func TestServeIdleConnectionClosed(t *testing.T) {
	withLimits(t, func(l *httpLimits) { l.idle = 200 * time.Millisecond })
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	url, cancel, done := startServe(t, h, io.Discard)
	defer stopServe(t, cancel, done)

	conn, err := net.Dial("tcp", strings.TrimPrefix(url, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	br := bufio.NewReader(conn)
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: x\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	// Sent nothing more: the server closes the connection.
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := br.ReadByte(); !errors.Is(err, io.EOF) {
		t.Errorf("read on the idle connection = %v, want EOF from the server closing it", err)
	}
}

// Spec service-cli, "Serve limits idle and slow connections": a response not
// written within the write timeout never completes, and other connections
// are still served.
func TestServeWriteTimeout(t *testing.T) {
	withLimits(t, func(l *httpLimits) { l.write = 200 * time.Millisecond })
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(600 * time.Millisecond)
		}
		_, _ = w.Write([]byte("body"))
	})
	url, cancel, done := startServe(t, h, io.Discard)
	defer stopServe(t, cancel, done)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url+"/slow", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatalf("slow request got a response (%d), want a closed connection", resp.StatusCode)
	}
	if code, body := get(t, url+"/fast"); code != http.StatusOK || body != "body" {
		t.Errorf("GET /fast after the timeout = %d %q, want 200 body", code, body)
	}
}

// blockingHandler holds every request until its context ends, and reports
// that on cancelled. started gets one value per request that reached it.
func blockingHandler(started chan<- struct{}, cancelled chan<- struct{}) http.Handler {
	return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			cancelled <- struct{}{}
		case <-time.After(10 * time.Second):
		}
	})
}

// warnLine reports whether the log holds a WARN line whose message contains
// want.
func warnLine(t *testing.T, logs string, want string) bool {
	t.Helper()
	for _, l := range decodeLogLines(t, bytes.NewBufferString(logs)) {
		if l["level"] == "WARN" && strings.Contains(l["msg"].(string), want) {
			return true
		}
	}
	return false
}

// Spec service-cli, "Shutdown overruns its budget": serve logs a WARN line,
// closes the remaining connections, cancels the running request and still
// returns nil (harden-serve-http O2 a).
func TestServeShutdownOverrun(t *testing.T) {
	withLimits(t, func(l *httpLimits) { l.shutdown = 300 * time.Millisecond })
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
	logs := newSyncBuffer()
	url, cancel, done := startServe(t, blockingHandler(started, cancelled), logs)

	clientErr := make(chan error, 1)
	go func() {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, url+"/", nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
		clientErr <- err
	}()
	<-started
	begin := time.Now()
	cancel() // stands in for SIGTERM

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return after the shutdown budget")
	}
	if took := time.Since(begin); took < 250*time.Millisecond {
		t.Errorf("serve returned after %v, before the shutdown budget", took)
	}
	if !warnLine(t, logs.String(), "ran out of time") {
		t.Errorf("no WARN line saying the shutdown ran out of time:\n%s", logs.String())
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Error("the handler's request context was not cancelled")
	}
	select {
	case err := <-clientErr:
		if err == nil {
			t.Error("the held request completed, want its connection closed")
		}
	case <-time.After(5 * time.Second):
		t.Error("the held connection was not closed")
	}
}

// Spec service-cli, "Second signal during shutdown": serve closes the
// connections at once, long before the shutdown budget, logs that the
// shutdown was forced and returns nil.
func TestServeSecondSignal(t *testing.T) {
	started := make(chan struct{}, 1)
	cancelled := make(chan struct{}, 1)
	logs := newSyncBuffer()
	url, signals, done := startServeSignals(t, blockingHandler(started, cancelled), logs)

	clientErr := make(chan error, 1)
	go func() {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, url+"/", nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
		clientErr <- err
	}()
	<-started
	begin := time.Now()
	signals <- syscall.SIGTERM
	signals <- syscall.SIGINT

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil", err)
		}
	case <-time.After(shutdownTimeout / 2):
		t.Fatal("serve did not return soon after the second signal")
	}
	if took := time.Since(begin); took > shutdownTimeout/2 {
		t.Errorf("serve took %v after the second signal", took)
	}
	if !warnLine(t, logs.String(), "forced") {
		t.Errorf("no WARN line saying the shutdown was forced:\n%s", logs.String())
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Error("the handler's request context was not cancelled")
	}
	select {
	case err := <-clientErr:
		if err == nil {
			t.Error("the held request completed, want its connection closed")
		}
	case <-time.After(5 * time.Second):
		t.Error("the held connection was not closed")
	}
}

// Spec api-contract, "Requests for unknown host names are refused": the
// handler serve runs checks Host whatever the listen address, including the
// 0.0.0.0 compose sets inside the container (harden-serve-http O1 c).
func TestServeHandlerChecksHost(t *testing.T) {
	for _, listen := range []string{"0.0.0.0:0", "127.0.0.1:0"} {
		t.Run(listen, func(t *testing.T) {
			cfg := config.Config{
				Server:   config.Server{Listen: listen, AllowedHosts: []string{"vulnfeed.lan"}},
				Database: config.Database{ServeDSN: secretServeDSN},
			}
			h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			defer closeDB()
			for host, want := range map[string]int{
				"attacker.example":      http.StatusMisdirectedRequest,
				"attacker.example:8080": http.StatusMisdirectedRequest,
				"127.0.0.1":             http.StatusOK,
				"192.0.2.10:8080":       http.StatusOK,
				"localhost:8080":        http.StatusOK,
				"vulnfeed.lan:8080":     http.StatusOK,
				"VULNFEED.LAN":          http.StatusOK,
			} {
				req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
				req.Host = host
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != want {
					t.Errorf("GET /healthz with Host %q = %d, want %d", host, rec.Code, want)
				}
			}
		})
	}
}

// Without server.allowed_hosts, a configured name is refused.
func TestServeHandlerUnlistedHost(t *testing.T) {
	cfg := config.Config{Database: config.Database{ServeDSN: secretServeDSN}}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Host = "vulnfeed.lan"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMisdirectedRequest {
		t.Errorf("GET /healthz with an unlisted Host = %d, want 421", rec.Code)
	}
}
