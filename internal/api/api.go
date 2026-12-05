// Package api builds vulnfeed's Huma API: the configuration every operation
// shares, the contract conventions of ADR-004, and the HTTP handler that
// serve runs. serve and spec both build the API through New, so the served
// contract and the written contract come from the same code.
//
// Source modules register their operations through a Module passed in by
// cmd/vulnfeed; this package imports no module (add-service-foundation
// design D11).
package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

const (
	// Title is the contract's info.title.
	Title = "vulnfeed"
	// Version is the contract's info.version: semver, bumped by hand with
	// the regenerated spec (ADR-004). 0.1.1 is the patch bump that carries
	// the /readyz description owned-sqlite-storage O5 allows: below 1.0.0,
	// oasdiff reads a minor bump as a major one.
	Version = "0.1.1"
	// DefaultServerURL is the one servers entry in the contract: the default
	// listen address (ADR-008), whatever address serve is configured with.
	DefaultServerURL = "http://127.0.0.1:8080"
)

// Module registers a source module's operations on the API.
type Module func(huma.API)

// API is the built Huma API and the handler that serves it.
type API struct {
	api     huma.API
	handler http.Handler
}

// New builds the API with the given modules registered.
func New(modules ...Module) (*API, error) {
	mux := http.NewServeMux()

	cfg := huma.DefaultConfig(Title, Version)
	// No $schema property and no Link header in responses (ADR-004).
	cfg.CreateHooks = nil
	// Serve only the contract documents: /openapi.yaml, /openapi-3.0.yaml
	// and their .json forms. No docs UI, no per-schema routes.
	cfg.OpenAPIPath = "/openapi"
	cfg.DocsPath = ""
	cfg.SchemasPath = ""
	cfg.Servers = []*huma.Server{{URL: DefaultServerURL}}

	hapi := humago.New(mux, cfg)
	if err := registerModules(hapi, append([]Module{registerHealth}, modules...)); err != nil {
		return nil, err
	}
	if err := validateOperations(hapi.OpenAPI()); err != nil {
		return nil, err
	}
	// Huma renders and caches the served spec on its first request, so every
	// change to the document happens here, before the handler is returned.
	allowAdditionalProperties(hapi.OpenAPI())

	return &API{api: hapi, handler: problemFallback(mux)}, nil
}

// Handler returns the HTTP handler that serves the API.
func (a *API) Handler() http.Handler { return a.handler }

// OpenAPI returns the API's OpenAPI document.
func (a *API) OpenAPI() *huma.OpenAPI { return a.api.OpenAPI() }
