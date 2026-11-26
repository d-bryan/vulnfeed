package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

var errTestUnavailable = errors.New("the TEST database is unavailable")

// statusOf returns an API error's status and message.
func statusOf(t *testing.T, err error) (int, string) {
	t.Helper()
	var se huma.StatusError
	if !errors.As(err, &se) {
		t.Fatalf("%v is not a huma.StatusError", err)
	}
	return se.GetStatus(), se.Error()
}

// lift-shared-module-code design D2: the 503 names only the module's
// sentinel, never a host, role or password.
func TestUnavailable(t *testing.T) {
	status, msg := statusOf(t, Unavailable(errTestUnavailable))
	if status != 503 || msg != errTestUnavailable.Error() {
		t.Errorf("Unavailable = %d %q, want 503 %q", status, msg, errTestUnavailable.Error())
	}
}

// lift-shared-module-code design D2 and O1: an API error passes as it is; the
// module's sentinel is a 503; anything else is logged and a 500 that hides
// the cause.
func TestReadError(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	ctx := context.Background()

	bad := huma.Error422UnprocessableEntity("cursor not returned by this operation")
	if got := ReadError(ctx, logger, fmt.Errorf("page: %w", bad), errTestUnavailable, "TEST"); !errors.Is(got, bad) {
		t.Errorf("a wrapped huma.StatusError = %v, want it passed through", got)
	}
	if status, _ := statusOf(t, ReadError(ctx, logger, bad, errTestUnavailable, "TEST")); status != 422 {
		t.Errorf("a 422 became %d", status)
	}

	status, msg := statusOf(t, ReadError(ctx, logger, fmt.Errorf("get: %w", errTestUnavailable), errTestUnavailable, "TEST"))
	if status != 503 || msg != errTestUnavailable.Error() {
		t.Errorf("the sentinel = %d %q, want 503 %q", status, msg, errTestUnavailable.Error())
	}
	if logs.Len() != 0 {
		t.Errorf("a 503 or a pass-through logged: %s", logs.String())
	}

	status, msg = statusOf(t, ReadError(ctx, logger, errors.New("mapper: unexpected nil"), errTestUnavailable, "TEST"))
	if status != 500 || msg != "reading TEST data failed" {
		t.Errorf("another error = %d %q, want 500 %q", status, msg, "reading TEST data failed")
	}
	line := logs.String()
	for _, want := range []string{`"level":"ERROR"`, `"msg":"reading TEST data failed"`, `"error":"mapper: unexpected nil"`} {
		if !strings.Contains(line, want) {
			t.Errorf("log %s lacks %s", line, want)
		}
	}
}
