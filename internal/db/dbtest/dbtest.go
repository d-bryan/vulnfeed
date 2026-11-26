//go:build integration

package dbtest

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Image is the PostgreSQL image compose runs (design D2), pinned by digest.
const Image = "docker.io/library/postgres:18.7-trixie@sha256:c699303802144847d238196173655dbbecf7a96aeca1565f2b02eb671a1f0b6b"

// Fixed throwaway credentials for the test container.
const (
	Database        = "vulnfeed"
	superuser       = "postgres"
	superPassword   = "test-superuser"
	IngestRole      = "vulnfeed_ingest"
	ingestPassword  = "test-ingest"
	ServeRole       = "vulnfeed_serve"
	servePassword   = "test-serve"
	initScriptPath  = "/docker-entrypoint-initdb.d/10-roles.sh"
	rolesSQLPath    = "/vulnfeed/sql/roles.sql"
	executableMode  = 0o755
	readOnlyFileMod = 0o644
)

// Postgres is a running test database with the vulnfeed roles created.
type Postgres struct {
	Container *tcpostgres.PostgresContainer
	// SuperuserDSN, IngestDSN and ServeDSN connect to database vulnfeed.
	SuperuserDSN, IngestDSN, ServeDSN string
}

// repoRoot returns the repository root from this file's location.
func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// startTimeout bounds the container start: image pull, initdb with the role
// script, and the two 60 s wait strategies, so a stuck start fails the test
// instead of hanging until the package timeout
// (fix-integration-test-budget design D4).
const startTimeout = 3 * time.Minute

// Start runs PostgreSQL with deploy/initdb/10-roles.sh and deploy/sql/roles.sql
// at the paths compose mounts them at, and stops it when the test ends.
func Start(t *testing.T) *Postgres {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()
	root := repoRoot()

	ctr, err := tcpostgres.Run(ctx, Image,
		tcpostgres.WithDatabase(Database),
		tcpostgres.WithUsername(superuser),
		tcpostgres.WithPassword(superPassword),
		tcpostgres.BasicWaitStrategies(),
		testcontainers.WithEnv(map[string]string{
			"VULNFEED_INGEST_PASSWORD": ingestPassword,
			"VULNFEED_SERVE_PASSWORD":  servePassword,
		}),
		testcontainers.WithFiles(
			testcontainers.ContainerFile{
				HostFilePath:      filepath.Join(root, "deploy", "initdb", "10-roles.sh"),
				ContainerFilePath: initScriptPath,
				FileMode:          executableMode,
			},
			testcontainers.ContainerFile{
				HostFilePath:      filepath.Join(root, "deploy", "sql", "roles.sql"),
				ContainerFilePath: rolesSQLPath,
				FileMode:          readOnlyFileMod,
			},
		),
	)
	// Before the error check: Run returns the container together with a
	// wait or inspect error, and with Ryuk disabled nothing else removes it
	// (fix-integration-test-budget design D4). A nil container is a no-op.
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start PostgreSQL: %v", err)
	}

	host, err := ctr.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := ctr.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	dsn := func(user, password string) string {
		u := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(user, password),
			Host:     fmt.Sprintf("%s:%s", host, port.Port()),
			Path:     "/" + Database,
			RawQuery: "sslmode=disable",
		}
		return u.String()
	}
	return &Postgres{
		Container:    ctr,
		SuperuserDSN: dsn(superuser, superPassword),
		IngestDSN:    dsn(IngestRole, ingestPassword),
		ServeDSN:     dsn(ServeRole, servePassword),
	}
}
