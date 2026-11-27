package oval

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"
)

// dialect is goval-dictionary's dbtype for PostgreSQL.
const dialect = "postgres"

// load runs the database half shared by every goval command
// (commands/fetch-<distro>.go at v0.15.3) around one release's fetch and
// build (design D3):
//
//	NewDB (migrates the oval schema) -> GetFetchMeta -> OutDated check ->
//	UpsertFetchMeta -> fetch -> build -> one InsertOval per root ->
//	LastFetchedAt -> UpsertFetchMeta
//
// Nothing is written before the whole release is fetched and built, so a
// failed fetch or build keeps the release's rows. InsertOval replaces one
// root in one transaction and returns Commit's error, so a failed insert
// keeps that root's earlier rows; a SUSE release's earlier service-pack roots
// in the same load stay replaced (spec scenario "SUSE service pack fails part
// way"). Fedora's load stamps LastFetchedAt too, which its upstream command
// skips.
//
// Upstream ignores ctx, so cancelling stops before a release, not inside one.
// Errors may carry the DSN; ingest redacts every recorded or logged error.
func load(ctx context.Context, sourceDSN string, f *family, rel string, fetch FetchStep) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}

	drv, err := ovaldb.NewDB(dialect, sourceDSN, false, ovaldb.Option{})
	if drv != nil {
		// Upstream's commands never close it.
		defer func() {
			if cerr := drv.CloseDB(); cerr != nil {
				err = errors.Join(err, fmt.Errorf("close oval database: %w", cerr))
			}
		}()
	}
	if err != nil {
		return fmt.Errorf("open oval database: %w", err)
	}

	meta, err := drv.GetFetchMeta()
	if err != nil {
		return fmt.Errorf("read oval fetch metadata: %w", err)
	}
	if meta.OutDated() {
		return fmt.Errorf("oval schema version %d is older than goval-dictionary's %d; drop the oval schema's tables and ingest again", meta.SchemaVersion, models.LatestSchemaVersion)
	}
	// As upstream does: record the schema version before the first insert.
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write oval fetch metadata: %w", err)
	}

	fetched, err := fetch(rel)
	if err != nil {
		return fmt.Errorf("fetch oval %s %s: %w", f.name, rel, err)
	}
	roots, err := f.build(rel, fetched)
	if err != nil {
		return fmt.Errorf("build oval %s %s: %w", f.name, rel, err)
	}
	// Upstream skips a release it does not know without error (Oracle's
	// filter, Amazon's "Skip unknown amazon"); fail it before any write
	// instead (design D6).
	if definitionsFor(f, rel, roots) == 0 {
		return fmt.Errorf("no definitions loaded for %s %s", f.name, rel)
	}
	// Definitions that name no affected package are as empty for a scanner:
	// a vendor's new phrasing builds definitions the converter finds no
	// package in (Ubuntu, O8). The floor is per release, not per definition,
	// because Debian legitimately has definitions without packages (design D7).
	if packagesFor(f, rel, roots) == 0 {
		return fmt.Errorf("no affected packages loaded for %s %s", f.name, rel)
	}

	for i := range roots {
		if err := drv.InsertOval(&roots[i]); err != nil {
			return fmt.Errorf("insert oval %s %s (release %s): %w", f.name, rel, roots[i].OSVersion, err)
		}
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write oval fetch metadata: %w", err)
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
