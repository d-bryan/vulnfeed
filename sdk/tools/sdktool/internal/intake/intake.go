// Package intake checks the server's pinned OpenAPI 3.0 file and derives the
// generation input from it (capability spec-intake; add-spec-intake design).
package intake

import (
	"fmt"
	"io"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/subset"
)

// Repository paths, relative to the root.
const (
	Upstream31 = "spec/upstream/openapi.yaml"
	Upstream30 = "spec/upstream/openapi-3.0.yaml"
	Derived    = "spec/derived/openapi-3.0.yaml"
	Ruleset30  = "spec/rules/oas30.spectral.yaml"
)

// Validate30 validates the pinned 3.0 file as OpenAPI 3.0 with Spectral (design D2).
func Validate30(r run.Runner, spectralVersion string, stdout io.Writer) error {
	const sub = "validate30"
	res, err := subset.CheckWith(r, spectralVersion, Ruleset30, Upstream30)
	if err != nil {
		return cli.Fail(sub, Upstream30, err.Error())
	}
	if len(res.Errors) == 0 {
		return nil
	}
	if err := writeLines(stdout, res.Errors); err != nil {
		return cli.Fail(sub, "stdout", err.Error())
	}
	return cli.Fail(sub, Upstream30, fmt.Sprintf("not a valid OpenAPI 3.0 document: %d error(s)", len(res.Errors)))
}

func writeLines(w io.Writer, lines []string) error {
	_, err := io.WriteString(w, strings.Join(lines, "\n")+"\n")
	return err
}
