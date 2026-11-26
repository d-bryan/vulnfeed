//go:build integration

package cve

import (
	"fmt"
	"sync"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec cve-source, "CVE reads hold a bounded number of connections": 20
// concurrent 50-ID batches all succeed, and the serve role never holds more
// than db.DriverCalls + db.PoolConns (12) connections for the cve source
// (bound-serve-database-access design D4, D5). Unknown IDs read upstream
// just like known ones, so the fixture's few CVEs are padded to 50.
func TestCveConnectionsBounded(t *testing.T) {
	pg := loadEveryFeed(t)
	s := serveStore(t, pg)
	ids := make([]string, 50)
	for i := range ids {
		ids[i] = fmt.Sprintf("CVE-2099-%04d", i+1)
	}

	stop := dbtest.SampleServeConnections(t, pg)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := s.Batch(t.Context(), ids); err != nil {
				t.Errorf("Batch = %v", err)
			}
		})
	}
	wg.Wait()
	peak := stop()
	if limit := db.DriverCalls + db.PoolConns; peak > limit || peak == 0 {
		t.Errorf("serve role peaked at %d connections for the cve source, want 1 to %d", peak, limit)
	}
	t.Logf("peak serve connections: %d", peak)
}
