package oval

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/source/oval/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// insertBatch bounds the rows of one build transaction (store.Batcher). It
// is a variable so a test can cross a batch boundary with a small fixture.
var insertBatch = store.DefaultBatch

// loadSummaryMsg is the message of the line each load logs with its counts.
const loadSummaryMsg = "oval definitions stored"

// afterRootWritten, when set, is called after each root's rows are in the
// build, with the root's release; an error fails the load there. It is a
// test seam, nil in production: it lets a test fail a load after some roots
// are written, which no fixture can do through the build.
var afterRootWritten func(osVersion string) error

// StoreItem implements ingest.FileSource: each configured family and
// release is its own item file.
func (s *Source) StoreItem(it ingest.Item) string { return storeItem(it.Family, it.Release) }

// SchemaVersion implements ingest.FileSource.
func (s *Source) SchemaVersion() int { return storeSchemaVersion }

// step returns the family of it and the fetch step that loads it.
func (s *Source) step(it ingest.Item) (*family, FetchStep, error) {
	f := familyByName(it.Family)
	if f == nil {
		return nil, nil, fmt.Errorf("oval family %q is unknown", it.Family)
	}
	fetch, ok := s.steps[f.name]
	if !ok {
		fetch = f.fetch
	}
	if fetch == nil {
		return nil, nil, fmt.Errorf("oval family %s has no fetch step", f.name)
	}
	return f, fetch, nil
}

// LoadFile implements ingest.FileSource: it fetches one family and release,
// builds every root its glue returns, and writes them all into b, which
// ingest publishes as one generation (spec section 3; owner decision O4).
// A failure anywhere, on any root, discards the build, so every root keeps
// its earlier load.
//
// The definitions are captured as published before the build, because
// buildSUSE clears each body it parses. A body that cannot be captured as
// published (errNoSource) still loads, with NULL sources and a warning; any
// other capture error fails the item.
//
// Nothing is written before the whole release is fetched, built and checked:
// at least one definition, at least one affected package, and no definition
// ID twice in a root. goval's fetchers ignore ctx, so cancelling stops
// between steps and between roots, not inside a fetch.
func (s *Source) LoadFile(ctx context.Context, b *store.Build, it ingest.Item) (store.Meta, error) {
	if err := ctx.Err(); err != nil {
		return store.Meta{}, err
	}
	f, fetch, err := s.step(it)
	if err != nil {
		return store.Meta{}, err
	}
	rel := it.Release
	fetched, err := fetch(rel)
	if err != nil {
		return store.Meta{}, fmt.Errorf("fetch oval %s %s: %w", f.name, rel, err)
	}

	sources, err := captureSources(f, rel, fetched)
	switch {
	case errors.Is(err, errNoSource):
		slog.Default().Warn("oval definitions cannot be kept as published; their source is left empty",
			"source", Name, "item", it.String(), "error", err.Error())
		sources = nil
	case err != nil:
		return store.Meta{}, fmt.Errorf("oval %s %s: %w", f.name, rel, err)
	}
	roots, err := f.build(rel, fetched)
	if err != nil {
		return store.Meta{}, fmt.Errorf("build oval %s %s: %w", f.name, rel, err)
	}
	keepBuiltSources(sources, roots)

	// Upstream skips a release it does not know without error (Oracle's
	// filter, Amazon's "Skip unknown amazon"); fail it before any write
	// instead (design D6).
	if definitionsFor(f, rel, roots) == 0 {
		return store.Meta{}, fmt.Errorf("no definitions loaded for %s %s", f.name, rel)
	}
	// Definitions that name no affected package are as empty for a scanner:
	// a vendor's new phrasing builds definitions the converter finds no
	// package in (Ubuntu, O8). The floor is per release, not per definition,
	// because Debian legitimately has definitions without packages (design D7).
	if packagesFor(f, rel, roots) == 0 {
		return store.Meta{}, fmt.Errorf("no affected packages loaded for %s %s", f.name, rel)
	}
	// A root holding a definition ID twice would fail on the definition
	// table's key; fail before any write, naming it (design D4 of
	// fix-oval-read-consistency).
	if err := uniqueDefinitionIDs(f, rel, roots); err != nil {
		return store.Meta{}, err
	}

	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		return store.Meta{}, fmt.Errorf("create the oval tables: %w", err)
	}
	n, err := writeRoots(ctx, b.DB, roots, sources)
	if err != nil {
		return store.Meta{}, fmt.Errorf("oval %s %s: %w", f.name, rel, err)
	}
	return store.Meta{UpstreamVersion: upstreamVersion(), Records: n}, nil
}

// keepBuiltSources deletes the records of every definition no root holds.
// Oracle's one file holds every Oracle Linux release, so its capture holds
// records for the definitions the build drops; the rows are written while
// the roots are still held, so only the kept records should be (the task 7
// note on bound-ingest-memory). A nil map is left as it is.
func keepBuiltSources(sources map[string]sourceRecord, roots []models.Root) {
	if sources == nil {
		return
	}
	built := map[string]bool{}
	for _, r := range roots {
		for _, d := range r.Definitions {
			built[d.DefinitionID] = true
		}
	}
	maps.DeleteFunc(sources, func(id string, _ sourceRecord) bool { return !built[id] })
}

// writeRoots writes every root into db, whose tables schemaSQL created, and
// returns the number of definitions written. For each root, in build order:
// each definition's row, with its source record when sources has one, then
// its packages, deduplicated by (name, arch), then its CVEs, deduplicated by
// ID; then the root's advisory rows by goval's GetAdvisories rules,
// deduplicated by (advisory, CVE).
//
// A CVE ID outside the API's form gets no cve row, since no lookup could
// reach it (spec section 2); it is counted, and the model and the advisory
// rows keep it, as goval's reads do. Each root is dropped once written
// (bound-ingest-memory D3), so a written service pack can be collected while
// the next one is written. Rows go in transactions of at most insertBatch.
// The first error stops it; the caller discards the build.
func writeRoots(ctx context.Context, db *sql.DB, roots []models.Root, sources map[string]sourceRecord) (defs int64, err error) {
	q, err := sqlitedb.Prepare(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("prepare the oval inserts: %w", err)
	}
	defer func() { _ = q.Close() }() // statements on a build that is published or discarded next
	bt := store.NewBatcher(db, insertBatch, q.WithTx)
	defer bt.Rollback()

	var c writeCounts
	var releases []string
	for i := range roots {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		r := &roots[i]
		if err := c.writeRoot(ctx, bt, r, sources); err != nil {
			return 0, fmt.Errorf("write release %s: %w", r.OSVersion, err)
		}
		if afterRootWritten != nil {
			if err := afterRootWritten(r.OSVersion); err != nil {
				return 0, fmt.Errorf("write release %s: %w", r.OSVersion, err)
			}
		}
		releases = append(releases, r.OSVersion)
		roots[i] = models.Root{}
	}
	if err := bt.Commit(); err != nil {
		return 0, err
	}
	// Logged only once every row is in, so a failed load never shows a line
	// that reads as stored definitions.
	slog.Default().Info(loadSummaryMsg, "source", Name, "releases", strings.Join(releases, ","),
		"definitions", c.definitions, "packages", c.packages, "cves", c.cves, "advisories", c.advisories,
		"skipped_cves", c.skippedCves, "without_source", c.withoutSource)
	return c.definitions, nil
}

// writeCounts counts what writeRoots wrote, for its summary line.
type writeCounts struct {
	definitions, packages, cves, advisories, skippedCves int64
	// withoutSource counts the definitions of a capturing family that got
	// no source record. TestCaptureSourcesCoverBuild keeps it at zero for
	// the samples; a real feed that differs shows here.
	withoutSource int64
}

// writeRoot writes one root's rows through bt.
func (c *writeCounts) writeRoot(ctx context.Context, bt *store.Batcher[*sqlitedb.Queries], r *models.Root, sources map[string]sourceRecord) error {
	for j := range r.Definitions {
		d := &r.Definitions[j]
		canonicalOrder(r.Family, d)
		raw, err := json.Marshal(d)
		if err != nil {
			return fmt.Errorf("definition %s: %w", d.DefinitionID, err)
		}
		row := sqlitedb.InsertDefinitionParams{OsVersion: r.OSVersion, DefID: d.DefinitionID, Model: store.Compress(raw)}
		if rec, ok := sources[d.DefinitionID]; ok {
			row.Source, row.SourceSha256 = rec.zstd, sql.NullString{String: rec.sha256, Valid: true}
		} else if sources != nil {
			c.withoutSource++
		}
		tq, err := bt.Row(ctx)
		if err != nil {
			return err
		}
		if err := tq.InsertDefinition(ctx, row); err != nil {
			return fmt.Errorf("insert definition %s: %w", d.DefinitionID, err)
		}
		c.definitions++

		packs := map[[2]string]bool{}
		for _, p := range d.AffectedPacks {
			k := [2]string{p.Name, p.Arch}
			if packs[k] {
				continue
			}
			packs[k] = true
			tq, err := bt.Row(ctx)
			if err != nil {
				return err
			}
			if err := tq.InsertPackage(ctx, sqlitedb.InsertPackageParams{OsVersion: r.OSVersion, Name: p.Name, DefID: d.DefinitionID, Arch: p.Arch}); err != nil {
				return fmt.Errorf("insert package %s (%s) of %s: %w", p.Name, p.Arch, d.DefinitionID, err)
			}
			c.packages++
		}

		cves := map[string]bool{}
		for _, cv := range d.Advisory.Cves {
			if cves[cv.CveID] {
				continue
			}
			cves[cv.CveID] = true
			if !cveid.Valid(cv.CveID) {
				c.skippedCves++
				continue
			}
			tq, err := bt.Row(ctx)
			if err != nil {
				return err
			}
			if err := tq.InsertCve(ctx, sqlitedb.InsertCveParams{OsVersion: r.OSVersion, CveID: cv.CveID, DefID: d.DefinitionID}); err != nil {
				return fmt.Errorf("insert %s of %s: %w", cv.CveID, d.DefinitionID, err)
			}
			c.cves++
		}
	}

	advs := advisoryRows(r.Family, r.Definitions)
	for _, adv := range slices.Sorted(maps.Keys(advs)) {
		seen := map[string]bool{}
		for _, id := range advs[adv] {
			if seen[id] {
				continue
			}
			seen[id] = true
			tq, err := bt.Row(ctx)
			if err != nil {
				return err
			}
			if err := tq.InsertAdvisory(ctx, sqlitedb.InsertAdvisoryParams{OsVersion: r.OSVersion, AdvisoryID: adv, CveID: id}); err != nil {
				return fmt.Errorf("insert advisory %s %s: %w", adv, id, err)
			}
			c.advisories++
		}
	}
	return nil
}

// canonicalOrder sorts, in place, the lists of a definition of goval family
// gfam that the build fills from map iteration, so the stored model does not
// change from one load of the same feed to the next. A list whose order is
// unspecified keeps the converter's order, and is sorted by its natural key
// only where that order also varies (spec section 6). Which lists vary is
// found by TestBuildDeterministic, over every parity release:
//
//   - Red Hat's AffectedPacks: goval's converter collects them through a map
//     (models/redhat collectRedHatPacks);
//   - Fedora's AffectedPacks: the port merges each update's packages across
//     arches through a map (uniqueFedoraPackages);
//   - Fedora's Advisory.Cves: the port deduplicates each update's CVE IDs
//     with goval's fetchutil.UniqueStrings, a map.
//
// Each is sorted by every field. Every other list, and every other family's
// lists, keep the converter's order.
func canonicalOrder(gfam string, d *models.Definition) {
	switch gfam {
	case ovalconfig.RedHat:
		sortPackages(d.AffectedPacks)
	case ovalconfig.Fedora:
		sortPackages(d.AffectedPacks)
		sortCves(d.Advisory.Cves)
	}
}

// sortPackages sorts packs by every field.
func sortPackages(packs []models.Package) {
	slices.SortStableFunc(packs, func(a, b models.Package) int {
		return cmp.Or(
			strings.Compare(a.Name, b.Name),
			strings.Compare(a.ModularityLabel, b.ModularityLabel),
			strings.Compare(a.Arch, b.Arch),
			strings.Compare(a.Version, b.Version),
			compareBool(a.NotFixedYet, b.NotFixedYet),
		)
	})
}

// sortCves sorts cves by every field.
func sortCves(cves []models.Cve) {
	slices.SortStableFunc(cves, func(a, b models.Cve) int {
		return cmp.Or(
			strings.Compare(a.CveID, b.CveID),
			strings.Compare(a.Href, b.Href),
			strings.Compare(a.Cvss2, b.Cvss2),
			strings.Compare(a.Cvss3, b.Cvss3),
			strings.Compare(a.Cwe, b.Cwe),
			strings.Compare(a.Impact, b.Impact),
			strings.Compare(a.Public, b.Public),
		)
	})
}

// compareBool orders false before true.
func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case !a:
		return -1
	}
	return 1
}

// uniqueDefinitionIDs checks that no root of a release's load holds one
// definitionId twice (fix-oval-read-consistency design D4): listOvalByPackage's
// cursor key is a definitionId, unique within a root (ADR-005), and goval
// would store the repeat. The same ID in two roots, such as two SUSE service
// packs, is allowed. It checks every root the build returned, because every
// one is written.
func uniqueDefinitionIDs(f *family, rel string, roots []models.Root) error {
	for _, r := range roots {
		seen := make(map[string]bool, len(r.Definitions))
		for _, d := range r.Definitions {
			if seen[d.DefinitionID] {
				return fmt.Errorf("definition %s appears twice in oval %s %s (release %s)", d.DefinitionID, f.name, rel, r.OSVersion)
			}
			seen[d.DefinitionID] = true
		}
	}
	return nil
}

// definitionsFor counts the definitions roots hold for release rel of f: the
// root whose release is rel and, for a family with service packs and a rel
// with no dot, its <rel>.<n> roots too (design D6, D8).
func definitionsFor(f *family, rel string, roots []models.Root) int {
	n := 0
	for _, r := range releaseRoots(f, rel, roots) {
		n += len(r.Definitions)
	}
	return n
}

// packagesFor counts the affected packages the same roots hold (design D7).
func packagesFor(f *family, rel string, roots []models.Root) int {
	n := 0
	for _, r := range releaseRoots(f, rel, roots) {
		for _, d := range r.Definitions {
			n += len(d.AffectedPacks)
		}
	}
	return n
}

// releaseRoots selects the roots that belong to release rel of f.
func releaseRoots(f *family, rel string, roots []models.Root) []models.Root {
	var out []models.Root
	for _, r := range roots {
		if r.OSVersion == rel || (f.servicePacks && isServicePackOf(r.OSVersion, rel)) {
			out = append(out, r)
		}
	}
	return out
}

// isServicePackOf reports whether release is base's service pack: base has
// no dot, and release is base, a dot and digits (owner decision O1 a).
func isServicePackOf(release, base string) bool {
	if strings.Contains(base, ".") {
		return false
	}
	sp, ok := strings.CutPrefix(release, base+".")
	if !ok || sp == "" {
		return false
	}
	for _, c := range sp {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
