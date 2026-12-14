package a

// Violation: source module a imports source module b.
import (
	_ "github.com/d-bryan/vulnfeed/server/internal/source/b"

	// Allowed: a module may import its own subpackages.
	_ "github.com/d-bryan/vulnfeed/server/internal/source/a/store"
)
