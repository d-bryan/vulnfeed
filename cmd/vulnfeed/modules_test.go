package main

import (
	"slices"
	"testing"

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
