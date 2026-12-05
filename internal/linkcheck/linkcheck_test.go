package linkcheck

import (
	"os"
	"path/filepath"
	"testing"
)

// ModuleDir must name a directory that holds the module's go.mod, read from
// the module cache at the version go.mod pins.
func TestModuleDir(t *testing.T) {
	dir := ModuleDir(t, "github.com/vulsio/go-cve-dictionary")
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		t.Errorf("ModuleDir = %s: %v", dir, err)
	}
}
