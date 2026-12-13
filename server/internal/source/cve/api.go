package cve

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// Reader is what the CVE operations read through: *Store in serve.
type Reader interface {
	Get(ctx context.Context, id string) (detail CveDetail, found bool, err error)
	Batch(ctx context.Context, ids []string) ([]CveDetail, error)
	// ListIDs returns the sorted CVE IDs of listCveIds, matching cpe when
	// it is set (list_api.go).
	ListIDs(ctx context.Context, cpe string) ([]string, error)
	// CpePage returns one page of listCvesByCpe: pick chooses the page from
	// the sorted IDs matching cpe, and the page holds their details, each
	// keeping only the records that match cpe. The IDs and the details are
	// read from the same data; a pick error is returned unchanged.
	CpePage(ctx context.Context, cpe string, pick func(ids []string) (api.Page[string], error)) (api.Page[CveDetail], error)
	// ListAdvisories returns the sorted advisories of an advisory feed, for
	// listCveAdvisories; a disabled feed has none.
	ListAdvisories(ctx context.Context, feed string) ([]AdvisoryCves, error)
}

// The struct tags below carry the contract's validation, which Huma applies
// before a handler runs and answers with 422 problem+json: the CVE ID
// format ^CVE-\d{4}-\d{4,}$ (spec cve-source, "CVE ID format"), applied by
// Huma to each item of a []string, and 1 to 50 IDs per batch (FR-002).

type getCveInput struct {
	CveID string `path:"cveId" pattern:"^CVE-\\d{4}-\\d{4,}$" example:"CVE-2024-3400" doc:"The CVE ID, in upper case: CVE-<year>-<4 or more digits>."`
}

type getCveOutput struct {
	Body CveDetail
}

// CveBatchRequest is the body of POST /v1/cves/batch.
type CveBatchRequest struct {
	CveIDs []string `json:"cveIds" minItems:"1" maxItems:"50" pattern:"^CVE-\\d{4}-\\d{4,}$" doc:"1 to 50 CVE IDs, in upper case: CVE-<year>-<4 or more digits>. A repeated ID is answered once."`
}

// CveBatch is the response of POST /v1/cves/batch.
type CveBatch struct {
	Cves []CveDetail `json:"cves" doc:"The known CVEs, in the order their IDs were first given. Unknown IDs are left out."`
}

type getCvesBatchInput struct {
	Body CveBatchRequest
}

type getCvesBatchOutput struct {
	Body CveBatch
}

// Register returns the registration of the CVE operations (tag cve):
// getCve, getCvesBatch and the list operations of list_api.go. spec passes
// a nil reader: the operations are the same, and a call answers 503.
func Register(r Reader, logger *slog.Logger) api.Module {
	logger = logger.With("source", Name)
	return func(a huma.API) {
		huma.Register(a, huma.Operation{
			OperationID: "getCve",
			Method:      http.MethodGet,
			Path:        "/v1/cves/{cveId}",
			Summary:     "Get a CVE",
			Description: "Returns what each CVE feed says about the CVE, one array per feed, " +
				"as each feed states it. A feed with no record for the CVE, or disabled in " +
				"configuration, has an empty array.",
			Tags:   []string{"cve"},
			Errors: []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *getCveInput) (*getCveOutput, error) {
			if r == nil {
				return nil, api.Unavailable(ErrUnavailable)
			}
			d, found, err := r.Get(ctx, in.CveID)
			if err != nil {
				return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
			}
			if !found {
				return nil, huma.Error404NotFound("no enabled CVE feed has " + in.CveID)
			}
			return &getCveOutput{Body: d}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "getCvesBatch",
			Method:      http.MethodPost,
			Path:        "/v1/cves/batch",
			Summary:     "Get CVEs in a batch",
			Description: "Returns the known CVEs among 1 to 50 IDs, in the order the IDs were " +
				"first given. Unknown IDs are left out; a repeated ID is answered once.",
			Tags: []string{"cve"},
			// Besides its own 422 and 503, the statuses Huma answers for a
			// body it cannot read: 400 for JSON that does not parse or a
			// missing body, 408 for a body not received within its 5 s read
			// limit, 413 above its 1 MiB limit, and 415 for a Content-Type it
			// cannot decode (harden-serve-http design D7, O5).
			Errors: []int{
				http.StatusBadRequest, http.StatusRequestTimeout, http.StatusRequestEntityTooLarge,
				http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusServiceUnavailable,
			},
		}, func(ctx context.Context, in *getCvesBatchInput) (*getCvesBatchOutput, error) {
			// Arrays are nullable (spec api-contract), so a null list passes
			// minItems; the 1-to-50 rule still holds (FR-002).
			if len(in.Body.CveIDs) == 0 {
				return nil, huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
					Location: "body.cveIds", Message: "expected 1 to 50 CVE IDs", Value: in.Body.CveIDs,
				})
			}
			if r == nil {
				return nil, api.Unavailable(ErrUnavailable)
			}
			ds, err := r.Batch(ctx, in.Body.CveIDs)
			if err != nil {
				return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
			}
			return &getCvesBatchOutput{Body: CveBatch{Cves: ds}}, nil
		})

		registerLists(a, r, logger)
	}
}
