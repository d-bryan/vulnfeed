package buildinfo

import (
	"regexp"
	"runtime/debug"
	"testing"
)

// The version lookup the source modules share (lift-shared-module-code
// design D1): a module's version from build info, a replacement's version
// preferred, and Unknown when the binary carries no record of the module.
func TestModuleVersion(t *testing.T) {
	const mod = "example.com/upstream"
	other := &debug.BuildInfo{Deps: []*debug.Module{{Path: "example.com/other", Version: "v1.0.0"}}}
	for name, tc := range map[string]struct {
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		"no build info": {nil, false, Unknown},
		"nil info":      {nil, true, Unknown},
		"no such dep":   {other, true, Unknown},
		"plain version": {&debug.BuildInfo{Deps: []*debug.Module{{Path: mod, Version: "v0.16.2"}}}, true, "v0.16.2"},
		"replacement preferred": {&debug.BuildInfo{Deps: []*debug.Module{{
			Path: mod, Version: "v0.16.2",
			Replace: &debug.Module{Path: "example.com/fork", Version: "v0.16.3-fork"},
		}}}, true, "v0.16.3-fork"},
		"replacement without a version": {&debug.BuildInfo{Deps: []*debug.Module{{
			Path: mod, Version: "v0.16.2",
			Replace: &debug.Module{Path: "../fork"},
		}}}, true, "v0.16.2"},
		"dep without a version": {&debug.BuildInfo{Deps: []*debug.Module{{Path: mod}}}, true, Unknown},
	} {
		if got := moduleVersion(tc.info, tc.ok, mod); got != tc.want {
			t.Errorf("%s: moduleVersion = %q, want %q", name, got, tc.want)
		}
	}
}

// ModuleVersion reads this binary's own build info: a module the test binary
// does not depend on is Unknown.
func TestModuleVersionNotLinked(t *testing.T) {
	if got := ModuleVersion("example.com/not-linked"); got != Unknown {
		t.Errorf("ModuleVersion of a module not linked = %q, want %q", got, Unknown)
	}
}

// semver is the regular expression semver.org gives for SemVer 2.0.0: no v
// prefix, no leading zeros, dot-separated pre-release and build identifiers.
var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
	`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
	`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

func TestSemverPattern(t *testing.T) {
	for _, v := range []string{"0.1.4", "0.1.100-snapshot+abcdef012345", "0.0.0-snapshot", "0.0.0-snapshot+abcdef012345.dirty", "0.1.1-0.20261127120000-4c21f38aaaaa+dirty"} {
		if !semver.MatchString(v) {
			t.Errorf("%q should be valid SemVer", v)
		}
	}
	for _, v := range []string{"(devel)", "unknown", "v0.1.4", "0.1", "01.2.3", "0.1.4+", "0.1.4-", "local", ""} {
		if semver.MatchString(v) {
			t.Errorf("%q should not be valid SemVer", v)
		}
	}
}

// The version is chosen in this order: the link-time value, a real module
// version (what go install records for a module version, such as the old
// server/vX.Y.Z tags), then the VCS revision, then nothing.
// Whatever is chosen is valid SemVer and never "(devel)".
func TestResolveVersion(t *testing.T) {
	const rev = "4c21f38aaaa0123456789abcdef0123456789abc"
	build := func(main string, settings map[string]string) *debug.BuildInfo {
		info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/d-bryan/vulnfeed/server", Version: main}}
		for k, v := range settings {
			info.Settings = append(info.Settings, debug.BuildSetting{Key: k, Value: v})
		}
		return info
	}
	tests := []struct {
		name   string
		linked string
		info   *debug.BuildInfo
		ok     bool
		want   string
	}{
		{"link-time version wins over a module version", "0.1.4", build("v0.9.9", map[string]string{"vcs.revision": rev}), true, "0.1.4"},
		{"link-time snapshot wins over the revision", "0.1.5-snapshot+4c21f38aaaa0", build("(devel)", map[string]string{"vcs.revision": rev}), true, "0.1.5-snapshot+4c21f38aaaa0"},
		{"link-time version without build info", "0.1.4", nil, false, "0.1.4"},
		{"module version from go install, v dropped", "", build("v0.1.4", nil), true, "0.1.4"},
		{"module version wins over the revision", "", build("v0.1.4", map[string]string{"vcs.revision": rev}), true, "0.1.4"},
		{"pseudo-version with +dirty", "", build("v0.1.5-0.20261127120000-4c21f38aaaaa+dirty", nil), true, "0.1.5-0.20261127120000-4c21f38aaaaa+dirty"},
		{"(devel) with a revision", "", build("(devel)", map[string]string{"vcs.revision": rev, "vcs.modified": "false"}), true, "0.0.0-snapshot+4c21f38aaaa0"},
		{"(devel) with a modified tree", "", build("(devel)", map[string]string{"vcs.revision": rev, "vcs.modified": "true"}), true, "0.0.0-snapshot+4c21f38aaaa0.dirty"},
		{"a short revision is kept whole", "", build("(devel)", map[string]string{"vcs.revision": "abc1234"}), true, "0.0.0-snapshot+abc1234"},
		{"(devel) with no VCS information", "", build("(devel)", nil), true, "0.0.0-snapshot"},
		{"an empty module version", "", build("", nil), true, "0.0.0-snapshot"},
		{"modified without a revision", "", build("(devel)", map[string]string{"vcs.modified": "true"}), true, "0.0.0-snapshot"},
		{"no build info", "", nil, false, "0.0.0-snapshot"},
		{"nil info", "", nil, true, "0.0.0-snapshot"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveVersion(tt.linked, tt.info, tt.ok)
			if got != tt.want {
				t.Errorf("resolveVersion = %q, want %q", got, tt.want)
			}
			if !semver.MatchString(got) {
				t.Errorf("%q is not valid SemVer", got)
			}
		})
	}
}

// The test binary itself: nothing links a version into it, so Version falls
// back, and the answer is SemVer, not "(devel)".
func TestVersionOfTestBinary(t *testing.T) {
	if got := Version(); !semver.MatchString(got) {
		t.Errorf("Version() = %q, want valid SemVer", got)
	}
}
