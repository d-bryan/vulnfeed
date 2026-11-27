package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-fedora.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: see glue.go, which lists the changes for every glue_<distro>.go
// file.

import (
	"fmt"
	"time"

	"github.com/inconshreveable/log15"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/fedora"
)

// buildFedora is the build half of commands/fetch-fedora.go fetchFedora for
// one release: the ported fetcher (fedora.go) returns its merged security
// updates, and one root is ConvertToModel of them. Nothing fetched (a
// release the fetcher skips) builds no root, and Load fails the item (design
// D6).
func buildFedora(rel string, f Fetched) ([]models.Root, error) {
	if f.Fedora == nil {
		return nil, nil
	}
	root := models.Root{
		Family:      ovalconfig.Fedora,
		OSVersion:   rel,
		Definitions: fedora.ConvertToModel(f.Fedora),
		Timestamp:   time.Now(),
	}
	log15.Info(fmt.Sprintf("%d CVEs for Fedora %s. Inserting to DB", len(root.Definitions), rel))
	return []models.Root{root}, nil
}
