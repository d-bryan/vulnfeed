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

// index is a manifest list of two platform manifests, as `manifest inspect` prints it.
func index(amd, arm string) []byte {
	return []byte(`{"mediaType":"application/vnd.oci.image.index.v1+json","manifests":[` +
		`{"digest":"` + amd + `","platform":{"architecture":"amd64","os":"linux"}},` +
		`{"digest":"` + arm + `","platform":{"architecture":"arm64","os":"linux"}}]}`)
}

// single is one platform's manifest, as `manifest inspect` prints it.
var single = []byte(`{"mediaType":"application/vnd.oci.image.manifest.v1+json","layers":[]}`)

// Scenario: Multi-platform image
func TestReleaseRecordsTheIndexNotThePulledPlatform(t *testing.T) {
	f := run.NewFake()
	for _, img := range []string{serve, ingest} {
		f.On("podman pull --quiet "+img+":0.1.3", []byte("abc\n"), nil)
	}
	// Podman's .Digest is the arm64 manifest it pulled; RepoDigests holds that and
	// the index, in no fixed order.
	f.On("podman manifest inspect "+serve+":0.1.3", index("sha256:0b1e", "sha256:8a04"), nil)
	f.On("podman image inspect --format {{json .RepoDigests}} "+serve+":0.1.3",
		[]byte(`["`+serve+`@sha256:8a04","`+serve+`@sha256:3596"]`+"\n"), nil)
	f.On("podman manifest inspect "+serve+"@sha256:8a04", single, nil)
	f.On("podman manifest inspect "+serve+"@sha256:3596", index("sha256:0b1e", "sha256:8a04"), nil)
	// An index another tag resolved to, with the same arm64 image, is not this tag's.
	f.On("podman manifest inspect "+ingest+":0.1.3", index("sha256:aa11", "sha256:bb22"), nil)
	f.On("podman image inspect --format {{json .RepoDigests}} "+ingest+":0.1.3",
		[]byte(`["`+ingest+`@sha256:6e62","`+ingest+`@sha256:0ld0","`+ingest+`@sha256:bb22"]`+"\n"), nil)
	f.On("podman manifest inspect "+ingest+"@sha256:0ld0", index("sha256:cc33", "sha256:bb22"), nil)
	f.On("podman manifest inspect "+ingest+"@sha256:bb22", single, nil)
	f.On("podman manifest inspect "+ingest+"@sha256:6e62", index("sha256:aa11", "sha256:bb22"), nil)

	s, i, err := Release(f, "podman", "0.1.3")
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != serve || s.Digest != "sha256:3596" || i.Name != ingest || i.Digest != "sha256:6e62" {
		t.Fatalf("serve %+v, ingest %+v; want the index digests sha256:3596 and sha256:6e62", s, i)
	}
}

func TestReleaseDigestOfASinglePlatformImage(t *testing.T) {
	f := run.NewFake()
	for _, img := range []string{serve, ingest} {
		f.On("podman pull --quiet "+img+":0.1.0", []byte("abc\n"), nil)
		f.On("podman manifest inspect "+img+":0.1.0", single, nil)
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

func TestReleaseFailsWithoutTheIndexDigest(t *testing.T) {
	f := run.NewFake()
	f.On("podman pull --quiet "+serve+":0.1.3", []byte("abc\n"), nil)
	f.On("podman manifest inspect "+serve+":0.1.3", index("sha256:0b1e", "sha256:8a04"), nil)
	f.On("podman image inspect --format {{json .RepoDigests}} "+serve+":0.1.3", []byte(`["`+serve+`@sha256:8a04"]`+"\n"), nil)
	f.On("podman manifest inspect "+serve+"@sha256:8a04", single, nil)
	_, _, err := Release(f, "podman", "0.1.3")
	if err == nil || !strings.Contains(err.Error(), serve+":0.1.3") || !strings.Contains(err.Error(), "multi-platform index") {
		t.Fatalf("Release = %v, want a failure naming the image and its index", err)
	}
}

// Scenario: Registry refuses an anonymous pull
func TestPullWithoutLoginAsksForALogin(t *testing.T) {
	f := run.NewFake()
	f.On("podman pull --quiet "+serve+":0.1.0", nil, errors.New("reading manifest 0.1.0: unauthorized: authentication required"))
	_, _, err := Release(f, "podman", "0.1.0")
	if err == nil {
		t.Fatal("Release = nil, want a failure")
	}
	for _, want := range []string{"ghcr.io", "refused an anonymous pull", "public", "podman login ghcr.io", "private"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Release = %v, want it to say %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "the server's images are private") {
		t.Errorf("Release = %v, still says the images are private", err)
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

// Scenario: Public image pulled without a login
func TestEnsurePullsAMissingImageWithoutALogin(t *testing.T) {
	f := run.NewFake()
	ref := ingest + "@sha256:3d6d"
	f.On("podman image inspect --format {{.Id}} "+ref, nil, errors.New("image not known"))
	f.On("podman pull --quiet "+ref, []byte("abc\n"), nil)
	if err := Ensure(f, "podman", "fixtures", ref); err != nil {
		t.Fatal(err)
	}
	if calls := f.Calls(); len(calls) != 2 || calls[1] != "podman pull --quiet "+ref {
		t.Fatalf("calls = %v, want the inspect and one anonymous pull", calls)
	}
}

// Scenario: Registry refuses an anonymous pull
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
	f.On("podman manifest inspect "+serve+":0.1.0", single, nil)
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
