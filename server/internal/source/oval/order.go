package oval

import (
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// sortAdvisories turns goval's advisory -> CVE IDs map into the list
// listOvalAdvisories pages: advisories in byte order of advisoryId, each
// one's CVE IDs once and in numeric order (design D9). Amazon and Fedora
// repeat CVE IDs upstream. The result is never nil. The numeric order is the
// shared one, so an ID not of the API's form sorts last, by text
// (lift-shared-module-code design D5, O2).
func sortAdvisories(m map[string][]string) []OvalAdvisoryCves {
	out := make([]OvalAdvisoryCves, 0, len(m))
	for id, cves := range m {
		ids := slices.Clone(cves)
		cveid.Sort(ids)
		ids = slices.Compact(ids)
		if ids == nil {
			ids = []string{}
		}
		out = append(out, OvalAdvisoryCves{AdvisoryID: id, CveIDs: ids})
	}
	slices.SortFunc(out, func(a, b OvalAdvisoryCves) int { return strings.Compare(a.AdvisoryID, b.AdvisoryID) })
	return out
}
