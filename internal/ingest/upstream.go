package ingest

import (
	"runtime"

	"github.com/spf13/viper"
)

// This is the only file allowed to touch the global viper instance
// (forbidigo exclusion in .golangci.yml). The pinned upstream libraries read
// their settings from it; our own configuration uses a private instance.

// upstreamKeys lists every global viper key the pinned upstream libraries
// read from library code (spikes/s4/RESULT.md key table, re-read at go-cve
// v0.16.2, go-cpe v0.10.0 and goval v0.15.3).
var upstreamKeys = []string{
	"batch-size", "threads", "wait", "full", "without-jvncert", "no-details", "log-json", "http-proxy",
}

// SetUpstreamSettings sets every upstream key (spec ingest-runs, "Upstream
// library settings are set by ingest only"; design D7). ingest calls it once
// at start, before any item loads; serve and spec never call it.
//
//   - batch-size: 25 for every source (spike S4 decision D2).
//   - threads: the number of CPUs, go-cpe's default; unset, go-cpe's worker
//     pool starts no workers and ingest hangs (spike S4).
//   - wait, full, without-jvncert, no-details: the upstream defaults.
//   - log-json: true, so upstream progress bars go to io.Discard instead of
//     standard error (accepted D7 amendment).
//   - http-proxy: ingest.http_proxy; empty means Go's default transport.
func SetUpstreamSettings(httpProxy string) {
	viper.Set("batch-size", 25)
	viper.Set("threads", runtime.NumCPU())
	viper.Set("wait", 0)
	viper.Set("full", false)
	viper.Set("without-jvncert", false)
	viper.Set("no-details", false)
	viper.Set("log-json", true)
	viper.Set("http-proxy", httpProxy)
}

// UpstreamSettings returns the current value of every upstream key, nil for
// a key that is not set. Tests use it to prove serve and spec set nothing;
// ingest logs it at start with the proxy's credentials removed.
func UpstreamSettings() map[string]any {
	out := make(map[string]any, len(upstreamKeys))
	for _, k := range upstreamKeys {
		out[k] = viper.Get(k)
	}
	return out
}
