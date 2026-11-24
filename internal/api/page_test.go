package api

import (
	"slices"
	"testing"
)

// Spec api-contract, "Generic page schema": page of strings.
func TestPageSchemaName(t *testing.T) {
	a := newTestAPI(t, bodyModule[Page[string]]("listIds", "/v1/ids"))
	for version, doc := range docs(t, a) {
		schemas := components(t, doc)
		page, ok := schemas["PageString"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no PageString component; have %v", version, keys(schemas))
		}
		props, _ := page["properties"].(map[string]any)
		if _, ok := props["items"]; !ok {
			t.Errorf("%s: PageString has no items", version)
		}
		cursor, _ := props["nextCursor"].(map[string]any)
		if cursor["type"] != "string" {
			t.Errorf("%s: nextCursor type = %v, want string", version, cursor["type"])
		}
		required, _ := page["required"].([]any)
		if !slices.Contains(required, any("items")) || slices.Contains(required, any("nextCursor")) {
			t.Errorf("%s: required = %v, want items only", version, required)
		}

		paths := doc["paths"].(map[string]any)
		get := paths["/v1/ids"].(map[string]any)["get"].(map[string]any)
		ref := get["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["$ref"]
		if ref != "#/components/schemas/PageString" {
			t.Errorf("%s: 200 schema = %v, want PageString", version, ref)
		}
	}
}

// Spec api-contract, "Arrays are nullable" (spike S2 decision D2).
func TestArraysNullable(t *testing.T) {
	a := newTestAPI(t, bodyModule[Page[string]]("listIds", "/v1/ids"))
	d := docs(t, a)

	items30 := components(t, d["3.0.3"])["PageString"].(map[string]any)["properties"].(map[string]any)["items"].(map[string]any)
	if items30["nullable"] != true {
		t.Errorf("3.0.3 items nullable = %v, want true", items30["nullable"])
	}

	items31 := components(t, d["3.1"])["PageString"].(map[string]any)["properties"].(map[string]any)["items"].(map[string]any)
	types, _ := items31["type"].([]any)
	if !slices.Contains(types, any("null")) || !slices.Contains(types, any("array")) {
		t.Errorf("3.1 items type = %v, want [array null]", items31["type"])
	}
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
