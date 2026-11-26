package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgproto3"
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

// bound-serve-database-access design D6, O3: lack of resources (class 53) and
// a statement cancelled by statement_timeout (57014) are overload, also when a
// connect-time 53300 arrives inside a ConnectError.
func TestIsOverloaded(t *testing.T) {
	connRefused := &pgconn.ConnectError{}
	for name, tc := range map[string]struct {
		err  error
		want bool
	}{
		"nil":                          {nil, false},
		"insufficient resources 53000": {&pgconn.PgError{Code: "53000"}, true},
		"disk full 53100":              {&pgconn.PgError{Code: "53100"}, true},
		"out of memory 53200":          {&pgconn.PgError{Code: "53200"}, true},
		"too many connections 53300":   {&pgconn.PgError{Code: "53300"}, true},
		"configuration limit 53400":    {&pgconn.PgError{Code: "53400"}, true},
		"query canceled 57014":         {fmt.Errorf("read: %w", &pgconn.PgError{Code: "57014"}), true},
		"53300 inside a ConnectError":  {connectErrorWrapping(t, &pgconn.PgError{Code: "53300"}), true},
		"connection failure 08006":     {&pgconn.PgError{Code: "08006"}, false},
		"admin shutdown 57P01":         {&pgconn.PgError{Code: "57P01"}, false},
		"undefined table 42P01":        {&pgconn.PgError{Code: "42P01"}, false},
		"bare ConnectError":            {connRefused, false},
	} {
		if got := IsOverloaded(tc.err); got != tc.want {
			t.Errorf("%s: IsOverloaded = %v, want %v", name, got, tc.want)
		}
	}
}

// connectErrorWrapping returns the error pgconn gives when the server answers
// the startup message with cause: a *pgconn.ConnectError holding a
// perDialConnectError holding the *PgError. ConnectError's cause is
// unexported, so the test connects to a fake server that refuses.
func connectErrorWrapping(t *testing.T, cause *pgconn.PgError) error {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		be := pgproto3.NewBackend(conn, conn)
		if _, err := be.ReceiveStartupMessage(); err != nil {
			return
		}
		be.Send(&pgproto3.ErrorResponse{Severity: "FATAL", Code: cause.Code, Message: "refused by the test server"})
		_ = be.Flush()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := pgconn.Connect(ctx, "postgres://u@"+ln.Addr().String()+"/d?sslmode=disable")
	if err == nil {
		_ = c.Close(ctx)
		t.Fatal("connect to the refusing test server succeeded")
	}
	var connErr *pgconn.ConnectError
	if !errors.As(err, &connErr) {
		t.Fatalf("connect error %T is not a *pgconn.ConnectError", err)
	}
	return err
}

func TestIsUndefinedTable(t *testing.T) {
	if !IsUndefinedTable(fmt.Errorf("x: %w", &pgconn.PgError{Code: "42P01"})) || IsUndefinedTable(errors.New("42P01")) {
		t.Error("IsUndefinedTable should match SQLSTATE 42P01 only")
	}
	if IsUndefinedTable(nil) {
		t.Error("IsUndefinedTable(nil) = true")
	}
}
