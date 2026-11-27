package qualifier

import (
	_ "unsafe"

	other "example.com/fork/other"
)

//go:linkname load example.com/up.load
func load(m other.Model, opts map[string][]byte) error
