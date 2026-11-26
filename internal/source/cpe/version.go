// Package cpe is the CPE source module: it loads the CPE feeds through the
// embedded go-cpe-dictionary into the cpe schema, and serves them through
// listCpeVendorProducts, listCpes and searchCpes (spec cpe-source;
// add-cpe-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cpe

import (
	"github.com/d-bryan/vulnfeed/internal/buildinfo"

	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cpe-dictionary"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.10.0 (design D2; spike S1 decision D2), read through the
// shared build-info lookup (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}

// setUpstreamRevision sets go-cpe-dictionary's config.Revision, which its
// GetFetchMeta and UpsertFetchMeta write into fetch_meta (db/rdb.go at
// v0.10.0). Embedded builds leave it empty otherwise. Only ingest calls it,
// through Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream
// settings are set by ingest only").
func setUpstreamRevision() {
	cpeconfig.Revision = upstreamVersion()
}
