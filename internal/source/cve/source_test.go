package cve

import (
	"slices"
	"testing"
	"time"

	cveconfig "github.com/vulsio/go-cve-dictionary/config"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// defaultCVE is sources.cve with its defaults (06-ARCHITECTURE.md).
var defaultCVE = config.CVESource{
	NVD: true, VulnCheck: true, EUVD: true, Cisco: true,
	PaloAlto: true, Mitre: true, Fortinet: true, JVN: false,
}

// Spec cve-source, "CVE feeds": the eight feeds in their fixed order, each
// with its sources.cve switch.
func TestItemsOrder(t *testing.T) {
	var feeds, switches []string
	for _, it := range NewSource(defaultCVE).Items() {
		feeds = append(feeds, it.Feed)
		switches = append(switches, it.Switch)
		if it.Family != "" || it.Release != "" {
			t.Errorf("item %v has a family or release; CVE items are feeds", it)
		}
	}
	want := []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}
	if !slices.Equal(feeds, want) {
		t.Errorf("feeds = %v, want %v", feeds, want)
	}
	for i, f := range want {
		if switches[i] != "sources.cve."+f {
			t.Errorf("switch of %s = %q, want sources.cve.%s", f, switches[i], f)
		}
	}
}

// Spec cve-source, "CVE feeds": scenario "Default run"; each item follows
// its switch.
func TestItemsEnabled(t *testing.T) {
	enabled := func(c config.CVESource) map[string]bool {
		m := map[string]bool{}
		for _, it := range NewSource(c).Items() {
			m[it.Feed] = it.Enabled
		}
		return m
	}
	got := enabled(defaultCVE)
	for _, f := range []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet"} {
		if !got[f] {
			t.Errorf("%s disabled by default", f)
		}
	}
	if got["jvn"] {
		t.Error("jvn enabled by default")
	}

	c := defaultCVE
	c.Cisco, c.JVN = false, true
	got = enabled(c)
	if got["cisco"] || !got["jvn"] {
		t.Errorf("cisco = %v, jvn = %v; want false, true", got["cisco"], got["jvn"])
	}

	items, err := ingest.Select(NewSource(defaultCVE), ingest.Selection{Feed: "paloalto"})
	if err != nil || len(items) != 1 || items[0].Feed != "paloalto" {
		t.Errorf("--feed paloalto selected %v, %v; want only paloalto", items, err)
	}
}

// The source's identity: name and schema (ADR-002).
func TestSourceIdentity(t *testing.T) {
	s := NewSource(defaultCVE)
	if s.Name() != "cve" || s.Schema() != "cve" {
		t.Errorf("name %q, schema %q; want cve, cve", s.Name(), s.Schema())
	}
	if !slices.Contains(db.SourceSchemas, s.Schema()) {
		t.Errorf("schema %q is not a source schema", s.Schema())
	}
	if err := ingest.CheckSources([]ingest.Source{s}); err != nil {
		t.Error(err)
	}
	if s.UpstreamVersion() != upstreamVersion() {
		t.Errorf("UpstreamVersion() = %q, want %q", s.UpstreamVersion(), upstreamVersion())
	}
}

// Spec service-config, "CVE stale threshold setting"; spec source-status,
// "Per-source stale threshold": zero means the global value.
func TestStaleAfter(t *testing.T) {
	if d := NewSource(defaultCVE).StaleAfter(); d != 0 {
		t.Errorf("StaleAfter() = %v with no setting, want 0", d)
	}
	c := defaultCVE
	c.StaleAfter = 720 * time.Hour
	if d := NewSource(c).StaleAfter(); d != 720*time.Hour {
		t.Errorf("StaleAfter() = %v, want 720h", d)
	}
}

// Spec ingest-runs, "Source upstream settings are set by ingest only":
// scenario "CVE revision in place before the first item".
func TestApplyUpstreamSettings(t *testing.T) {
	old := cveconfig.Revision
	t.Cleanup(func() { cveconfig.Revision = old })
	cveconfig.Revision = ""

	s := NewSource(defaultCVE)
	s.ApplyUpstreamSettings()
	if cveconfig.Revision != s.UpstreamVersion() || cveconfig.Revision == "" {
		t.Errorf("config.Revision = %q, want %q", cveconfig.Revision, s.UpstreamVersion())
	}
}
