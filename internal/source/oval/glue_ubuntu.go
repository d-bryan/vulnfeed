package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-ubuntu.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: see glue.go, which lists the changes for every glue_<distro>.go
// file.

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/inconshreveable/log15"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/ubuntu"
)

// buildUbuntu is the build half of commands/fetch-ubuntu.go fetchUbuntu: one
// root per fetched file, its release the file's target. It converts with the
// ported converter (design D15).
func buildUbuntu(_ string, f Fetched) ([]models.Root, error) {
	roots := make([]models.Root, 0, len(f.Files))
	for _, r := range f.Files {
		ovalroot := ubuntu.Root{}
		if err := xml.Unmarshal(r.Body, &ovalroot); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err) //nolint:staticcheck // ST1005: upstream's wording
		}

		log15.Info("Fetched", "File", fileName(r.URL), "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
		ts, err := time.Parse("2006-01-02T15:04:05", ovalroot.Generator.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err) //nolint:staticcheck // ST1005: upstream's wording
		}
		warnIfOld(r.URL, ovalroot.Generator.Timestamp, ts)

		// The ported converter (ubuntu.go; owner decision O8), not
		// ubuntu.ConvertToModel, which reads no package from current feeds.
		defs, tally, err := ubuntuConvertToModel(&ovalroot)
		if err != nil {
			return nil, fmt.Errorf("Failed to convert from OVAL to goval-dictionary model. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
		}
		// One warning per file, where upstream warned per criterion (design
		// D8). The message is upstream's, so a log search still matches.
		if tally.count > 0 {
			log15.Warn("Failed to detect patch status.", "File", fileName(r.URL), "Count", tally.count, "Examples", strings.Join(tally.examples, " | "))
		}
		roots = append(roots, models.Root{
			Family:      ovalconfig.Ubuntu,
			OSVersion:   r.Target,
			Definitions: defs,
			Timestamp:   time.Now(),
		})
	}
	return roots, nil
}
