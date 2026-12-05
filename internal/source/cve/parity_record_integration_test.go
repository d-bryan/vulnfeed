//go:build integration

package cve

// insertNvd, insertJvn and insertMitre below copy the functions of the same
// names in go-cve-dictionary v0.16.2 db/rdb.go, Copyright 2016 kotakanbe,
// Apache License 2.0 (licence shipped with the binary). Changed from
// upstream: no progress bar, and errors are wrapped with fmt.Errorf instead
// of xerrors. The Omit calls, the chunked CPE creates and the per-product
// and per-version MITRE creates are upstream's, so the goldens record the
// rows upstream writes (ruling F9).

import (
	"fmt"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// parityBatchSize is the batch-size ingest.SetUpstreamSettings sets, which
// upstream's InsertNvd and InsertJvn pass to insertNvd and insertJvn.
const parityBatchSize = 25

// parityFetchedAt is the LastFetchedAt every scenario stamps, so the list
// cache has a stamp and nothing in a golden depends on the clock.
var parityFetchedAt = time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)

// TestRecordParity records, for each parity scenario, the API's answer to
// every parity seed with the scenario's feeds loaded into PostgreSQL, in
// testdata/parity/<scenario>.golden. It walks every paged answer through
// nextCursor and records each page under its full request line. It is a
// one-shot recorder and runs only with VULNFEED_RECORD_PARITY=1: the
// goldens are evidence of the PostgreSQL path, so an ordinary run must
// never rewrite them.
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
			// NewDB migrates the cve schema, as every load's first step does.
			drv, err := cvedb.NewDB(dialect, sourceDSN, false, cvedb.Option{})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = drv.CloseDB() })
			for _, feed := range sc.Loaded {
				parityLoad(t, drv, sourceDSN, feed)
			}
			if len(sc.Loaded) > 0 {
				meta, err := drv.GetFetchMeta()
				if err != nil {
					t.Fatal(err)
				}
				meta.LastFetchedAt = parityFetchedAt
				if err := drv.UpsertFetchMeta(meta); err != nil {
					t.Fatal(err)
				}
			}

			s, err := NewStore(pg.ServeDSN, sc.Feeds, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(s.Close)
			h := cveHandler(t, s)

			var lines []string
			statuses := map[int]int{}
			for _, seed := range seeds {
				line := seed
				for pages := 0; ; pages++ {
					if pages == 10_000 {
						t.Fatalf("%s: the walk did not end", seed)
					}
					status, body := parityDo(t, h, line)
					statuses[status]++
					lines = append(lines, line+"\t"+strconv.Itoa(status)+"\t"+string(body))
					next := parityNextCursor(t, line, status, body)
					if next == "" {
						break
					}
					line = parityWithCursor(t, seed, next)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, sc.Name+".golden"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Logf("%s.golden: %d lines, statuses %v", sc.Name, len(lines), statuses)
		})
	}
}

// parityLoad loads one feed's parity fixtures as today's load steps do:
// through upstream's exported Insert* for the feeds fetched as an iterator
// or a slice, and through gormInsert for nvd, mitre and jvn, whose Insert*
// download.
func parityLoad(t *testing.T, drv cvedb.DB, sourceDSN, feed string) {
	t.Helper()
	var err error
	switch feed {
	case FeedNVD:
		gormInsert(t, sourceDSN, parityAnys(parityNvd(t)))
	case FeedMitre:
		gormInsert(t, sourceDSN, parityAnys(parityMitre(t)))
	case FeedJVN:
		gormInsert(t, sourceDSN, parityRecords(feed))
	case FeedVulnCheck:
		err = drv.InsertVulncheck(paritySeq[models.Vulncheck](parityRecords(feed)))
	case FeedEUVD:
		err = drv.InsertEuvd(paritySeq[models.Euvd](parityRecords(feed)))
	case FeedCisco:
		err = drv.InsertCisco(paritySeq[models.Cisco](parityRecords(feed)))
	case FeedPaloAlto:
		err = drv.InsertPaloalto(paritySeq[models.Paloalto](parityRecords(feed)))
	case FeedFortinet:
		var advs []models.Fortinet
		for _, r := range parityRecords(feed) {
			advs = append(advs, r.(models.Fortinet))
		}
		err = drv.InsertFortinet(advs)
	default:
		t.Fatalf("no parity load for feed %q", feed)
	}
	if err != nil {
		t.Fatalf("load %s: %v", feed, err)
	}
}

// paritySeq yields recs, each a T, as a fetcher's iterator does.
func paritySeq[T any](recs []any) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for _, r := range recs {
			if !yield(r.(T), nil) {
				return
			}
		}
	}
}

// gormInsert writes records, all models.Nvd, models.Mitre or models.Jvn,
// through GORM on the ingest role's DSN with upstream's insertNvd,
// insertMitre or insertJvn, in one transaction, as InsertNvd, InsertMitre
// and InsertJvn do once they have fetched. GORM is opened as upstream's
// OpenDB opens it for PostgreSQL.
func gormInsert(t *testing.T, sourceDSN string, records []any) {
	t.Helper()
	conn, err := gorm.Open(postgres.Open(sourceDSN), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := conn.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	var nvds []models.Nvd
	var mitres []models.Mitre
	var jvns []models.Jvn
	for _, r := range records {
		switch r := r.(type) {
		case models.Nvd:
			nvds = append(nvds, r)
		case models.Mitre:
			mitres = append(mitres, r)
		case models.Jvn:
			jvns = append(jvns, r)
		default:
			t.Fatalf("gormInsert: %T is not an NVD, MITRE or JVN record", r)
		}
	}
	if err := conn.Transaction(func(tx *gorm.DB) error {
		if err := insertNvd(tx, nvds, parityBatchSize); err != nil {
			return err
		}
		if err := insertMitre(tx, mitres, parityBatchSize); err != nil {
			return err
		}
		return insertJvn(tx, jvns, parityBatchSize)
	}); err != nil {
		t.Fatal(err)
	}
}

func insertNvd(tx *gorm.DB, cves []models.Nvd, batchSize int) error {
	for _, cve := range cves {
		if err := tx.Omit("Cpes").Create(&cve).Error; err != nil {
			return fmt.Errorf("Failed to insert. err: %w", err)
		}

		for i := range cve.Cpes {
			cve.Cpes[i].NvdID = uint(cve.ID) //nolint:gosec // G115: upstream's conversion; PostgreSQL IDs are positive
		}

		for chunk := range slices.Chunk(cve.Cpes, batchSize) {
			if err := tx.Create(chunk).Error; err != nil {
				return fmt.Errorf("Failed to insert. err: %w", err)
			}
		}
	}

	return nil
}

func insertJvn(tx *gorm.DB, cves []models.Jvn, batchSize int) error {
	for _, cve := range cves {
		if err := tx.Omit("Cpes").Create(&cve).Error; err != nil {
			return fmt.Errorf("Failed to insert. err: %w", err)
		}

		for i := range cve.Cpes {
			cve.Cpes[i].JvnID = uint(cve.ID) //nolint:gosec // G115: upstream's conversion; PostgreSQL IDs are positive
		}

		for chunk := range slices.Chunk(cve.Cpes, batchSize) {
			if err := tx.Create(chunk).Error; err != nil {
				return fmt.Errorf("Failed to insert. err: %w", err)
			}
		}
	}

	return nil
}

func insertMitre(tx *gorm.DB, cves []models.Mitre, _ int) error {
	for _, cve := range cves {
		if err := tx.Omit("Containers.Affected").Create(&cve).Error; err != nil {
			return fmt.Errorf("Failed to insert. err: %w", err)
		}

		for _, c := range cve.Containers {
			for _, a := range c.Affected {
				a.MitreContainerID = uint(c.ID) //nolint:gosec // G115: upstream's conversion; PostgreSQL IDs are positive
				if err := tx.Omit("Versions").Create(&a).Error; err != nil {
					return fmt.Errorf("Failed to insert. err: %w", err)
				}

				for _, v := range a.Versions {
					v.MitreProductID = uint(a.ID) //nolint:gosec // G115: upstream's conversion; PostgreSQL IDs are positive
					if err := tx.Create(&v).Error; err != nil {
						return fmt.Errorf("Failed to insert. err: %w", err)
					}
				}
			}
		}
	}

	return nil
}
