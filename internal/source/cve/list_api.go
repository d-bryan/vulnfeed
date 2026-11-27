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
			"those matching that CPE, in numeric order: by year, then by number. Only IDs of " +
			"the form CVE-YYYY-NNNN... are listed. Follow nextCursor until it is absent to " +
			"list them all.",
		Tags:   []string{"cve"},
		Errors: []int{http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *listCveIdsInput) (*listCveIdsOutput, error) {
		if in.Cpe != "" && !validCpe(in.Cpe) {
			return nil, badCpe(in.Cpe)
		}
		if r == nil {
			return nil, api.Unavailable(ErrUnavailable)
		}
		ids, err := r.ListIDs(ctx, in.Cpe)
		if err != nil {
			return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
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
			return nil, api.Unavailable(ErrUnavailable)
		}
		ids, err := r.ListIDs(ctx, in.Cpe)
		if err != nil {
			return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
		}
		page, err := api.Paginate(ids, cveOrder, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}
		details, err := r.CpeDetails(ctx, in.Cpe, page.Items)
		if err != nil {
			return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
		}
		return &listCvesByCpeOutput{Body: api.Page[CveDetail]{Items: details, NextCursor: page.NextCursor}}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "listCveAdvisories",
		Method:      http.MethodGet,
		Path:        "/v1/cves/advisories/{feed}",
		Summary:     "List a feed's advisory-to-CVE mappings",
		Description: "Pages the advisories of one advisory feed, ordered by advisory ID, each " +
			"with the CVEs it covers. An advisory that names no CVE is left out. A feed disabled " +
			"in configuration answers an empty page.",
		Tags:   []string{"cve"},
		Errors: []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *listCveAdvisoriesInput) (*listCveAdvisoriesOutput, error) {
		// A plain string, not an enum: FR-005 answers an unknown feed with
		// 404, where Huma would give an enum 422 (design D5).
		if _, ok := advisoryFeeds[in.Feed]; !ok {
			return nil, huma.Error404NotFound(in.Feed + " is not an advisory feed; use euvd, fortinet, paloalto or cisco")
		}
		if r == nil {
			return nil, api.Unavailable(ErrUnavailable)
		}
		advs, err := r.ListAdvisories(ctx, in.Feed)
		if err != nil {
			return nil, api.ReadError(ctx, logger, err, ErrUnavailable, "CVE")
		}
		page, err := api.Paginate(advs, advisoryOrder, in.Cursor, in.Limit)
		if err != nil {
			return nil, err
		}
		return &listCveAdvisoriesOutput{Body: page}, nil
	})
}

type listCveAdvisoriesInput struct {
	Feed string `path:"feed" example:"cisco" doc:"The advisory feed: euvd, fortinet, paloalto or cisco. Any other value is 404."`
	api.ObjectPageQuery
}

type listCveAdvisoriesOutput struct {
	Body api.Page[AdvisoryCves]
}
