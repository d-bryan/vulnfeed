package config

import (
	"os"
	"reflect"
	"regexp"
	"testing"
)

// Spec local-deployment, "Compose reads settings from a mounted config
// file": scenario "Default file" (add-cpe-module design D13). The committed
// deploy/config.yaml, which compose mounts when VULNFEED_CONFIG_FILE is not
// set, changes no setting.
func TestLoadComposeConfigFile(t *testing.T) {
	clearCVEEnv(t)
	clearCPEEnv(t)
	clearOVALEnv(t)
	defaults, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load("../../deploy/config.yaml")
	if err != nil {
		t.Fatalf("load deploy/config.yaml: %v", err)
	}
	if !reflect.DeepEqual(got, defaults) {
		t.Errorf("deploy/config.yaml changes settings:\n got %+v\nwant %+v", got, defaults)
	}
}

// The commented sources.oval block in deploy/config.yaml shows the real
// defaults: uncommented, it loads and gives the same release lists
// (add-oval-module design D12).
func TestComposeConfigFileOVALBlock(t *testing.T) {
	clearOVALEnv(t)
	b, err := os.ReadFile("../../deploy/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// Uncomment the settings, from "#sources:" on: each line loses its first
	// '#', and prose comments inside the block ("#    # ...") keep one.
	i := regexp.MustCompile(`(?m)^#sources:`).FindIndex(b)
	if i == nil {
		t.Fatal("deploy/config.yaml has no #sources: block")
	}
	body := regexp.MustCompile(`(?m)^#`).ReplaceAll(b[i[0]:], nil)
	defaults, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load(writeFile(t, string(body)))
	if err != nil {
		t.Fatalf("load uncommented deploy/config.yaml: %v", err)
	}
	want := defaults.Sources.OVAL
	want.StaleAfter = got.Sources.OVAL.StaleAfter
	if !reflect.DeepEqual(got.Sources.OVAL, want) {
		t.Errorf("uncommented sources.oval = %+v, want the defaults %+v", got.Sources.OVAL, want)
	}
}
