package db

import (
	"context"
	"database/sql/driver"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// undefinedTable is PostgreSQL's SQLSTATE for a missing relation.
const undefinedTable = "42P01"

// IsUndefinedTable reports whether err comes from a missing table, anywhere
// in its chain. Source modules read it as "never loaded": upstream wraps
// gorm's error with xerrors %w, and gorm returns pgx's *PgError unwrapped
// (the cve module's TestNeverLoadedIsUnknown proves the chain at go-cve
// v0.16.2). Shared by every source module (add-msrc-module design D9).
func IsUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == undefinedTable
}

// queryCanceled is the SQLSTATE of a statement PostgreSQL cancelled. On a
// serve connection it comes from the role's statement_timeout or an
// administrator: pgx cancels a client's own context by a socket deadline,
// never a cancel request (bound-serve-database-access design, Context).
const queryCanceled = "57014"

// IsOverloaded reports whether err means PostgreSQL refused work for lack of
// resources (SQLSTATE class 53, such as 53300 "too many connections") or
// cancelled a statement (57014), anywhere in its chain. A connect-time 53300
// arrives inside a *pgconn.ConnectError and is still overload, not
// unreachable (bound-serve-database-access design D6, O3).
func IsOverloaded(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return strings.HasPrefix(pgErr.Code, "53") || pgErr.Code == queryCanceled
}

// IsUnreachable reports whether err means PostgreSQL cannot be reached, as
// opposed to a failed query: a failed connection attempt, a network error,
// a connection that ended mid-read, or a server that is shutting down or
// refusing connections (SQLSTATE class 08, and 57P01 to 57P03). Shared by
// every source module (add-msrc-module design D9).
//
// A context that was cancelled or ran out is never "unreachable", although
// context.DeadlineExceeded implements net.Error: it ended on the caller's
// side (bound-serve-database-access D6, CR-033).
func IsUnreachable(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var connErr *pgconn.ConnectError
	if errors.As(err, &connErr) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case strings.HasPrefix(pgErr.Code, "08"),
			pgErr.Code == "57P01", pgErr.Code == "57P02", pgErr.Code == "57P03":
			return true
		}
		return false
	}
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, driver.ErrBadConn)
}
