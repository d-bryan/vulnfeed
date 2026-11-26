package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/api"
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

// startServe runs serve on a free loopback port and returns its base URL,
// a cancel function standing in for SIGTERM, and serve's result.
func startServe(t *testing.T, h http.Handler, logs io.Writer) (string, context.CancelFunc, <-chan error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, h, newLogger(logs)) }()
	return "http://" + ln.Addr().String(), cancel, done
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
