package oval

import (
	"fmt"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/alpine"
	yaml "gopkg.in/yaml.v2"
)

// buildAlpine is the build half of commands/fetch-alpine.go fetchAlpine:
// each release's main.yaml and community.yaml merge into one root, in the
// order fetched. Upstream reads no timestamp from secdb files.
func buildAlpine(_ string, f Fetched) ([]models.Root, error) {
	var order []string
	osVerDefs := map[string][]models.Definition{}
	for _, r := range f.Files {
		var secdb alpine.SecDB
		if err := yaml.Unmarshal(r.Body, &secdb); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
		}
		if _, ok := osVerDefs[r.Target]; !ok {
			order = append(order, r.Target)
		}
		osVerDefs[r.Target] = append(osVerDefs[r.Target], alpine.ConvertToModel(&secdb)...)
	}

	roots := make([]models.Root, 0, len(order))
	for _, osVer := range order {
		roots = append(roots, models.Root{
			Family:      ovalconfig.Alpine,
			OSVersion:   osVer,
			Definitions: osVerDefs[osVer],
			Timestamp:   time.Now(),
		})
	}
	return roots, nil
}
