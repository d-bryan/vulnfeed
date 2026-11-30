package images

import (
	"errors"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const (
	serve  = "ghcr.io/d-bryan/vulnfeed"
	ingest = "ghcr.io/d-bryan/vulnfeed-ingest"
)

func TestReleaseDigestsComeFromThePulledIndex(t *testing.T) {
	f := run.NewFake()
	for _, img := range []string{serve, ingest} {
		f.On("podman pull --quiet "+img+":0.1.0", []byte("abc\n"), nil)
	}
	f.On("podman image inspect --format {{.Digest}} "+serve+":0.1.0", []byte("sha256:dd9f\n"), nil)
	// Docker has no .Digest; the digest then comes from RepoDigests.
	f.On("podman image inspect --format {{.Digest}} "+ingest+":0.1.0", nil, errors.New("template: no field Digest"))
	f.On("podman image inspect --format {{index .RepoDigests 0}} "+ingest+":0.1.0", []byte(ingest+"@sha256:3d6d\n"), nil)

	s, i, err := Release(f, "podman", "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != serve || s.Digest != "sha256:dd9f" || i.Name != ingest || i.Digest != "sha256:3d6d" {
		t.Fatalf("serve %+v, ingest %+v", s, i)
	}
}

// Scenario: No registry login for private images
func TestPullWithoutLoginAsksForALogin(t *testing.T) {
	f := run.NewFake()
	f.On("podman pull --quiet "+serve+":0.1.0", nil, errors.New("reading manifest 0.1.0: unauthorized: authentication required"))
	_, _, err := Release(f, "podman", "0.1.0")
	if err == nil || !strings.Contains(err.Error(), "ghcr.io") || !strings.Contains(err.Error(), "podman login ghcr.io") {
		t.Fatalf("Release = %v", err)
	}
}

func TestEnsureKeepsAnImageInTheStore(t *testing.T) {
	f := run.NewFake()
	ref := serve + "@sha256:dd9f"
	f.On("podman image inspect --format {{.Id}} "+ref, []byte("abc\n"), nil)
	if err := Ensure(f, "podman", "fixtures", ref); err != nil {
		t.Fatal(err)
	}
	if calls := f.Calls(); len(calls) != 1 {
		t.Fatalf("calls = %v, want only the inspect", calls)
	}
}

// Scenario: No registry login for a private image
func TestEnsurePullsAMissingImageAndAsksForALogin(t *testing.T) {
	f := run.NewFake()
	ref := ingest + "@sha256:3d6d"
	f.On("podman image inspect --format {{.Id}} "+ref, nil, errors.New("image not known"))
	f.On("podman pull --quiet "+ref, nil, errors.New("unauthorized: authentication required"))
	err := Ensure(f, "podman", "fixtures", ref)
	if err == nil || !strings.Contains(err.Error(), "sdktool fixtures: ghcr.io") || !strings.Contains(err.Error(), "podman login ghcr.io") {
		t.Fatalf("Ensure = %v", err)
	}
}

// Scenario: Image missing for the tag
func TestMissingImageNamesImageAndVersion(t *testing.T) {
	f := run.NewFake()
	f.On("podman pull --quiet "+serve+":0.1.0", []byte("abc\n"), nil)
	f.On("podman image inspect --format {{.Digest}} "+serve+":0.1.0", []byte("sha256:dd9f\n"), nil)
	f.On("podman pull --quiet "+ingest+":0.1.0", nil, errors.New("reading manifest 0.1.0 in "+ingest+": manifest unknown"))
	_, _, err := Release(f, "podman", "0.1.0")
	if err == nil || !strings.Contains(err.Error(), ingest) || !strings.Contains(err.Error(), "0.1.0") {
		t.Fatalf("Release = %v", err)
	}
}

// Scenarios: Both local images present; Local ingest image missing
func TestLocalIDsAndAMissingImage(t *testing.T) {
	f := run.NewFake()
	f.On("podman image inspect --format {{.Id}} localhost/vulnfeed:local", []byte("f046\n"), nil)
	f.On("podman image inspect --format {{.Id}} localhost/vulnfeed-ingest:local", nil, errors.New("image not known"))
	s, i, missing := Local(f, "podman", "localhost/vulnfeed:local", "localhost/vulnfeed-ingest:local")
	if s == nil || s.ID != "sha256:f046" || i != nil {
		t.Fatalf("serve %+v, ingest %+v", s, i)
	}
	if len(missing) != 1 || missing[0] != "localhost/vulnfeed-ingest:local" {
		t.Fatalf("missing = %v", missing)
	}
}
