package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/docscheck"
)

func TestUnknownSubcommandIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"nope"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "usage: sdktool") {
		t.Fatalf("stderr = %q, want a usage line", errOut.String())
	}
}

func TestNoSubcommandIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestWorkflowLintIsDispatched(t *testing.T) {
	var out, errOut bytes.Buffer
	// An empty directory: no workflow, and no SDK workflow required.
	code := run([]string{"workflow-lint", "-dir", t.TempDir(), "-readonly", ""}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr %q", code, errOut.String())
	}
}

// Scenario (repo-tooling): Missing input file
func TestLockVerifyNamesAMissingLock(t *testing.T) {
	t.Chdir(t.TempDir())
	var out, errOut bytes.Buffer
	code := run([]string{"lock", "verify"}, &out, &errOut)
	if code != 1 || errOut.String() != "sdktool lock verify: spec/spec.lock: file is missing\n" {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
}

func TestLockSourceWithoutALockPasses(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CI", "true")
	var out, errOut bytes.Buffer
	if code := run([]string{"lock", "source"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
}

// Scenario (api-docs): Dangling AsciiDoc cross-reference
func TestDocsCheckReportsADanglingAsciiDocLink(t *testing.T) {
	dir := t.TempDir()
	htmlRef := filepath.Join(dir, "index.html")
	rendered := filepath.Join(dir, "asciidoc.html")
	sections := ""
	for _, title := range docscheck.SectionTitles {
		sections += "<h2>" + title + "</h2>"
	}
	if err := os.WriteFile(htmlRef, []byte(`<a href="#top">top</a><h1 id="top">Top</h1>`), 0o644); err != nil {
		t.Fatal(err)
	}
	page := sections + `<a href="#ErrorModel">ErrorModel</a><h3 id="ErrorModel">ErrorModel</h3>List of <a href="#string">[string]</a>`
	if err := os.WriteFile(rendered, []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"docs-check", "--html", htmlRef, "--rendered", rendered}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	if want := `link "#string" has no element with id or name "string"`; !strings.Contains(out.String(), want) {
		t.Errorf("stdout = %q, want %q", out.String(), want)
	}
	if want := "sdktool docs-check: " + rendered + ": 1 dangling internal link(s)\n"; errOut.String() != want {
		t.Errorf("stderr = %q, want %q", errOut.String(), want)
	}
}

// Scenarios (ci-pipeline): Feature branch targets master; Dependabot branch
// targets master; Branch without the feature prefix targets master; Master as
// the source of a pull request; No pull request to judge
func TestBranchCheckAllowsOnlyFeatureAndDependabotBranchesIntoMaster(t *testing.T) {
	var out, errOut bytes.Buffer
	for _, tc := range []struct{ head, want string }{
		{"add-feature", "sdktool branch-check: add-feature -> master: only feature/<name> and dependabot/... branches merge into master (ADR-0023)\n"},
		{"master", "sdktool branch-check: master -> master: master is never the source of a pull request (ADR-0023)\n"},
	} {
		out.Reset()
		errOut.Reset()
		code := run([]string{"branch-check", "--base", "master", "--head", tc.head}, &out, &errOut)
		if code != 1 || errOut.String() != tc.want {
			t.Fatalf("head %s: exit %d, stderr %q, want exit 1 and %q", tc.head, code, errOut.String(), tc.want)
		}
	}
	for _, args := range [][]string{
		{"branch-check", "--base", "master", "--head", "feature/add-feature"},
		{"branch-check", "--base", "master", "--head", "dependabot/github_actions/actions/checkout-7.0.2"},
		{"branch-check", "--base", "", "--head", ""},
	} {
		out.Reset()
		errOut.Reset()
		if code := run(args, &out, &errOut); code != 0 || errOut.Len() != 0 || out.Len() != 0 {
			t.Fatalf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errOut.String())
		}
	}
	errOut.Reset()
	if code := run([]string{"branch-check", "--base", "master"}, &out, &errOut); code != 2 || !strings.HasPrefix(errOut.String(), "sdktool branch-check: usage:") {
		t.Fatalf("missing --head: exit %d, stderr %q", code, errOut.String())
	}
}

// Scenario (repo-tooling): Digest of one platform's manifest
func TestImageCheckNamesASinglePlatformPin(t *testing.T) {
	const manifest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/openapitools/openapi-generator-cli/manifests/"+manifest {
			http.NotFound(w, r)
			return
		}
		_, _ = fmt.Fprint(w, `{"mediaType":"application/vnd.oci.image.manifest.v1+json","layers":[]}`)
	}))
	defer srv.Close()
	env := filepath.Join(t.TempDir(), "versions.env")
	content := "GO_VERSION=1.27.4\nOPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0\nOPENAPI_GENERATOR_DIGEST=" + manifest + "\n"
	if err := os.WriteFile(env, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"image-check", "--env", env, "--registry", srv.URL}, &out, &errOut)
	if code != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	if !strings.HasPrefix(out.String(), "OPENAPI_GENERATOR_DIGEST: ") || !strings.Contains(out.String(), "single-platform manifest") {
		t.Errorf("stdout = %q, want the key and single-platform manifest", out.String())
	}
	if want := "sdktool image-check: " + env + ": 1 image pin(s) not multi-platform\n"; errOut.String() != want {
		t.Errorf("stderr = %q, want %q", errOut.String(), want)
	}
}

func TestPinWithoutATagIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"pin"}, &out, &errOut)
	if code != 2 || !strings.HasPrefix(errOut.String(), "sdktool pin: usage:") {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
}

func TestDriftWithoutPathsIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"drift"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.HasPrefix(errOut.String(), "sdktool drift: ") {
		t.Fatalf("stderr = %q, want it to name the subcommand", errOut.String())
	}
}
