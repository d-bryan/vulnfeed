package oval

import (
	"context"
	"fmt"
	"time"

	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"
	amazonmodels "github.com/vulsio/goval-dictionary/models/amazon"
	fedoramodels "github.com/vulsio/goval-dictionary/models/fedora"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Name is the source argument and the source column of its status records.
const Name = "oval"

// schema is the PostgreSQL schema goval-dictionary migrates and loads into
// (ADR-002).
const schema = "oval"

// Fetched is what a fetch step returns for one release: the raw feed files,
// or for amazon and fedora the parsed updateinfo, as upstream's fetchers
// return them. Nothing is written yet; the family's pure build step turns it
// into roots (design D3).
type Fetched struct {
	// Files are the feed files of every family but amazon and fedora, with
	// Target set to the release and URL to where each came from.
	Files []fetchutil.FetchResult
	// Amazon is amazon's updateinfo for the release.
	Amazon *amazonmodels.Updates
	// Fedora is fedora's security updateinfo for the release.
	Fedora *fedoramodels.Updates
}

// FetchStep fetches one release of a family over the network.
type FetchStep = func(release string) (Fetched, error)

// Source is the oval source for ingest (ingest.Source).
type Source struct {
	cfg config.OVALSource
	// steps replaces the default fetch step of the families it names.
	steps map[string]FetchStep
}

// Option configures a Source.
type Option func(*Source)

// WithFetchSteps replaces the fetch step of each family it names, by our
// family name. Tests use it to load sample feed files without the network;
// ingest never passes it.
func WithFetchSteps(steps map[string]FetchStep) Option {
	return func(s *Source) { s.steps = steps }
}

// NewSource returns the oval source for the sources.oval settings.
func NewSource(cfg config.OVALSource, opts ...Option) *Source {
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

// Items implements ingest.Source: one item per configured family and
// release, families in the fixed order of families, releases in configured
// order (spec oval-source, "OVAL release items"; design D3). Every item is
// enabled: an unlisted release is unconfigured (BR-003), not disabled.
func (s *Source) Items() []ingest.Item {
	var items []ingest.Item
	for i := range families {
		f := &families[i]
		for _, rel := range f.releases(s.cfg) {
			items = append(items, ingest.Item{Family: f.name, Release: rel, Enabled: true, Switch: f.switchKey()})
		}
	}
	return items
}

// StaleAfter implements ingest.Source: sources.oval.stale_after, or zero for
// the global stale_after.
func (s *Source) StaleAfter() time.Duration { return s.cfg.StaleAfter }

// UpstreamVersion implements ingest.Source.
func (s *Source) UpstreamVersion() string { return upstreamVersion() }

// ApplyUpstreamSettings implements ingest.Source: it sets goval's
// config.Revision, which fetch_meta records (design D2).
func (s *Source) ApplyUpstreamSettings() { setUpstreamRevision() }

// Load implements ingest.DBSource: it loads one family and release through
// sourceDSN, the ingest role's DSN with search_path set to the oval schema.
func (s *Source) Load(ctx context.Context, sourceDSN string, it ingest.Item) error {
	f := familyByName(it.Family)
	if f == nil {
		return fmt.Errorf("oval family %q is unknown", it.Family)
	}
	fetch, ok := s.steps[f.name]
	if !ok {
		fetch = f.fetch
	}
	if fetch == nil {
		return fmt.Errorf("oval family %s has no fetch step", f.name)
	}
	return load(ctx, sourceDSN, f, it.Release, fetch)
}
