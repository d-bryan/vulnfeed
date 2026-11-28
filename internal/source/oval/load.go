package oval

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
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
//	UpsertFetchMeta -> fetch -> build -> checks -> one InsertOval per root ->
//	delete orphan components -> LastFetchedAt -> UpsertFetchMeta
//
// Nothing is written before the whole release is fetched, built and checked
// (at least one definition; no definition ID twice in a root), so a failed
// fetch, build or check keeps the release's rows. InsertOval replaces one
// root in one transaction and returns Commit's error, so a failed insert
// keeps that root's earlier rows; a SUSE release's earlier service-pack roots
// in the same load stay replaced (spec scenario "SUSE service pack fails part
// way"). Fedora's load stamps LastFetchedAt too, which its upstream command
// skips.
//
// After the inserts, load deletes the components a reload left behind
// (deleteOrphanComponents). A failure there fails the item, as a failed
// UpsertFetchMeta after the inserts does; the roots stay replaced.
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
	// A root holding a definition ID twice would break the package pages'
	// cursor key; fail before any write (design D4 of
	// fix-oval-read-consistency).
	if err := uniqueDefinitionIDs(f, rel, roots); err != nil {
		return err
	}

	if err := insertRoots(drv, f, rel, roots); err != nil {
		return err
	}

	if err := deleteOrphanComponents(ctx, sourceDSN); err != nil {
		return fmt.Errorf("oval %s %s: %w", f.name, rel, err)
	}

	meta.LastFetchedAt = time.Now()
	if err := drv.UpsertFetchMeta(meta); err != nil {
		return fmt.Errorf("write oval fetch metadata: %w", err)
	}
	return nil
}

// rootInserter is the part of goval's db.DB that insertRoots uses
// (InsertOval(*models.Root) error at v0.15.3, db/db.go).
type rootInserter interface {
	InsertOval(root *models.Root) error
}

// insertRoots stores roots in order, one InsertOval (one transaction) each,
// and drops each root once it is stored, so a SUSE release's inserted
// service packs can be collected while the next one inserts
// (bound-ingest-memory design D3). InsertOval keeps no reference to a root
// after it returns. The first error stops it; the roots after the failed one
// are left as they were, and nothing reads roots afterwards.
func insertRoots(drv rootInserter, f *family, rel string, roots []models.Root) error {
	for i := range roots {
		if err := drv.InsertOval(&roots[i]); err != nil {
			return fmt.Errorf("insert oval %s %s (release %s): %w", f.name, rel, roots[i].OSVersion, err)
		}
		roots[i] = models.Root{}
	}
	return nil
}

// deleteOrphanComponents deletes, as the ingest role through sourceDSN, the
// components whose resolution is gone (fix-oval-read-consistency design D6,
// owner decision O2 A; CR-014). InsertOval deletes a root's old advisories
// with Select(clause.Associations), and gorm v1.25.7's
// DeleteBeforeAssociations builds the nested has-many delete from an empty
// Resolution, whose ID list is empty, so it skips Resolution.Components:
// every reload of a release with components (Red Hat's) leaves them behind.
// Nothing reads them, since no resolution reaches them. It runs on every
// load, also clearing what earlier loads left; loads of oval never overlap
// (the source's advisory lock), so no uncommitted insert races it. This is
// a write in goval's tables outside goval's API, a bounded coupling under
// ADR-001, held by TestReloadOrphans, TestReloadKeepsReachableComponents and
// TestOvalTableNames.
func deleteOrphanComponents(ctx context.Context, sourceDSN string) (err error) {
	n, err := tableNames()
	if err != nil {
		return err
	}
	q := fmt.Sprintf(`DELETE FROM %s c WHERE NOT EXISTS (SELECT 1 FROM %s r WHERE r.%s = c.%s)`,
		pgx.Identifier{n.components}.Sanitize(), pgx.Identifier{n.resolutions}.Sanitize(),
		pgx.Identifier{n.resolutionID}.Sanitize(), pgx.Identifier{n.componentResolution}.Sanitize())
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		return fmt.Errorf("delete orphan components: connect: %w", err)
	}
	defer func() {
		if cerr := conn.Close(context.WithoutCancel(ctx)); cerr != nil {
			err = errors.Join(err, fmt.Errorf("delete orphan components: close: %w", cerr))
		}
	}()
	if _, err := conn.Exec(ctx, q); err != nil {
		return fmt.Errorf("delete orphan components: %w", err)
	}
	return nil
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
