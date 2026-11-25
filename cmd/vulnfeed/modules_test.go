package main

import (
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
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
	for _, it := range statusEndpoint(cfg, nil).Items {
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
