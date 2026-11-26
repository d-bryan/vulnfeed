package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile writes a config file in a temp directory and returns its path.
func writeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "vulnfeed.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil { //nolint:gosec // G703: a fixed name under t.TempDir()
		t.Fatal(err)
	}
	return p
}

// Spec service-config, "Settings resolve in a fixed order": default only.
func TestDefaultListen(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "") // viper ignores an empty value (no AllowEmptyEnv)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != "127.0.0.1:8080" {
		t.Errorf("server.listen = %q, want 127.0.0.1:8080", cfg.Server.Listen)
	}
}

// Spec service-config: file overrides default.
func TestFileOverridesDefault(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "") // viper ignores an empty value (no AllowEmptyEnv)
	cfg, err := Load(writeFile(t, "server:\n  listen: 127.0.0.1:9090\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != "127.0.0.1:9090" {
		t.Errorf("server.listen = %q, want 127.0.0.1:9090", cfg.Server.Listen)
	}
}

// Spec service-config: environment overrides file; "Environment variable names".
func TestEnvOverridesFile(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "0.0.0.0:8080")
	cfg, err := Load(writeFile(t, "server:\n  listen: 127.0.0.1:9090\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Listen != "0.0.0.0:8080" {
		t.Errorf("server.listen = %q, want 0.0.0.0:8080", cfg.Server.Listen)
	}
}

// Spec service-config, "Config file location": missing file named on the command line.
func TestMissingConfigFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.yaml")
	_, err := Load(missing)
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Fatalf("Load(%q) error = %v, want an error naming the path", missing, err)
	}
}

// Spec service-config, "Config file location": a file that is not YAML.
func TestInvalidYAML(t *testing.T) {
	p := writeFile(t, "server: [unclosed\n")
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), p) {
		t.Fatalf("Load error = %v, want an error naming the path", err)
	}
}

// Spec service-config, "Config file location": unknown key.
func TestUnknownKey(t *testing.T) {
	_, err := Load(writeFile(t, "server:\n  lisen: 127.0.0.1:9090\n"))
	if err == nil || !strings.Contains(err.Error(), "lisen") {
		t.Fatalf("Load error = %v, want an error naming the unknown key", err)
	}
}

// Spec service-config, "Listen address setting".
func TestListenValidation(t *testing.T) {
	tests := []struct {
		listen string
		ok     bool
	}{
		{"127.0.0.1:8080", true},
		{"[::1]:8080", true},
		{"localhost:8080", true},
		{"0.0.0.0:8080", true},
		{"127.0.0.1:65535", true},
		{"127.0.0.1:0", false},
		{"127.0.0.1:70000", false},
		{"127.0.0.1:-1", false},
		{"example.com:80", false},
		{"noport", false},
		{":8080", false},
	}
	for _, tt := range tests {
		t.Run(tt.listen, func(t *testing.T) {
			t.Setenv("VULNFEED_SERVER_LISTEN", tt.listen)
			_, err := Load("")
			if tt.ok && err != nil {
				t.Errorf("Load with %q: unexpected error %v", tt.listen, err)
			}
			if !tt.ok && (err == nil || !strings.Contains(err.Error(), "server.listen")) {
				t.Errorf("Load with %q: error = %v, want an error naming server.listen", tt.listen, err)
			}
		})
	}
}
