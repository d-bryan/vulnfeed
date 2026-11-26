package oval

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// sortAdvisories turns goval's advisory -> CVE IDs map into the list
// listOvalAdvisories pages: advisories in byte order of advisoryId, each
// one's CVE IDs once and in numeric order (design D9). Amazon and Fedora
// repeat CVE IDs upstream. The result is never nil.
func sortAdvisories(m map[string][]string) []OvalAdvisoryCves {
	out := make([]OvalAdvisoryCves, 0, len(m))
	for id, cves := range m {
		ids := slices.Clone(cves)
		slices.SortFunc(ids, compareCveID)
		ids = slices.Compact(ids)
		if ids == nil {
			ids = []string{}
		}
		out = append(out, OvalAdvisoryCves{AdvisoryID: id, CveIDs: ids})
	}
	slices.SortFunc(out, func(a, b OvalAdvisoryCves) int { return strings.Compare(a.AdvisoryID, b.AdvisoryID) })
	return out
}

// compareCveID orders CVE IDs by year, then number, as numbers
// (CVE-2006-9999 before CVE-2006-10003). An ID not of the form
// CVE-<year>-<number> sorts after those that are, in byte order.
func compareCveID(a, b string) int {
	ay, an, aok := cveParts(a)
	by, bn, bok := cveParts(b)
	switch {
	case aok && bok:
		if c := cmp.Compare(ay, by); c != 0 {
			return c
		}
		if c := cmp.Compare(an, bn); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	case aok:
		return -1
	case bok:
		return 1
	}
	return strings.Compare(a, b)
}

func cveParts(id string) (year, number int, ok bool) {
	rest, found := strings.CutPrefix(id, "CVE-")
	if !found {
		return 0, 0, false
	}
	y, n, found := strings.Cut(rest, "-")
	if !found {
		return 0, 0, false
	}
	year, yerr := strconv.Atoi(y)
	number, nerr := strconv.Atoi(n)
	return year, number, yerr == nil && nerr == nil
}
