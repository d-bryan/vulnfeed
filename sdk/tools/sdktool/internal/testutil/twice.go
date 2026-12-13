// Package testutil holds helpers shared by sdktool tests.
package testutil

import (
	"bytes"
	"testing"
)

// Twice runs run two times and fails the test unless both runs succeed with
// byte identical output (capability repo-tooling, "Reproducible tool output").
// It returns the output of the first run.
func Twice(t testing.TB, run func() ([]byte, error)) []byte {
	t.Helper()
	first, err := run()
	if err != nil {
		t.Fatalf("first run: %v", err)
		return nil
	}
	second, err := run()
	if err != nil {
		t.Fatalf("second run: %v", err)
		return nil
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("output differs between two runs on the same input:\nfirst:\n%s\nsecond:\n%s", first, second)
		return nil
	}
	return first
}
