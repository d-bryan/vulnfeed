package fixtures

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func paths(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Path())
	}
	return out
}

func settingsFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadSettingsOfTheFixtureFile(t *testing.T) {
	c, err := ReadSettings(filepath.Join("..", "..", "..", "..", Settings))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cve/nvd", "cve/paloalto", "cpe/nvd", "oval/debian-12", "msrc/msrc"}
	if got := paths(c.Items); !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
	if len(c.MSRCRef) != 40 {
		t.Errorf("MSRCRef = %q, want the pinned commit SHA", c.MSRCRef)
	}
}

func TestReadSettingsSuseSubFamilies(t *testing.T) {
	c, err := ReadSettings(settingsFile(t, `sources:
  oval:
    debian: []
    suse:
      suse-enterprise-server: ["15", "12"]
      opensuse-leap: ["16.0"]
`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"oval/suse-enterprise-server-15", "oval/suse-enterprise-server-12", "oval/opensuse-leap-16.0"}
	if got := paths(c.Items); !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
}

func TestReadSettingsMsrcDisabled(t *testing.T) {
	c, err := ReadSettings(settingsFile(t, `sources:
  cve:
    nvd: true
    mitre: false
  msrc:
    enabled: false
    ref: be0cda9a1595f6a83bfaa57ca6efa47dbc52a506
`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := paths(c.Items), []string{"cve/nvd"}; !slices.Equal(got, want) {
		t.Errorf("items = %v, want %v", got, want)
	}
}

func TestReadSettingsRejectsAScalarOvalFamily(t *testing.T) {
	if _, err := ReadSettings(settingsFile(t, "sources:\n  oval:\n    debian: \"12\"\n")); err == nil {
		t.Fatal("ReadSettings accepted a scalar OVAL family")
	}
}
