package cve

import (
	"bytes"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vulsio/go-cve-dictionary/models"
)

// TestParity is the storage-move check of owned-sqlite-storage phase 4
// (spec section 6, Verification): for each scenario, the feeds it loaded
// are published through LoadFile into a fresh storage.dir, and every line
// of its golden, recorded from the PostgreSQL path, answers the same status
// and the same body through the full API. Bodies compare byte for byte,
// or with parityEqual where today's arrays have no specified order; how
// many needed it is logged.
func TestParity(t *testing.T) {
	replayed, recorded, exact := 0, 0, 0
	for _, sc := range parityScenarios {
		recorded += len(readParityGolden(t, sc.Name))
		t.Run(sc.Name, func(t *testing.T) {
			root := t.TempDir()
			publishParity(t, root, sc.Loaded...)
			h := cveHandler(t, newTestStore(t, root, sc.Feeds))
			for _, l := range readParityGolden(t, sc.Name) {
				replayed++
				status, body := parityDo(t, h, l.Request)
				if bytes.Equal(body, l.Body) {
					exact++
				} else {
					t.Logf("equal only as multisets: %s", l.Request)
				}
				if status != l.Status || !parityEqual(body, l.Body) {
					t.Errorf("%s:\n got %d %s\nwant %d %s", l.Request, status, parityClip(body), l.Status, parityClip(l.Body))
				}
			}
		})
	}
	if replayed != recorded || replayed == 0 {
		t.Errorf("replayed %d requests, the goldens hold %d lines; want every line replayed", replayed, recorded)
	}
	t.Logf("replayed %d of %d recorded lines; %d bodies equal byte for byte, %d equal as multisets", replayed, recorded, exact, replayed-exact)
}

// parityClip shortens a body for a failure message.
func parityClip(b []byte) string {
	const most = 800
	if len(b) <= most {
		return string(b)
	}
	return string(b[:most]) + "..."
}

// The recorded goldens are exactly one file per scenario. In each, the
// lines are the seeds in order, each followed by the further pages of its
// walk, every one carrying the previous page's nextCursor. A scenario with
// nothing to read answers only 404s, empty pages, empty batches and 4xx
// problems.
func TestParityGoldens(t *testing.T) {
	names := parityGoldenNames()
	files, err := filepath.Glob(filepath.Join("testdata", "parity", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimSuffix(filepath.Base(f), ".golden"))
	}
	if !slices.Equal(got, names) {
		t.Fatalf("golden files %v, want %v", got, names)
	}

	seeds := paritySeeds(t)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			lines := readParityGolden(t, name)
			next, seed, cursor := 0, "", ""
			for i, l := range lines {
				switch {
				case cursor != "":
					if want := parityWithCursor(t, seed, cursor); l.Request != want {
						t.Fatalf("line %d: %s, want the next page %s", i+1, l.Request, want)
					}
				case next < len(seeds) && l.Request == seeds[next]:
					seed = seeds[next]
					next++
				default:
					t.Fatalf("line %d: %s, want the seed %s", i+1, l.Request, seeds[min(next, len(seeds)-1)])
				}
				cursor = parityNextCursor(t, l.Request, l.Status, l.Body)
			}
			if cursor != "" {
				t.Errorf("the last line has a nextCursor with no page after it")
			}
			if next != len(seeds) {
				t.Errorf("recorded %d of the %d seeds; the next is %s", next, len(seeds), seeds[next])
			}
			if name != "never" && name != "none" {
				return
			}
			// Today's empty answers, byte for byte: the SQLite path must
			// answer the same null or [].
			empty := []string{`{"items":null}`, `{"items":[]}`, `{"cves":null}`}
			for _, l := range lines {
				ok := l.Status == http.StatusNotFound || l.Status == http.StatusUnprocessableEntity ||
					l.Status == http.StatusOK && slices.Contains(empty, string(l.Body))
				if !ok {
					t.Errorf("%s: %d %s, want a 404, an empty answer or a 422", l.Request, l.Status, l.Body)
				}
			}
		})
	}
}

// parityDetail is a CveDetail body with two NVD records, one Cisco record
// with two references, and the other feeds null.
const parityDetail = `{"cveId":"CVE-2024-3400","nvd":[{"cveId":"CVE-2024-3400","cpes":[{"uri":"cpe:/a:x:y:1"},{"uri":"cpe:/a:x:y:2"}]},` +
	`{"cveId":"CVE-2024-3400","descriptions":[{"lang":"en","value":"b"}]}],"vulncheck":null,"euvd":null,` +
	`"cisco":[{"advisoryId":"cisco-sa-1","references":[{"link":"https://a"},{"link":"https://b"}]}],` +
	`"paloalto":null,"mitre":null,"fortinet":null,"jvn":null}`

// parityDetailPermuted is parityDetail with its nvd array, the first NVD
// record's cpes and cisco[0].references each in the other order.
const parityDetailPermuted = `{"cveId":"CVE-2024-3400","nvd":[{"cveId":"CVE-2024-3400","descriptions":[{"lang":"en","value":"b"}]},` +
	`{"cveId":"CVE-2024-3400","cpes":[{"uri":"cpe:/a:x:y:2"},{"uri":"cpe:/a:x:y:1"}]}],"vulncheck":null,"euvd":null,` +
	`"cisco":[{"advisoryId":"cisco-sa-1","references":[{"link":"https://b"},{"link":"https://a"}]}],` +
	`"paloalto":null,"mitre":null,"fortinet":null,"jvn":null}`

// parityEqual sorts only the arrays of unspecified order (Global
// constraints, Order), and is lossless otherwise: every recorded body
// rewrites to itself unsorted, and a change to any byte of a detail is a
// difference.
func TestParityEqual(t *testing.T) {
	other := strings.ReplaceAll(parityDetail, "CVE-2024-3400", "CVE-2024-3401")
	equal := []struct{ name, got, want string }{
		{"detail", parityDetailPermuted, parityDetail},
		{"batch", `{"cves":[` + parityDetailPermuted + `,` + other + `]}`, `{"cves":[` + parityDetail + `,` + other + `]}`},
		{"page", `{"items":[` + parityDetailPermuted + `],"nextCursor":"Q1ZF"}`, `{"items":[` + parityDetail + `],"nextCursor":"Q1ZF"}`},
	}
	for _, c := range equal {
		if !parityEqual([]byte(c.got), []byte(c.want)) {
			t.Errorf("%s: parityEqual(permuted, recorded) = false, want true", c.name)
		}
	}

	notEqual := []struct{ name, got, want string }{
		{"items order", `{"items":[` + other + `,` + parityDetail + `]}`, `{"items":[` + parityDetail + `,` + other + `]}`},
		{"cves order", `{"cves":[` + other + `,` + parityDetail + `]}`, `{"cves":[` + parityDetail + `,` + other + `]}`},
		{"ids order", `{"items":["CVE-2024-0002","CVE-2024-0001"]}`, `{"items":["CVE-2024-0001","CVE-2024-0002"]}`},
		{"cveIds order", `{"items":[{"advisoryId":"a","cveIds":["CVE-2024-0002","CVE-2024-0001"]}]}`, `{"items":[{"advisoryId":"a","cveIds":["CVE-2024-0001","CVE-2024-0002"]}]}`},
		{"key order", `{"nextCursor":"x","items":null}`, `{"items":null,"nextCursor":"x"}`},
		// The same string, escaped as encoding/json does by default and not.
		{"escape", `{"items":["` + "\\" + `u003c"]}`, `{"items":["<"]}`},
		{"number text", `{"a":1.0}`, `{"a":1}`},
		{"not JSON", `{"items":`, `{"items":null}`},
	}
	for _, c := range notEqual {
		if parityEqual([]byte(c.got), []byte(c.want)) {
			t.Errorf("%s: parityEqual(%s, %s) = true, want false", c.name, c.got, c.want)
		}
	}

	// A changed letter or digit anywhere in a permuted detail, whether in
	// a key, a string or a number, is a difference.
	for i := range len(parityDetailPermuted) {
		c := parityDetailPermuted[i]
		var swap byte
		switch {
		case c >= 'a' && c <= 'y', c >= 'A' && c <= 'Y', c >= '0' && c <= '8':
			swap = c + 1
		case c == 'z', c == 'Z', c == '9':
			swap = c - 1
		default:
			continue
		}
		changed := []byte(parityDetailPermuted)
		changed[i] = swap
		if parityEqual(changed, []byte(parityDetail)) {
			t.Errorf("byte %d changed (%q to %q) still compares equal", i, c, swap)
		}
	}

	// On the recorded bodies: each rewrites to its own bytes (lossless);
	// reversing every array of unspecified order still compares equal;
	// reversing a top-level list of two or more different items does not.
	permuted, reordered := 0, 0
	for _, name := range parityGoldenNames() {
		for _, l := range readParityGolden(t, name) {
			n, err := parseParityJSON(l.Body)
			if err != nil {
				t.Errorf("%s: %s: %v", name, l.Request, err)
				continue
			}
			if got := n.plain(); !bytes.Equal(got, l.Body) {
				t.Errorf("%s: %s: rewrites to\n%s\nwant\n%s", name, l.Request, got, l.Body)
			}
			if r := n.reversed(false).plain(); !bytes.Equal(r, l.Body) {
				permuted++
				if !parityEqual(r, l.Body) {
					t.Errorf("%s: %s: its unspecified-order arrays reversed compare unequal", name, l.Request)
				}
			}
			if r := n.reversedTop(); r != nil && !bytes.Equal(r, l.Body) {
				reordered++
				if parityEqual(r, l.Body) {
					t.Errorf("%s: %s: its top-level list reversed compares equal", name, l.Request)
				}
			}
		}
	}
	if permuted == 0 || reordered == 0 {
		t.Errorf("recorded bodies give %d permutable and %d reorderable answers; want some of each", permuted, reordered)
	}
}

// reversed is n with every array canonical would sort reversed instead.
func (n *parityJSON) reversed(sorted bool) *parityJSON {
	out := *n
	out.elems = make([]*parityJSON, len(n.elems))
	detail := n.kind == '{' && !sorted && n.isDetail()
	for i, child := range n.elems {
		s := sorted || n.kind == '{' && detail && slices.Contains(parityFeedKeys, n.keys[i])
		out.elems[i] = child.reversed(s)
	}
	if n.kind == '[' && sorted {
		slices.Reverse(out.elems)
	}
	return &out
}

// reversedTop is the body with its top-level items or cves array reversed,
// or nil when it has none.
func (n *parityJSON) reversedTop() []byte {
	if n.kind != '{' {
		return nil
	}
	for i, k := range n.keys {
		if (k == "items" || k == "cves") && n.elems[i].kind == '[' && len(n.elems[i].elems) > 1 {
			out := *n
			out.elems = slices.Clone(n.elems)
			list := *n.elems[i]
			list.elems = slices.Clone(list.elems)
			slices.Reverse(list.elems)
			out.elems[i] = &list
			return out.plain()
		}
	}
	return nil
}

// Every value the parity fixtures store reaches PostgreSQL unchanged, so
// the goldens record the fixtures themselves: each time has whole
// microseconds and each string is valid UTF-8, has no NUL and fits
// varchar(255).
func TestParityFixturesFitPostgres(t *testing.T) {
	var all []any
	for _, feed := range parityFeedOrder {
		all = append(all, parityRecords(feed)...)
	}
	for _, n := range parityNvd(t) {
		all = append(all, n)
	}
	for _, m := range parityMitre(t) {
		all = append(all, m)
	}
	if len(all) == 0 {
		t.Fatal("no fixtures")
	}
	for _, r := range all {
		parityWalk(reflect.ValueOf(r), reflect.TypeOf(r).Name(), func(path string, v reflect.Value) {
			switch x := v.Interface().(type) {
			case time.Time:
				if !x.Equal(x.Truncate(time.Microsecond)) {
					t.Errorf("%s = %v has a fraction of a microsecond", path, x)
				}
			case string:
				if !utf8.ValidString(x) || strings.ContainsRune(x, 0) || len(x) > 255 {
					t.Errorf("%s = %q: want valid UTF-8, no NUL, at most 255 bytes", path, x)
				}
			}
		})
	}
}

// parityWalk calls leaf with every string and time.Time inside v.
func parityWalk(v reflect.Value, path string, leaf func(path string, v reflect.Value)) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			parityWalk(v.Elem(), path, leaf)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			parityWalk(v.Index(i), path+"["+strconv.Itoa(i)+"]", leaf)
		}
	case reflect.Struct:
		if v.Type() == timeType {
			leaf(path, v)
			return
		}
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				parityWalk(v.Field(i), path+"."+v.Type().Field(i).Name, leaf)
			}
		}
	case reflect.String:
		leaf(path, v)
	}
}

// parityRecords builds every fixture afresh: changing what one call
// returned, as a writer that zeroes what it consumed does, changes neither
// a later call nor the coverage fixtures.
func TestParityRecordsAreFresh(t *testing.T) {
	first := parityRecords(FeedVulnCheck)[0].(models.Vulncheck)
	first.Cpes[0].URI = "changed"
	first.Descriptions[0].Value = "changed"
	if fxVulncheck.Cpes[0].URI == "changed" || fxVulncheck.Descriptions[0].Value == "changed" {
		t.Fatal("parityRecords shares memory with fxVulncheck")
	}
	again := parityRecords(FeedVulnCheck)[0].(models.Vulncheck)
	if again.Cpes[0].URI == "changed" {
		t.Fatal("parityRecords shares memory between calls")
	}
	pa := parityRecords(FeedPaloAlto)[0].(models.Paloalto)
	*pa.DatePublic = time.Time{}
	if fxPaloalto.DatePublic.IsZero() {
		t.Fatal("parityRecords shares fxPaloalto's DatePublic")
	}
	for _, feed := range parityFeedOrder {
		a, b := parityRecords(feed), parityRecords(feed)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("parityRecords(%s) differs between calls", feed)
		}
	}
}
