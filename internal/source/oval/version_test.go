package oval

import (
	"os"
	"regexp"
	"runtime/debug"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
)

// requiredVersion reads the goval-dictionary requirement from the module's
// go.mod (CON-003), so the test follows a deliberate bump.
func requiredVersion(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(upstreamModule) + `\s+(v\S+)`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("go.mod does not require %s", upstreamModule)
	}
	return string(m[1])
}

// Design D2: the version comes from build info and equals the go.mod pin.
func TestUpstreamVersion(t *testing.T) {
	want := requiredVersion(t)
	if want != "v0.15.3" {
		t.Errorf("go.mod pins %s %s, CON-003 says v0.15.3", upstreamModule, want)
	}
	if got := upstreamVersion(); got != want {
		t.Errorf("upstreamVersion() = %q, want %q", got, want)
	}
}

func TestUpstreamVersionUnknown(t *testing.T) {
	other := &debug.BuildInfo{Deps: []*debug.Module{{Path: "example.com/other", Version: "v1.0.0"}}}
	for name, tc := range map[string]struct {
		info *debug.BuildInfo
		ok   bool
	}{
		"no build info": {nil, false},
		"no such dep":   {other, true},
	} {
		if got := versionFrom(tc.info, tc.ok); got != unknownVersion {
			t.Errorf("%s: versionFrom = %q, want %q", name, got, unknownVersion)
		}
	}
}

func TestUpstreamVersionReplace(t *testing.T) {
	info := &debug.BuildInfo{Deps: []*debug.Module{{
		Path: upstreamModule, Version: "v0.15.3",
		Replace: &debug.Module{Path: "example.com/fork", Version: "v0.15.4-fork"},
	}}}
	if got := versionFrom(info, true); got != "v0.15.4-fork" {
		t.Errorf("versionFrom = %q, want the replacement's version", got)
	}
}

func TestSetUpstreamRevision(t *testing.T) {
	old := ovalconfig.Revision
	t.Cleanup(func() { ovalconfig.Revision = old })
	ovalconfig.Revision = ""

	setUpstreamRevision()
	if ovalconfig.Revision != upstreamVersion() {
		t.Errorf("config.Revision = %q, want %q", ovalconfig.Revision, upstreamVersion())
	}
}
