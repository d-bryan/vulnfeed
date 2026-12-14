// Package imagecheck checks that every container image pinned in
// tools/versions.env is pinned by the digest of a multi-platform image index, so
// it runs on the amd64 CI runners and on arm64 developer machines alike
// (capability repo-tooling; fix-multiarch-image-pins design D2).
package imagecheck

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Required are the platforms every pinned image must offer: the CI runners and
// the developer machines.
var Required = []string{"linux/amd64", "linux/arm64"}

// accept lists the manifest media types; the index types make a registry return
// the index instead of choosing one platform's manifest.
var accept = strings.Join([]string{
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.docker.distribution.manifest.v2+json",
}, ", ")

// Pin is one image of tools/versions.env: Key is the X_DIGEST key.
type Pin struct {
	Key    string
	Image  string // registry/repository:tag
	Digest string
}

// ParseEnv reads the KEY=value lines of tools/versions.env, skipping comments.
func ParseEnv(b []byte) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			out[k] = v
		}
	}
	return out
}

// Pins returns every X_IMAGE that has an X_DIGEST, sorted by key.
func Pins(env map[string]string) []Pin {
	var out []Pin
	for k, image := range env {
		base, ok := strings.CutSuffix(k, "_IMAGE")
		if !ok {
			continue
		}
		if digest, ok := env[base+"_DIGEST"]; ok {
			out = append(out, Pin{Key: base + "_DIGEST", Image: image, Digest: digest})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// split returns the registry and repository of registry/repository:tag.
func split(image string) (string, string) {
	registry, rest, _ := strings.Cut(image, "/")
	if i := strings.LastIndex(rest, ":"); i >= 0 {
		rest = rest[:i]
	}
	return registry, rest
}

// DefaultBase is the API base URL of a registry; Docker Hub serves its API from
// registry-1.docker.io.
func DefaultBase(registry string) string {
	if registry == "docker.io" {
		return "https://registry-1.docker.io"
	}
	return "https://" + registry
}

// Client asks registries for manifests.
type Client struct {
	HTTP *http.Client
	Base func(registry string) string
}

// Default is a client for the real registries.
func Default() Client {
	return Client{HTTP: &http.Client{Timeout: 30 * time.Second}, Base: DefaultBase}
}

// Check returns a finding naming the pin when its digest is not an index that
// offers every Required platform, "" when it is, and an error naming the pin when
// the registry cannot be asked.
func (c Client) Check(p Pin) (string, error) {
	registry, repo := split(p.Image)
	body, err := c.manifest(c.Base(registry)+"/v2/"+repo+"/manifests/"+p.Digest, repo)
	if err != nil {
		return "", fmt.Errorf("%s: %s@%s: %v", p.Key, p.Image, p.Digest, err)
	}
	var doc struct {
		Manifests []struct {
			Platform struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", fmt.Errorf("%s: %s@%s: %v", p.Key, p.Image, p.Digest, err)
	}
	if doc.Manifests == nil {
		return fmt.Sprintf("%s: %s@%s is a single-platform manifest, not a multi-platform index", p.Key, p.Image, p.Digest), nil
	}
	var have []string
	for _, m := range doc.Manifests {
		have = append(have, m.Platform.OS+"/"+m.Platform.Architecture)
	}
	var missing []string
	for _, want := range Required {
		if !slices.Contains(have, want) {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return fmt.Sprintf("%s: the index %s@%s lacks %s", p.Key, p.Image, p.Digest, strings.Join(missing, " and ")), nil
	}
	return "", nil
}

var challenge = regexp.MustCompile(`(\w+)="([^"]*)"`)

// manifest GETs a manifest, answering a bearer token challenge once.
func (c Client) manifest(u, repo string) ([]byte, error) {
	token := ""
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", accept)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusUnauthorized && token == "" {
			if token, err = c.token(resp.Header.Get("WWW-Authenticate"), repo); err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("registry answered %d", resp.StatusCode)
		}
		return body, nil
	}
	return nil, fmt.Errorf("registry refused the token")
}

// token fetches an anonymous pull token for a Bearer challenge.
func (c Client) token(header, repo string) (string, error) {
	if !strings.HasPrefix(header, "Bearer ") {
		return "", fmt.Errorf("registry asks for %q, not a bearer token", header)
	}
	params := map[string]string{}
	for _, m := range challenge.FindAllStringSubmatch(header, -1) {
		params[m[1]] = m[2]
	}
	if params["realm"] == "" {
		return "", fmt.Errorf("bearer challenge without a realm: %q", header)
	}
	q := url.Values{}
	if s := params["service"]; s != "" {
		q.Set("service", s)
	}
	scope := params["scope"]
	if scope == "" {
		scope = "repository:" + repo + ":pull"
	}
	q.Set("scope", scope)
	resp, err := c.HTTP.Get(params["realm"] + "?" + q.Encode())
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token endpoint answered %d", resp.StatusCode)
	}
	var tok struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return "", err
	}
	if tok.Token != "" {
		return tok.Token, nil
	}
	return tok.AccessToken, nil
}
