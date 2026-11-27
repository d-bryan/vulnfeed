package msrc

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// defaultMSRC is sources.msrc with its defaults (design D12).
var defaultMSRC = config.MSRCSource{Enabled: true, Ref: config.DefaultMSRCRef}

// The source's identity: name msrc, schema msrc, one of db.SourceSchemas.
func TestNameAndSchema(t *testing.T) {
	s := NewSource(defaultMSRC, "")
	if s.Name() != "msrc" || s.Schema() != "msrc" {
		t.Errorf("name %q, schema %q; want msrc, msrc", s.Name(), s.Schema())
	}
	if err := ingest.CheckSources([]ingest.Source{s}); err != nil {
		t.Errorf("CheckSources: %v", err)
	}
	found := false
	for _, sc := range db.SourceSchemas {
		found = found || sc == s.Schema()
	}
	if !found {
		t.Errorf("schema %q is not in db.SourceSchemas %v", s.Schema(), db.SourceSchemas)
	}
}

// Spec msrc-source, "MSRC item": one item with no feed, family or release,
// enabled by sources.msrc.enabled.
func TestItems(t *testing.T) {
	for _, on := range []bool{true, false} {
		c := defaultMSRC
		c.Enabled = on
		items := NewSource(c, "").Items()
		want := []ingest.Item{{Enabled: on, Switch: "sources.msrc.enabled"}}
		if !reflect.DeepEqual(items, want) {
			t.Errorf("enabled %v: items = %+v, want %+v", on, items, want)
		}
	}
}

// Spec msrc-source, "MSRC item": scenario "Selection flag".
func TestSelectionFlags(t *testing.T) {
	s := NewSource(defaultMSRC, "")
	for _, sel := range []ingest.Selection{{Feed: "vulnerability"}, {Family: "windows"}, {Release: "11"}} {
		_, err := ingest.Select(s, sel)
		var se *ingest.SelectionError
		if err == nil || !errors.As(err, &se) {
			t.Errorf("Select(%+v) = %v, want a SelectionError", sel, err)
		}
	}
	items, err := ingest.Select(s, ingest.Selection{})
	if err != nil || len(items) != 1 {
		t.Errorf("Select() = %v, %v; want the one item", items, err)
	}
}

// Spec service-config, "MSRC stale threshold setting".
func TestStaleAfter(t *testing.T) {
	if got := NewSource(defaultMSRC, "").StaleAfter(); got != 0 {
		t.Errorf("unset: StaleAfter = %v, want 0 (the global value)", got)
	}
	c := defaultMSRC
	c.StaleAfter = 48 * time.Hour
	if got := NewSource(c, "").StaleAfter(); got != 48*time.Hour {
		t.Errorf("StaleAfter = %v, want 48h", got)
	}
}

// msrc reads no upstream globals, so ApplyUpstreamSettings changes nothing
// (design D1).
func TestApplyUpstreamSettingsNoop(t *testing.T) {
	s := NewSource(defaultMSRC, "http://proxy.example:3128")
	s.ApplyUpstreamSettings()
	if s.cfg != defaultMSRC || s.httpProxy != "http://proxy.example:3128" ||
		s.apiBase != defaultAPIBase || s.rawBase != defaultRawBase || s.LoadedVersion(ingest.Item{}) != "" {
		t.Error("ApplyUpstreamSettings changed the source")
	}
}

// UpstreamVersion is the code pin, used in logs; the recorded version comes
// from LoadedVersion (design D7). Nothing is loaded yet, so it is empty.
func TestVersions(t *testing.T) {
	s := NewSource(defaultMSRC, "")
	if s.UpstreamVersion() != upstreamVersion() {
		t.Errorf("UpstreamVersion = %q, want %q", s.UpstreamVersion(), upstreamVersion())
	}
	var lv ingest.LoadedVersioner = s
	if got := lv.LoadedVersion(s.Items()[0]); got != "" {
		t.Errorf("LoadedVersion before any load = %q, want empty", got)
	}
}

// Design D1 (fix-integration-test-budget): every source decompresses up to
// the production cap; only this package's tests lower it, through
// withMaxDecompressed.
func TestNewSourceDecompressedCap(t *testing.T) {
	if got := NewSource(defaultMSRC, "").maxDecompressed; got != maxDecompressed {
		t.Errorf("default cap = %d, want %d", got, maxDecompressed)
	}
	if got := NewSource(defaultMSRC, "", withMaxDecompressed(1<<20)).maxDecompressed; got != 1<<20 {
		t.Errorf("cap with withMaxDecompressed(1 MiB) = %d, want %d", got, 1<<20)
	}
}

// Design D6 (harden-ingest-fetch): every source has the 16 MiB record
// budget; only this package's tests lower it, through withRecordBudget.
func TestNewSourceRecordBudget(t *testing.T) {
	if got := NewSource(defaultMSRC, "").recordBudget; got != recordBudget {
		t.Errorf("default budget = %d, want %d", got, recordBudget)
	}
	if got := NewSource(defaultMSRC, "", withRecordBudget(64<<10)).recordBudget; got != 64<<10 {
		t.Errorf("budget with withRecordBudget(64 KiB) = %d, want %d", got, 64<<10)
	}
}
