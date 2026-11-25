package main

import (
	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// newSources builds every source module's ingest.Source from the
// configuration, in a fixed order: the order `ingest all` runs them and
// /v1/sources lists them. Source modules add themselves here as they
// arrive; until then there are none. Tests replace it with fakes.
var newSources = func(config.Config) []ingest.Source { return nil }

// modules lists every module's registration, in a fixed order. serve and
// spec both build the API from this list, so the served contract and the
// written contract match (FR-012). cmd/vulnfeed is the only place modules are
// wired; internal/api imports none of them (design D11).
//
// ready answers /readyz. serve passes its read-only pool; spec passes nil,
// which registers the same operation.
func modules(ready api.Pinger) []api.Module {
	return []api.Module{
		api.Readiness(ready),
	}
}
