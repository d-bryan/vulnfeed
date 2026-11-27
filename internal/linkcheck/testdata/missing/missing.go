package missing

import _ "unsafe"

//go:linkname gone example.com/up.gone
func gone() error
