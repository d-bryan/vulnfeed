package cpe

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// Reader is what the CPE operations read through: *Store in serve.
type Reader interface {
	// ListPairs returns the sorted vendor/product pairs.
	ListPairs(ctx context.Context) ([]CpeVendorProduct, error)
	// ListEntries returns the sorted CPEs of one exact pair.
	ListEntries(ctx context.Context, vendor, product string) ([]CpeEntry, error)
	// Search returns at most limit matches for a title, in order.
	Search(ctx context.Context, title string, limit int) ([]CpeMatch, error)
}

var _ Reader = (*Store)(nil)

type listCpeVendorProductsInput struct {
	api.IDPageQuery
}

type listCpeVendorProductsOutput struct {
	Body api.Page[CpeVendorProduct]
}

// vendor and product have the stored columns' width, varchar(255) in
// go-cpe-dictionary v0.10.0. Huma counts characters, as PostgreSQL does, and
// answers 422 before the handler runs (spec cpe-source, "Pair path value
// limits"; harden-serve-http design D4).
type listCpesInput struct {
	Vendor  string `path:"vendor" maxLength:"255" example:"golang" doc:"The vendor, exactly as listCpeVendorProducts returns it."`
	Product string `path:"product" maxLength:"255" example:"go" doc:"The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards."`
	api.IDPageQuery
}

type listCpesOutput struct {
	Body api.Page[CpeEntry]
}

// The struct tags carry the search limits (spec cpe-source, "Search input
// limits"), which Huma applies before the handler runs and answers with
// 422 problem+json.
type searchCpesInput struct {
	Title string `query:"title" required:"true" minLength:"1" maxLength:"128" example:"Go Programming Language" doc:"The title to match, 1 to 128 characters."`
	Limit int    `query:"limit" minimum:"1" maximum:"50" default:"50" doc:"At most this many matches, 1 to 50. Defaults to 50."`
}

type searchCpesOutput struct {
	Body CpeSearchResult
}

// impossibleValue reports whether v can match no stored value: it holds a
// NUL or is not valid UTF-8 (spec cpe-source, "Pair path value limits").
func impossibleValue(v string) bool {
	return strings.IndexByte(v, 0) >= 0 || !utf8.ValidString(v)
}

// The search bound (spec cpe-source, "Search runs within a concurrency
// bound"; harden-serve-http design D5, O3). rankTitles already spreads one
// search over every core, so 2 at once saturate the CPUs while the 6
// CPU-second worst case stays at most 2 deep. 2 s is about two maximal
// searches' time; Retry-After 1 s is shorter than one. 503, not 429: the
// bound is global, not per client (RFC 9110 15.6.4, RFC 6585 4).
//
// The bound sits on top of the module's capped serve pool (db.PoolConns, 4
// connections shared by every operation): a search holds its slot through
// its reads, so at most 2 of those 4 connections are ever held by searches.
const (
	searchSlots = 2
	searchWait  = 2 * time.Second
	retryAfter  = "1"
)

// slotWait is the wait for a search slot; a variable so a test can shorten it.
var slotWait = searchWait

// searchGate holds one token per running search.
type searchGate chan struct{}

// acquire takes a slot, waiting up to slotWait. It returns the release func,
// errBusy when the wait ran out, or ctx's error when the request ended first.
func (g searchGate) acquire(ctx context.Context) (func(), error) {
	release := func() { <-g }
	select {
	case g <- struct{}{}:
		return release, nil
	default:
	}
	timer := time.NewTimer(slotWait)
	defer timer.Stop()
	select {
	case g <- struct{}{}:
		return release, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, errBusy
	}
}

// errBusy is acquire's answer when no slot freed within the wait.
var errBusy = errors.New("CPE search is busy")

// Register returns the registration of the CPE operations (tag cpe):
// listCpeVendorProducts, listCpes and searchCpes. spec passes a nil reader:
// the operations are the same, and a call answers 503.
func Register(r Reader, logger *slog.Logger) api.Module {
	logger = logger.With("source", Name)
	gate := make(searchGate, searchSlots)
	return func(a huma.API) {
		huma.Register(a, huma.Operation{
			OperationID: "listCpeVendorProducts",
			Method:      http.MethodGet,
			Path:        "/v1/cpes/vendor-products",
			Summary:     "List CPE vendor/product pairs",
			Description: "Pages every vendor/product pair with a CPE, current or deprecated, in an " +
				"enabled CPE feed, by vendor and then product in byte order. Follow nextCursor " +
				"until it is absent to list them all.",
			Tags:   []string{"cpe"},
			Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *listCpeVendorProductsInput) (*listCpeVendorProductsOutput, error) {
			if r == nil {
				return nil, api.Unavailable(ErrUnavailable)
			}
			pairs, err := r.ListPairs(ctx)
			if err != nil {
				return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CPE")
			}
			page, err := api.Paginate(pairs, pairOrder, in.Cursor, in.Limit)
			if err != nil {
				return nil, err
			}
			return &listCpeVendorProductsOutput{Body: page}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "listCpes",
			Method:      http.MethodGet,
			Path:        "/v1/cpes/{vendor}/{product}",
			Summary:     "List the CPEs of a vendor/product pair",
			Description: "Pages the CPEs of enabled CPE feeds whose vendor and product equal the " +
				"path values exactly, by uri in byte order, current before deprecated. A pair " +
				"with no such CPE answers an empty page.",
			Tags:   []string{"cpe"},
			Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *listCpesInput) (*listCpesOutput, error) {
			if r == nil {
				return nil, api.Unavailable(ErrUnavailable)
			}
			// No stored CPE holds a NUL or a byte sequence that is not UTF-8
			// (PostgreSQL text cannot, and ingest stores decoded JSON
			// strings), and PostgreSQL would refuse such a parameter with an
			// error. The empty page is the true answer, with no read.
			var entries []CpeEntry
			if !impossibleValue(in.Vendor) && !impossibleValue(in.Product) {
				var err error
				entries, err = r.ListEntries(ctx, in.Vendor, in.Product)
				if err != nil {
					return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CPE")
				}
			}
			page, err := api.Paginate(entries, entryOrder, in.Cursor, in.Limit)
			if err != nil {
				return nil, err
			}
			return &listCpesOutput{Body: page}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "searchCpes",
			Method:      http.MethodGet,
			Path:        "/v1/cpes/search",
			Summary:     "Search CPEs by title",
			Description: "Returns the CPEs of the enabled-feed titles most similar to title by " +
				"Jaro similarity, at most limit, by score descending, then title, then uri. " +
				"Each title's CPEs come together. Not paged.",
			Tags:   []string{"cpe"},
			Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *searchCpesInput) (*searchCpesOutput, error) {
			if r == nil {
				return nil, api.Unavailable(ErrUnavailable)
			}
			release, err := gate.acquire(ctx)
			switch {
			case errors.Is(err, errBusy):
				return nil, huma.ErrorWithHeaders(
					huma.Error503ServiceUnavailable("CPE search is busy; retry shortly"),
					http.Header{"Retry-After": {retryAfter}})
			case err != nil:
				// The request's own context ended while it waited: the client
				// left (ReadError answers 499 at DEBUG).
				return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CPE")
			}
			defer release()
			matches, err := r.Search(ctx, in.Title, in.Limit)
			if err != nil {
				return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CPE")
			}
			return &searchCpesOutput{Body: CpeSearchResult{Matches: matches}}, nil
		})
	}
}
