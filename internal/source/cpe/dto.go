package cpe

// The CPE operations' own types (ADR-003; design D10). Upstream's
// CategorizedCpe never leaves this package; map.go builds these from the
// rows the narrow reads return. Names are unique across the API: CveCpe and
// NvdCpe belong to the cve module.

// CpeVendorProduct is one vendor/product pair with a CPE in an enabled CPE
// feed.
type CpeVendorProduct struct {
	Vendor  string `json:"vendor" doc:"Vendor, as the CPE well-formed name stores it (special characters escaped with a backslash)."`
	Product string `json:"product" doc:"Product, as the CPE well-formed name stores it (special characters escaped with a backslash)."`
}

// CpeEntry is one CPE of a vendor/product pair.
type CpeEntry struct {
	URI             string `json:"uri" doc:"CPE 2.2 URI binding (cpe:/...). listCveIds and listCvesByCpe take this form."`
	FormattedString string `json:"formattedString" doc:"CPE 2.3 formatted string (cpe:2.3:...)."`
	Deprecated      bool   `json:"deprecated" doc:"Whether the feed that lists this CPE marks it deprecated."`
}

// CpeMatch is one CPE whose title matched a search.
type CpeMatch struct {
	Title           string  `json:"title" doc:"The CPE's title, which the search compared."`
	Score           float32 `json:"score" doc:"Jaro similarity of title to the query, above 0 and at most 1."`
	URI             string  `json:"uri" doc:"CPE 2.2 URI binding (cpe:/...)."`
	FormattedString string  `json:"formattedString" doc:"CPE 2.3 formatted string (cpe:2.3:...)."`
	Deprecated      bool    `json:"deprecated" doc:"Whether the feed that lists this CPE marks it deprecated."`
}

// CpeSearchResult is searchCpes' response: the best matches, at most limit.
type CpeSearchResult struct {
	Matches []CpeMatch `json:"matches" doc:"Matches by score descending, then title, then uri."`
}
