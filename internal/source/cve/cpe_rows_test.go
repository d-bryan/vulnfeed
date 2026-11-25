package cve

import (
	"strings"
	"testing"
)

// speed-up-cpe-matching design D2: the CPE-row queries, named from
// upstream's models, join each of the six CPE-bearing child tables to its
// parent on its foreign key, verified feeds first. A bump that renames a
// table or column changes the names here, and TestCpeRowsMatchPerCVEPath
// then fails against the real schema.
func TestCpeTableQueries(t *testing.T) {
	tables, err := cpeTables()
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		feed, join string
		kind       cpeRowKind
	}{
		{FeedNVD, `FROM "nvd_cpes" c JOIN "nvds" p ON c."nvd_id" = p."id"`, verifiedRow},
		{FeedFortinet, `FROM "fortinet_cpes" c JOIN "fortinets" p ON c."fortinet_id" = p."id"`, verifiedRow},
		{FeedPaloAlto, `FROM "paloalto_products" c JOIN "paloaltos" p ON c."paloalto_id" = p."id"`, verifiedRow},
		{FeedCisco, `FROM "cisco_products" c JOIN "ciscos" p ON c."cisco_id" = p."id"`, verifiedRow},
		{FeedVulnCheck, `FROM "vulncheck_cpes" c JOIN "vulnchecks" p ON c."vulncheck_id" = p."id"`, vulncheckRow},
		{FeedJVN, `FROM "jvn_cpes" c JOIN "jvns" p ON c."jvn_id" = p."id"`, jvnRow},
	}
	if len(tables) != len(want) {
		t.Fatalf("cpeTables() has %d tables, want %d", len(tables), len(want))
	}
	for i, w := range want {
		got := tables[i]
		if got.feed != w.feed || got.kind != w.kind {
			t.Errorf("table %d = %s (kind %d), want %s (kind %d)", i, got.feed, got.kind, w.feed, w.kind)
		}
		for _, part := range []string{
			w.join,
			`SELECT COALESCE(p."cve_id", ''), COALESCE(c."uri", ''), COALESCE(c."version_start_excluding", ''), COALESCE(c."version_start_including", ''), COALESCE(c."version_end_excluding", ''), COALESCE(c."version_end_including", '')`,
			`WHERE c."part" = $1 AND c."vendor" = $2 AND c."product" = $3`,
		} {
			if !strings.Contains(got.query, part) {
				t.Errorf("%s query\n  %s\nlacks\n  %s", got.feed, got.query, part)
			}
		}
	}
}
