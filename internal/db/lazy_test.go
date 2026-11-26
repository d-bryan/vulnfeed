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
	"time"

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
			got, err := l.Get(t.Context())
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

	if _, err := l.Get(t.Context()); !errors.Is(err, errTestUnavailable) {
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
	if got, err := l.Get(t.Context()); err != nil || got != drv {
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
	if _, err := l.Get(t.Context()); err != nil {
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
	if _, err := l.Get(t.Context()); err != nil || opens.Load() != 2 {
		t.Errorf("Get after Close = %v with %d opens, want a second open", err, opens.Load())
	}
}

// blockingOpen returns an open function that counts its calls and blocks
// until release is closed, then returns drv, or err when err is set.
func blockingOpen(opens *atomic.Int32, release <-chan struct{}, drv *fakeDriver, err error) func(string) (*fakeDriver, error) {
	return func(string) (*fakeDriver, error) {
		opens.Add(1)
		<-release
		if err != nil {
			return nil, err
		}
		return drv, nil
	}
}

// waitFor polls cond for up to 5 seconds.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// bound-serve-database-access design D3: callers that arrive during an open
// share it, outside the handle's lock.
func TestLazyDriverSharesOneOpen(t *testing.T) {
	logger, _ := newTestLogger()
	var opens atomic.Int32
	release := make(chan struct{})
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://x/vulnfeed", blockingOpen(&opens, release, drv, nil), "test", errTestUnavailable, logger)

	var wg sync.WaitGroup
	var started atomic.Int32
	for range 20 {
		wg.Go(func() {
			started.Add(1)
			got, err := l.Get(t.Context())
			if err != nil || got != drv {
				t.Errorf("Get = %v, %v; want the driver", got, err)
			}
		})
	}
	waitFor(t, "the open to start", func() bool { return opens.Load() == 1 && started.Load() == 20 })
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := opens.Load(); n != 1 {
		t.Errorf("opened %d times for 20 callers, want 1", n)
	}
}

// A caller whose context ends while the open blocks returns at once; the open
// finishes in its own goroutine and is kept.
func TestLazyDriverWaiterLeaves(t *testing.T) {
	logger, _ := newTestLogger()
	var opens atomic.Int32
	release := make(chan struct{})
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://x/vulnfeed", blockingOpen(&opens, release, drv, nil), "test", errTestUnavailable, logger)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, err := l.Get(ctx)
		done <- err
	}()
	waitFor(t, "the open to start", func() bool { return opens.Load() == 1 })
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Get after its context was cancelled = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not return within 1 s of its context being cancelled")
	}

	close(release)
	waitFor(t, "the open to be kept", func() bool {
		got, err := l.Get(t.Context())
		return err == nil && got == drv
	})
	if n := opens.Load(); n != 1 {
		t.Errorf("opened %d times, want the first open kept", n)
	}
}

// Close during an open: the late open closes what it opened and answers the
// sentinel; the next Get opens again.
func TestLazyDriverCloseDuringOpen(t *testing.T) {
	logger, _ := newTestLogger()
	var opens atomic.Int32
	release := make(chan struct{})
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://x/vulnfeed", blockingOpen(&opens, release, drv, nil), "test", errTestUnavailable, logger)

	done := make(chan error, 1)
	go func() {
		_, err := l.Get(t.Context())
		done <- err
	}()
	waitFor(t, "the open to start", func() bool { return opens.Load() == 1 })
	l.Close()
	close(release)
	if err := <-done; !errors.Is(err, errTestUnavailable) {
		t.Errorf("Get whose open finished after Close = %v, want the sentinel", err)
	}
	if n := drv.closed.Load(); n != 1 {
		t.Errorf("the late open's driver was closed %d times, want 1", n)
	}
	if _, err := l.Get(t.Context()); err != nil || opens.Load() != 2 {
		t.Errorf("Get after Close = %v with %d opens, want a second open", err, opens.Load())
	}
}

// An open that panics answers the sentinel, and the process lives: a panic in
// singleflight's DoChan would otherwise re-panic where nothing can recover it.
func TestLazyDriverOpenPanics(t *testing.T) {
	logger, logs := newTestLogger()
	l := NewLazyDriver("postgres://u:secret@x/vulnfeed", func(string) (*fakeDriver, error) {
		panic("upstream open blew up")
	}, "test", errTestUnavailable, logger)
	if _, err := l.Get(t.Context()); !errors.Is(err, errTestUnavailable) {
		t.Errorf("Get on a panicking open = %v, want the sentinel", err)
	}
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || strings.Contains(logs.String(), "secret") {
		t.Errorf("log %s, want an ERROR line naming no password", logs.String())
	}
}

// An open refused for lack of resources, such as the serve role at its
// connection limit (53300), is logged at WARN as overloaded, like a read
// (design D6), not as a database that cannot be opened; it still answers
// the sentinel, a 503.
func TestLazyDriverOverloadedOpen(t *testing.T) {
	logger, logs := newTestLogger()
	l := NewLazyDriver("postgres://u:secret@x/vulnfeed", func(dsn string) (*fakeDriver, error) {
		return nil, fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s, err: %w", dsn,
			&pgconn.PgError{Severity: "FATAL", Code: "53300", Message: "too many connections for role \"vulnfeed_serve\""})
	}, "test", errTestUnavailable, logger)
	if _, err := l.Get(t.Context()); !errors.Is(err, errTestUnavailable) {
		t.Fatalf("Get on an overloaded open = %v, want the sentinel", err)
	}
	line := logs.String()
	if strings.Count(line, "\n") != 1 || !strings.Contains(line, `"level":"WARN"`) ||
		!strings.Contains(line, `"msg":"the test database is overloaded; TEST requests answer 503"`) {
		t.Errorf("log %s, want one WARN line saying overloaded", line)
	}
	if strings.Contains(line, "cannot open") || strings.Contains(line, "secret") {
		t.Errorf("log %s says cannot open or leaks the password", line)
	}
}

// The failed-open line is logged once per attempt, not once per caller.
func TestLazyDriverFailedOpenLogsOnce(t *testing.T) {
	logger, logs := newTestLogger()
	var opens atomic.Int32
	release := make(chan struct{})
	l := NewLazyDriver("postgres://x/vulnfeed", blockingOpen(&opens, release, nil, fmt.Errorf("open: %w", errors.New("connection refused"))), "test", errTestUnavailable, logger)

	var wg sync.WaitGroup
	var started atomic.Int32
	for range 5 {
		wg.Go(func() {
			started.Add(1)
			if _, err := l.Get(t.Context()); !errors.Is(err, errTestUnavailable) {
				t.Errorf("Get = %v, want the sentinel", err)
			}
		})
	}
	waitFor(t, "the open to start", func() bool { return opens.Load() == 1 && started.Load() == 5 })
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := strings.Count(logs.String(), "cannot open the test database"); n != int(opens.Load()) {
		t.Errorf("%d failed-open lines for %d attempts, want one per attempt", n, opens.Load())
	}
}

// bound-serve-database-access design D4, O1: Do runs at most 8 upstream calls
// at once per driver, so gorm's pool holds at most 8 connections.
func TestLazyDriverDoBounds(t *testing.T) {
	logger, _ := newTestLogger()
	drv := &fakeDriver{}
	l := NewLazyDriver("postgres://x/vulnfeed", func(string) (*fakeDriver, error) { return drv, nil }, "test", errTestUnavailable, logger)

	var inFlight, peak atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			err := l.Do(t.Context(), func(d *fakeDriver) error {
				if d != drv {
					t.Error("Do passed another driver")
				}
				n := inFlight.Add(1)
				for {
					p := peak.Load()
					if n <= p || peak.CompareAndSwap(p, n) {
						break
					}
				}
				time.Sleep(5 * time.Millisecond)
				inFlight.Add(-1)
				return nil
			})
			if err != nil {
				t.Errorf("Do = %v", err)
			}
		})
	}
	wg.Wait()
	if p := peak.Load(); p > DriverCalls || p < 2 {
		t.Errorf("peak concurrent upstream calls = %d, want at most %d (and some concurrency)", p, DriverCalls)
	}
	if DriverCalls != 8 {
		t.Errorf("DriverCalls = %d, want 8 (design O1)", DriverCalls)
	}
}

// A caller whose context ends while every slot is busy returns ctx's error
// without running fn; fn's error comes back as it is.
func TestLazyDriverDoWaitsForSlot(t *testing.T) {
	logger, _ := newTestLogger()
	l := NewLazyDriver("postgres://x/vulnfeed", func(string) (*fakeDriver, error) { return &fakeDriver{}, nil }, "test", errTestUnavailable, logger)

	release := make(chan struct{})
	var busy sync.WaitGroup
	var holding atomic.Int32
	for range DriverCalls {
		busy.Go(func() {
			_ = l.Do(t.Context(), func(*fakeDriver) error {
				holding.Add(1)
				<-release
				return nil
			})
		})
	}
	waitFor(t, "every slot to be held", func() bool { return holding.Load() == DriverCalls })

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	ran := false
	if err := l.Do(ctx, func(*fakeDriver) error { ran = true; return nil }); !errors.Is(err, context.DeadlineExceeded) || ran {
		t.Errorf("Do with every slot busy = %v (fn ran: %v), want ctx's error and no call", err, ran)
	}
	close(release)
	busy.Wait()

	boom := errors.New("boom")
	if err := l.Do(t.Context(), func(*fakeDriver) error { return boom }); !errors.Is(err, boom) {
		t.Errorf("Do = %v, want fn's error", err)
	}
}

// Do on a driver that cannot open answers the sentinel and calls nothing.
func TestLazyDriverDoUnopenable(t *testing.T) {
	logger, _ := newTestLogger()
	l := NewLazyDriver("postgres://x/vulnfeed", func(string) (*fakeDriver, error) {
		return nil, fmt.Errorf("open: %w", errors.New("connection refused"))
	}, "test", errTestUnavailable, logger)
	ran := false
	if err := l.Do(t.Context(), func(*fakeDriver) error { ran = true; return nil }); !errors.Is(err, errTestUnavailable) || ran {
		t.Errorf("Do on an unopenable driver = %v (fn ran: %v), want the sentinel and no call", err, ran)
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
	// bound-serve-database-access design D5, O1: serve's pgx pools hold at
	// most 4 connections, whatever the CPU count.
	if n := a.Config().MaxConns; n != 4 || PoolConns != 4 {
		t.Errorf("pool MaxConns = %d (PoolConns %d), want 4", n, PoolConns)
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
