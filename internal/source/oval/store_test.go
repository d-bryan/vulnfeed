package oval

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

type fakeOpener struct {
	calls, fails int
	drv          ovaldb.DB
	err          error
}

func (f *fakeOpener) open(string) (ovaldb.DB, error) {
	f.calls++
	if f.calls <= f.fails {
		return nil, f.err
	}
	return f.drv, nil
}

const secretDSN = "postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed?search_path=oval" //nolint:gosec // G101: a fake password the tests check never leaks

func testStore(cfg config.OVALSource, open func(string) (ovaldb.DB, error), logs *bytes.Buffer) *Store {
	h := slog.Handler(slog.DiscardHandler)
	if logs != nil {
		h = slog.NewJSONHandler(logs, nil)
	}
	return newStore(secretDSN, cfg, slog.New(h), open)
}

// Spec oval-source, "Only configured releases are served" (design D8, owner
// decision O1 a): a family and release resolve to goval's family and the
// release read, or are not configured.
func TestResolve(t *testing.T) {
	emptied := defaultOVAL
	emptied.Fedora = nil
	for _, tc := range []struct {
		cfg              config.OVALSource
		family, release  string
		gfam, rel        string
		notConfiguredMsg string
	}{
		{defaultOVAL, "debian", "12", ovalconfig.Debian, "12", ""},
		{defaultOVAL, "debian", "11", "", "", `release "11" of debian is not configured; configured: 13, 12`},
		{defaultOVAL, "gentoo", "1", "", "", `"gentoo" is not an OVAL family`},
		{defaultOVAL, "ubuntu", "24.04", ovalconfig.Ubuntu, "24.04", ""},
		{defaultOVAL, "suse-enterprise-server", "15", ovalconfig.SUSEEnterpriseServer, "15", ""},
		{defaultOVAL, "suse-enterprise-server", "15.7", ovalconfig.SUSEEnterpriseServer, "15.7", ""},
		{defaultOVAL, "suse-enterprise-server", "12.5", ovalconfig.SUSEEnterpriseServer, "12.5", ""},
		{defaultOVAL, "suse-enterprise-server", "15.x", "", "", "not configured"},
		{defaultOVAL, "suse-enterprise-server", "16.1", "", "", "not configured"},
		{defaultOVAL, "opensuse-leap", "16.0", ovalconfig.OpenSUSELeap, "16.0", ""},
		{defaultOVAL, "opensuse-leap", "16.0.1", "", "", "not configured"},
		{defaultOVAL, "opensuse-leap", "16", "", "", "not configured"},
		{defaultOVAL, "redhat", "9.1", "", "", "not configured"}, // service packs are SUSE's only
		{emptied, "fedora", "45", "", "", "fedora has no configured release"},
		{defaultOVAL, "suse.linux.enterprise.server", "15", "", "", "is not an OVAL family"}, // goval's name is not ours
	} {
		s := testStore(tc.cfg, (&fakeOpener{}).open, nil)
		gfam, rel, err := s.resolve(tc.family, tc.release)
		if tc.notConfiguredMsg == "" {
			if err != nil || gfam != tc.gfam || rel != tc.rel {
				t.Errorf("resolve(%s, %s) = %q, %q, %v; want %q, %q", tc.family, tc.release, gfam, rel, err, tc.gfam, tc.rel)
			}
			continue
		}
		var nc *NotConfiguredError
		if !errors.As(err, &nc) || !strings.Contains(err.Error(), tc.notConfiguredMsg) {
			t.Errorf("resolve(%s, %s) error = %v, want NotConfiguredError containing %q", tc.family, tc.release, err, tc.notConfiguredMsg)
		}
	}
}

// Design D7: the first open fails and reports unavailable; the next request
// opens; a successful open is never repeated.
func TestOpenRetries(t *testing.T) {
	drv, err := newDB(dialect)
	if err != nil {
		t.Fatal(err)
	}
	op := &fakeOpener{fails: 1, drv: drv, err: wrapLikeUpstream(errors.New("connect: connection refused"))}
	s := testStore(defaultOVAL, op.open, nil)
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

// Design D7: the logged open error carries the driver's cause, never the
// DSN upstream's outer message repeats.
func TestOpenCauseHidesDSN(t *testing.T) {
	var logs bytes.Buffer
	op := &fakeOpener{fails: 1, err: wrapLikeUpstream(errors.New("dial tcp 127.0.0.1:1: connect: connection refused"))}
	s := testStore(defaultOVAL, op.open, &logs)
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

// wrapLikeUpstream wraps cause the way goval's OpenDB does at v0.15.3
// (db/rdb.go): "Failed to open DB. dbtype: %s, dbpath: %s, err: %w".
func wrapLikeUpstream(cause error) error {
	return fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s, err: %w", secretDSN, cause) //nolint:staticcheck // ST1005: upstream's wording
}

// Design D11: a read that fails because PostgreSQL cannot be reached is
// ErrUnavailable (503); a missing table is a never-loaded schema; anything
// else is a read error (500).
func TestReadFailure(t *testing.T) {
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connect: connection refused")}
	for name, tc := range map[string]struct {
		err                      error
		unavailable, neverLoaded bool
	}{
		"network error":   {fmt.Errorf("query: %w", refused), true, false},
		"undefined table": {&pgconn.PgError{Code: "42P01", Message: `relation "roots" does not exist`}, false, true},
		"other":           {&pgconn.PgError{Code: "22P02", Message: "invalid input"}, false, false},
	} {
		if got := neverLoaded(tc.err); got != tc.neverLoaded {
			t.Errorf("%s: neverLoaded = %v, want %v", name, got, tc.neverLoaded)
		}
		err := db.ReadFailure(t.Context(), slog.New(slog.DiscardHandler), tc.err, ErrUnavailable, schema, "definitions")
		if got := errors.Is(err, ErrUnavailable); got != tc.unavailable {
			t.Errorf("%s: unavailable = %v, want %v (err %v)", name, got, tc.unavailable, err)
		}
	}
}

// The read pool opens on first use and is kept.
func TestReadPoolLazy(t *testing.T) {
	s := testStore(defaultOVAL, (&fakeOpener{}).open, nil)
	defer s.Close()
	if s.pool.Opened() {
		t.Fatal("NewStore opened the pool")
	}
	p1, err := s.pool.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	p2, err := s.pool.Get(t.Context())
	if err != nil || p1 != p2 {
		t.Errorf("second readPool = %p, %v; want the same pool %p", p2, err, p1)
	}
}
