package config

import (
	"strings"
	"testing"
	"time"
)

// Spec service-config, "Stale threshold setting": default.
func TestStaleAfterDefault(t *testing.T) {
	t.Setenv("VULNFEED_STALE_AFTER", "")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StaleAfter != 168*time.Hour {
		t.Errorf("stale_after = %v, want 168h", cfg.StaleAfter)
	}
}

// Spec service-config, "Stale threshold setting": environment override.
func TestStaleAfterEnv(t *testing.T) {
	t.Setenv("VULNFEED_STALE_AFTER", "72h")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StaleAfter != 72*time.Hour {
		t.Errorf("stale_after = %v, want 72h", cfg.StaleAfter)
	}
}

// Spec service-config, "Stale threshold setting": invalid duration (design D11).
func TestStaleAfterInvalid(t *testing.T) {
	for _, v := range []string{"0s", "-1h", "soon", "7d"} {
		t.Run(v, func(t *testing.T) {
			_, err := Load(writeFile(t, "stale_after: "+v+"\n"))
			if err == nil {
				t.Fatalf("stale_after %q accepted", v)
			}
			if !strings.Contains(err.Error(), "stale_after") {
				t.Errorf("error %q does not name stale_after", err)
			}
			if v == "7d" && !strings.Contains(err.Error(), "168h") {
				t.Errorf("error %q does not suggest 168h", err)
			}
		})
	}
}

// Spec service-config, "Ingest proxy setting": default.
func TestHTTPProxyDefault(t *testing.T) {
	t.Setenv("VULNFEED_INGEST_HTTP_PROXY", "")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Ingest.HTTPProxy != "" {
		t.Errorf("ingest.http_proxy = %q, want empty", cfg.Ingest.HTTPProxy)
	}
}

// Spec service-config, "Ingest proxy setting": environment name.
func TestHTTPProxyEnv(t *testing.T) {
	t.Setenv("VULNFEED_INGEST_HTTP_PROXY", "http://proxy.internal:3128")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Ingest.HTTPProxy != "http://proxy.internal:3128" {
		t.Errorf("ingest.http_proxy = %q", cfg.Ingest.HTTPProxy)
	}
}

// Spec service-config, "Ingest proxy setting": invalid proxy hides credentials.
func TestHTTPProxyInvalid(t *testing.T) {
	for _, v := range []string{"ftp://user:secret@proxy", "proxy:3128", "http://", "http://user:secret@[bad"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv("VULNFEED_INGEST_HTTP_PROXY", v)
			_, err := Load("")
			if err == nil {
				t.Fatalf("ingest.http_proxy %q accepted", v)
			}
			if !strings.Contains(err.Error(), "ingest.http_proxy") {
				t.Errorf("error %q does not name ingest.http_proxy", err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("error %q repeats the credentials", err)
			}
		})
	}
}

// Valid https proxies with credentials are accepted.
func TestHTTPProxyValid(t *testing.T) {
	t.Setenv("VULNFEED_INGEST_HTTP_PROXY", "https://user:secret@proxy.internal:3128")
	if _, err := Load(""); err != nil {
		t.Fatal(err)
	}
}
