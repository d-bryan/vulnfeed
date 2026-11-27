package added

import (
	_ "unsafe"

	"example.com/up"
)

//go:linkname samePair example.com/up.pair
func samePair(a, b string, strict bool) (bool, error)

//go:linkname newDB example.com/up.newDB
func newDB(dbType string) (up.DB, error)
