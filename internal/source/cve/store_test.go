package cve

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
)

// fakeOpener fails the first fails calls, then returns drv.
type fakeOpener struct {
	fails, calls int
	drv          cvedb.DB
	err          error
}

func (f *fakeOpener) open(string) (cvedb.DB, error) {
	f.calls++
	if f.calls <= f.fails {
		return nil, f.err
	}
	return f.drv, nil
}

// Design D4; spec cve-source, "CVE endpoints need the database": scenarios
// "Database down" and "Database back". The first open fails and reports
// unavailable; the next request opens; a successful open is never repeated.
func TestOpenRetries(t *testing.T) {
	var logs bytes.Buffer
	drv, err := newDB(dialect)
	if err != nil {
		t.Fatal(err)
	}
	// Upstream's open error carries the DSN; only its cause may be logged.
	cause := errors.New("dial tcp 127.0.0.1:1: connect: connection refused")
	op := &fakeOpener{fails: 1, drv: drv, err: wrapLikeUpstream(cause)}
	s := newStore("postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed?search_path=cve", defaultCVE,
		slog.New(slog.NewJSONHandler(&logs, nil)), op.open)

	if _, err := s.drv.Get(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("first open: err = %v, want ErrUnavailable", err)
	}
	if strings.Contains(logs.String(), "s3cret") || !strings.Contains(logs.String(), "connection refused") {
		t.Errorf("log should carry the cause without the password:\n%s", logs.String())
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

// wrapLikeUpstream wraps cause the way go-cve's OpenDB does at v0.16.2:
// "Failed to open DB. dbtype: %s, dbpath: %s, err: %w".
func wrapLikeUpstream(cause error) error {
	return &upstreamOpenError{msg: "Failed to open DB. dbtype: postgres, dbpath: postgres://vulnfeed_serve:s3cret@127.0.0.1:1/vulnfeed, err: " + cause.Error(), cause: cause}
}

type upstreamOpenError struct {
	msg   string
	cause error
}

func (e *upstreamOpenError) Error() string { return e.msg }
func (e *upstreamOpenError) Unwrap() error { return e.cause }

// The error clients see never names the host, role or password.
func TestUnavailableErrorIsBare(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "vulnfeed_serve", "s3cret", "postgres://"} {
		if strings.Contains(ErrUnavailable.Error(), s) {
			t.Errorf("ErrUnavailable %q contains %q", ErrUnavailable, s)
		}
	}
}
