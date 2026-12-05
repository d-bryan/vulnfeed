// Package cpe is the CPE source module: it fetches the CPE feeds with the
// embedded go-cpe-dictionary into one SQLite generation per feed under
// storage.dir (owned-sqlite-storage phase 3), and serves them through
// listCpeVendorProducts, listCpes and searchCpes (spec cpe-source;
// add-cpe-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cpe

import (
	"github.com/d-bryan/vulnfeed/internal/buildinfo"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cpe-dictionary"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.10.0 (design D2; spike S1 decision D2), read through the
// shared build-info lookup (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}
