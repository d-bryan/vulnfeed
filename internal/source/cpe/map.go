package cpe

// mapPair maps a pair read from a feed's cpe table (design D10).
func mapPair(p pairRow) CpeVendorProduct {
	return CpeVendorProduct{Vendor: p.vendor, Product: p.product}
}

// mapEntry maps one CPE of a pair (design D7, D10).
func mapEntry(c cpeRow) CpeEntry {
	return CpeEntry{URI: c.uri, FormattedString: c.fs, Deprecated: c.deprecated}
}

// mapMatch maps one CPE of a matching title with its score (design D8, D10).
func mapMatch(c titleCpe, score float32) CpeMatch {
	return CpeMatch{Title: c.title, Score: score, URI: c.uri, FormattedString: c.fs, Deprecated: c.deprecated}
}
