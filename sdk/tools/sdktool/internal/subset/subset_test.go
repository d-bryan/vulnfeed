package subset

import (
	"errors"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const cmd = "npx --yes @stoplight/spectral-cli@6.17.1 lint -r spec/rules/.spectral.yaml -f json --fail-severity error spec.yaml"

func TestErrorsBecomeOneLineEachAndWarningsPass(t *testing.T) {
	f := run.NewFake()
	out := `[
	 {"code":"vf-one-tag","message":"operation has 0 tags","path":["paths","/v1/cves/{cveId}","get"],"severity":0},
	 {"code":"info-contact","message":"Info object must have contact","path":["info"],"severity":1}
	]`
	f.On(cmd, []byte(out), errors.New("exit status 1"))
	res, err := Check(f, "6.17.1", "spec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) != 1 || res.Errors[0] != "vf-one-tag: /paths/~1v1~1cves~1{cveId}/get: operation has 0 tags" {
		t.Fatalf("Errors = %q", res.Errors)
	}
	if len(res.Warnings) != 1 || !strings.HasPrefix(res.Warnings[0], "info-contact: /info: ") {
		t.Fatalf("Warnings = %q", res.Warnings)
	}
}

// Scenario: Warnings alone do not reject
func TestWarningsOnlyHaveNoErrors(t *testing.T) {
	f := run.NewFake()
	f.On(cmd, []byte(`[{"code":"info-contact","message":"m","path":["info"],"severity":1}]`), nil)
	res, err := Check(f, "6.17.1", "spec.yaml")
	if err != nil || len(res.Errors) != 0 || len(res.Warnings) != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestSpectralThatCannotRunIsAnError(t *testing.T) {
	f := run.NewFake()
	f.On(cmd, []byte("npm ERR! network"), errors.New("exit status 1"))
	if _, err := Check(f, "6.17.1", "spec.yaml"); err == nil {
		t.Fatal("Check = nil error, want a failure when Spectral prints no JSON")
	}
}
