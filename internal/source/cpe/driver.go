package cpe

import (
	_ "unsafe" // required for go:linkname

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
)

// newDB is go-cpe-dictionary's unexported db.newDB(dbType) at v0.10.0: it
// builds an RDBDriver with its dialect set and does not migrate. serve
// needs it because upstream's only exported constructor, NewDB, always runs
// MigrateDB, and a driver built outside the package has no dialect, so
// OpenDB rejects it (spike S4 decision D1; ADR-001; design D4). serve then
// calls OpenDB only, as the read-only role.
//
// The declaration is bodyless; the empty driver.s lets it compile. A rename
// upstream fails the link; a changed signature links, and
// TestLinknameSignatures fails on it. TestNewDBName (TEST-021) pins the
// behaviour.
//
//go:linkname newDB github.com/vulsio/go-cpe-dictionary/db.newDB
func newDB(dbType string) (cpedb.DB, error)
