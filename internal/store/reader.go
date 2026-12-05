package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sync/singleflight"
)

// readConns is the size of a generation's read pool.
const readConns = 4

// testHook is a test seam, nil in production. The tests set it to interleave a
// publish at the points where Acquire is exposed to one, which no scheduler
// can hit deterministically: "current-read" (after CURRENT is read, before the
// generation is opened), "stat" (after the file is found, before it is opened)
// and "joined" (after an open finished, before the caller takes its reference).
// "open" is also called, once per attempt to open a generation, so a test can
// count the attempts, and "open-failed", when Acquire is about to record a
// failed open.
var testHook func(point string)

func hook(point string) {
	if testHook != nil {
		testHook(point)
	}
}

var errReaderClosed = errors.New("store reader is closed")

// errSuperseded tells Acquire that CURRENT moved while it opened a
// generation, so it must read CURRENT again.
var errSuperseded = errors.New("generation superseded while opening")

// deterministicError marks an open failure that a retry on the same file would
// repeat, so Reader may remember it. It keeps the wrapped error's message.
type deterministicError struct{ err error }

func (e *deterministicError) Error() string { return e.err.Error() }
func (e *deterministicError) Unwrap() error { return e.err }

// SchemaError reports that an item's published data has a schema version
// other than the one this build of vulnfeed reads.
type SchemaError struct {
	Item       string
	Have, Want int
}

func (e *SchemaError) Error() string {
	return fmt.Sprintf("%s: data schema version %d, this vulnfeed reads %d: run vulnfeed ingest",
		e.Item, e.Have, e.Want)
}

// Handle is a request's hold on one generation. Q holds whatever the
// Reader's prepare function built over the generation's database. The caller
// must call Release when the request is done.
type Handle[Q any] struct {
	Q    Q
	Meta Meta
	// Installed numbers the generation in the order this Reader installed
	// it, from 1. The Reader installs only what CURRENT names, under its
	// lock, so a higher number is a later publish; generation names are no
	// such order, since two publishes in one second sort by their random
	// suffix. The numbers belong to this Reader alone.
	Installed uint64

	r    *Reader[Q]
	g    *openGeneration[Q]
	once sync.Once
}

// Release gives the handle's hold back. The last release of a generation that
// has been replaced closes its database. It is safe to call more than once.
func (h *Handle[Q]) Release() {
	h.once.Do(func() { h.r.unref(h.g) })
}

// openGeneration is one generation opened read-only. refs is guarded by the
// owning Reader's mutex.
type openGeneration[Q any] struct {
	name      string
	db        *sql.DB
	q         Q
	meta      Meta
	installed uint64 // set once, under the Reader's mutex, before any handle sees it
	refs      int
	closed    bool
}

// Reader serves reads of one item's current generation. It follows CURRENT:
// each Acquire opens the newly published generation when there is one, while
// handles taken earlier keep reading the generation they started on.
type Reader[Q any] struct {
	dir     string
	item    string
	schema  int
	prepare func(context.Context, *sql.DB) (Q, error)

	opening singleflight.Group

	mu       sync.Mutex // guards the fields below and every generation's refs and closed
	open     *openGeneration[Q]
	closed   bool
	installs uint64 // generations installed so far; the last one's Handle.Installed
	// failed remembers the last deterministic open failure, so a generation that
	// cannot be opened is not reopened by every request while CURRENT names it.
	failed struct {
		name string
		err  error
	}
}

// NewReader returns a Reader for one item. schema is the data schema version
// this build reads; prepare builds the caller's query handle (typically sqlc
// queries) over a freshly opened read-only database.
func NewReader[Q any](root, source, item string, schema int, prepare func(context.Context, *sql.DB) (Q, error)) *Reader[Q] {
	return &Reader[Q]{dir: ItemDir(root, source, item), item: item, schema: schema, prepare: prepare}
}

// Acquire returns a handle on the generation CURRENT names, opening it first
// if it is not the open one. It returns ErrNotPublished when the item has no
// CURRENT, and a *SchemaError when the generation's schema version differs
// from the Reader's.
func (r *Reader[Q]) Acquire(ctx context.Context) (*Handle[Q], error) {
	retried := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name, err := readCurrent(r.dir)
		if err != nil {
			if errors.Is(err, ErrNotPublished) {
				r.dropStale("", nil)
			}
			return nil, err
		}
		hook("current-read")
		g, err := r.acquireNamed(ctx, name)
		switch {
		case err == nil:
			return &Handle[Q]{Q: g.q, Meta: g.meta, Installed: g.installed, r: r, g: g}, nil
		case errors.Is(err, errSuperseded):
			continue
		case errors.Is(err, os.ErrNotExist) && !retried:
			// Two publishes in quick succession can delete the file named by
			// a CURRENT read just before. Read CURRENT once more; it then
			// names a newer generation, or the error stands.
			retried = true
			continue
		default:
			hook("open-failed")
			// A caller that gave up says nothing about the generation.
			if ctx.Err() == nil {
				r.dropStale(name, err)
			}
			return nil, err
		}
	}
}

// dropStale drops the Reader's own reference to the open generation when
// CURRENT no longer names it, so a generation that is no longer served closes
// as soon as its last handle is released. CURRENT is read again under r.mu, as
// openAndInstall does, so a stale read can never drop a newer generation. A
// missing or unreadable CURRENT counts as naming something else.
//
// A non-nil err is the failure of opening the generation called name. It is
// remembered, in the same critical section as the drop, when a retry would
// repeat it: a failure that may pass, such as running out of file descriptors,
// is not kept. It is also not kept when name has been installed meanwhile by
// another caller's open, because the generation is then healthy.
func (r *Reader[Q]) dropStale(name string, err error) {
	r.mu.Lock()
	g := r.open
	var drop bool
	if g != nil {
		if cur, curErr := readCurrent(r.dir); curErr != nil || cur != g.name {
			r.open = nil
			g.refs--
			drop = g.refs == 0 && !g.closed
			if drop {
				g.closed = true
			}
		}
	}
	if err != nil && (r.open == nil || r.open.name != name) && cacheable(err) {
		r.failed.name, r.failed.err = name, err
	}
	r.mu.Unlock()
	if drop {
		closeDB(g.db)
	}
}

// cacheable reports whether err is a failure that opening the same generation
// again would repeat.
func cacheable(err error) bool {
	var (
		se *SchemaError
		de *deterministicError
	)
	return errors.As(err, &se) || errors.As(err, &de) || errors.Is(err, os.ErrNotExist)
}

// acquireNamed returns the generation called name with one more reference
// held for the caller.
func (r *Reader[Q]) acquireNamed(ctx context.Context, name string) (*openGeneration[Q], error) {
	for {
		if g, err := r.ref(name); g != nil || err != nil {
			return g, err
		}
		// The open generation is not name. Concurrent callers share one open.
		// It runs on a context that outlives this caller, so one caller's
		// cancellation does not fail the others.
		ch := r.opening.DoChan(name, func() (any, error) {
			return r.openAndInstall(context.WithoutCancel(ctx), name)
		})
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case res := <-ch:
			if res.Err != nil {
				return nil, res.Err
			}
			g := res.Val.(*openGeneration[Q]) //nolint:forcetypeassert // the func above returns only this type
			hook("joined")
			r.mu.Lock()
			// The generation may have been replaced and fully released
			// between the open and this lock.
			if g.closed {
				r.mu.Unlock()
				continue
			}
			g.refs++
			r.mu.Unlock()
			return g, nil
		}
	}
}

// ref takes a reference on the open generation when it is name. It returns
// nil, nil when it is not.
func (r *Reader[Q]) ref(name string) (*openGeneration[Q], error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, errReaderClosed
	}
	if r.failed.err != nil && r.failed.name == name {
		return nil, r.failed.err
	}
	if r.open == nil || r.open.name != name {
		return nil, nil //nolint:nilnil // nil, nil means "not open": the caller opens it
	}
	r.open.refs++
	return r.open, nil
}

// openAndInstall opens, checks and prepares the generation called name, then
// makes it the open one if CURRENT still names it. The Reader's own reference
// is the one the returned generation holds.
func (r *Reader[Q]) openAndInstall(ctx context.Context, name string) (*openGeneration[Q], error) {
	g, err := r.openGeneration(ctx, name)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	// Reading CURRENT under r.mu is deliberate: the check and the swap are one
	// step, so a slower open of an older generation can never be installed
	// over a newer one. The read runs only here, on the install path; the ref
	// hot path never touches the file system.
	cur, curErr := readCurrent(r.dir)
	if r.closed || curErr != nil || cur != name {
		closed := r.closed
		r.mu.Unlock()
		closeDB(g.db)
		if closed {
			return nil, errReaderClosed
		}
		return nil, errSuperseded
	}
	old := r.open
	r.installs++
	g.installed = r.installs
	r.open = g
	r.failed.name, r.failed.err = "", nil
	g.refs = 1
	var drop bool
	if old != nil {
		old.refs--
		drop = old.refs == 0
		if drop {
			old.closed = true
		}
	}
	r.mu.Unlock()
	if drop {
		closeDB(old.db)
	}
	return g, nil
}

// openGeneration opens the file called name read-only with every pooled
// connection already connected, then reads and checks its meta row and runs
// prepare.
func (r *Reader[Q]) openGeneration(ctx context.Context, name string) (*openGeneration[Q], error) {
	hook("open")
	path := filepath.Join(r.dir, name)
	// The driver reports a missing file only as a generic open failure, so
	// stat first to give Acquire an error it can tell from a corrupt file.
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("open generation %s: %w", path, err)
	}
	hook("stat")
	db, err := sql.Open(Driver, fileURI(path, "mode=ro&immutable=1"))
	if err != nil {
		return nil, fmt.Errorf("open generation %s: %w", path, err)
	}
	db.SetMaxOpenConns(readConns)
	db.SetMaxIdleConns(readConns)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	if err := preconnect(ctx, db); err != nil {
		closeDB(db)
		// The file can be unlinked between the stat and the connect, and the
		// driver then reports only "unable to open database file". Stat again
		// so that Acquire's retry sees a not-exist error.
		if _, statErr := os.Stat(path); statErr != nil {
			err = errors.Join(statErr, err)
		}
		return nil, fmt.Errorf("open generation %s: %w", path, err)
	}
	m, err := readMeta(ctx, db)
	if err != nil {
		closeDB(db)
		return nil, &deterministicError{fmt.Errorf("%s: %w", path, err)}
	}
	if m.SchemaVersion != r.schema {
		closeDB(db)
		return nil, &SchemaError{Item: r.item, Have: m.SchemaVersion, Want: r.schema}
	}
	q, err := r.prepare(ctx, db)
	if err != nil {
		closeDB(db)
		return nil, &deterministicError{fmt.Errorf("prepare %s: %w", path, err)}
	}
	return &openGeneration[Q]{name: name, db: db, q: q, meta: m}, nil
}

// preconnect opens every connection the pool may hold, now. A later ingest
// removes generations that a live handle may still be reading. An open file
// descriptor keeps reading an unlinked file on Unix, but database/sql opens
// pool connections lazily, and one opened after the unlink would fail.
func preconnect(ctx context.Context, db *sql.DB) error {
	conns := make([]*sql.Conn, 0, readConns)
	defer func() {
		for _, c := range conns {
			_ = c.Close() // returns the connection to the pool; it cannot fail usefully
		}
	}()
	for range readConns {
		c, err := db.Conn(ctx)
		if err != nil {
			return err
		}
		conns = append(conns, c)
		if err := c.PingContext(ctx); err != nil {
			return err
		}
	}
	return nil
}

// unref drops one reference and closes the generation's database when none
// remain.
func (r *Reader[Q]) unref(g *openGeneration[Q]) {
	r.mu.Lock()
	g.refs--
	drop := g.refs == 0 && !g.closed
	if drop {
		g.closed = true
	}
	r.mu.Unlock()
	if drop {
		closeDB(g.db)
	}
}

// Check reports whether the item can be read: nil when it is not published
// yet, otherwise the error an Acquire would return. /readyz uses it.
func (r *Reader[Q]) Check(ctx context.Context) error {
	h, err := r.Acquire(ctx)
	if errors.Is(err, ErrNotPublished) {
		return nil
	}
	if err != nil {
		return err
	}
	h.Release()
	return nil
}

// Close drops the Reader's hold on the open generation and makes later
// Acquire calls fail. Handles already taken stay valid until released.
func (r *Reader[Q]) Close() error {
	r.mu.Lock()
	r.closed = true
	g := r.open
	r.open = nil
	r.mu.Unlock()
	if g != nil {
		r.unref(g)
	}
	return nil
}

// closeDB closes a read-only database. A close error loses no data, and
// there is no caller to report it to.
func closeDB(db *sql.DB) { _ = db.Close() }
