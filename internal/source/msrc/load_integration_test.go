//go:build integration

package msrc

import (
	"context"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
)

// loadEnv is a prepared database plus a fake upstream with commit A on main.
// It feeds serve's PostgreSQL read tests through loadDB until Task 11 moves
// those reads to storage.dir; the load itself is tested in load_test.go.
type loadEnv struct {
	pg       *dbtest.Postgres
	ingest   string
	serve    string
	upstream *msrctest.Upstream
}

func newLoadEnv(t *testing.T) *loadEnv {
	t.Helper()
	pg := preparedDB(t)
	up := msrctest.New(t)
	up.Publish(t, "main", shaA, vulnsA, supA)
	in, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return &loadEnv{pg: pg, ingest: in, serve: pg.ServeDSN, upstream: up}
}

// source returns an msrc source reading from the fake upstream, with any
// further options after the base URLs.
func (e *loadEnv) source(ref string, opts ...Option) *Source {
	opts = append([]Option{WithBaseURLs(e.upstream.URL, e.upstream.URL)}, opts...)
	return NewSource(config.MSRCSource{Enabled: true, Ref: ref}, "", opts...)
}

func (e *loadEnv) load(t *testing.T, s *Source) error {
	t.Helper()
	return s.loadDB(context.Background(), e.ingest)
}
