package cpe

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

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

type listCpesInput struct {
	Vendor  string `path:"vendor" example:"golang" doc:"The vendor, exactly as listCpeVendorProducts returns it."`
	Product string `path:"product" example:"go" doc:"The product, exactly as listCpeVendorProducts returns it. Matched literally: % and _ are not wildcards."`
	api.IDPageQuery
}

type listCpesOutput struct {
	Body api.Page[CpeEntry]
}

// The struct tags carry the search limits (spec cpe-source, "Search input
// limits"), which Huma applies before the handler runs and answers with
// 422 problem+json.
type searchCpesInput struct {
	Title string `query:"title" required:"true" minLength:"1" maxLength:"256" example:"Go Programming Language" doc:"The title to match, 1 to 256 characters."`
	Limit int    `query:"limit" minimum:"1" maximum:"50" default:"50" doc:"At most this many matches, 1 to 50. Defaults to 50."`
}

type searchCpesOutput struct {
	Body CpeSearchResult
}

// Register returns the registration of the CPE operations (tag cpe):
// listCpeVendorProducts, listCpes and searchCpes. spec passes a nil reader:
// the operations are the same, and a call answers 503.
func Register(r Reader, logger *slog.Logger) api.Module {
	logger = logger.With("source", Name)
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
				return nil, unavailable()
			}
			pairs, err := r.ListPairs(ctx)
			if err != nil {
				return nil, readError(ctx, logger, err)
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
				return nil, unavailable()
			}
			entries, err := r.ListEntries(ctx, in.Vendor, in.Product)
			if err != nil {
				return nil, readError(ctx, logger, err)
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
				return nil, unavailable()
			}
			matches, err := r.Search(ctx, in.Title, in.Limit)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			return &searchCpesOutput{Body: CpeSearchResult{Matches: matches}}, nil
		})
	}
}

// unavailable is the 503 for an unreachable database. It names no host,
// role or password (spec cpe-source, "CPE operations need the database").
func unavailable() error {
	return huma.Error503ServiceUnavailable(ErrUnavailable.Error())
}

// readError maps a read failure: ErrUnavailable to 503, anything else to a
// 500 whose body hides the cause, which is logged instead.
func readError(ctx context.Context, logger *slog.Logger, err error) error {
	if errors.Is(err, ErrUnavailable) {
		return unavailable()
	}
	logger.ErrorContext(ctx, "reading CPE data failed", "error", err)
	return huma.Error500InternalServerError("reading CPE data failed")
}
