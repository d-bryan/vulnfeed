package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	cveconfig "github.com/vulsio/go-cve-dictionary/config"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

const settingsHelperEnv = "VULNFEED_TEST_SETTINGS_HELPER"

// TestServeSettingsHelper is not a test on its own: the global viper
// instance is process-wide and other tests here run ingest, so
// TestServeLeavesUpstreamSettingsUnset runs this in a fresh process. It
// starts spec, builds serve's handler, and prints the upstream settings.
func TestServeSettingsHelper(t *testing.T) {
	if os.Getenv(settingsHelperEnv) == "" {
		t.Skip("helper process only")
	}
	if code := run(t.Context(), []string{"spec", "--out", t.TempDir()}, io.Discard, io.Discard); code != 0 {
		t.Fatalf("spec exit %d", code)
	}
	printRevision("spec")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	_, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	closeDB()
	printRevision("serve")
	b, _ := json.Marshal(ingest.UpstreamSettings())
	_, _ = os.Stdout.WriteString("SETTINGS " + string(b) + "\n")
}

// printRevision reports go-cve's config.Revision, which only ingest may set,
// after the named command.
func printRevision(after string) {
	b, _ := json.Marshal(cveconfig.Revision)
	_, _ = os.Stdout.WriteString("REVISION " + after + " " + string(b) + "\n")
}

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// scenario "Serve leaves them unset" (and spec, too); and "Source upstream
// settings are set by ingest only": scenarios "Serve leaves them unset" and
// "Spec leaves them unset", for go-cve's config.Revision.
func TestServeLeavesUpstreamSettingsUnset(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestServeSettingsHelper$", "-test.v") //nolint:gosec // re-runs this test binary
	cmd.Env = append(os.Environ(), settingsHelperEnv+"=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	revisions := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(sc.Text(), "REVISION "); ok {
			after, value, _ := strings.Cut(rest, " ")
			revisions[after] = true
			if value != `""` {
				t.Errorf("go-cve config.Revision = %s after %s, want empty", value, after)
			}
			continue
		}
		line, ok := strings.CutPrefix(sc.Text(), "SETTINGS ")
		if !ok {
			continue
		}
		for _, after := range []string{"spec", "serve"} {
			if !revisions[after] {
				t.Errorf("helper did not report config.Revision after %s", after)
			}
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 {
			t.Fatal("no settings reported")
		}
		for k, v := range got {
			if v != nil {
				t.Errorf("%s = %v after serve and spec, want unset", k, v)
			}
		}
		return
	}
	t.Fatalf("helper printed no settings:\n%s", out)
}
