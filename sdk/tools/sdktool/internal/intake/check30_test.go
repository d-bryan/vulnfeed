package intake

import (
	"reflect"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/testutil"
)

const clean30 = `openapi: 3.0.3
info: {title: t, version: 0.1.0}
paths: {}
components:
  schemas:
    Cve:
      type: object
      properties:
        const: {type: string}
        nvd: {type: array, nullable: true, items: {type: string}}
        score: {type: number, minimum: 0, exclusiveMinimum: true}
      example: {const: x}
`

func TestCleanDocumentHasNoFindings(t *testing.T) {
	if got := Check30([]byte(clean30)); len(got) != 0 {
		t.Fatalf("findings = %q", got)
	}
}

func TestEachLeftoverIsReportedWithItsPointer(t *testing.T) {
	cases := map[string]struct {
		doc  string
		want string
	}{
		"3.1 version": {strings.Replace(clean30, "openapi: 3.0.3", "openapi: 3.1.0", 1), "/openapi: "},
		// Scenario: Leftover type list
		"type list": {strings.Replace(clean30, "nvd: {type: array, nullable: true,", "nvd: {type: [integer, 'null'],", 1), "/components/schemas/Cve/properties/nvd/type: "},
		"const":     {strings.Replace(clean30, "score: {type: number,", "score: {type: number, const: 1,", 1), "/components/schemas/Cve/properties/score/const: "},
		"examples":  {strings.Replace(clean30, "      example: {const: x}", "      examples: [{a: 1}, {a: 2}]", 1), "/components/schemas/Cve/examples: "},
		"exclusive": {strings.Replace(clean30, "exclusiveMinimum: true", "exclusiveMinimum: 0", 1), "/components/schemas/Cve/properties/score/exclusiveMinimum: "},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := Check30([]byte(c.doc))
			if len(got) != 1 || !strings.HasPrefix(got[0], c.want) {
				t.Fatalf("findings = %q, want one starting %q", got, c.want)
			}
		})
	}
}

func TestFindingsAreSortedAndReproducible(t *testing.T) {
	doc := strings.Replace(strings.Replace(clean30, "openapi: 3.0.3", "openapi: 3.1.0", 1), "exclusiveMinimum: true", "exclusiveMinimum: 0", 1)
	first := testutil.Twice(t, func() ([]byte, error) {
		return []byte(strings.Join(Check30([]byte(doc)), "\n")), nil
	})
	lines := strings.Split(string(first), "\n")
	sorted := append([]string(nil), lines...)
	sortStrings(sorted)
	if !reflect.DeepEqual(lines, sorted) {
		t.Fatalf("findings not sorted: %q", lines)
	}
}
