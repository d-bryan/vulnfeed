//go:build integration

package dbtest

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// SampleServeConnections polls, as the superuser, how many backends the serve
// role holds (pg_stat_activity, usename vulnfeed_serve) until the returned
// stop is called; stop returns the highest count seen. search_path is not
// visible there, so a test measures one source at a time
// (bound-serve-database-access design D10).
func SampleServeConnections(t *testing.T, pg *Postgres) (stop func() int) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), pg.SuperuserDSN)
	if err != nil {
		t.Fatalf("connect as the superuser to sample connections: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var (
		wg   sync.WaitGroup
		peak int
		serr error
	)
	wg.Go(func() {
		for ctx.Err() == nil {
			var n int
			if err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE usename = $1`, ServeRole).Scan(&n); err != nil {
				if ctx.Err() == nil {
					serr = err
				}
				return
			}
			peak = max(peak, n)
			time.Sleep(time.Millisecond)
		}
	})
	var once sync.Once
	stop = func() int {
		once.Do(func() {
			cancel()
			wg.Wait()
			_ = conn.Close(context.Background())
			if serr != nil {
				t.Errorf("sample serve connections: %v", serr)
			}
		})
		return peak
	}
	t.Cleanup(func() { stop() })
	return stop
}
