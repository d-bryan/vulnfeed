package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// Options configures a run.
type Options struct {
	// IngestDSN is the ingest role's connection string, without search_path.
	IngestDSN string
	// HTTPProxy is ingest.http_proxy; its credentials are redacted from
	// recorded errors and logs.
	HTTPProxy string
	// Logger receives the run's log lines.
	Logger *slog.Logger
	// Now returns the time recorded with each outcome; nil means time.Now.
	Now func() time.Time
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

// Result counts a run's outcome: items that succeeded and failed, sources
// that were busy (another run held them), and sources whose run stopped
// with an error of its own (harden-ingest-runs design D2).
type Result struct {
	Succeeded, Failed, Busy, Stopped int
}

// Add returns r plus o.
func (r Result) Add(o Result) Result {
	return Result{r.Succeeded + o.Succeeded, r.Failed + o.Failed, r.Busy + o.Busy, r.Stopped + o.Stopped}
}

// Run loads items of src one at a time, in order (spec ingest-runs), under
// the source's lock: when another run holds it, Run loads and records
// nothing and returns Result{Busy: 1}. A
// failed item is logged, recorded with its error and skipped; its rows stay
// as they were, because the upstream replaces an item's rows in its own
// transaction (design D13). Each outcome is recorded after Load returns.
//
// A panic inside Load, on the goroutine Run calls it from, is that item's
// failure: it is recorded as "load panicked: <value>" and logged with its
// stack (spec ingest-runs, "A panic while loading is an item failure";
// harden-ingest-runs design D3). A panic on a goroutine that the source or
// its upstream library starts itself cannot be recovered here and still
// ends the process.
//
// The returned error is for the run itself (no database to record outcomes
// in), not for a failed item.
func Run(ctx context.Context, src Source, items []Item, o Options) (Result, error) {
	log := o.Logger.With("source", src.Name())
	if len(items) == 0 {
		log.Info("nothing to ingest")
		return Result{}, nil
	}
	sourceDSN, err := db.SourceDSN(o.IngestDSN, src.Schema())
	if err != nil {
		return Result{}, err
	}
	conn, err := pgx.Connect(ctx, o.IngestDSN)
	if err != nil {
		return Result{}, fmt.Errorf("connect to %s: %w", db.Describe(o.IngestDSN), err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	// The same connection holds the source's lock for the whole run and
	// writes the outcomes.
	locked, err := tryLock(ctx, conn, src.Name())
	if err != nil {
		return Result{}, err
	}
	if !locked {
		log.Error("source is already being ingested by another run; nothing loaded")
		return Result{Busy: 1}, nil
	}
	defer unlock(context.WithoutCancel(ctx), conn, src.Name())

	redact := newRedactor(o.IngestDSN, o.HTTPProxy)
	version := src.UpstreamVersion()
	lv, reportsLoaded := src.(LoadedVersioner)
	// A source that reports what it loaded records nothing on failure, so
	// the version of the data still served is kept (design D7).
	failVersion := version
	if reportsLoaded {
		failVersion = ""
	}
	var res Result
	for _, it := range items {
		key := StatusKey(src.Name(), it)
		// A source's single unnamed item (msrc) is labelled by the source.
		label := it.String()
		if label == "" {
			label = src.Name()
		}
		start := time.Now()
		log.Info("loading item", "item", label)
		loadErr := loadItem(ctx, src, sourceDSN, it)
		at := o.now()
		if loadErr != nil {
			msg := redact(loadErr.Error())
			attrs := []any{"item", label, "duration", time.Since(start).String(), "error", msg}
			if pe, ok := errors.AsType[*panicError](loadErr); ok {
				attrs = append(attrs, "stack", redact(string(pe.stack)))
			}
			log.Error("item failed; skipped and flagged unavailable", attrs...)
			if err := status.RecordFailure(ctx, conn, key, at, failVersion, msg); err != nil {
				return res, err
			}
			res.Failed++
			continue
		}
		loaded := version
		if reportsLoaded {
			if v := lv.LoadedVersion(it); v != "" {
				loaded = v
			}
		}
		if err := status.RecordSuccess(ctx, conn, key, at, loaded); err != nil {
			return res, err
		}
		log.Info("item loaded", "item", label, "duration", time.Since(start).String())
		res.Succeeded++
	}
	return res, nil
}

// panicError is a panic recovered from Source.Load, with the stack of the
// goroutine that panicked.
type panicError struct {
	value any
	stack []byte
}

func (e *panicError) Error() string { return fmt.Sprintf("load panicked: %v", e.value) }

// loadItem calls src.Load and turns a panic in it into a *panicError
// (design D3). The source's own deferred calls, such as closing its
// upstream driver, run while the panic unwinds, before the recover.
func loadItem(ctx context.Context, src Source, sourceDSN string, it Item) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &panicError{value: r, stack: debug.Stack()}
		}
	}()
	return src.Load(ctx, sourceDSN, it)
}

// StatusKey is the status record key of an item: the status feed column
// holds the feed, or the family for family-and-release sources.
func StatusKey(source string, it Item) status.Key {
	feed := it.Feed
	if feed == "" {
		feed = it.Family
	}
	return status.Key{Source: source, Feed: feed, Release: it.Release}
}
