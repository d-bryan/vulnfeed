package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The tests in this file keep the template override register of SPEC-002
// section 4.8 complete and pinned (capability sdk-customization, "Template
// overrides are registered and pinned"). An override is a copy of a stock
// template, so it silently goes stale when the generator changes: a generator
// upgrade has to fail here until each override is copied again.

const registerSpec = "docs/specs/SPEC-002-generation-and-customization.md"

// overrideRow is one row of the register.
type overrideRow struct {
	template, copiedFrom string
}

// overrideRegister returns the rows of SPEC-002 section 4.8, keyed by template path.
func overrideRegister(t *testing.T) map[string]overrideRow {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(), registerSpec))
	if err != nil {
		t.Fatalf("%s: %v", registerSpec, err)
	}
	_, section, ok := strings.Cut(string(b), "\n### 4.8 ")
	if !ok {
		t.Fatalf("%s has no section 4.8", registerSpec)
	}
	if i := strings.Index(section, "\n## "); i >= 0 {
		section = section[:i]
	}
	rows := map[string]overrideRow{}
	for _, line := range strings.Split(section, "\n") {
		cells := strings.Split(line, "|")
		// | target | template | copied from | reason | requirement and tests |
		if len(cells) < 7 || !strings.HasPrefix(strings.TrimSpace(cells[2]), "`codegen/templates/") {
			continue
		}
		path := strings.Trim(strings.TrimSpace(cells[2]), "`")
		rows[path] = overrideRow{template: path, copiedFrom: strings.TrimSpace(cells[3])}
	}
	return rows
}

// pinnedGenerator returns the openapi-generator version of tools/versions.env.
func pinnedGenerator(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(), "tools/versions.env"))
	if err != nil {
		t.Fatalf("tools/versions.env: %v", err)
	}
	image := envFile(b)["OPENAPI_GENERATOR_IMAGE"]
	_, tag, ok := strings.Cut(image, ":v")
	if !ok || tag == "" {
		t.Fatalf("tools/versions.env: OPENAPI_GENERATOR_IMAGE %q has no :v<version> tag", image)
	}
	return tag
}

// templateConfig is the part of a codegen/config/*.yaml file that names templates.
type templateConfig struct {
	TemplateDir string               `yaml:"templateDir"`
	Files       map[string]yaml.Node `yaml:"files"`
}

// overrideTemplates returns each template under a configured templateDir that
// its config does not list under files, so that it replaces a stock template.
func overrideTemplates(t *testing.T) []string {
	t.Helper()
	configs, err := filepath.Glob(filepath.Join(root(), "codegen", "config", "*.yaml"))
	if err != nil || len(configs) == 0 {
		t.Fatalf("codegen/config/*.yaml: none found (%v)", err)
	}
	var out []string
	for _, path := range configs {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		var c templateConfig
		if err := yaml.Unmarshal(b, &c); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if c.TemplateDir == "" {
			continue
		}
		templates, err := filepath.Glob(filepath.Join(root(), c.TemplateDir, "*.mustache"))
		if err != nil {
			t.Fatalf("%s: %v", c.TemplateDir, err)
		}
		for _, tpl := range templates {
			if _, supporting := c.Files[filepath.Base(tpl)]; !supporting {
				out = append(out, filepath.ToSlash(filepath.Join(c.TemplateDir, filepath.Base(tpl))))
			}
		}
	}
	return out
}

// Scenario: Unregistered override
func TestEveryTemplateOverrideIsRegistered(t *testing.T) {
	rows := overrideRegister(t)
	for _, tpl := range overrideTemplates(t) {
		if _, ok := rows[tpl]; !ok {
			t.Errorf("%s replaces a stock template but has no row in the register of %s section 4.8", tpl, registerSpec)
		}
	}
	for path := range rows {
		if _, err := os.Stat(filepath.Join(root(), path)); err != nil {
			t.Errorf("%s section 4.8 registers %s, which does not exist", registerSpec, path)
		}
	}
}

var copiedFromVersion = regexp.MustCompile(`openapi-generator (\d+\.\d+\.\d+)`)

// Scenario: Generator upgrade
func TestTemplateOverridesMatchThePinnedGenerator(t *testing.T) {
	want := pinnedGenerator(t)
	rows := overrideRegister(t)
	if len(rows) == 0 {
		t.Fatalf("%s section 4.8 has no register row", registerSpec)
	}
	for _, row := range rows {
		m := copiedFromVersion.FindStringSubmatch(row.copiedFrom)
		switch {
		case m == nil:
			t.Errorf("%s: the register row names no \"openapi-generator <version>\" it was copied from", row.template)
		case m[1] != want:
			t.Errorf("%s was copied from openapi-generator %s, but tools/versions.env pins %s: copy the stock template again and update its register row", row.template, m[1], want)
		}
	}
}
