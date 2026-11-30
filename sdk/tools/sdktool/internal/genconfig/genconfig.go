// Package genconfig merges config/common.yaml, config/sdk-common.yaml and
// config/<prefix>-<target>.yaml into the generator's -c file and CLI arguments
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

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
)

const sub = "render-config"

// SDKs are the five SDK targets (SPEC-002 section 4.1).
var SDKs = []string{"typescript-fetch", "typescript-angular", "go", "java", "python"}

// layers returns the config files for a target, lowest precedence first.
func layers(target string) []string {
	return []string{"config/common.yaml", "config/sdk-common.yaml", "config/sdk-" + target + ".yaml"}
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

	generator, _ := merged["generator"].(string)
	if generator == "" {
		return nil, nil, cli.Fail(sub, layers(target)[2], "has no generator")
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
