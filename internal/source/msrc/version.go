// Package msrc is the MSRC source module: it loads windows-vuln-feed's
// published vulnerability and KB supersedence files into its own tables in
// the msrc schema, and serves them through getMsrcVulnerability and
// getKbSupersedence (spec msrc-source; add-msrc-module design D1).
//
// Only upstream's two model packages are imported, and their types never
// leave this package: the API sees only the DTOs in dto.go (ADR-003).
package msrc

import (
	"runtime/debug"

	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// upstreamModule is the module path of the embedded upstream (CON-003).
const upstreamModule = "github.com/vulsio/windows-vuln-feed"

// unknownVersion stands in when the binary carries no build info for the
// upstream, so the reported version is never empty.
const unknownVersion = "unknown"

// The model packages are this module's only upstream imports (design D1).
// This reference keeps the module in build info until the decoder uses them.
var _ = vulnmodel.Vulnerability{}

// upstreamVersion is the pinned windows-vuln-feed code version linked into
// this binary, a pseudo-version (design D1; O1: the code is pinned in go.mod,
// the data comes from sources.msrc.ref).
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
