//go:build integration

package oval

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// serveStore is a store over pg's oval schema as the read-only serve role.
func serveStore(t *testing.T, serveDSN string) *Store {
	t.Helper()
	s, err := NewStore(serveDSN, defaultOVAL, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// schemaState lists the oval schema's tables with their row counts, read as
// the ingest role.
func schemaState(t *testing.T, pg *dbtest.Postgres) map[string]int64 {
	t.Helper()
	dsn, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT table_name FROM information_schema.tables WHERE table_schema = 'oval' ORDER BY 1")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, tbl := range tables {
		var n int64
		if err := conn.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{schema, tbl}.Sanitize()).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[tbl] = n
	}
	return out
}

// loadFixtures loads debian/12, amazon/2023 and suse-enterprise-server/15
// from the samples.
func loadFixtures(t *testing.T, ingestDSN string) {
	t.Helper()
	mustLoadItem(t, ingestDSN, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	mustLoadItem(t, ingestDSN, "amazon", "2023", func(string) (Fetched, error) { return amazonSamples(t, "2023"), nil })
	mustLoadItem(t, ingestDSN, "suse-enterprise-server", "15", filesStep(slesSamples(t).Files...))
}

// everyRead runs, through s, each read the store makes, for each fixture
// release, and returns how many found data and the first error. It runs
// every read even after one fails, as requests during an outage would, so
// each connection path meets the outage.
func everyRead(t *testing.T, s *Store) (loaded int, err error) {
	t.Helper()
	ctx := context.Background()
	for _, r := range []struct{ fam, rel, pkg, cve string }{
		{ovalconfig.Debian, "12", "libxml-parser-perl", "CVE-2006-10003"},
		{ovalconfig.Amazon, "2023", "kernel", "CVE-2026-43503"},
		{ovalconfig.SUSEEnterpriseServer, "15.7", "osc", "CVE-2015-3644"},
	} {
		reads := map[string]func(ovaldb.DB) error{
			"by package": func(d ovaldb.DB) error { _, err := d.GetByPackName(r.fam, r.rel, r.pkg, ""); return err },
			"by cve":     func(d ovaldb.DB) error { _, err := d.GetByCveID(r.fam, r.rel, r.cve, "x86_64"); return err },
			"stamp":      func(d ovaldb.DB) error { _, err := d.GetLastModified(r.fam, r.rel); return err },
			"advisories": func(d ovaldb.DB) error { _, err := d.GetAdvisories(r.fam, r.rel); return err },
		}
		if r.fam == ovalconfig.Debian {
			// Upstream's Debian rule fails on PostgreSQL; the store reads
			// Debian's advisories itself (design D9).
			delete(reads, "advisories")
		}
		for what, read := range reads {
			ok, rerr := s.query(ctx, what, read)
			if rerr != nil && err == nil {
				err = rerr
			}
			if ok {
				loaded++
			}
		}
	}
	// The one read of our own, through the read-only pool (design D9).
	_, ok, rerr := s.debianAdvisories(ctx, "12")
	if rerr != nil && err == nil {
		err = rerr
	}
	if ok {
		loaded++
	}
	// The paged package read, through the read-only pool and GORM (design D16).
	page, perr := s.PackagePage(ctx, "debian", "12", "libxml-parser-perl", "", "", 1)
	if perr != nil && err == nil {
		err = perr
	}
	if len(page.Items) > 0 {
		loaded++
	}
	return loaded, err
}

// Spec oval-source, "Serve reads OVAL data without writing": scenario
// "Reads succeed read-only" (TEST-004, OVAL). Every read the store makes,
// as the serve role, leaves the table list and every row count unchanged.
func TestServeReadsReadOnly(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	loadFixtures(t, ingestDSN)
	before := schemaState(t, pg)

	s := serveStore(t, pg.ServeDSN)
	if loaded, err := everyRead(t, s); err != nil || loaded == 0 {
		t.Fatalf("reads = %d loaded, %v; want reads that find data", loaded, err)
	}
	if after := schemaState(t, pg); !maps.Equal(after, before) {
		t.Errorf("the oval schema changed under serve's reads:\n got %v\nwant %v", after, before)
	}
}

// Spec oval-source, "Serve reads OVAL data without writing": scenario
// "Empty schema". With the oval schema prepared but never loaded, serve's
// reads create no table.
func TestServeEmptySchemaCreatesNothing(t *testing.T) {
	pg, _ := loadDB(t)
	s := serveStore(t, pg.ServeDSN)
	if _, err := everyRead(t, s); err != nil {
		t.Fatal(err)
	}
	if got := schemaState(t, pg); len(got) != 0 {
		t.Errorf("serve created tables %v in the never-loaded oval schema", got)
	}
}

// Spec oval-source, "OVAL answers before the first load and while the
// database is away": scenario "Never loaded" (design D11). A read of a
// schema no ingest has migrated is no data and no error.
func TestStoreNeverLoaded(t *testing.T) {
	pg, _ := loadDB(t)
	s := serveStore(t, pg.ServeDSN)
	loaded, err := everyRead(t, s)
	if err != nil || loaded != 0 {
		t.Errorf("reads of a never-loaded schema = %d loaded, %v; want 0, no error", loaded, err)
	}
}

// Spec oval-source, "OVAL answers before the first load and while the
// database is away": scenario "Database unreachable". Nothing listens on
// port 1: the read is ErrUnavailable, whose text names no host or role.
func TestStoreUnavailable(t *testing.T) {
	s := serveStore(t, "postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed?connect_timeout=2")
	_, err := s.query(context.Background(), "definitions", func(d ovaldb.DB) error { _, err := d.GetByPackName(ovalconfig.Debian, "12", "openssl", ""); return err })
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	for _, leak := range []string{"127.0.0.1", "vulnfeed_serve", "s3cret"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("error %q names %q", err, leak)
		}
	}
}

// Spec oval-source, "OVAL answers before the first load and while the
// database is away": scenario "Database unreachable", then back. The store
// reaches PostgreSQL through a forwarder that is cut and restored on the
// same port, as a database that restarts in place: the same store answers
// again without being rebuilt.
func TestStoreRecoversAfterOutage(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	loadFixtures(t, ingestDSN)
	u, err := url.Parse(pg.ServeDSN)
	if err != nil {
		t.Fatal(err)
	}
	fw := startForwarder(t, u.Host)
	u.Host = fw.addr
	s := serveStore(t, u.String())

	if loaded, err := everyRead(t, s); err != nil || loaded == 0 {
		t.Fatalf("reads before the outage = %d loaded, %v", loaded, err)
	}
	fw.cut(t)
	for i := range 2 {
		if _, err := everyRead(t, s); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}
	fw.restore(t)
	if loaded, err := everyRead(t, s); err != nil || loaded == 0 {
		t.Errorf("reads after the database is back = %d loaded, %v; want data", loaded, err)
	}
}

// forwarder relays TCP connections from addr to target until cut (as the
// msrc module's tests do; modules share no code).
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
