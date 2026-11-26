package oval

import (
	"context"
	"errors"
	"fmt"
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
