package oval

// The glue_<distro>.go files port the body of goval-dictionary v0.15.3
// (tag commit 2f5e347e8c3a) commands/fetch-<distro>.go, Copyright the
// goval-dictionary authors, Apache License 2.0 (licence shipped with the binary).
//
// Each command body is split in two (design D3): the fetcher call becomes the
// family's fetch step (families.go), and everything from parsing the fetched
// files to building each models.Root becomes a pure build step here, which
// TEST-009 drives with sample files. The database half (NewDB, fetch_meta,
// InsertOval) is load.go, shared by every family.
//
// Changes from upstream, and only these: no cobra command, no log.SetLogger
// (log15's root logger is routed into our JSON log), no viper reads; the
// release is an argument; errors use fmt.Errorf with upstream's wording; and
// roots are returned instead of inserted one by one. A family's own changes
// are named in its file: glue_suse.go returns its roots in release order and
// clears each fetched file's Body once parsed (bound-ingest-memory design D2).
// glue_redhat.go moves its file-name list into redhatFiles, which iterates in
// the same order; sources.go reads it too, to capture definitions in the
// order the converter keeps them.

import (
	"strings"
	"time"

	"github.com/inconshreveable/log15"
	"github.com/vulsio/goval-dictionary/models"
)

// buildStep turns one release's fetched files into the roots its load
// inserts. It reads no network and writes nothing, except that it may clear
// the Body of a fetched file it has parsed, to release the raw bytes early
// (bound-ingest-memory design D2); load calls it once per Fetched.
type buildStep func(release string, f Fetched) ([]models.Root, error)

// fileName is the last path segment of a feed URL, as upstream logs it.
func fileName(url string) string {
	return url[strings.LastIndex(url, "/")+1:]
}

// warnIfOld is upstream's three-day staleness warning, unchanged.
func warnIfOld(url, timestamp string, ts time.Time) {
	if ts.Before(time.Now().AddDate(0, 0, -3)) {
		log15.Warn("The fetched OVAL has not been updated for 3 days, the OVAL URL may have changed, please register a GitHub issue.", "GitHub", "https://github.com/vulsio/goval-dictionary/issues", "OVAL", url, "Timestamp", timestamp)
	}
}
