package status

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// SourceStatus is one configured source, feed and release, as
// GET /v1/sources reports it (04-DOMAIN-MODEL.md SourceStatus).
type SourceStatus struct {
	Source  string `json:"source" doc:"Source name, such as cve."`
	Feed    string `json:"feed,omitempty" doc:"Feed, or OVAL family; absent where it does not apply."`
	Release string `json:"release,omitempty" doc:"Release; absent where it does not apply."`
	Enabled bool   `json:"enabled" doc:"Whether configuration enables the item."`
	Status  State  `json:"status" enum:"disabled,never-loaded,ok,stale,unavailable" doc:"Derived when read: disabled, never-loaded, unavailable (last load failed), stale (last success older than the stale threshold) or ok."`

	LastSuccessAt   *time.Time `json:"lastSuccessAt,omitempty" doc:"When the last successful load finished."`
	LastAttemptAt   *time.Time `json:"lastAttemptAt,omitempty" doc:"When the last load finished, successfully or not."`
	LastError       string     `json:"lastError,omitempty" doc:"The last load's error, when it failed."`
	UpstreamVersion string     `json:"upstreamVersion,omitempty" doc:"Upstream version of the data served: the data commit for msrc, the upstream library version for other sources. Absent when unknown."`
}

// SourceList is the body of GET /v1/sources: every configured item, in a
// fixed order, unpaged (design D10).
type SourceList struct {
	Items []SourceStatus `json:"items" doc:"One entry per configured item of every known source."`
}

type sourceListOutput struct {
	Body SourceList
}

// Endpoint holds what GET /v1/sources needs.
type Endpoint struct {
	// Items lists every configured item of every known source, in order.
	Items []Item
	// StaleAfter is the global stale threshold (stale_after).
	StaleAfter time.Duration
	// List reads the stored records. Nil, as in `spec`, means nothing to
	// read: the endpoint answers 503.
	List func(context.Context) ([]Record, error)
	// Now returns the current time; nil means time.Now.
	Now func() time.Time
	// Logger receives the cause of a failed read, which the 503 body does
	// not carry. Nil discards, as in `spec`.
	Logger *slog.Logger
}

// Register returns the registration of GET /v1/sources (`listSources`, tag
// meta; spec source-status). cmd/vulnfeed passes it to internal/api.New.
// Reading writes nothing (spec ingest-runs, "Only ingest writes").
func Register(e Endpoint) func(huma.API) {
	logger := e.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(a huma.API) {
		huma.Register(a, huma.Operation{
			OperationID: "listSources",
			Method:      http.MethodGet,
			Path:        "/v1/sources",
			Summary:     "List sources",
			Description: "Returns the status of every configured source, feed and release. " +
				"States are derived when read; data is refreshed only by running ingest.",
			Tags:   []string{"meta"},
			Errors: []int{http.StatusServiceUnavailable},
		}, func(ctx context.Context, _ *struct{}) (*sourceListOutput, error) {
			if e.List == nil {
				return nil, huma.Error503ServiceUnavailable("source status is unavailable: no database configured")
			}
			recs, err := e.List(ctx)
			if err != nil {
				// The error names files under storage.dir, so the body does
				// not carry it; the log does, as the source modules' logs do.
				// The 503 texts are unchanged from the PostgreSQL days. A
				// cancelled request is not a fault: DEBUG only
				// (fix-api-data-edge-cases D3).
				if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
					logger.DebugContext(ctx, "the request was cancelled while reading source status", "error", err)
				} else {
					logger.ErrorContext(ctx, "reading source status failed", "error", err)
				}
				return nil, huma.Error503ServiceUnavailable("source status is unavailable: the database cannot be read")
			}
			now := time.Now()
			if e.Now != nil {
				now = e.Now()
			}
			return &sourceListOutput{Body: SourceList{Items: list(ctx, logger, e.Items, recs, e.StaleAfter, now)}}, nil
		})
	}
}

// publishedUnreadable is the lastError of an item whose published data cannot
// be read for a reason that is not a PublicError. It is fixed text: the cause
// is in the serve log.
const publishedUnreadable = "the published data cannot be read; see the serve log"

// movedText is the lastError of an item whose status file records a success
// and no error while nothing is published: a run from before the source
// moved to storage.dir wrote that record, and the source was not ingested
// since.
func movedText(source string) string {
	return "the data now lives in storage.dir; run vulnfeed ingest " + source
}

// list joins the configured items with their records, in item order.
// Records of items no longer configured are not reported.
func list(ctx context.Context, logger *slog.Logger, items []Item, recs []Record, global time.Duration, now time.Time) []SourceStatus {
	byKey := make(map[Key]*Record, len(recs))
	for i := range recs {
		r := &recs[i]
		byKey[Key{r.Source, r.Feed, r.Release}] = r
	}
	out := make([]SourceStatus, 0, len(items))
	for _, it := range items {
		rec := byKey[Key{it.Source, it.Feed, it.Release}]
		// Published can touch the disk, so ask once and hand Derive the
		// answer. Disabled and never-loaded items do not need it.
		var dataErr string
		if it.Published != nil && it.Enabled && rec != nil {
			ok, err := it.Published(ctx)
			dataErr = publishedError(ctx, logger, it, rec, ok, err)
			it.Published = func(context.Context) (bool, error) { return ok, err }
		}
		s := SourceStatus{
			Source: it.Source, Feed: it.Feed, Release: it.Release, Enabled: it.Enabled,
			Status: Derive(ctx, it, rec, global, now),
		}
		if rec != nil {
			attempt := rec.LastAttemptAt
			s.LastAttemptAt = &attempt
			if !rec.LastSuccessAt.IsZero() {
				success := rec.LastSuccessAt
				s.LastSuccessAt = &success
			}
			s.LastError = rec.LastError
			if dataErr != "" {
				s.LastError = dataErr
			}
			s.UpstreamVersion = rec.UpstreamVersion
		}
		out = append(out, s)
	}
	return out
}

// logPublishedFailure logs a Published error. It names files under
// storage.dir, which the body must not carry; the log does, as for a status
// read error.
func logPublishedFailure(ctx context.Context, logger *slog.Logger, it Item, err error) {
	logger.ErrorContext(ctx, "checking published data failed",
		"source", it.Source, "feed", it.Feed, "release", it.Release, "error", err)
}

// publishedError returns the lastError that replaces rec's for an item whose
// Published check answered ok and err, or "" when rec's stands.
func publishedError(ctx context.Context, logger *slog.Logger, it Item, rec *Record, ok bool, err error) string {
	var public *PublicError
	isPublic := errors.As(err, &public)
	switch {
	case rec.LastError != "":
		// ingest recorded this failure itself, so it already knows where the
		// data lives: a moved-data hint, a schema text or an unreadable
		// notice would hide the reason the run failed.
		if err != nil && !isPublic {
			// The data being unreadable is still news to the operator.
			logPublishedFailure(ctx, logger, it, err)
		}
		return ""
	case isPublic:
		return public.Error()
	case err != nil:
		logPublishedFailure(ctx, logger, it, err)
		return publishedUnreadable
	case ok:
		return ""
	default:
		return movedText(it.Source)
	}
}
