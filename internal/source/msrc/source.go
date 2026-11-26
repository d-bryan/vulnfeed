package msrc

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Name is the source argument and the source column of its status record.
const Name = "msrc"

// schema is the PostgreSQL schema this module migrates and loads into
// (ADR-002).
const schema = "msrc"

// The hosts MSRC data comes from (design D2). Both are constants; only tests
// replace them, through WithBaseURLs.
const (
	defaultAPIBase = "https://api.github.com"
	defaultRawBase = "https://raw.githubusercontent.com"
)

// Source is the msrc source for ingest (ingest.Source and
// ingest.LoadedVersioner).
type Source struct {
	cfg       config.MSRCSource
	httpProxy string
	// apiBase and rawBase are the GitHub API and raw content base URLs;
	// tests point them at an httptest server (design D2).
	apiBase, rawBase string

	mu sync.Mutex
	// loaded is the commit SHA the last successful Load loaded (design D7).
	loaded string
}

// Option configures a Source.
type Option func(*Source)

// WithBaseURLs replaces the GitHub API and raw content base URLs. Tests use
// it to serve the resolve call and both files without the network; ingest
// never passes it.
func WithBaseURLs(apiBase, rawBase string) Option {
	return func(s *Source) { s.apiBase, s.rawBase = apiBase, rawBase }
}

// NewSource returns the msrc source for the sources.msrc settings.
// httpProxy is ingest.http_proxy; empty means the environment's proxy
// settings (design D2).
func NewSource(cfg config.MSRCSource, httpProxy string, opts ...Option) *Source {
	s := &Source{cfg: cfg, httpProxy: httpProxy, apiBase: defaultAPIBase, rawBase: defaultRawBase}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Name implements ingest.Source.
func (s *Source) Name() string { return Name }

// Schema implements ingest.Source.
func (s *Source) Schema() string { return schema }

// Items implements ingest.Source: one item, the whole feed, with no feed,
// family or release, enabled by sources.msrc.enabled (spec msrc-source,
// "MSRC item").
func (s *Source) Items() []ingest.Item {
	return []ingest.Item{{Enabled: s.cfg.Enabled, Switch: "sources.msrc.enabled"}}
}

// StaleAfter implements ingest.Source: sources.msrc.stale_after, or zero for
// the global stale_after.
func (s *Source) StaleAfter() time.Duration { return s.cfg.StaleAfter }

// UpstreamVersion implements ingest.Source: the windows-vuln-feed code pin.
// The status record holds the data commit instead, from LoadedVersion
// (design D7, O6).
func (s *Source) UpstreamVersion() string { return upstreamVersion() }

// ApplyUpstreamSettings implements ingest.Source. msrc uses no upstream
// globals: it only decodes upstream's published files (design D1).
func (s *Source) ApplyUpstreamSettings() {}

// LoadedVersion implements ingest.LoadedVersioner: the commit SHA the last
// successful Load loaded, or "" before one.
func (s *Source) LoadedVersion(ingest.Item) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loaded
}

// errNotImplemented stands in until the loader exists (task 5.2).
var errNotImplemented = errors.New("msrc: loading is not implemented yet")

// Load implements ingest.Source. Replaced by the loader in task 5.2.
func (s *Source) Load(context.Context, string, ingest.Item) error { return errNotImplemented }
