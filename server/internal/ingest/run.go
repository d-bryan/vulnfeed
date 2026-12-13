package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/status"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// Options configures a run.
type Options struct {
	// StorageDir is storage.dir: it holds every source's lock, status
	// records and generations.
	StorageDir string
	// CodeVersion is this binary's version, recorded in each published
	// generation.
	CodeVersion string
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
// the source's file lock in storage.dir: when another run holds it, Run
// loads and records nothing and returns Result{Busy: 1}. The lock is an
// flock on an open file, so a killed run releases it with its process.
//
// A failed item is logged, recorded with its error and skipped, and the
// data it had stays served: its build is discarded unpublished. Each
// outcome is recorded in <storage.dir>/status/<source>.json after the load
// returns.
//
// A panic inside a load, on the goroutine Run calls it from, is that item's
// failure: it is recorded as "load panicked: <value>" and logged with its
// stack (spec ingest-runs, "A panic while loading is an item failure";
// harden-ingest-runs design D3). A panic on a goroutine that the source or
// its upstream library starts itself cannot be recovered here and still
// ends the process.
//
// An outcome that cannot be recorded fails its item, and the run goes on
// (spec ingest-runs, "An unrecorded outcome fails the item"): unlike the
// advisory lock it replaces, a held file lock cannot be lost mid-run.
//
// The returned error is for the run itself: storage.dir cannot be created
// or written, or the source is misconfigured. The Result returned with it
// counts the source as Stopped (design D2).
func Run(ctx context.Context, src Source, items []Item, o Options) (Result, error) {
	log := o.Logger.With("source", src.Name())
	if len(items) == 0 {
		log.Info("nothing to ingest")
		return Result{}, nil
	}
	fs, ok := src.(FileSource)
	if !ok {
		return Result{Stopped: 1}, fmt.Errorf("source %s is not a file source", src.Name())
	}
	r := runner{src: src, file: fs, o: o, log: log}

	// The lock is taken first, so a fresh deployment's storage.dir is
	// created here, and one that cannot be is reported once, naming it.
	lock, ok, err := store.TryLock(o.StorageDir, src.Name())
	if err != nil {
		return Result{Stopped: 1}, fmt.Errorf("storage.dir %s: take the ingest lock of source %s: %w",
			o.StorageDir, src.Name(), err)
	}
	if !ok {
		log.Error("source is already being ingested by another run; nothing loaded")
		return Result{Busy: 1}, nil
	}
	defer func() {
		if err := lock.Unlock(); err != nil {
			log.Warn("release the ingest lock", "error", err.Error())
		}
	}()

	files := status.Files{Dir: filepath.Join(o.StorageDir, "status")}
	// Logs keep hosts and paths; the recorded error, which /v1/sources
	// serves, does not (design D6).
	redact, redactRecorded := newRedactors(o.HTTPProxy)
	lv, reportsLoaded := src.(LoadedVersioner)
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
		unchanged, loadErr := r.load(ctx, it, label)
		at := o.now()
		if loadErr != nil {
			attrs := []any{"item", label, "duration", time.Since(start).String(), "error", redact(loadErr.Error())}
			if pe, ok := errors.AsType[*panicError](loadErr); ok {
				attrs = append(attrs, "stack", redact(string(pe.stack)))
			}
			log.Error("item failed; skipped and flagged unavailable", attrs...)
			res.Failed++
			if err := files.RecordFailure(key, at, redactRecorded(loadErr.Error())); err != nil {
				log.Error("item outcome could not be recorded; counted as failed", "item", label,
					"error", redact(err.Error()))
			}
			continue
		}
		loaded := src.UpstreamVersion()
		if reportsLoaded {
			if v := lv.LoadedVersion(it); v != "" {
				loaded = v
			}
		}
		if err := files.RecordSuccess(key, at, loaded); err != nil {
			res.Failed++
			log.Error("item loaded but its outcome could not be recorded; counted as failed", "item", label,
				"duration", time.Since(start).String(), "error", redact(err.Error()))
			continue
		}
		msg := "item loaded"
		if unchanged {
			msg = "item unchanged; published data kept"
		}
		log.Info(msg, "item", label, "duration", time.Since(start).String())
		res.Succeeded++
	}
	return res, nil
}

// runner loads the items of one source.
type runner struct {
	src  Source
	file FileSource
	o    Options
	log  *slog.Logger
}

// panicError is a panic recovered from a load, with the stack of the
// goroutine that panicked.
type panicError struct {
	value any
	stack []byte
}

func (e *panicError) Error() string { return fmt.Sprintf("load panicked: %v", e.value) }

// load loads one item and turns a panic in it into a *panicError (design
// D3). The source's own deferred calls, such as closing its upstream
// driver, and loadFile's discard of the build run while the panic unwinds,
// before the recover. unchanged reports a FileSource's ErrUnchanged, which
// is a success.
func (r runner) load(ctx context.Context, it Item, label string) (unchanged bool, err error) {
	defer func() {
		if v := recover(); v != nil {
			unchanged, err = false, &panicError{value: v, stack: debug.Stack()}
		}
	}()
	err = r.loadFile(ctx, it, label)
	if errors.Is(err, ErrUnchanged) {
		return true, nil
	}
	return false, err
}

// loadFile builds a new generation of it and publishes it. Every path that
// does not publish discards the build, so the generation CURRENT names stays
// and no temporary file is left behind.
func (r runner) loadFile(ctx context.Context, it Item, label string) error {
	storeItem := r.file.StoreItem(it)
	b, err := store.NewBuild(ctx, r.o.StorageDir, r.src.Name(), storeItem)
	if err != nil {
		return err
	}
	b.Warn = func(msg string, args ...any) {
		r.log.Warn(msg, append([]any{"item", label}, args...)...)
	}
	published := false
	defer func() {
		if published {
			return
		}
		if derr := b.Discard(); derr != nil {
			b.Warn("discard the unpublished build", "error", derr.Error())
		}
	}()
	m, err := r.file.LoadFile(ctx, b, it)
	if err != nil {
		return err
	}
	m.Module = r.src.Name()
	m.Item = storeItem
	m.SchemaVersion = r.file.SchemaVersion()
	m.CodeVersion = r.o.CodeVersion
	m.LoadedAt = r.o.now()
	if err := b.Publish(ctx, m); err != nil {
		return err
	}
	published = true
	return nil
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
