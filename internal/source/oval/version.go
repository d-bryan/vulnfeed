// Package oval is the OVAL source module: it fetches and converts OVAL
// definitions per family and release through the embedded goval-dictionary
// and its ported glue, loads each configured release into one SQLite
// generation under storage.dir (<storage.dir>/oval/<family>-<release>;
// owned-sqlite-storage), and serves them through listOvalByPackage,
// listOvalByCve and listOvalAdvisories (spec oval-source; add-oval-module
// design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package oval

import (
	"github.com/d-bryan/vulnfeed/internal/buildinfo"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/goval-dictionary"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.15.3 (design D2; spike S1 decision D2), read through the
// shared build-info lookup (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}

// setUpstreamRevision sets goval-dictionary's config.Revision, which its
// fetchers send in the User-Agent (fetcher/util/fetcher.go, v0.15.3).
// config.Version stays empty, as goval's own release build sets it through
// ldflags. Only ingest calls it, through
// Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream settings
// are set by ingest only").
func setUpstreamRevision() {
	ovalconfig.Revision = upstreamVersion()
}
