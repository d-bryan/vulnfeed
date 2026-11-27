package result

import _ "unsafe"

//go:linkname samePair example.com/up.pair
func samePair(a, b string) (int, error)
