//go:build integration

package dbtest

import (
	"io"
	"net"
	"net/url"
	"sync"
	"testing"
)

// Forwarder relays TCP connections from its own address to a target until
// cut, and can listen again on the same address. A store or server that
// reaches PostgreSQL through it sees the database go away and come back on
// the same port, as one that restarts in place does; a restarted test
// container comes back on another port (strengthen-test-suite design D6).
type Forwarder struct {
	addr, target string

	mu    sync.Mutex
	ln    net.Listener
	conns []net.Conn
}

// StartForwarder relays connections on a free loopback port to target
// (host:port) until Cut, and until the test ends.
func StartForwarder(t testing.TB, target string) *Forwarder {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &Forwarder{addr: ln.Addr().String(), target: target}
	f.serve(ln)
	t.Cleanup(func() { f.Cut(t) })
	return f
}

// ViaForwarder starts a forwarder to dsn's host and returns dsn with its
// host replaced by the forwarder's address.
func ViaForwarder(t testing.TB, dsn string) (string, *Forwarder) {
	t.Helper()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	f := StartForwarder(t, u.Host)
	u.Host = f.Addr()
	return u.String(), f
}

// Addr is the address the forwarder listens on, host:port.
func (f *Forwarder) Addr() string { return f.addr }

func (f *Forwarder) serve(ln net.Listener) {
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

// Cut stops listening and drops every relayed connection.
func (f *Forwarder) Cut(t testing.TB) {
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

// Restore listens again on the same address.
func (f *Forwarder) Restore(t testing.TB) {
	t.Helper()
	ln, err := net.Listen("tcp", f.addr)
	if err != nil {
		t.Fatal(err)
	}
	f.serve(ln)
}
