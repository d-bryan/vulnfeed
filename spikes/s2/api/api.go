// Package api is the throwaway API for spike S2 (TEST-002 / EXP-002): two
// paged endpoints from 06-ARCHITECTURE.md that share one generic Page[T]
// response type (ADR-005), configured as ADR-004 requires.
package api

import (
	"context"
	"encoding/base64"
	"net/http"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// Version is info.version: semver, bumped by hand.
const Version = "0.0.1"

// Page is the ADR-005 response shape: { "items": [...], "nextCursor": "..." }.
type Page[T any] struct {
	Items      []T    `json:"items" doc:"Items on this page, in sort-key order."`
	NextCursor string `json:"nextCursor,omitempty" doc:"Opaque cursor for the next page. Absent on the last page."`
}

// CveReference is a reference attached to a CVE.
type CveReference struct {
	URL    string   `json:"url" format:"uri"`
	Source string   `json:"source"`
	Tags   []string `json:"tags,omitempty"`
}

// Cve is a stand-in full CVE object. It carries the two other constructs
// ADR-004 names as generator risks: a nullable field and an
// additionalProperties map.
type Cve struct {
	CveID           string            `json:"cveId" example:"CVE-2024-3094"`
	Summary         string            `json:"summary"`
	CvssV3BaseScore *float64          `json:"cvssV3BaseScore" nullable:"true" doc:"CVSS v3 base score; null when no v3 metric exists."`
	Published       time.Time         `json:"published"`
	References      []CveReference    `json:"references"`
	SourceRevisions map[string]string `json:"sourceRevisions" doc:"Upstream revision per feed."`
}

type listCveIdsInput struct {
	Cpe    string `query:"cpe" doc:"Only CVEs that affect this CPE."`
	Limit  int    `query:"limit" minimum:"1" maximum:"50" default:"50" doc:"Page size."`
	Cursor string `query:"cursor" doc:"Cursor from the previous page's nextCursor."`
}

type listCveIdsOutput struct {
	Body Page[string]
}

type listCvesByCpeInput struct {
	Cpe    string `query:"cpe" required:"true" doc:"CPE name."`
	Limit  int    `query:"limit" minimum:"1" maximum:"25" default:"25" doc:"Page size."`
	Cursor string `query:"cursor" doc:"Cursor from the previous page's nextCursor."`
}

type listCvesByCpeOutput struct {
	Body Page[Cve]
}

// Variants of schema generation this spike compares.
const (
	// AsWritten is Huma's default schema generation.
	AsWritten = "as-written"
	// Tuned makes arrays non-nullable (huma.DefaultArrayNullable = false; the
	// handlers must then never return a nil slice) and drops
	// additionalProperties: false from every schema.
	Tuned = "tuned"
	// Open is Tuned, but every object schema says additionalProperties: true
	// explicitly.
	Open = "open"
)

// New builds the Huma API on mux with the ADR-004 settings and the given
// schema variant.
func New(mux *http.ServeMux, variant string) huma.API {
	huma.DefaultArrayNullable = variant == AsWritten // global: read while Register builds schemas
	cfg := huma.DefaultConfig("vulnfeed", Version)
	cfg.CreateHooks = nil // no $schema field, no Link header (ADR-004)
	a := humago.New(mux, cfg)
	Register(a)
	switch variant {
	case Tuned:
		setAdditionalProperties(a, nil)
	case Open:
		setAdditionalProperties(a, true)
	}
	return a
}

// setAdditionalProperties replaces additionalProperties: false on every
// registered schema. Huma's registry option for this
// (AllowAdditionalPropertiesByDefault) is unexported at v2.41.0, so the
// registered schemas are edited after registration instead.
func setAdditionalProperties(a huma.API, v any) {
	for _, s := range a.OpenAPI().Components.Schemas.Map() {
		if b, ok := s.AdditionalProperties.(bool); ok && !b {
			s.AdditionalProperties = v
		}
	}
}

// Register adds the two paged operations.
func Register(a huma.API) {
	huma.Register(a, huma.Operation{
		OperationID: "listCveIds",
		Method:      http.MethodGet,
		Path:        "/v1/cves/ids",
		Summary:     "List CVE IDs",
		Tags:        []string{"cve"},
	}, func(_ context.Context, in *listCveIdsInput) (*listCveIdsOutput, error) {
		ids := make([]string, len(fixture))
		for i, c := range fixture {
			ids[i] = c.CveID
		}
		p, err := page(ids, func(s string) string { return s }, in.Limit, in.Cursor)
		if err != nil {
			return nil, err
		}
		return &listCveIdsOutput{Body: p}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "listCvesByCpe",
		Method:      http.MethodGet,
		Path:        "/v1/cves/by-cpe",
		Summary:     "List CVEs that affect a CPE",
		Tags:        []string{"cve"},
	}, func(_ context.Context, in *listCvesByCpeInput) (*listCvesByCpeOutput, error) {
		p, err := page(fixture, func(c Cve) string { return c.CveID }, in.Limit, in.Cursor)
		if err != nil {
			return nil, err
		}
		return &listCvesByCpeOutput{Body: p}, nil
	})
}

// page is the ADR-005 keyset cursor over a set sorted by key: the cursor is
// the last sort key on the page, base64url-encoded.
func page[T any](sorted []T, key func(T) string, limit int, cursor string) (Page[T], error) {
	after := ""
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return Page[T]{}, huma.Error400BadRequest("invalid cursor")
		}
		after = string(b)
	}
	i := sort.Search(len(sorted), func(i int) bool { return key(sorted[i]) > after })
	end := min(i+limit, len(sorted))
	p := Page[T]{Items: append([]T{}, sorted[i:end]...)}
	if end < len(sorted) {
		p.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(key(sorted[end-1])))
	}
	return p, nil
}

func score(f float64) *float64 { return &f }

// fixture is sorted by CveID. One entry has a null score.
var fixture = []Cve{
	{CveID: "CVE-2099-0001", Summary: "one", CvssV3BaseScore: score(9.8), Published: time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC), References: []CveReference{{URL: "https://example.com/1", Source: "nvd"}}, SourceRevisions: map[string]string{"nvd": "v0.16.2"}},
	{CveID: "CVE-2099-0002", Summary: "two", CvssV3BaseScore: nil, Published: time.Date(2099, 1, 2, 0, 0, 0, 0, time.UTC), References: []CveReference{}, SourceRevisions: map[string]string{}},
	{CveID: "CVE-2099-0003", Summary: "three", CvssV3BaseScore: score(5.3), Published: time.Date(2099, 1, 3, 0, 0, 0, 0, time.UTC), References: []CveReference{{URL: "https://example.com/3", Source: "jvn", Tags: []string{"vendor"}}}, SourceRevisions: map[string]string{"jvn": "v0.16.2"}},
	{CveID: "CVE-2099-0004", Summary: "four", CvssV3BaseScore: score(7.5), Published: time.Date(2099, 1, 4, 0, 0, 0, 0, time.UTC), References: []CveReference{}, SourceRevisions: map[string]string{}},
	{CveID: "CVE-2099-0005", Summary: "five", CvssV3BaseScore: score(4.0), Published: time.Date(2099, 1, 5, 0, 0, 0, 0, time.UTC), References: []CveReference{}, SourceRevisions: map[string]string{}},
}
