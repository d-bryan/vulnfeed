package cpe

import (
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// keySep joins the parts of a cursor key. The load skips a row with a value
// holding \x00 (checkStorable, load.go), so it never appears in a value, and the
// byte order of a key equals the order of its parts (design D6). Sorting
// happens in Go, by key, so the order does not depend on the database's
// collation.
const keySep = "\x00"

// pairOrder pages vendor/product pairs: by vendor, then product, in byte
// order. A cursor key is vendor\x00product.
var pairOrder = api.Order[CpeVendorProduct]{
	Key:     func(p CpeVendorProduct) string { return p.Vendor + keySep + p.Product },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return strings.Count(key, keySep) == 1 },
}

// entryOrder pages the CPEs of a pair: by uri in byte order, current before
// deprecated. A cursor key is uri\x000 or uri\x001.
var entryOrder = api.Order[CpeEntry]{
	Key: func(e CpeEntry) string {
		if e.Deprecated {
			return e.URI + keySep + "1"
		}
		return e.URI + keySep + "0"
	},
	Compare: strings.Compare,
	Valid: func(key string) bool {
		uri, flag, ok := strings.Cut(key, keySep)
		return ok && !strings.Contains(uri, keySep) && (flag == "0" || flag == "1")
	},
}

// buildPairs maps pairs and sorts them in pairOrder, each pair once.
func buildPairs(rows []pairRow) []CpeVendorProduct {
	out := make([]CpeVendorProduct, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapPair(r))
	}
	return sortUnique(out, pairOrder)
}

// buildEntries maps CPEs and sorts them in entryOrder, each (uri,
// deprecated) once.
func buildEntries(rows []cpeRow) []CpeEntry {
	out := make([]CpeEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapEntry(r))
	}
	return sortUnique(out, entryOrder)
}

// sortUnique sorts items by o's key and keeps the first item of each key.
func sortUnique[T any](items []T, o api.Order[T]) []T {
	slices.SortStableFunc(items, func(a, b T) int { return o.Compare(o.Key(a), o.Key(b)) })
	return slices.CompactFunc(items, func(a, b T) bool { return o.Key(a) == o.Key(b) })
}
