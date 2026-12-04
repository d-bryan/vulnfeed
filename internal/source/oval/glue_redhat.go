package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-redhat.go, Copyright the goval-dictionary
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
	"github.com/vulsio/goval-dictionary/models/redhat"
)

// buildRedHat is the build half of commands/fetch-redhat.go fetchRedHat for
// one release v: its OVAL v2 and frozen v1 files, keyed by file name, go to
// ConvertToModel in upstream's fixed order (v2 first, then v1; a file not
// fetched is an empty root, as upstream passes it), which keeps the first
// definition of each ID and skips unaffected and "** REJECT **" ones. One
// root.
func buildRedHat(v string, f Fetched) ([]models.Root, error) {
	m := map[string]redhat.Root{}
	for _, r := range f.Files {
		ovalroot := redhat.Root{}
		if err := xml.Unmarshal(r.Body, &ovalroot); err != nil {
			return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err) //nolint:staticcheck // ST1005: upstream's wording
		}

		log15.Info("Fetched", "File", fileName(r.URL), "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
		ts, err := time.Parse("2006-01-02T15:04:05", ovalroot.Generator.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err) //nolint:staticcheck // ST1005: upstream's wording
		}
		warnIfOld(r.URL, ovalroot.Generator.Timestamp, ts)

		m[fileName(r.URL)] = ovalroot
	}

	roots := make([]redhat.Root, 0, len(m))
	for _, k := range redhatFiles(v) {
		roots = append(roots, m[k])
	}

	return []models.Root{{
		Family:      ovalconfig.RedHat,
		OSVersion:   v,
		Definitions: redhat.ConvertToModel(v, roots),
		Timestamp:   time.Now(),
	}}, nil
}

// redhatFiles lists the feed file names buildRedHat reads for release v, in
// upstream's fixed order, which decides which copy of a repeated definition
// ID ConvertToModel keeps. captureSources reads the same order.
func redhatFiles(v string) []string {
	return []string{
		fmt.Sprintf("rhel-%s-including-unpatched.oval.xml.bz2", v),
		fmt.Sprintf("rhel-%s-extras-including-unpatched.oval.xml.bz2", v),
		fmt.Sprintf("rhel-%s-supplementary.oval.xml.bz2", v),
		fmt.Sprintf("rhel-%s-els.oval.xml.bz2", v),
		fmt.Sprintf("com.redhat.rhsa-RHEL%s.xml", v),
		fmt.Sprintf("com.redhat.rhsa-RHEL%s-ELS.xml", v),
	}
}
