package oval

import (
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/amazon"
)

// buildAmazon is the build half of commands/fetch-amazon.go fetchAmazon for
// one release: upstream's fetcher has already decoded and merged the
// release's updateinfo (core, plus livepatch for 2023 and the extras topics
// for 2), so one root is ConvertToModel of it. Upstream's fetcher skips an
// unknown release without error, leaving no updateinfo: then there is no
// root, and Load fails the item (design D6).
func buildAmazon(rel string, f Fetched) ([]models.Root, error) {
	if f.Amazon == nil {
		return nil, nil
	}
	return []models.Root{{
		Family:      ovalconfig.Amazon,
		OSVersion:   rel,
		Definitions: amazon.ConvertToModel(f.Amazon),
		Timestamp:   time.Now(),
	}}, nil
}
