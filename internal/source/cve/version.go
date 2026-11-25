// Package cve is the CVE source module: it loads the CVE feeds through the
// embedded go-cve-dictionary into the cve schema, and serves them through
// getCve and getCvesBatch (spec cve-source; add-cve-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cve

import (
	"runtime/debug"

	cveconfig "github.com/vulsio/go-cve-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cve-dictionary"

// unknownVersion stands in when the binary carries no build info for the
// upstream, so the recorded version is never empty.
const unknownVersion = "unknown"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.16.2 (design D2; spike S1 decision D2).
func upstreamVersion() string {
	info, ok := debug.ReadBuildInfo()
	return versionFrom(info, ok)
}

// versionFrom finds the upstream in build info, preferring a replacement's
// version when go.mod replaces it.
func versionFrom(info *debug.BuildInfo, ok bool) string {
	if !ok || info == nil {
		return unknownVersion
	}
	for _, d := range info.Deps {
		if d.Path != upstreamModule {
			continue
		}
		if d.Replace != nil && d.Replace.Version != "" {
			return d.Replace.Version
		}
		if d.Version != "" {
			return d.Version
		}
	}
	return unknownVersion
}

// setUpstreamRevision sets go-cve-dictionary's config.Revision, which its
// UpsertFetchMeta writes into fetch_meta (db/rdb.go at v0.16.2). Embedded
// builds leave it empty otherwise. Only ingest calls it, through
// Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream settings
// are set by ingest only").
func setUpstreamRevision() {
	cveconfig.Revision = upstreamVersion()
}
