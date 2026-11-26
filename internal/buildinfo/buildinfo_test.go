package buildinfo

import (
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
