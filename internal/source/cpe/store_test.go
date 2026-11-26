package cpe

import (
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// fakeOpener fails the first fails calls, then returns drv.
type fakeOpener struct {
	fails, calls int
	drv          cpedb.DB
	err          error
}

func (f *fakeOpener) open(string) (cpedb.DB, error) {
	f.calls++
	if f.calls <= f.fails {
		return nil, f.err
	}
	return f.drv, nil
}

const secretDSN = "postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed?search_path=cpe" //nolint:gosec // G101: a fake password the tests check never leaks

// Design D4; spec cpe-source, "CPE operations need the database": scenarios
// "Database down" and "Database back". The first open fails and reports
// unavailable; the next request opens; a successful open is never repeated.
func TestOpenRetries(t *testing.T) {
	drv, err := newDB(dialect)
	if err != nil {
		t.Fatal(err)
	}
	op := &fakeOpener{fails: 1, drv: drv, err: wrapLikeUpstream(errors.New("connect: connection refused"))}
	s := newStore(secretDSN, defaultCPE, slog.New(slog.DiscardHandler), op.open)

	if _, err := s.drv.Get(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("first open: err = %v, want ErrUnavailable", err)
	}
	for range 3 {
		got, err := s.drv.Get(t.Context())
		if err != nil || got != drv {
			t.Fatalf("later open: %v, %v; want the driver", got, err)
		}
	}
	if op.calls != 2 {
		t.Errorf("opener called %d times, want 2 (one failure, one success)", op.calls)
	}
}

// Design D4: the logged open error carries the driver's cause, never the
// DSN upstream's outer message repeats.
func TestOpenCauseHidesDSN(t *testing.T) {
	var logs bytes.Buffer
	op := &fakeOpener{fails: 1, err: wrapLikeUpstream(errors.New("dial tcp 127.0.0.1:1: connect: connection refused"))}
	s := newStore(secretDSN, defaultCPE, slog.New(slog.NewJSONHandler(&logs, nil)), op.open)
	if _, err := s.drv.Get(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	if strings.Contains(logs.String(), "s3cret") || !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("log should carry the cause without the password:\n%s", logs.String())
	}
	for _, s := range []string{"127.0.0.1", "vulnfeed_serve", "s3cret", "postgres://"} {
		if strings.Contains(ErrUnavailable.Error(), s) {
			t.Errorf("ErrUnavailable %q contains %q", ErrUnavailable, s)
		}
	}
}

// wrapLikeUpstream wraps cause the way go-cpe's OpenDB does at v0.10.0:
// "Failed to open DB. dbtype: %s, dbpath: %s, err: %w".
func wrapLikeUpstream(cause error) error {
	return fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s, err: %w", secretDSN, cause) //nolint:staticcheck // ST1005: upstream's wording
}

// Design D9; spec cpe-source, "CPE operations need the database". A read
// that fails because PostgreSQL cannot be reached is ErrUnavailable (503);
// any other failure is a read error (500); a missing table is a
// never-loaded schema.
func TestReadUnreachableIsUnavailable(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connect: connection refused")}
	logger := slog.New(slog.DiscardHandler)
	for name, tc := range map[string]struct {
		err         error
		unavailable bool
	}{
		"network error":            {fmt.Errorf("query: %w", refused), true},
		"connect error":            {&pgconn.ConnectError{}, true},
		"admin shutdown 57P01":     {&pgconn.PgError{Code: "57P01"}, true},
		"cannot connect now 57P03": {&pgconn.PgError{Code: "57P03"}, true},
		"connection failure 08006": {&pgconn.PgError{Code: "08006"}, true},
		"unexpected EOF":           {fmt.Errorf("read: %w", io.ErrUnexpectedEOF), true},
		"bad connection":           {fmt.Errorf("query: %w", driver.ErrBadConn), true},
		"syntax error 42601":       {&pgconn.PgError{Code: "42601"}, false},
		"plain error":              {errors.New("boom"), false},
	} {
		// The classification every cpe read uses (lift-shared-module-code
		// design D3), with this module's sentinel.
		err := db.ReadFailure(context.Background(), logger, tc.err, ErrUnavailable, schema, "pairs")
		if err == nil {
			t.Errorf("%s: ReadFailure = nil", name)
			continue
		}
		if got := errors.Is(err, ErrUnavailable); got != tc.unavailable {
			t.Errorf("%s: errors.Is(err, ErrUnavailable) = %v, want %v (err %v)", name, got, tc.unavailable, err)
		}
	}
}

// Design D4: the read pool opens on first use without connecting, so an
// unreachable database does not fail it, and it is kept until Close.
func TestReadPoolLazy(t *testing.T) {
	s := newStore(secretDSN, defaultCPE, slog.New(slog.DiscardHandler), (&fakeOpener{}).open)
	p1, err := s.pool.Get(context.Background())
	if err != nil {
		t.Fatalf("read pool on an unreachable database: %v, want a lazily connecting pool", err)
	}
	p2, err := s.pool.Get(context.Background())
	if err != nil || p1 != p2 {
		t.Errorf("second read pool = %p, %v; want the same pool %p", p2, err, p1)
	}
	s.Close()
	// Close released the pool: the next use creates a new one.
	p3, err := s.pool.Get(context.Background())
	if err != nil || p3 == p1 {
		t.Errorf("read pool after Close = %p, %v; want a new pool, not %p", p3, err, p1)
	}
	s.Close()
}

// Design D9: the masking snapshot lists the enabled feeds' fetch types.
func TestEnabledFetchTypes(t *testing.T) {
	for _, tc := range []struct {
		cfg  config.CPESource
		want []string
	}{
		{defaultCPE, []string{"nvd", "vls"}},
		{config.CPESource{JVN: true}, []string{"jvn"}},
		{config.CPESource{}, nil},
	} {
		s := newStore(secretDSN, tc.cfg, slog.New(slog.DiscardHandler), (&fakeOpener{}).open)
		if got := s.enabledTypes(); !slices.Equal(got, tc.want) {
			t.Errorf("enabledTypes(%+v) = %v, want %v", tc.cfg, got, tc.want)
		}
	}
}
