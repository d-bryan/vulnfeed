package cve

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"
)

// filterGolden holds go-cve v0.16.2's filterCveDetailByCpeURI answers over
// the inputs of filterLines, recorded from the linknamed filter while it
// existed (phase 4 Task 6). It keeps the per-detection-method comparison
// TestFilterMatchesLinkname made once the linkname is gone.
var filterGolden = filepath.Join("testdata", "filter.golden")

// filterFeeds names the six feeds the filter decides, in the order it
// decides them.
var filterFeeds = []string{FeedNVD, FeedFortinet, FeedPaloAlto, FeedCisco, FeedVulnCheck, FeedJVN}

// filterMethods returns the detection methods of the records d keeps, per
// feed in filterFeeds order.
func filterMethods(d *models.CveDetail) [][]string {
	out := make([][]string, len(filterFeeds))
	for _, r := range d.Nvds {
		out[0] = append(out[0], r.DetectionMethod)
	}
	for _, r := range d.Fortinets {
		out[1] = append(out[1], r.DetectionMethod)
	}
	for _, r := range d.Paloaltos {
		out[2] = append(out[2], r.DetectionMethod)
	}
	for _, r := range d.Ciscos {
		out[3] = append(out[3], r.DetectionMethod)
	}
	for _, r := range d.Vulnchecks {
		out[4] = append(out[4], r.DetectionMethod)
	}
	for _, r := range d.Jvns {
		out[5] = append(out[5], r.DetectionMethod)
	}
	return out
}

// filterSum is the first 16 hex digits of the SHA-256 of d's JSON: every
// field the filter could change (which records stay, in which order, each
// one's DetectionMethod, and whether an emptied feed is null or []) shows
// in it.
func filterSum(t *testing.T, d *models.CveDetail) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// filterErr writes a filter error, "ok" for none.
func filterErr(err error) string {
	if err != nil {
		return "err " + err.Error()
	}
	return "ok"
}

// filterLines answers filter over three sets of inputs, one golden line per
// call:
//
//   - "detail\t<cve>\t<uri>\t<err>\t<kept>\t<sum>": every fixture detail
//     (matchDetails) filtered by every distinct request of matchGrid. kept
//     lists, for each feed with a record left, "<feed>=<method>,..." in
//     filterFeeds order, or "-" when none is left;
//   - "row\t<uri>\t<row uri>\t<bounds>\t<methods>\t<sum>": every matchGrid
//     case, its row the only CPE of one record in each of the six feeds
//     (matchRowDetails), since the fixtures do not reach every feed's every
//     detection method. methods holds the six details' one method each, in
//     matchRowDetails order, "-" for a record not kept; sum covers the six
//     filtered details;
//   - "nil\t<uri>\t<err>": the nil detail.
//
// sum (filterSum) makes any difference in a filtered detail a difference
// in the line, not only one in kept or methods. filter needs no linkname:
// TestFilterGolden passes the port.
func filterLines(t *testing.T, filter func(string, *models.CveDetail) error) []string {
	t.Helper()
	cases, _ := matchGrid(t)
	var uris []string
	for _, c := range cases {
		uris = append(uris, c.uri)
	}
	slices.Sort(uris)
	uris = slices.Compact(uris)

	var out []string
	for _, d := range matchDetails(t) {
		for _, uri := range uris {
			got := parityCopy(d)
			err := filter(uri, &got)
			var kept []string
			for i, ms := range filterMethods(&got) {
				if len(ms) > 0 {
					kept = append(kept, filterFeeds[i]+"="+strings.Join(ms, ","))
				}
			}
			if len(kept) == 0 {
				kept = []string{"-"}
			}
			out = append(out, fmt.Sprintf("detail\t%s\t%s\t%s\t%s\t%s", d.CveID, uri, filterErr(err), strings.Join(kept, " "), filterSum(t, &got)))
		}
	}

	for _, c := range cases {
		methods := make([]string, 0, len(filterFeeds))
		h := sha256.New()
		for _, d := range matchRowDetails(c.row) {
			got := parityCopy(d)
			err := filter(c.uri, &got)
			m := "-"
			// Each detail holds one feed's record, so at most one method.
			if ms := slices.Concat(filterMethods(&got)...); len(ms) > 0 {
				m = strings.Join(ms, ",")
			}
			if err != nil {
				m += "!" + err.Error()
			}
			methods = append(methods, m)
			h.Write([]byte(filterSum(t, &got)))
		}
		out = append(out, fmt.Sprintf("row\t%s\t%s\t%s\t%s\t%s", c.uri, c.row.URI, matchBounds(c.row), strings.Join(methods, " "), hex.EncodeToString(h.Sum(nil)[:8])))
	}

	for _, uri := range []string{"cpe:/a:acme:gadget", "cpe:2.3:a:acme:gadget:*:*:*:*:*:*:*:*"} {
		out = append(out, fmt.Sprintf("nil\t%s\t%s", uri, filterErr(filter(uri, nil))))
	}
	return out
}

func readFilterGolden(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filterGolden) //nolint:gosec // G304: this package's own testdata file
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// The port's filter answers go-cve's recorded answers line by line, keeps
// and empties fixture details, and the single-row details reach all 16
// detection methods.
func TestFilterGolden(t *testing.T) {
	got := filterLines(t, filterByCpeURI)
	diffLines(t, got, readFilterGolden(t), "filter.golden")

	kept, emptied := 0, 0
	methods := map[string]bool{}
	for _, l := range got {
		f := strings.Split(l, "\t")
		switch f[0] {
		case "detail":
			if f[4] == "-" {
				emptied++
			} else {
				kept++
			}
		case "row":
			for _, m := range strings.Fields(f[4]) {
				if m != "-" {
					methods[m] = true
				}
			}
		}
	}
	if kept == 0 || emptied == 0 {
		t.Errorf("the filter kept records %d times and emptied a detail %d times; want some of each", kept, emptied)
	}
	if len(methods) != 16 {
		t.Errorf("the single-row details reach detection methods %v, want all 16", slices.Sorted(maps.Keys(methods)))
	}
}

// The golden is what the linknamed upstream filter answers over the inputs
// of filterLines. With VULNFEED_RECORD_FILTER=<path> it writes them there.
// Deleted with the linknames; the golden keeps their answers.
func TestFilterGoldenMatchesLinkname(t *testing.T) {
	got := filterLines(t, filterByCpe)
	if path := os.Getenv("VULNFEED_RECORD_FILTER"); path != "" {
		if err := os.WriteFile(path, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil { //nolint:gosec // G703: a path the person recording names
			t.Fatal(err)
		}
		t.Logf("recorded %d lines to %s", len(got), path)
		return
	}
	diffLines(t, got, readFilterGolden(t), "filter.golden")
}
