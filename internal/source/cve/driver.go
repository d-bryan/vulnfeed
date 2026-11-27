package cve

import (
	_ "unsafe" // required for go:linkname

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
)

// newDB is go-cve-dictionary's unexported db.newDB(dbType): it builds an
// RDBDriver with its dialect set and does not migrate. serve needs it
// because upstream's only exported constructor, NewDB, always runs
// MigrateDB, and a driver built outside the package has no dialect, so
// OpenDB rejects it (spike S4 decision D1; ADR-001). serve then calls
// OpenDB only, as the read-only role.
//
// The declaration is bodyless; the empty driver.s lets it compile. A rename
// upstream fails the link; a changed signature links, and
// TestLinknameSignatures fails on it. TestNewDBName (TEST-021) pins the
// behaviour.
//
//go:linkname newDB github.com/vulsio/go-cve-dictionary/db.newDB
func newDB(dbType string) (cvedb.DB, error)

// filterByCpe is go-cve-dictionary's unexported filterCveDetailByCpeURI at
// v0.16.2: it keeps, per feed, only the records of d that match the CPE by
// part, vendor, product and version, as upstream's GetByCpeURI does (design
// D4). TestFilterByCpeLinkname pins it.
//
//go:linkname filterByCpe github.com/vulsio/go-cve-dictionary/db.filterCveDetailByCpeURI
func filterByCpe(uri string, d *models.CveDetail) error

// matchRow is go-cve-dictionary's unexported db.match at v0.16.2: it
// decides one CPE row against the requested URI, by part, vendor, product
// and version (ranges included), and reports an exact, rough or
// vendor-product match. filterByCpe calls it for every row of a record; the
// CPE lists call it on the rows read from the CPE tables (speed-up-cpe-matching
// design D3). TestMatchRowLinkname pins it.
//
//go:linkname matchRow github.com/vulsio/go-cve-dictionary/db.match
func matchRow(specifiedURI string, cpeBase models.CpeBase) (isExactVerMatch, isRoughVerMatch, isVendorProductMatch bool, err error)

// samePVP is go-cve-dictionary's unexported db.isSamePartVendorProduct at
// v0.16.2: whether two CPE URIs name the same part, vendor and product.
// Upstream's filter keeps a JVN record on it (speed-up-cpe-matching design
// D3). TestSamePVPLinkname pins it.
//
//go:linkname samePVP github.com/vulsio/go-cve-dictionary/db.isSamePartVendorProduct
func samePVP(cpeA, cpeB string) (bool, error)
