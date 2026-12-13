package cve

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// RDBDriver.Get finds a record under its CveID (CVEMetadata.CVEID for
// mitre) and an EUVD record under each alias, once per alias row; keys
// outside the API's CVE form are dropped and counted.
func TestRecordKeys(t *testing.T) {
	cases := []struct {
		name    string
		rec     any
		want    []string
		dropped int
	}{
		{"nvd", models.Nvd{CveID: "CVE-2024-3400"}, []string{"CVE-2024-3400"}, 0},
		{"nvd malformed", models.Nvd{CveID: "CVE-2024-123"}, nil, 1},
		{"vulncheck", models.Vulncheck{CveID: "CVE-2024-3400"}, []string{"CVE-2024-3400"}, 0},
		{"jvn", models.Jvn{CveID: "CVE-2024-3400"}, []string{"CVE-2024-3400"}, 0},
		{"fortinet", models.Fortinet{CveID: "CVE-2024-3400"}, []string{"CVE-2024-3400"}, 0},
		{"paloalto", models.Paloalto{CveID: "CVE-2024-3400"}, []string{"CVE-2024-3400"}, 0},
		{"paloalto advisory ID", models.Paloalto{AdvisoryID: "PAN-SA-2025-0007", CveID: "PAN-SA-2025-0007"}, nil, 1},
		{"cisco", models.Cisco{CveID: "CVE-2024-20353"}, []string{"CVE-2024-20353"}, 0},
		{"cisco advisory ID", models.Cisco{CveID: "cisco-sa-x"}, nil, 1},
		{"mitre", models.Mitre{CVEMetadata: models.MitreCVEMetadata{CVEID: "CVE-2024-3400"}}, []string{"CVE-2024-3400"}, 0},
		{"euvd aliases", models.Euvd{Aliases: []models.EuvdAlias{
			{Alias: "CVE-2024-20353"}, {Alias: "GHSA-xxxx-yyyy-zzzz"}, {Alias: "CVE-2024-20353"}, {Alias: "CVE-2024-20359"},
		}}, []string{"CVE-2024-20353", "CVE-2024-20353", "CVE-2024-20359"}, 1},
		{"euvd no alias", models.Euvd{}, nil, 0},
	}
	for _, c := range cases {
		got, dropped := recordKeys(c.rec)
		if !slices.Equal(got, c.want) || dropped != c.dropped {
			t.Errorf("%s: recordKeys = %v, %d dropped; want %v, %d", c.name, got, dropped, c.want, c.dropped)
		}
	}
}

// Each feed's records of one CVE sort by their natural key, then their
// JSON bytes.
func TestRecordOrder(t *testing.T) {
	enc := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	cases := []struct {
		feed        string
		first, then any
	}{
		{FeedJVN, models.Jvn{JvnID: "JVNDB-2024-000001", Title: "z"}, models.Jvn{JvnID: "JVNDB-2024-000002", Title: "a"}},
		{FeedEUVD, models.Euvd{EuvdID: "EUVD-2024-0002", Description: "z"}, models.Euvd{EuvdID: "EUVD-2024-0003", Description: "a"}},
		{FeedCisco, models.Cisco{AdvisoryID: "cisco-sa-a", Title: "z"}, models.Cisco{AdvisoryID: "cisco-sa-b", Title: "a"}},
		{FeedPaloAlto, models.Paloalto{AdvisoryID: "PAN-SA-1", Title: "z"}, models.Paloalto{AdvisoryID: "PAN-SA-2", Title: "a"}},
		{FeedFortinet, models.Fortinet{AdvisoryID: "FG-IR-1", Title: "z"}, models.Fortinet{AdvisoryID: "FG-IR-2", Title: "a"}},
		// The same key: the bytes decide.
		{FeedCisco, models.Cisco{AdvisoryID: "cisco-sa-a", Title: "a"}, models.Cisco{AdvisoryID: "cisco-sa-a", Title: "b"}},
		{FeedNVD, models.Nvd{CveID: "CVE-2024-0001", Descriptions: []models.NvdDescription{{Value: "a"}}}, models.Nvd{CveID: "CVE-2024-0001", Descriptions: []models.NvdDescription{{Value: "b"}}}},
		{FeedVulnCheck, models.Vulncheck{CveID: "CVE-2024-0001", Descriptions: []models.VulncheckDescription{{Value: "a"}}}, models.Vulncheck{CveID: "CVE-2024-0001", Descriptions: []models.VulncheckDescription{{Value: "b"}}}},
		{FeedMitre, models.Mitre{DataVersion: "5.0"}, models.Mitre{DataVersion: "5.1"}},
	}
	for _, c := range cases {
		cmp := recordOrder(c.feed)
		a, b := enc(c.first), enc(c.then)
		if cmp(a, b) >= 0 || cmp(b, a) <= 0 || cmp(a, a) != 0 {
			t.Errorf("%s: recordOrder does not put %s before %s", c.feed, a, b)
		}
	}
}

// The CPE rows of each CPE-bearing feed, NVD's with their EnvCpes; none for
// euvd and mitre.
func TestCpeRows(t *testing.T) {
	a := parityCpe("cpe:/a:acme:gadget:1.0", "", "")
	b := parityCpe("cpe:/o:acme:os:2.0", "", "")
	env := []models.NvdEnvCpe{{CpeBase: fxEnvCpe}}
	cases := []struct {
		name string
		rec  any
		want []cpeRow
	}{
		{"nvd", models.Nvd{Cpes: []models.NvdCpe{{CpeBase: a, EnvCpes: env}, {CpeBase: b}}}, []cpeRow{{a, env}, {b, nil}}},
		{"vulncheck", models.Vulncheck{Cpes: []models.VulncheckCpe{{CpeBase: a}}}, []cpeRow{{a, nil}}},
		{"jvn", models.Jvn{Cpes: []models.JvnCpe{{CpeBase: a}, {CpeBase: b}}}, []cpeRow{{a, nil}, {b, nil}}},
		{"fortinet", models.Fortinet{Cpes: []models.FortinetCpe{{CpeBase: b}}}, []cpeRow{{b, nil}}},
		{"paloalto", models.Paloalto{Affected: []models.PaloaltoProduct{{CpeBase: a}}}, []cpeRow{{a, nil}}},
		{"cisco", models.Cisco{Affected: []models.CiscoProduct{{CpeBase: b}}}, []cpeRow{{b, nil}}},
		{"euvd", models.Euvd{Aliases: []models.EuvdAlias{{Alias: "CVE-2024-0001"}}}, nil},
		{"mitre", fxMitre, nil},
	}
	for _, c := range cases {
		got := cpeRows(c.rec)
		if len(got) != len(c.want) {
			t.Errorf("%s: %d rows, want %d", c.name, len(got), len(c.want))
			continue
		}
		for i := range got {
			if got[i].CpeBase != c.want[i].CpeBase || len(got[i].env) != len(c.want[i].env) {
				t.Errorf("%s: row %d = %+v, want %+v", c.name, i, got[i], c.want[i])
			}
		}
	}
}

// GetAdvisories*: (AdvisoryID, CveID) for fortinet, paloalto and cisco,
// (EuvdID, alias) for each EUVD alias with the CVE- prefix; pairs whose
// CVE ID is outside the API's form are dropped (advisoryList drops them
// today) and counted, while an EUVD alias without the prefix is no pair.
func TestAdvisoryPairs(t *testing.T) {
	cases := []struct {
		name    string
		rec     any
		want    [][2]string
		dropped int
	}{
		{"cisco", models.Cisco{AdvisoryID: "cisco-sa-a", CveID: "CVE-2024-20353"}, [][2]string{{"cisco-sa-a", "CVE-2024-20353"}}, 0},
		{"cisco without CVE", models.Cisco{AdvisoryID: "cisco-sa-a", CveID: "cisco-sa-a"}, nil, 1},
		{"paloalto", models.Paloalto{AdvisoryID: "PAN-SA-1", CveID: "CVE-2024-3400"}, [][2]string{{"PAN-SA-1", "CVE-2024-3400"}}, 0},
		{"paloalto without CVE", models.Paloalto{AdvisoryID: "PAN-SA-1", CveID: "PAN-SA-1"}, nil, 1},
		{"fortinet", models.Fortinet{AdvisoryID: "FG-IR-1", CveID: "CVE-2024-3400"}, [][2]string{{"FG-IR-1", "CVE-2024-3400"}}, 0},
		{"euvd", models.Euvd{EuvdID: "EUVD-1", Aliases: []models.EuvdAlias{
			{Alias: "CVE-2024-20353"}, {Alias: "GHSA-xxxx-yyyy-zzzz"}, {Alias: "CVE-2024-123"}, {Alias: "CVE-2024-20353"},
		}}, [][2]string{{"EUVD-1", "CVE-2024-20353"}, {"EUVD-1", "CVE-2024-20353"}}, 1},
		{"nvd", models.Nvd{CveID: "CVE-2024-3400"}, nil, 0},
		{"vulncheck", models.Vulncheck{CveID: "CVE-2024-3400"}, nil, 0},
		{"jvn", models.Jvn{JvnID: "JVNDB-1", CveID: "CVE-2024-3400"}, nil, 0},
		{"mitre", fxMitre, nil, 0},
	}
	for _, c := range cases {
		got, dropped := advisoryPairs(c.rec)
		if !slices.Equal(got, c.want) || dropped != c.dropped {
			t.Errorf("%s: advisoryPairs = %v, %d dropped; want %v, %d", c.name, got, dropped, c.want, c.dropped)
		}
	}
}

// testWriter returns a writer for feed over a fresh build in t.TempDir(),
// with the schema created. The build is discarded when t ends.
func testWriter(t *testing.T, feed string) *writer {
	t.Helper()
	ctx := context.Background()
	b, err := store.NewBuild(ctx, t.TempDir(), Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Discard() })
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	w, err := newWriter(ctx, b.DB, feed, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.release)
	return w
}

// Add refuses a record that is not the feed's model, naming both types.
func TestWriterRejectsWrongModel(t *testing.T) {
	w := testWriter(t, FeedNVD)
	err := w.Add(models.Cisco{CveID: "CVE-2024-3400"}, nil)
	if err == nil || !strings.Contains(err.Error(), "models.Cisco") || !strings.Contains(err.Error(), "models.Nvd") {
		t.Fatalf("Add(models.Cisco) on the nvd writer = %v, want an error naming models.Cisco and models.Nvd", err)
	}
	if w.Emitted() != 0 {
		t.Errorf("Emitted() = %d after a refused record, want 0", w.Emitted())
	}
}

// Review focus 3: with a flush after every record, two Cisco advisories of
// one CVE end in one row holding both, in AdvisoryID order, whichever
// arrives first; each keeps its CPE rows.
func TestWriterMergesAcrossFlushes(t *testing.T) {
	fetchSwap(t, &insertBatch, 1)
	const id = "CVE-2024-20353"
	adv := func(advisory, cpe string) models.Cisco {
		return models.Cisco{
			AdvisoryID: advisory, CveID: id, Title: "Cisco " + advisory,
			Affected:       []models.CiscoProduct{{CpeBase: parityCpe(cpe, "", "")}},
			FirstPublished: paritySecond(2024, 4, 24),
		}
	}
	for _, order := range [][]string{{"cisco-sa-a", "cisco-sa-b"}, {"cisco-sa-b", "cisco-sa-a"}} {
		recs := map[string]models.Cisco{
			"cisco-sa-a": adv("cisco-sa-a", "cpe:/a:cisco:asa:9.1"),
			"cisco-sa-b": adv("cisco-sa-b", "cpe:/a:cisco:ftd:7.0"),
		}
		var in []any
		for _, k := range order {
			in = append(in, recs[k])
		}
		root := t.TempDir()
		m := publishFeed(t, root, FeedCisco, in)
		if m.Records != 1 {
			t.Errorf("emit order %v: %d records, want 1", order, m.Records)
		}
		row := storedRecords(t, root, FeedCisco)[id]
		var got []string
		for _, r := range row.models {
			var c models.Cisco
			if err := json.Unmarshal(r, &c); err != nil {
				t.Fatal(err)
			}
			got = append(got, c.AdvisoryID)
		}
		if want := []string{"cisco-sa-a", "cisco-sa-b"}; !slices.Equal(got, want) {
			t.Errorf("emit order %v: %s holds %v, want %v", order, id, got, want)
		}
		if n := len(storedCpeRows(t, root, FeedCisco)); n != 2 {
			t.Errorf("emit order %v: %d CPE rows, want both advisories' 2", order, n)
		}
	}
}

// bound-ingest-memory D3: once closed, the writer holds no record, and its
// buffer never grew past one batch.
func TestWriterReleasesConsumed(t *testing.T) {
	fetchSwap(t, &insertBatch, 4)
	w := testWriter(t, FeedPaloAlto)
	for i := range 10 {
		rec := models.Paloalto{
			AdvisoryID: "PAN-SA-" + string(rune('a'+i)), CveID: "CVE-2025-1000" + string(rune('0'+i)),
			DatePublic: ptr(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		}
		if err := w.Add(rec, nil); err != nil {
			t.Fatal(err)
		}
		if cap(w.buf) > insertBatch {
			t.Fatalf("buffer capacity %d after %d records, want at most %d", cap(w.buf), i+1, insertBatch)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if len(w.buf) != 0 || cap(w.buf) > insertBatch {
		t.Errorf("after Close the buffer holds %d records with capacity %d, want none and at most %d", len(w.buf), cap(w.buf), insertBatch)
	}
	for _, e := range w.buf[:cap(w.buf)] {
		if e.model != nil || e.keys != nil || e.cpes != nil || e.pairs != nil {
			t.Errorf("a released buffer slot still holds %+v", e)
			break
		}
	}
	if w.Emitted() != 10 || w.Records() != 10 {
		t.Errorf("Emitted() = %d, Records() = %d; want 10 and 10", w.Emitted(), w.Records())
	}
}
