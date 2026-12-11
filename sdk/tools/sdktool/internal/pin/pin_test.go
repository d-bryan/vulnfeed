package pin

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/source"
)

const (
	repo     = "d-bryan/vulnfeed"
	commit   = "efc64b598de8c5bff0836d06195494d6bfb46018"
	spectral = "pnpm dlx @stoplight/spectral-cli@6.17.1 lint -r spec/rules/.spectral.yaml -f json --fail-severity error build/pin/spec/upstream/openapi.yaml"
	oasdiff  = "docker.io/tufin/oasdiff:v1.41.0@sha256:ea90"
)

func spec(version, extra string) []byte {
	return []byte("openapi: 3.1.0\ninfo:\n  title: vulnfeed\n  version: " + version + "\npaths: {}\n" + extra)
}

// server answers gh for one release tag with the given spec.
func server(f *run.Fake, tag string, openapi []byte) {
	f.On("gh release view "+tag+" -R "+repo+" --json tagName", []byte(`{}`), nil)
	f.On("gh api repos/"+repo+"/commits/"+tag+" --jq .sha", []byte(commit+"\n"), nil)
	files := map[string][]byte{
		"api/openapi.yaml":     openapi,
		"api/openapi-3.0.yaml": []byte("openapi: 3.0.3\n"),
	}
	for p, b := range files {
		f.On("gh api -H Accept: application/vnd.github.raw repos/"+repo+"/contents/"+p+"?ref="+tag, b, nil)
	}
}

func registryImages(f *run.Fake, version string) {
	for _, img := range []string{"ghcr.io/d-bryan/vulnfeed", "ghcr.io/d-bryan/vulnfeed-ingest"} {
		// A multi-platform index (sha256:<version>) and the arm64 manifest Podman pulled.
		idx := []byte(`{"manifests":[{"digest":"sha256:amd64"},{"digest":"sha256:arm64"}]}`)
		f.On("podman pull --quiet "+img+":"+version, []byte("x\n"), nil)
		f.On("podman manifest inspect "+img+":"+version, idx, nil)
		f.On("podman image inspect --format {{json .RepoDigests}} "+img+":"+version,
			[]byte(`["`+img+`@sha256:arm64","`+img+`@sha256:`+version+`"]`), nil)
		f.On("podman manifest inspect "+img+"@sha256:arm64", []byte(`{"layers":[]}`), nil)
		f.On("podman manifest inspect "+img+"@sha256:"+version, idx, nil)
	}
}

func opts(root, tag string) Options {
	return Options{Root: root, Tag: tag, Engine: "podman", SpectralVersion: "6.17.1", Oasdiff: oasdiff, Today: "2026-11-30"}
}

// snapshot returns the committed files under root (spec/ and CHANGELOG.md).
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"spec", "CHANGELOG.md"} {
		_ = filepath.Walk(filepath.Join(root, dir), func(p string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				b, _ := os.ReadFile(p)
				out[p] = string(b)
			}
			return nil
		})
	}
	return out
}

func unchanged(t *testing.T, root string, before map[string]string) {
	t.Helper()
	after := snapshot(t, root)
	if len(after) != len(before) {
		t.Fatalf("committed files changed: before %d, after %d", len(before), len(after))
	}
	for p, b := range before {
		if after[p] != b {
			t.Fatalf("%s changed", p)
		}
	}
}

func accepted(t *testing.T) (string, *run.Fake) {
	t.Helper()
	root := t.TempDir()
	f := run.NewFake()
	server(f, "v0.1.0", spec("0.1.0", ""))
	registryImages(f, "0.1.0")
	f.On(spectral, []byte("[]"), nil)
	if err := Run(f, source.Release(f, repo), opts(root, "v0.1.0"), &bytes.Buffer{}); err != nil {
		t.Fatalf("Run = %v", err)
	}
	return root, f
}

// Scenarios: Existing release tag; Accepted spec; First pin
func TestAcceptedReleasePin(t *testing.T) {
	root, _ := accepted(t)
	l, err := lock.Read(filepath.Join(root, lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	if l.Server.Source != "release" || l.Server.Tag != "v0.1.0" || string(l.Server.Commit) != commit || string(l.OpenAPI.InfoVersion) != "0.1.0" {
		t.Fatalf("lock server and version wrong: %+v", l)
	}
	if l.Images == nil || string(l.Images.Serve.Digest) != "sha256:0.1.0" || string(l.Images.Ingest.Digest) != "sha256:0.1.0" {
		t.Fatalf("lock images wrong: %+v", l.Images)
	}
	if err := lock.Verify(root); err != nil {
		t.Fatalf("pinned files do not match the lock: %v", err)
	}
	for _, p := range []string{"build/breaking.txt", "CHANGELOG.md"} {
		if _, err := os.Stat(filepath.Join(root, p)); err == nil {
			t.Fatalf("first pin wrote %s", p)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "build/pin")); err == nil {
		t.Fatal("staging directory left behind")
	}
}

// Scenarios: Removed endpoint; New endpoint
func TestSecondPinReportsBreakingChangesAndChangelog(t *testing.T) {
	root, _ := accepted(t)
	f := run.NewFake()
	server(f, "v0.2.0", spec("0.2.0", ""))
	registryImages(f, "0.2.0")
	f.On(spectral, []byte("[]"), nil)
	mount := "podman run --rm -v " + root + ":/repo:ro -w /repo " + oasdiff + " "
	f.On(mount+"breaking spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml", []byte("error [api-path-removed-without-deprecation] GET /v1/old\n"), nil)
	f.On(mount+"changelog spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml --format markdown", []byte("# API Changelog 0.1.0 vs. 0.2.0\n\n- added GET /v1/new\n"), nil)
	if err := Run(f, source.Release(f, repo), opts(root, "v0.2.0"), &bytes.Buffer{}); err != nil {
		t.Fatalf("Run = %v", err)
	}
	breaking, _ := os.ReadFile(filepath.Join(root, "build/breaking.txt"))
	if !strings.Contains(string(breaking), "GET /v1/old") {
		t.Fatalf("build/breaking.txt = %q", breaking)
	}
	changelog, _ := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	want := "# Changelog\n\n## Unreleased\n\n### API changes (server v0.2.0, from v0.1.0)\n\n- added GET /v1/new\n"
	if !strings.HasPrefix(string(changelog), want) {
		t.Fatalf("CHANGELOG.md =\n%s\nwant prefix\n%s", changelog, want)
	}
}

// oasdiff opens its sections with level-2 headings ("## Info"); under
// "### API changes" they must nest, or the changelog reads them as releases.
func TestPinNestsOasdiffHeadingsUnderApiChanges(t *testing.T) {
	root, _ := accepted(t)
	f := run.NewFake()
	server(f, "v0.2.0", spec("0.2.0", ""))
	registryImages(f, "0.2.0")
	f.On(spectral, []byte("[]"), nil)
	mount := "podman run --rm -v " + root + ":/repo:ro -w /repo " + oasdiff + " "
	f.On(mount+"breaking spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml", []byte(""), nil)
	f.On(mount+"changelog spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml --format markdown",
		[]byte("# API Changelog 0.1.0 vs. 0.2.0\n\n## Info\n-  the API version changed from `0.1.0` to `0.2.0`\n\n\n\n\n\n"), nil)
	if err := Run(f, source.Release(f, repo), opts(root, "v0.2.0"), &bytes.Buffer{}); err != nil {
		t.Fatalf("Run = %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	want := "# Changelog\n\n## Unreleased\n\n### API changes (server v0.2.0, from v0.1.0)\n\n#### Info\n-  the API version changed from `0.1.0` to `0.2.0`\n"
	if string(b) != want {
		t.Fatalf("CHANGELOG.md =\n%q\nwant\n%q", b, want)
	}
}

// A relative root (make pin runs with Root ".") is mounted into oasdiff as an absolute path.
func TestOasdiffMountsTheAbsoluteRoot(t *testing.T) {
	root, _ := accepted(t)
	t.Chdir(root)
	f := run.NewFake()
	server(f, "v0.2.0", spec("0.2.0", ""))
	registryImages(f, "0.2.0")
	f.On(spectral, []byte("[]"), nil)
	abs, _ := os.Getwd()
	mount := "podman run --rm -v " + abs + ":/repo:ro -w /repo " + oasdiff + " "
	f.On(mount+"breaking spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml", []byte(""), nil)
	f.On(mount+"changelog spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml --format markdown", []byte(""), nil)
	if err := Run(f, source.Release(f, repo), opts(".", "v0.2.0"), &bytes.Buffer{}); err != nil {
		t.Fatalf("Run with root \".\" = %v", err)
	}
}

// Scenario: Tag without role files (the fake server has none and refuses
// any request it does not know)
func TestPinReadsOnlySpecFiles(t *testing.T) {
	root, _ := accepted(t)
	b, err := os.ReadFile(filepath.Join(root, lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "roles") {
		t.Fatalf("spec/spec.lock records role files:\n%s", b)
	}
}

// Scenario: Role files of an earlier pin
func TestPinRemovesEarlierRoleFiles(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, "spec/upstream/roles/roles.sql")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("-- roles\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := run.NewFake()
	server(f, "v0.1.0", spec("0.1.0", ""))
	registryImages(f, "0.1.0")
	f.On(spectral, []byte("[]"), nil)
	if err := Run(f, source.Release(f, repo), opts(root, "v0.1.0"), &bytes.Buffer{}); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "spec/upstream/roles")); err == nil {
		t.Fatal("spec/upstream/roles still exists after the pin")
	}
}

// Scenarios: Spec version behind the tag
func TestVersionMismatchChangesNothing(t *testing.T) {
	root, _ := accepted(t)
	// A refused pin removes nothing, not even an earlier pin's role files.
	if err := os.MkdirAll(filepath.Join(root, "spec/upstream/roles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "spec/upstream/roles/roles.sql"), []byte("-- roles\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, root)
	f := run.NewFake()
	server(f, "v0.2.0", spec("0.1.0", ""))
	err := Run(f, source.Release(f, repo), opts(root, "v0.2.0"), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "v0.2.0") || !strings.Contains(err.Error(), "0.1.0") {
		t.Fatalf("Run = %v, want a failure naming both versions", err)
	}
	unchanged(t, root, before)
}

// Scenario: Operation without a tag
func TestRejectedSpecChangesNothing(t *testing.T) {
	root, _ := accepted(t)
	before := snapshot(t, root)
	f := run.NewFake()
	server(f, "v0.2.0", spec("0.2.0", ""))
	f.On(spectral, []byte(`[{"code":"vf-one-tag","message":"operation has 0 tags","path":["paths","/x","get"],"severity":0}]`), errors.New("exit status 1"))
	var out bytes.Buffer
	err := Run(f, source.Release(f, repo), opts(root, "v0.2.0"), &out)
	if err == nil {
		t.Fatal("Run = nil, want a rejection")
	}
	if !strings.Contains(out.String(), "vf-one-tag: /paths/~1x/get") {
		t.Fatalf("output does not print the rule and pointer:\n%s", out.String())
	}
	unchanged(t, root, before)
}

// Scenario: Warnings alone do not reject
func TestWarningsAreShownAndTheSpecAccepted(t *testing.T) {
	root := t.TempDir()
	f := run.NewFake()
	server(f, "v0.1.0", spec("0.1.0", ""))
	registryImages(f, "0.1.0")
	f.On(spectral, []byte(`[{"code":"oas3-api-servers","message":"no servers","path":[],"severity":1}]`), nil)
	var out bytes.Buffer
	if err := Run(f, source.Release(f, repo), opts(root, "v0.1.0"), &out); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if !strings.Contains(out.String(), "oas3-api-servers") {
		t.Fatalf("warning not printed:\n%s", out.String())
	}
}

// Scenarios: Image missing for the tag; No registry login for private images
func TestImageFailuresChangeNothing(t *testing.T) {
	for name, pullErr := range map[string]string{
		"missing":  "manifest unknown",
		"no login": "unauthorized: authentication required",
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			f := run.NewFake()
			server(f, "v0.1.0", spec("0.1.0", ""))
			f.On(spectral, []byte("[]"), nil)
			f.On("podman pull --quiet ghcr.io/d-bryan/vulnfeed:0.1.0", nil, errors.New(pullErr))
			if err := Run(f, source.Release(f, repo), opts(root, "v0.1.0"), &bytes.Buffer{}); err == nil {
				t.Fatal("Run = nil, want a failure")
			}
			unchanged(t, root, map[string]string{})
		})
	}
}

// Scenarios: Existing local tag; Accepted local spec; Both local images present; Local ingest image missing
func TestLocalPin(t *testing.T) {
	dir := t.TempDir()
	write := func(p string, b []byte) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		_ = os.WriteFile(filepath.Join(dir, p), b, 0o644)
	}
	write("api/openapi.yaml", spec("0.1.0", ""))
	write("api/openapi-3.0.yaml", []byte("openapi: 3.0.3\n"))
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.email=t@example.invalid", "-c", "user.name=t", "commit", "-q", "-m", "x"}, {"tag", "v0.1.0"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	root := t.TempDir()
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	f.On("podman image inspect --format {{.Id}} localhost/vulnfeed:local", []byte("aa11\n"), nil)
	f.On("podman image inspect --format {{.Id}} localhost/vulnfeed-ingest:local", nil, errors.New("image not known"))
	o := opts(root, "v0.1.0")
	o.ServeImage, o.IngestImage = "localhost/vulnfeed:local", "localhost/vulnfeed-ingest:local"
	var out bytes.Buffer
	if err := Run(f, source.Local(run.Exec{}, dir), o, &out); err != nil {
		t.Fatalf("Run = %v", err)
	}
	l, _ := lock.Read(filepath.Join(root, lock.Path))
	if l.Server.Source != "local" || len(l.Server.Commit) != 40 {
		t.Fatalf("lock server = %+v", l.Server)
	}
	if l.Images == nil || l.Images.Serve == nil || string(l.Images.Serve.ID) != "sha256:aa11" || l.Images.Ingest != nil {
		t.Fatalf("lock images = %+v", l.Images)
	}
	if !strings.Contains(out.String(), "localhost/vulnfeed-ingest:local") {
		t.Fatalf("missing image not reported:\n%s", out.String())
	}
}
