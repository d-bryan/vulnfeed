package main

// Violation: a command imports an upstream package; only the source modules
// do (ADR-003). A source module import is allowed here: cmd wires them.
import (
	_ "github.com/vulsio/go-cve-dictionary/db"

	_ "github.com/d-bryan/vulnfeed/server/internal/source/a"
)
