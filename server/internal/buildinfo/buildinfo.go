// Package buildinfo reads module versions from the binary's build info. The
// source modules use it to report the upstream version linked into this
// binary (CON-003; config.Revision in 06-ARCHITECTURE.md's upstream
// globals), in one copy instead of one per
// module (lift-shared-module-code design D1). It also resolves vulnfeed's own
// version (Version). It imports no upstream package and no source module.
package buildinfo

import (
	"runtime/debug"
	"strings"
)

// version is vulnfeed's own version, set at link time:
//
//	-ldflags "-X github.com/d-bryan/vulnfeed/server/internal/buildinfo.version=0.1.4"
//
// GoReleaser (the archives), the release's images and scripts/package.sh set
// it (a release is X.Y.Z, a snapshot X.Y.Z-snapshot+<revision>). Empty in a plain `go build`.
var version string

// Unversioned is what a build reports when it carries neither a link-time
// version, a module version nor a VCS revision. It is a valid SemVer: a
// version of "(devel)" or "unknown" would not be.
const Unversioned = "0.0.0-snapshot"

// revisionLength is how many characters of the VCS revision a snapshot
// version carries; scripts/snapshot-version.sh uses the same 12.
const revisionLength = 12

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

// Version is the version of this binary: always a SemVer 2.0.0 string, without
// a v prefix, never "(devel)". See VersionIn for the order it is chosen in.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	return VersionIn(info, ok)
}

// VersionIn is Version for given build info, as debug.ReadBuildInfo returns it
// (info, ok), so callers can test with their own. The first of these that
// exists wins:
//
//  1. the -X link-time version, which every release and every build made by
//     the repository's tooling sets;
//  2. the main module's version, as `go install` records it from a module
//     version (the v prefix dropped). Only the old tags `server/vX.Y.Z`, up to
//     the last release before 0.4.0, make one: a release since then is
//     installed from the archives or the images. Go stamps it from VCS only
//     when go.mod is at the repository root, which it is not in the monorepo,
//     so a local build carries "(devel)" and is skipped;
//  3. 0.0.0-snapshot+<revision> from the VCS revision, with ".dirty" after it
//     for a modified tree, or just 0.0.0-snapshot when there is no revision.
func VersionIn(info *debug.BuildInfo, ok bool) string {
	return resolveVersion(version, info, ok)
}

// resolveVersion is VersionIn with the link-time value passed in.
func resolveVersion(linked string, info *debug.BuildInfo, ok bool) string {
	if linked != "" {
		return linked
	}
	if !ok || info == nil {
		return Unversioned
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return strings.TrimPrefix(v, "v")
	}
	var revision string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return Unversioned
	}
	if len(revision) > revisionLength {
		revision = revision[:revisionLength]
	}
	v := Unversioned + "+" + revision
	if modified {
		v += ".dirty"
	}
	return v
}
