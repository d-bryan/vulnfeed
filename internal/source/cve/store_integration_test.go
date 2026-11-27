//go:build integration

package cve

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// cveTables returns the cve schema's tables and each one's row count, read
// as the superuser.
func cveTables(t *testing.T, pg *dbtest.Postgres) map[string]int64 {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT table_name FROM information_schema.tables WHERE table_schema = 'cve'`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, n := range names {
		var c int64
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM cve.`+pgx.Identifier{n}.Sanitize()).Scan(&c); err != nil {
			t.Fatal(err)
		}
		out[n] = c
	}
	return out
}

// serveStore returns a store reading through the serve role, as serve builds it.
func serveStore(t *testing.T, pg *dbtest.Postgres) *Store {
	t.Helper()
	s, err := NewStore(pg.ServeDSN, defaultCVE, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

// Spec cve-source, "Serve reads CVE data without writing": scenario "Reads
// succeed read-only" (TEST-004, driver half; TEST-021).
func TestServeReadsReadOnly(t *testing.T) {
	pg, sourceDSN := loadDB(t)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := NewSource(defaultCVE).Load(context.Background(), sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}
	before := cveTables(t, pg)

	drv, err := serveStore(t, pg).drv.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got, err := drv.Get("CVE-2099-0001")
	if err != nil || len(got.Fortinets) != 1 {
		t.Fatalf("Get as the serve role = %v, %v; want the fortinet record", got, err)
	}

	after := cveTables(t, pg)
	if len(after) != len(before) {
		t.Errorf("cve tables: %d before, %d after serve read", len(before), len(after))
	}
	for name, n := range before {
		if after[name] != n {
			t.Errorf("cve.%s rows: %d before, %d after serve read", name, n, after[name])
		}
	}
}

// Spec cve-source, "CVE endpoints before the first load": scenario "Never
// loaded" (design D5). The cve schema exists but upstream never migrated
// it, so its tables are missing; Get answers unknown, not an error.
func TestNeverLoadedIsUnknown(t *testing.T) {
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	s := serveStore(t, pg)
	_, found, err := s.Get(context.Background(), "CVE-2024-3400")
	if err != nil || found {
		t.Fatalf("Get on a never-loaded schema = found %v, err %v; want unknown, no error", found, err)
	}
	if tables := cveTables(t, pg); len(tables) != 0 {
		t.Errorf("serve created tables in cve: %v", tables)
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down" after a successful read, with the driver already open. Stopping
// PostgreSQL makes the next read ErrUnavailable (503), not a read error.
func TestStoreUnavailableAfterOutage(t *testing.T) {
	pg, sourceDSN := loadDB(t)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := NewSource(defaultCVE).Load(context.Background(), sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}
	s := serveStore(t, pg)
	if _, found, err := s.Get(context.Background(), "CVE-2099-0001"); err != nil || !found {
		t.Fatalf("read before the outage = found %v, %v", found, err)
	}

	stop := 10 * time.Second
	if err := pg.Container.Stop(context.Background(), &stop); err != nil {
		t.Fatal(err)
	}
	// The first read finds its pooled connection terminated (SQLSTATE
	// 57P01); the next must open a new one and gets pgx's ConnectError.
	for i := range 2 {
		_, _, err := s.Get(context.Background(), "CVE-2099-0001")
		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf("read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down", then back (CR-051; strengthen-test-suite design D6). The store
// reaches PostgreSQL through a forwarder that is cut and restored on the
// same port, as a database that restarts in place: the same store answers
// again without being rebuilt.
func TestStoreCveRecoversAfterOutage(t *testing.T) {
	pg, sourceDSN := loadDB(t)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := NewSource(defaultCVE).Load(context.Background(), sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}
	dsn, fw := dbtest.ViaForwarder(t, pg.ServeDSN)
	s, err := NewStore(dsn, defaultCVE, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.Background()
	if _, found, err := s.Get(ctx, "CVE-2099-0001"); err != nil || !found {
		t.Fatalf("read before the outage = found %v, %v", found, err)
	}

	fw.Cut(t)
	// The first read finds its pooled connection gone; the next must open a
	// new one and cannot connect.
	for i := range 2 {
		if _, _, err := s.Get(ctx, "CVE-2099-0001"); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}

	fw.Restore(t)
	if _, found, err := s.Get(ctx, "CVE-2099-0001"); err != nil || !found {
		t.Errorf("read after the database is back = found %v, %v; want the record", found, err)
	}
}

// Spec cve-source, "Serve reads CVE data without writing": scenario "Empty
// schema".
func TestServeEmptySchemaCreatesNothing(t *testing.T) {
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	if _, err := serveStore(t, pg).drv.Get(t.Context()); err != nil {
		t.Fatal(err)
	}
	if tables := cveTables(t, pg); len(tables) != 0 {
		t.Errorf("serve created tables in cve: %v", tables)
	}
}
