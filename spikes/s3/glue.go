// Package s3 is throwaway code for spike S3 (TEST-003, EXP-003, A-003, CON-005,
// FR-007, Q-006, OOS-005): do SLES 15 and 12, openSUSE Leap 16.0 and 15.6, and
// Fedora 45 and 44 load through goval-dictionary's fetchers, driven by ported
// glue?
//
// fetchSUSE and fetchFedora are ported from github.com/vulsio/goval-dictionary
// v0.15.3 (2f5e347), commands/fetch-suse.go and commands/fetch-fedora.go,
// Copyright the goval-dictionary authors, Apache License 2.0.
//
// Changes from upstream, and only these: no cobra command and no
// log.SetLogger (the caller routes log15); the driver, the SUSE type and the
// versions are arguments instead of viper keys and CLI args; each function
// returns a report of what it fetched and inserted for the spike's evidence.
// The fetch, parse, convert and InsertOval sequence is line for line.
package s3

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/inconshreveable/log15"
	"golang.org/x/xerrors"

	c "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/db"
	fedorafetcher "github.com/vulsio/goval-dictionary/fetcher/fedora"
	susefetcher "github.com/vulsio/goval-dictionary/fetcher/suse"
	"github.com/vulsio/goval-dictionary/models"
	"github.com/vulsio/goval-dictionary/models/fedora"
	"github.com/vulsio/goval-dictionary/models/suse"
	"github.com/vulsio/goval-dictionary/util"
)

// FileReport is one fetched OVAL file.
type FileReport struct {
	URL         string
	Definitions int
	Timestamp   string
	Stale       bool // goval's own "not updated for 3 days" warning fired
}

// RootReport is one models.Root passed to InsertOval.
type RootReport struct {
	Family      string
	OSVersion   string
	Definitions int
}

// Report is what one glue call fetched and inserted.
type Report struct {
	Files []FileReport
	Roots []RootReport
}

// prepareFetchMeta is the fetch-meta preamble shared by every upstream fetch
// command (identical in fetch-suse.go and fetch-fedora.go).
func prepareFetchMeta(driver db.DB) (*models.FetchMeta, error) {
	fetchMeta, err := driver.GetFetchMeta()
	if err != nil {
		return nil, xerrors.Errorf("Failed to get FetchMeta from DB. err: %w", err)
	}
	if fetchMeta.OutDated() {
		return nil, xerrors.Errorf("Failed to Insert CVEs into DB. SchemaVersion is old. SchemaVersion: %+v", map[string]uint{"latest": models.LatestSchemaVersion, "DB": fetchMeta.SchemaVersion})
	}
	// If the fetch fails the first time (without SchemaVersion), the DB needs to be cleaned every time, so insert SchemaVersion.
	if err := driver.UpsertFetchMeta(fetchMeta); err != nil {
		return nil, xerrors.Errorf("Failed to upsert FetchMeta to DB. err: %w", err)
	}
	return fetchMeta, nil
}

// fetchSUSE is commands/fetch-suse.go fetchSUSE.
func fetchSUSE(driver db.DB, suseTypeFlag string, args []string) (rep Report, err error) {
	var suseType string
	switch suseTypeFlag {
	case "opensuse":
		suseType = c.OpenSUSE
	case "opensuse-leap":
		suseType = c.OpenSUSELeap
	case "suse-enterprise-server":
		suseType = c.SUSEEnterpriseServer
	case "suse-enterprise-desktop":
		suseType = c.SUSEEnterpriseDesktop
	default:
		return rep, xerrors.Errorf("Specify SUSE type to fetch. Available SUSE Type: opensuse, opensuse-leap, suse-enterprise-server, suse-enterprise-desktop")
	}

	fetchMeta, err := prepareFetchMeta(driver)
	if err != nil {
		return rep, err
	}

	results, err := susefetcher.FetchFiles(suseType, util.Unique(args))
	if err != nil {
		return rep, xerrors.Errorf("Failed to fetch files. err: %w", err)
	}

	for _, r := range results {
		ovalroot := suse.Root{}
		if err = xml.Unmarshal(r.Body, &ovalroot); err != nil {
			return rep, xerrors.Errorf("Failed to unmarshal xml. url: %s, err: %w", r.URL, err)
		}
		filename := r.URL[strings.LastIndex(r.URL, "/")+1:]
		log15.Info("Fetched", "File", filename, "Count", len(ovalroot.Definitions.Definitions), "Timestamp", ovalroot.Generator.Timestamp)
		ts, err := time.Parse("2006-01-02T15:04:05", ovalroot.Generator.Timestamp)
		if err != nil {
			return rep, xerrors.Errorf("Failed to parse timestamp. url: %s, timestamp: %s, err: %w", r.URL, ovalroot.Generator.Timestamp, err)
		}
		stale := ts.Before(time.Now().AddDate(0, 0, -3))
		if stale {
			log15.Warn("The fetched OVAL has not been updated for 3 days, the OVAL URL may have changed, please register a GitHub issue.", "GitHub", "https://github.com/vulsio/goval-dictionary/issues", "OVAL", r.URL, "Timestamp", ovalroot.Generator.Timestamp)
		}
		rep.Files = append(rep.Files, FileReport{URL: r.URL, Definitions: len(ovalroot.Definitions.Definitions), Timestamp: ovalroot.Generator.Timestamp, Stale: stale})

		osVerDefs, err := suse.ConvertToModel(filename, &ovalroot)
		if err != nil {
			return rep, xerrors.Errorf("Failed to convert from OVAL to goval-dictionary model. err: %w", err)
		}
		for osVer, defs := range osVerDefs {
			root := models.Root{
				Family:      suseType,
				OSVersion:   osVer,
				Definitions: defs,
				Timestamp:   time.Now(),
			}
			if err := driver.InsertOval(&root); err != nil {
				return rep, xerrors.Errorf("Failed to insert OVAL. err: %w", err)
			}
			log15.Info("Finish", "Updated", len(root.Definitions))
			rep.Roots = append(rep.Roots, RootReport{Family: suseType, OSVersion: osVer, Definitions: len(root.Definitions)})
		}
	}

	fetchMeta.LastFetchedAt = time.Now()
	if err := driver.UpsertFetchMeta(fetchMeta); err != nil {
		return rep, xerrors.Errorf("Failed to upsert FetchMeta to DB. err: %w", err)
	}

	return rep, nil
}

// fetchFedora is commands/fetch-fedora.go fetchFedora.
func fetchFedora(driver db.DB, args []string) (rep Report, err error) {
	if _, err := prepareFetchMeta(driver); err != nil {
		return rep, err
	}

	uinfos, err := fedorafetcher.FetchUpdateInfosFedora(util.Unique(args))
	if err != nil {
		return rep, xerrors.Errorf("Failed to fetch files. err: %w", err)
	}

	return insertFedora(driver, uinfos)
}

// insertFedora is the insert loop of commands/fetch-fedora.go fetchFedora,
// split out so the diagnostic below can reuse it unchanged.
func insertFedora(driver db.DB, uinfos map[string]*fedora.Updates) (rep Report, err error) {
	for k, v := range uinfos {
		root := models.Root{
			Family:      c.Fedora,
			OSVersion:   k,
			Definitions: fedora.ConvertToModel(v),
			Timestamp:   time.Now(),
		}
		log15.Info(fmt.Sprintf("%d CVEs for Fedora %s. Inserting to DB", len(root.Definitions), k))
		if err := driver.InsertOval(&root); err != nil {
			return rep, xerrors.Errorf("Failed to insert OVAL. err: %w", err)
		}
		log15.Info("Finish", "Updated", len(root.Definitions))
		rep.Roots = append(rep.Roots, RootReport{Family: c.Fedora, OSVersion: k, Definitions: len(root.Definitions)})
	}
	return rep, nil
}
