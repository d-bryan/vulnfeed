package cpe

import (
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// Name is the source argument and the source column of its status records.
const Name = "cpe"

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
	// steps replaces the fetch step of the feeds it names.
	steps map[string]FetchStep
}

// Option configures a Source.
type Option func(*Source)

// WithFetchSteps replaces the fetch step of each feed it names. Tests use it
// to load fixtures without the network; ingest never passes it.
func WithFetchSteps(steps map[string]FetchStep) Option {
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

// ApplyUpstreamSettings implements ingest.Source. It sets nothing: go-cpe's
// config.Revision only reaches its fetch_meta table, which the SQLite store
// does not have, and its fetchers read no other global a source sets. The
// viper keys its converter reads, such as threads, are SetUpstreamSettings'.
func (s *Source) ApplyUpstreamSettings() {}
