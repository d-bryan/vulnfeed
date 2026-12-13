package ingest

import (
	"net/http"
	"runtime"
	"testing"
)

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// every key the upstream libraries read holds its listed value (design D7,
// with the accepted log-json amendment; ADR-001's key list).
func TestSetUpstreamSettings(t *testing.T) {
	withFetchTimeouts(t, idleTimeout, headerTimeout)
	if err := SetUpstreamSettings("http://proxy.internal:3128"); err != nil {
		t.Fatal(err)
	}
	got := UpstreamSettings()
	want := map[string]any{
		"batch-size":      25,
		"threads":         runtime.NumCPU(),
		"wait":            0,
		"full":            false,
		"without-jvncert": false,
		"no-details":      false,
		"log-json":        true,
		// Empty whatever proxy is set: the proxy goes on the default
		// transport instead (harden-ingest-fetch design D2, owner decision
		// O1 b).
		"http-proxy": "",
	}
	if len(got) != len(want) {
		t.Errorf("UpstreamSettings has %d keys, want %d: %v", len(got), len(want), got)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %#v, want %#v", k, got[k], w)
		}
	}

	// The proxy reaches every upstream fetch through the default transport,
	// for https and http feeds alike.
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok || tr.Proxy == nil {
		t.Fatalf("http.DefaultTransport is %T with no Proxy", http.DefaultTransport)
	}
	for _, target := range []string{"https://ghcr.io/v2/", "http://cdn.example.invalid/feed.json"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
		if err != nil {
			t.Fatal(err)
		}
		u, err := tr.Proxy(req)
		if err != nil || u == nil || u.String() != "http://proxy.internal:3128" {
			t.Errorf("proxy for %s = %v, %v; want http://proxy.internal:3128", target, u, err)
		}
	}
}
