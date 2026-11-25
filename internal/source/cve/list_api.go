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
	Cpe string `query:"cpe" doc:"Optional: list only the CVEs matching this CPE. A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version."`
	api.IDPageQuery
}

type listCveIdsOutput struct {
	Body api.Page[string]
}

type listCvesByCpeInput struct {
	Cpe string `query:"cpe" required:"true" doc:"A CPE 2.2 URI, such as cpe:/a:paloaltonetworks:pan-os or cpe:/o:linux:linux_kernel:6.1. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version."`
	api.ObjectPageQuery
}

type listCvesByCpeOutput struct {
	Body api.Page[CveDetail]
}

// badCpe is the 422 for a cpe that is not a CPE 2.2 URI.
func badCpe(cpe string) error {
	return huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{
		Location: "query.cpe", Message: "expected a CPE 2.2 URI, such as cpe:/a:vendor:product", Value: cpe,
	})
}

// registerLists registers listCveIds, listCvesByCpe and listCveAdvisories.
func registerLists(a huma.API, r Reader, logger *slog.Logger) {
	huma.Register(a, huma.Operation{
		OperationID: "listCveIds",
		Method:      http.MethodGet,
		Path:        "/v1/cves/ids",
		Summary:     "List CVE IDs",
		Description: "Pages the IDs of every CVE that an enabled CVE feed has, or with cpe only " +
			"those matching that CPE, in numeric order: by year, then by number. Follow " +
			"nextCursor until it is absent to list them all.",
		Tags:   []string{"cve"},
		Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *listCveIdsInput) (*listCveIdsOutput, error) {
		if in.Cpe != "" && !validCpe(in.Cpe) {
			return nil, badCpe(in.Cpe)
		}
		if r == nil {
			return nil, unavailable()
		}
		ids, err := r.ListIDs(ctx, in.Cpe)
		if err != nil {
			return nil, readError(ctx, logger, err)
		}
		page, err := api.Paginate(ids, cveOrder, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}
		return &listCveIdsOutput{Body: page}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "listCvesByCpe",
		Method:      http.MethodGet,
		Path:        "/v1/cves/by-cpe",
		Summary:     "List CVEs matching a CPE",
		Description: "Pages the details of the CVEs matching a CPE, in the same order as " +
			"listCveIds with that cpe. Each detail keeps only the records that match the CPE.",
		Tags:   []string{"cve"},
		Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *listCvesByCpeInput) (*listCvesByCpeOutput, error) {
		if !validCpe(in.Cpe) {
			return nil, badCpe(in.Cpe)
		}
		if r == nil {
			return nil, unavailable()
		}
		ids, err := r.ListIDs(ctx, in.Cpe)
		if err != nil {
			return nil, readError(ctx, logger, err)
		}
		page, err := api.Paginate(ids, cveOrder, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}
		details, err := r.CpeDetails(ctx, in.Cpe, page.Items)
		if err != nil {
			return nil, readError(ctx, logger, err)
		}
		return &listCvesByCpeOutput{Body: api.Page[CveDetail]{Items: details, NextCursor: page.NextCursor}}, nil
	})
}
