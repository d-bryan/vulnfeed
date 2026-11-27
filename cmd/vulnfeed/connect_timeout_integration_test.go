//go:build integration

package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
)

// blackHole listens on a loopback port, accepts every connection and never
// writes to it: a database host that accepts TCP and never answers. It
// returns the listener's address.
func blackHole(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var (
		mu    sync.Mutex
		conns []net.Conn
	)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})
	return ln.Addr().String()
}

// Spec service-config, "Connection attempts time out by default": a host that
// never answers gives a 503 within about 5 seconds, naming no host, role or
// password; and a second request does not queue behind the stalled connect
// but leaves when its client does (bound-serve-database-access design D2, D3).
func TestServeConnectTimeoutDefault(t *testing.T) {
	addr := blackHole(t)
	host, port, _ := net.SplitHostPort(addr)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", "postgres://vulnfeed_serve:s3cret@"+addr+"/vulnfeed?sslmode=disable")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	var wg sync.WaitGroup
	wg.Go(func() {
		// Join the first request's open once it has started.
		time.Sleep(200 * time.Millisecond)
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1/v1/cves/CVE-2024-3400", nil))
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("a request whose client left after 1 s returned after %v, want about 1 s", d)
		}
	})

	start := time.Now()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/v1/cves/CVE-2024-3400", nil))
	elapsed := time.Since(start)
	wg.Wait()

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("getCve against a host that never answers = %d %s, want 503", rec.Code, rec.Body)
	}
	if elapsed > 8*time.Second {
		t.Errorf("the 503 took %v, want about 5 s", elapsed)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	body := rec.Body.String()
	for _, leak := range []string{host + ":" + port, port, "vulnfeed_serve", "s3cret"} {
		if strings.Contains(body, leak) {
			t.Errorf("503 body %s names %q", body, leak)
		}
	}
}
