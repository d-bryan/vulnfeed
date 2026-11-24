package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

// opModule registers one GET operation with the given ID, path and tags.
func opModule(id, path string, tags ...string) Module {
	return func(api huma.API) {
		huma.Register(api, huma.Operation{
			OperationID: id,
			Method:      http.MethodGet,
			Path:        path,
			Tags:        tags,
		}, func(context.Context, *struct{}) (*thingOutput, error) {
			return &thingOutput{}, nil
		})
	}
}

// wantNewError asserts that New fails with an error containing every want.
func wantNewError(t *testing.T, modules []Module, want ...string) {
	t.Helper()
	_, err := New(modules...)
	if err == nil {
		t.Fatal("New succeeded, want an error")
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not contain %q", err, w)
		}
	}
}

// Spec api-contract, "Operation identity": missing operation ID is rejected.
func TestOperationIDRequired(t *testing.T) {
	wantNewError(t, []Module{opModule("", "/v1/x", "test")}, "GET /v1/x", "operationId")
}

// Huma itself panics on a duplicate ID before the operation is added, so the
// error names the operation that already holds the ID.
func TestOperationIDUnique(t *testing.T) {
	wantNewError(t, []Module{
		opModule("listX", "/v1/x", "test"),
		opModule("listX", "/v1/y", "test"),
	}, "listX", "GET /v1/x")
}

func TestOperationIDLowerCamel(t *testing.T) {
	for _, id := range []string{"ListX", "list_x", "list-x", "1list"} {
		t.Run(id, func(t *testing.T) {
			wantNewError(t, []Module{opModule(id, "/v1/x", "test")}, "GET /v1/x", id)
		})
	}
	if _, err := New(opModule("getCve", "/v1/x", "cve")); err != nil {
		t.Errorf("getCve should be accepted: %v", err)
	}
}

func TestExactlyOneTag(t *testing.T) {
	wantNewError(t, []Module{opModule("listX", "/v1/x")}, "GET /v1/x", "tag")
	wantNewError(t, []Module{opModule("listX", "/v1/x", "a", "b")}, "GET /v1/x", "tag")
}
