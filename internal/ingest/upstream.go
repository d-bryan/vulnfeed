package ingest

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"time"

	"github.com/spf13/viper"
)

// This is the only file allowed to touch the global viper instance
// (forbidigo exclusion in .golangci.yml). The pinned upstream libraries read
// their settings from it; our own configuration uses a private instance.

// upstreamKeys lists every global viper key the pinned upstream libraries
// read from library code (ADR-001's key list, re-read at go-cve v0.16.2,
// go-cpe v0.10.0 and goval v0.15.3).
var upstreamKeys = []string{
	"batch-size", "threads", "wait", "full", "without-jvncert", "no-details", "log-json", "http-proxy",
}

// SetUpstreamSettings sets every upstream key (spec ingest-runs, "Upstream
// library settings are set by ingest only"; design D7). ingest calls it once
// at start, before any item loads; serve and spec never call it.
//
//   - batch-size: 25 for every source (owner, 2026-11-24; 06-ARCHITECTURE.md,
//     upstream globals).
//   - threads: the number of CPUs, go-cpe's default; unset, go-cpe's worker
//     pool starts no workers and ingest hangs.
//   - wait, full, without-jvncert, no-details: the upstream defaults.
//   - log-json: true, so upstream progress bars go to io.Discard instead of
//     standard error (accepted D7 amendment).
//   - http-proxy: always empty, so every upstream fetch path takes its
//     no-proxy branch, which uses http.DefaultTransport
//     (harden-ingest-fetch design D2, owner decision O1 b). With the key
//     set, goval and go-cve's JVN cert fetch would build bare transports
//     with no limits.
//
// It also replaces http.DefaultTransport with the bounded fetch transport,
// which carries httpProxy, ingest.http_proxy (spec ingest-runs, "The
// default HTTP transport is set by ingest only"; spec service-config, "The
// ingest proxy covers every fetch"; design D1, D3). A proxy URL that does
// not parse is an error, which never repeats the value, and nothing is
// changed.
//
// It also sets the git environment of the ingest image (gitEnv), so the
// git that upstream's GHCR fetchers run has it on a host too (spec
// ingest-runs, "Git runs without system, global or artifact hooks"; design
// D5).
func SetUpstreamSettings(httpProxy string) error {
	tr, err := newFetchTransport(httpProxy)
	if err != nil {
		return err
	}
	for _, kv := range gitEnv {
		if err := os.Setenv(kv[0], kv[1]); err != nil {
			return fmt.Errorf("set %s: %w", kv[0], err)
		}
	}
	http.DefaultTransport = tr
	viper.Set("batch-size", 25)
	viper.Set("threads", runtime.NumCPU())
	viper.Set("wait", 0)
	viper.Set("full", false)
	viper.Set("without-jvncert", false)
	viper.Set("no-details", false)
	viper.Set("log-json", true)
	viper.Set("http-proxy", "")
	return nil
}

// gitEnv is the git environment of the ingest image, with the same names
// and values as the Dockerfile's ingest stage (add-cve-module D15): no
// system or global configuration and no system attributes file, and two
// command-scope entries that override any repository's own configuration
// and turn off the fsmonitor command and hooks. Upstream runs
// exec.Command("git", ...) with a nil Cmd.Env, so git inherits the process
// environment. They are set unconditionally: a user's own GIT_CONFIG_COUNT
// entries are replaced on purpose (harden-ingest-fetch design D5).
var gitEnv = [][2]string{
	{"GIT_CONFIG_NOSYSTEM", "1"},
	{"GIT_CONFIG_GLOBAL", "/dev/null"},
	{"GIT_ATTR_NOSYSTEM", "1"},
	{"GIT_CONFIG_COUNT", "2"},
	{"GIT_CONFIG_KEY_0", "core.fsmonitor"},
	{"GIT_CONFIG_VALUE_0", "false"},
	{"GIT_CONFIG_KEY_1", "core.hooksPath"},
	{"GIT_CONFIG_VALUE_1", "/dev/null"},
}

// GitEnv returns the git environment SetUpstreamSettings sets, as
// NAME=value pairs. Tests use it to prove serve and spec set none of it.
func GitEnv() []string {
	out := make([]string, len(gitEnv))
	for i, kv := range gitEnv {
		out[i] = kv[0] + "=" + kv[1]
	}
	return out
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

// The fetch limits (spec ingest-runs, "A stalled fetch fails its item";
// harden-ingest-fetch design D1, owner decision O2 a). They are design
// choices, not settings.
const (
	// fetchIdleTimeout fails a connection that carries no data for this
	// long, in either direction.
	fetchIdleTimeout = 2 * time.Minute
	// fetchHeaderTimeout fails a request whose response headers have not
	// arrived this long after it was sent.
	fetchHeaderTimeout = 60 * time.Second
)

var (
	// idleTimeout and headerTimeout are the limits newFetchTransport
	// applies: always the constants, except in tests, which lower them.
	idleTimeout   = fetchIdleTimeout
	headerTimeout = fetchHeaderTimeout

	// goDefaultTransport is Go's own default transport, as it was before
	// ingest replaced it. Every fetch transport is a clone of it.
	goDefaultTransport = http.DefaultTransport
)

// newFetchTransport returns a clone of Go's default transport with the
// fetch limits and the proxy (design D1). It stays an *http.Transport:
// go-cve's GHCR proxy branch and the MSRC fetcher type-assert
// http.DefaultTransport and clone it.
//
//   - Every Read and Write on a connection first moves its deadline to now
//     plus the idle timeout. A write moves the read deadline too, so a
//     pooled connection's idle read cannot fail a request just sent on it.
//   - ResponseHeaderTimeout is the header limit.
//   - Proxy is httpProxy when set, otherwise the environment's settings,
//     Go's default.
//
// Everything else stays as Go sets it: the dial and TLS handshake
// timeouts, the idle-connection timeout and HTTP/2.
func newFetchTransport(httpProxy string) (*http.Transport, error) {
	base, ok := goDefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("the default HTTP transport Go provides is not an *http.Transport")
	}
	proxy := http.ProxyFromEnvironment
	if httpProxy != "" {
		u, err := url.Parse(httpProxy)
		if err != nil {
			// Never repeat the value: it may hold credentials.
			return nil, errors.New("ingest.http_proxy is not a valid URL")
		}
		proxy = http.ProxyURL(u)
	}
	tr := base.Clone()
	dial := tr.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	idle := idleTimeout
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dial(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return &idleConn{Conn: c, idle: idle}, nil
	}
	tr.ResponseHeaderTimeout = headerTimeout
	tr.Proxy = proxy
	return tr, nil
}

// idleConn fails a Read or Write that waits longer than idle for data.
type idleConn struct {
	net.Conn
	idle time.Duration
}

func (c *idleConn) Read(p []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.idle)); err != nil {
		return 0, err
	}
	return c.Conn.Read(p)
}

func (c *idleConn) Write(p []byte) (int, error) {
	if err := c.SetDeadline(time.Now().Add(c.idle)); err != nil {
		return 0, err
	}
	return c.Conn.Write(p)
}

// SetFetchLimitsForTest sets the idle and response-header limits that the
// next SetUpstreamSettings call applies, so a test's stall fails in
// milliseconds, and returns a function that restores the design's limits
// and Go's own default transport. Only tests call it; ingest never does
// (harden-ingest-fetch task 2.5).
func SetFetchLimitsForTest(idle, header time.Duration) (restore func()) {
	idleTimeout, headerTimeout = idle, header
	return func() {
		idleTimeout, headerTimeout = fetchIdleTimeout, fetchHeaderTimeout
		http.DefaultTransport = goDefaultTransport
	}
}
