package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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

// Result counts a run's outcome: items that succeeded and failed, and
// sources that were busy (another run held them).
type Result struct {
	Succeeded, Failed, Busy int
}

// Add returns r plus o.
func (r Result) Add(o Result) Result {
	return Result{r.Succeeded + o.Succeeded, r.Failed + o.Failed, r.Busy + o.Busy}
}

// Run loads items of src one at a time, in order (spec ingest-runs), under
// the source's lock: when another run holds it, Run loads and records
// nothing and returns Result{Busy: 1}. A
// failed item is logged, recorded with its error and skipped; its rows stay
// as they were, because the upstream replaces an item's rows in its own
// transaction (design D13). Each outcome is recorded after Load returns.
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
	var res Result
	for _, it := range items {
		key := StatusKey(src.Name(), it)
		start := time.Now()
		log.Info("loading item", "item", it.String())
		loadErr := src.Load(ctx, sourceDSN, it)
		at := o.now()
		if loadErr != nil {
			msg := redact(loadErr.Error())
			log.Error("item failed; skipped and flagged unavailable", "item", it.String(),
				"duration", time.Since(start).String(), "error", msg)
			if err := status.RecordFailure(ctx, conn, key, at, version, msg); err != nil {
				return res, err
			}
			res.Failed++
			continue
		}
		if err := status.RecordSuccess(ctx, conn, key, at, version); err != nil {
			return res, err
		}
		log.Info("item loaded", "item", it.String(), "duration", time.Since(start).String())
		res.Succeeded++
	}
	return res, nil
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

// newRedactor returns a function that removes the database password and the
// proxy's credentials from s (spec ingest-runs, "Recorded errors carry no
// secrets").
func newRedactor(ingestDSN, httpProxy string) func(string) string {
	var secrets []string
	if cfg, err := pgconn.ParseConfig(ingestDSN); err == nil && cfg.Password != "" {
		secrets = append(secrets, cfg.Password, url.QueryEscape(cfg.Password), url.PathEscape(cfg.Password))
	}
	if u, err := url.Parse(httpProxy); err == nil && u.User != nil {
		secrets = append(secrets, u.User.String())
		if p, ok := u.User.Password(); ok && p != "" {
			secrets = append(secrets, p, url.QueryEscape(p))
		}
	}
	return func(s string) string {
		for _, secret := range secrets {
			if secret != "" {
				s = strings.ReplaceAll(s, secret, "REDACTED")
			}
		}
		return s
	}
}

// RedactProxy returns httpProxy without its credentials, for logging.
func RedactProxy(httpProxy string) string {
	u, err := url.Parse(httpProxy)
	if err != nil || u.User == nil {
		return httpProxy
	}
	u.User = nil
	return u.String()
}
