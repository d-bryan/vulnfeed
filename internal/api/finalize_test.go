package api

import (
	"encoding/json"
	"testing"
)

type nestedChild struct {
	Value string `json:"value"`
}

type nestedParent struct {
	Child  nestedChild       `json:"child"`
	Labels map[string]string `json:"labels"`
	Inline struct {
		Flag bool `json:"flag"`
	} `json:"inline"`
}

// docs renders the 3.1 and 3.0.3 documents as decoded JSON.
func docs(t *testing.T, a *API) map[string]map[string]any {
	t.Helper()
	v31, err := a.OpenAPI().MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	v30, err := a.OpenAPI().Downgrade()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for name, b := range map[string][]byte{"3.1": v31, "3.0.3": v30} {
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out[name] = m
	}
	return out
}

func components(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	c, _ := doc["components"].(map[string]any)
	s, _ := c["schemas"].(map[string]any)
	if len(s) == 0 {
		t.Fatal("document has no component schemas")
	}
	return s
}

// isObject reports whether a schema's type is, or includes, "object".
func isObject(s map[string]any) bool {
	switch t := s["type"].(type) {
	case string:
		return t == "object"
	case []any:
		for _, x := range t {
			if x == "object" {
				return true
			}
		}
	}
	return false
}

// Spec api-contract, "Object schemas allow additional properties".
func TestObjectSchemasAllowAdditionalProperties(t *testing.T) {
	a := newTestAPI(t, bodyModule[nestedParent]("getParent", "/v1/parent"))
	for version, doc := range docs(t, a) {
		schemas := components(t, doc)
		for _, want := range []string{"NestedParent", "NestedChild", "ErrorModel", "ErrorDetail"} {
			if _, ok := schemas[want]; !ok {
				t.Errorf("%s: component %s missing", version, want)
			}
		}
		for name, raw := range schemas {
			s, _ := raw.(map[string]any)
			if isObject(s) && s["additionalProperties"] != true {
				t.Errorf("%s: %s additionalProperties = %v, want true", version, name, s["additionalProperties"])
			}
		}
		// Huma registers the anonymous struct as its own component
		// (NestedParentInlineStruct, checked above); if it is ever inlined
		// instead, it must be open too. The map keeps its value schema.
		props := schemas["NestedParent"].(map[string]any)["properties"].(map[string]any)
		if inl := props["inline"].(map[string]any); inl["$ref"] == nil && inl["additionalProperties"] != true {
			t.Errorf("%s: inline object additionalProperties = %v, want true", version, inl["additionalProperties"])
		}
		if lbl := props["labels"].(map[string]any); lbl["additionalProperties"] == true {
			t.Errorf("%s: map labels lost its value schema", version)
		}
	}
}
