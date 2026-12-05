package cve

// This file restates the fetch loops of go-cve-dictionary v0.16.2 (tag
// commit 17c1697f8067) db/rdb.go RDBDriver.InsertNvd, RDBDriver.InsertMitre
// and RDBDriver.InsertJvn, Copyright 2016 kotakanbe, Apache License 2.0
// (licence shipped with the binary), and calls its fetchers unchanged.
// Changed from upstream: emit replaces insertNvd, insertMitre and insertJvn,
// so the caller writes the records; the delete step and the transaction
// are gone, because a new generation has no old rows; the years are always
// every year to this one (the years argument and the batch-size check are
// gone); a JVN year's records are emitted in key order, not map order; each
// NVD record carries its published file's bytes; each record is zeroed once
// emitted, so the converted years are not all held at once
// (bound-ingest-memory D3); and ctx is checked before each step's first fetch, between years and
// between records.
// seqStep and fortinetAll restate the record loops of
// RDBDriver.InsertVulncheck, InsertEuvd, InsertCisco, InsertPaloalto and
// InsertFortinet: every record is kept, and the first error one of the
// four iterators yields fails the step.
// TestPortMatchesUpstream holds these eight loops to their pinned source.
//
// Ruling F13: upstream's nvd.Convert and mitre.Convert run convertToModel
// on worker goroutines and give up after ten minutes, closing the channels
// those workers still send on. A panic in a worker, or that timeout, ends
// the process outside the ingest run's recover, as it does today on
// PostgreSQL. No input known to panic has been found, so nothing here
// pre-validates the trees; revisit if one is.

import (
	"context"
	"fmt"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/vulsio/go-cve-dictionary/fetcher/cisco"
	"github.com/vulsio/go-cve-dictionary/fetcher/euvd"
	"github.com/vulsio/go-cve-dictionary/fetcher/fortinet"
	"github.com/vulsio/go-cve-dictionary/fetcher/jvn"
	"github.com/vulsio/go-cve-dictionary/fetcher/mitre"
	"github.com/vulsio/go-cve-dictionary/fetcher/nvd"
	"github.com/vulsio/go-cve-dictionary/fetcher/paloalto"
	"github.com/vulsio/go-cve-dictionary/fetcher/vulncheck"
	cvelog "github.com/vulsio/go-cve-dictionary/log"
	"github.com/vulsio/go-cve-dictionary/models"
)

// Emit hands one upstream model, by value, to the writer, with the bytes it
// was converted from (nvd only; nil otherwise, or when they cannot be read).
type Emit func(rec any, source []byte) error

// FetchStep fetches one whole feed and emits each of its records.
type FetchStep func(ctx context.Context, emit Emit) error

// The upstream functions the steps call. Tests replace them so that steps
// run without the network; TestDefaultStepsAreUpstream holds each default.
var (
	nvdFetch        = nvd.Fetch
	nvdConvert      = nvd.Convert
	mitreFetch      = mitre.Fetch
	mitreConvert    = mitre.Convert
	jvnFetchConvert = jvn.FetchConvert
	vulncheckFetch  = vulncheck.FetchConvert
	euvdFetch       = euvd.FetchConvert
	ciscoFetch      = cisco.FetchConvert
	paloaltoFetch   = paloalto.FetchConvert
	fortinetFetch   = fortinet.FetchConvert
	thisYear        = func() int { return time.Now().Year() }
)

// defaultSteps maps each feed to its step, as upstream's commands/fetch<feed>.go
// runs it at v0.16.2 with no years given. The iterator steps read their seam
// inside a closure, at call time, so that a test's swap takes effect.
var defaultSteps = map[string]FetchStep{
	// GHCR vuls-data-db:vuls-data-raw-nvd-api-cve.
	FeedNVD: nvdYears,
	// GHCR vuls-data-db:vuls-data-raw-vulncheck-nist-nvd2.
	FeedVulnCheck: seqStep(func() (iter.Seq2[models.Vulncheck, error], error) { return vulncheckFetch(nil) }),
	// GHCR vuls-data-db:vuls-data-raw-enisa-euvd-list.
	FeedEUVD: seqStep(func() (iter.Seq2[models.Euvd, error], error) { return euvdFetch(nil) }),
	// GHCR vuls-data-db:vuls-data-raw-cisco-json.
	FeedCisco: seqStep(func() (iter.Seq2[models.Cisco, error], error) { return ciscoFetch() }),
	// GHCR vuls-data-db:vuls-data-raw-paloalto-json.
	FeedPaloAlto: seqStep(func() (iter.Seq2[models.Paloalto, error], error) { return paloaltoFetch() }),
	// GitHub archive CVEProject/cvelistV5.
	FeedMitre: mitreYears,
	// GitHub archive vulsio/vuls-data-raw-fortinet.
	FeedFortinet: fortinetAll,
	// jvndb.jvn.jp RSS.
	FeedJVN: jvnYears,
}

// nvdDir is the directory nvd.Convert reads under the fetched tree, which
// holds <year>/<CveID>.json.
const nvdDir = "vuls-data-raw-nvd-api-cve"

// yearsFrom lists every year from first to thisYear(), as the Insert*
// loops build them when no years are given.
func yearsFrom(first int) []string {
	var out []string
	for y := first; y <= thisYear(); y++ {
		out = append(out, strconv.Itoa(y))
	}
	return out
}

// nvdYears is the loop of RDBDriver.InsertNvd. A Rejected item never
// reaches emit: nvd.Convert drops it.
func nvdYears(ctx context.Context, emit Emit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cvelog.Infof("Fetching CVE information from NVD.")
	dir, err := nvdFetch()
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	for _, year := range yearsFrom(1999) {
		if err := ctx.Err(); err != nil {
			return err
		}
		cvelog.Infof("Fetching CVE information from NVD(%s).", year)
		cves, err := nvdConvert(dir, year)
		if err != nil {
			return fmt.Errorf("convert %s: %w", year, err)
		}
		if err := emitNvdYear(ctx, emit, filepath.Join(dir, nvdDir, year), cves); err != nil {
			return err
		}
	}
	return nil
}

// emitNvdYear emits one year's records, each with the bytes of
// <yearDir>/<CveID>.json, or nil when that file cannot be read (Review
// focus 5): the writer stores nil and warns, and the load goes on. The file
// is read through an os.Root, so a CveID naming a path outside the year's
// directory reads nothing.
func emitNvdYear(ctx context.Context, emit Emit, yearDir string, cves []models.Nvd) error {
	source := func(models.Nvd) []byte { return nil }
	if root, err := os.OpenRoot(yearDir); err == nil {
		defer func() { _ = root.Close() }()
		source = func(c models.Nvd) []byte {
			b, err := root.ReadFile(c.CveID + ".json")
			if err != nil {
				return nil
			}
			return b
		}
	}
	return emitEach(ctx, emit, cves, source)
}

// mitreYears is the loop of RDBDriver.InsertMitre.
func mitreYears(ctx context.Context, emit Emit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cvelog.Infof("Fetching CVE information from MITRE.")
	dir, err := mitreFetch()
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	for _, year := range yearsFrom(1999) {
		if err := ctx.Err(); err != nil {
			return err
		}
		cvelog.Infof("Fetching CVE information from MITRE(%s).", year)
		cves, err := mitreConvert(dir, year)
		if err != nil {
			return fmt.Errorf("convert %s: %w", year, err)
		}
		if err := emitEach(ctx, emit, cves, nil); err != nil {
			return err
		}
	}
	return nil
}

// jvnYears is the loop of RDBDriver.InsertJvn: the recent and modified
// feeds are merged into each year's entries by jvn.FetchConvert (a later
// LastModifiedDate wins), and a year's entries are emitted, and dropped,
// once that year is fetched. Entries the recent and modified feeds file
// under a year outside 1998 to this year are never emitted, as upstream.
func jvnYears(ctx context.Context, emit Emit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// {"year": {"JVNID#CVE-ID": Jvn}}
	uniq := map[string]map[string]models.Jvn{}
	cvelog.Infof("Fetching CVE information from JVN(recent, modified).")
	if err := jvnFetchConvert(uniq, []string{"recent", "modified"}); err != nil {
		return fmt.Errorf("fetch recent, modified: %w", err)
	}

	for _, year := range yearsFrom(1998) {
		if err := ctx.Err(); err != nil {
			return err
		}
		cvelog.Infof("Fetching CVE information from JVN(%s).", year)
		if err := jvnFetchConvert(uniq, []string{year}); err != nil {
			return fmt.Errorf("fetch %s: %w", year, err)
		}
		byKey := uniq[year]
		delete(uniq, year)
		cves := make([]models.Jvn, 0, len(byKey))
		for _, k := range slices.Sorted(maps.Keys(byKey)) {
			cves = append(cves, byKey[k])
		}
		if err := emitEach(ctx, emit, cves, nil); err != nil {
			return err
		}
	}
	return nil
}

// fortinetAll emits each advisory fortinet.FetchConvert returns.
func fortinetAll(ctx context.Context, emit Emit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	advs, err := fortinetFetch()
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	return emitEach(ctx, emit, advs, nil)
}

// seqStep emits each record of the sequence fetch returns, stopping at the
// first error it yields. Leaving the range stops the sequence, which runs
// its own cleanup (the upstream iterators remove their downloaded trees).
func seqStep[T any](fetch func() (iter.Seq2[T, error], error)) FetchStep {
	return func(ctx context.Context, emit Emit) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		seq, err := fetch()
		if err != nil {
			return fmt.Errorf("fetch: %w", err)
		}
		for rec, err := range seq {
			if err != nil {
				return fmt.Errorf("fetch: %w", err)
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := emit(rec, nil); err != nil {
				return err
			}
		}
		return nil
	}
}

// emitEach emits recs in order, with source's bytes for each (nil source:
// none), and zeroes each element once emitted so that the slice no longer
// holds what the writer has flushed (bound-ingest-memory D3).
func emitEach[T any](ctx context.Context, emit Emit, recs []T, source func(T) []byte) error {
	var zero T
	for i := range recs {
		if err := ctx.Err(); err != nil {
			return err
		}
		var src []byte
		if source != nil {
			src = source(recs[i])
		}
		if err := emit(recs[i], src); err != nil {
			return err
		}
		recs[i] = zero
	}
	return nil
}
