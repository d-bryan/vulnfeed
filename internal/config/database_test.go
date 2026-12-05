package config

import (
	"strings"
	"testing"
)

// databaseVars are the environment variables that set the PostgreSQL
// settings vulnfeed no longer has.
var databaseVars = []string{"VULNFEED_DATABASE_INGEST_DSN", "VULNFEED_DATABASE_SERVE_DSN", "VULNFEED_DATABASE_SERVE_ROLE"}

// clearDatabaseEnv leaves every database variable empty, which Load treats
// as unset, as it does every other VULNFEED_* variable.
func clearDatabaseEnv(t *testing.T) {
	t.Helper()
	for _, k := range databaseVars {
		t.Setenv(k, "")
	}
}

// refusal is the error Load returns for a leftover PostgreSQL setting key.
func refusal(key string) string {
	return key + ": PostgreSQL is no longer used; vulnfeed keeps all data in storage.dir. " +
		"Remove the database settings and run vulnfeed ingest for each source"
}

// Review focus 1 (owned-sqlite-storage phase 4, owner decision D1 A): a
// database setting left in the config file or the environment fails Load
// with one fixed text that names the first offending key, in sorted order,
// and storage.dir, and never repeats the value, which may hold a password.
func TestLoadRefusesDatabaseSettings(t *testing.T) {
	for _, tc := range []struct {
		name string
		file string
		env  map[string]string
		key  string
	}{
		{name: "file serve_dsn", file: "database:\n  serve_dsn: postgres://u:s3cret@db/vulnfeed\n", key: "database.serve_dsn"}, //nolint:gosec // G101: a fake password the test checks never leaks
		{name: "file ingest_dsn", file: "database:\n  ingest_dsn: postgres://u:s3cret@db/vulnfeed\n", key: "database.ingest_dsn"},
		{name: "file unknown key", file: "database:\n  foo: bar\n", key: "database.foo"},
		{name: "file sorted first", file: "database:\n  serve_role: r\n  ingest_dsn: s3cret\n", key: "database.ingest_dsn"},
		{name: "file empty block", file: "database: {}\n", key: "database"},
		{name: "file scalar", file: "database: s3cret\n", key: "database"},
		{name: "file upper case", file: "Database:\n  Serve_DSN: s3cret\n", key: "database.serve_dsn"},
		{name: "env serve_dsn", env: map[string]string{"VULNFEED_DATABASE_SERVE_DSN": "postgres://u:s3cret@db/vulnfeed"}, key: "database.serve_dsn"}, //nolint:gosec // G101: as above
		{name: "env ingest_dsn", env: map[string]string{"VULNFEED_DATABASE_INGEST_DSN": "s3cret"}, key: "database.ingest_dsn"},
		{name: "env serve_role", env: map[string]string{"VULNFEED_DATABASE_SERVE_ROLE": "s3cret"}, key: "database.serve_role"},
		{
			name: "env and file sorted together",
			file: "database:\n  serve_role: s3cret\n",
			env:  map[string]string{"VULNFEED_DATABASE_INGEST_DSN": "s3cret"},
			key:  "database.ingest_dsn",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearDatabaseEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			path := ""
			if tc.file != "" {
				path = writeFile(t, tc.file)
			}
			_, err := Load(path)
			if err == nil {
				t.Fatalf("Load = nil error, want %q", refusal(tc.key))
			}
			if got, want := err.Error(), refusal(tc.key); got != want {
				t.Errorf("Load error = %q, want %q", got, want)
			}
			if strings.Contains(err.Error(), "s3cret") {
				t.Errorf("Load error repeats the value: %v", err)
			}
		})
	}
}

// With no database setting, and the database variables empty, Load succeeds.
func TestLoadWithoutDatabaseSettings(t *testing.T) {
	clearDatabaseEnv(t)
	if _, err := Load(writeFile(t, "server:\n  listen: 127.0.0.1:9090\n")); err != nil {
		t.Errorf("Load = %v, want no error", err)
	}
}

// Load("") needs no PostgreSQL setting: the Config has no database field,
// and storage.dir has its default.
func TestLoadHasNoDatabaseDefaults(t *testing.T) {
	clearDatabaseEnv(t)
	t.Setenv("VULNFEED_STORAGE_DIR", "")
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load(\"\") = %v, want no error", err)
	}
	if cfg.Storage.Dir != DefaultStorageDir {
		t.Errorf("storage.dir = %q, want %q", cfg.Storage.Dir, DefaultStorageDir)
	}
}
