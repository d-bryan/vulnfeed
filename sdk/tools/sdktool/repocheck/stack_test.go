package repocheck

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// The tests in this file run the real test/stack.sh with a fake container engine
// and two stand-in API servers, so the integration stack's control flow is checked
// without containers (capability integration-testing; fix-drift-review-medium-tests
// design D1).

// fakeEngine records every call with the serve image it saw, marks up and down,
// and prints one line for logs.
const fakeEngine = `#!/bin/sh
echo "$* | image=$VULNFEED_SERVE_IMAGE" >>"$FAKE_DIR/calls"
case " $* " in
*" up "*) touch "$FAKE_DIR/up" ;;
*" logs "*) echo "fake service log" ;;
*" down "*) touch "$FAKE_DIR/down" ;;
esac
exit 0
`

// stackCommand records the URLs it was given and the partial API's readiness at
// the moment it starts, then exits with $1.
const stackCommand = `printf '%s %s %s\n' "$VULNFEED_URL" "$VULNFEED_PARTIAL_URL" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "$VULNFEED_PARTIAL_URL/readyz")" >"$FAKE_DIR/command"; exit "$1"`

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

// standIn serves /readyz on port once compose up has run: 503 for the first
// notReady probes (or always, when notReady < 0), then 200. It returns the number
// of 503 answers given.
func standIn(t *testing.T, dir string, port, notReady int) *atomic.Int64 {
	t.Helper()
	var probes, unready atomic.Int64
	srv := &http.Server{Addr: "127.0.0.1:" + strconv.Itoa(port), Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			http.NotFound(w, r)
			return
		}
		n := probes.Add(1)
		if notReady < 0 || n <= int64(notReady) {
			unready.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if _, err := os.Stat(filepath.Join(dir, "up")); err == nil {
				_ = srv.ListenAndServe()
				return
			}
		}
	}()
	t.Cleanup(func() {
		_ = srv.Close()
		<-done
	})
	return &unready
}

type stackRun struct {
	code           int
	stderr         string
	calls          string
	command        string // empty when the command never ran
	down           bool
	fullPort       int
	partialPort    int
	partialUnready int64
}

// runStack runs test/stack.sh around stackCommand with the given readiness of the
// two stand-ins, command exit code and extra environment.
func runStack(t *testing.T, fullNotReady, partialNotReady, exit int, env ...string) stackRun {
	t.Helper()
	dir := t.TempDir()
	engine := filepath.Join(dir, "engine")
	if err := os.WriteFile(engine, []byte(fakeEngine), 0o755); err != nil {
		t.Fatal(err)
	}
	r := stackRun{fullPort: freePort(t), partialPort: freePort(t)}
	standIn(t, dir, r.fullPort, fullNotReady)
	partial := standIn(t, dir, r.partialPort, partialNotReady)

	cmd := exec.Command(filepath.Join(root(), "test", "stack.sh"), "sh", "-c", stackCommand, "stack-command", strconv.Itoa(exit))
	cmd.Dir = root()
	cmd.Env = append(os.Environ(),
		"ENGINE="+engine,
		"FAKE_DIR="+dir,
		"VULNFEED_FULL_PORT="+strconv.Itoa(r.fullPort),
		"VULNFEED_PARTIAL_PORT="+strconv.Itoa(r.partialPort),
	)
	cmd.Env = append(cmd.Env, env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	r.code = cmd.ProcessState.ExitCode()
	if err != nil && r.code < 0 {
		t.Fatalf("test/stack.sh: %v", err)
	}
	r.stderr = stderr.String()
	calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
	r.calls = string(calls)
	command, _ := os.ReadFile(filepath.Join(dir, "command"))
	r.command = strings.TrimSpace(string(command))
	_, statErr := os.Stat(filepath.Join(dir, "down"))
	r.down = statErr == nil
	r.partialUnready = partial.Load()
	return r
}

// composeService is the part of a test/compose.yaml service the checks read.
type composeService struct {
	Image       string            `yaml:"image"`
	Ports       []string          `yaml:"ports"`
	Volumes     []string          `yaml:"volumes"`
	Environment map[string]string `yaml:"environment"`
	DependsOn   any               `yaml:"depends_on"`
}

func composeServices(t *testing.T) map[string]composeService {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root(), "test", "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Services map[string]composeService `yaml:"services"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("test/compose.yaml: %v", err)
	}
	for _, name := range []string{"api", "api-partial"} {
		if _, ok := doc.Services[name]; !ok {
			t.Fatalf("test/compose.yaml has no service %s", name)
		}
	}
	if len(doc.Services) != 2 {
		t.Fatalf("test/compose.yaml has %d services, want api and api-partial only (no database, ADR-0022)", len(doc.Services))
	}
	return doc.Services
}

// Scenarios: Port bindings; Moved ports (the defaults are 8080 and 8081)
func TestComposePublishesOnLoopbackOnly(t *testing.T) {
	services := composeServices(t)
	for name, s := range services {
		for _, p := range s.Ports {
			if !strings.HasPrefix(p, "127.0.0.1:") {
				t.Errorf("service %s publishes %q on an address other than 127.0.0.1", name, p)
			}
		}
	}
	for name, want := range map[string]string{
		"api":         "127.0.0.1:${VULNFEED_FULL_PORT:-8080}:8080",
		"api-partial": "127.0.0.1:${VULNFEED_PARTIAL_PORT:-8081}:8080",
	} {
		if got := services[name].Ports; len(got) != 1 || got[0] != want {
			t.Errorf("service %s ports = %v, want [%s]", name, got, want)
		}
	}
}

// Scenario: Stack from the local image (both API instances run the image stack.sh names)
func TestComposeRunsTheServeImageOfTheStackScript(t *testing.T) {
	services := composeServices(t)
	for _, name := range []string{"api", "api-partial"} {
		if !strings.HasPrefix(services[name].Image, "${VULNFEED_SERVE_IMAGE:?") {
			t.Errorf("service %s image = %q, want ${VULNFEED_SERVE_IMAGE...} set by test/stack.sh", name, services[name].Image)
		}
	}
}

// Scenario: Disabled OVAL family. The stack's wiring is checked here; the API
// behaviour it produces is the sdk-scenarios test "Every configured source is
// listed", run in all five SDKs by make test-integration.
func TestComposeSharesTheSettingsWithTheGenerator(t *testing.T) {
	services := composeServices(t)
	mount := "./fixtures/vulnfeed-config.yaml:/etc/vulnfeed/config.yaml:ro"
	for _, name := range []string{"api", "api-partial"} {
		if !slices.Contains(services[name].Volumes, mount) {
			t.Errorf("service %s does not mount the shared settings file (%s)", name, mount)
		}
	}
	settings, err := os.ReadFile(filepath.Join(root(), "test", "fixtures", "vulnfeed-config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^\s+ubuntu: \[\]$`).Match(settings) {
		t.Error("test/fixtures/vulnfeed-config.yaml does not disable the OVAL family ubuntu (ubuntu: [])")
	}
}

// Scenario: Partial data. The API behaviour is the sdk-scenarios test "Partial
// server reports OVAL never loaded", run in all five SDKs by make test-integration.
func TestComposeMountsTheDataDirectoriesReadOnly(t *testing.T) {
	services := composeServices(t)
	// Paths in a compose file are relative to the file, which is in test/.
	for name, dir := range map[string]string{"api": "../build/dataset/full", "api-partial": "../build/dataset/partial"} {
		s := services[name]
		mount := dir + ":/var/lib/vulnfeed:ro"
		if !slices.Contains(s.Volumes, mount) {
			t.Errorf("service %s volumes = %v, want %s", name, s.Volumes, mount)
		}
		if got := s.Environment["VULNFEED_STORAGE_DIR"]; got != "/var/lib/vulnfeed" {
			t.Errorf("service %s VULNFEED_STORAGE_DIR = %q, want /var/lib/vulnfeed", name, got)
		}
		for key := range s.Environment {
			if strings.HasPrefix(key, "VULNFEED_DATABASE_") {
				t.Errorf("service %s sets %s; v0.1.1 refuses database settings", name, key)
			}
		}
		if s.DependsOn != nil {
			t.Errorf("service %s depends on %v; the stack has no database", name, s.DependsOn)
		}
	}
}

// The stack script reads no database image (ADR-0022).
func TestStackScriptHasNoDatabase(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "test", "stack.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"POSTGRES", "PostgreSQL"} {
		if strings.Contains(string(b), banned) {
			t.Errorf("test/stack.sh mentions %s", banned)
		}
	}
	if _, err := os.Stat(filepath.Join(root(), "test", "postgres")); err == nil {
		t.Error("test/postgres still exists")
	}
}

// Scenarios: Healthy stack; Moved ports
func TestStackRunsTheCommandWhenBothInstancesAreReady(t *testing.T) {
	r := runStack(t, 0, 0, 0)
	if r.code != 0 || r.command == "" || !r.down {
		t.Fatalf("exit %d, command %q, down %v\nstderr:\n%s", r.code, r.command, r.down, r.stderr)
	}
	want := fmt.Sprintf("http://127.0.0.1:%d http://127.0.0.1:%d 200", r.fullPort, r.partialPort)
	if r.command != want {
		t.Fatalf("command saw %q, want %q", r.command, want)
	}
}

// Scenario: One instance still starting
func TestStackWaitsForThePartialInstance(t *testing.T) {
	r := runStack(t, 0, 2, 0)
	if r.code != 0 || !strings.HasSuffix(r.command, " 200") {
		t.Fatalf("exit %d, command %q\nstderr:\n%s", r.code, r.command, r.stderr)
	}
	if r.partialUnready < 2 {
		t.Fatalf("the partial stand-in answered 503 %d times before the command ran; want at least 2", r.partialUnready)
	}
}

// Scenario: Broken database connection
func TestStackTimesOutPrintsLogsAndStops(t *testing.T) {
	r := runStack(t, 0, -1, 0, "STACK_READY_WITHIN=2")
	if r.code != 1 {
		t.Fatalf("exit %d, want 1\nstderr:\n%s", r.code, r.stderr)
	}
	if r.command != "" {
		t.Fatalf("the command ran although the partial instance was never ready: %q", r.command)
	}
	for _, want := range []string{"not ready within 2 seconds", "fake service log"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.stderr)
		}
	}
	if !strings.Contains(r.calls, " logs ") || !r.down {
		t.Errorf("compose logs called: %v, compose down called: %v\ncalls:\n%s", strings.Contains(r.calls, " logs "), r.down, r.calls)
	}
}

// Scenario: Failing test
func TestStackStopsWhenTheCommandFails(t *testing.T) {
	r := runStack(t, 0, 0, 1)
	if r.code != 1 || r.command == "" || !r.down {
		t.Fatalf("exit %d (want 1), command %q, down %v\nstderr:\n%s", r.code, r.command, r.down, r.stderr)
	}
}

// Scenario: Stack from the local image
func TestStackStartsTheLocalServeImage(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  []string
		want string
	}{
		{"default", []string{"SERVER_IMAGE="}, "localhost/vulnfeed:local"},
		{"named", []string{"SERVER_IMAGE=localhost/vulnfeed:other"}, "localhost/vulnfeed:other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := runStack(t, 0, 0, 0, tc.env...)
			var up string
			for _, line := range strings.Split(r.calls, "\n") {
				if strings.Contains(" "+line+" ", " up ") {
					up = line
				}
			}
			if r.code != 0 || !strings.HasSuffix(up, "| image="+tc.want) {
				t.Fatalf("exit %d, compose up ran with %q, want image %s\nstderr:\n%s", r.code, up, tc.want, r.stderr)
			}
		})
	}
}

// Scenarios: Stack from the local image; Fresh build (make builds only the serve
// target of ../server/Dockerfile, regenerates the dataset from the server's
// cmd/synthdata, and test-integration does both before it starts the stack)
func TestMakeBuildsTheServerImageAndTheDataset(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(b)
	for target, want := range map[string][]string{
		"server-image": {"$(ENGINE) build --target serve -t $(SERVER_IMAGE) -f $(SERVER_DIR)/Dockerfile $(SERVER_DIR)"},
		"dataset": {
			"rm -rf build/dataset",
			"$(MISE) go -C $(SERVER_DIR) run ./cmd/synthdata --config $(CURDIR)/test/fixtures/vulnfeed-config.yaml --out $(CURDIR)/build/dataset",
		},
	} {
		if got := recipe(makefile, target); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s recipe = %q, want %q", target, got, want)
		}
	}
	for _, line := range []string{
		"\nSERVER_DIR := ../server\n",
		"\nSERVER_IMAGE ?= localhost/vulnfeed:local\n",
		"\ntest-integration: check-lang server-image dataset\n",
	} {
		if !strings.Contains(makefile, line) {
			t.Errorf("Makefile lacks %q", strings.TrimSpace(line))
		}
	}
	if stack := strings.Join(recipe(makefile, "test-integration"), "\n"); !strings.Contains(stack, "SERVER_IMAGE=$(SERVER_IMAGE) test/stack.sh") {
		t.Errorf("test-integration does not pass SERVER_IMAGE to test/stack.sh: %s", stack)
	}
}
