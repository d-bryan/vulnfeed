package ingest

// Violation: internal/ingest imports a source module; cmd/vulnfeed hands
// sources to it.
import _ "github.com/d-bryan/vulnfeed/server/internal/source/a"
