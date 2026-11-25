package cve

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// The CVE list operations (ADR-005; add-cursor-pagination design D6). Each
// reads a sorted, cached set through the Reader and pages it with
// api.Paginate, so limit and cursor behave the same everywhere (spec
// pagination).

type listCveIdsInput struct {
	api.IDPageQuery
}

type listCveIdsOutput struct {
	Body api.Page[string]
}

// registerLists registers listCveIds, listCvesByCpe and listCveAdvisories.
func registerLists(a huma.API, r Reader, logger *slog.Logger) {
	huma.Register(a, huma.Operation{
		OperationID: "listCveIds",
		Method:      http.MethodGet,
		Path:        "/v1/cves/ids",
		Summary:     "List CVE IDs",
		Description: "Pages the IDs of every CVE that an enabled CVE feed has, in numeric order: " +
			"by year, then by number. Follow nextCursor until it is absent to list them all.",
		Tags:   []string{"cve"},
		Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *listCveIdsInput) (*listCveIdsOutput, error) {
		if r == nil {
			return nil, unavailable()
		}
		ids, err := r.ListIDs(ctx, "")
		if err != nil {
			return nil, readError(ctx, logger, err)
		}
		page, err := api.Paginate(ids, cveOrder, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}
		return &listCveIdsOutput{Body: page}, nil
	})
}
