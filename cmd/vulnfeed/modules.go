package main

import "github.com/d-bryan/vulnfeed/internal/api"

// modules lists every source module's registration, in a fixed order. serve
// and spec both build the API from this list, so the served contract and the
// written contract match (FR-012). cmd/vulnfeed is the only place modules are
// wired; internal/api imports none of them (design D11).
func modules() []api.Module {
	return nil
}
