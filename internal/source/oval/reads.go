package oval

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/source/oval/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// The three reads behind the OVAL operations (spec section 6): the matching
// definition IDs from the package or cve table, then each definition by
// key, all on one handle, so a publish meanwhile is wholly outside the
// answer. The stored model is goval's definition as its build made it; the
// read narrows it as goval's GetByPackName and GetByCveID preload it
// (applyReadRules) and maps it.

// defKeyOrder pages matching definitions by definitionId in byte order; a
// cursor key is a definitionId. The ID queries return each ID once, in the
// same order (SQLite's BINARY collation compares bytes).
var defKeyOrder = api.Order[string]{
	Key:     func(id string) string { return id },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return key != "" },
}

// PackagePage returns one page of the definitions of family's release that
// affect the package called name, each once, by definitionId (spec
// oval-source, "OVAL definitions by package"). arch narrows the definitions
// and their packages for amazon, oracle and fedora, as goval applies it;
// other families ignore it. cursor and limit are the page query; a cursor
// this operation did not return is a 422. An unconfigured family or release
// is a NotConfiguredError, an unpublished release an empty page.
func (s *Store) PackagePage(ctx context.Context, family, release, name, arch, cursor string, limit int) (api.Page[OvalDefinition], error) {
	t, err := s.resolve(family, release)
	if err != nil {
		return api.Page[OvalDefinition]{}, err
	}
	if !slices.Contains(archFamilies, t.gfam) {
		arch = ""
	}
	out := api.Page[OvalDefinition]{Items: []OvalDefinition{}}
	// A cursor error is the client's (422), never the data's, so it leaves
	// read through pageErr rather than read's error mapping.
	var pageErr error
	published, err := s.read(ctx, t, "definitions by package", func(q *sqlitedb.Queries, _ store.Meta) error {
		ids, err := packageDefinitionIDs(ctx, q, t.osVersion, name, arch)
		if err != nil {
			return err
		}
		page, err := api.Paginate(ids, defKeyOrder, cursor, limit)
		if err != nil {
			pageErr = err
			return nil
		}
		if s.betweenReads != nil {
			s.betweenReads()
		}
		defs, err := loadDefinitions(ctx, q, t, arch, page.Items)
		if err != nil {
			return err
		}
		out = api.Page[OvalDefinition]{Items: defs, NextCursor: page.NextCursor}
		return nil
	})
	switch {
	case err != nil:
		return api.Page[OvalDefinition]{}, err
	case pageErr != nil:
		return api.Page[OvalDefinition]{}, pageErr
	case !published:
		// No IDs, but the cursor is still checked, as for a never-loaded
		// schema before.
		if _, err := api.Paginate([]string(nil), defKeyOrder, cursor, limit); err != nil {
			return api.Page[OvalDefinition]{}, err
		}
	}
	return out, nil
}

// packageDefinitionIDs returns, once each and in byte order, the IDs of the
// osVersion definitions with a package called name, of arch when it is set.
// The package table holds a row per arch, so the query without one keeps
// each ID once (DISTINCT), as goval's GetByPackName deduplicates.
func packageDefinitionIDs(ctx context.Context, q *sqlitedb.Queries, osVersion, name, arch string) ([]string, error) {
	if arch == "" {
		return q.ListDefinitionIDsByPackage(ctx, sqlitedb.ListDefinitionIDsByPackageParams{OsVersion: osVersion, Name: name})
	}
	return q.ListDefinitionIDsByPackageArch(ctx, sqlitedb.ListDefinitionIDsByPackageArchParams{OsVersion: osVersion, Name: name, Arch: arch})
}

// ByCve returns the definitions of family's release whose advisory names
// cveID, each once, in definitionId order (spec oval-source, "OVAL
// definitions by CVE"). arch narrows the packages for amazon, oracle and
// fedora, as goval applies it; other families ignore it. An unconfigured
// family or release is a NotConfiguredError, an unpublished release an
// empty list. The result is never nil.
func (s *Store) ByCve(ctx context.Context, family, release, cveID, arch string) ([]OvalDefinition, error) {
	t, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(archFamilies, t.gfam) {
		arch = ""
	}
	out := []OvalDefinition{}
	_, err = s.read(ctx, t, "definitions by CVE", func(q *sqlitedb.Queries, _ store.Meta) error {
		// The cve table's key holds each (release, CVE, definition) once.
		ids, err := q.ListDefinitionIDsByCve(ctx, sqlitedb.ListDefinitionIDsByCveParams{OsVersion: t.osVersion, CveID: cveID})
		if err != nil {
			return err
		}
		if s.betweenReads != nil {
			s.betweenReads()
		}
		out, err = loadDefinitions(ctx, q, t, arch, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// loadDefinitions reads the definitions ids of t's release, in ids' order,
// narrows each by goval's read rules for arch, and maps it. Every ID came
// from the same handle, so a missing row means a damaged generation.
func loadDefinitions(ctx context.Context, q *sqlitedb.Queries, t target, arch string, ids []string) ([]OvalDefinition, error) {
	out := make([]OvalDefinition, 0, len(ids))
	for _, id := range ids {
		raw, err := q.GetDefinition(ctx, sqlitedb.GetDefinitionParams{OsVersion: t.osVersion, DefID: id})
		if err != nil {
			return nil, fmt.Errorf("read definition %s of release %s: %w", id, t.osVersion, err)
		}
		model, err := store.Decompress(raw)
		if err != nil {
			return nil, fmt.Errorf("decompress definition %s of release %s: %w", id, t.osVersion, err)
		}
		var d models.Definition
		if err := json.Unmarshal(model, &d); err != nil {
			return nil, fmt.Errorf("decode definition %s of release %s: %w", id, t.osVersion, err)
		}
		applyReadRules(t.gfam, t.osVersion, arch, &d)
		out = append(out, mapDefinition(&d))
	}
	return out, nil
}

// Advisories returns the advisories of family's release with their CVE IDs,
// sorted for paging (spec oval-source, "List OVAL advisories"; design D9),
// from the cache, which keeps each release's list for the generation it was
// built from (spec section 5, "List caches"). An unpublished release, and
// alpine, give an empty list; an unconfigured family or release is a
// NotConfiguredError. The slice is shared: callers must not change it.
func (s *Store) Advisories(ctx context.Context, family, release string) ([]OvalAdvisoryCves, error) {
	t, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	var list []OvalAdvisoryCves
	published, err := s.read(ctx, t, "advisories", func(q *sqlitedb.Queries, m store.Meta) error {
		var err error
		// The build runs on this request's handle, held until get returns,
		// so the list is the generation's that names it.
		list, err = s.advisories.get(ctx, t.item+"/"+t.osVersion, m.Generation, func(ctx context.Context) ([]OvalAdvisoryCves, error) {
			rows, err := q.ListAdvisoryCves(ctx, t.osVersion)
			if err != nil {
				return nil, err
			}
			byAdvisory := map[string][]string{}
			for _, r := range rows {
				byAdvisory[r.AdvisoryID] = append(byAdvisory[r.AdvisoryID], r.CveID)
			}
			return sortAdvisories(byAdvisory), nil
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	if !published {
		return []OvalAdvisoryCves{}, nil
	}
	return list, nil
}
