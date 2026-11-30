package intake

import (
	"strings"
	"testing"
)

const parity31 = `openapi: 3.1.0
info: {title: t, version: 0.1.0}
paths:
  /v1/sources:
    get:
      operationId: listSources
      tags: [meta]
      responses:
        "200": {description: ok}
  /v1/cves/{cveId}:
    get:
      operationId: getCve
      tags: [cve]
      parameters:
        - {name: cveId, in: path, required: true, schema: {type: string}}
      responses:
        "200": {description: ok}
        "404": {description: no}
components:
  schemas:
    Cve:
      type: object
      properties:
        nvd: {type: [array, "null"], items: {type: string}}
`

func as30(s string) string {
	s = strings.Replace(s, "openapi: 3.1.0", "openapi: 3.0.3", 1)
	return strings.Replace(s, `nvd: {type: [array, "null"], items: {type: string}}`, "nvd: {type: array, nullable: true, items: {type: string}}", 1)
}

// Scenario: Converted schema bodies are accepted
func TestSameOperationsAreInParity(t *testing.T) {
	if got := Parity([]byte(parity31), []byte(as30(parity31))); len(got) != 0 {
		t.Fatalf("differences = %q", got)
	}
}

// Scenario: Operation in one file only
func TestOperationInOneFileOnly(t *testing.T) {
	without := strings.Replace(as30(parity31), "  /v1/sources:\n    get:\n      operationId: listSources\n      tags: [meta]\n      responses:\n        \"200\": {description: ok}\n", "", 1)
	got := Parity([]byte(parity31), []byte(without))
	if len(got) != 1 || !strings.HasPrefix(got[0], "openapi.yaml#/paths/~1v1~1sources/get: ") || !strings.Contains(got[0], "listSources") {
		t.Fatalf("differences = %q", got)
	}
}

func TestEachKindOfDifferenceIsReported(t *testing.T) {
	cases := map[string]struct{ from, to, want string }{
		"tag":       {"tags: [cve]", "tags: [cves]", "openapi-3.0.yaml#/paths/~1v1~1cves~1{cveId}/get: "},
		"parameter": {"required: true, schema", "required: false, schema", "parameters"},
		"response":  {"\"404\": {description: no}", "\"422\": {description: no}", "responses"},
		"schema":    {"    Cve:\n", "    CveDetail:\n", "/components/schemas"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := strings.Replace(as30(parity31), c.from, c.to, 1)
			got := Parity([]byte(parity31), []byte(changed))
			if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), c.want) {
				t.Fatalf("differences = %q, want one mentioning %q", got, c.want)
			}
		})
	}
}
