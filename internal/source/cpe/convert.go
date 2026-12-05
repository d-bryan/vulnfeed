package cpe

// This file restates the insert loop of go-cpe-dictionary v0.10.0 (tag
// commit 4c08b72efe18) db/rdb.go RDBDriver.deleteAndInsertCpes, Copyright
// 2016 kotakanbe, Apache License 2.0
// (licence shipped with the binary), and calls its models/models.go
// ConvertToModels unchanged. Changed from upstream: chunks of convertChunk
// entries instead of the batch-size setting; no delete step, because a new
// generation has no old rows; yield in place of tx.Create, so the caller
// writes the rows; each chunk's fetched entries are zeroed once written, so
// the fetched strings can be collected while the load goes on
// (bound-ingest-memory D3); ctx is checked between chunks; and every entry
// is first checked to hold exactly one CPE string that the converter's own
// parser unbinds (checkConvertible), so an entry the converter would crash
// or hang on fails the load as an ordinary error instead. A chunk that converts to no
// rows still fails the load, as gorm's ErrEmptySlice fails upstream's
// tx.Create. TestConvertMatchesUpstream holds both upstream functions to
// their pinned source.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cpe-dictionary/models"
)

// convertHashes are the SHA-256 sums of the go-cpe declarations this file
// restates or calls, keyed as scanHTTPPaths keys them. On a go-cpe bump
// TestConvertMatchesUpstream fails when one changed: review the diff, carry
// it into convertChunks and the count guard (load.go), then update the sums.
var convertHashes = map[string]string{
	"db/rdb.go:RDBDriver.deleteAndInsertCpes": "37d20f01a2d4a1d70c5ca238d0f03ac7c066c2a33eadab2ccda288e19e18142e",
	"models/models.go:ConvertToModels":        "73a1702750856022203229c54511a6a7513bebb093bfb1729e1899193a839922",
}

// errEmptyChunk fails a load whose chunk converted to no rows.
var errEmptyChunk = errors.New("converted to no rows")

// errUnparseable fails a load holding a CPE string upstream's converter
// cannot unbind.
var errUnparseable = errors.New("cannot be parsed")

// unbinder returns the parser upstream's converter unbinds fetchType's
// strings with: naming.UnbindURI for jvn's 2.2 URIs, naming.UnbindFS for
// the others' formatted strings (models/models.go:89-91 at v0.10.0, called
// at :98; held by ConvertToModels' sum in convertHashes). The functions are
// the same ones, from the same pinned knqyf263/go-cpe.
func unbinder(fetchType models.FetchType) func(string) (common.WellFormedName, error) {
	if fetchType == models.JVN {
		return naming.UnbindURI
	}
	return naming.UnbindFS
}

// errNotOneCPE fails a load holding an entry without exactly one CPE string.
var errNotOneCPE = errors.New("does not hold exactly one CPE string")

// checkConvertible fails, before any conversion, on the first entry of
// either list of cpes that upstream's converter cannot survive, naming it:
//
//   - an entry without exactly one CPE string. The converter's collector
//     reads one result per entry (models/models.go:124-130) while a worker
//     sends one per string (:97-120): with two, the extra send can arrive
//     after the collector has returned and closed the channel; with none,
//     the collector waits forever.
//   - a string the converter's parser cannot unbind. Its worker then sends
//     a nil result and a second one (:98-102, no continue), the same late
//     send.
//
// A late send is a "send on closed channel" panic on a worker goroutine,
// which ends the process; a missing one hangs it. Either happens on today's
// PostgreSQL path too (same converter), so no such load succeeds today.
// Refused here, it fails as an ordinary item and other items and sources go
// on (owner default A; ADR-006 skip-and-flag). The rule applies to every
// feed, though at v0.10.0 nvd and jvn build one entry per string
// (fetcher/nvd/nvd.go:52-63, fetcher/jvn/jvn.go:59-64) and only vuls groups
// strings by title (fetcher/vuls/vuls.go:25-37). Titles, strings and the
// parser's error, which repeats the string, are shortened.
func checkConvertible(cpes *models.FetchedCPEs, fetchType models.FetchType) error {
	unbind := unbinder(fetchType)
	for _, list := range [][]models.FetchedCPE{cpes.CPEs, cpes.Deprecated} {
		for _, e := range list {
			if len(e.CPEs) != 1 {
				return fmt.Errorf("entry %q %w: it holds %d CPE strings", shorten(e.Title), errNotOneCPE, len(e.CPEs))
			}
			for _, c := range e.CPEs {
				if _, err := unbind(c); err != nil {
					return fmt.Errorf("CPE %q %w: %s", shorten(c), errUnparseable, shorten(err.Error()))
				}
			}
		}
	}
	return nil
}

// shortenAt is the most bytes of a fetched value an error message repeats.
const shortenAt = 120

// shorten cuts s to at most shortenAt bytes, at a rune boundary, marking
// the cut. A prefix with no rune start at all (invalid UTF-8) is cut at
// shortenAt, so the message still shows the bytes rather than only the mark.
func shorten(s string) string {
	if len(s) <= shortenAt {
		return s
	}
	i := shortenAt
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	if i == 0 {
		i = shortenAt
	}
	return s[:i] + "…"
}

// convert is upstream's converter; a test seam.
var convert = models.ConvertToModels

// convertChunk is the entries one convert call takes. Upstream converts
// batch-size (25) entries a call, and each call leaves `threads` worker
// goroutines parked (util.GenWorkers never closes its channel), so fewer,
// larger calls bound them. For entries holding one CPE each, the converted
// rows are the same set at any chunk size. A variable so a test can cross a
// chunk boundary with a small fixture.
var convertChunk = 5000

// convertChunks converts cpes.CPEs, then cpes.Deprecated, as fetchType, in
// chunks of convertChunk entries, and passes each chunk's rows to yield,
// which writes them. Once yield returns nil, the chunk's entries are set to
// the zero FetchedCPE. It returns the rows converted. ctx is checked before
// each chunk; a chunk that converts to no rows fails with errEmptyChunk,
// naming its place in its list; the first error stops it.
func convertChunks(ctx context.Context, cpes *models.FetchedCPEs, fetchType models.FetchType, yield func([]models.CategorizedCpe) error) (converted int, err error) {
	for _, in := range []struct {
		cpes       []models.FetchedCPE
		deprecated bool
	}{
		{
			cpes:       cpes.CPEs,
			deprecated: false,
		},
		{
			cpes:       cpes.Deprecated,
			deprecated: true,
		},
	} {
		list := "current"
		if in.deprecated {
			list = "deprecated"
		}
		n := 0
		for chunk := range slices.Chunk(in.cpes, convertChunk) {
			n++
			if err := ctx.Err(); err != nil {
				return converted, err
			}
			rows := convert(chunk, fetchType, in.deprecated)
			// Upstream's tx.Create fails on an empty slice (gorm v1.25.7
			// ErrEmptySlice, callbacks/create.go), which fails the whole
			// load; so does this (owner default A).
			if len(rows) == 0 {
				return converted, fmt.Errorf("chunk %d of the %s CPEs (%d entries): %w", n, list, len(chunk), errEmptyChunk)
			}
			if err := yield(rows); err != nil {
				return converted, err
			}
			converted += len(rows)
			clear(chunk)
		}
	}
	return converted, nil
}
