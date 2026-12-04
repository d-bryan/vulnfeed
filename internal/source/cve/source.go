package cve

import (
	"context"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Name is the source argument and the source column of its status records.
const Name = "cve"

// schema is the PostgreSQL schema go-cve-dictionary migrates and loads into
// (ADR-002).
const schema = "cve"

// The CVE feeds, in the fixed order ingest loads them and /v1/sources lists
// them (spec cve-source, "CVE feeds").
const (
	FeedNVD       = "nvd"
	FeedVulnCheck = "vulncheck"
	FeedEUVD      = "euvd"
	FeedCisco     = "cisco"
	FeedPaloAlto  = "paloalto"
	FeedMitre     = "mitre"
	FeedFortinet  = "fortinet"
	FeedJVN       = "jvn"
)

// Source is the cve source for ingest (ingest.Source).
type Source struct {
	cfg config.CVESource
	// steps replaces the default step of the feeds it names.
	steps map[string]LoadStep
}

// LoadStep fetches one feed and inserts it through upstream's driver, as
// the default steps in load.go do.
type LoadStep = func(drv cvedb.DB) error

// Option configures a Source.
type Option func(*Source)

// WithLoadSteps replaces the load step of each feed it names. Tests use it
// to load fixtures without the network; ingest never passes it.
func WithLoadSteps(steps map[string]LoadStep) Option {
	return func(s *Source) { s.steps = steps }
}

// NewSource returns the cve source for the sources.cve settings.
func NewSource(cfg config.CVESource, opts ...Option) *Source {
	s := &Source{cfg: cfg}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Name implements ingest.Source.
func (s *Source) Name() string { return Name }

// Schema implements ingest.DBSource.
func (s *Source) Schema() string { return schema }

// Items implements ingest.Source: one item per feed, enabled by its
// sources.cve switch.
func (s *Source) Items() []ingest.Item {
	feeds := []struct {
		name string
		on   bool
	}{
		{FeedNVD, s.cfg.NVD},
		{FeedVulnCheck, s.cfg.VulnCheck},
		{FeedEUVD, s.cfg.EUVD},
		{FeedCisco, s.cfg.Cisco},
		{FeedPaloAlto, s.cfg.PaloAlto},
		{FeedMitre, s.cfg.Mitre},
		{FeedFortinet, s.cfg.Fortinet},
		{FeedJVN, s.cfg.JVN},
	}
	items := make([]ingest.Item, len(feeds))
	for i, f := range feeds {
		items[i] = ingest.Item{Feed: f.name, Enabled: f.on, Switch: "sources.cve." + f.name}
	}
	return items
}

// StaleAfter implements ingest.Source: sources.cve.stale_after, or zero for
// the global stale_after.
func (s *Source) StaleAfter() time.Duration { return s.cfg.StaleAfter }

// UpstreamVersion implements ingest.Source.
func (s *Source) UpstreamVersion() string { return upstreamVersion() }

// ApplyUpstreamSettings implements ingest.Source: it sets go-cve's
// config.Revision, which fetch_meta records (design D2).
func (s *Source) ApplyUpstreamSettings() { setUpstreamRevision() }

// Load implements ingest.DBSource: it loads one feed through sourceDSN, the
// ingest role's DSN with search_path set to the cve schema.
func (s *Source) Load(ctx context.Context, sourceDSN string, it ingest.Item) error {
	if step, ok := s.steps[it.Feed]; ok {
		return loadWith(ctx, sourceDSN, it.Feed, step)
	}
	return loadFeed(ctx, sourceDSN, it.Feed)
}
