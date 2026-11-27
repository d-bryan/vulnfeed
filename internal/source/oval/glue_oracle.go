package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-oracle.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: see glue.go, which lists the changes for every glue_<distro>.go
// file.

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/inconshreveable/log15"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/oracle"
)

// buildOracle is the build half of commands/fetch-oracle.go fetchOracle for
// one release: elsa-all holds every Oracle Linux release, ConvertToModel
// splits each definition by release, and only the requested release is kept
// (upstream: slices.Contains(args, osVer)). A release the file does not name
// yields no root; Load then fails it (design D6).
func buildOracle(rel string, f Fetched) ([]models.Root, error) {
	var defs []models.Definition
	for _, r := range f.Files {
		ovalroot := oracle.Root{}
		if err := xml.Unmarshal(r.Body, &ovalroot); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err) //nolint:staticcheck // ST1005: upstream's wording
		}
		log15.Info("Fetched", "File", fileName(r.URL), "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
		ts, err := time.Parse("2006-01-02T15:04:05", ovalroot.Generator.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err) //nolint:staticcheck // ST1005: upstream's wording
		}
		warnIfOld(r.URL, ovalroot.Generator.Timestamp, ts)

		for osVer, d := range oracle.ConvertToModel(&ovalroot) {
			if osVer == rel {
				defs = append(defs, d...)
			}
		}
	}

	if defs == nil {
		return nil, nil
	}
	return []models.Root{{
		Family:      ovalconfig.Oracle,
		OSVersion:   rel,
		Definitions: defs,
		Timestamp:   time.Now(),
	}}, nil
}
