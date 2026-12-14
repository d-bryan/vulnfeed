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

// bound-serve-database-access design D6, O4: when the request's own context
// has ended and err is that context's error, the answer is 499 and the log
// holds one DEBUG line, no ERROR; a DeadlineExceeded on a live request is not
// a client leaving, so it stays a logged 500.
func TestReadErrorCancelled(t *testing.T) {
	newLogger := func() (*slog.Logger, *bytes.Buffer) {
		var b bytes.Buffer
		return slog.New(slog.NewJSONHandler(&b, &slog.HandlerOptions{Level: slog.LevelDebug})), &b
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	for name, err := range map[string]error{
		"context.Canceled":         context.Canceled,
		"wrapped context.Canceled": fmt.Errorf("read the nvd CVE IDs: %w", context.Canceled),
	} {
		logger, logs := newLogger()
		status, msg := statusOf(t, ReadError(cancelled, logger, err, errTestUnavailable, "TEST"))
		if status != 499 || msg != "the request was cancelled" {
			t.Errorf("%s: %d %q, want 499 %q", name, status, msg, "the request was cancelled")
		}
		line := logs.String()
		if strings.Count(line, "\n") != 1 || !strings.Contains(line, `"level":"DEBUG"`) || strings.Contains(line, `"level":"ERROR"`) {
			t.Errorf("%s: log %s, want one DEBUG line and no ERROR", name, line)
		}
	}

	logger, logs := newLogger()
	status, _ := statusOf(t, ReadError(context.Background(), logger, context.DeadlineExceeded, errTestUnavailable, "TEST"))
	if status != 500 {
		t.Errorf("DeadlineExceeded on a live request = %d, want 500", status)
	}
	if strings.Count(logs.String(), `"level":"ERROR"`) != 1 {
		t.Errorf("DeadlineExceeded on a live request: log %s, want one ERROR line", logs.String())
	}
}
