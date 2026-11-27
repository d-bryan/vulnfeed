package oval

import (
	_ "unsafe" // required for go:linkname

	ovaldb "github.com/vulsio/goval-dictionary/db"
)

// newDB is goval-dictionary's unexported db.newDB(dbType) at v0.15.3
// (db/db.go): it builds an RDBDriver with its dialect set and does not
// migrate. serve needs it because upstream's only exported constructor,
// NewDB, always runs MigrateDB, and a driver built outside the package has
// no dialect (spike S4 decision D1; ADR-001; design D7). serve then calls
// OpenDB only, as the read-only role.
//
// The declaration is bodyless; the empty driver.s lets it compile. A rename
// upstream fails the link; a changed signature links, and
// TestLinknameSignatures fails on it. TestNewDBName (TEST-021) pins the
// behaviour.
//
//go:linkname newDB github.com/vulsio/goval-dictionary/db.newDB
func newDB(dbType string) (ovaldb.DB, error)
