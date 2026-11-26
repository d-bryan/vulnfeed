package db

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

var errTestUnavailable = errors.New("the TEST database is unavailable")

// fakeDriver stands in for an upstream db.DB: only CloseDB matters here.
type fakeDriver struct {
	closed   atomic.Int32
	closeErr error
}

func (d *fakeDriver) CloseDB() error {
	d.closed.Add(1)
	return d.closeErr
}

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var b bytes.Buffer
	return slog.New(slog.NewJSONHandler(&b, nil)), &b
}

// lift-shared-module-code design D3: concurrent first callers share one
// open, and the open driver is kept.
func TestLazyDriverOpensOnce(t *testing.T) {
	logger, _ := newTestLogger()
	var opens atomic.Int32
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://x/vulnfeed", func(string) (*fakeDriver, error) {
		opens.Add(1)
		return drv, nil
	}, "test", errTestUnavailable, logger)

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			got, err := l.Get()
			if err != nil || got != drv {
				t.Errorf("Get = %v, %v; want the driver", got, err)
			}
		})
	}
	wg.Wait()
	if n := opens.Load(); n != 1 {
		t.Errorf("opened %d times, want 1", n)
	}
}

// A failed open answers the module's sentinel, logs only the cause (upstream's
// outer message repeats the DSN with its password), and is retried by the
// next call.
func TestLazyDriverOpenFailureRetries(t *testing.T) {
	logger, logs := newTestLogger()
	fail := true
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://u:secret@x/vulnfeed", func(dsn string) (*fakeDriver, error) {
		if fail {
			return nil, fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s, err: %w", dsn, errors.New("connection refused"))
		}
		return drv, nil
	}, "test", errTestUnavailable, logger)

	if _, err := l.Get(); !errors.Is(err, errTestUnavailable) {
		t.Fatalf("Get on a failed open = %v, want the sentinel", err)
	}
	line := logs.String()
	for _, want := range []string{
		`"msg":"cannot open the test database; TEST requests answer 503 until it opens"`,
		`"error":"connection refused"`,
	} {
		if !strings.Contains(line, want) {
			t.Errorf("log %s lacks %s", line, want)
		}
	}
	if strings.Contains(line, "secret") {
		t.Errorf("log leaks the password: %s", line)
	}

	fail = false
	if got, err := l.Get(); err != nil || got != drv {
		t.Errorf("Get after the database came back = %v, %v; want the driver", got, err)
	}
}

// Close closes an opened driver once, logs a failure at WARN, and the next
// Get opens again.
func TestLazyDriverClose(t *testing.T) {
	logger, logs := newTestLogger()
	var opens atomic.Int32
	drv := &fakeDriver{closeErr: fmt.Errorf("close: %w", errors.New("connection reset"))}
	l := NewLazyDriver("postgres://x/vulnfeed", func(string) (*fakeDriver, error) {
		opens.Add(1)
		return drv, nil
	}, "test", errTestUnavailable, logger)

	l.Close() // never opened: nothing to close
	if drv.closed.Load() != 0 {
		t.Fatal("Close of a never-opened driver called CloseDB")
	}
	if _, err := l.Get(); err != nil {
		t.Fatal(err)
	}
	l.Close()
	l.Close()
	if n := drv.closed.Load(); n != 1 {
		t.Errorf("CloseDB called %d times, want 1", n)
	}
	for _, want := range []string{`"level":"WARN"`, `"msg":"close the test database"`, `"error":"connection reset"`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log %s lacks %s", logs.String(), want)
		}
	}
	if _, err := l.Get(); err != nil || opens.Load() != 2 {
		t.Errorf("Get after Close = %v with %d opens, want a second open", err, opens.Load())
	}
}

// The pool is created on first use and kept; Close is idempotent.
func TestLazyPool(t *testing.T) {
	p := NewLazyPool("postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed", "test")
	if p.Opened() {
		t.Fatal("a new handle reports an opened pool")
	}
	ctx := context.Background()
	a, err := p.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Get(ctx)
	if err != nil || a != b {
		t.Errorf("second Get = %p, %v; want the same pool %p", b, err, a)
	}
	if !p.Opened() {
		t.Error("Opened after Get = false")
	}
	p.Close()
	p.Close()
	if p.Opened() {
		t.Error("Opened after Close = true")
	}
}

// An unparsable DSN fails Get with the source named and no DSN repeated.
func TestLazyPoolBadDSN(t *testing.T) {
	p := NewLazyPool("postgres://u:secret@[::1", "test")
	_, err := p.Get(context.Background())
	if err == nil || !strings.HasPrefix(err.Error(), "open the test read pool") || strings.Contains(err.Error(), "secret") {
		t.Errorf("Get with a bad DSN = %v", err)
	}
}

// lift-shared-module-code design D3: one classification of a failed read for
// every module.
func TestReadFailure(t *testing.T) {
	logger, logs := newTestLogger()
	ctx := context.Background()
	unreachable := fmt.Errorf("query: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")})

	if err := ReadFailure(ctx, logger, unreachable, errTestUnavailable, "test", "nvd CVE IDs"); !errors.Is(err, errTestUnavailable) {
		t.Errorf("an unreachable database = %v, want the sentinel", err)
	}
	if !strings.Contains(logs.String(), `"msg":"the test database cannot be reached; TEST requests answer 503"`) {
		t.Errorf("log %s lacks the unreachable line", logs.String())
	}

	logs.Reset()
	already := fmt.Errorf("get: %w", errTestUnavailable)
	if err := ReadFailure(ctx, logger, already, errTestUnavailable, "test", "x"); !errors.Is(err, already) || err.Error() != already.Error() {
		t.Errorf("an error that is already the sentinel = %v, want it as is", err)
	}
	if logs.Len() != 0 {
		t.Errorf("an already-classified error logged again: %s", logs.String())
	}

	boom := errors.New("syntax error")
	err := ReadFailure(ctx, logger, boom, errTestUnavailable, "test", "nvd CVE IDs")
	if err == nil || err.Error() != "read the nvd CVE IDs: syntax error" || !errors.Is(err, boom) {
		t.Errorf("another error = %v, want it wrapped as a read of nvd CVE IDs", err)
	}
}

// bound-serve-database-access design D6: a context error passes unchanged and
// unlogged, and overload (class 53, 57014) is a WARN and the sentinel, checked
// before unreachable, so a connect-time 53300 inside a ConnectError is
// "overloaded", not "cannot be reached".
func TestReadFailureOrder(t *testing.T) {
	ctx := context.Background()
	const overloaded = `"msg":"the test database is overloaded; TEST requests answer 503"`
	const unreachableMsg = "cannot be reached"

	for _, cerr := range []error{context.Canceled, context.DeadlineExceeded, fmt.Errorf("query: %w", context.Canceled)} {
		logger, logs := newTestLogger()
		if err := ReadFailure(ctx, logger, cerr, errTestUnavailable, "test", "x"); !errors.Is(err, cerr) || err.Error() != cerr.Error() {
			t.Errorf("context error %v came back as %v, want it unchanged", cerr, err)
		}
		if logs.Len() != 0 {
			t.Errorf("context error %v logged: %s", cerr, logs.String())
		}
	}

	for name, oerr := range map[string]error{
		"53300 inside a ConnectError": connectErrorWrapping(t, &pgconn.PgError{Code: "53300"}),
		"57014 statement timeout":     fmt.Errorf("query: %w", &pgconn.PgError{Code: "57014"}),
	} {
		logger, logs := newTestLogger()
		if err := ReadFailure(ctx, logger, oerr, errTestUnavailable, "test", "x"); !errors.Is(err, errTestUnavailable) {
			t.Errorf("%s = %v, want the sentinel", name, err)
		}
		line := logs.String()
		if strings.Count(line, "\n") != 1 || !strings.Contains(line, `"level":"WARN"`) || !strings.Contains(line, overloaded) {
			t.Errorf("%s: log %s, want one WARN line saying overloaded", name, line)
		}
		if strings.Contains(line, unreachableMsg) {
			t.Errorf("%s: log says the database cannot be reached: %s", name, line)
		}
	}

	logger, logs := newTestLogger()
	unreachable := fmt.Errorf("query: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")})
	if err := ReadFailure(ctx, logger, unreachable, errTestUnavailable, "test", "x"); !errors.Is(err, errTestUnavailable) {
		t.Errorf("unreachable = %v, want the sentinel", err)
	}
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || !strings.Contains(logs.String(), unreachableMsg) {
		t.Errorf("unreachable: log %s, want its ERROR line", logs.String())
	}
}

func TestOpenCause(t *testing.T) {
	if got := OpenCause(fmt.Errorf("outer with a dsn: %w", errors.New("inner"))); got != "inner" {
		t.Errorf("OpenCause of a wrapped error = %q, want inner", got)
	}
	if got := OpenCause(errors.New("flat")); got != "*errors.errorString" {
		t.Errorf("OpenCause of an unwrapped error = %q, want its type", got)
	}
}
