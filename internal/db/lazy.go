package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/semaphore"
	"golang.org/x/sync/singleflight"
)

// The lazy handles serve's source stores share (lift-shared-module-code
// design D3). Nothing opens until a request needs it, so serve starts while
// PostgreSQL is down, and a failed open is retried by the next request
// (add-cve-module design D4). name is the source's schema, such as "cve":
// messages say "the cve database" and "CVE requests".

// LazyDriver holds one upstream driver, opened on first use through open,
// the module's own read-only opener (its linknamed newDB plus OpenDB;
// ADR-001, spike S4 decision D1). D is the module's upstream db.DB; the
// constraint names no upstream type.
type LazyDriver[D interface{ CloseDB() error }] struct {
	dsn         string
	open        func(dsn string) (D, error)
	name        string
	unavailable error
	logger      *slog.Logger

	// opens joins concurrent callers onto one open per generation, run
	// outside mu (bound-serve-database-access design D3).
	opens singleflight.Group

	// mu guards the fields below; it is held only for the fast-path read,
	// storing a finished open, and Close.
	mu     sync.Mutex
	drv    D
	opened bool
	// gen counts Closes. An open started in an earlier generation finished
	// after a Close, so it closes what it opened instead of keeping it.
	gen uint64

	// calls bounds the upstream calls running at once through Do.
	calls *semaphore.Weighted
}

// DriverCalls bounds the upstream calls one LazyDriver runs at once through
// Do, and so the connections upstream's gorm pool can hold: the upstream db
// packages start no goroutines and serve's reads open no transaction, so one
// call holds at most one connection (bound-serve-database-access design D4,
// O1). It equals the CVE batch fan-out, so one batch still runs at full
// width. A constant, not configuration (design O2).
const DriverCalls = 8

// NewLazyDriver returns a driver handle for dsn that opens nothing yet.
// unavailable is the module's sentinel, returned while the driver cannot be
// opened.
func NewLazyDriver[D interface{ CloseDB() error }](dsn string, open func(string) (D, error), name string, unavailable error, logger *slog.Logger) *LazyDriver[D] {
	return &LazyDriver[D]{
		dsn: dsn, open: open, name: name, unavailable: unavailable, logger: logger,
		calls: semaphore.NewWeighted(DriverCalls),
	}
}

// Do runs fn with the open driver once one of DriverCalls slots is free, the
// way every serve read reaches upstream (design D4). Waiting for the open or
// a slot ends with ctx, returning ctx's error without calling fn; fn itself
// takes no context, because upstream's reads take none, so a call that has
// started runs to its end. fn must not call Do: a request then never holds
// one slot while waiting for another. Masking, mapping and filtering belong
// after Do returns, so the slot covers only the upstream call.
func (l *LazyDriver[D]) Do(ctx context.Context, fn func(D) error) error {
	// A caller that has already gone, such as an errgroup worker whose
	// sibling failed, starts no open.
	if err := ctx.Err(); err != nil {
		return err
	}
	drv, err := l.Get(ctx)
	if err != nil {
		return err
	}
	if err := l.calls.Acquire(ctx, 1); err != nil {
		return err
	}
	defer l.calls.Release(1)
	return fn(drv)
}

// Get returns the open driver, opening it first if needed. A failed open
// logs its cause once, returns the sentinel, and is retried on the next
// call; a successful one is kept. The open, which pings and takes no
// context, runs outside the handle's lock through singleflight, so
// concurrent first callers share it, and a caller whose ctx ends stops
// waiting with ctx's error while the open finishes in its own goroutine
// (bound-serve-database-access design D3).
func (l *LazyDriver[D]) Get(ctx context.Context) (D, error) {
	l.mu.Lock()
	if l.opened {
		drv := l.drv
		l.mu.Unlock()
		return drv, nil
	}
	gen := l.gen
	l.mu.Unlock()

	ch := l.opens.DoChan(strconv.FormatUint(gen, 10), func() (any, error) { return l.openGen(gen) })
	var zero D
	select {
	case r := <-ch:
		if r.Err != nil {
			return zero, r.Err
		}
		return r.Val.(D), nil //nolint:forcetypeassert // openGen returns a D whenever its error is nil
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}

// openGen opens the driver for generation gen and keeps it, unless a Close
// has started a later generation meanwhile: then it closes what it opened
// and returns the sentinel. A panic in the open is recovered here, because
// singleflight's DoChan re-panics it on a goroutine nothing can recover.
func (l *LazyDriver[D]) openGen(gen uint64) (drv D, err error) {
	var zero D
	defer func() {
		if r := recover(); r != nil {
			// The panic value is not logged: it may repeat the DSN, password
			// included, as upstream's open errors do.
			l.logger.Error("opening the "+l.name+" database panicked; "+strings.ToUpper(l.name)+" requests answer 503 until it opens",
				"panic", fmt.Sprintf("%T", r), "stack", string(debug.Stack()))
			drv, err = zero, l.unavailable
		}
	}()

	l.mu.Lock()
	if l.opened && l.gen == gen {
		// An open of this generation finished between Get's check and this
		// flight starting.
		drv = l.drv
		l.mu.Unlock()
		return drv, nil
	}
	l.mu.Unlock()

	opened, err := l.open(l.dsn)
	switch {
	case err != nil && IsOverloaded(err):
		// Refused for lack of resources, such as the serve role at its
		// connection limit: overload, as ReadFailure classifies it
		// (bound-serve-database-access design D6).
		l.logger.Warn("the "+l.name+" database is overloaded; "+strings.ToUpper(l.name)+" requests answer 503",
			"error", OpenCause(err))
		return zero, l.unavailable
	case err != nil:
		l.logger.Error("cannot open the "+l.name+" database; "+strings.ToUpper(l.name)+" requests answer 503 until it opens",
			"error", OpenCause(err))
		return zero, l.unavailable
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.gen != gen {
		if cerr := opened.CloseDB(); cerr != nil {
			l.logger.Warn("close the "+l.name+" database", "error", OpenCause(cerr))
		}
		return zero, l.unavailable
	}
	l.drv, l.opened = opened, true
	return opened, nil
}

// Close closes the driver if it was opened, and makes an open still running
// close what it opens; the next Get opens it again.
func (l *LazyDriver[D]) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gen++
	if !l.opened {
		return
	}
	if err := l.drv.CloseDB(); err != nil {
		l.logger.Warn("close the "+l.name+" database", "error", OpenCause(err))
	}
	var zero D
	l.drv, l.opened = zero, false
}

// LazyPool holds the pgx pool for a module's own narrow reads, created on
// first use. pgxpool connects lazily, so creating it never fails on an
// unreachable database; the first query does.
type LazyPool struct {
	dsn  string
	name string

	mu   sync.Mutex
	pool *pgxpool.Pool
}

// NewLazyPool returns a pool handle for dsn that opens nothing yet.
func NewLazyPool(dsn, name string) *LazyPool {
	return &LazyPool{dsn: dsn, name: name}
}

// PoolConns caps every pgx pool serve opens: each module's LazyPool and the
// serve pool. pgxpool's own default grows with the CPU count, so without it
// serve's ceiling of 1 x DriverCalls + 2 x PoolConns = 16 connections (the
// cve driver and pool plus serve's own pool; msrc, oval and cpe read files),
// under the serve role's limit of 50, would not be fixed
// (bound-serve-database-access design D5, O1). It is set in code, not in
// the DSN: serve_dsn also reaches upstream's gorm.Open, which forwards a
// pool_max_conns it does not know to the server (design O2).
const PoolConns = 4

// PoolConfig parses dsn into a pgx pool configuration capped at PoolConns.
func PoolConfig(dsn string) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = PoolConns
	return cfg, nil
}

// Get returns the pool, creating it first if needed.
func (p *LazyPool) Get(ctx context.Context) (*pgxpool.Pool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pool != nil {
		return p.pool, nil
	}
	cfg, err := PoolConfig(p.dsn)
	if err != nil {
		// The DSN parsed when the store was built; this is not expected.
		// pgx's parse errors never repeat the password.
		return nil, fmt.Errorf("open the %s read pool: %w", p.name, err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		// The DSN parsed when the store was built; this is not expected.
		return nil, fmt.Errorf("open the %s read pool: %w", p.name, err)
	}
	p.pool = pool
	return pool, nil
}

// Opened reports whether the pool has been created and not closed since:
// tests use it to show that a store opened nothing.
func (p *LazyPool) Opened() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pool != nil
}

// Close closes the pool if it was created.
func (p *LazyPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pool != nil {
		p.pool.Close()
		p.pool = nil
	}
}

// ReadFailure classifies a failed read the same way in every module, in this
// order (bound-serve-database-access design D6):
//   - a context error passes unchanged and unlogged: the caller went away,
//     and api.ReadError decides what that answers;
//   - an error that already is the module's sentinel passes as it is;
//   - an overloaded database (IsOverloaded) is logged at WARN and becomes the
//     sentinel (a 503), also for a connect-time 53300, which is checked here
//     before it could count as unreachable;
//   - an unreachable database is logged at ERROR and becomes the sentinel;
//   - anything else is wrapped as a failed read of what, such as "nvd CVE
//     IDs" (a 500 whose body hides it).
//
// pgx's messages name host and user, never a password.
func ReadFailure(ctx context.Context, logger *slog.Logger, err, unavailable error, name, what string) error {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err
	case errors.Is(err, unavailable):
		return err
	case IsOverloaded(err):
		logger.WarnContext(ctx, "the "+name+" database is overloaded; "+strings.ToUpper(name)+" requests answer 503", "error", err)
		return unavailable
	case IsUnreachable(err):
		logger.ErrorContext(ctx, "the "+name+" database cannot be reached; "+strings.ToUpper(name)+" requests answer 503", "error", err)
		return unavailable
	}
	return fmt.Errorf("read the %s: %w", what, err)
}

// OpenCause drops an upstream open error's outer message, which repeats the
// DSN with its password ("Failed to open DB. dbtype: %s, dbpath: %s, err: %w"
// in go-cve and go-cpe), and keeps the driver's cause, which names
// neither. An unwrapped error is named by its type only.
func OpenCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("%T", err)
}
