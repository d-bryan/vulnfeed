//go:build integration

package msrc

import (
	"log/slog"
	"sync"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec msrc-source, "MSRC reads hold a bounded number of connections": 40
// concurrent getMsrcVulnerability reads all succeed, and the serve role never
// holds more than db.PoolConns (4) connections for the msrc source, which has
// no upstream driver (bound-serve-database-access design D5).
func TestMsrcConnectionsBounded(t *testing.T) {
	e := newLoadEnv(t)
	if err := e.load(t, e.source("main")); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(e.serve, defaultMSRC, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)

	stop := dbtest.SampleServeConnections(t, e.pg)
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			if _, found, err := s.Vulnerability(t.Context(), "CVE-2099-0001"); err != nil || !found {
				t.Errorf("Vulnerability = found %v, %v; want the fixture's", found, err)
			}
		})
	}
	wg.Wait()
	peak := stop()
	if peak > db.PoolConns || peak == 0 {
		t.Errorf("serve role peaked at %d connections for the msrc source, want 1 to %d", peak, db.PoolConns)
	}
	t.Logf("peak serve connections: %d", peak)
}
