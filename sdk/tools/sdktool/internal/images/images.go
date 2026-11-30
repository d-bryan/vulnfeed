// Package images reads the server images a pin records: registry digests for a
// release pin, local image IDs for a local pin (add-spec-pinning design D3).
package images

import (
	"fmt"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

// Registry image names of the server.
const (
	ServeImage  = "ghcr.io/d-bryan/vulnfeed"
	IngestImage = "ghcr.io/d-bryan/vulnfeed-ingest"
	registry    = "ghcr.io"
	sub         = "pin"
)

// Ref is one image as the lock records it.
type Ref struct {
	Name   string
	Digest string // release pins
	ID     string // local pins
}

// Release pulls both images at version and returns their index digests.
func Release(r run.Runner, engine, version string) (Ref, Ref, error) {
	var refs [2]Ref
	for i, name := range []string{ServeImage, IngestImage} {
		d, err := digest(r, engine, name+":"+version)
		if err != nil {
			return Ref{}, Ref{}, err
		}
		refs[i] = Ref{Name: name, Digest: d}
	}
	return refs[0], refs[1], nil
}

func digest(r run.Runner, engine, image string) (string, error) {
	if _, err := r.Run(engine, []string{"pull", "--quiet", image}); err != nil {
		return "", classify(sub, engine, image, err)
	}
	// Podman's .Digest is the digest the tag resolved to (the multi-arch index);
	// Docker has no such field, and its first RepoDigest is that index instead.
	if out, err := r.Run(engine, []string{"image", "inspect", "--format", "{{.Digest}}", image}); err == nil {
		if d := strings.TrimSpace(string(out)); strings.HasPrefix(d, "sha256:") {
			return d, nil
		}
	}
	out, err := r.Run(engine, []string{"image", "inspect", "--format", "{{index .RepoDigests 0}}", image})
	if err != nil {
		return "", cli.Fail(sub, image, "cannot read the digest: "+err.Error())
	}
	_, d, ok := strings.Cut(strings.TrimSpace(string(out)), "@")
	if !ok || !strings.HasPrefix(d, "sha256:") {
		return "", cli.Fail(sub, image, "no repository digest after pull")
	}
	return d, nil
}

// classify turns a pull failure of subcommand sub into the message the scenarios name.
func classify(sub, engine, image string, err error) error {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unauthorized"), strings.Contains(msg, "authentication required"), strings.Contains(msg, "denied"):
		return cli.Fail(sub, registry, fmt.Sprintf("no registry login; the server's images are private, run `%s login %s` with a token that can read the packages", engine, registry))
	case strings.Contains(msg, "manifest unknown"), strings.Contains(msg, "not found"):
		name, version := image, ""
		if i := strings.LastIndex(image, ":"); i > 0 {
			name, version = image[:i], image[i+1:]
		}
		return cli.Fail(sub, name, fmt.Sprintf("has no image for version %s", version))
	default:
		return cli.Fail(sub, image, "pull failed: "+err.Error())
	}
}

// Ensure leaves ref alone when the local store has it, and pulls it otherwise;
// a refused pull is reported for subcommand sub (capability integration-testing,
// "No registry login for a private image").
func Ensure(r run.Runner, engine, sub, ref string) error {
	if _, err := r.Run(engine, []string{"image", "inspect", "--format", "{{.Id}}", ref}); err == nil {
		return nil
	}
	if _, err := r.Run(engine, []string{"pull", "--quiet", ref}); err != nil {
		return classify(sub, engine, ref, err)
	}
	return nil
}

// Local returns the local image IDs of serve and ingest; a missing image is nil
// and listed in missing.
func Local(r run.Runner, engine, serve, ingest string) (*Ref, *Ref, []string) {
	var missing []string
	get := func(name string) *Ref {
		out, err := r.Run(engine, []string{"image", "inspect", "--format", "{{.Id}}", name})
		if err != nil {
			missing = append(missing, name)
			return nil
		}
		id := strings.TrimSpace(string(out))
		if !strings.HasPrefix(id, "sha256:") {
			id = "sha256:" + id
		}
		return &Ref{Name: name, ID: id}
	}
	s, i := get(serve), get(ingest)
	return s, i, missing
}
