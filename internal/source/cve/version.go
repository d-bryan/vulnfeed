// Package cve is the CVE source module: it loads the CVE feeds through the
// embedded go-cve-dictionary into the cve schema, and serves them through
// getCve and getCvesBatch (spec cve-source; add-cve-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cve

import (
	"github.com/d-bryan/vulnfeed/internal/buildinfo"

	cveconfig "github.com/vulsio/go-cve-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cve-dictionary"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.16.2 (design D2; spike S1 decision D2), read through the
// shared build-info lookup (lift-shared-module-code design D1).
func upstreamVersion() string {
	return buildinfo.ModuleVersion(upstreamModule)
}

// setUpstreamRevision sets go-cve-dictionary's config.Revision, which its
// UpsertFetchMeta writes into fetch_meta (db/rdb.go at v0.16.2). Embedded
// builds leave it empty otherwise. Only ingest calls it, through
// Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream settings
// are set by ingest only").
func setUpstreamRevision() {
	cveconfig.Revision = upstreamVersion()
}
