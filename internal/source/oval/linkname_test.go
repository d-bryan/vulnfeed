package oval

import (
	"testing"

	"github.com/d-bryan/vulnfeed/internal/linkcheck"
)

// TEST-021 (strengthen-test-suite design D1, CR-029): a //go:linkname links
// by symbol name only, so a rename upstream fails the link but a changed
// signature does not. Every linkname in this module must match the pinned
// upstream function's parameter and result types.
func TestLinknameSignatures(t *testing.T) {
	linkcheck.Signatures(t, ".")
}
