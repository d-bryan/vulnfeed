package cpe

import (
	"encoding/base64"
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// Spec cpe-source, "List CPE vendor/product pairs": byte order by vendor,
// then product; each pair once. Deprecated-only pairs come from the read
// (TestReadsMatchRecorded holds them).
func TestPairOrder(t *testing.T) {
	got := buildPairs([]pairRow{
		{"linux", "linux_kernel"},
		{"golang", "go"},
		{"Linux", "kernel"},
		{"golang", "go"},
		{"golang", "go_tools"},
		{"go", "lang"},
		{"old_co", "legacy"},
	})
	want := []CpeVendorProduct{
		{"Linux", "kernel"},
		{"go", "lang"},
		{"golang", "go"},
		{"golang", "go_tools"},
		{"linux", "linux_kernel"},
		{"old_co", "legacy"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("pairs = %v, want %v", got, want)
	}
}

// Spec cpe-source, "List the CPEs of a pair": by uri in byte order, current
// before deprecated; a CPE in both states appears twice (scenario "Current
// and deprecated").
func TestEntryOrder(t *testing.T) {
	got := buildEntries([]cpeRow{
		{uri: "cpe:/a:golang:go:1.4", fs: "fs14", deprecated: true},
		{uri: "cpe:/a:golang:go:1.10", fs: "fs110"},
		{uri: "cpe:/a:golang:go:1.4", fs: "fs14"},
		{uri: "cpe:/a:golang:go:1.4", fs: "fs14"},
	})
	want := []CpeEntry{
		{URI: "cpe:/a:golang:go:1.10", FormattedString: "fs110"},
		{URI: "cpe:/a:golang:go:1.4", FormattedString: "fs14"},
		{URI: "cpe:/a:golang:go:1.4", FormattedString: "fs14", Deprecated: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("entries = %v, want %v", got, want)
	}
}

// Design D6: cursor keys join their parts with \x00, which no stored value
// holds, so key order is tuple order; Valid rejects any other shape.
func TestCursorKeys(t *testing.T) {
	if k := pairOrder.Key(CpeVendorProduct{"golang", "go"}); k != "golang\x00go" {
		t.Errorf("pair key = %q", k)
	}
	if k := entryOrder.Key(CpeEntry{URI: "cpe:/a:golang:go"}); k != "cpe:/a:golang:go\x000" {
		t.Errorf("current entry key = %q", k)
	}
	if k := entryOrder.Key(CpeEntry{URI: "cpe:/a:golang:go", Deprecated: true}); k != "cpe:/a:golang:go\x001" {
		t.Errorf("deprecated entry key = %q", k)
	}
	for key, want := range map[string]bool{
		"golang\x00go": true, "\x00": true, "golang": false, "a\x00b\x00c": false, "": false,
	} {
		if pairOrder.Valid(key) != want {
			t.Errorf("pairOrder.Valid(%q) = %v, want %v", key, !want, want)
		}
	}
	for key, want := range map[string]bool{
		"cpe:/a:x\x000": true, "cpe:/a:x\x001": true, "cpe:/a:x\x002": false,
		"cpe:/a:x\x00": false, "cpe:/a:x": false, "cpe:/a:x\x000\x001": false, "cpe:/a:x\x0001": false,
	} {
		if entryOrder.Valid(key) != want {
			t.Errorf("entryOrder.Valid(%q) = %v, want %v", key, !want, want)
		}
	}

	// A walk at limit 1 returns each item once, in order (TEST-012).
	pairs := buildPairs([]pairRow{{"b", "x"}, {"a", "y"}, {"a", "x"}, {"a\\-b", "z"}})
	var walked []CpeVendorProduct
	cursor := ""
	for {
		page, err := api.Paginate(pairs, pairOrder, cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		walked = append(walked, page.Items...)
		if page.NextCursor == "" {
			break
		}
		if _, err := base64.RawURLEncoding.DecodeString(page.NextCursor); err != nil {
			t.Fatalf("cursor %q is not base64url", page.NextCursor)
		}
		cursor = page.NextCursor
	}
	if !slices.Equal(walked, pairs) {
		t.Errorf("walk = %v, want %v", walked, pairs)
	}
}
