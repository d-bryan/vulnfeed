package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"

	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
	cveconfig "github.com/vulsio/go-cve-dictionary/config"
	ovalconfig "github.com/vulsio/goval-dictionary/config"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

const settingsHelperEnv = "VULNFEED_TEST_SETTINGS_HELPER"

// goTransport is http.DefaultTransport as Go provides it, read when the
// test binary starts, before any command runs.
var goTransport = http.DefaultTransport

// TestServeSettingsHelper is not a test on its own: the global viper
// instance is process-wide and other tests here run ingest, so
// TestServeLeavesUpstreamSettingsUnset runs this in a fresh process. It
// starts spec, builds serve's handler, and prints the upstream settings.
func TestServeSettingsHelper(t *testing.T) {
	if os.Getenv(settingsHelperEnv) == "" {
		t.Skip("helper process only")
	}
	gitBefore = gitVars()
	if code := run(t.Context(), []string{"spec", "--out", t.TempDir()}, io.Discard, io.Discard); code != 0 {
		t.Fatalf("spec exit %d", code)
	}
	printRevision("spec")
	printTransport("spec")
	printGitEnv("spec")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	_, closeAll, err := newServeHandler(cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	closeAll()
	printRevision("serve")
	printTransport("serve")
	printGitEnv("serve")
	b, _ := json.Marshal(ingest.UpstreamSettings())
	_, _ = os.Stdout.WriteString("SETTINGS " + string(b) + "\n")
}

// printRevision reports each upstream's config.Revision, which only ingest
// may set, after the named command: go-cve's, go-cpe's, then goval's.
func printRevision(after string) {
	b, _ := json.Marshal([]string{cveconfig.Revision, cpeconfig.Revision, ovalconfig.Revision})
	_, _ = os.Stdout.WriteString("REVISION " + after + " " + string(b) + "\n")
}

// gitBefore holds the git variables ingest sets, as the helper process
// found them before any command ran.
var gitBefore map[string]*string

// gitVars returns each git variable ingest sets, nil when unset.
func gitVars() map[string]*string {
	out := map[string]*string{}
	for _, kv := range ingest.GitEnv() {
		name, _, _ := strings.Cut(kv, "=")
		if v, ok := os.LookupEnv(name); ok {
			out[name] = &v
		} else {
			out[name] = nil
		}
	}
	return out
}

// printGitEnv reports whether the git variables are as the helper found
// them after the named command; only ingest may set them.
func printGitEnv(after string) {
	same := len(gitBefore) > 0
	for name, v := range gitVars() {
		b := gitBefore[name]
		same = same && (v == nil) == (b == nil) && (v == nil || *v == *b)
	}
	_, _ = fmt.Fprintf(os.Stdout, "GITENV %s %t\n", after, same)
}

// printTransport reports whether http.DefaultTransport is still Go's own
// after the named command; only ingest may replace it.
func printTransport(after string) {
	_, _ = fmt.Fprintf(os.Stdout, "TRANSPORT %s %t\n", after, http.DefaultTransport == goTransport)
}

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// scenario "Serve leaves them unset" (and spec, too); "The default HTTP
// transport is set by ingest only": scenario "Serve leaves the transport
// alone"; "Git runs without system, global or artifact hooks": scenario
// "Serve leaves git settings unset"; and "Source upstream
// settings are set by ingest only": scenarios "Serve leaves them unset" and
// "Spec leaves them unset", for go-cve's, go-cpe's and goval's
// config.Revision.
func TestServeLeavesUpstreamSettingsUnset(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestServeSettingsHelper$", "-test.v") //nolint:gosec // re-runs this test binary
	cmd.Env = append(os.Environ(), settingsHelperEnv+"=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("helper: %v\n%s", err, out)
	}
	revisions := map[string]bool{}
	transports := map[string]bool{}
	gitEnvs := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(sc.Text(), "GITENV "); ok {
			after, same, _ := strings.Cut(rest, " ")
			gitEnvs[after] = true
			if same != "true" {
				t.Errorf("the git variables ingest sets changed after %s", after)
			}
			continue
		}
		if rest, ok := strings.CutPrefix(sc.Text(), "TRANSPORT "); ok {
			after, same, _ := strings.Cut(rest, " ")
			transports[after] = true
			if same != "true" {
				t.Errorf("http.DefaultTransport is not Go's own after %s", after)
			}
			continue
		}
		if rest, ok := strings.CutPrefix(sc.Text(), "REVISION "); ok {
			after, value, _ := strings.Cut(rest, " ")
			revisions[after] = true
			if value != `["","",""]` {
				t.Errorf("go-cve, go-cpe and goval config.Revision = %s after %s, want all empty", value, after)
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
			if !transports[after] {
				t.Errorf("helper did not report the default transport after %s", after)
			}
			if !gitEnvs[after] {
				t.Errorf("helper did not report the git variables after %s", after)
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
