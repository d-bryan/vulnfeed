package api

import "github.com/danielgtaylor/huma/v2"

// allowAdditionalProperties sets additionalProperties: true on every object
// schema, so an SDK generated from an older spec accepts response fields
// added later (ADR-004; spike S2 decision D1; design D4). It covers the
// registered components, Huma's own ErrorModel and ErrorDetail included,
// and any object schema nested inline in them. A map's additionalProperties
// value schema is left alone.
//
// Huma has no exported option for this at v2.41.0, so it runs after every
// module has registered and before the document is served or written.
// Huma validates request bodies against the same schemas, so unknown request
// fields are accepted too.
func allowAdditionalProperties(oapi *huma.OpenAPI) {
	seen := map[*huma.Schema]bool{}
	for _, s := range oapi.Components.Schemas.Map() {
		openObjects(s, seen)
	}
}

func openObjects(s *huma.Schema, seen map[*huma.Schema]bool) {
	if s == nil || seen[s] {
		return
	}
	seen[s] = true

	if s.Type == huma.TypeObject && s.Ref == "" {
		if b, ok := s.AdditionalProperties.(bool); s.AdditionalProperties == nil || (ok && !b) {
			s.AdditionalProperties = true
		}
	}
	if as, ok := s.AdditionalProperties.(*huma.Schema); ok {
		openObjects(as, seen)
	}
	for _, p := range s.Properties {
		openObjects(p, seen)
	}
	openObjects(s.Items, seen)
	for _, group := range [][]*huma.Schema{s.OneOf, s.AnyOf, s.AllOf} {
		for _, sub := range group {
			openObjects(sub, seen)
		}
	}
	openObjects(s.Not, seen)
}
