package s4

// Workaround W3: pull each upstream's unexported constructor newDB(dbType) through
// go:linkname. It returns an *RDBDriver with its unexported name field set and does
// not call MigrateDB. Bodyless declarations need the empty linkname.s in the package.

import (
	_ "unsafe" // required for go:linkname

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	ovaldb "github.com/vulsio/goval-dictionary/db"
)

//go:linkname cveNewDB github.com/vulsio/go-cve-dictionary/db.newDB
func cveNewDB(dbType string) (cvedb.DB, error)

//go:linkname cpeNewDB github.com/vulsio/go-cpe-dictionary/db.newDB
func cpeNewDB(dbType string) (cpedb.DB, error)

//go:linkname ovalNewDB github.com/vulsio/goval-dictionary/db.newDB
func ovalNewDB(dbType string) (ovaldb.DB, error)
