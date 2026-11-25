package ingest

import "testing"

// Design D3: every lock uses the vulnfeed namespace key, and the keys of
// different source names differ.
func TestLockKeysDistinct(t *testing.T) {
	seen := map[[2]int32]string{}
	for _, name := range []string{"cve", "cpe", "oval", "msrc", "s", "t", "fake"} {
		k1, k2 := LockKeys(name)
		if k1 != 0x76666564 {
			t.Errorf("namespace key = %#x, want 0x76666564", k1)
		}
		if prev, ok := seen[[2]int32{k1, k2}]; ok {
			t.Errorf("%s and %s share a lock key", name, prev)
		}
		seen[[2]int32{k1, k2}] = name
	}
}
