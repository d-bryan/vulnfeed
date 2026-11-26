package oval

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// Reader is what the OVAL operations read through: *Store in serve.
type Reader interface {
	// PackagePage returns one page of the definitions of a release affecting
	// a package (design D16).
	PackagePage(ctx context.Context, family, release, name, arch, cursor string, limit int) (api.Page[OvalDefinition], error)
	// ByCve returns the definitions of a release naming a CVE.
	ByCve(ctx context.Context, family, release, cveID, arch string) ([]OvalDefinition, error)
	// Advisories returns a release's advisories, sorted for paging.
	Advisories(ctx context.Context, family, release string) ([]OvalAdvisoryCves, error)
}

var _ Reader = (*Store)(nil)

// Every OVAL path starts with {family} and {release}: plain strings, so the
// contract does not depend on configuration (TEST-014). Huma reads path
// parameters from each input's own fields, so they are repeated there.

type listOvalByPackageInput struct {
	Family  string `path:"family" example:"debian" doc:"The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404."`
	Release string `path:"release" example:"12" doc:"A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404."`
	Name    string `path:"name" minLength:"1" maxLength:"256" example:"openssl" doc:"The package name, matched exactly."`
	Arch    string `query:"arch" example:"x86_64" doc:"Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it."`
	api.ObjectPageQuery
}

type listOvalByPackageOutput struct {
	Body api.Page[OvalDefinition]
}

type listOvalByCveInput struct {
	Family  string `path:"family" example:"debian" doc:"The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404."`
	Release string `path:"release" example:"12" doc:"A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404."`
	CveID   string `path:"cveId" pattern:"^CVE-\\d{4}-\\d{4,}$" example:"CVE-2024-6387" doc:"The CVE ID, in upper case: CVE-<year>-<4 or more digits>."`
	Arch    string `query:"arch" example:"x86_64" doc:"Only packages of this architecture. Applies to amazon, oracle and fedora, whose feeds give one; other families ignore it."`
}

type listOvalDefinitionsOutput struct {
	Body OvalDefinitions
}

type listOvalAdvisoriesInput struct {
	Family  string `path:"family" example:"debian" doc:"The OVAL family: debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server or opensuse-leap. A family with no configured release answers 404."`
	Release string `path:"release" example:"12" doc:"A configured release of the family, such as 12 or 24.04. For suse-enterprise-server, a configured release such as 15 also serves its service packs, such as 15.7. Anything else answers 404."`
	api.ObjectPageQuery
}

type listOvalAdvisoriesOutput struct {
	Body api.Page[OvalAdvisoryCves]
}

// advisoryOrder pages a release's advisories by advisoryId in byte order; a
// cursor key is an advisoryId (design D9).
var advisoryOrder = api.Order[OvalAdvisoryCves]{
	Key:     func(a OvalAdvisoryCves) string { return a.AdvisoryID },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return key != "" },
}

// Register returns the registration of the OVAL operations (tag oval):
// listOvalByPackage, listOvalByCve and listOvalAdvisories (FR-007, FR-008).
// spec passes a nil reader: the operations are the same, and a call
// answers 503.
func Register(r Reader, logger *slog.Logger) api.Module {
	logger = logger.With("source", Name)
	errs := []int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable}
	return func(a huma.API) {
		huma.Register(a, huma.Operation{
			OperationID: "listOvalByPackage",
			Method:      http.MethodGet,
			Path:        "/v1/oval/{family}/{release}/packages/{name}",
			Summary:     "List the OVAL definitions affecting a package",
			Description: "Pages the definitions of the release with an affected package named exactly " +
				"name, each once, by definitionId in byte order. Follow nextCursor until it is absent " +
				"to list them all. Before the release has loaded, the page is empty. Version " +
				"comparison is left to the client.",
			Tags:   []string{"oval"},
			Errors: errs,
		}, func(ctx context.Context, in *listOvalByPackageInput) (*listOvalByPackageOutput, error) {
			if r == nil {
				return nil, unavailable()
			}
			page, err := r.PackagePage(ctx, in.Family, in.Release, in.Name, in.Arch, in.Cursor, in.Limit)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			return &listOvalByPackageOutput{Body: page}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "listOvalByCve",
			Method:      http.MethodGet,
			Path:        "/v1/oval/{family}/{release}/cves/{cveId}",
			Summary:     "List the OVAL definitions naming a CVE",
			Description: "Returns every definition of the release whose advisory names the CVE, each once, " +
				"ordered by definitionId in byte order. Not paged. Before the release has loaded, " +
				"definitions is empty.",
			Tags:   []string{"oval"},
			Errors: errs,
		}, func(ctx context.Context, in *listOvalByCveInput) (*listOvalDefinitionsOutput, error) {
			if r == nil {
				return nil, unavailable()
			}
			defs, err := r.ByCve(ctx, in.Family, in.Release, in.CveID, in.Arch)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			return &listOvalDefinitionsOutput{Body: OvalDefinitions{Definitions: defs}}, nil
		})

		huma.Register(a, huma.Operation{
			OperationID: "listOvalAdvisories",
			Method:      http.MethodGet,
			Path:        "/v1/oval/{family}/{release}/advisories",
			Summary:     "List a release's OVAL advisories with their CVEs",
			Description: "Pages the release's advisories, such as DSA-6182, USN-8174-1 or RHSA-2022:1728, " +
				"each with the CVEs it fixes, by advisoryId in byte order. alpine names no advisories " +
				"and answers an empty page, as does a release not yet loaded. Follow nextCursor until it " +
				"is absent to list them all.",
			Tags:   []string{"oval"},
			Errors: errs,
		}, func(ctx context.Context, in *listOvalAdvisoriesInput) (*listOvalAdvisoriesOutput, error) {
			if r == nil {
				return nil, unavailable()
			}
			list, err := r.Advisories(ctx, in.Family, in.Release)
			if err != nil {
				return nil, readError(ctx, logger, err)
			}
			page, err := api.Paginate(list, advisoryOrder, in.Cursor, in.Limit)
			if err != nil {
				return nil, err
			}
			return &listOvalAdvisoriesOutput{Body: page}, nil
		})
	}
}

// unavailable is the 503 for an unreachable database. It names no host,
// role or password.
func unavailable() error {
	return huma.Error503ServiceUnavailable(ErrUnavailable.Error())
}

// readError maps a read failure: an API error (a cursor this operation did
// not return is a 422) as it is, a NotConfiguredError to 404 naming what is
// configured, ErrUnavailable to 503, anything else to a 500 whose body hides
// the cause, which is logged instead.
func readError(ctx context.Context, logger *slog.Logger, err error) error {
	var nc *NotConfiguredError
	var se huma.StatusError
	switch {
	case errors.As(err, &se):
		return err
	case errors.As(err, &nc):
		return huma.Error404NotFound(nc.Error())
	case errors.Is(err, ErrUnavailable):
		return unavailable()
	}
	logger.ErrorContext(ctx, "reading OVAL data failed", "error", err)
	return huma.Error500InternalServerError("reading OVAL data failed")
}
