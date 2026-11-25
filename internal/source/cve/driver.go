package cve

import (
	_ "unsafe" // required for go:linkname

	cvedb "github.com/vulsio/go-cve-dictionary/db"
)

// newDB is go-cve-dictionary's unexported db.newDB(dbType): it builds an
// RDBDriver with its dialect set and does not migrate. serve needs it
// because upstream's only exported constructor, NewDB, always runs
// MigrateDB, and a driver built outside the package has no dialect, so
// OpenDB rejects it (spike S4 decision D1; ADR-001). serve then calls
// OpenDB only, as the read-only role.
//
// The declaration is bodyless; the empty driver.s lets it compile. A rename
// or a changed signature upstream fails the link, and TestNewDBName
// (TEST-021) pins the behaviour.
//
//go:linkname newDB github.com/vulsio/go-cve-dictionary/db.newDB
func newDB(dbType string) (cvedb.DB, error)
