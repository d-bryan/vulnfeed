package config

import (
	"strings"
	"testing"
)

// clearDatabaseEnv makes the database settings fall back to their defaults
// (viper ignores an empty value).
func clearDatabaseEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"VULNFEED_DATABASE_INGEST_DSN", "VULNFEED_DATABASE_SERVE_DSN", "VULNFEED_DATABASE_SERVE_ROLE"} {
		t.Setenv(k, "")
	}
}

// Spec service-config, "Database connection settings": defaults.
func TestDatabaseDefaults(t *testing.T) {
	clearDatabaseEnv(t)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := cfg.Database.IngestDSN, "postgres://vulnfeed_ingest@127.0.0.1:5432/vulnfeed"; got != want {
		t.Errorf("database.ingest_dsn = %q, want %q", got, want)
	}
	if got, want := cfg.Database.ServeDSN, "postgres://vulnfeed_serve@127.0.0.1:5432/vulnfeed"; got != want {
		t.Errorf("database.serve_dsn = %q, want %q", got, want)
	}
	if got, want := cfg.Database.ServeRole, "vulnfeed_serve"; got != want {
		t.Errorf("database.serve_role = %q, want %q", got, want)
	}
}

// Spec service-config: environment names.
func TestDatabaseEnvNames(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", "postgres://a@db:5432/vulnfeed")
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", "host=db user=b dbname=vulnfeed")
	t.Setenv("VULNFEED_DATABASE_SERVE_ROLE", "reader")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.IngestDSN != "postgres://a@db:5432/vulnfeed" ||
		cfg.Database.ServeDSN != "host=db user=b dbname=vulnfeed" ||
		cfg.Database.ServeRole != "reader" {
		t.Errorf("database = %+v", cfg.Database)
	}
}

// Spec service-config: invalid connection string; the password never leaks.
func TestInvalidDSN(t *testing.T) {
	clearDatabaseEnv(t)
	for _, dsn := range []string{"postgres://[bad", "postgres://u:s3cret@[bad", "host=x port=notaport password=s3cret"} {
		t.Run(dsn, func(t *testing.T) {
			t.Setenv("VULNFEED_DATABASE_SERVE_DSN", dsn)
			_, err := Load("")
			if err == nil || !strings.Contains(err.Error(), "database.serve_dsn") {
				t.Fatalf("error = %v, want one naming database.serve_dsn", err)
			}
			if strings.Contains(err.Error(), "s3cret") {
				t.Errorf("error leaks the password: %v", err)
			}
		})
	}
}

// Spec service-config: search_path is set by vulnfeed only.
func TestDSNWithSearchPathRejected(t *testing.T) {
	clearDatabaseEnv(t)
	for _, dsn := range []string{
		"postgres://u@h:5432/vulnfeed?search_path=public",
		"host=h user=u dbname=vulnfeed search_path=public",
	} {
		t.Run(dsn, func(t *testing.T) {
			t.Setenv("VULNFEED_DATABASE_INGEST_DSN", dsn)
			_, err := Load("")
			if err == nil || !strings.Contains(err.Error(), "database.ingest_dsn") || !strings.Contains(err.Error(), "search_path") {
				t.Fatalf("error = %v, want one naming database.ingest_dsn and search_path", err)
			}
		})
	}
}

// Spec service-config, "Serve role setting".
func TestServeRoleValidation(t *testing.T) {
	clearDatabaseEnv(t)
	for _, tt := range []struct {
		role string
		ok   bool
	}{
		{"vulnfeed_serve", true},
		{"_r1", true},
		{"serve; drop", false},
		{"Serve", false},
		{"1serve", false},
		{strings.Repeat("a", 63), true},
		{strings.Repeat("a", 64), false},
	} {
		t.Run(tt.role, func(t *testing.T) {
			t.Setenv("VULNFEED_DATABASE_SERVE_ROLE", tt.role)
			_, err := Load("")
			if tt.ok && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.ok && (err == nil || !strings.Contains(err.Error(), "database.serve_role")) {
				t.Errorf("error = %v, want one naming database.serve_role", err)
			}
		})
	}
}
