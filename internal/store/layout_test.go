package store

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"
)

func TestNewGeneration(t *testing.T) {
	now := time.Date(2026, 12, 4, 15, 4, 5, 0, time.UTC)
	g, err := newGeneration(now, bytes.NewReader([]byte{0xde, 0xad, 0xbe, 0xef}))
	if err != nil {
		t.Fatal(err)
	}
	if want := "20261204T150405Z-deadbeef.sqlite"; g != want {
		t.Errorf("newGeneration = %q, want %q", g, want)
	}
}

func TestNewGenerationUsesUTC(t *testing.T) {
	zone := time.FixedZone("x", 2*60*60)
	g, err := newGeneration(time.Date(2026, 12, 4, 17, 4, 5, 0, zone), bytes.NewReader([]byte{0, 1, 2, 255}))
	if err != nil {
		t.Fatal(err)
	}
	if want := "20261204T150405Z-000102ff.sqlite"; g != want {
		t.Errorf("newGeneration = %q, want %q", g, want)
	}
}

func TestNewGenerationShortRandomness(t *testing.T) {
	if _, err := newGeneration(time.Now(), bytes.NewReader([]byte{1, 2})); err == nil {
		t.Error("newGeneration with 2 random bytes returned no error")
	}
}

func TestItemDir(t *testing.T) {
	got := ItemDir("/var/lib/vulnfeed", "msrc", "msrc")
	if want := filepath.Join("/var/lib/vulnfeed", "msrc", "msrc"); got != want {
		t.Errorf("ItemDir = %q, want %q", got, want)
	}
}
