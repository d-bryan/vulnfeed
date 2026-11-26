package ingest

import (
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// Design D3: every lock uses the vulnfeed namespace key, and the keys of
// different source names differ. No source shares the key that db.Prepare
// reserves (harden-ingest-runs design D7).
func TestLockKeysDistinct(t *testing.T) {
	p1, p2 := db.PrepareLockKeys()
	if p1 != db.AdvisoryLockNamespace {
		t.Errorf("prepare namespace key = %#x, want %#x", p1, db.AdvisoryLockNamespace)
	}
	seen := map[[2]int32]string{{p1, p2}: "db.Prepare"}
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
