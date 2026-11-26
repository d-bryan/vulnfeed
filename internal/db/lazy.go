package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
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

	mu     sync.Mutex
	drv    D
	opened bool
}

// NewLazyDriver returns a driver handle for dsn that opens nothing yet.
// unavailable is the module's sentinel, returned while the driver cannot be
// opened.
func NewLazyDriver[D interface{ CloseDB() error }](dsn string, open func(string) (D, error), name string, unavailable error, logger *slog.Logger) *LazyDriver[D] {
	return &LazyDriver[D]{dsn: dsn, open: open, name: name, unavailable: unavailable, logger: logger}
}

// Get returns the open driver, opening it first if needed. A failed open
// logs its cause, returns the sentinel, and is retried on the next call; a
// successful one is kept. The open, which pings, runs under the handle's
// lock, so concurrent first callers share it.
func (l *LazyDriver[D]) Get() (D, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.opened {
		return l.drv, nil
	}
	drv, err := l.open(l.dsn)
	if err != nil {
		l.logger.Error("cannot open the "+l.name+" database; "+strings.ToUpper(l.name)+" requests answer 503 until it opens",
			"error", OpenCause(err))
		var zero D
		return zero, l.unavailable
	}
	l.drv, l.opened = drv, true
	return drv, nil
}

// Close closes the driver if it was opened; the next Get opens it again.
func (l *LazyDriver[D]) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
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

// Get returns the pool, creating it first if needed.
func (p *LazyPool) Get(ctx context.Context) (*pgxpool.Pool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pool != nil {
		return p.pool, nil
	}
	pool, err := pgxpool.New(ctx, p.dsn)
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
// in go-cve, go-cpe and goval), and keeps the driver's cause, which names
// neither. An unwrapped error is named by its type only.
func OpenCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("%T", err)
}
