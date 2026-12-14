package cve

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cve-dictionary/fetcher"
	"github.com/vulsio/go-cve-dictionary/fetcher/mitre"
	"github.com/vulsio/go-cve-dictionary/fetcher/nvd"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// The storage-move parity check of owned-sqlite-storage phase 4. The goldens
// in testdata/parity record what the API answered with the parity feeds in
// PostgreSQL, one file per scenario; the SQLite read path must answer each
// line the same, comparing the arrays of unspecified order as multisets
// (parityEqual).

// upstreamSettings sets the upstream globals as ingest does: go-cve's NVD
// converter reads full, and its inserts read batch-size. It puts back the
// default transport, which SetUpstreamSettings replaces, when t ends.
func upstreamSettings(t *testing.T) {
	t.Helper()
	tr := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = tr })
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
}

// nvdTree returns a fresh copy of testdata/nvd in t.TempDir(): the
// directory nvd.Convert takes, holding vuls-data-raw-nvd-api-cve/<year>.
// Every year from 1999 to this year gets a directory, empty when the
// fixtures have none, because nvd.Convert fails on a missing one and the
// loops (upstream's and the ported ones) convert every year.
func nvdTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	parityCopyTree(t, filepath.Join("testdata", "nvd"), root)
	parityYearDirs(t, filepath.Join(root, "vuls-data-raw-nvd-api-cve"))
	return root
}

// mitreTree is nvdTree for testdata/mitre: the directory mitre.Convert
// takes, holding <year> directly.
func mitreTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	parityCopyTree(t, filepath.Join("testdata", "mitre"), root)
	parityYearDirs(t, root)
	return root
}

// parityCopyTree copies every file under src to the same path under dst.
func parityCopyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o750)
		}
		b, err := os.ReadFile(path) //nolint:gosec // G304: a fixture under testdata/
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o600) //nolint:gosec // G703: a path under the test's own temporary directory
	})
	if err != nil {
		t.Fatal(err)
	}
}

// parityYearDirs makes dir/<year> for every year from 1999 to this year
// (ruling F8: this year is time.Now().Year() until Task 4's thisYear).
func parityYearDirs(t *testing.T, dir string) {
	t.Helper()
	for y := 1999; y <= time.Now().Year(); y++ {
		if err := os.MkdirAll(filepath.Join(dir, strconv.Itoa(y)), 0o750); err != nil {
			t.Fatal(err)
		}
	}
}

// parityFixtureYears lists the year directories of a testdata tree, in
// order: the years that hold fixtures.
func parityFixtureYears(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

// parityNvd converts the NVD tree with upstream's nvd.Convert, one fixture
// year at a time as InsertNvd does, sorted by CVE ID: Convert's own order
// depends on its workers.
func parityNvd(t *testing.T) []models.Nvd {
	t.Helper()
	upstreamSettings(t)
	tree := nvdTree(t)
	var out []models.Nvd
	for _, year := range parityFixtureYears(t, filepath.Join("testdata", "nvd", "vuls-data-raw-nvd-api-cve")) {
		cves, err := nvd.Convert(tree, year)
		if err != nil {
			t.Fatalf("convert NVD %s: %v", year, err)
		}
		out = append(out, cves...)
	}
	slices.SortFunc(out, func(a, b models.Nvd) int { return strings.Compare(a.CveID, b.CveID) })
	return out
}

// parityMitre is parityNvd for the MITRE tree and mitre.Convert.
func parityMitre(t *testing.T) []models.Mitre {
	t.Helper()
	upstreamSettings(t)
	tree := mitreTree(t)
	var out []models.Mitre
	for _, year := range parityFixtureYears(t, filepath.Join("testdata", "mitre")) {
		cves, err := mitre.Convert(tree, year)
		if err != nil {
			t.Fatalf("convert MITRE %s: %v", year, err)
		}
		out = append(out, cves...)
	}
	slices.SortFunc(out, func(a, b models.Mitre) int { return strings.Compare(a.CVEMetadata.CVEID, b.CVEMetadata.CVEID) })
	return out
}

// parityCopy returns a deep copy of v: a fixture built afresh, so that a
// load that zeroes what it consumed cannot change v (phase 3 ruling F1).
// Pointers, slices and maps are copied; a struct's unexported fields (only
// time.Time's here) are copied by value.
func parityCopy[T any](v T) T {
	var out T
	parityCopyValue(reflect.ValueOf(&out).Elem(), reflect.ValueOf(v))
	return out
}

func parityCopyValue(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		p := reflect.New(src.Type().Elem())
		parityCopyValue(p.Elem(), src.Elem())
		dst.Set(p)
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		s := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		for i := range src.Len() {
			parityCopyValue(s.Index(i), src.Index(i))
		}
		dst.Set(s)
	case reflect.Map:
		if src.IsNil() {
			return
		}
		m := reflect.MakeMapWithSize(src.Type(), src.Len())
		for _, k := range src.MapKeys() {
			v := reflect.New(src.Type().Elem()).Elem()
			parityCopyValue(v, src.MapIndex(k))
			m.SetMapIndex(k, v)
		}
		dst.Set(m)
	case reflect.Struct:
		dst.Set(src)
		for i := range src.NumField() {
			if dst.Field(i).CanSet() {
				parityCopyValue(dst.Field(i), src.Field(i))
			}
		}
	default:
		dst.Set(src)
	}
}

// parityCpe is a CPE row as go-cve's fetchers build one (fetcher.ParseCpeURI,
// which takes a 2.2 URI or a 2.3 formatted string), with the version range
// bounds startIncl and endExcl. A fixture that does not parse panics.
func parityCpe(cpe, startIncl, endExcl string) models.CpeBase {
	b, err := fetcher.ParseCpeURI(cpe)
	if err != nil {
		panic(fmt.Sprintf("parity fixture %s: %v", cpe, err))
	}
	b.VersionStartIncluding, b.VersionEndExcluding = startIncl, endExcl
	return *b
}

// paritySecond is the fixtures' times: whole seconds, which PostgreSQL's
// microsecond timestamps keep unchanged.
func paritySecond(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 9, 30, 0, 0, time.UTC)
}

// The CPE cases (speed-up-cpe-matching D3, from loadCpeRowRecords and
// loadCpeRecords), spread over the feeds; every row is acme:gadget unless
// it says otherwise. NVD's rows are in the NVD tree.
//
//	CVE-2025-10001  NVD 1.0 alone
//	CVE-2025-10002  Fortinet 1.0 alone, and a fortios semver range
//	CVE-2025-10003  Palo Alto 1.0 alone
//	CVE-2025-10004  Cisco 1.0 alone
//	CVE-2025-10005  VulnCheck 1.0 alone
//	CVE-2025-10006  VulnCheck 1.0 with an NVD row 1.0
//	CVE-2025-10007  JVN alone, no version (ANY)
//	CVE-2025-10008  JVN with a Cisco row 3.0: the verified row hides it
//	CVE-2025-10009  NVD 3.0 next to VulnCheck 1.0
//	CVE-2025-10010  VulnCheck 1.0 with an NVD row for acme:other only
//	CVE-2025-10011  NVD, no version, before 2.0 (a semver range)
//	CVE-2025-10012  NVD for acme:other only
//	CVE-2025-10013  NVD for acme:multi-tool 1.0 (stored escaped, multi\-tool)
//	CVE-2025-10014  NVD rpm-style range for acme:rpmtool; VulnCheck at a version inside it
//	CVE-2025-10015  NVD for paloaltonetworks:pa-220 with version NA
//	CVE-2025-10020  Palo Alto pan-os range and an exact pan-os version with an update

// parityRecords returns the parity fixtures of feed as upstream models,
// built afresh on every call (Global constraints, Fixtures), for the feeds
// that load from an iterator or a slice and for jvn: models.Vulncheck,
// models.Euvd, models.Cisco, models.Paloalto, models.Fortinet and
// models.Jvn. nvd and mitre come from nvdTree and mitreTree through
// upstream's Convert; any other feed has none.
//
// Each feed starts with its coverage fixture (fxVulncheck and its
// siblings), so every mapped field is set. CVE-2024-3400 is in all eight
// feeds (BR-001). Every time has whole seconds and every string is short,
// valid UTF-8 without NUL (TestParityFixturesFitPostgres).
func parityRecords(feed string) []any {
	switch feed {
	case FeedVulnCheck:
		return parityAnys(parityVulnchecks())
	case FeedEUVD:
		return parityAnys(parityEuvds())
	case FeedCisco:
		return parityAnys(parityCiscos())
	case FeedPaloAlto:
		return parityAnys(parityPaloaltos())
	case FeedFortinet:
		return parityAnys(parityFortinets())
	case FeedJVN:
		return parityAnys(parityJvns())
	}
	return nil
}

func parityAnys[T any](in []T) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}

func parityVulnchecks() []models.Vulncheck {
	vc := func(id, cpe string, day int) models.Vulncheck {
		return models.Vulncheck{
			CveID:            id,
			Descriptions:     []models.VulncheckDescription{{Lang: "en", Value: "VulnCheck NVD++ record of " + id + "."}},
			Cpes:             []models.VulncheckCpe{{CpeBase: parityCpe(cpe, "", "")}},
			PublishedDate:    paritySecond(2025, 3, day),
			LastModifiedDate: paritySecond(2025, 4, day),
		}
	}
	return []models.Vulncheck{
		parityCopy(fxVulncheck),
		vc("CVE-2025-10005", "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", 5),
		vc("CVE-2025-10006", "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", 6),
		vc("CVE-2025-10009", "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", 9),
		vc("CVE-2025-10010", "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", 10),
		vc("CVE-2025-10014", "cpe:2.3:a:acme:rpmtool:1.2.3-2.el8_5:*:*:*:*:*:*:*", 14),
	}
}

func parityEuvds() []models.Euvd {
	euvd := func(id, uuid string, day int, aliases ...string) models.Euvd {
		e := models.Euvd{
			EuvdID: id, EnisaUUID: uuid, Description: "ENISA EUVD record " + id + ".",
			DatePublished: paritySecond(2024, 5, day), DateUpdated: paritySecond(2024, 6, day),
			BaseScore: 8.6, BaseScoreVersion: "3.1", BaseScoreVector: "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:N/I:N/A:H",
			References: []models.EuvdReference{{Reference: models.Reference{Link: "https://euvd.enisa.europa.eu/vulnerability/" + id}}},
			Assigner:   "cisco", EPSS: 1.25,
		}
		for _, a := range aliases {
			e.Aliases = append(e.Aliases, models.EuvdAlias{Alias: a})
		}
		return e
	}
	return []models.Euvd{
		parityCopy(fxEuvd),
		// The same CVE twice in one record, and in a second record.
		euvd("EUVD-2024-0002", "6f3a2c1e-0000-4000-8000-000000000002", 2, "CVE-2024-20353", "CVE-2024-20353"),
		euvd("EUVD-2024-0003", "6f3a2c1e-0000-4000-8000-000000000003", 3, "CVE-2024-20359", "CVE-2024-20353"),
		// No CVE at all: not an advisory listCveAdvisories lists.
		euvd("EUVD-2024-0004", "6f3a2c1e-0000-4000-8000-000000000004", 4, "GHSA-xxxx-yyyy-zzzz"),
	}
}

func parityCiscos() []models.Cisco {
	cisco := func(adv, id, title string, day int, cpes ...string) models.Cisco {
		c := models.Cisco{
			AdvisoryID: adv, Title: title, Summary: "Cisco advisory " + adv + ".", SIR: "High", CveID: id,
			BugIDs:         []models.CiscoBugID{{BugID: "CSCwj" + strconv.Itoa(10000+day)}},
			References:     []models.CiscoReference{{Reference: models.Reference{Link: "https://sec.cloudapps.cisco.com/security/center/content/CiscoSecurityAdvisory/" + adv}}},
			FirstPublished: paritySecond(2024, 4, day), LastUpdated: paritySecond(2024, 5, day),
		}
		for _, cpe := range cpes {
			c.Affected = append(c.Affected, models.CiscoProduct{CpeBase: parityCpe(cpe, "", "")})
		}
		return c
	}
	return []models.Cisco{
		parityCopy(fxCisco),
		// A second advisory naming fxCisco's CVE, which also names another.
		cisco("cisco-sa-asaftd-persist-rce-FLsNXF4h", "CVE-2024-20353", "Cisco ASA and FTD Persistent Local Code Execution", 24),
		cisco("cisco-sa-asaftd-persist-rce-FLsNXF4h", "CVE-2024-20359", "Cisco ASA and FTD Persistent Local Code Execution", 24),
		cisco("cisco-sa-gp-cmdinj-3400", "CVE-2024-3400", "GlobalProtect Gateway Command Injection", 12),
		cisco("cisco-sa-acme-gadget-0004", "CVE-2025-10004", "Acme Gadget 1.0", 4, "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*"),
		cisco("cisco-sa-acme-gadget-0008", "CVE-2025-10008", "Acme Gadget 3.0", 8, "cpe:2.3:a:acme:gadget:3.0:*:*:*:*:*:*:*"),
		// An advisory without a CVE: upstream keeps its own ID as the CVE ID.
		cisco("cisco-sa-acme-nocve-2025", "cisco-sa-acme-nocve-2025", "Acme Gadget, no CVE", 9, "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*"),
	}
}

func parityPaloaltos() []models.Paloalto {
	pa := func(adv, id string, day int, cpes ...models.CpeBase) models.Paloalto {
		p := models.Paloalto{
			AdvisoryID: adv, CveID: id, Title: "Palo Alto Networks advisory " + adv,
			Descriptions: []models.PaloaltoDescription{{Description: "Palo Alto Networks advisory " + adv + "."}},
			References:   []models.PaloaltoReference{{Reference: models.Reference{Link: "https://security.paloaltonetworks.com/" + adv}}},
			DatePublic:   ptr(paritySecond(2025, 1, day)),
		}
		for _, c := range cpes {
			p.Affected = append(p.Affected, models.PaloaltoProduct{CpeBase: c})
		}
		return p
	}
	return []models.Paloalto{
		parityCopy(fxPaloalto),
		pa("PAN-SA-2025-0003", "CVE-2025-10003", 3, parityCpe("cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", "", "")),
		pa("PAN-SA-2025-0020", "CVE-2025-10020", 20,
			parityCpe("cpe:/o:paloaltonetworks:pan-os", "11.1.0", "11.1.2-h3"),
			parityCpe("cpe:/o:paloaltonetworks:pan-os:11.1.2:h3", "", "")),
		// An advisory without a CVE: upstream keeps its own ID as the CVE ID.
		pa("PAN-SA-2025-0007", "PAN-SA-2025-0007", 7, parityCpe("cpe:/o:paloaltonetworks:pan-os:11.1.1", "", "")),
	}
}

func parityFortinets() []models.Fortinet {
	fortios := parityCpe("cpe:/o:fortinet:fortios", "7.4.0", "")
	fortios.VersionEndIncluding = "7.4.2"
	return []models.Fortinet{
		parityCopy(fxFortinet),
		{
			AdvisoryID: "FG-IR-24-140", CveID: "CVE-2024-3400", Title: "GlobalProtect command injection, as seen by FortiGuard",
			Summary: "A FortiGuard record of CVE-2024-3400.", PublishedDate: paritySecond(2024, 4, 13), LastModifiedDate: paritySecond(2024, 4, 14),
			AdvisoryURL: "https://fortiguard.fortinet.com/psirt/FG-IR-24-140",
		},
		{
			AdvisoryID: "FG-IR-25-10002", CveID: "CVE-2025-10002", Title: "Acme Gadget 1.0 and FortiOS 7.4.0 to 7.4.2",
			Summary: "A FortiGuard record of CVE-2025-10002.", PublishedDate: paritySecond(2025, 2, 2), LastModifiedDate: paritySecond(2025, 2, 3),
			Cpes:        []models.FortinetCpe{{CpeBase: parityCpe("cpe:/a:acme:gadget:1.0", "", "")}, {CpeBase: fortios}},
			AdvisoryURL: "https://fortiguard.fortinet.com/psirt/FG-IR-25-10002",
		},
	}
}

func parityJvns() []models.Jvn {
	jvn := func(jvnID, id string, published time.Time, cpes ...string) models.Jvn {
		j := models.Jvn{
			CveID: id, JvnID: jvnID, Title: "JVN iPedia " + jvnID, Summary: "JVN iPedia の記録 " + jvnID + "。",
			JvnLink:       "https://jvndb.jvn.jp/ja/contents/" + jvnID,
			PublishedDate: published, LastModifiedDate: published.Add(24 * time.Hour),
		}
		for _, cpe := range cpes {
			j.Cpes = append(j.Cpes, models.JvnCpe{CpeBase: parityCpe(cpe, "", "")})
		}
		return j
	}
	return []models.Jvn{
		parityCopy(fxJvn),
		// A second JVN record of CVE-2024-3400, from another year.
		jvn("JVNDB-2025-000002", "CVE-2024-3400", paritySecond(2025, 1, 15), "cpe:/o:paloaltonetworks:pan-os"),
		jvn("JVNDB-2025-010007", "CVE-2025-10007", paritySecond(2025, 2, 7), "cpe:/a:acme:gadget"),
		jvn("JVNDB-2025-010008", "CVE-2025-10008", paritySecond(2025, 2, 8), "cpe:/a:acme:gadget"),
	}
}

// parityFeedOrder lists the eight feeds in load order.
var parityFeedOrder = []string{FeedNVD, FeedVulnCheck, FeedEUVD, FeedCisco, FeedPaloAlto, FeedMitre, FeedFortinet, FeedJVN}

// parityAll enables every feed.
var parityAll = config.CVESource{NVD: true, VulnCheck: true, EUVD: true, Cisco: true, PaloAlto: true, Mitre: true, Fortinet: true, JVN: true}

// parityScenario is one golden file's setting: the sources.cve switches
// serve reads with, and the feeds loaded before it does.
type parityScenario struct {
	Name   string
	Feeds  config.CVESource
	Loaded []string
}

// parityScenarios are the settings the goldens record, one file each.
var parityScenarios = []parityScenario{
	{Name: "all", Feeds: parityAll, Loaded: parityFeedOrder},
	// The sources.cve defaults (internal/config, sources_test.go cveFeeds):
	// every feed but jvn.
	{Name: "default", Feeds: config.CVESource{NVD: true, VulnCheck: true, EUVD: true, Cisco: true, PaloAlto: true, Mitre: true, Fortinet: true}, Loaded: parityFeedOrder},
	// The verified CPE feeds off but loaded, so VulnCheck and JVN rows decide.
	{Name: "verified-off", Feeds: config.CVESource{VulnCheck: true, EUVD: true, Mitre: true, JVN: true}, Loaded: parityFeedOrder},
	{Name: "paloalto-only", Feeds: parityAll, Loaded: []string{FeedPaloAlto}},
	{Name: "never", Feeds: parityAll},
	{Name: "none", Feeds: config.CVESource{}, Loaded: parityFeedOrder},
}

// parityGoldenNames is every golden file the check expects, without
// .golden: the scenario names, sorted.
func parityGoldenNames() []string {
	out := make([]string, len(parityScenarios))
	for i, s := range parityScenarios {
		out[i] = s.Name
	}
	slices.Sort(out)
	return out
}

// parityFixtureIDs lists every fixture key in the CVE form, each once, in
// fixture order: the feeds in load order, the trees by file name (rejected
// items included) and the other feeds in record order.
func parityFixtureIDs(t *testing.T) []string {
	t.Helper()
	var keys []string
	treeIDs := func(dir string) {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				keys = append(keys, strings.TrimSuffix(d.Name(), ".json"))
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, feed := range parityFeedOrder {
		switch feed {
		case FeedNVD:
			treeIDs(filepath.Join("testdata", "nvd"))
		case FeedMitre:
			treeIDs(filepath.Join("testdata", "mitre"))
		}
		for _, r := range parityRecords(feed) {
			switch r := r.(type) {
			case models.Vulncheck:
				keys = append(keys, r.CveID)
			case models.Euvd:
				for _, a := range r.Aliases {
					keys = append(keys, a.Alias)
				}
			case models.Cisco:
				keys = append(keys, r.CveID)
			case models.Paloalto:
				keys = append(keys, r.CveID)
			case models.Fortinet:
				keys = append(keys, r.CveID)
			case models.Jvn:
				keys = append(keys, r.CveID)
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, k := range keys {
		if cveid.Valid(k) && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// parityCpeRows lists every CPE row of the fixtures: the converted NVD
// tree's and those of every other CPE-bearing feed.
func parityCpeRows(t *testing.T) []models.CpeBase {
	t.Helper()
	var rows []models.CpeBase
	for _, n := range parityNvd(t) {
		for _, c := range n.Cpes {
			rows = append(rows, c.CpeBase)
			for _, e := range c.EnvCpes {
				rows = append(rows, e.CpeBase)
			}
		}
	}
	for _, feed := range parityFeedOrder {
		for _, r := range parityRecords(feed) {
			switch r := r.(type) {
			case models.Vulncheck:
				for _, c := range r.Cpes {
					rows = append(rows, c.CpeBase)
				}
			case models.Cisco:
				for _, c := range r.Affected {
					rows = append(rows, c.CpeBase)
				}
			case models.Paloalto:
				for _, c := range r.Affected {
					rows = append(rows, c.CpeBase)
				}
			case models.Fortinet:
				for _, c := range r.Cpes {
					rows = append(rows, c.CpeBase)
				}
			case models.Jvn:
				for _, c := range r.Cpes {
					rows = append(rows, c.CpeBase)
				}
			}
		}
	}
	return rows
}

// parityCpeURIs returns, for every distinct part, vendor and product of the
// fixtures' CPE rows, the product's URI and the URI of each version the
// rows give: a row's own URI, and the product at each version range bound.
// The result is sorted and each URI is a CPE 2.2 URI the API accepts.
func parityCpeURIs(t *testing.T) []string {
	t.Helper()
	uris := map[string]bool{}
	for _, row := range parityCpeRows(t) {
		wfn, err := naming.UnbindURI(row.URI)
		if err != nil {
			t.Fatalf("fixture row %s: %v", row.URI, err)
		}
		product := common.NewWellFormedName()
		for _, a := range []string{common.AttributePart, common.AttributeVendor, common.AttributeProduct} {
			if err := product.Set(a, wfn.Get(a)); err != nil {
				t.Fatalf("fixture row %s: %v", row.URI, err)
			}
		}
		uris[naming.BindToURI(product)] = true
		uris[row.URI] = true
		for _, bound := range []string{row.VersionStartExcluding, row.VersionStartIncluding, row.VersionEndExcluding, row.VersionEndIncluding} {
			if bound == "" {
				continue
			}
			versioned := common.NewWellFormedName()
			maps.Copy(versioned, product)
			if err := versioned.Set(common.AttributeVersion, parityWFNEscape(bound)); err != nil {
				t.Fatalf("fixture row %s, bound %s: %v", row.URI, bound, err)
			}
			uris[naming.BindToURI(versioned)] = true
		}
	}
	out := slices.Sorted(maps.Keys(uris))
	for _, u := range out {
		if !validCpe(u) {
			t.Fatalf("fixture CPE %s is not one the API accepts", u)
		}
	}
	return out
}

// parityWFNEscape quotes a version for a WFN: every character but letters,
// digits and the underscore takes a backslash.
func parityWFNEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		plain := r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		if !plain {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// parityUnknown is a well-formed CVE ID no fixture has.
const parityUnknown = "CVE-2099-0000001"

// paritySeeds returns the request lines every golden starts from, in order,
// derived only from the fixtures. A line is "GET <path>" or
// "POST <path> <body>". The recorder walks each paged answer through
// nextCursor.
func paritySeeds(t *testing.T) []string {
	t.Helper()
	ids := parityFixtureIDs(t)
	var out []string
	get := func(path string, q url.Values) {
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
		out = append(out, "GET "+path)
	}
	batch := func(cveIDs []string) {
		b, err := json.Marshal(CveBatchRequest{CveIDs: cveIDs})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, "POST /v1/cves/batch "+string(b))
	}
	lim := func(n string) url.Values { return url.Values{"limit": {n}} }

	// getCve. A whitespace-only ID, and one of 300 characters that passes
	// the pattern.
	for _, id := range ids {
		get("/v1/cves/"+id, nil)
	}
	long := "CVE-2024-" + strings.Repeat("1", 291)
	for _, id := range []string{parityUnknown, "cve-2024-1", "CVE-2024-123", "%20", long} {
		get("/v1/cves/"+id, nil)
	}

	// getCvesBatch.
	for chunk := range slices.Chunk(ids, 50) {
		batch(chunk)
	}
	batch([]string{ids[0], parityUnknown, ids[0], ids[len(ids)-1], ids[len(ids)-1], "CVE-2099-0000002"})
	var many []string
	for i := range 51 {
		many = append(many, fmt.Sprintf("CVE-2099-%07d", i+1))
	}
	batch(many)
	batch([]string{})

	// listCveIds.
	get("/v1/cves/ids", nil)
	get("/v1/cves/ids", lim("1"))
	get("/v1/cves/ids", lim("2"))
	get("/v1/cves/ids", url.Values{"cursor": {"!!"}})
	get("/v1/cves/ids", lim("0"))
	get("/v1/cves/ids", lim("51"))

	// listCveIds?cpe= and listCvesByCpe.
	for _, cpe := range parityCpeURIs(t) {
		get("/v1/cves/ids", url.Values{"cpe": {cpe}, "limit": {"1"}})
		get("/v1/cves/by-cpe", url.Values{"cpe": {cpe}, "limit": {"1"}})
		get("/v1/cves/by-cpe", url.Values{"cpe": {cpe}})
	}
	for _, cpe := range []string{
		"cpe:/:acme:gadget", "cpe:2.3:a:acme:gadget:1.0:*:*:*:*:*:*:*", "cpe:/a", " ",
		"cpe:/a:acme:" + strings.Repeat("p", 288), "cpe:/a:...:...",
	} {
		get("/v1/cves/ids", url.Values{"cpe": {cpe}})
		get("/v1/cves/by-cpe", url.Values{"cpe": {cpe}})
	}

	// listCveAdvisories.
	for _, feed := range []string{FeedEUVD, FeedFortinet, FeedPaloAlto, FeedCisco} {
		get("/v1/cves/advisories/"+feed, nil)
		get("/v1/cves/advisories/"+feed, lim("1"))
	}
	for _, feed := range []string{FeedJVN, FeedNVD, "nosuch"} {
		get("/v1/cves/advisories/"+feed, nil)
	}
	get("/v1/cves/advisories/cisco", url.Values{"cursor": {"!!"}})
	return out
}

// cveHandler serves r through the full API, as serve does.
func cveHandler(t *testing.T, r Reader) http.Handler {
	t.Helper()
	a, err := api.New(Register(r, slog.New(slog.DiscardHandler)))
	if err != nil {
		t.Fatal(err)
	}
	return a.Handler()
}

// parityDo sends the request line to h and returns the status and the body
// without its trailing newline. A body must be one line, so a golden line
// holds it whole.
func parityDo(t *testing.T, h http.Handler, line string) (status int, body []byte) {
	t.Helper()
	method, rest, _ := strings.Cut(line, " ")
	path, reqBody := rest, ""
	if method == http.MethodPost {
		path, reqBody, _ = strings.Cut(rest, " ")
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(reqBody))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	b := rec.Body.Bytes()
	if len(b) > 0 {
		trimmed, ok := bytes.CutSuffix(b, []byte("\n"))
		if !ok || bytes.ContainsAny(trimmed, "\n\r\t") {
			t.Fatalf("%s: body %q is not one line ending in a newline", line, b)
		}
		b = trimmed
	}
	return rec.Code, slices.Clone(b)
}

// parityLine is one recorded answer.
type parityLine struct {
	Request string
	Status  int
	Body    []byte
}

// readParityGolden reads testdata/parity/<name>.golden: one
// "<request>\t<status>\t<body>" line per answer, in request order.
func readParityGolden(t *testing.T, name string) []parityLine {
	t.Helper()
	path := filepath.Join("testdata", "parity", name+".golden")
	b, err := os.ReadFile(path) //nolint:gosec // G304: a golden name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	var out []parityLine
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 64<<20)
	for n := 1; sc.Scan(); n++ {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			t.Fatalf("%s:%d: not <request>\\t<status>\\t<body>", path, n)
		}
		status, err := strconv.Atoi(parts[1])
		if err != nil || len(parts[1]) != 3 {
			t.Fatalf("%s:%d: status %q", path, n, parts[1])
		}
		out = append(out, parityLine{Request: parts[0], Status: status, Body: []byte(parts[2])})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// parityPaged reports whether a request line is a GET of a paged
// operation: listCveIds, listCvesByCpe or listCveAdvisories.
func parityPaged(line string) bool {
	path, ok := strings.CutPrefix(line, "GET ")
	if !ok {
		return false
	}
	p, _, _ := strings.Cut(path, "?")
	return p == "/v1/cves/ids" || p == "/v1/cves/by-cpe" || strings.HasPrefix(p, "/v1/cves/advisories/")
}

// parityNextCursor is the nextCursor of a 200 page of a paged operation,
// or "" for the last page and every other answer.
func parityNextCursor(t *testing.T, line string, status int, body []byte) string {
	t.Helper()
	if status != http.StatusOK || !parityPaged(line) {
		return ""
	}
	var page struct {
		NextCursor string `json:"nextCursor"`
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatalf("%s: %v", line, err)
	}
	return page.NextCursor
}

// parityWithCursor is the GET seed with its cursor set to cursor. The path
// part is kept byte for byte.
func parityWithCursor(t *testing.T, seed, cursor string) string {
	t.Helper()
	p, raw, _ := strings.Cut(strings.TrimPrefix(seed, "GET "), "?")
	q, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	q.Set("cursor", cursor)
	return "GET " + p + "?" + q.Encode()
}

// parityFeedKeys are the CveDetail fields holding a feed's records: arrays
// whose order is unspecified today (GORM Find with no ORDER BY), as is the
// order of every array inside their elements (preloads; Global constraints,
// Order).
var parityFeedKeys = []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}

// parityEqual reports whether got answers as want does: equal bytes, or
// equal after sorting, by their JSON, each feed array of every CVE detail
// and every array nested inside one of their elements. Nothing else is
// reordered: top-level items, cves and cveIds arrays keep their order, and
// object keys, whitespace and every scalar keep their bytes.
func parityEqual(got, want []byte) bool {
	if bytes.Equal(got, want) {
		return true
	}
	g, err := parseParityJSON(got)
	if err != nil {
		return false
	}
	w, err := parseParityJSON(want)
	if err != nil {
		return false
	}
	return bytes.Equal(g.canonical(false), w.canonical(false))
}

// parityJSON is a JSON value parsed without losing a byte of its scalars or
// keys: an object keeps its keys in order, raw as written, and a scalar is
// its raw text.
type parityJSON struct {
	kind    byte     // '{', '[' or 0 for a scalar
	rawKeys [][]byte // an object's keys as written, quotes included
	keys    []string // the same keys, decoded
	elems   []*parityJSON
	raw     []byte // a scalar
}

func parseParityJSON(b []byte) (*parityJSON, error) {
	b = bytes.TrimSpace(b)
	if len(b) == 0 {
		return nil, fmt.Errorf("empty JSON value")
	}
	if b[0] != '{' && b[0] != '[' {
		if !json.Valid(b) {
			return nil, fmt.Errorf("not JSON: %q", b)
		}
		return &parityJSON{raw: b}, nil
	}
	n := &parityJSON{kind: b[0]}
	dec := json.NewDecoder(bytes.NewReader(b))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	for dec.More() {
		if n.kind == '{' {
			start := dec.InputOffset()
			tok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key, ok := tok.(string)
			if !ok {
				return nil, fmt.Errorf("object key %v", tok)
			}
			n.keys = append(n.keys, key)
			n.rawKeys = append(n.rawKeys, bytes.TrimLeft(b[start:dec.InputOffset()], ", \t\r\n"))
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		child, err := parseParityJSON(raw)
		if err != nil {
			return nil, err
		}
		n.elems = append(n.elems, child)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing data after a JSON value")
	}
	return n, nil
}

// isDetail reports whether n is a CveDetail object: cveId and the eight
// feed keys, in that order.
func (n *parityJSON) isDetail() bool {
	return n.kind == '{' && slices.Equal(n.keys, append([]string{"cveId"}, parityFeedKeys...))
}

// canonical writes n compactly, keys in their order and scalars as written;
// sorted sorts every array within n by its elements' canonical bytes. A
// detail's feed arrays are written sorted, whatever sorted says.
func (n *parityJSON) canonical(sorted bool) []byte { return n.write(sorted, true) }

// plain writes n compactly with no array sorted: a compact body's own
// bytes.
func (n *parityJSON) plain() []byte { return n.write(false, false) }

func (n *parityJSON) write(sorted, details bool) []byte {
	switch n.kind {
	case '{':
		detail := details && !sorted && n.isDetail()
		var b bytes.Buffer
		b.WriteByte('{')
		for i, child := range n.elems {
			if i > 0 {
				b.WriteByte(',')
			}
			b.Write(n.rawKeys[i])
			b.WriteByte(':')
			b.Write(child.write(sorted || detail && slices.Contains(parityFeedKeys, n.keys[i]), details))
		}
		b.WriteByte('}')
		return b.Bytes()
	case '[':
		elems := make([][]byte, len(n.elems))
		for i, child := range n.elems {
			elems[i] = child.write(sorted, details)
		}
		if sorted {
			slices.SortFunc(elems, bytes.Compare)
		}
		return append(append([]byte{'['}, bytes.Join(elems, []byte{','})...), ']')
	}
	return n.raw
}
