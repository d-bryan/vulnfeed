package oval

// This file copies three pieces of goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) db/db.go, Copyright the goval-dictionary authors, Apache
// License 2.0 (licence shipped with the binary): major, filterByRedHatMajor, and
// the release rules of formatFamilyAndOSVer, which normalizeRelease restates.
// Changed from upstream: normalizeRelease restates the release rules for this
// module's families only; major and filterByRedHatMajor are as upstream
// (add-oval-module O9, D16). TestReleaseRulesMatchUpstream holds them to
// upstream.

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// Our own reads of goval's definitions: listOvalByPackage's pages and
// listOvalByCve's lookup.
//
// listOvalByPackage's pages (design D16, owner decision O9). goval's
// GetByPackName preloads every matching definition at once (215.6 MB for
// SLES 15.7's largest package, measurements.md), so the store reads in two
// steps, as the read-only role: the matching definitions' IDs, then one
// page's definitions with goval's models and preloads. Both steps run in
// one read-only REPEATABLE READ transaction (snapshot), so a reload that
// commits between them is wholly outside the page (fix-oval-read-consistency
// design D1). TestPackagePagesMatchUpstream holds every page walk to
// GetByPackName; TestPackagePageDuringReload holds the snapshot.
//
// listOvalByCve (fix-oval-read-consistency design D2, owner decision O1 a)
// reads the same way: the IDs of the definitions whose advisory names the
// CVE, then those definitions, in one snapshot. TestCveLookupMatchesUpstream
// holds it to goval's GetByCveID; TestCveLookupDuringReload holds the
// snapshot.

// defKey is one matching definition: its row ID and definitionId, the page
// order's key, unique within a root.
type defKey struct {
	rowID        uint
	definitionID string
}

// defKeyOrder pages matching definitions by definitionId in byte order; a
// cursor key is a definitionId.
var defKeyOrder = api.Order[defKey]{
	Key:     func(k defKey) string { return k.definitionID },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return key != "" },
}

// archFamilies are the families whose package rows carry an arch, which
// goval's reads filter on when one is given (db/rdb.go GetByPackName).
var archFamilies = []string{ovalconfig.Amazon, ovalconfig.Oracle, ovalconfig.Fedora}

// PackagePage returns one page of the definitions of family's release that
// affect the package called name, by definitionId (spec oval-source, "OVAL
// definitions by package"). cursor and limit are the page query; a cursor
// this operation did not return is a 422. An unconfigured family or release
// is a NotConfiguredError, a never-loaded schema an empty page.
func (s *Store) PackagePage(ctx context.Context, family, release, name, arch, cursor string, limit int) (api.Page[OvalDefinition], error) {
	gfam, rel, err := s.resolve(family, release)
	if err != nil {
		return api.Page[OvalDefinition]{}, err
	}
	rel = normalizeRelease(gfam, rel)
	if !slices.Contains(archFamilies, gfam) {
		arch = ""
	}
	var out api.Page[OvalDefinition]
	err = s.snapshot(ctx, func(tx *gorm.DB) error {
		keys, err := s.matchingDefinitions(ctx, tx, gfam, rel, name, arch)
		if err != nil {
			return err
		}
		page, err := api.Paginate(keys, defKeyOrder, cursor, limit)
		if err != nil {
			return err
		}
		if s.betweenReads != nil {
			s.betweenReads()
		}
		defs, err := s.loadDefinitions(ctx, tx, gfam, rel, arch, "definitions by package", page.Items)
		if err != nil {
			return err
		}
		out = api.Page[OvalDefinition]{Items: defs, NextCursor: page.NextCursor}
		return nil
	})
	if err != nil {
		return api.Page[OvalDefinition]{}, err
	}
	return out, nil
}

// snapshot runs read on one read-only REPEATABLE READ transaction through
// GORM over the read pool, so every statement read runs sees the snapshot
// its first statement takes (fix-oval-read-consistency design D1). The
// transaction holds one of the pool's db.PoolConns connections until read
// returns, and is always rolled back: it wrote nothing. A transaction that
// cannot begin goes through db.ReadFailure; read's own errors pass as they
// are. A 42P01 inside read aborts the transaction, which the rollback ends.
func (s *Store) snapshot(ctx context.Context, read func(tx *gorm.DB) error) error {
	gdb, err := s.gormDB(ctx)
	if err != nil {
		return err
	}
	tx := gdb.WithContext(ctx).Begin(&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if tx.Error != nil {
		return db.ReadFailure(ctx, s.logger, tx.Error, ErrUnavailable, schema, "oval snapshot")
	}
	defer tx.Rollback()
	return read(tx)
}

// cveDefinitions returns, sorted by definitionId, the definitions of the
// gfam/rel root whose advisory names cveID, as GetByCveID joins them, read
// on tx. A never-loaded schema gives none.
func (s *Store) cveDefinitions(ctx context.Context, tx *gorm.DB, gfam, rel, cveID string) ([]defKey, error) {
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	id := func(table, column string) string { return pgx.Identifier{table, column}.Sanitize() }
	q := fmt.Sprintf(`SELECT DISTINCT %s, %s
		FROM %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		WHERE %s = ? AND %s = ? AND %s = ?`,
		id(n.definitions, n.definitionRowID), id(n.definitions, n.defID),
		pgx.Identifier{n.definitions}.Sanitize(),
		pgx.Identifier{n.roots}.Sanitize(), id(n.roots, n.rootID), id(n.definitions, n.definitionRoot),
		pgx.Identifier{n.advisories}.Sanitize(), id(n.advisories, n.advisoryDefinition), id(n.definitions, n.definitionRowID),
		pgx.Identifier{n.cves}.Sanitize(), id(n.cves, n.cveAdvisory), id(n.advisories, n.advisoryID),
		id(n.roots, n.family), id(n.roots, n.osVersion), id(n.cves, n.cveID))
	return s.definitionKeys(ctx, tx, "definition IDs by CVE", q, gfam, rel, cveID)
}

// matchingDefinitions returns, sorted by definitionId, the definitions of
// the gfam/rel root with a package called name (and arch, when given), as
// GetByPackName joins them, read on tx. A never-loaded schema gives none.
func (s *Store) matchingDefinitions(ctx context.Context, tx *gorm.DB, gfam, rel, name, arch string) ([]defKey, error) {
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	id := func(table, column string) string { return pgx.Identifier{table, column}.Sanitize() }
	q := fmt.Sprintf(`SELECT DISTINCT %s, %s
		FROM %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		WHERE %s = ? AND %s = ? AND %s = ?`,
		id(n.definitions, n.definitionRowID), id(n.definitions, n.defID),
		pgx.Identifier{n.definitions}.Sanitize(),
		pgx.Identifier{n.roots}.Sanitize(), id(n.roots, n.rootID), id(n.definitions, n.definitionRoot),
		pgx.Identifier{n.packages}.Sanitize(), id(n.packages, n.packageDefinition), id(n.definitions, n.definitionRowID),
		id(n.roots, n.family), id(n.roots, n.osVersion), id(n.packages, n.packageName))
	args := []any{gfam, rel, name}
	if arch != "" {
		q += fmt.Sprintf(" AND %s = ?", id(n.packages, n.packageArch))
		args = append(args, arch)
	}
	return s.definitionKeys(ctx, tx, "definition IDs by package", q, args...)
}

// definitionKeys runs q on tx, a query of definitions' row ID and
// definitionId, and returns them sorted by definitionId, then row ID, as
// definitions() orders. A never-loaded
// schema gives none; other failures go through db.ReadFailure naming what.
func (s *Store) definitionKeys(ctx context.Context, tx *gorm.DB, what, q string, args ...any) (keys []defKey, err error) {
	rows, err := tx.Raw(q, args...).Rows()
	if err != nil {
		if neverLoaded(err) {
			return nil, nil
		}
		return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k defKey
		var rowID int64
		if err := rows.Scan(&rowID, &k.definitionID); err != nil {
			return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
		}
		k.rowID = uint(rowID) //nolint:gosec // G115: a serial row ID, never negative
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		if neverLoaded(err) {
			return nil, nil
		}
		return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
	}
	slices.SortFunc(keys, func(a, b defKey) int {
		if c := strings.Compare(a.definitionID, b.definitionID); c != 0 {
			return c
		}
		return cmp.Compare(a.rowID, b.rowID)
	})
	return keys, nil
}

// loadDefinitions loads the definitions of keys on tx and maps them in
// keys' order (loadModels). A key with no row is skipped: keys and rows
// come from one snapshot, so none is missing.
func (s *Store) loadDefinitions(ctx context.Context, tx *gorm.DB, gfam, rel, arch, what string, keys []defKey) ([]OvalDefinition, error) {
	defs, err := s.loadModels(ctx, tx, gfam, rel, arch, what, keys)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]*models.Definition, len(defs))
	for i := range defs {
		byID[defs[i].ID] = &defs[i]
	}
	out := make([]OvalDefinition, 0, len(keys))
	for _, k := range keys {
		if d, ok := byID[k.rowID]; ok {
			out = append(out, mapDefinition(d))
		}
	}
	return out, nil
}

// loadModels loads the definitions of keys on tx, with the preloads goval's
// GetByPackName and GetByCveID use for gfam (db/rdb.go at v0.15.3); arch,
// when given, narrows the packages. Red Hat's packages go through
// filterByRedHatMajor, as there. A never-loaded schema gives none.
func (s *Store) loadModels(ctx context.Context, tx *gorm.DB, gfam, rel, arch, what string, keys []defKey) ([]models.Definition, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	q := tx.
		Preload("Advisory").
		Preload("Advisory.Cves").
		Preload("Advisory.Bugzillas").
		Preload("Advisory.AffectedResolution").
		Preload("Advisory.AffectedResolution.Components").
		Preload("Advisory.AffectedCPEList").
		Preload("References")
	switch {
	case gfam == ovalconfig.Debian:
		q = q.Preload("Debian").Preload("AffectedPacks")
	case arch != "":
		q = q.Preload("AffectedPacks", "arch = ?", arch)
	default:
		q = q.Preload("AffectedPacks")
	}
	ids := make([]uint, len(keys))
	for i, k := range keys {
		ids[i] = k.rowID
	}
	var defs []models.Definition
	if err := q.Where("id IN ?", ids).Find(&defs).Error; err != nil {
		if neverLoaded(err) {
			return nil, nil
		}
		return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
	}
	if gfam == ovalconfig.RedHat {
		for i := range defs {
			defs[i].AffectedPacks = filterByRedHatMajor(defs[i].AffectedPacks, major(rel))
		}
	}
	return defs, nil
}

// gormDB returns GORM over the read pool, opening it first if needed. It
// does not ping; an unreachable database shows on the first query.
func (s *Store) gormDB(ctx context.Context) (*gorm.DB, error) {
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	s.gormMu.Lock()
	defer s.gormMu.Unlock()
	if s.gorm != nil {
		return s.gorm, nil
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger:               gormlogger.Discard,
		DisableAutomaticPing: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("open GORM over the oval read pool: %w", err)
	}
	s.sqlDB, s.gorm = sqlDB, gdb
	return gdb, nil
}

// closeGorm closes the database/sql handle GORM reads through; the pool
// itself is closed by Close. Callers hold s.gormMu.
func (s *Store) closeGorm() {
	if s.sqlDB != nil {
		_ = s.sqlDB.Close()
		s.sqlDB, s.gorm = nil, nil
	}
}

// normalizeRelease reduces rel as goval's formatFamilyAndOSVer does before
// every read (db/db.go at v0.15.3), for our families: the major version for
// debian, redhat, oracle and fedora; Amazon's 2023, 2022, 2 or 1; anything
// else as it is (majorDotMinor keeps a release of one or two parts).
// TestReleaseRulesMatchUpstream holds it to upstream.
func normalizeRelease(gfam, rel string) string {
	switch gfam {
	case ovalconfig.Debian, ovalconfig.RedHat, ovalconfig.Oracle, ovalconfig.Fedora:
		return major(rel)
	case ovalconfig.Amazon:
		switch strings.Fields(rel)[0] {
		case "2023":
			return "2023"
		case "2022":
			return "2022"
		case "2":
			return "2"
		}
		return "1"
	}
	return rel
}

// major is goval's major (db/db.go).
func major(osVer string) string {
	return strings.Split(osVer, ".")[0]
}

// filterByRedHatMajor is goval's (db/db.go at v0.15.3): a Red Hat
// definition keeps its unfixed packages and those built for majorVer.
func filterByRedHatMajor(packs []models.Package, majorVer string) (filtered []models.Package) {
	for _, p := range packs {
		if p.NotFixedYet ||
			strings.Contains(p.Version, ".el"+majorVer) || strings.Contains(p.Version, ".module+el"+majorVer) {
			filtered = append(filtered, p)
		}
	}
	return
}
