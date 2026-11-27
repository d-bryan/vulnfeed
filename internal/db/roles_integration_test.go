//go:build integration

package db_test

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go/exec"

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

// Passwords the re-run tests hand to roles.sql: not the ones the container
// was initialised with, so a script that changed a role's password shows.
const (
	otherIngestPassword = "other-ingest-secret"
	otherServePassword  = "other-serve-secret"
)

// runRoles runs deploy/sql/roles.sql in the test container the way the
// README's own-PostgreSQL route does (harden-deployment-config D5, D8): psql
// as the superuser, with the passwords only in the environment. env entries
// are KEY=VALUE and replace the container's own; unset names are removed
// first. It returns psql's exit code and its combined output.
func runRoles(t *testing.T, pg *dbtest.Postgres, env, unset []string) (int, string) {
	t.Helper()
	var cmd []string
	if len(unset) > 0 {
		cmd = append(cmd, "env")
		for _, name := range unset {
			cmd = append(cmd, "-u", name)
		}
	}
	cmd = append(cmd, "psql", "--no-psqlrc", "-U", "postgres", "-d", "vulnfeed", "-f", "/vulnfeed/sql/roles.sql")
	code, out, err := pg.Container.Exec(context.Background(), cmd, exec.WithEnv(env), exec.Multiplexed())
	if err != nil {
		t.Fatalf("exec psql: %v", err)
	}
	b, err := io.ReadAll(out)
	if err != nil {
		t.Fatal(err)
	}
	return code, string(b)
}

// serverLog is everything the PostgreSQL container has logged so far.
func serverLog(t *testing.T, pg *dbtest.Postgres) string {
	t.Helper()
	r, err := pg.Container.Logs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Spec local-deployment, "Role script is safe to re-run" and "Role passwords
// stay off the command line": a second run with other passwords in the
// environment succeeds, changes no password, and leaves neither the error of
// a failed CREATE ROLE nor a password in the server log.
func TestRolesScriptRerun(t *testing.T) {
	pg := dbtest.Start(t)
	su := connect(t, pg.SuperuserDSN)

	code, out := runRoles(t, pg, []string{
		"VULNFEED_INGEST_PASSWORD=" + otherIngestPassword,
		"VULNFEED_SERVE_PASSWORD=" + otherServePassword,
	}, nil)
	if code != 0 {
		t.Fatalf("re-run exit code = %d, want 0; output:\n%s", code, out)
	}

	// Both roles still log in with their original passwords.
	connect(t, pg.IngestDSN)
	serve := connect(t, pg.ServeDSN)
	// bound-serve-database-access: its statements still hold after a re-run.
	checkServeLimits(t, su, serve, 50, "60000")

	logged := serverLog(t, pg)
	for _, bad := range []string{"ERROR", otherIngestPassword, otherServePassword} {
		if strings.Contains(logged, bad) {
			t.Errorf("server log contains %q:\n%s", bad, logged)
		}
	}
	for _, bad := range []string{otherIngestPassword, otherServePassword} {
		if strings.Contains(out, bad) {
			t.Errorf("psql output contains a password: %s", out)
		}
	}
}

// Spec local-deployment, "Role script is safe to re-run": with one role gone,
// the script creates it again (with the password in the environment), applies
// its read-only default, CONNECT and the bounds of
// bound-serve-database-access, and leaves the other role's password alone.
func TestRolesScriptOneRoleMissing(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	su := connect(t, pg.SuperuserDSN)
	for _, s := range []string{
		"REVOKE ALL ON DATABASE vulnfeed FROM vulnfeed_serve",
		"DROP ROLE vulnfeed_serve",
	} {
		if _, err := su.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}

	// Owner decision O3: the script's own session logs nothing, even on a
	// server set to log every statement. Prove the setting is in force with a
	// marker statement from another session first.
	for _, s := range []string{
		"ALTER SYSTEM SET log_statement = 'all'",
		"ALTER SYSTEM SET log_min_duration_statement = 0",
		"SELECT pg_reload_conf()",
	} {
		if _, err := su.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	const marker = "marker-statement-logged"
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(serverLog(t, pg), marker) {
		if time.Now().After(deadline) {
			t.Fatal("the server does not log statements after ALTER SYSTEM; the test cannot show the script keeps its own out")
		}
		if _, err := su.Exec(ctx, "SELECT '"+marker+"'"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}

	code, out := runRoles(t, pg, []string{
		"VULNFEED_INGEST_PASSWORD=" + otherIngestPassword,
		"VULNFEED_SERVE_PASSWORD=" + otherServePassword,
	}, nil)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; output:\n%s", code, out)
	}
	if logged := serverLog(t, pg); strings.Contains(logged, otherServePassword) {
		t.Errorf("server log contains the password of the role the script created:\n%s", logged)
	}

	var exists, canConnect bool
	if err := su.QueryRow(ctx, `SELECT
		EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_serve'),
		has_database_privilege('vulnfeed_serve', 'vulnfeed', 'CONNECT')`).Scan(&exists, &canConnect); err != nil {
		t.Fatal(err)
	}
	if !exists || !canConnect {
		t.Fatalf("vulnfeed_serve exists = %v, CONNECT = %v; want both", exists, canConnect)
	}

	// The new role has the password of this run, and the settings every run
	// applies.
	serveDSN := strings.Replace(pg.ServeDSN, "test-serve", otherServePassword, 1)
	serve := connect(t, serveDSN)
	var readOnly string
	if err := serve.QueryRow(ctx, "SHOW default_transaction_read_only").Scan(&readOnly); err != nil {
		t.Fatal(err)
	}
	if readOnly != "on" {
		t.Errorf("serve default_transaction_read_only = %q, want on", readOnly)
	}
	checkServeLimits(t, su, serve, 50, "60000")

	// vulnfeed_ingest exists, so its password is untouched.
	connect(t, pg.IngestDSN)
}

// Spec local-deployment, "Role passwords stay off the command line": a
// password variable that is not set stops the script with a message naming
// it, before any role is created.
func TestRolesScriptPasswordUnset(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	su := connect(t, pg.SuperuserDSN)
	for _, s := range []string{
		"REVOKE ALL ON DATABASE vulnfeed FROM vulnfeed_serve",
		"DROP ROLE vulnfeed_serve",
	} {
		if _, err := su.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}

	// The container's own environment holds both variables; exec inherits
	// it, so the variable is removed explicitly.
	code, out := runRoles(t, pg, nil, []string{"VULNFEED_SERVE_PASSWORD"})
	if code == 0 {
		t.Fatalf("exit code = 0, want non-zero; output:\n%s", out)
	}
	if !strings.Contains(out, "VULNFEED_SERVE_PASSWORD") {
		t.Errorf("output does not name VULNFEED_SERVE_PASSWORD:\n%s", out)
	}
	var exists bool
	if err := su.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_serve')`).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Error("vulnfeed_serve was created although its password was not set")
	}
}
