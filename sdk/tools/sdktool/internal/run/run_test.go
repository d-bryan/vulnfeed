package run

import (
	"errors"
	"strings"
	"testing"
)

func TestFakeAnswersByCommandLineAndRecordsCalls(t *testing.T) {
	f := NewFake()
	f.On("gh release view v0.1.0", []byte("ok\n"), nil)
	f.On("gh release view v9.9.9", nil, errors.New("release not found"))

	out, err := f.Run("gh", []string{"release", "view", "v0.1.0"})
	if err != nil || string(out) != "ok\n" {
		t.Fatalf("Run = %q, %v", out, err)
	}
	if _, err := f.Run("gh", []string{"release", "view", "v9.9.9"}); err == nil || !strings.Contains(err.Error(), "release not found") {
		t.Fatalf("Run error = %v, want the canned error", err)
	}
	if got := f.Calls(); len(got) != 2 || got[0] != "gh release view v0.1.0" {
		t.Fatalf("Calls = %v", got)
	}
}

func TestFakeRejectsAnUnexpectedCommand(t *testing.T) {
	f := NewFake()
	if _, err := f.Run("rm", []string{"-rf", "/"}); err == nil || !strings.Contains(err.Error(), "unexpected command") {
		t.Fatalf("Run error = %v, want an unexpected command error", err)
	}
}

func TestExecReturnsStdoutAndFoldsStderrIntoTheError(t *testing.T) {
	out, err := Exec{}.Run("sh", []string{"-c", "printf out; printf err >&2"})
	if err != nil || string(out) != "out" {
		t.Fatalf("Run = %q, %v", out, err)
	}
	_, err = Exec{}.Run("sh", []string{"-c", "printf boom >&2; exit 3"})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("Run error = %v, want it to carry stderr", err)
	}
}
