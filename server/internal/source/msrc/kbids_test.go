package msrc

import (
	"slices"
	"testing"
)

// Spec msrc-source, "KB supersedence order" (fix-api-data-edge-cases D6, O3):
// successors are in ascending numeric order, never the KB itself.
func TestMapSupersedenceOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		kb   string
		in   []string
		want []string
	}{
		// Scenario "Numeric order": "5034441" sorts before "890830" as a string.
		"numeric order": {"4000001", []string{"5034441", "890830"}, []string{"890830", "5034441"}},
		// Scenario "Cycle back to the KB".
		"cycle back to the KB": {"4000001", []string{"4000002", "4000001"}, []string{"4000002"}},
		"only itself":          {"4000009", []string{"4000009"}, nil},
		"duplicates once":      {"4000001", []string{"4000003", "4000002", "4000003"}, []string{"4000002", "4000003"}},
		"equal length by text": {"4000001", []string{"5000002", "5000001", "4999999"}, []string{"4999999", "5000001", "5000002"}},
		// A non-digit ID, which the decoder does not rule out, sorts after the
		// digit IDs, in byte order.
		"non-digit last": {"4000001", []string{"zz", "5034441", "KB1", "890830"}, []string{"890830", "5034441", "KB1", "zz"}},
	} {
		t.Run(name, func(t *testing.T) {
			in := slices.Clone(tc.in)
			got := mapSupersedence(tc.kb, in).SupersededBy.KbIDs
			if !slices.Equal(got, tc.want) {
				t.Errorf("mapSupersedence(%s, %v) = %v, want %v", tc.kb, tc.in, got, tc.want)
			}
			if !slices.Equal(in, tc.in) {
				t.Errorf("the input slice changed to %v", in)
			}
		})
	}
}
