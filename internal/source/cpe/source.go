package cpe

import (
	"context"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Name is the source argument and the source column of its status records.
const Name = "cpe"

// schema is the PostgreSQL schema go-cpe-dictionary migrates and loads into
// (ADR-002).
const schema = "cpe"

// The CPE feeds, in the fixed order ingest loads them and /v1/sources lists
// them (spec cpe-source, "CPE feeds").
const (
	FeedNVD  = "nvd"
	FeedVuls = "vuls"
	FeedJVN  = "jvn"
)

// Source is the cpe source for ingest (ingest.Source).
type Source struct {
	cfg config.CPESource
	// steps replaces the default step of the feeds it names.
	steps map[string]LoadStep
}

// Option configures a Source.
type Option func(*Source)

// WithLoadSteps replaces the load step of each feed it names. Tests use it
// to load fixtures without the network; ingest never passes it.
func WithLoadSteps(steps map[string]LoadStep) Option {
	return func(s *Source) { s.steps = steps }
}

// NewSource returns the cpe source for the sources.cpe settings.
func NewSource(cfg config.CPESource, opts ...Option) *Source {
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
// sources.cpe switch.
func (s *Source) Items() []ingest.Item {
	feeds := []struct {
		name string
		on   bool
	}{
		{FeedNVD, s.cfg.NVD},
		{FeedVuls, s.cfg.Vuls},
		{FeedJVN, s.cfg.JVN},
	}
	items := make([]ingest.Item, len(feeds))
	for i, f := range feeds {
		items[i] = ingest.Item{Feed: f.name, Enabled: f.on, Switch: "sources.cpe." + f.name}
	}
	return items
}

// StaleAfter implements ingest.Source: sources.cpe.stale_after, or zero for
// the global stale_after.
func (s *Source) StaleAfter() time.Duration { return s.cfg.StaleAfter }

// UpstreamVersion implements ingest.Source.
func (s *Source) UpstreamVersion() string { return upstreamVersion() }

// ApplyUpstreamSettings implements ingest.Source: it sets go-cpe's
// config.Revision, which fetch_meta records (design D2).
func (s *Source) ApplyUpstreamSettings() { setUpstreamRevision() }

// Load implements ingest.DBSource: it loads one feed through sourceDSN, the
// ingest role's DSN with search_path set to the cpe schema.
func (s *Source) Load(ctx context.Context, sourceDSN string, it ingest.Item) error {
	if step, ok := s.steps[it.Feed]; ok {
		return loadWith(ctx, sourceDSN, it.Feed, step)
	}
	return loadFeed(ctx, sourceDSN, it.Feed)
}
