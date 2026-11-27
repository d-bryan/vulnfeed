//go:build integration

package msrc

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// Spec msrc-source, "KB supersedence order": scenarios "Cycle back to the KB"
// and "Only itself" (fix-api-data-edge-cases D6, O3), through the store and
// the endpoint. The stored rows keep upstream's lists, the KB itself included.
func TestStoreSupersedenceNeverNamesTheKB(t *testing.T) {
	e := newLoadEnv(t)
	e.upstream.Publish(t, "main", shaB, vulnsB,
		`[{"KBID":"4000001","Supersededby":{"KBIDs":["4000001","4000002","890830"]}},`+
			`{"KBID":"4000009","Supersededby":{"KBIDs":["4000009"]}}]`)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(e.serve, defaultMSRC, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.Background()

	k, found, err := s.Supersedence(ctx, "4000001")
	if err != nil || !found || !slices.Equal(k.SupersededBy.KbIDs, []string{"890830", "4000002"}) {
		t.Errorf("Supersedence(4000001) = %+v, %v, %v; want [890830 4000002]", k, found, err)
	}
	if _, found, err := s.Supersedence(ctx, "4000009"); err != nil || found {
		t.Errorf("Supersedence(4000009) = found %v, %v; want not found for an entry naming only itself", found, err)
	}

	rec := get(t, msrcAPI(t, s), "/v1/msrc/kbs/4000009/supersedence")
	if rec.Code != http.StatusNotFound || !isProblem(rec) || !strings.Contains(detail(t, rec), "no supersedence recorded") {
		t.Errorf("GET 4000009: status %d, body %s; want 404 problem+json, no supersedence recorded", rec.Code, rec.Body)
	}
}

// Spec msrc-source, "MSRC endpoints need the database": scenario "Database
// down" after a successful read. Stopping PostgreSQL makes the next reads
// ErrUnavailable (503), not read errors.
func TestStoreMsrcUnavailableAfterOutage(t *testing.T) {
	e := newLoadEnv(t)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(e.serve, defaultMSRC, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.Background()
	if _, found, err := s.Vulnerability(ctx, "CVE-2099-0001"); err != nil || !found {
		t.Fatalf("read before the outage = found %v, %v", found, err)
	}

	stop := 10 * time.Second
	if err := e.pg.Container.Stop(ctx, &stop); err != nil {
		t.Fatal(err)
	}
	// The first read finds its pooled connection terminated; the next must
	// open a new one and cannot connect.
	for i := range 2 {
		if _, _, err := s.Vulnerability(ctx, "CVE-2099-0001"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("vulnerability read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
		if _, _, err := s.Supersedence(ctx, "4000001"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("supersedence read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}
}

// Spec msrc-source, "MSRC endpoints need the database": scenario "Database
// back". The store reaches PostgreSQL through a forwarder that is cut and
// then restored on the same port, as a database that restarts in place:
// the same store answers again without being rebuilt.
func TestStoreMsrcRecoversAfterOutage(t *testing.T) {
	e := newLoadEnv(t)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(e.serve)
	if err != nil {
		t.Fatal(err)
	}
	fw := startForwarder(t, u.Host)
	u.Host = fw.addr
	s, err := NewStore(u.String(), defaultMSRC, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.Background()
	if _, found, err := s.Vulnerability(ctx, "CVE-2099-0001"); err != nil || !found {
		t.Fatalf("read before the outage = found %v, %v", found, err)
	}

	fw.cut(t)
	for i := range 2 {
		if _, _, err := s.Vulnerability(ctx, "CVE-2099-0001"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}

	fw.restore(t)
	if _, found, err := s.Vulnerability(ctx, "CVE-2099-0001"); err != nil || !found {
		t.Errorf("read after the database is back = found %v, %v; want the record", found, err)
	}
}

// forwarder relays TCP connections from addr to target until cut.
type forwarder struct {
	addr, target string

	mu    sync.Mutex
	ln    net.Listener
	conns []net.Conn
}

func startForwarder(t *testing.T, target string) *forwarder {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &forwarder{addr: ln.Addr().String(), target: target}
	f.serve(ln)
	t.Cleanup(func() { f.cut(t) })
	return f
}

func (f *forwarder) serve(ln net.Listener) {
	f.mu.Lock()
	f.ln = ln
	f.mu.Unlock()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			up, err := net.Dial("tcp", f.target)
			if err != nil {
				_ = c.Close()
				continue
			}
			f.mu.Lock()
			f.conns = append(f.conns, c, up)
			f.mu.Unlock()
			go func() { _, _ = io.Copy(up, c); _ = up.Close() }()
			go func() { _, _ = io.Copy(c, up); _ = c.Close() }()
		}
	}()
}

// cut stops listening and drops every relayed connection.
func (f *forwarder) cut(t *testing.T) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ln != nil {
		_ = f.ln.Close()
		f.ln = nil
	}
	for _, c := range f.conns {
		_ = c.Close()
	}
	f.conns = nil
}

// restore listens again on the same address.
func (f *forwarder) restore(t *testing.T) {
	t.Helper()
	ln, err := net.Listen("tcp", f.addr)
	if err != nil {
		t.Fatal(err)
	}
	f.serve(ln)
}
