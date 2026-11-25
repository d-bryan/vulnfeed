package cve

import (
	"context"
	"strings"
	"testing"
)

// Design D3: every CVE feed item has a load step, and nothing else does.
func TestEveryItemHasAStep(t *testing.T) {
	items := NewSource(defaultCVE).Items()
	for _, it := range items {
		if feedSteps[it.Feed] == nil {
			t.Errorf("feed %s has no load step", it.Feed)
		}
	}
	if len(feedSteps) != len(items) {
		t.Errorf("%d load steps for %d feeds", len(feedSteps), len(items))
	}
}

// A feed without a step fails without touching the database.
func TestLoadUnknownFeed(t *testing.T) {
	err := loadFeed(context.Background(), "postgres://nowhere.invalid/x", "nope")
	if err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("error = %v, want one naming the feed", err)
	}
}

// Cancelling stops before a feed starts (design D3).
func TestLoadCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := loadFeed(ctx, "postgres://nowhere.invalid/x", FeedNVD); err == nil {
		t.Fatal("a cancelled load started")
	}
}
