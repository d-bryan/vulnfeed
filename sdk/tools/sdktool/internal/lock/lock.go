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

// Server identifies the server the spec came from: the workspace (the server
// beside the SDK in the same checkout), or a release tag.
type Server struct {
	Repo   string `yaml:"repo"`
	Source string `yaml:"source"`
	// Tag is the release tag; for a workspace intake, the version the SDKs
	// report as SERVER_TAG: vX.Y.Z, plus +<short commit> when the tag vX.Y.Z
	// exists and its spec differs (MR-SDK-023, ADR-0028).
	Tag string `yaml:"tag"`
	// Version is "v" and the root VERSION file's content (workspace only).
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

// Images are the server's serve and ingest images, recorded by a release pin
// only; a workspace intake writes none (ADR-0028).
type Images struct {
	Serve  *Image `yaml:"serve,omitempty"`
	Ingest *Image `yaml:"ingest,omitempty"`
}

// Image is a registry image by digest.
type Image struct {
	Name   string `yaml:"name"`
	Digest Quoted `yaml:"digest,omitempty"`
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

// Workspace is the source of an intake from the server beside the SDK.
const Workspace = "workspace"

// Refusal says why CI and a release refuse l, or returns "": they accept only
// a workspace intake of committed spec files (ADR-0025, amending ADR-0014).
func Refusal(l Lock) string {
	switch {
	case l.Server.Source != Workspace:
		return fmt.Sprintf("the pin of %s has source %s; only a workspace intake is accepted (make spec-intake, ADR-0025)", l.Server.Tag, l.Server.Source)
	case l.Server.Dirty:
		return fmt.Sprintf("the intake of %s is dirty (uncommitted server spec edits); only an intake of committed files is accepted (ADR-0025)", l.Server.Tag)
	}
	return ""
}

// Source reports the lock's source and tag; in CI it refuses every lock but a
// clean workspace intake. Without a lock there is nothing to refuse.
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
	if l.Server.Dirty {
		msg += ", dirty"
	}
	if reason := Refusal(l); ci && reason != "" {
		return msg, cli.Fail(sub, Path, "CI refuses it: "+reason)
	}
	return msg, nil
}
