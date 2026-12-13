package imagecheck

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const (
	indexDigest  = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	armDigest    = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	armOnlyIndex = "sha256:3333333333333333333333333333333333333333333333333333333333333333"
)

func platform(os, arch string) string {
	return fmt.Sprintf(`{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:%s","platform":{"os":%q,"architecture":%q}}`, strings.Repeat("9", 64), os, arch)
}

// registry is a fake OCI registry that demands an anonymous bearer token, as
// Docker Hub and ghcr.io do.
func registry(t *testing.T) *httptest.Server {
	t.Helper()
	bodies := map[string]string{
		indexDigest: `{"mediaType":"application/vnd.oci.image.index.v1+json","manifests":[` +
			platform("linux", "amd64") + "," + platform("linux", "arm64") + "," + platform("unknown", "unknown") + `]}`,
		armDigest:    `{"mediaType":"application/vnd.oci.image.manifest.v1+json","config":{"digest":"sha256:abc"},"layers":[]}`,
		armOnlyIndex: `{"mediaType":"application/vnd.docker.distribution.manifest.list.v2+json","manifests":[` + platform("linux", "arm64") + `]}`,
	}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			if r.URL.Query().Get("scope") != "repository:tools/generator:pull" {
				http.Error(w, "bad scope", http.StatusBadRequest)
				return
			}
			_, _ = fmt.Fprint(w, `{"token":"t0k"}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer t0k" {
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="%s/token",service="fake",scope="repository:tools/generator:pull"`, srv.URL))
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		digest := strings.TrimPrefix(r.URL.Path, "/v2/tools/generator/manifests/")
		body, ok := bodies[digest]
		if !ok || !strings.Contains(r.Header.Get("Accept"), "image.index") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func client(srv *httptest.Server) Client {
	return Client{HTTP: srv.Client(), Base: func(string) string { return srv.URL }}
}

func pin(digest string) Pin {
	return Pin{Key: "GENERATOR_DIGEST", Image: "docker.io/tools/generator:v1", Digest: digest}
}

// Scenario: Multi-platform pins
func TestIndexWithBothPlatformsPasses(t *testing.T) {
	finding, err := client(registry(t)).Check(pin(indexDigest))
	if err != nil || finding != "" {
		t.Fatalf("Check = %q, %v; want no finding", finding, err)
	}
}

// Scenario: Digest of one platform's manifest
func TestSinglePlatformManifestIsNamed(t *testing.T) {
	finding, err := client(registry(t)).Check(pin(armDigest))
	if err != nil {
		t.Fatal(err)
	}
	want := "GENERATOR_DIGEST: docker.io/tools/generator:v1@" + armDigest + " is a single-platform manifest, not a multi-platform index"
	if finding != want {
		t.Fatalf("finding = %q, want %q", finding, want)
	}
}

// Scenario: Index without a CI platform
func TestIndexWithoutAmd64IsNamed(t *testing.T) {
	finding, err := client(registry(t)).Check(pin(armOnlyIndex))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(finding, "GENERATOR_DIGEST: ") || !strings.Contains(finding, "lacks linux/amd64") || strings.Contains(finding, "linux/arm64") {
		t.Fatalf("finding = %q, want it to name the key and only the missing linux/amd64", finding)
	}
}

func TestRegistryErrorNamesTheKey(t *testing.T) {
	_, err := client(registry(t)).Check(pin("sha256:" + strings.Repeat("0", 64)))
	if err == nil || !strings.HasPrefix(err.Error(), "GENERATOR_DIGEST: ") || !strings.Contains(err.Error(), "404") {
		t.Fatalf("err = %v, want one naming GENERATOR_DIGEST and the 404", err)
	}
}

func TestPinsPairImagesWithDigests(t *testing.T) {
	env := map[string]string{
		"OASDIFF_IMAGE":            "docker.io/tufin/oasdiff:v1.41.0",
		"OASDIFF_DIGEST":           "sha256:aa",
		"OPENAPI_GENERATOR_IMAGE":  "docker.io/openapitools/openapi-generator-cli:v7.25.0",
		"OPENAPI_GENERATOR_DIGEST": "sha256:bb",
		"GO_VERSION":               "1.27.4",
		"LONELY_IMAGE":             "docker.io/x/y:1",
	}
	got := Pins(env)
	want := []Pin{
		{Key: "OASDIFF_DIGEST", Image: "docker.io/tufin/oasdiff:v1.41.0", Digest: "sha256:aa"},
		{Key: "OPENAPI_GENERATOR_DIGEST", Image: "docker.io/openapitools/openapi-generator-cli:v7.25.0", Digest: "sha256:bb"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Pins = %+v, want %+v", got, want)
	}
}

func TestRepositoryAndRegistry(t *testing.T) {
	for _, tc := range []struct{ image, registry, repo string }{
		{"docker.io/library/postgres:18.7-trixie", "docker.io", "library/postgres"},
		{"docker.io/openapitools/openapi-generator-cli:v7.25.0", "docker.io", "openapitools/openapi-generator-cli"},
		{"ghcr.io/d-bryan/vulnfeed:v0.1.0", "ghcr.io", "d-bryan/vulnfeed"},
	} {
		reg, repo := split(tc.image)
		if reg != tc.registry || repo != tc.repo {
			t.Errorf("split(%q) = %q, %q; want %q, %q", tc.image, reg, repo, tc.registry, tc.repo)
		}
	}
	if got := DefaultBase("docker.io"); got != "https://registry-1.docker.io" {
		t.Errorf("DefaultBase(docker.io) = %q", got)
	}
}
