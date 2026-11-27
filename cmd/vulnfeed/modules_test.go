package main

import (
	"slices"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// Spec cve-source, "CVE feeds": scenario "Listed in source status".
// /v1/sources reports one entry per configured item, in this order; with the
// default configuration the cve feeds come first and jvn is disabled.
func TestSourcesListsCveFeeds(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var feeds []string
	for _, it := range statusEndpoint(cfg, nil, nil).Items {
		if it.Source != "cve" {
			continue
		}
		feeds = append(feeds, it.Feed)
		if it.Release != "" {
			t.Errorf("cve item %s has release %q", it.Feed, it.Release)
		}
		if want := it.Feed != "jvn"; it.Enabled != want {
			t.Errorf("cve/%s enabled = %v, want %v", it.Feed, it.Enabled, want)
		}
	}
	want := []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}
	if !slices.Equal(feeds, want) {
		t.Errorf("cve feeds = %v, want %v", feeds, want)
	}
}

// Spec cpe-source, "CPE feeds": scenario "Listed in source status". The cpe
// feeds follow the cve ones in their fixed order, and jvn is disabled by
// default.
func TestSourcesListsCpeFeeds(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var sources, cpeFeeds []string
	for _, it := range statusEndpoint(cfg, nil, nil).Items {
		if len(sources) == 0 || sources[len(sources)-1] != it.Source {
			sources = append(sources, it.Source)
		}
		if it.Source != "cpe" {
			continue
		}
		cpeFeeds = append(cpeFeeds, it.Feed)
		if want := it.Feed != "jvn"; it.Enabled != want {
			t.Errorf("cpe/%s enabled = %v, want %v", it.Feed, it.Enabled, want)
		}
	}
	if !slices.Equal(sources, []string{"cve", "cpe", "oval", "msrc"}) {
		t.Errorf("sources in order %v, want [cve cpe oval msrc]", sources)
	}
	if want := []string{"nvd", "vuls", "jvn"}; !slices.Equal(cpeFeeds, want) {
		t.Errorf("cpe feeds = %v, want %v", cpeFeeds, want)
	}
}

// Spec msrc-source, "MSRC item": scenario "Listed in source status". One
// entry with no feed or release, enabled by default, after cpe.
func TestSourcesListsMsrc(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	items := statusEndpoint(cfg, nil, nil).Items
	var msrcItems []status.Item
	for _, it := range items {
		if it.Source == "msrc" {
			msrcItems = append(msrcItems, it)
		}
	}
	if len(msrcItems) != 1 || msrcItems[0].Feed != "" || msrcItems[0].Release != "" || !msrcItems[0].Enabled {
		t.Fatalf("msrc items = %+v, want one enabled entry with no feed or release", msrcItems)
	}
	if last := items[len(items)-1]; last.Source != "msrc" {
		t.Errorf("last item is %s, want msrc", last.Source)
	}
}

// Spec oval-source, "OVAL release items": scenario "Listed in source
// status". One entry per configured release, the family as feed, in the
// fixed order, after cpe and before msrc.
func TestSourcesListsOvalReleases(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	items := statusEndpoint(cfg, nil, nil).Items
	var got []string
	first, last := -1, -1
	for i, it := range items {
		if it.Source != "oval" {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
		got = append(got, it.Feed+"/"+it.Release)
		if !it.Enabled {
			t.Errorf("oval %s/%s is disabled, want enabled", it.Feed, it.Release)
		}
	}
	if len(got) != 18 || got[0] != "debian/13" || got[17] != "opensuse-leap/15.6" {
		t.Errorf("oval entries = %v, want 18 from debian/13 to opensuse-leap/15.6", got)
	}
	if first < 1 || items[first-1].Source != "cpe" || last+1 >= len(items) || items[last+1].Source != "msrc" {
		t.Errorf("oval entries at %d..%d are not between cpe and msrc", first, last)
	}
	if last-first+1 != len(got) {
		t.Errorf("oval entries are not contiguous")
	}
}

// Spec service-config, the per-source stale threshold settings, and spec
// source-status, "Per-source stale threshold" (CR-021; strengthen-test-suite
// design D3): each source's own stale_after reaches every one of its status
// items, and the global value reaches the endpoint (Q-001).
func TestSourcesStaleAfterPerSource(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.StaleAfter = 168 * time.Hour
	cfg.Sources.CVE.StaleAfter = 1 * time.Hour
	cfg.Sources.CPE.StaleAfter = 2 * time.Hour
	cfg.Sources.OVAL.StaleAfter = 3 * time.Hour
	cfg.Sources.MSRC.StaleAfter = 4 * time.Hour
	want := map[string]time.Duration{"cve": time.Hour, "cpe": 2 * time.Hour, "oval": 3 * time.Hour, "msrc": 4 * time.Hour}

	e := statusEndpoint(cfg, nil, nil)
	if e.StaleAfter != cfg.StaleAfter {
		t.Errorf("endpoint stale_after = %v, want the global %v", e.StaleAfter, cfg.StaleAfter)
	}
	seen := map[string]int{}
	for _, it := range e.Items {
		seen[it.Source]++
		if it.StaleAfter != want[it.Source] {
			t.Errorf("%s/%s/%s stale_after = %v, want %v", it.Source, it.Feed, it.Release, it.StaleAfter, want[it.Source])
		}
	}
	for s := range want {
		if seen[s] == 0 {
			t.Errorf("no %s item", s)
		}
	}
}
