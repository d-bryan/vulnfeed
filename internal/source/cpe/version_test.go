package cpe

import (
	"os"
	"regexp"
	"testing"

	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
)

// requiredVersion reads the go-cpe-dictionary requirement from the module's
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
	if want != "v0.10.0" {
		t.Errorf("go.mod pins %s %s, CON-003 says v0.10.0", upstreamModule, want)
	}
	if got := upstreamVersion(); got != want {
		t.Errorf("upstreamVersion() = %q, want %q", got, want)
	}
}

func TestSetUpstreamRevision(t *testing.T) {
	old := cpeconfig.Revision
	t.Cleanup(func() { cpeconfig.Revision = old })
	cpeconfig.Revision = ""

	setUpstreamRevision()
	if cpeconfig.Revision != upstreamVersion() {
		t.Errorf("config.Revision = %q, want %q", cpeconfig.Revision, upstreamVersion())
	}
}
