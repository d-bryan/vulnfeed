// Package cpe is the CPE source module: it loads the CPE feeds through the
// embedded go-cpe-dictionary into the cpe schema, and serves them through
// listCpeVendorProducts, listCpes and searchCpes (spec cpe-source;
// add-cpe-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package cpe

import (
	"runtime/debug"

	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/go-cpe-dictionary"

// unknownVersion stands in when the binary carries no build info for the
// upstream, so the recorded version is never empty.
const unknownVersion = "unknown"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.10.0 (design D2; spike S1 decision D2).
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

// setUpstreamRevision sets go-cpe-dictionary's config.Revision, which its
// GetFetchMeta and UpsertFetchMeta write into fetch_meta (db/rdb.go at
// v0.10.0). Embedded builds leave it empty otherwise. Only ingest calls it,
// through Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream
// settings are set by ingest only").
func setUpstreamRevision() {
	cpeconfig.Revision = upstreamVersion()
}
