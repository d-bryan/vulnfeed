package intake

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var methods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

type parityDoc struct {
	Paths      map[string]map[string]yaml.Node `yaml:"paths"`
	Components struct {
		Schemas map[string]yaml.Node `yaml:"schemas"`
	} `yaml:"components"`
}

type operation struct {
	ID        string
	Tags      string
	Params    string
	Responses string
}

type rawOp struct {
	OperationID string   `yaml:"operationId"`
	Tags        []string `yaml:"tags"`
	Parameters  []struct {
		Name     string `yaml:"name"`
		In       string `yaml:"in"`
		Required bool   `yaml:"required"`
	} `yaml:"parameters"`
	Responses map[string]yaml.Node `yaml:"responses"`
}

// Parity compares the 3.1 and 3.0 files on what generation depends on: paths,
// methods, operationIds, tags, parameters, response codes and component schema
// names, not schema bodies (SPEC-001 section 4.3; design D4). Each difference is
// one line, "<file>#<JSON Pointer>: <what>", sorted.
func Parity(doc31, doc30 []byte) []string {
	a, errA := parseParity(doc31)
	b, errB := parseParity(doc30)
	if errA != nil || errB != nil {
		return []string{fmt.Sprintf("#/: not valid YAML: %v %v", errA, errB)}
	}
	const f31, f30 = "openapi.yaml", "openapi-3.0.yaml"
	var out []string
	for key, opA := range a.ops {
		opB, ok := b.ops[key]
		ptr := opPointer(key)
		if !ok {
			out = append(out, fmt.Sprintf("%s#%s: operation %s only in %s", f31, ptr, opA.ID, f31))
			continue
		}
		for _, d := range []struct{ what, x, y string }{
			{"operationId", opA.ID, opB.ID},
			{"tags", opA.Tags, opB.Tags},
			{"parameters", opA.Params, opB.Params},
			{"responses", opA.Responses, opB.Responses},
		} {
			if d.x != d.y {
				out = append(out, fmt.Sprintf("%s#%s: %s %q in %s, %q in %s", f30, ptr, d.what, d.y, f30, d.x, f31))
			}
		}
	}
	for key, opB := range b.ops {
		if _, ok := a.ops[key]; !ok {
			out = append(out, fmt.Sprintf("%s#%s: operation %s only in %s", f30, opPointer(key), opB.ID, f30))
		}
	}
	for name := range a.schemas {
		if !b.schemas[name] {
			out = append(out, fmt.Sprintf("%s#/components/schemas/%s: schema only in %s", f31, escape(name), f31))
		}
	}
	for name := range b.schemas {
		if !a.schemas[name] {
			out = append(out, fmt.Sprintf("%s#/components/schemas/%s: schema only in %s", f30, escape(name), f30))
		}
	}
	sort.Strings(out)
	return out
}

type parsed struct {
	ops     map[[2]string]operation
	schemas map[string]bool
}

func parseParity(doc []byte) (parsed, error) {
	var d parityDoc
	if err := yaml.Unmarshal(doc, &d); err != nil {
		return parsed{}, err
	}
	p := parsed{ops: map[[2]string]operation{}, schemas: map[string]bool{}}
	for path, item := range d.Paths {
		for _, m := range methods {
			node, ok := item[m]
			if !ok {
				continue
			}
			var op rawOp
			if err := node.Decode(&op); err != nil {
				return parsed{}, err
			}
			params := make([]string, 0, len(op.Parameters))
			for _, prm := range op.Parameters {
				params = append(params, fmt.Sprintf("%s:%s:%t", prm.In, prm.Name, prm.Required))
			}
			sort.Strings(params)
			codes := make([]string, 0, len(op.Responses))
			for c := range op.Responses {
				codes = append(codes, c)
			}
			sort.Strings(codes)
			p.ops[[2]string{path, m}] = operation{
				ID:        op.OperationID,
				Tags:      strings.Join(op.Tags, ","),
				Params:    strings.Join(params, ","),
				Responses: strings.Join(codes, ","),
			}
		}
	}
	for name := range d.Components.Schemas {
		p.schemas[name] = true
	}
	return p, nil
}

func opPointer(key [2]string) string {
	return "/paths/" + escape(key[0]) + "/" + key[1]
}
