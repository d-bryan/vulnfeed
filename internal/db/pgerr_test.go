package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// add-msrc-module design D9: one implementation for every source module.
func TestIsUnreachable(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"nil":                      {nil, false},
		"network error":            {fmt.Errorf("dial: %w", &net.OpError{Op: "dial", Err: errors.New("connection refused")}), true},
		"admin shutdown 57P01":     {&pgconn.PgError{Code: "57P01"}, true},
		"crash shutdown 57P02":     {&pgconn.PgError{Code: "57P02"}, true},
		"cannot connect now 57P03": {&pgconn.PgError{Code: "57P03"}, true},
		"connection failure 08006": {&pgconn.PgError{Code: "08006"}, true},
		"unexpected EOF":           {fmt.Errorf("read: %w", io.ErrUnexpectedEOF), true},
		"bad connection":           {fmt.Errorf("query: %w", driver.ErrBadConn), true},
		"syntax error 42601":       {&pgconn.PgError{Code: "42601"}, false},
		"undefined table 42P01":    {&pgconn.PgError{Code: "42P01"}, false},
		"plain error":              {errors.New("boom"), false},
		// CR-033: DeadlineExceeded implements net.Error, but a context that
		// ended is the caller's doing, not an unreachable database.
		"context canceled":         {context.Canceled, false},
		"context deadline":         {context.DeadlineExceeded, false},
		"wrapped context canceled": {fmt.Errorf("query: %w", context.Canceled), false},
		"wrapped context deadline": {fmt.Errorf("query: %w", context.DeadlineExceeded), false},
	} {
		if got := IsUnreachable(tc.err); got != tc.want {
			t.Errorf("%s: IsUnreachable = %v, want %v", name, got, tc.want)
		}
	}
}

func TestIsUndefinedTable(t *testing.T) {
	if !IsUndefinedTable(fmt.Errorf("x: %w", &pgconn.PgError{Code: "42P01"})) || IsUndefinedTable(errors.New("42P01")) {
		t.Error("IsUndefinedTable should match SQLSTATE 42P01 only")
	}
	if IsUndefinedTable(nil) {
		t.Error("IsUndefinedTable(nil) = true")
	}
}
