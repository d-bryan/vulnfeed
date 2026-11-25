package status

import (
	"testing"
	"time"
)

// Spec source-status, "Reported state is derived when read" and "Per-source
// stale threshold" (design D4, D5): every state, with a fixed clock.
func TestDerive(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	daysAgo := func(d int) time.Time { return now.Add(-time.Duration(d) * 24 * time.Hour) }
	const week = 7 * 24 * time.Hour

	loaded := func(d int) *Record {
		return &Record{LastAttemptAt: daysAgo(d), LastSuccessAt: daysAgo(d)}
	}
	failedAfterSuccess := &Record{LastAttemptAt: daysAgo(1), LastSuccessAt: daysAgo(3), LastError: "fetch failed"}
	failedNeverLoaded := &Record{LastAttemptAt: daysAgo(1), LastError: "fetch failed"}

	for _, tc := range []struct {
		name   string
		item   Item
		rec    *Record
		global time.Duration
		want   State
	}{
		{"disabled with recorded loads", Item{Enabled: false}, loaded(1), week, Disabled},
		{"disabled never loaded", Item{Enabled: false}, nil, week, Disabled},
		{"never loaded", Item{Enabled: true}, nil, week, NeverLoaded},
		{"unavailable after a success", Item{Enabled: true}, failedAfterSuccess, week, Unavailable},
		{"unavailable never loaded", Item{Enabled: true}, failedNeverLoaded, week, Unavailable},
		{"ok at 6 days", Item{Enabled: true}, loaded(6), week, OK},
		{"ok at exactly 7 days", Item{Enabled: true}, loaded(7), week, OK},
		{"stale at 8 days", Item{Enabled: true}, loaded(8), week, Stale},
		{"source threshold 30 days", Item{Enabled: true, StaleAfter: 30 * 24 * time.Hour}, loaded(8), week, OK},
		{"source threshold 0 falls back to global", Item{Enabled: true, StaleAfter: 0}, loaded(8), week, Stale},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Derive(tc.item, tc.rec, tc.global, now); got != tc.want {
				t.Errorf("Derive = %q, want %q", got, tc.want)
			}
		})
	}

	// An unavailable item keeps reporting its last success time.
	if failedAfterSuccess.LastSuccessAt.IsZero() {
		t.Error("the record lost its last success time")
	}
}
