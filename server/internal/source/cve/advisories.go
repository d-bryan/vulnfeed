package cve

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// AdvisoryCves is one advisory of an advisory feed and the CVEs it covers:
// the item of listCveAdvisories (04-DOMAIN-MODEL.md; FR-005).
type AdvisoryCves struct {
	AdvisoryID string   `json:"advisoryId" example:"cisco-sa-asaftd-websrvs-dos-X8gNucD2" doc:"The advisory's ID, as its feed writes it."`
	CveIDs     []string `json:"cveIds" doc:"The CVE IDs the advisory covers, each once, in numeric order. An advisory that names no CVE is not listed."`
}

// advisoryFeeds are the feeds listCveAdvisories serves: those whose
// generations hold an advisory table, the pairs upstream's GetAdvisories*
// read at v0.16.2 (rules.go). JVN is not one of them, whatever the
// configuration: the owner answered Q-003 No (design D5).
var advisoryFeeds = map[string]bool{
	FeedEUVD:     true,
	FeedFortinet: true,
	FeedPaloAlto: true,
	FeedCisco:    true,
}

// advisoryList turns an advisory-to-CVEs map into items ordered by
// advisory ID (byte order: the feeds' formats differ), each with its CVE
// IDs sorted numerically and listed once (design D2, D5).
//
// Only IDs in the CVE form stay in cveIds, because upstream's cisco and
// paloalto tables keep an advisory's own ID in cve_id when it names no CVE,
// and an advisory left with none is not listed
// (fix-api-data-edge-cases D1, D2, O1). The filter runs once, when the list
// is built for the cache, so pages stay full.
func advisoryList(m map[string][]string) []AdvisoryCves {
	out := make([]AdvisoryCves, 0, len(m))
	for id, cves := range m {
		cves = slices.DeleteFunc(slices.Clone(cves), func(c string) bool { return !cveid.Valid(c) })
		if len(cves) == 0 {
			continue
		}
		cveid.Sort(cves)
		out = append(out, AdvisoryCves{AdvisoryID: id, CveIDs: slices.Compact(cves)})
	}
	slices.SortFunc(out, func(a, b AdvisoryCves) int { return strings.Compare(a.AdvisoryID, b.AdvisoryID) })
	return out
}

// advisoryOrder pages advisory lists: a cursor carries an advisory ID, and
// any non-empty ID is a readable cursor key.
var advisoryOrder = api.Order[AdvisoryCves]{
	Key:     func(a AdvisoryCves) string { return a.AdvisoryID },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return key != "" },
}

// ListAdvisories returns the advisories of feed, one of advisoryFeeds, from
// the list cache (design D1, D5). A disabled feed gives nil and reads
// nothing (BR-002); an enabled feed with nothing published gives an empty
// list. The two answer items null and items [], as before the data moved
// (the parity goldens). The slice is shared: callers must not change it.
func (s *Store) ListAdvisories(ctx context.Context, feed string) ([]AdvisoryCves, error) {
	if !advisoryFeeds[feed] {
		return nil, fmt.Errorf("%q is not an advisory feed", feed)
	}
	if !s.enabled(feed) {
		return nil, nil
	}
	v, err := s.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer v.release()
	if _, ok := v.handle(feed); !ok {
		return []AdvisoryCves{}, nil
	}
	advs, _, err := s.lists.GetAt(ctx, v.stamp(), advisoriesPrefix+feed, func(ctx context.Context) (any, int, error) {
		list, err := v.advisories(ctx, feed)
		if err != nil {
			return nil, 0, err
		}
		return list, len(list), nil
	})
	if err != nil {
		return nil, err
	}
	return advs.([]AdvisoryCves), nil
}
