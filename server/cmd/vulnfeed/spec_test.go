package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

var specFiles = []string{"openapi.yaml", "openapi-3.0.yaml"}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // test reads its own temp files
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Spec service-cli, "Spec writes the contract without a database": default output directory.
func TestSpecDefaultOut(t *testing.T) {
	t.Chdir(t.TempDir())
	if code, _, stderr := runCLI(t, "spec"); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		if _, err := os.Stat(filepath.Join("api", f)); err != nil {
			t.Errorf("api/%s not written: %v", f, err)
		}
	}
}

// Spec service-cli: custom output directory, created if needed.
func TestSpecCustomOut(t *testing.T) {
	out := filepath.Join(t.TempDir(), "a", "b")
	if code, _, stderr := runCLI(t, "spec", "--out", out); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("%s not written: %v", f, err)
		}
	}
}

// Spec service-cli, "Exit codes": runtime failure.
func TestSpecUnwritableOut(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCLI(t, "spec", "--out", filepath.Join(blocker, "sub"))
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	lines := decodeLogLines(t, bytes.NewBufferString(stderr))
	if len(lines) == 0 || lines[len(lines)-1]["level"] != "ERROR" || lines[len(lines)-1]["error"] == nil {
		t.Errorf("want a JSON ERROR line with an error key; stderr:\n%s", stderr)
	}
}

var (
	pathLine = regexp.MustCompile(`(?m)^  (/\S*):$`)
	opIDLine = regexp.MustCompile(`(?m)^\s+operationId: (\S+)$`)
)

func matches(re *regexp.Regexp, b []byte) []string {
	var out []string
	for _, m := range re.FindAllSubmatch(b, -1) {
		out = append(out, string(m[1]))
	}
	slices.Sort(out)
	return out
}

// Spec api-contract, "Two spec versions from one API".
func TestSpecVersions(t *testing.T) {
	out := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", out); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	v31 := readFile(t, filepath.Join(out, "openapi.yaml"))
	v30 := readFile(t, filepath.Join(out, "openapi-3.0.yaml"))
	if !regexp.MustCompile(`(?m)^openapi: 3\.1\.0$`).Match(v31) {
		t.Error("openapi.yaml does not declare openapi: 3.1.0")
	}
	if !regexp.MustCompile(`(?m)^openapi: 3\.0\.3$`).Match(v30) {
		t.Error("openapi-3.0.yaml does not declare openapi: 3.0.3")
	}
	p31, p30 := matches(pathLine, v31), matches(pathLine, v30)
	if len(p31) == 0 || !slices.Equal(p31, p30) {
		t.Errorf("paths differ: 3.1 %v, 3.0.3 %v", p31, p30)
	}
	o31, o30 := matches(opIDLine, v31), matches(opIDLine, v30)
	if len(o31) == 0 || !slices.Equal(o31, o30) {
		t.Errorf("operation IDs differ: 3.1 %v, 3.0.3 %v", o31, o30)
	}
}

// Spec service-config, "Spec ignores configuration".
func TestSpecIgnoresConfig(t *testing.T) {
	plain := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", plain); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}

	cfgFile := filepath.Join(t.TempDir(), "vulnfeed.yaml")
	if err := os.WriteFile(cfgFile, []byte("server:\n  listen: 127.0.0.1:9191\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_SERVER_LISTEN", "0.0.0.0:9999")
	t.Setenv("VULNFEED_SERVER_ALLOWED_HOSTS", "vulnfeed.lan") // spec service-config, "Spec ignores it"
	configured := t.TempDir()
	if code, _, stderr := runCLI(t, "--config", cfgFile, "spec", "--out", configured); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}

	for _, f := range specFiles {
		if !bytes.Equal(readFile(t, filepath.Join(plain, f)), readFile(t, filepath.Join(configured, f))) {
			t.Errorf("%s differs when configuration is set", f)
		}
	}
}

// Spec cve-source, "Disabled CVE feeds look empty": scenario "Contract
// unchanged" (TEST-014). Disabling a feed changes neither spec file, and
// both carry the CVE operations.
func TestSpecIgnoresCveConfig(t *testing.T) {
	plain := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", plain); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	t.Setenv("VULNFEED_SOURCES_CVE_CISCO", "false")
	t.Setenv("VULNFEED_SOURCES_CVE_JVN", "true")
	configured := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", configured); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		got := readFile(t, filepath.Join(configured, f))
		if !bytes.Equal(readFile(t, filepath.Join(plain, f)), got) {
			t.Errorf("%s differs when a CVE feed is disabled", f)
		}
		for _, op := range []string{"getCve", "getCvesBatch"} {
			if !bytes.Contains(got, []byte(op)) {
				t.Errorf("%s has no %s operation", f, op)
			}
		}
	}
}

// Spec cpe-source, "Disabled CPE feeds look empty": scenario "Contract
// unchanged" (TEST-014). The CPE switches change neither spec file, and
// both carry the CPE operations.
func TestSpecIgnoresCpeConfig(t *testing.T) {
	plain := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", plain); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	t.Setenv("VULNFEED_SOURCES_CPE_VULS", "false")
	t.Setenv("VULNFEED_SOURCES_CPE_JVN", "true")
	configured := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", configured); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		got := readFile(t, filepath.Join(configured, f))
		if !bytes.Equal(readFile(t, filepath.Join(plain, f)), got) {
			t.Errorf("%s differs when the CPE feeds change", f)
		}
		for _, op := range []string{"listCpeVendorProducts", "listCpes", "searchCpes"} {
			if !bytes.Contains(got, []byte(op)) {
				t.Errorf("%s has no %s operation", f, op)
			}
		}
	}
}

// Spec msrc-source, "Disabled MSRC source looks empty": scenario "Contract
// unchanged" (TEST-014). The sources.msrc settings change neither spec
// file, and both carry the MSRC operations.
func TestSpecIgnoresMsrcConfig(t *testing.T) {
	plain := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", plain); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	t.Setenv("VULNFEED_SOURCES_MSRC_ENABLED", "false")
	t.Setenv("VULNFEED_SOURCES_MSRC_REF", "eaf98924d2a791efbf172a16fdf88bf20919e413")
	configured := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", configured); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		got := readFile(t, filepath.Join(configured, f))
		if !bytes.Equal(readFile(t, filepath.Join(plain, f)), got) {
			t.Errorf("%s differs when the MSRC source is disabled", f)
		}
		for _, op := range []string{"getMsrcVulnerability", "getKbSupersedence"} {
			if !bytes.Contains(got, []byte(op)) {
				t.Errorf("%s has no %s operation", f, op)
			}
		}
	}
}

// Spec oval-source, "Only configured releases are served": scenario
// "Contract does not depend on configuration" (TEST-014, OVAL case). Other
// sources.oval release lists change neither spec file, and both carry the
// OVAL operations.
func TestSpecIgnoresOvalConfig(t *testing.T) {
	plain := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", plain); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	cfgFile := filepath.Join(t.TempDir(), "vulnfeed.yaml")
	if err := os.WriteFile(cfgFile, []byte("sources:\n  oval:\n    debian: [\"11\"]\n    fedora: []\n    suse:\n      opensuse-leap: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VULNFEED_SOURCES_OVAL_UBUNTU", "20.04")
	configured := t.TempDir()
	if code, _, stderr := runCLI(t, "--config", cfgFile, "spec", "--out", configured); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	for _, f := range specFiles {
		got := readFile(t, filepath.Join(configured, f))
		if !bytes.Equal(readFile(t, filepath.Join(plain, f)), got) {
			t.Errorf("%s differs when sources.oval changes", f)
		}
		for _, op := range []string{"listOvalByPackage", "listOvalByCve", "listOvalAdvisories"} {
			if !bytes.Contains(got, []byte(op)) {
				t.Errorf("%s has no %s operation", f, op)
			}
		}
	}
}

// Spec api-contract, "Served spec equals the committed spec".
func TestServedSpecEqualsWritten(t *testing.T) {
	out := t.TempDir()
	if code, _, stderr := runCLI(t, "spec", "--out", out); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}

	a, err := api.New(modules(moduleDeps{})...)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Handler())
	defer srv.Close()

	for path, file := range map[string]string{"/openapi.yaml": "openapi.yaml", "/openapi-3.0.yaml": "openapi-3.0.yaml"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		served, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d", path, resp.StatusCode)
		}
		if !bytes.Equal(served, readFile(t, filepath.Join(out, file))) {
			t.Errorf("GET %s differs from the written %s", path, file)
		}
	}
}
