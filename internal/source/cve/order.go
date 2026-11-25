package cve

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// cveIDParts matches a CVE ID in the API's format (spec cve-source, "CVE
// ID format") and captures its year and number.
var cveIDParts = regexp.MustCompile(`^CVE-(\d{4})-(\d{4,})$`)

// compareCveIDs orders CVE IDs numerically, by year and then by number, so
// CVE-2024-9999 comes before CVE-2024-10000 (spec cve-source, "List CVE
// IDs"; design D2). Numbers are compared as digit strings without leading
// zeros, by length and then by text, so no size overflows. IDs that do not
// match the format sort after those that do, by text; equal numbers fall
// back to text, so the order is total.
func compareCveIDs(a, b string) int {
	ma, mb := cveIDParts.FindStringSubmatch(a), cveIDParts.FindStringSubmatch(b)
	switch {
	case ma == nil && mb == nil:
		return strings.Compare(a, b)
	case ma == nil:
		return 1
	case mb == nil:
		return -1
	}
	if c := strings.Compare(ma[1], mb[1]); c != 0 {
		return c
	}
	na, nb := strings.TrimLeft(ma[2], "0"), strings.TrimLeft(mb[2], "0")
	if c := cmp.Compare(len(na), len(nb)); c != 0 {
		return c
	}
	if c := strings.Compare(na, nb); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// sortCveIDs sorts ids in place, in compareCveIDs order.
func sortCveIDs(ids []string) { slices.SortFunc(ids, compareCveIDs) }

// cveOrder pages sorted CVE ID lists: a cursor carries a CVE ID, and only
// a CVE ID is a readable cursor key (design D2).
var cveOrder = api.Order[string]{
	Key:     func(id string) string { return id },
	Compare: compareCveIDs,
	Valid:   cveIDParts.MatchString,
}
