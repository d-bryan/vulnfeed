package oval

// This file copies and restates goval-dictionary v0.15.3 (tag commit
// 2f5e347e8c3a) db/db.go and db/rdb.go, Copyright the goval-dictionary
// authors, Apache License 2.0 (licence shipped with the binary): major and
// filterByRedHatMajor as they are, the release rules of formatFamilyAndOSVer
// (normalizeRelease), and the per-definition rules of RDBDriver's
// GetByPackName, GetByCveID and GetAdvisories (applyReadRules, advisoryRows).
// Changed from upstream: normalizeRelease restates the release rules for this
// module's families only; applyReadRules and advisoryRows apply upstream's
// preloads and joins to definitions already read from our own store, so the
// SQLite store can fill its lookup tables at ingest by the same rules as
// goval's reads (owned-sqlite-storage phase 2). TestReleaseRulesMatchUpstream
// and TestReadRulesMatchUpstream hold them to upstream.

import (
	"slices"
	"strings"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/models"
)

// readRuleHashes are the SHA-256 sums of the RDBDriver methods in goval's
// db/rdb.go that applyReadRules and advisoryRows restate. On a goval bump
// TestReadRulesMatchUpstream fails when one changed: review the diff, carry
// it into this file, then update the sums.
var readRuleHashes = map[string]string{
	"GetByPackName": "fa274dbef55d2e64ac5acfbd3b4ae6b321bc08450db83cfed802885470c7c4ed",
	"GetByCveID":    "7c60c90c5c5ee57c790bca40f54d5cc9c22e8c0756debbb160fdbbe6a69760b1",
	"GetAdvisories": "2c0e4edc28a99bfcb52781f56ff669c73dafb086111427c45b5e55612ca04258",
}

// archFamilies are the families whose package rows carry an arch, which
// goval's reads filter on when one is given (db/rdb.go GetByPackName).
var archFamilies = []string{ovalconfig.Amazon, ovalconfig.Oracle, ovalconfig.Fedora}

// ubuntuNoticePrefix is the reference URL prefix of an Ubuntu advisory
// (db/rdb.go GetAdvisories).
const ubuntuNoticePrefix = "https://ubuntu.com/security/notices/"

// redhatCveDefPrefix marks the Red Hat definitions GetAdvisories skips.
const redhatCveDefPrefix = "oval:com.redhat.cve:def:"

// applyReadRules narrows one stored definition of a gfam root, in place, as
// GetByPackName and GetByCveID preload it for osVer (the release after
// normalizeRelease) and arch: Debian's field only for Debian, the packages of
// arch only for the families that carry one, and Red Hat's packages of the
// release's major version.
func applyReadRules(gfam, osVer, arch string, d *models.Definition) {
	if gfam != ovalconfig.Debian {
		d.Debian = nil
	}
	if arch != "" && slices.Contains(archFamilies, gfam) {
		var kept []models.Package
		for _, p := range d.AffectedPacks {
			if p.Arch == arch {
				kept = append(kept, p)
			}
		}
		d.AffectedPacks = kept
	}
	if gfam == ovalconfig.RedHat {
		d.AffectedPacks = filterByRedHatMajor(d.AffectedPacks, major(osVer))
	}
}

// advisoryRows returns the advisory ID to CVE IDs map goval's GetAdvisories
// builds for one root's definitions, before its deduplication: values may
// repeat, and the writer and sortAdvisories remove them. A definition with no
// CVE contributes nothing, as upstream's inner join on cves drops it. A
// family with no advisories, and one goval does not know, gives nil.
func advisoryRows(gfam string, defs []models.Definition) map[string][]string {
	var refSource string
	switch gfam {
	case ovalconfig.Debian, ovalconfig.Ubuntu, ovalconfig.RedHat, ovalconfig.Amazon, ovalconfig.Fedora:
	case ovalconfig.Oracle:
		refSource = "elsa"
	case ovalconfig.OpenSUSE, ovalconfig.OpenSUSELeap, ovalconfig.SUSEEnterpriseServer, ovalconfig.SUSEEnterpriseDesktop:
		refSource = "SUSE-SU"
	default:
		return nil
	}

	m := map[string][]string{}
	for i := range defs {
		d := &defs[i]
		if len(d.Advisory.Cves) == 0 {
			continue
		}
		cves := make([]string, 0, len(d.Advisory.Cves))
		for _, c := range d.Advisory.Cves {
			cves = append(cves, c.CveID)
		}
		switch gfam {
		case ovalconfig.Debian:
			if d.Debian != nil && d.Debian.DSA != "" {
				m[d.Debian.DSA] = append(m[d.Debian.DSA], cves...)
			}
		case ovalconfig.Ubuntu:
			for _, r := range d.References {
				if strings.HasPrefix(r.RefURL, ubuntuNoticePrefix+"USN-") {
					key := strings.TrimPrefix(r.RefURL, ubuntuNoticePrefix)
					m[key] = append(m[key], cves...)
				}
			}
		case ovalconfig.RedHat:
			if strings.HasPrefix(d.DefinitionID, redhatCveDefPrefix) {
				continue
			}
			for _, r := range d.References {
				if r.Source == "RHSA" {
					m[r.RefID] = append(m[r.RefID], cves...)
				}
			}
		case ovalconfig.Amazon, ovalconfig.Fedora:
			m[d.Title] = append(m[d.Title], cves...)
		default: // Oracle and the SUSE families
			for _, r := range d.References {
				if r.Source == refSource {
					m[r.RefID] = append(m[r.RefID], cves...)
				}
			}
		}
	}
	return m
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
