package cve

import (
	"fmt"
	"runtime/debug"
)

// recovered wraps fn, the body of an errgroup worker, so that a panic in it
// fails only its request: errgroup does not recover, and a panic on a worker
// goroutine would end serve for every client. The panic is logged at ERROR
// with its stack and returned as an error, which api.ReadError answers with
// a 500 whose body hides it (bound-serve-database-access design D9, CR-004).
// Only this module starts goroutines in serve; panics on the handler's own
// goroutine are recovered by net/http.
func (s *Store) recovered(fn func() error) func() error {
	return func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				s.logger.Error("a CVE read panicked", "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
				err = fmt.Errorf("a CVE read panicked: %v", r)
			}
		}()
		return fn()
	}
}
