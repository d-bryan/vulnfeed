// Package cve is the CVE source module: it fetches the CVE feeds with the
// embedded go-cve-dictionary into one SQLite generation per feed under
// storage.dir (owned-sqlite-storage phase 4), and serves those generations,
// read-only, through getCve, getCvesBatch and the list operations (spec
// cve-source; add-cve-module design D1). No PostgreSQL is read or written.
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cve

import (
	"github.com/d-bryan/vulnfeed/internal/buildinfo"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cve-dictionary"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.16.2 (design D2; spike S1 decision D2), read through the
// shared build-info lookup (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}
