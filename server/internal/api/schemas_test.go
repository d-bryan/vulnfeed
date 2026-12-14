package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/d-bryan/vulnfeed/server/internal/api/internal/dupnames/a"
	"github.com/d-bryan/vulnfeed/server/internal/api/internal/dupnames/b"
)

// bodyModule registers GET path returning a body of type T.
func bodyModule[T any](id, path string) Module {
	return func(api huma.API) {
		huma.Register(api, huma.Operation{
			OperationID: id,
			Method:      http.MethodGet,
			Path:        path,
			Tags:        []string{"test"},
		}, func(context.Context, *struct{}) (*struct{ Body T }, error) {
			return &struct{ Body T }{}, nil
		})
	}
}

// Spec api-contract, "Schema names are unique": name collision.
func TestDuplicateSchemaName(t *testing.T) {
	wantNewError(t, []Module{
		bodyModule[a.Reference]("getA", "/v1/a"),
		bodyModule[b.Reference]("getB", "/v1/b"),
	}, "Reference")
}
