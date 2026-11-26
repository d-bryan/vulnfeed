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
// An outcome that cannot be recorded fails its item, and the run goes on
// while its connection is usable (spec ingest-runs, "An unrecorded outcome
// fails the item"). When the connection is closed, the source's lock went
// with it, so Run loads no further item (spec ingest-runs, "A lost hold
// stops the source"; design D4).
//
// The returned error is for the run itself: it cannot connect, take or keep
// its lock, or record outcomes. The Result returned with it counts the
// source as Stopped (design D2), plus any items already loaded or failed.
func Run(ctx context.Context, src Source, items []Item, o Options) (Result, error) {
	log := o.Logger.With("source", src.Name())
	if len(items) == 0 {
		log.Info("nothing to ingest")
		return Result{}, nil
	}
	sourceDSN, err := db.SourceDSN(o.IngestDSN, src.Schema())
	if err != nil {
		return Result{Stopped: 1}, err
	}
	conn, err := connectLock(ctx, o.IngestDSN)
	if err != nil {
		return Result{Stopped: 1}, fmt.Errorf("connect to %s: %w", db.Describe(o.IngestDSN), err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	// The same connection holds the source's lock for the whole run and
	// writes the outcomes.
	locked, err := tryLock(ctx, conn, src.Name())
	if err != nil {
		return Result{Stopped: 1}, err
	}
	if !locked {
		log.Error("source is already being ingested by another run; nothing loaded")
		return Result{Busy: 1}, nil
	}
	defer unlock(context.WithoutCancel(ctx), conn, src.Name())

	// Logs keep the database location; the recorded error, which
	// /v1/sources serves, does not (design D6).
	redact, redactRecorded := newRedactors(o.IngestDSN, o.HTTPProxy)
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
			attrs := []any{"item", label, "duration", time.Since(start).String(), "error", redact(loadErr.Error())}
			if pe, ok := errors.AsType[*panicError](loadErr); ok {
				attrs = append(attrs, "stack", redact(string(pe.stack)))
			}
			log.Error("item failed; skipped and flagged unavailable", attrs...)
			res.Failed++
			if err := status.RecordFailure(ctx, conn, key, at, failVersion, redactRecorded(loadErr.Error())); err != nil {
				if stop := runStopped(ctx, conn, src.Name(), label, err); stop != nil {
					res.Stopped = 1
					return res, stop
				}
				log.Error("item outcome could not be recorded; counted as failed", "item", label,
					"error", redact(err.Error()))
			}
			continue
		}
		loaded := version
		if reportsLoaded {
			if v := lv.LoadedVersion(it); v != "" {
				loaded = v
			}
		}
		if err := status.RecordSuccess(ctx, conn, key, at, loaded); err != nil {
			res.Failed++
			if stop := runStopped(ctx, conn, src.Name(), label, err); stop != nil {
				res.Stopped = 1
				return res, stop
			}
			log.Error("item loaded but its outcome could not be recorded; counted as failed", "item", label,
				"duration", time.Since(start).String(), "error", redact(err.Error()))
			continue
		}
		log.Info("item loaded", "item", label, "duration", time.Since(start).String())
		res.Succeeded++
	}
	return res, nil
}

// connectLock opens the connection that holds the source's lock and writes
// its outcomes. It turns idle_session_timeout off for that session, so a
// database or role setting cannot end it, and release the lock, while an
// item loads and the connection sits idle (spec ingest-runs, "The hold
// outlasts an idle session"; design D5). The setting is user-settable, and
// 0 disables it.
func connectLock(ctx context.Context, ingestDSN string) (*pgx.Conn, error) {
	cfg, err := pgx.ParseConfig(ingestDSN)
	if err != nil {
		return nil, err
	}
	if cfg.RuntimeParams == nil {
		cfg.RuntimeParams = map[string]string{}
	}
	cfg.RuntimeParams["idle_session_timeout"] = "0"
	return pgx.ConnectConfig(ctx, cfg)
}

// runStopped returns the error that stops a run after a failed status write
// of item, or nil when the run can go on: its connection is still open,
// which means it still holds the source's lock, and ctx has not ended
// (design D4). pgx closes a connection itself after a network error or a
// FATAL server error, such as a terminated session.
func runStopped(ctx context.Context, conn *pgx.Conn, source, item string, err error) error {
	if conn.IsClosed() || ctx.Err() != nil {
		return fmt.Errorf("source %s: run stopped after item %s: %w", source, item, err)
	}
	return nil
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
