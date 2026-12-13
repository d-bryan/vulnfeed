package api

// Violation: internal/api imports a source module; cmd/vulnfeed wires them.
import _ "github.com/d-bryan/vulnfeed/server/internal/source/a"
