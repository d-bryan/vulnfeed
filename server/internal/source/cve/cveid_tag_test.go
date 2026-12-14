package cve

import (
	"reflect"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// lift-shared-module-code design D5: struct tags must be literals, so this
// holds every CVE-ID `pattern:` tag of the module to the shared form.
func TestCveIDTagMatchesPattern(t *testing.T) {
	for _, tc := range []struct {
		typ   reflect.Type
		field string
	}{
		{reflect.TypeFor[getCveInput](), "CveID"},
		{reflect.TypeFor[CveBatchRequest](), "CveIDs"},
	} {
		f, ok := tc.typ.FieldByName(tc.field)
		if !ok {
			t.Fatalf("%s has no field %s", tc.typ, tc.field)
		}
		if got := f.Tag.Get("pattern"); got != cveid.Pattern {
			t.Errorf("%s.%s pattern tag = %q, want cveid.Pattern %q", tc.typ, tc.field, got, cveid.Pattern)
		}
	}
}
