//go:build integration

package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// checkServeLimits asserts the serve role's connection limit, that the ingest
// role has none, and the statement_timeout (in milliseconds) that serve, a
// session of the serve role, sees.
func checkServeLimits(t *testing.T, su, serve *pgx.Conn, limit int, timeout string) {
	t.Helper()
	ctx := context.Background()
	var serveLimit, ingestLimit int
	if err := su.QueryRow(ctx, `SELECT
		(SELECT rolconnlimit FROM pg_roles WHERE rolname = 'vulnfeed_serve'),
		(SELECT rolconnlimit FROM pg_roles WHERE rolname = 'vulnfeed_ingest')`).Scan(&serveLimit, &ingestLimit); err != nil {
		t.Fatal(err)
	}
	if serveLimit != limit || ingestLimit != -1 {
		t.Errorf("rolconnlimit: serve %d, ingest %d; want %d and -1", serveLimit, ingestLimit, limit)
	}
	var setting string
	if err := serve.QueryRow(ctx, `SELECT setting FROM pg_settings WHERE name = 'statement_timeout'`).Scan(&setting); err != nil {
		t.Fatal(err)
	}
	if setting != timeout {
		t.Errorf("serve statement_timeout = %s ms, want %s", setting, timeout)
	}
}

// Spec local-deployment, "First run creates the roles"; S4 role recipe.
func TestRolesScript(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	su := connect(t, pg.SuperuserDSN)

	var ingestCreate, ingestConnect, serveConnect, serveCreate bool
	err := su.QueryRow(ctx, `SELECT
		has_database_privilege('vulnfeed_ingest', 'vulnfeed', 'CREATE'),
		has_database_privilege('vulnfeed_ingest', 'vulnfeed', 'CONNECT'),
		has_database_privilege('vulnfeed_serve',  'vulnfeed', 'CONNECT'),
		has_database_privilege('vulnfeed_serve',  'vulnfeed', 'CREATE')`).
		Scan(&ingestCreate, &ingestConnect, &serveConnect, &serveCreate)
	if err != nil {
		t.Fatal(err)
	}
	if !ingestCreate || !ingestConnect || !serveConnect || serveCreate {
		t.Errorf("privileges: ingest CREATE=%v CONNECT=%v, serve CONNECT=%v CREATE=%v",
			ingestCreate, ingestConnect, serveConnect, serveCreate)
	}

	// Both roles log in with the passwords the init script received.
	connect(t, pg.IngestDSN)
	serve := connect(t, pg.ServeDSN)

	var readOnly string
	if err := serve.QueryRow(ctx, "SHOW default_transaction_read_only").Scan(&readOnly); err != nil {
		t.Fatal(err)
	}
	if readOnly != "on" {
		t.Errorf("serve default_transaction_read_only = %q, want on", readOnly)
	}

	// bound-serve-database-access design D8: serve can never take the
	// connections ingest or an administrator needs, and no statement of
	// serve's runs past 60 s.
	checkServeLimits(t, su, serve, 50, "60000")

	// The statements deploy/README.md documents, "Serve's connection limit
	// and statement timeout": undo, then apply twice, since they must be
	// safe to run again. Role settings apply to new sessions only.
	for _, s := range []string{
		"ALTER ROLE vulnfeed_serve CONNECTION LIMIT -1;",
		"ALTER ROLE vulnfeed_serve RESET statement_timeout;",
	} {
		if _, err := su.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	checkServeLimits(t, su, connect(t, pg.ServeDSN), -1, "0")
	for range 2 {
		for _, s := range []string{
			"ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;",
			"ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';",
		} {
			if _, err := su.Exec(ctx, s); err != nil {
				t.Fatalf("%s: %v", s, err)
			}
		}
	}
	checkServeLimits(t, su, connect(t, pg.ServeDSN), 50, "60000")

	var publicTables int
	if err := su.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'`).Scan(&publicTables); err != nil {
		t.Fatal(err)
	}
	if publicTables != 0 {
		t.Errorf("public holds %d tables, want 0", publicTables)
	}
}
