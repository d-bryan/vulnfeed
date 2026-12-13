// Package buildinfo reads module versions from the binary's build info. The
// source modules use it to report the upstream version linked into this
// binary (CON-003; config.Revision in 06-ARCHITECTURE.md's upstream
// globals), in one copy instead of one per
// module (lift-shared-module-code design D1). It imports no upstream package
// and no source module.
package buildinfo

import "runtime/debug"

// Unknown stands in when the binary carries no build info for a module, so a
// reported version is never empty.
const Unknown = "unknown"

// ModuleVersion is the version of module path linked into this binary, such
// as v0.16.2, preferring a replacement's version when go.mod replaces it.
func ModuleVersion(path string) string {
	info, ok := debug.ReadBuildInfo()
	return moduleVersion(info, ok, path)
}

// ModuleVersionIn is ModuleVersion for given build info, as
// debug.ReadBuildInfo returns it (info, ok), so callers can test with their
// own (add-goreleaser design D3).
func ModuleVersionIn(info *debug.BuildInfo, ok bool, path string) string {
	return moduleVersion(info, ok, path)
}

// moduleVersion finds path in info.
func moduleVersion(info *debug.BuildInfo, ok bool, path string) string {
	if !ok || info == nil {
		return Unknown
	}
	for _, d := range info.Deps {
		if d.Path != path {
			continue
		}
		if d.Replace != nil && d.Replace.Version != "" {
			return d.Replace.Version
		}
		if d.Version != "" {
			return d.Version
		}
	}
	return Unknown
}
