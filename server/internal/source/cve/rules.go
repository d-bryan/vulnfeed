package cve

// This file restates, as data for the record writer, rules of
// go-cve-dictionary v0.16.2 (tag commit 17c1697f8067) db/rdb.go
// RDBDriver.Get, RDBDriver.GetCveIDs, RDBDriver.GetAdvisoriesEuvd,
// RDBDriver.GetAdvisoriesFortinet, RDBDriver.GetAdvisoriesPaloalto and
// RDBDriver.GetAdvisoriesCisco, Copyright 2016 kotakanbe, Apache License
// 2.0 (licence shipped with the binary): which records a CVE's array holds
// for each feed, which CPE rows each feed's records carry, and which
// (advisory, CVE) pairs each advisory feed lists.
// Changed from upstream: the rules run once, at load, over the converted
// records instead of as queries over upstream's tables; keys and pairs
// whose CVE ID fails cveid.Valid are dropped and counted, since the API
// never answers for them (fix-api-data-edge-cases D1, D2); and a feed's
// records of one CVE are put in a fixed order (recordOrder), where Get's
// GORM Find has none.
// TestPortMatchesUpstream holds the six declarations to their pinned source.

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// feedModels maps each feed to a zero value of the upstream model its step
// emits, for the writer's type check and its error.
var feedModels = map[string]any{
	FeedNVD:       models.Nvd{},
	FeedVulnCheck: models.Vulncheck{},
	FeedEUVD:      models.Euvd{},
	FeedCisco:     models.Cisco{},
	FeedPaloAlto:  models.Paloalto{},
	FeedMitre:     models.Mitre{},
	FeedFortinet:  models.Fortinet{},
	FeedJVN:       models.Jvn{},
}

// recordKeys returns the CVE IDs that Get files rec under, in the API's
// CVE form, and how many keys it dropped for being outside it. Get finds a
// record by its CveID column (CVEMetadata.CVEID for mitre), and an EUVD
// record through its alias rows, once for each row that matches, so an
// alias listed twice keys the record twice.
func recordKeys(rec any) (keys []string, dropped int) {
	add := func(id string) {
		if cveid.Valid(id) {
			keys = append(keys, id)
		} else {
			dropped++
		}
	}
	switch r := rec.(type) {
	case models.Nvd:
		add(r.CveID)
	case models.Vulncheck:
		add(r.CveID)
	case models.Jvn:
		add(r.CveID)
	case models.Fortinet:
		add(r.CveID)
	case models.Paloalto:
		add(r.CveID)
	case models.Cisco:
		add(r.CveID)
	case models.Mitre:
		add(r.CVEMetadata.CVEID)
	case models.Euvd:
		for _, a := range r.Aliases {
			add(a.Alias)
		}
	}
	return keys, dropped
}

// recordKey is the JSON of the natural keys recordOrder sorts by. Each
// model has no json tag on these fields, so encoding/json writes them
// under their Go names.
type recordKey struct {
	JvnID      string
	EuvdID     string
	AdvisoryID string
}

// recordOrder returns the order of feed's records within one CVE's array,
// over each record's JSON: the feed's natural key (JvnID for jvn, EuvdID
// for euvd, AdvisoryID for cisco, paloalto and fortinet), then the bytes.
// nvd, vulncheck and mitre hold one record per CVE in practice and sort
// by the bytes alone. A key that cannot be read sorts as empty; the bytes
// still decide.
func recordOrder(feed string) func(a, b []byte) int {
	key := func([]byte) string { return "" }
	pick := func(f func(recordKey) string) func([]byte) string {
		return func(b []byte) string {
			var k recordKey
			_ = json.Unmarshal(b, &k) // an unreadable key sorts as empty; the bytes still order the records
			return f(k)
		}
	}
	switch feed {
	case FeedJVN:
		key = pick(func(k recordKey) string { return k.JvnID })
	case FeedEUVD:
		key = pick(func(k recordKey) string { return k.EuvdID })
	case FeedCisco, FeedPaloAlto, FeedFortinet:
		key = pick(func(k recordKey) string { return k.AdvisoryID })
	}
	return func(a, b []byte) int {
		if c := strings.Compare(key(a), key(b)); c != 0 {
			return c
		}
		return bytes.Compare(a, b)
	}
}

// cpeRow is one CPE row of a record, as the cpe_row table stores it: the
// CpeBase upstream's matcher reads, and, for nvd, the row's EnvCpes.
type cpeRow struct {
	models.CpeBase
	env []models.NvdEnvCpe
}

// cpeRows returns rec's CPE rows: the child rows getCveIDsByPartVendorProduct
// and filterCveDetailByCpeURI read. nvd's Cpes (with their EnvCpes),
// vulncheck's, jvn's and fortinet's Cpes, and paloalto's and cisco's
// Affected; euvd and mitre carry none.
func cpeRows(rec any) []cpeRow {
	var out []cpeRow
	switch r := rec.(type) {
	case models.Nvd:
		for _, c := range r.Cpes {
			out = append(out, cpeRow{c.CpeBase, c.EnvCpes})
		}
	case models.Vulncheck:
		for _, c := range r.Cpes {
			out = append(out, cpeRow{CpeBase: c.CpeBase})
		}
	case models.Jvn:
		for _, c := range r.Cpes {
			out = append(out, cpeRow{CpeBase: c.CpeBase})
		}
	case models.Fortinet:
		for _, c := range r.Cpes {
			out = append(out, cpeRow{CpeBase: c.CpeBase})
		}
	case models.Paloalto:
		for _, c := range r.Affected {
			out = append(out, cpeRow{CpeBase: c.CpeBase})
		}
	case models.Cisco:
		for _, c := range r.Affected {
			out = append(out, cpeRow{CpeBase: c.CpeBase})
		}
	}
	return out
}

// advisoryPairs returns the (advisory ID, CVE ID) pairs the GetAdvisories*
// of rec's feed list for it, with the CVE ID in the API's form, and how
// many pairs it dropped for a CVE ID outside it (advisoryList drops them
// today). fortinet, paloalto and cisco pair the record's AdvisoryID with
// its CveID, which upstream fills with the advisory's own ID when it names
// no CVE; euvd pairs its EuvdID with each alias that has the CVE- prefix,
// once per alias row. The other feeds list no advisories.
func advisoryPairs(rec any) (pairs [][2]string, dropped int) {
	add := func(advisory, id string) {
		if cveid.Valid(id) {
			pairs = append(pairs, [2]string{advisory, id})
		} else {
			dropped++
		}
	}
	switch r := rec.(type) {
	case models.Fortinet:
		add(r.AdvisoryID, r.CveID)
	case models.Paloalto:
		add(r.AdvisoryID, r.CveID)
	case models.Cisco:
		add(r.AdvisoryID, r.CveID)
	case models.Euvd:
		for _, a := range r.Aliases {
			if strings.HasPrefix(a.Alias, "CVE-") {
				add(r.EuvdID, a.Alias)
			}
		}
	}
	return pairs, dropped
}
