package api

// Mount is a source module as serve runs it: its operations over its store,
// and the function that releases the store's database handles. Each module
// builds its own (lift-shared-module-code design D6); cmd/vulnfeed mounts
// them in order and closes them in reverse. spec registers the same
// operations without a store, through each module's Register.
type Mount struct {
	Module Module
	Close  func()
}
