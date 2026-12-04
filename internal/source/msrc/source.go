package msrc

import (
	"log/slog"
	"sync"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Name is the source argument and the source column of its status record.
const Name = "msrc"

// schema is the PostgreSQL schema MSRC lived in before storage.dir. Nothing
// reads or loads it now; db.SourceSchemas and the migration tests still name
// it until owned-sqlite-storage Task 12 removes them.
const schema = "msrc"

// The hosts MSRC data comes from (design D2). Both are constants; only tests
// replace them, through WithBaseURLs.
const (
	defaultAPIBase = "https://api.github.com"
	defaultRawBase = "https://raw.githubusercontent.com"
)

// Source is the msrc source for ingest (ingest.FileSource and
// ingest.LoadedVersioner).
type Source struct {
	cfg       config.MSRCSource
	httpProxy string
	// apiBase and rawBase are the GitHub API and raw content base URLs;
	// tests point them at an httptest server (design D2).
	apiBase, rawBase string
	// maxDecompressed caps each decompressed file. It is always the package
	// constant, except in this package's tests, which lower it through
	// withMaxDecompressed (fix-integration-test-budget design D1).
	maxDecompressed int64
	// codeVersion is the windows-vuln-feed code pin recorded with the loaded
	// data and compared by the skip rule. It is always upstreamVersion(),
	// except in this package's tests, which set it through withCodeVersion to
	// simulate a bump (fix-api-data-edge-cases D5).
	codeVersion string
	// recordBudget bounds each record of a file. It is always the package
	// constant, except in this package's tests, which lower it through
	// withRecordBudget (harden-ingest-fetch design D6).
	recordBudget int64

	mu sync.Mutex
	// loaded is the commit SHA the last successful load loaded (design D7).
	loaded string

	// log receives the load summary; nil means slog.Default, which ingest
	// sets to its JSON logger. Only this package's tests set it.
	log *slog.Logger
}

// Option configures a Source.
type Option func(*Source)

// WithBaseURLs replaces the GitHub API and raw content base URLs. Tests use
// it to serve the resolve call and both files without the network; ingest
// never passes it.
func WithBaseURLs(apiBase, rawBase string) Option {
	return func(s *Source) { s.apiBase, s.rawBase = apiBase, rawBase }
}

// withMaxDecompressed lowers the decompressed-size cap. It is unexported:
// the cap is a design choice, not a setting (add-msrc-module D2), and only
// this package's tests lower it, so the oversized-file path stays fast
// under -race (fix-integration-test-budget design D1).
func withMaxDecompressed(n int64) Option {
	return func(s *Source) { s.maxDecompressed = n }
}

// withCodeVersion replaces the code pin the load records and compares. It is
// unexported: only this package's tests simulate a dependency bump with it.
func withCodeVersion(v string) Option {
	return func(s *Source) { s.codeVersion = v }
}

// withRecordBudget lowers the per-record budget. It is unexported for the
// same reasons as withMaxDecompressed: the budget is a design choice
// (harden-ingest-fetch O3 a), and only this package's tests lower it, so
// the too-large-record path stays fast under -race.
func withRecordBudget(n int64) Option {
	return func(s *Source) { s.recordBudget = n }
}

// withLogger sends the load summary to l instead of slog.Default. It is
// unexported: only this package's tests read the summary.
func withLogger(l *slog.Logger) Option {
	return func(s *Source) { s.log = l }
}

// logger is resolved at log time, not in NewSource, so a default logger set
// after the source is built is still the one used.
func (s *Source) logger() *slog.Logger {
	l := s.log
	if l == nil {
		l = slog.Default()
	}
	return l.With("source", Name)
}

// NewSource returns the msrc source for the sources.msrc settings.
// httpProxy is ingest.http_proxy; empty means the environment's proxy
// settings (design D2).
func NewSource(cfg config.MSRCSource, httpProxy string, opts ...Option) *Source {
	s := &Source{
		cfg: cfg, httpProxy: httpProxy,
		apiBase: defaultAPIBase, rawBase: defaultRawBase,
		maxDecompressed: maxDecompressed,
		codeVersion:     upstreamVersion(),
		recordBudget:    recordBudget,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Name implements ingest.Source.
func (s *Source) Name() string { return Name }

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
