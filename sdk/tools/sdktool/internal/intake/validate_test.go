package intake

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const validateCmd = "npx --yes @stoplight/spectral-cli@6.17.1 lint -r spec/rules/oas30.spectral.yaml -f json --fail-severity error spec/upstream/openapi-3.0.yaml"

// Scenario: Response without a description
func TestValidate30ReportsSchemaErrors(t *testing.T) {
	f := run.NewFake()
	f.On(validateCmd, []byte(`[{"code":"oas3-schema","message":"\"200\" property must have required property \"description\".","path":["paths","/v1/sources","get","responses","200"],"severity":0}]`), errors.New("exit status 1"))
	var out bytes.Buffer
	err := Validate30(f, "6.17.1", &out)
	if err == nil || !strings.Contains(err.Error(), "spec/upstream/openapi-3.0.yaml") {
		t.Fatalf("Validate30 = %v", err)
	}
	if !strings.Contains(out.String(), "oas3-schema: /paths/~1v1~1sources/get/responses/200: ") {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestValidate30PassesACleanDocument(t *testing.T) {
	f := run.NewFake()
	f.On(validateCmd, []byte("[]\nNo results with a severity of 'error' found!\n"), nil)
	if err := Validate30(f, "6.17.1", &bytes.Buffer{}); err != nil {
		t.Fatalf("Validate30 = %v", err)
	}
}
