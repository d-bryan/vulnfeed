//go:build integration

package cpe

import (
	"sync"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec cpe-source, "CPE reads hold a bounded number of connections": 40
// concurrent listCpeVendorProducts reads all succeed, and the serve role
// never holds more than db.DriverCalls + db.PoolConns (12) connections for
// the cpe source (bound-serve-database-access design D4, D5).
func TestCpeConnectionsBounded(t *testing.T) {
	pg := loadFixtures(t)
	s := serveStore(t, pg, everyFeed)

	stop := dbtest.SampleServeConnections(t, pg)
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			if _, err := s.ListPairs(t.Context()); err != nil {
				t.Errorf("ListPairs = %v", err)
			}
		})
	}
	wg.Wait()
	peak := stop()
	if limit := db.DriverCalls + db.PoolConns; peak > limit || peak == 0 {
		t.Errorf("serve role peaked at %d connections for the cpe source, want 1 to %d", peak, limit)
	}
	t.Logf("peak serve connections: %d", peak)
}
