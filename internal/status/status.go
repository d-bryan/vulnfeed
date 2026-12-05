// Package status records the outcome of every ingest item and reports the
// state of every configured source, feed and release (spec source-status;
// add-ingest-framework design D4).
//
// The status files in <storage.dir>/status store outcomes only. States are
// derived when read, from the stored outcome, the configuration and the
// clock, so nothing is written when a threshold passes (spec ingest-runs,
// "Only ingest writes").
package status

import (
	"context"
	"time"
)

// State is an item's reported state.
type State string

// The states, as 04-DOMAIN-MODEL.md names them.
const (
	Disabled    State = "disabled"
	NeverLoaded State = "never-loaded"
	OK          State = "ok"
	Stale       State = "stale"
	Unavailable State = "unavailable"
)

// Item is one configured source, feed and release. Feed and Release are
// empty where they do not apply.
type Item struct {
	Source, Feed, Release string
	// Enabled is false when configuration turns the item off.
	Enabled bool
	// StaleAfter is the source's own threshold; zero means the global
	// stale_after (design D5).
	StaleAfter time.Duration
	// Published reports whether the item's data is published in storage.dir
	// and can be read: false and a nil error when nothing is published, an
	// error when what is published cannot be read. It is nil for a source
	// still on PostgreSQL. A source whose status moved to files before its
	// data did must not look healthy, and neither may one whose every lookup
	// answers 503, so a record without readable published data is
	// unavailable.
	Published func(context.Context) (bool, error)
}

// PublicError marks a Published error whose text /v1/sources may report as
// lastError, because it names no file, host or role. Any other Published
// error is logged, and lastError carries fixed text instead.
type PublicError struct {
	Err error
}

func (e *PublicError) Error() string { return e.Err.Error() }

func (e *PublicError) Unwrap() error { return e.Err }

// Record is the stored outcome of an item's loads.
type Record struct {
	Source, Feed, Release string
	// LastAttemptAt is when the last load finished, successfully or not.
	LastAttemptAt time.Time
	// LastSuccessAt is when the last successful load finished; zero if none.
	LastSuccessAt time.Time
	// LastError is the last load's error; empty if it succeeded.
	LastError string
	// UpstreamVersion is the upstream version of the data it holds: the data
	// revision for a source that reports one, such as msrc's commit SHA, and
	// the upstream library version otherwise (add-msrc-module O6). Empty if
	// unknown.
	UpstreamVersion string
}

// Key identifies one item's record. Feed and Release are empty where they do
// not apply.
type Key struct {
	Source, Feed, Release string
}

// String names the item for logs and errors: source, then feed and release
// where they apply.
func (k Key) String() string {
	s := k.Source
	for _, part := range []string{k.Feed, k.Release} {
		if part != "" {
			s += "/" + part
		}
	}
	return s
}

// Derive returns item's state from its stored record (nil when it has none),
// the global stale threshold and the current time. The first match wins:
// disabled, never-loaded, unavailable, stale, ok. A record whose item has a
// Published check that fails or says false is unavailable. Derive calls
// Published itself with ctx, so a caller that needs its result too passes a
// memoized copy (see list).
func Derive(ctx context.Context, item Item, rec *Record, global time.Duration, now time.Time) State {
	switch {
	case !item.Enabled:
		return Disabled
	case rec == nil:
		return NeverLoaded
	case rec.LastError != "":
		return Unavailable
	}
	if item.Published != nil {
		if ok, err := item.Published(ctx); err != nil || !ok {
			return Unavailable
		}
	}
	threshold := item.StaleAfter
	if threshold <= 0 {
		threshold = global
	}
	if now.Sub(rec.LastSuccessAt) > threshold {
		return Stale
	}
	return OK
}
