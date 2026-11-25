package status

// Violation: internal/status imports a source module; cmd/vulnfeed hands
// items to it.
import _ "github.com/d-bryan/vulnfeed/internal/source/b"
