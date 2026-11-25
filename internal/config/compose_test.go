package config

import (
	"reflect"
	"testing"
)

// Spec local-deployment, "Compose reads settings from a mounted config
// file": scenario "Default file" (add-cpe-module design D13). The committed
// deploy/config.yaml, which compose mounts when VULNFEED_CONFIG_FILE is not
// set, changes no setting.
func TestLoadComposeConfigFile(t *testing.T) {
	clearCVEEnv(t)
	clearCPEEnv(t)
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
