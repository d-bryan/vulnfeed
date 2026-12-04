// Package status records the outcome of every ingest item and reports the
// state of every configured source, feed and release (spec source-status;
// add-ingest-framework design D4).
//
// The table stores outcomes only. States are derived when read, from the
// stored outcome, the configuration and the clock, so nothing writes to the
// database when a threshold passes (spec ingest-runs, "Only ingest writes").
package status

import "time"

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
	// Published reports whether the item's data is published in storage.dir.
	// It is nil for a source still on PostgreSQL. A source whose status moved
	// to files before its data did must not look healthy, so a record
	// without published data is unavailable.
	Published func() (bool, error)
}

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

// Derive returns item's state from its stored record (nil when it has none),
// the global stale threshold and the current time. The first match wins:
// disabled, never-loaded, unavailable, stale, ok. A record whose item has a
// Published check that fails or says false is unavailable. Derive calls
// Published itself, so a caller that needs its result too passes a memoized
// copy (see list).
func Derive(item Item, rec *Record, global time.Duration, now time.Time) State {
	switch {
	case !item.Enabled:
		return Disabled
	case rec == nil:
		return NeverLoaded
	case rec.LastError != "":
		return Unavailable
	}
	if item.Published != nil {
		if ok, err := item.Published(); err != nil || !ok {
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
