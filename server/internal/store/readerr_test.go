package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

var errModuleUnavailable = errors.New("the TEST database is unavailable")

// The read-error mapping every file-backed module shares (phase 3 ruling
// F12): success and nothing published are not failures, a caller that left
// keeps its context error, and anything else is logged once at ERROR and
// wrapped in the module's sentinel.
func TestReadOutcome(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	schemaErr := &SchemaError{Item: "x", Have: 2, Want: 1}
	for _, tc := range []struct {
		name          string
		ctx           context.Context
		err           error
		published     bool
		wantNil       bool
		isUnavailable bool
		isCtx         bool
		logged        bool
	}{
		{name: "success", ctx: context.Background(), published: true, wantNil: true},
		{name: "not published", ctx: context.Background(), err: fmt.Errorf("acquire: %w", ErrNotPublished), wantNil: true},
		{name: "schema mismatch", ctx: context.Background(), err: schemaErr, isUnavailable: true, logged: true},
		{name: "other failure", ctx: context.Background(), err: errors.New("disk I/O error"), isUnavailable: true, logged: true},
		{name: "caller left, driver words", ctx: cancelled, err: errors.New("interrupted (9)"), isCtx: true},
		{name: "caller left, context error", ctx: cancelled, err: fmt.Errorf("acquire: %w", context.Canceled), isCtx: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			published, err := ReadOutcome(tc.ctx, logger, errModuleUnavailable, tc.err, "the test data cannot be read", "item", "x")
			if published != tc.published {
				t.Errorf("published = %v, want %v", published, tc.published)
			}
			if (err == nil) != tc.wantNil {
				t.Fatalf("err = %v, want nil %v", err, tc.wantNil)
			}
			if got := errors.Is(err, errModuleUnavailable); got != tc.isUnavailable {
				t.Errorf("errors.Is(%v, unavailable) = %v, want %v", err, got, tc.isUnavailable)
			}
			if tc.isUnavailable && !errors.Is(err, tc.err) {
				t.Errorf("err %v does not wrap the cause %v", err, tc.err)
			}
			if tc.isCtx && !errors.Is(err, tc.ctx.Err()) {
				t.Errorf("err %v does not wrap the context error", err)
			}
			lines := strings.Count(logs.String(), "\n")
			switch {
			case tc.logged && (lines != 1 || !strings.Contains(logs.String(), `"level":"ERROR"`) ||
				!strings.Contains(logs.String(), `"msg":"the test data cannot be read"`) ||
				!strings.Contains(logs.String(), `"item":"x"`) || !strings.Contains(logs.String(), `"error":`)):
				t.Errorf("want one ERROR line with the message, item and error; got:\n%s", logs.String())
			case !tc.logged && lines != 0:
				t.Errorf("want no log line; got:\n%s", logs.String())
			}
		})
	}
}
