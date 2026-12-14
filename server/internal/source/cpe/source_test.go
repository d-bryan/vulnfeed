package cpe

import (
	"slices"
	"testing"
	"time"

	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// defaultCPE is sources.cpe with its defaults (06-ARCHITECTURE.md).
var defaultCPE = config.CPESource{NVD: true, Vuls: true, JVN: false}

// Spec cpe-source, "CPE feeds": the three feeds in their fixed order, each
// with its sources.cpe switch.
func TestItemsOrder(t *testing.T) {
	var feeds, switches []string
	for _, it := range NewSource(defaultCPE).Items() {
		feeds = append(feeds, it.Feed)
		switches = append(switches, it.Switch)
		if it.Family != "" || it.Release != "" {
			t.Errorf("item %v has a family or release; CPE items are feeds", it)
		}
	}
	want := []string{"nvd", "vuls", "jvn"}
	if !slices.Equal(feeds, want) {
		t.Errorf("feeds = %v, want %v", feeds, want)
	}
	for i, f := range want {
		if switches[i] != "sources.cpe."+f {
			t.Errorf("switch of %s = %q, want sources.cpe.%s", f, switches[i], f)
		}
	}
}

// Spec cpe-source, "CPE feeds": scenarios "Default run" and "One feed";
// each item follows its switch.
func TestItemsEnabled(t *testing.T) {
	enabled := func(c config.CPESource) map[string]bool {
		m := map[string]bool{}
		for _, it := range NewSource(c).Items() {
			m[it.Feed] = it.Enabled
		}
		return m
	}
	got := enabled(defaultCPE)
	if !got["nvd"] || !got["vuls"] || got["jvn"] {
		t.Errorf("defaults: nvd %v, vuls %v, jvn %v; want true, true, false", got["nvd"], got["vuls"], got["jvn"])
	}

	c := defaultCPE
	c.NVD, c.JVN = false, true
	got = enabled(c)
	if got["nvd"] || !got["jvn"] {
		t.Errorf("nvd = %v, jvn = %v; want false, true", got["nvd"], got["jvn"])
	}

	items, err := ingest.Select(NewSource(defaultCPE), ingest.Selection{Feed: "vuls"})
	if err != nil || len(items) != 1 || items[0].Feed != "vuls" {
		t.Errorf("--feed vuls selected %v, %v; want only vuls", items, err)
	}
	if _, err := ingest.Select(NewSource(defaultCPE), ingest.Selection{Feed: "jvn"}); err == nil {
		t.Error("--feed jvn selected a disabled feed")
	}
}

// The source's identity: its name and version (the file source half is
// TestFileSourceIdentity).
func TestSourceIdentity(t *testing.T) {
	s := NewSource(defaultCPE)
	if s.Name() != "cpe" {
		t.Errorf("name %q, want cpe", s.Name())
	}
	if err := ingest.CheckSources([]ingest.Source{s}); err != nil {
		t.Error(err)
	}
	if s.UpstreamVersion() != upstreamVersion() {
		t.Errorf("UpstreamVersion() = %q, want %q", s.UpstreamVersion(), upstreamVersion())
	}
}

// Spec service-config, "CPE stale threshold setting"; spec source-status,
// "Per-source stale threshold": zero means the global value.
func TestStaleAfter(t *testing.T) {
	if d := NewSource(defaultCPE).StaleAfter(); d != 0 {
		t.Errorf("StaleAfter() = %v with no setting, want 0", d)
	}
	c := defaultCPE
	c.StaleAfter = 720 * time.Hour
	if d := NewSource(c).StaleAfter(); d != 720*time.Hour {
		t.Errorf("StaleAfter() = %v, want 720h", d)
	}
}

// go-cpe's config.Revision only reaches its fetch_meta table, which the
// SQLite store does not have, and its fetchers read no other global a source
// sets, so ApplyUpstreamSettings sets nothing.
func TestApplyUpstreamSettingsSetsNothing(t *testing.T) {
	old := cpeconfig.Revision
	t.Cleanup(func() { cpeconfig.Revision = old })
	cpeconfig.Revision = "x"

	NewSource(defaultCPE).ApplyUpstreamSettings()
	if cpeconfig.Revision != "x" {
		t.Errorf("config.Revision = %q after ApplyUpstreamSettings, want x (unchanged)", cpeconfig.Revision)
	}
}
