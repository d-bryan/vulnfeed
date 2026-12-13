package oval

// This file ports the body of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) commands/fetch-suse.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: see glue.go, which lists the changes for every glue_<distro>.go
// file.

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/inconshreveable/log15"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/suse"
)

// buildSUSE returns the build half of commands/fetch-suse.go fetchSUSE for
// one SUSE family (goval's family string, such as
// "suse.linux.enterprise.server"). ConvertToModel splits a file into one
// root per release it names: SLES 15's file holds 15 and 15.1 to 15.7, one
// per service pack (06-ARCHITECTURE.md, release matrix).
//
// Two changes from upstream. The roots come back in release order (15,
// 15.1, ..., 15.10), where upstream inserts them in map order, so a load
// that fails part way leaves a predictable set of service packs replaced
// (spec oval-source, scenario "SUSE service pack fails part way"). And each
// fetched file's Body is cleared once parsed, so SLES 15's raw XML is not
// live while ConvertToModel runs (bound-ingest-memory design D2).
func buildSUSE(suseType string) buildStep {
	return func(_ string, f Fetched) ([]models.Root, error) {
		var roots []models.Root
		for i := range f.Files {
			r := f.Files[i]
			ovalroot := suse.Root{}
			if err := xml.Unmarshal(r.Body, &ovalroot); err != nil {
				return nil, fmt.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err) //nolint:staticcheck // ST1005: upstream's wording
			}
			// Drop the raw XML before the converter builds the roots
			// (bound-ingest-memory design D2): f.Files shares its array
			// with the caller's Fetched, so clear the element too.
			f.Files[i].Body = nil
			r.Body = nil
			filename := fileName(r.URL)
			log15.Info("Fetched", "File", filename, "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
			ts, err := time.Parse("2006-01-02T15:04:05", ovalroot.Generator.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err) //nolint:staticcheck // ST1005: upstream's wording
			}
			warnIfOld(r.URL, ovalroot.Generator.Timestamp, ts)

			osVerDefs, err := suse.ConvertToModel(filename, &ovalroot)
			if err != nil {
				return nil, fmt.Errorf("Failed to convert from OVAL to goval-dictionary model. err: %w", err) //nolint:staticcheck // ST1005: upstream's wording
			}
			for osVer, defs := range osVerDefs {
				roots = append(roots, models.Root{
					Family:      suseType,
					OSVersion:   osVer,
					Definitions: defs,
					Timestamp:   time.Now(),
				})
			}
		}
		slices.SortStableFunc(roots, func(a, b models.Root) int { return compareRelease(a.OSVersion, b.OSVersion) })
		return roots, nil
	}
}

// compareRelease orders dot-separated releases numerically, part by part:
// 15 < 15.1 < 15.2 < 15.10. A part that is not a number sorts by text after
// the numbers.
func compareRelease(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		an, aerr := strconv.Atoi(as[i])
		bn, berr := strconv.Atoi(bs[i])
		switch {
		case aerr == nil && berr == nil:
			if c := cmp.Compare(an, bn); c != 0 {
				return c
			}
		case aerr == nil:
			return -1
		case berr == nil:
			return 1
		default:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	return cmp.Compare(len(as), len(bs))
}
