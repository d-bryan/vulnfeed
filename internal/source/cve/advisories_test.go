package cve

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
)

// advisoryReader lists byFeed[feed].
type advisoryReader struct {
	fakeReader
	byFeed map[string][]AdvisoryCves
}

func (f advisoryReader) ListAdvisories(_ context.Context, feed string) ([]AdvisoryCves, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.byFeed[feed], nil
}

// Spec cve-source, "List advisory mappings" (design D5): items ordered by
// advisory ID, each advisory's CVE IDs sorted numerically and once.
func TestAdvisoryList(t *testing.T) {
	got := advisoryList(map[string][]string{
		"cisco-sa-b": {"CVE-2024-10000", "CVE-2024-9999", "CVE-2024-9999"},
		"cisco-sa-a": {"CVE-2023-1234"},
	})
	want := []AdvisoryCves{
		{AdvisoryID: "cisco-sa-a", CveIDs: []string{"CVE-2023-1234"}},
		{AdvisoryID: "cisco-sa-b", CveIDs: []string{"CVE-2024-9999", "CVE-2024-10000"}},
	}
	if !slices.EqualFunc(got, want, func(a, b AdvisoryCves) bool {
		return a.AdvisoryID == b.AdvisoryID && slices.Equal(a.CveIDs, b.CveIDs)
	}) {
		t.Errorf("advisoryList = %+v\nwant %+v", got, want)
	}
}

// Spec cve-source, "Advisory CVE IDs are CVE IDs" (scenarios "Own ID left
// out" and "Malformed CVE ID left out") and "Advisories without a CVE are
// not listed" (fix-api-data-edge-cases D2, O1): only IDs in the CVE form
// stay in cveIds, and an advisory left with none is not listed.
func TestAdvisoryListKeepsCveIDsOnly(t *testing.T) {
	got := advisoryList(map[string][]string{
		"PAN-SA-2015-0005": {"PAN-SA-2015-0005"},
		"cisco-sa-bar":     {"CVE-2024-0002", "CVE-2024-12"},
		"PAN-SA-2024-0001": {"CVE-2024-0001"},
		"cisco-sa-foo":     {"cisco-sa-foo"},
		"cisco-sa-none":    nil,
	})
	want := []AdvisoryCves{
		{AdvisoryID: "PAN-SA-2024-0001", CveIDs: []string{"CVE-2024-0001"}},
		{AdvisoryID: "cisco-sa-bar", CveIDs: []string{"CVE-2024-0002"}},
	}
	if !slices.EqualFunc(got, want, func(a, b AdvisoryCves) bool {
		return a.AdvisoryID == b.AdvisoryID && slices.Equal(a.CveIDs, b.CveIDs)
	}) {
		t.Errorf("advisoryList = %+v\nwant %+v", got, want)
	}
}

// Spec cve-source, "Advisories without a CVE are not listed": scenario
// "Pages stay full" (TEST-012). 30 advisories, 5 of them CVE-less, are one
// page of 25 with no nextCursor.
func TestListCveAdvisoriesSkipsCveLess(t *testing.T) {
	m := map[string][]string{}
	for i := range 30 {
		id := fmt.Sprintf("cisco-sa-%02d", i)
		if i%6 == 5 {
			m[id] = []string{id} // upstream's stand-in for "no CVE"
			continue
		}
		m[id] = []string{"CVE-2024-0001"}
	}
	a := cveAPI(t, advisoryReader{byFeed: map[string][]AdvisoryCves{FeedCisco: advisoryList(m)}})

	rec := serve(t, a, http.MethodGet, "/v1/cves/advisories/cisco", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	p := decodePage[AdvisoryCves](t, rec.Body.Bytes())
	if len(p.Items) != 25 || p.NextCursor != "" {
		t.Errorf("page = %d items, cursor %q; want 25 items and no cursor", len(p.Items), p.NextCursor)
	}
	for i, it := range p.Items {
		if i > 0 && it.AdvisoryID <= p.Items[i-1].AdvisoryID {
			t.Errorf("items out of order at %d: %q after %q", i, it.AdvisoryID, p.Items[i-1].AdvisoryID)
		}
	}
}

// Spec cve-source, "List advisory mappings": scenario "Cisco advisories";
// pages of 25 ordered by advisory ID.
func TestListCveAdvisoriesPages(t *testing.T) {
	var advs []AdvisoryCves
	for i := range 30 {
		advs = append(advs, AdvisoryCves{AdvisoryID: fmt.Sprintf("cisco-sa-%02d", i), CveIDs: []string{"CVE-2024-0001"}})
	}
	a := cveAPI(t, advisoryReader{byFeed: map[string][]AdvisoryCves{FeedCisco: advs}})

	var walked []string
	cursor := ""
	for {
		rec := serve(t, a, http.MethodGet, "/v1/cves/advisories/cisco?cursor="+cursor, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		p := decodePage[AdvisoryCves](t, rec.Body.Bytes())
		if len(p.Items) > 25 {
			t.Fatalf("page of %d, want at most 25", len(p.Items))
		}
		for _, it := range p.Items {
			walked = append(walked, it.AdvisoryID)
		}
		if cursor = p.NextCursor; cursor == "" {
			break
		}
	}
	if len(walked) != 30 || walked[0] != "cisco-sa-00" || walked[29] != "cisco-sa-29" {
		t.Errorf("walk = %v, want the 30 advisories once each, in order", walked)
	}
}

// Spec cve-source, "List advisory mappings": scenarios "JVN" and "Unknown
// feed" (Q-003 answered No).
func TestListCveAdvisoriesUnknownFeeds(t *testing.T) {
	a := cveAPI(t, advisoryReader{byFeed: map[string][]AdvisoryCves{FeedJVN: {{AdvisoryID: "JVNDB-1"}}}})
	for _, feed := range []string{"jvn", "redhat", "nvd", "mitre"} {
		rec := serve(t, a, http.MethodGet, "/v1/cves/advisories/"+feed, "")
		if rec.Code != http.StatusNotFound || !isProblem(rec) {
			t.Errorf("%s: status %d, body %s; want 404 problem+json", feed, rec.Code, rec.Body)
		}
	}
	for _, feed := range []string{"euvd", "fortinet", "paloalto", "cisco"} {
		if rec := serve(t, a, http.MethodGet, "/v1/cves/advisories/"+feed, ""); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", feed, rec.Code)
		}
	}
	op := a.OpenAPI().Paths["/v1/cves/advisories/{feed}"].Get
	if op == nil || op.OperationID != "listCveAdvisories" || !slices.Equal(op.Tags, []string{"cve"}) {
		t.Errorf("operation = %+v, want listCveAdvisories tagged cve", op)
	}
}

// Spec cve-source, "List advisory mappings": scenario "Disabled feed". The
// store answers nil without reading: cisco's generation, of a schema this
// build cannot read, would fail any read.
func TestListAdvisoriesDisabledFeed(t *testing.T) {
	root := t.TempDir()
	publishSchema(t, root, FeedCisco, storeSchemaVersion+1)
	feeds := defaultCVE
	feeds.Cisco = false
	got, err := newTestStore(t, root, feeds).ListAdvisories(context.Background(), FeedCisco)
	if err != nil || got != nil {
		t.Fatalf("ListAdvisories(cisco disabled) = %#v, %v; want nil, no error", got, err)
	}
}
