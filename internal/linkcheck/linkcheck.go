// Package linkcheck holds ModuleDir, the test helper the source modules use
// to read the pinned upstream source from the module cache (the HTTP-path
// and port tests). Its linkname signature check went with the last module
// that linked upstream code (owned-sqlite-storage phase 4). It imports only
// the standard library, no upstream package and no source module.
package linkcheck

import (
	"encoding/json"
	"os/exec"
	"testing"
)

// ModuleDir returns the directory of module, as go.mod pins it, in the
// module cache. It fails the test when the module is not downloaded.
func ModuleDir(t testing.TB, module string) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-json", module).Output() //nolint:gosec // G204: the go command on a module path a test names
	if err != nil {
		t.Fatalf("go list -m %s: %v", module, err)
	}
	var m struct{ Dir string }
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if m.Dir == "" {
		t.Fatalf("go list -m %s gave no directory; run go mod download", module)
	}
	return m.Dir
}
