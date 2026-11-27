// Package ok links every function of up with up's signatures, under other
// parameter names and an aliased import.
package ok

import (
	_ "unsafe"

	o "example.com/other"
	updb "example.com/up"
)

//go:linkname newDB example.com/up.newDB
func newDB(t string) (updb.DB, error)

//go:linkname matchRow example.com/up.match
func matchRow(specified string, base updb.Model, more ...*updb.Model) (bool, bool, error)

//go:linkname samePair example.com/up.pair
func samePair(x string, y string) (ok bool, err error)

//go:linkname load example.com/up.load
func load(model o.Model, options map[string][]byte) error
