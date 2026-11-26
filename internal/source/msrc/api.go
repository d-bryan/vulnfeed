package msrc

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// Reader is what the MSRC operations read through: *Store in serve. found
// is false when the data has no record for the ID.
type Reader interface {
	// Vulnerability returns the MSRC record of a CVE ID.
	Vulnerability(ctx context.Context, cveID string) (v MsrcVulnerability, found bool, err error)
	// Supersedence returns the KBs that supersede a KB.
	Supersedence(ctx context.Context, kbID string) (k KbSupersedence, found bool, err error)
}

var _ Reader = (*Store)(nil)

// The path patterns are owner decision O5. Huma checks them before the
// handler runs and answers 422 problem+json.
type getMsrcVulnerabilityInput struct {
	CveID string `path:"cveId" pattern:"^CVE-\\d{4}-\\d{4,}$" example:"CVE-2024-38063" doc:"The CVE ID, in upper case: CVE-<year>-<4 or more digits>."`
}

type getMsrcVulnerabilityOutput struct {
	Body MsrcVulnerability
}

type getKbSupersedenceInput struct {
	KbID string `path:"kbId" pattern:"^\\d{5,8}$" example:"4503327" doc:"The KB number, 5 to 8 digits, without a KB prefix."`
}

type getKbSupersedenceOutput struct {
	Body KbSupersedence
}

// Register returns the registration of the MSRC operations (tag msrc):
// getMsrcVulnerability and getKbSupersedence, both unpaged (O2). spec
// passes a nil reader: the operations are the same, and a call answers 503.
func Register(r Reader, logger *slog.Logger) api.Module {
	logger = logger.With("source", Name)
	return func(a huma.API) {
		huma.Register(a, huma.Operation{
			OperationID: "getMsrcVulnerability",
			Method:      http.MethodGet,
			Path:        "/v1/msrc/vulnerabilities/{cveId}",
			Summary:     "Get a Microsoft vulnerability",
			Description: "Returns Microsoft's record of a CVE from the Security Update Guide, through " +
				"windows-vuln-feed: its products, each with the KBs that fix it, and its revisions. " +
				"Values are as published; text fields may hold HTML.",
			Tags:   []string{"msrc"},
			Errors: []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *getMsrcVulnerabilityInput) (*getMsrcVulnerabilityOutput, error) {
			if r == nil {
				return nil, unavailable()
			}
			v, found, err := r.Vulnerability(ctx, in.CveID)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			if !found {
				return nil, huma.Error404NotFound("no MSRC vulnerability recorded for " + in.CveID)
			}
			return &getMsrcVulnerabilityOutput{Body: v}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "getKbSupersedence",
			Method:      http.MethodGet,
			Path:        "/v1/msrc/kbs/{kbId}/supersedence",
			Summary:     "Get the updates that supersede a KB",
			Description: "Returns every KB that supersedes kbId, directly or through others. A KB " +
				"with no supersedence entry, such as a current update, answers 404.",
			Tags:   []string{"msrc"},
			Errors: []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
		}, func(ctx context.Context, in *getKbSupersedenceInput) (*getKbSupersedenceOutput, error) {
			if r == nil {
				return nil, unavailable()
			}
			k, found, err := r.Supersedence(ctx, in.KbID)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			if !found {
				return nil, huma.Error404NotFound("no supersedence recorded for KB " + in.KbID)
			}
			return &getKbSupersedenceOutput{Body: k}, nil
		})
	}
}

// unavailable is the 503 for an unreachable database. It names no host,
// role or password (spec msrc-source, "MSRC endpoints need the database").
func unavailable() error {
	return huma.Error503ServiceUnavailable(ErrUnavailable.Error())
}

// readError maps a read failure: ErrUnavailable to 503, anything else to a
// 500 whose body hides the cause, which is logged instead.
func readError(ctx context.Context, logger *slog.Logger, err error) error {
	if errors.Is(err, ErrUnavailable) {
		return unavailable()
	}
	logger.ErrorContext(ctx, "reading MSRC data failed", "error", err)
	return huma.Error500InternalServerError("reading MSRC data failed")
}
