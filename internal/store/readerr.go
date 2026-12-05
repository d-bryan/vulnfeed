package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// ReadOutcome maps err, the result of a request's read of an item's
// published generation (an Acquire and the queries on its handle), for a
// module's API (owned-sqlite-storage phase 3 ruling F12):
//   - nil: published, no error;
//   - ErrNotPublished: not published, no error; the item reads as empty or
//     not found, as a never-migrated schema did;
//   - when ctx has ended: the context error, kept so that errors.Is(err,
//     ctx.Err()) holds and the API answers 499. The driver may report the
//     interrupted query in its own words, so ctx is checked rather than err;
//   - anything else (a schema version this build cannot read, a generation
//     deleted or damaged by hand) means the item cannot be read until its
//     next publish: it is logged at ERROR with msg, attrs and the cause, and
//     returned wrapped in unavailable, the module's sentinel, which the API
//     answers 503.
func ReadOutcome(ctx context.Context, logger *slog.Logger, unavailable, err error, msg string, attrs ...any) (published bool, _ error) {
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, ErrNotPublished):
		return false, nil
	case ctx.Err() != nil:
		if !errors.Is(err, ctx.Err()) {
			err = fmt.Errorf("%w: %w", ctx.Err(), err)
		}
		return false, err
	}
	logger.ErrorContext(ctx, msg, append(attrs, "error", err)...)
	return false, fmt.Errorf("%w: %w", unavailable, err)
}
