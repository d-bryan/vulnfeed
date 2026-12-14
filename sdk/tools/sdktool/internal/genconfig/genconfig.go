// Package genconfig merges codegen/config/common.yaml, codegen/config/sdk-common.yaml
// and codegen/config/<prefix>-<target>.yaml into the generator's -c file and CLI arguments
// (SPEC-002 section 4.2; add-sdk-generation design D1).
package genconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

const sub = "render-config"

// SDKs are the five SDK targets (SPEC-002 section 4.1).
var SDKs = []string{"typescript-fetch", "typescript-angular", "go", "java", "python"}

// layers returns the config files for a target, lowest precedence first. A
// docs target ("docs-html2", "docs-asciidoc") skips sdk-common.yaml, so the
// operation filter does not apply to the references (add-api-docs design D1).
func layers(target string) []string {
	if strings.HasPrefix(target, "docs-") {
		return []string{"codegen/config/common.yaml", "codegen/config/" + target + ".yaml"}
	}
	return []string{"codegen/config/common.yaml", "codegen/config/sdk-common.yaml", "codegen/config/sdk-" + target + ".yaml"}
}

// Render returns the -c file and the CLI arguments for target under root.
func Render(root, target string) ([]byte, []string, error) {
	version, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		return nil, nil, cli.Fail(sub, "VERSION", "file is missing")
	}
	merged := map[string]any{}
	for _, rel := range layers(target) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, cli.Fail(sub, rel, "file is missing; is "+target+" a target?")
		}
		if err != nil {
			return nil, nil, cli.Fail(sub, rel, err.Error())
		}
		var layer map[string]any
		if err := yaml.Unmarshal(b, &layer); err != nil {
			return nil, nil, cli.Fail(sub, rel, "not valid YAML: "+err.Error())
		}
		merge(merged, layer)
	}
	substitute(merged, strings.TrimSpace(string(version)))
	if err := filterOperations(root, merged); err != nil {
		return nil, nil, err
	}
	if err := versionProperties(root, merged, strings.TrimSpace(string(version))); err != nil {
		return nil, nil, err
	}

	generator, _ := merged["generator"].(string)
	if generator == "" {
		all := layers(target)
		return nil, nil, cli.Fail(sub, all[len(all)-1], "has no generator")
	}
	cfg := map[string]any{}
	for _, k := range []string{"additionalProperties", "templateDir", "files"} {
		if v, ok := merged[k]; ok {
			cfg[k] = v
		}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return nil, nil, cli.Fail(sub, target, err.Error())
	}
	_ = enc.Close()

	args := []string{"-g", generator}
	for _, f := range []struct{ key, flag string }{
		{"globalProperties", "--global-property"},
		{"normalizer", "--openapi-normalizer"},
		{"enumNameMappings", "--enum-name-mappings"},
		{"parameterNameMappings", "--parameter-name-mappings"},
		{"inlineSchemaNameMappings", "--inline-schema-name-mappings"},
	} {
		if pairs := keyValues(merged[f.key]); pairs != "" {
			args = append(args, f.flag, pairs)
		}
	}
	if git, ok := merged["git"].(map[string]any); ok {
		for _, f := range []struct{ key, flag string }{{"host", "--git-host"}, {"userId", "--git-user-id"}, {"repoId", "--git-repo-id"}} {
			if v, ok := git[f.key]; ok {
				args = append(args, f.flag, fmt.Sprint(v))
			}
		}
	}
	return buf.Bytes(), args, nil
}

// Spec is the generation input whose operations the filter keeps.
const Spec = "spec/derived/openapi-3.0.yaml"

var methods = map[string]bool{"get": true, "put": true, "post": true, "delete": true, "patch": true, "head": true, "options": true, "trace": true}

// SpecOperations returns every operationId of the derived spec, sorted.
func SpecOperations(root string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, Spec))
	if err != nil {
		return nil, fmt.Errorf("%s: file is missing", Spec)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %v", Spec, err)
	}
	var ops []string
	for _, item := range doc.Paths {
		for method, node := range item {
			if !methods[method] {
				continue
			}
			var op struct {
				OperationID string `yaml:"operationId"`
			}
			if err := node.Decode(&op); err != nil {
				return nil, fmt.Errorf("%s: %v", Spec, err)
			}
			if op.OperationID != "" {
				ops = append(ops, op.OperationID)
			}
		}
	}
	sort.Strings(ops)
	return ops, nil
}

// Excluded returns excludeOperations from the merged config.
func Excluded(merged map[string]any) []string {
	var out []string
	if list, ok := merged["excludeOperations"].([]any); ok {
		for _, v := range list {
			out = append(out, fmt.Sprint(v))
		}
	}
	return out
}

// filterOperations turns excludeOperations into the normalizer rule
// FILTER=operationId:<kept>|<kept>, with every other operation of the spec
// (SPEC-002 section 4.4; add-sdk-customization design D1).
func filterOperations(root string, merged map[string]any) error {
	excluded := Excluded(merged)
	delete(merged, "excludeOperations")
	if len(excluded) == 0 {
		return nil
	}
	ops, err := SpecOperations(root)
	if err != nil {
		return cli.Fail(sub, Spec, err.Error())
	}
	drop := map[string]bool{}
	for _, id := range excluded {
		found := false
		for _, op := range ops {
			found = found || op == id
		}
		if !found {
			return cli.Fail(sub, "codegen/config/sdk-common.yaml", fmt.Sprintf("excludeOperations names %s, which %s does not declare", id, Spec))
		}
		drop[id] = true
	}
	var kept []string
	for _, op := range ops {
		if !drop[op] {
			kept = append(kept, op)
		}
	}
	normalizer, ok := merged["normalizer"].(map[string]any)
	if !ok {
		normalizer = map[string]any{}
		merged["normalizer"] = normalizer
	}
	normalizer["FILTER"] = "operationId:" + strings.Join(kept, "|")
	return nil
}

// versionProperties adds the values of the spec version constants
// (add-sdk-customization design D2).
func versionProperties(root string, merged map[string]any, version string) error {
	l, err := lock.Read(filepath.Join(root, lock.Path))
	if err != nil {
		return cli.Fail(sub, lock.Path, "cannot be read: "+err.Error())
	}
	env, err := os.ReadFile(filepath.Join(root, "tools", "versions.env"))
	if err != nil {
		return cli.Fail(sub, "tools/versions.env", "file is missing")
	}
	generator := ""
	for _, line := range strings.Split(string(env), "\n") {
		if image, ok := strings.CutPrefix(strings.TrimSpace(line), "OPENAPI_GENERATOR_IMAGE="); ok {
			if i := strings.LastIndex(image, ":"); i >= 0 {
				generator = strings.TrimPrefix(image[i+1:], "v")
			}
		}
	}
	if generator == "" || l.Server.Tag == "" || l.OpenAPI30.SHA256 == "" {
		return cli.Fail(sub, lock.Path, "needs server.tag, openapi30.sha256 and OPENAPI_GENERATOR_IMAGE in tools/versions.env")
	}
	props, ok := merged["additionalProperties"].(map[string]any)
	if !ok {
		props = map[string]any{}
		merged["additionalProperties"] = props
	}
	props["vulnfeedServerTag"] = l.Server.Tag
	props["vulnfeedSpecSha256"] = string(l.OpenAPI30.SHA256)
	props["vulnfeedSdkVersion"] = version
	props["vulnfeedGeneratorVersion"] = generator
	return nil
}

// Write renders target and writes build/config/<target>.yaml and .args under root.
func Write(root, target string) error {
	cfg, args, err := Render(root, target)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "build", "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return cli.Fail(sub, "build/config", err.Error())
	}
	if err := os.WriteFile(filepath.Join(dir, target+".yaml"), cfg, 0o644); err != nil {
		return cli.Fail(sub, "build/config/"+target+".yaml", err.Error())
	}
	if err := os.WriteFile(filepath.Join(dir, target+".args"), []byte(strings.Join(args, "\n")+"\n"), 0o644); err != nil {
		return cli.Fail(sub, "build/config/"+target+".args", err.Error())
	}
	return nil
}

// merge copies src into dst: maps merge key by key, anything else replaces.
func merge(dst, src map[string]any) {
	for k, v := range src {
		if sm, ok := v.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				merge(dm, sm)
				continue
			}
		}
		dst[k] = v
	}
}

// substitute replaces ${VERSION} in every string value.
func substitute(m map[string]any, version string) {
	for k, v := range m {
		switch x := v.(type) {
		case string:
			m[k] = strings.ReplaceAll(x, "${VERSION}", version)
		case map[string]any:
			substitute(x, version)
		}
	}
}

// keyValues renders a map as sorted k=v pairs joined by commas.
func keyValues(v any) string {
	m, ok := v.(map[string]any)
	if !ok || len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(pairs, ",")
}
