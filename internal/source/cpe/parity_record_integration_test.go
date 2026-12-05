//go:build integration

package cpe

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// TestRecordParity records, for each parity scenario, the API's answer to
// every parity seed with the scenario's feeds loaded into PostgreSQL through
// today's Source.Load, in testdata/parity/<scenario>.golden. It walks every
// paged answer through nextCursor and records each page under its full
// path. It is a one-shot recorder and runs only with
// VULNFEED_RECORD_PARITY=1: the goldens are evidence of the PostgreSQL path,
// so an ordinary run must never rewrite them.
func TestRecordParity(t *testing.T) {
	if os.Getenv("VULNFEED_RECORD_PARITY") != "1" {
		t.Skip("set VULNFEED_RECORD_PARITY=1 to re-record testdata/parity")
	}
	seeds := paritySeeds(t)
	dir := filepath.Join("testdata", "parity")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, sc := range parityScenarios {
		t.Run(sc.Name, func(t *testing.T) {
			pg, sourceDSN := loadDB(t)
			for _, feed := range sc.Loaded {
				step := func(drv cpedb.DB) (int, error) {
					cpes := parityFeed(feed)
					return len(cpes.CPEs) + len(cpes.Deprecated), drv.InsertCpes(fetchTypes[feed], cpes)
				}
				src := NewSource(sc.Feeds, WithLoadSteps(map[string]LoadStep{feed: step}))
				if err := src.Load(context.Background(), sourceDSN, ingest.Item{Feed: feed}); err != nil {
					t.Fatalf("load %s: %v", feed, err)
				}
			}
			s, err := NewStore(pg.ServeDSN, sc.Feeds, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(s.Close)
			h := cpeHandler(t, s)

			var lines []string
			statuses := map[int]int{}
			for _, seed := range seeds {
				path := seed
				for pages := 0; ; pages++ {
					if pages == 10_000 {
						t.Fatalf("%s: the walk did not end", seed)
					}
					status, body := parityGet(t, h, path)
					statuses[status]++
					lines = append(lines, path+"\t"+strconv.Itoa(status)+"\t"+string(body))
					next := parityNextCursor(t, path, status, body)
					if next == "" {
						break
					}
					path = parityWithCursor(t, seed, next)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, sc.Name+".golden"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s.golden: %d lines, statuses %v", sc.Name, len(lines), statuses)
		})
	}
}
