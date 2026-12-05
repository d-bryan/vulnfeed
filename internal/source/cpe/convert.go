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
// (bound-ingest-memory D3); ctx is checked between chunks; and every CPE
// string is first unbound with the converter's own parser (checkParseable),
// so one it cannot parse fails the load as an ordinary error instead of
// panicking the process inside the converter. A chunk that converts to no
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

// checkParseable unbinds every CPE string of both lists of cpes as
// upstream's converter would, and fails on the first that does not parse,
// naming it. It runs before any conversion because the converter cannot
// survive one: on an unbind error its worker sends a nil result and then a
// second one (models/models.go:98-102, no continue), which can arrive after
// the collector has returned and closed the channel, a "send on closed
// channel" panic on a worker goroutine that ends the process. Refused here,
// such a load fails as an ordinary item (owner default A; ADR-006). Both the
// string and the parser's error, which repeats it, are shortened.
func checkParseable(cpes *models.FetchedCPEs, fetchType models.FetchType) error {
	unbind := unbinder(fetchType)
	for _, list := range [][]models.FetchedCPE{cpes.CPEs, cpes.Deprecated} {
		for _, e := range list {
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
// the cut.
func shorten(s string) string {
	if len(s) <= shortenAt {
		return s
	}
	i := shortenAt
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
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
