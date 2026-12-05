//go:build integration

package main

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// serveRoleLimit is the serve role's CONNECTION LIMIT in deploy/sql/roles.sql.
const serveRoleLimit = 50

// holdServeConnections opens n connections as the serve role and keeps them
// open until the test ends.
func holdServeConnections(t *testing.T, pg *dbtest.Postgres, n int) {
	t.Helper()
	conns := make([]*pgx.Conn, n)
	var wg sync.WaitGroup
	for i := range conns {
		wg.Go(func() {
			c, err := pgx.Connect(context.Background(), pg.ServeDSN)
			if err != nil {
				t.Errorf("serve connection %d: %v", i+1, err)
				return
			}
			conns[i] = c
		})
	}
	wg.Wait()
	t.Cleanup(func() {
		for _, c := range conns {
			if c != nil {
				_ = c.Close(context.Background())
			}
		}
	})
	if t.Failed() {
		t.FailNow()
	}
}

// Spec local-deployment, "First run creates the roles": scenario "Ingest
// connects while serve is at its limit" (bound-serve-database-access design
// D8). No source module reads PostgreSQL any more (cve, cpe, oval and msrc
// read their generations in storage.dir), so no request of serve's needs a
// serve connection and the per-source overload cases are gone with cve's
// PostgreSQL reads (owned-sqlite-storage phase 4 ruling F3).
func TestServeRoleLimitKeepsIngest(t *testing.T) {
	pg := dbtest.Start(t)
	holdServeConnections(t, pg, serveRoleLimit)

	in, err := pgx.Connect(t.Context(), pg.IngestDSN)
	if err != nil {
		t.Fatalf("ingest connection with serve at its limit: %v", err)
	}
	_ = in.Close(t.Context())

	c, err := pgx.Connect(t.Context(), pg.ServeDSN)
	if err == nil {
		_ = c.Close(t.Context())
		t.Fatal("a 51st serve connection succeeded")
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "53300" {
		t.Errorf("51st serve connection = %v, want SQLSTATE 53300", err)
	}
}
