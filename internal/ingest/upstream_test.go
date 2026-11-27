package ingest

import (
	"runtime"
	"testing"
)

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// every key the upstream libraries read holds its listed value (design D7,
// with the accepted log-json amendment; spike S4 key table).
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
		"http-proxy":      "http://proxy.internal:3128",
	}
	if len(got) != len(want) {
		t.Errorf("UpstreamSettings has %d keys, want %d: %v", len(got), len(want), got)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %#v, want %#v", k, got[k], w)
		}
	}
}
