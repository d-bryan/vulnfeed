package msrc

import (
	"reflect"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// lift-shared-module-code design D5: struct tags must be literals, so this
// holds the module's CVE-ID `pattern:` tag to the shared form.
func TestCveIDTagMatchesPattern(t *testing.T) {
	typ := reflect.TypeFor[getMsrcVulnerabilityInput]()
	f, ok := typ.FieldByName("CveID")
	if !ok {
		t.Fatalf("%s has no field CveID", typ)
	}
	if got := f.Tag.Get("pattern"); got != cveid.Pattern {
		t.Errorf("%s.CveID pattern tag = %q, want cveid.Pattern %q", typ, got, cveid.Pattern)
	}
}
