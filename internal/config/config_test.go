package config

import (
	"os"
	"path/filepath"
	"slices"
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

// Spec service-config, "Allowed host names setting": default.
func TestAllowedHostsDefault(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Server.AllowedHosts) != 0 {
		t.Errorf("server.allowed_hosts = %q, want empty", cfg.Server.AllowedHosts)
	}
}

// Spec service-config, "Allowed host names setting": from the file and from
// the environment, which is comma-separated.
func TestAllowedHostsSources(t *testing.T) {
	want := []string{"vulnfeed.lan", "api.home.arpa"}
	t.Run("yaml", func(t *testing.T) {
		t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "")
		cfg, err := Load(writeFile(t, "server:\n  allowed_hosts: [vulnfeed.lan, api.home.arpa]\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.Server.AllowedHosts, want) {
			t.Errorf("server.allowed_hosts = %q, want %q", cfg.Server.AllowedHosts, want)
		}
	})
	t.Run("environment", func(t *testing.T) {
		t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "vulnfeed.lan,api.home.arpa")
		cfg, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.Server.AllowedHosts, want) {
			t.Errorf("server.allowed_hosts = %q, want %q", cfg.Server.AllowedHosts, want)
		}
	})
	t.Run("environment overrides file", func(t *testing.T) {
		t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "other.lan")
		cfg, err := Load(writeFile(t, "server:\n  allowed_hosts: [vulnfeed.lan]\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.Server.AllowedHosts, []string{"other.lan"}) {
			t.Errorf("server.allowed_hosts = %q, want [other.lan]", cfg.Server.AllowedHosts)
		}
	})
}

// Spec service-config, "Allowed host names setting": an entry that is not a
// DNS host name is a usage error naming the key.
func TestAllowedHostsValidation(t *testing.T) {
	long := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 62)
	if len(long) != 254 {
		t.Fatalf("test name is %d characters, want 254", len(long))
	}
	tests := []struct {
		name  string
		value string
		ok    bool
	}{
		{"name", "vulnfeed.lan", true},
		{"single label", "box", true},
		{"mixed case and digits", "Box-1.Home.arpa", true},
		{"253 characters", long[:253], true},
		{"port", "vulnfeed.lan:8080", false},
		{"wildcard", "*", false},
		{"wildcard label", "*.lan", false},
		{"IPv4", "192.0.2.1", false},
		{"IPv6", "::1", false},
		{"scheme", "http://x", false},
		{"empty entry", "vulnfeed.lan,", false},
		{"empty middle entry", "a.lan,,b.lan", false},
		{"254 characters", long, false},
		{"leading hyphen", "-a.lan", false},
		{"trailing dot", "vulnfeed.lan.", false},
		{"underscore", "a_b.lan", false},
		{"space", "a.lan, b.lan", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", tt.value)
			_, err := Load("")
			if tt.ok && err != nil {
				t.Errorf("Load with %q: unexpected error %v", tt.value, err)
			}
			if !tt.ok && (err == nil || !strings.Contains(err.Error(), "server.allowed_hosts")) {
				t.Errorf("Load with %q: error = %v, want an error naming server.allowed_hosts", tt.value, err)
			}
		})
	}
}

// A YAML list entry that is not text is an error too, not a formatted number.
func TestAllowedHostsYAMLNotText(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "")
	_, err := Load(writeFile(t, "server:\n  allowed_hosts: [8080]\n"))
	if err == nil || !strings.Contains(err.Error(), "server.allowed_hosts") {
		t.Errorf("Load error = %v, want an error naming server.allowed_hosts", err)
	}
}

// Spec service-config: storage.dir defaults to ./data.
func TestStorageDirDefault(t *testing.T) {
	t.Setenv("VULNFEED_STORAGE_DIR", "") // viper ignores an empty value (no AllowEmptyEnv)
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage.Dir != "./data" {
		t.Errorf("storage.dir = %q, want ./data", cfg.Storage.Dir)
	}
}

// Spec service-config: VULNFEED_STORAGE_DIR overrides the default.
func TestStorageDirFromEnv(t *testing.T) {
	t.Setenv("VULNFEED_STORAGE_DIR", "/x")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Storage.Dir != "/x" {
		t.Errorf("storage.dir = %q, want /x", cfg.Storage.Dir)
	}
}

// Spec service-config: an empty storage.dir is a usage error naming the key.
func TestStorageDirEmpty(t *testing.T) {
	t.Setenv("VULNFEED_STORAGE_DIR", "")
	_, err := Load(writeFile(t, "storage:\n  dir: \"\"\n"))
	if err == nil || !strings.Contains(err.Error(), "storage.dir") {
		t.Fatalf("Load error = %v, want an error naming storage.dir", err)
	}
}
