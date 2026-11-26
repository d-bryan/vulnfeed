//go:build integration

package oval

import (
	"sync"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec oval-source, "OVAL reads hold a bounded number of connections": 40
// concurrent listOvalByCve reads all succeed, and the serve role never holds
// more than db.DriverCalls + db.PoolConns (12) connections for the oval
// source (bound-serve-database-access design D4, D5). The spec scenario
// names debian/13; the fixture's loaded debian/12 shows the same bound.
func TestOvalConnectionsBounded(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	loadFixtures(t, ingestDSN)
	s := serveStore(t, pg.ServeDSN)

	stop := dbtest.SampleServeConnections(t, pg)
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			defs, err := s.ByCve(t.Context(), "debian", "12", "CVE-2006-10003", "")
			if err != nil || len(defs) == 0 {
				t.Errorf("ByCve = %d definitions, %v; want the fixture's", len(defs), err)
			}
		})
	}
	wg.Wait()
	peak := stop()
	if limit := db.DriverCalls + db.PoolConns; peak > limit || peak == 0 {
		t.Errorf("serve role peaked at %d connections for the oval source, want 1 to %d", peak, limit)
	}
	t.Logf("peak serve connections: %d", peak)
}
