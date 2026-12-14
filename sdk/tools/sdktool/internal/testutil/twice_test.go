package testutil

import (
	"fmt"
	"testing"
)

// recorder captures failures so the helper's own failure path can be tested.
type recorder struct {
	testing.TB
	failed bool
	msg    string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(format string, args ...any) {
	r.failed = true
	r.msg = fmt.Sprintf(format, args...)
}

func TestTwiceAcceptsIdenticalOutput(t *testing.T) {
	r := &recorder{TB: t}
	out := Twice(r, func() ([]byte, error) { return []byte("same\n"), nil })
	if r.failed || string(out) != "same\n" {
		t.Fatalf("failed=%v msg=%q out=%q", r.failed, r.msg, out)
	}
}

func TestTwiceRejectsDifferentOutput(t *testing.T) {
	r := &recorder{TB: t}
	n := 0
	Twice(r, func() ([]byte, error) { n++; return []byte(fmt.Sprint(n)), nil })
	if !r.failed {
		t.Fatal("Twice accepted two different outputs")
	}
}

func TestTwiceRejectsAnError(t *testing.T) {
	r := &recorder{TB: t}
	Twice(r, func() ([]byte, error) { return nil, fmt.Errorf("boom") })
	if !r.failed {
		t.Fatal("Twice accepted a failing run")
	}
}
