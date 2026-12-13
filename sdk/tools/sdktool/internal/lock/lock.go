// Package lock reads, writes and checks spec/spec.lock (SPEC-001 section 4.1;
// add-spec-pinning design D8, D9). Field order follows SPEC-001; hashes,
// digests, IDs, versions and dates are double quoted.
package lock

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
)

// Path is the lock file, relative to the repository root.
const Path = "spec/spec.lock"

// Quoted is a string written double quoted.
type Quoted string

// MarshalYAML writes the value double quoted.
func (q Quoted) MarshalYAML() (any, error) {
	return &yaml.Node{Kind: yaml.ScalarNode, Style: yaml.DoubleQuotedStyle, Value: string(q)}, nil
}

// Lock is spec/spec.lock.
type Lock struct {
	Server    Server  `yaml:"server"`
	OpenAPI   File    `yaml:"openapi"`
	OpenAPI30 File    `yaml:"openapi30"`
	Images    *Images `yaml:"images,omitempty"`
	PinnedAt  Quoted  `yaml:"pinned_at"`
}

// Server identifies the server the spec came from: a release or local tag, or
// the workspace (the server beside the SDK in the same checkout).
type Server struct {
	Repo   string `yaml:"repo"`
	Source string `yaml:"source"`
	// Tag is the release or local tag; for a workspace intake, the server
	// version the SDKs report as SERVER_TAG: vX.Y.Z when the spec is that
	// release's, vX.Y.Z+<short commit> otherwise (MR-SDK-023).
	Tag string `yaml:"tag"`
	// Version is the highest server release tag merged into HEAD (workspace only).
	Version Quoted `yaml:"version,omitempty"`
	// Commit is the tagged commit; for a workspace intake, the last commit that
	// changed the spec files.
	Commit Quoted `yaml:"commit"`
	// Dirty marks a workspace intake of uncommitted spec edits.
	Dirty bool `yaml:"dirty,omitempty"`
}

// File is one pinned file and its SHA-256.
type File struct {
	Path        string `yaml:"path"`
	SHA256      Quoted `yaml:"sha256"`
	InfoVersion Quoted `yaml:"info_version,omitempty"`
}

// Images are the server's serve and ingest images.
type Images struct {
	Serve  *Image `yaml:"serve,omitempty"`
	Ingest *Image `yaml:"ingest,omitempty"`
}

// Image is a registry image by digest, or a local image by ID.
type Image struct {
	Name   string `yaml:"name"`
	Digest Quoted `yaml:"digest,omitempty"`
	ID     Quoted `yaml:"id,omitempty"`
}

// ImageRef returns the runnable reference of the "serve" or "ingest" image:
// name@digest for a release pin, the image ID for a local pin.
func (l Lock) ImageRef(which string) (string, error) {
	var img *Image
	if l.Images != nil {
		switch which {
		case "serve":
			img = l.Images.Serve
		case "ingest":
			img = l.Images.Ingest
		default:
			return "", fmt.Errorf("no image %q; the lock has serve and ingest", which)
		}
	} else if which != "serve" && which != "ingest" {
		return "", fmt.Errorf("no image %q; the lock has serve and ingest", which)
	}
	switch {
	case img == nil:
		return "", fmt.Errorf("records no %s image; pin a tag whose %s image exists (make pin)", which, which)
	case img.Digest != "":
		return img.Name + "@" + string(img.Digest), nil
	case img.ID != "":
		return string(img.ID), nil
	default:
		return "", fmt.Errorf("records the %s image %s without a digest or ID", which, img.Name)
	}
}

// Marshal renders the lock deterministically.
func Marshal(l Lock) []byte {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(l); err != nil {
		panic(fmt.Sprintf("lock: encode: %v", err)) // only plain strings; cannot fail
	}
	_ = enc.Close()
	return buf.Bytes()
}

// Unmarshal parses a lock.
func Unmarshal(b []byte) (Lock, error) {
	var l Lock
	err := yaml.Unmarshal(b, &l)
	return l, err
}

// Read reads the lock at path.
func Read(path string) (Lock, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Lock{}, err
	}
	return Unmarshal(b)
}

// SHA256 returns the hex SHA-256 of b.
func SHA256(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Verify checks every file the lock under root names against its hash.
func Verify(root string) error {
	const sub = "lock verify"
	l, err := Read(filepath.Join(root, Path))
	if errors.Is(err, fs.ErrNotExist) {
		return cli.Fail(sub, Path, "file is missing")
	}
	if err != nil {
		return cli.Fail(sub, Path, "cannot be read: "+err.Error())
	}
	for _, f := range []File{l.OpenAPI, l.OpenAPI30} {
		if f.Path == "" {
			return cli.Fail(sub, Path, "names a file without a path")
		}
		b, err := os.ReadFile(filepath.Join(root, f.Path))
		if err != nil {
			return cli.Fail(sub, f.Path, "file is missing")
		}
		if got := SHA256(b); got != string(f.SHA256) {
			return cli.Fail(sub, f.Path, fmt.Sprintf("sha256 is %s, %s expects %s", got, Path, f.SHA256))
		}
	}
	return nil
}

// Source reports the pin's source and tag; in CI it refuses a local pin.
// Without a lock there is nothing to refuse.
func Source(root string, ci bool) (string, error) {
	const sub = "lock source"
	l, err := Read(filepath.Join(root, Path))
	if errors.Is(err, fs.ErrNotExist) {
		return "no pin yet", nil
	}
	if err != nil {
		return "", cli.Fail(sub, Path, "cannot be read: "+err.Error())
	}
	msg := fmt.Sprintf("pin of %s, source %s", l.Server.Tag, l.Server.Source)
	if ci && l.Server.Source == "local" {
		return msg, cli.Fail(sub, Path, fmt.Sprintf("the pin of %s is local; CI accepts only release pins (ADR-0014)", l.Server.Tag))
	}
	return msg, nil
}
