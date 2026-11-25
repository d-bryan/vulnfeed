package cve

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// Reader is what the CVE operations read through: *Store in serve.
type Reader interface {
	Get(ctx context.Context, id string) (detail CveDetail, found bool, err error)
	Batch(ctx context.Context, ids []string) ([]CveDetail, error)
	// ListIDs returns the sorted CVE IDs of listCveIds, matching cpe when
	// it is set (list_api.go).
	ListIDs(ctx context.Context, cpe string) ([]string, error)
	// CpeDetails returns the details of ids keeping only the records that
	// match cpe, for listCvesByCpe.
	CpeDetails(ctx context.Context, cpe string, ids []string) ([]CveDetail, error)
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
				return nil, unavailable()
			}
			d, found, err := r.Get(ctx, in.CveID)
			if err != nil {
				return nil, readError(ctx, logger, err)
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
			Tags:   []string{"cve"},
			Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *getCvesBatchInput) (*getCvesBatchOutput, error) {
			// Arrays are nullable (spec api-contract), so a null list passes
			// minItems; the 1-to-50 rule still holds (FR-002).
			if len(in.Body.CveIDs) == 0 {
				return nil, huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
					Location: "body.cveIds", Message: "expected 1 to 50 CVE IDs", Value: in.Body.CveIDs,
				})
			}
			if r == nil {
				return nil, unavailable()
			}
			ds, err := r.Batch(ctx, in.Body.CveIDs)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			return &getCvesBatchOutput{Body: CveBatch{Cves: ds}}, nil
		})

		registerLists(a, r, logger)
	}
}

// unavailable is the 503 for an unreachable database. It names no host,
// role or password (spec cve-source, "CVE endpoints need the database").
func unavailable() error {
	return huma.Error503ServiceUnavailable(ErrUnavailable.Error())
}

// readError maps a read failure: ErrUnavailable to 503, anything else to a
// 500 whose body hides the cause, which is logged instead.
func readError(ctx context.Context, logger *slog.Logger, err error) error {
	if errors.Is(err, ErrUnavailable) {
		return unavailable()
	}
	logger.ErrorContext(ctx, "reading CVE data failed", "error", err)
	return huma.Error500InternalServerError("reading CVE data failed")
}
