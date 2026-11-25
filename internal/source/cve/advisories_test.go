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
// store answers without reading: the fake driver has no GetFetchMeta.
func TestListAdvisoriesDisabledFeed(t *testing.T) {
	feeds := defaultCVE
	feeds.Cisco = false
	got, err := storeWith(&fakeDB{}, feeds).ListAdvisories(context.Background(), FeedCisco)
	if err != nil || len(got) != 0 {
		t.Fatalf("ListAdvisories(cisco disabled) = %v, %v; want none, no error", got, err)
	}
}
