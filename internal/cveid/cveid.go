// Package cveid holds the API's CVE ID form and its numeric order, shared by
// every source module (lift-shared-module-code design D5, O2). It imports no
// upstream package and no source module.
package cveid

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// Pattern is the API's CVE ID form (spec cve-source, "CVE ID format"). Huma
// struct tags must be literals, so each module's tests compare its
// `pattern:` tags with this constant.
const Pattern = `^CVE-\d{4}-\d{4,}$`

// parts matches Pattern and captures the year and the number.
var parts = regexp.MustCompile(`^CVE-(\d{4})-(\d{4,})$`)

// Valid reports whether id has the API's CVE ID form.
func Valid(id string) bool { return parts.MatchString(id) }

// Compare orders CVE IDs numerically, by year and then by number, so
// CVE-2024-9999 comes before CVE-2024-10000 (spec cve-source, "List CVE
// IDs"; add-cve-module design D2). Numbers are compared as digit strings
// without leading zeros, by length and then by text, so no size overflows.
// IDs not of the API's form sort after those that are, by text; equal
// numbers fall back to text, so the order is total.
func Compare(a, b string) int {
	ma, mb := parts.FindStringSubmatch(a), parts.FindStringSubmatch(b)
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

// Sort sorts ids in place, in Compare order.
func Sort(ids []string) { slices.SortFunc(ids, Compare) }
