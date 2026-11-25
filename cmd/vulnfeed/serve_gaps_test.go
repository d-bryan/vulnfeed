package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Spec service-cli, "Serve starts the API": default listen address. The
// injected listen function records the address serve asks for, so the test
// never binds the real port 8080.
func TestServeBindsResolvedDefault(t *testing.T) {
	t.Setenv("VULNFEED_SERVER_LISTEN", "") // viper ignores an empty value
	var got string
	saved := listen
	listen = func(_ context.Context, network, address string) (net.Listener, error) {
		got = network + " " + address
		return nil, errors.New("test: not binding")
	}
	t.Cleanup(func() { listen = saved })

	if code, _, _ := runCLI(t, "serve"); code != 1 {
		t.Fatalf("exit code = %d, want 1 from the refused bind", code)
	}
	if got != "tcp 127.0.0.1:8080" {
		t.Errorf("serve asked to listen on %q, want tcp 127.0.0.1:8080", got)
	}
}

// Spec service-cli, "Serve starts the API": graceful shutdown on a real
// SIGTERM to the built binary.
func TestServeSIGTERMExitsZero(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "vulnfeed")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".") //nolint:gosec // G204: bin is a path in t.TempDir()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	cmd := exec.Command(bin, "serve") //nolint:gosec // G204: the binary this test just built
	cmd.Env = append(os.Environ(),
		"VULNFEED_SERVER_LISTEN="+addr,
		"VULNFEED_DATABASE_SERVE_DSN=postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed?connect_timeout=1",
	)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}

	up := false
	for range 50 {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/healthz", nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
			up = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !up {
		_ = cmd.Process.Kill()
		t.Fatalf("serve never answered on %s; stderr:\n%s", addr, stderr.String())
	}

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve exited with %v after SIGTERM, want exit 0; stderr:\n%s", err, stderr.String())
		}
	case <-time.After(shutdownTimeout + 2*time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("serve did not exit after SIGTERM")
	}
}

// Spec service-config, "Config file location": missing file named on the
// command line, through the CLI.
func TestServeMissingConfigFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.yaml")
	code, _, stderr := runCLI(t, "serve", "--config", missing)
	if code != 2 || !strings.Contains(stderr, missing) {
		t.Fatalf("exit code = %d, want 2 naming %s; stderr:\n%s", code, missing, stderr)
	}
}
