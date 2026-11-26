package oval

import (
	"slices"
	"testing"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// defaultOVAL is sources.oval with its defaults (06-ARCHITECTURE.md).
var defaultOVAL = config.OVALSource{
	Debian: []string{"13", "12"},
	Ubuntu: []string{"24.04", "22.04"},
	Alpine: []string{"3.24", "3.23"},
	RedHat: []string{"9", "8"},
	Oracle: []string{"10", "9"},
	Amazon: []string{"2023", "2"},
	Fedora: []string{"45", "44"},
	SUSE: config.OVALSUSE{
		SUSEEnterpriseServer: []string{"15", "12"},
		OpenSUSELeap:         []string{"16.0", "15.6"},
	},
}

// Spec oval-source, "OVAL release items": scenario "Default run". Families
// in spec order, releases in configured order, each enabled, each Switch the
// family's release list.
func TestItemsOrder(t *testing.T) {
	var got []string
	for _, it := range NewSource(defaultOVAL).Items() {
		got = append(got, it.String())
		if it.Feed != "" {
			t.Errorf("item %v has a feed; OVAL items are family and release", it)
		}
		if !it.Enabled {
			t.Errorf("item %v is disabled; every configured release is enabled", it)
		}
		want := "sources.oval." + it.Family
		if it.Family == "suse-enterprise-server" || it.Family == "opensuse-leap" {
			want = "sources.oval.suse." + it.Family
		}
		if it.Switch != want {
			t.Errorf("switch of %v = %q, want %q", it, it.Switch, want)
		}
	}
	want := []string{
		"debian/13", "debian/12",
		"ubuntu/24.04", "ubuntu/22.04",
		"alpine/3.24", "alpine/3.23",
		"redhat/9", "redhat/8",
		"oracle/10", "oracle/9",
		"amazon/2023", "amazon/2",
		"fedora/45", "fedora/44",
		"suse-enterprise-server/15", "suse-enterprise-server/12",
		"opensuse-leap/16.0", "opensuse-leap/15.6",
	}
	if !slices.Equal(got, want) {
		t.Errorf("items =\n %v\nwant\n %v", got, want)
	}

	// Releases keep their configured order, not a sorted one.
	c := defaultOVAL
	c.Alpine = []string{"3.23", "3.24"}
	var alpine []string
	for _, it := range NewSource(c).Items() {
		if it.Family == "alpine" {
			alpine = append(alpine, it.Release)
		}
	}
	if !slices.Equal(alpine, []string{"3.23", "3.24"}) {
		t.Errorf("alpine releases = %v, want the configured order", alpine)
	}
}

// Spec oval-source, "OVAL release items": a family with no configured
// release has no items; selection then names it no more.
func TestItemsEmptyFamily(t *testing.T) {
	c := defaultOVAL
	c.Fedora = nil
	c.SUSE.OpenSUSELeap = []string{}
	src := NewSource(c)
	for _, it := range src.Items() {
		if it.Family == "fedora" || it.Family == "opensuse-leap" {
			t.Errorf("item %v of an emptied family", it)
		}
	}
	if n := len(src.Items()); n != 14 {
		t.Errorf("%d items, want 14", n)
	}
	if _, err := ingest.Select(src, ingest.Selection{Family: "fedora"}); err == nil {
		t.Error("selecting an emptied family succeeded")
	}
}

// Design D3 and O2 a: our names map to goval's family strings; only the two
// SUSE families take service-pack releases (D8, O1 a).
func TestFamilyTable(t *testing.T) {
	want := []struct {
		name, key, goval string
		servicePacks     bool
	}{
		{"debian", "debian", ovalconfig.Debian, false},
		{"ubuntu", "ubuntu", ovalconfig.Ubuntu, false},
		{"alpine", "alpine", ovalconfig.Alpine, false},
		{"redhat", "redhat", ovalconfig.RedHat, false},
		{"oracle", "oracle", ovalconfig.Oracle, false},
		{"amazon", "amazon", ovalconfig.Amazon, false},
		{"fedora", "fedora", ovalconfig.Fedora, false},
		{"suse-enterprise-server", "suse.suse-enterprise-server", ovalconfig.SUSEEnterpriseServer, true},
		{"opensuse-leap", "suse.opensuse-leap", ovalconfig.OpenSUSELeap, true},
	}
	if len(families) != len(want) {
		t.Fatalf("%d families, want %d", len(families), len(want))
	}
	for i, w := range want {
		f := families[i]
		if f.name != w.name || f.key != w.key || f.goval != w.goval || f.servicePacks != w.servicePacks {
			t.Errorf("families[%d] = {%s %s %s %v}, want %+v", i, f.name, f.key, f.goval, f.servicePacks, w)
		}
		if got := familyByName(w.name); got == nil || got.name != w.name {
			t.Errorf("familyByName(%q) = %v", w.name, got)
		}
	}
	if familyByName("gentoo") != nil || familyByName(ovalconfig.SUSEEnterpriseServer) != nil {
		t.Error("familyByName accepts a name that is not ours")
	}
}

func TestStaleAfter(t *testing.T) {
	if d := NewSource(defaultOVAL).StaleAfter(); d != 0 {
		t.Errorf("StaleAfter() = %v, want 0 (the global value)", d)
	}
	c := defaultOVAL
	c.StaleAfter = 48 * time.Hour
	if d := NewSource(c).StaleAfter(); d != 48*time.Hour {
		t.Errorf("StaleAfter() = %v, want 48h", d)
	}
}

func TestNameAndSchema(t *testing.T) {
	src := NewSource(defaultOVAL)
	if src.Name() != "oval" || src.Schema() != "oval" {
		t.Errorf("Name, Schema = %q, %q; want oval, oval", src.Name(), src.Schema())
	}
	if !slices.Contains(db.SourceSchemas, src.Schema()) {
		t.Errorf("schema %q is not one of %v", src.Schema(), db.SourceSchemas)
	}
	if err := ingest.CheckSources([]ingest.Source{src}); err != nil {
		t.Error(err)
	}
}

// Spec ingest-runs, "Source upstream settings are set by ingest only":
// scenario "OVAL revision in place before the first item".
func TestApplyUpstreamSettings(t *testing.T) {
	old := ovalconfig.Revision
	t.Cleanup(func() { ovalconfig.Revision = old })
	ovalconfig.Revision = ""

	src := NewSource(defaultOVAL)
	src.ApplyUpstreamSettings()
	if ovalconfig.Revision != src.UpstreamVersion() {
		t.Errorf("config.Revision = %q, want %q", ovalconfig.Revision, src.UpstreamVersion())
	}
}
