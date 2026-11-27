package msrc

import (
	"errors"
	"slices"
	"strings"
	"testing"

	supmodel "github.com/vulsio/windows-vuln-feed/pkg/supercedence/model"
	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// readAll drains a record reader.
func readAll[T any](t *testing.T, r *records[T]) ([]*T, error) {
	t.Helper()
	var out []*T
	for {
		v, err := r.Next()
		if err != nil || v == nil {
			return out, err
		}
		out = append(out, v)
	}
}

// Hand-built records (design D11: no real MSRC data is committed).
const vulnJSON = `[
 {"CVEID":"CVE-2099-0001","Title":"First","Products":[{"ProductID":"1","Name":"Windows","ScoreSet":{"BaseScore":"9.8"},"KBs":[{"Article":"5000001"}]}],
  "Revisions":[{"Number":"1.0","Date":"2099-01-01T08:00:00","Description":"<p>Info</p>"}]},
 {"CVEID":"ADV990001","Products":null},
 {"CVEID":"CVE-2099-0002","Products":[],"Unknown":"ignored"}
]`

// Spec msrc-source, "MSRC input is checked before it is stored": element by
// element, in order; unknown fields are ignored (design D3).
func TestDecodeVulnerabilities(t *testing.T) {
	r, err := newVulnerabilities(strings.NewReader(vulnJSON), recordBudget)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, v := range got {
		ids = append(ids, v.CVEID)
	}
	if want := []string{"CVE-2099-0001", "ADV990001", "CVE-2099-0002"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	p := got[0].Products[0]
	if p.ScoreSet == nil || p.ScoreSet.BaseScore != "9.8" || p.KBs[0].Article != "5000001" || got[0].Revisions[0].Description != "<p>Info</p>" {
		t.Errorf("first record decoded as %+v", got[0])
	}
}

// Supersedence entries in order; an entry with no successors is skipped.
func TestDecodeSupersedence(t *testing.T) {
	const in = `[{"KBID":"4503327","Supersededby":{"KBIDs":["4507469","4511553"]}},{"KBID":"4507469","Supersededby":{"KBIDs":["4511553"]}}]`
	r, err := newSupersedences(strings.NewReader(in), recordBudget)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].KBID != "4503327" || !slices.Equal(got[0].Supersededby.KBIDs, []string{"4507469", "4511553"}) || got[1].KBID != "4507469" {
		t.Errorf("decoded %+v", got)
	}
}

// Design D3: upstream writes no entry without successors; one carries no
// supersedence (O4), so it is skipped rather than stored.
func TestDecodeSkipsEmptySupersedence(t *testing.T) {
	const in = `[{"KBID":"1000001"},{"KBID":"1000002","Supersededby":{}},{"KBID":"1000003","Supersededby":{"KBIDs":[]}},{"KBID":"1000004","Supersededby":{"KBIDs":["1000005"]}}]`
	r, err := newSupersedences(strings.NewReader(in), recordBudget)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].KBID != "1000004" {
		t.Errorf("kept %+v, want only 1000004", got)
	}
}

// Spec msrc-source, "MSRC input is checked before it is stored": scenario
// "Malformed file", and the checks of design D3. Each error names the file,
// and the record's ID where there is one.
func TestDecodeRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		supersedence bool
		in           string
		want         []string
	}{
		"not an array":        {false, `{"CVEID":"CVE-2099-0001"}`, []string{vulnerabilityFile, "not a JSON array"}},
		"empty input":         {false, ``, []string{vulnerabilityFile}},
		"unterminated array":  {false, `[{"CVEID":"CVE-2099-0001"}`, []string{vulnerabilityFile}},
		"trailing data":       {false, `[] x`, []string{vulnerabilityFile, "after the array"}},
		"second array":        {false, `[][]`, []string{vulnerabilityFile, "after the array"}},
		"malformed record":    {false, `[{"CVEID":"CVE-2099-0001",}]`, []string{vulnerabilityFile}},
		"wrong type":          {false, `[{"CVEID":7}]`, []string{vulnerabilityFile}},
		"empty CVEID":         {false, `[{"CVEID":"","Title":"x"}]`, []string{vulnerabilityFile, "no CVEID"}},
		"NUL in nested text":  {false, `[{"CVEID":"CVE-2099-0003","Products":[{"Name":"W","KBs":[{"Article":"5\u0000"}]}]}]`, []string{vulnerabilityFile, "CVE-2099-0003", "NUL"}},
		"NUL in FAQ":          {false, `[{"CVEID":"CVE-2099-0004","FAQs":["a\u0000"]}]`, []string{vulnerabilityFile, "CVE-2099-0004", "NUL"}},
		"empty KBID":          {true, `[{"KBID":"","Supersededby":{"KBIDs":["1"]}}]`, []string{supersedenceFile, "no KBID"}},
		"empty successor":     {true, `[{"KBID":"4503327","Supersededby":{"KBIDs":["4507469",""]}}]`, []string{supersedenceFile, "4503327", "empty successor"}},
		"NUL in supersedence": {true, `[{"KBID":"4503327","Supersededby":{"KBIDs":["45\u0000"]}}]`, []string{supersedenceFile, "4503327", "NUL"}},
		"supersedence object": {true, `{}`, []string{supersedenceFile, "not a JSON array"}},
	} {
		t.Run(name, func(t *testing.T) {
			var err error
			if tc.supersedence {
				var r *records[supmodel.Supercedence]
				if r, err = newSupersedences(strings.NewReader(tc.in), recordBudget); err == nil {
					_, err = readAll(t, r)
				}
			} else {
				var r *records[vulnmodel.Vulnerability]
				if r, err = newVulnerabilities(strings.NewReader(tc.in), recordBudget); err == nil {
					_, err = readAll(t, r)
				}
			}
			if err == nil {
				t.Fatal("no error")
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not name %q", err, w)
				}
			}
		})
	}
}

// Go's decoder replaces invalid UTF-8 with U+FFFD, so it never reaches
// PostgreSQL (design D3).
func TestDecodeInvalidUTF8(t *testing.T) {
	r, err := newVulnerabilities(strings.NewReader("[{\"CVEID\":\"CVE-2099-0005\",\"Title\":\"a\xffb\"}]"), recordBudget)
	if err != nil {
		t.Fatal(err)
	}
	got, err := readAll(t, r)
	if err != nil || len(got) != 1 || got[0].Title != "a�b" {
		t.Errorf("decoded %+v, %v; want the title with U+FFFD", got, err)
	}
}

// Spec msrc-source, "Each MSRC record has a size budget" (harden-ingest-fetch
// design D6, O3 a), at the real 16 MiB budget.
func TestDecodeRecordBudget(t *testing.T) {
	const mib = 1 << 20
	if recordBudget != 16*mib {
		t.Fatalf("recordBudget = %d, want 16 MiB (owner decision O3 a)", recordBudget)
	}

	t.Run("one huge record", func(t *testing.T) {
		in := `[{"CVEID":"CVE-2099-0001"},{"CVEID":"CVE-2099-0002","Title":"` + strings.Repeat("x", 17*mib) + `"}]`
		r, err := newVulnerabilities(strings.NewReader(in), recordBudget)
		if err != nil {
			t.Fatal(err)
		}
		got, err := readAll(t, r)
		if len(got) != 1 {
			t.Errorf("decoded %d records before the huge one, want 1", len(got))
		}
		for _, w := range []string{vulnerabilityFile, "record 2", "record too large", "16 MiB"} {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("error = %v, want one naming %q", err, w)
			}
		}
		if !errors.Is(err, errRecordTooLarge) {
			t.Errorf("error = %v, want errRecordTooLarge", err)
		}
	})

	t.Run("long whitespace run", func(t *testing.T) {
		in := `[{"KBID":"1","Supersededby":{"KBIDs":["2"]}},` + strings.Repeat(" ", 17*mib) + `{"KBID":"2","Supersededby":{"KBIDs":["3"]}}]`
		r, err := newSupersedences(strings.NewReader(in), recordBudget)
		if err != nil {
			t.Fatal(err)
		}
		_, err = readAll(t, r)
		for _, w := range []string{supersedenceFile, "record too large"} {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("error = %v, want one naming %q", err, w)
			}
		}
	})

	t.Run("whitespace after the array", func(t *testing.T) {
		in := `[{"KBID":"1","Supersededby":{"KBIDs":["2"]}}]` + strings.Repeat("\n", 17*mib)
		r, err := newSupersedences(strings.NewReader(in), recordBudget)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = readAll(t, r); err == nil || !strings.Contains(err.Error(), "record too large") {
			t.Errorf("error = %v, want record too large", err)
		}
	})

	t.Run("records under the budget", func(t *testing.T) {
		big := strings.Repeat("y", 16*mib-1024)
		in := "[\n " + `{"CVEID":"CVE-2099-0001","Title":"` + big + `"},` + "\n " + `{"CVEID":"CVE-2099-0002","Title":"` + big + `"}` + "\n]\n"
		r, err := newVulnerabilities(strings.NewReader(in), recordBudget)
		if err != nil {
			t.Fatal(err)
		}
		got, err := readAll(t, r)
		if err != nil || len(got) != 2 || len(got[1].Title) != len(big) {
			t.Fatalf("decoded %d records, %v; want both 16 MiB minus 1 KiB records", len(got), err)
		}
	})
}
