package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"testing"
)

// newBatchDB is a build with one table. The tests bind the bare *sql.Tx
// where a module binds its sqlc Queries.
func newBatchDB(ctx context.Context, t *testing.T) *Build {
	t.Helper()
	b, err := NewBuild(ctx, t.TempDir(), "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Discard() })
	if _, err := b.DB.ExecContext(ctx, "CREATE TABLE t (x INTEGER PRIMARY KEY) STRICT"); err != nil {
		t.Fatal(err)
	}
	return b
}

func count(ctx context.Context, t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM t").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Every row lands, in transactions of at most size rows: rows that end a
// transaction, one left part full, and none at all.
func TestBatcherSplitsRows(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct{ rows, size, wantTx int }{
		{0, 3, 0},
		{1, 3, 1},
		{3, 3, 1},
		{4, 3, 2},
		{7, 1, 7},
		{10, 4, 3},
	} {
		t.Run(fmt.Sprintf("%d rows by %d", tc.rows, tc.size), func(t *testing.T) {
			b := newBatchDB(ctx, t)
			var txs []*sql.Tx
			bt := NewBatcher(b.DB, tc.size, func(tx *sql.Tx) *sql.Tx { return tx })
			defer bt.Rollback()
			for i := range tc.rows {
				tx, err := bt.Row(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Contains(txs, tx) {
					txs = append(txs, tx)
				}
				if _, err := tx.ExecContext(ctx, "INSERT INTO t (x) VALUES (?)", i); err != nil {
					t.Fatal(err)
				}
			}
			if err := bt.Commit(); err != nil {
				t.Fatal(err)
			}
			if len(txs) != tc.wantTx {
				t.Errorf("%d transactions, want %d", len(txs), tc.wantTx)
			}
			if got := count(ctx, t, b.DB); got != tc.rows {
				t.Errorf("%d rows stored, want %d", got, tc.rows)
			}
		})
	}
}

// A Rollback after a failed row drops the open transaction's rows and keeps
// the committed ones; a Rollback after Commit does nothing.
func TestBatcherRollback(t *testing.T) {
	ctx := t.Context()
	b := newBatchDB(ctx, t)
	bt := NewBatcher(b.DB, 2, func(tx *sql.Tx) *sql.Tx { return tx })
	for i := range 3 {
		tx, err := bt.Row(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO t (x) VALUES (?)", i); err != nil {
			t.Fatal(err)
		}
	}
	bt.Rollback()
	if got := count(ctx, t, b.DB); got != 2 {
		t.Errorf("%d rows after the rollback, want the first transaction's 2", got)
	}
	bt.Rollback()
	if err := bt.Commit(); err != nil {
		t.Errorf("Commit after Rollback = %v, want nil", err)
	}
}

// A cancelled context fails the next Row that opens a transaction.
func TestBatcherCancelled(t *testing.T) {
	b := newBatchDB(t.Context(), t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	bt := NewBatcher(b.DB, 2, func(tx *sql.Tx) *sql.Tx { return tx })
	defer bt.Rollback()
	if _, err := bt.Row(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Row on a cancelled context = %v, want context.Canceled", err)
	}
}

// The batch size the msrc, oval and cpe loads share (owned-sqlite-storage
// phase 3, carried from phase 2): 5,000 rows per build transaction.
func TestDefaultBatch(t *testing.T) {
	if DefaultBatch != 5000 {
		t.Errorf("DefaultBatch = %d, want 5000", DefaultBatch)
	}
}
