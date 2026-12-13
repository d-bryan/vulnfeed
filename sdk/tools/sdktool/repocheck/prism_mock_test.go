//go:build prism

package repocheck

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The tests in this file run the real test/prism/with-mock.sh, which needs Node
// and pnpm, so they carry the build tag prism and make test-contract runs them
// first (capability contract-testing; fix-drift-review-medium-tests design D3).

const mockAddr = "127.0.0.1:4010"

func withMock(t *testing.T, args ...string) (int, string) {
	t.Helper()
	if conn, err := net.DialTimeout("tcp", mockAddr, time.Second); err == nil {
		_ = conn.Close()
		t.Fatalf("something already listens on %s; stop it first", mockAddr)
	}
	cmd := exec.Command(filepath.Join(root(), "test", "prism", "with-mock.sh"), args...)
	cmd.Dir = root()
	out, err := cmd.CombinedOutput()
	code := cmd.ProcessState.ExitCode()
	if err != nil && code < 0 {
		t.Fatalf("with-mock.sh: %v", err)
	}
	return code, string(out)
}

// mockStopped fails the test when the mock still accepts connections.
func mockStopped(t *testing.T) {
	t.Helper()
	if conn, err := net.DialTimeout("tcp", mockAddr, time.Second); err == nil {
		_ = conn.Close()
		t.Fatalf("the mock still listens on %s after with-mock.sh returned", mockAddr)
	}
}

// Scenarios: Passing run; Mock serves the 3.1 file
func TestMockStopsAfterAPassingRun(t *testing.T) {
	code, out := withMock(t, "true")
	if code != 0 {
		t.Fatalf("with-mock.sh true: exit %d\n%s", code, out)
	}
	mockStopped(t)
	log, err := os.ReadFile(filepath.Join(root(), "build", "prism.log"))
	if err != nil {
		t.Fatal(err)
	}
	if first, _, _ := strings.Cut(string(log), "\n"); !strings.Contains(first, "spec/upstream/openapi.yaml") {
		t.Fatalf("build/prism.log starts %q; the mock must serve spec/upstream/openapi.yaml", first)
	}
}

// Scenario: Failing run
func TestMockStopsAfterAFailingRun(t *testing.T) {
	code, out := withMock(t, "false")
	if code != 1 {
		t.Fatalf("with-mock.sh false: exit %d, want 1\n%s", code, out)
	}
	mockStopped(t)
}

// Scenario: Required parameter not sent
func TestMockRejectsARequestThatBreaksTheContract(t *testing.T) {
	probe := `printf '%s %s' "$(curl -s -o /dev/null -w '%{http_code}' 'http://127.0.0.1:4010/v1/cpes/search')" "$(curl -s -o /dev/null -w '%{http_code}' 'http://127.0.0.1:4010/v1/cpes/search?title=Go')"`
	code, out := withMock(t, "sh", "-c", probe)
	if code != 0 {
		t.Fatalf("with-mock.sh: exit %d\n%s", code, out)
	}
	fields := strings.Fields(out)
	if len(fields) < 2 {
		t.Fatalf("probe printed %q", out)
	}
	without, with := fields[len(fields)-2], fields[len(fields)-1]
	if !strings.HasPrefix(without, "4") {
		t.Errorf("searchCpes without title answered %s, want a 4xx rejection", without)
	}
	if with != "200" {
		t.Errorf("searchCpes with title answered %s, want 200", with)
	}
	mockStopped(t)
}
