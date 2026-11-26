// Package oval is the OVAL source module: it loads OVAL definitions per
// family and release through the embedded goval-dictionary into the oval
// schema, and serves them through listOvalByPackage, listOvalByCve and
// listOvalAdvisories (spec oval-source; add-oval-module design D1).
//
// Upstream types never leave this package: the API sees only the DTOs in
// dto.go (ADR-003).
package oval

import (
	"runtime/debug"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/goval-dictionary"

// unknownVersion stands in when the binary carries no build info for the
// upstream, so the recorded version is never empty.
const unknownVersion = "unknown"

// upstreamVersion is the pinned upstream version linked into this binary,
// such as v0.15.3 (design D2; spike S1 decision D2).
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

// setUpstreamRevision sets goval-dictionary's config.Revision, which its
// GetFetchMeta and UpsertFetchMeta write into fetch_meta (db/rdb.go) and its
// fetchers send in the User-Agent (fetcher/util/fetcher.go, v0.15.3). config.Version stays empty, as goval's own release
// build sets it through ldflags. Only ingest calls it, through
// Source.ApplyUpstreamSettings (spec ingest-runs, "Source upstream settings
// are set by ingest only").
func setUpstreamRevision() {
	ovalconfig.Revision = upstreamVersion()
}
