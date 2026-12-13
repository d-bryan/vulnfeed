// Package msrc is the MSRC source module: it loads windows-vuln-feed's
// published vulnerability and KB supersedence files into a SQLite generation
// under storage.dir, and serves them through getMsrcVulnerability and
// getKbSupersedence (spec msrc-source; add-msrc-module design D1).
//
// Only upstream's two model packages are imported, and their types never
// leave this package: the API sees only the DTOs in dto.go (ADR-003).
package msrc

import "github.com/d-bryan/vulnfeed/server/internal/buildinfo"

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/windows-vuln-feed"

// upstreamVersion is the windows-vuln-feed code pin linked into this binary,
// a pseudo-version (design D1), read through the shared build-info lookup
// (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}
