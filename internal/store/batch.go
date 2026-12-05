package store

import (
	"context"
	"database/sql"
	"fmt"
)

// DefaultBatch is the rows per build transaction that the module loads use
// (msrc, oval, cpe): large enough that commits cost little, small enough
// that one transaction holds a bounded set of dirty pages. Each module keeps
// its own variable, initialised from it, so a test can cross a batch boundary
// with a small fixture.
const DefaultBatch = 5000

// Batcher spreads a build's inserts over transactions of at most size rows.
// One transaction per row is slow even with the journal off; one for a whole
// item would hold every dirty page of a large feed at once. Q is what a row
// is written through, such as a module's sqlc Queries bound to the
// transaction.
//
// A Batcher is not safe for concurrent use; a build has one connection.
type Batcher[Q any] struct {
	db   *sql.DB
	size int
	bind func(*sql.Tx) Q
	tx   *sql.Tx
	q    Q
	rows int
}

// NewBatcher returns a Batcher over db that commits every size rows and
// binds each transaction with bind. A size below 1 counts as 1.
func NewBatcher[Q any](db *sql.DB, size int, bind func(*sql.Tx) Q) *Batcher[Q] {
	return &Batcher[Q]{db: db, size: max(size, 1), bind: bind}
}

// Row returns what the next row is written through. It commits the open
// transaction once it holds size rows, and opens one when none is open.
func (b *Batcher[Q]) Row(ctx context.Context) (Q, error) {
	if b.tx != nil && b.rows == b.size {
		if err := b.Commit(); err != nil {
			var zero Q
			return zero, err
		}
	}
	if b.tx == nil {
		tx, err := b.db.BeginTx(ctx, nil)
		if err != nil {
			var zero Q
			return zero, fmt.Errorf("begin a build transaction: %w", err)
		}
		b.tx, b.q, b.rows = tx, b.bind(tx), 0
	}
	b.rows++
	return b.q, nil
}

// Commit commits the open transaction, if any. Call it once the last row is
// written.
func (b *Batcher[Q]) Commit() error {
	if b.tx == nil {
		return nil
	}
	tx := b.tx
	b.tx = nil
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit a build transaction: %w", err)
	}
	return nil
}

// Rollback abandons the open transaction, if any. It is safe to defer: after
// Commit it does nothing.
func (b *Batcher[Q]) Rollback() {
	if b.tx == nil {
		return
	}
	// The build is discarded after a failure; the error that caused it is
	// the one to report.
	_ = b.tx.Rollback()
	b.tx = nil
}
