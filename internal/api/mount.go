package api

import "context"

// Mount is a source module as serve runs it: its operations over its store,
// the function that releases the store's handles, and an optional readiness
// check. Each module builds its own (lift-shared-module-code design D6);
// cmd/vulnfeed mounts them in order and closes them in reverse. spec
// registers the same operations without a store, through each module's
// Register.
type Mount struct {
	Module Module
	Close  func()
	// Ready reports why the module cannot serve its data yet, and /readyz
	// answers 503 while it does. Nil means always ready.
	Ready func(ctx context.Context) error
}
