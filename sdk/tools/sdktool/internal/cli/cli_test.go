package cli

import (
	"bytes"
	"errors"
	"testing"
)

func TestFailureIsOneLineNamingSubcommandFileAndReason(t *testing.T) {
	var stderr bytes.Buffer
	code := Exit(Fail("lock verify", "spec/spec.lock", "file is missing"), &stderr)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	want := "sdktool lock verify: spec/spec.lock: file is missing\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestMultiLineReasonIsFoldedIntoOneLine(t *testing.T) {
	var stderr bytes.Buffer
	Exit(Fail("drift", "spec/derived", "first\nsecond"), &stderr)
	if got := bytes.Count(stderr.Bytes(), []byte("\n")); got != 1 {
		t.Fatalf("stderr has %d lines, want 1: %q", got, stderr.String())
	}
}

func TestUsageErrorExitsTwo(t *testing.T) {
	var stderr bytes.Buffer
	code := Exit(Usage("drift", "drift <path> [<path>]"), &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	want := "sdktool drift: usage: sdktool drift <path> [<path>]\n"
	if stderr.String() != want {
		t.Fatalf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestNilIsSuccess(t *testing.T) {
	var stderr bytes.Buffer
	if code := Exit(nil, &stderr); code != 0 || stderr.Len() != 0 {
		t.Fatalf("exit code = %d, stderr %q", code, stderr.String())
	}
}

func TestOtherErrorsStillGetOneLine(t *testing.T) {
	var stderr bytes.Buffer
	code := Exit(errors.New("boom"), &stderr)
	if code != 1 || stderr.String() != "sdktool: boom\n" {
		t.Fatalf("exit code = %d, stderr %q", code, stderr.String())
	}
}
