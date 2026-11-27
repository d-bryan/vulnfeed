package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-debian.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: see glue.go, which lists the changes for every glue_<distro>.go
// file.

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"time"

	"github.com/inconshreveable/log15"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/debian"
	"golang.org/x/net/html/charset"
)

// buildDebian is the build half of commands/fetch-debian.go fetchDebian: one
// root per fetched file, its release the file's target.
func buildDebian(_ string, f Fetched) ([]models.Root, error) {
	roots := make([]models.Root, 0, len(f.Files))
	for _, r := range f.Files {
		ovalroot := debian.Root{}

		decoder := xml.NewDecoder(bytes.NewReader(r.Body))
		decoder.CharsetReader = charset.NewReaderLabel
		if err := decoder.Decode(&ovalroot); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err) //nolint:staticcheck // ST1005: upstream's wording
		}

		log15.Info("Fetched", "File", fileName(r.URL), "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
		ts, err := time.Parse("2006-01-02T15:04:05.999-07:00", ovalroot.Generator.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err) //nolint:staticcheck // ST1005: upstream's wording
		}
		warnIfOld(r.URL, ovalroot.Generator.Timestamp, ts)

		roots = append(roots, models.Root{
			Family:      ovalconfig.Debian,
			OSVersion:   r.Target,
			Definitions: debian.ConvertToModel(&ovalroot),
			Timestamp:   time.Now(),
		})
	}
	return roots, nil
}
