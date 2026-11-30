package intake

import (
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// schemaKeys mark a mapping as a schema, where a sequence under "examples" is
// the 3.1 schema keyword rather than a 3.0 media type examples map.
var schemaKeys = []string{"type", "$ref", "properties", "items", "allOf", "oneOf", "anyOf"}

// Check30 returns the 3.1 constructs left in a 3.0 document, one line each,
// "<JSON Pointer>: <what>", sorted by pointer (SPEC-001 section 4.4; design D3).
func Check30(doc []byte) []string {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return []string{"/: not valid YAML: " + err.Error()}
	}
	var out []string
	if len(root.Content) > 0 {
		walk(root.Content[0], "", false, &out)
	}
	sortStrings(out)
	return out
}

// walk checks a node; names is true for a map whose keys are names (properties).
func walk(n *yaml.Node, ptr string, names bool, out *[]string) {
	switch n.Kind {
	case yaml.SequenceNode:
		for i, c := range n.Content {
			walk(c, ptr+"/"+strconv.Itoa(i), false, out)
		}
	case yaml.MappingNode:
		if !names {
			check(n, ptr, out)
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, val := n.Content[i].Value, n.Content[i+1]
			if !names && (key == "example" || key == "examples") {
				continue // data, not schema
			}
			childNames := !names && (key == "properties" || key == "patternProperties")
			walk(val, ptr+"/"+escape(key), childNames, out)
		}
	}
}

func check(n *yaml.Node, ptr string, out *[]string) {
	isSchema := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		for _, k := range schemaKeys {
			if n.Content[i].Value == k {
				isSchema = true
			}
		}
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		at := ptr + "/" + escape(key)
		switch {
		case ptr == "" && key == "openapi" && strings.HasPrefix(val.Value, "3.1"):
			*out = append(*out, at+": openapi "+val.Value+" in the 3.0 file")
		case key == "type" && val.Kind == yaml.SequenceNode:
			*out = append(*out, at+": type list; 3.0 needs one type and nullable")
		case key == "const":
			*out = append(*out, at+": const; 3.0 needs a one-value enum")
		case key == "examples" && val.Kind == yaml.SequenceNode && isSchema:
			*out = append(*out, at+": schema examples array; 3.0 has a single example")
		case (key == "exclusiveMinimum" || key == "exclusiveMaximum") && val.Kind == yaml.ScalarNode && (val.Tag == "!!int" || val.Tag == "!!float"):
			*out = append(*out, at+": numeric "+key+"; 3.0 needs a boolean with minimum or maximum")
		}
	}
}

func escape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}


func sortStrings(s []string) { sort.Strings(s) }
