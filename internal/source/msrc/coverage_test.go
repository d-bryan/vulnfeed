package msrc

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	supmodel "github.com/vulsio/windows-vuln-feed/pkg/supercedence/model"
	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// leafPaths lists every leaf field path of t as dotted Go field names, such
// as "Products.ScoreSet.BaseScore": struct fields are walked, through
// pointers and slices.
func leafPaths(t reflect.Type) []string {
	var out []string
	var walk func(t reflect.Type, prefix string)
	walk = func(t reflect.Type, prefix string) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		for i := range t.NumField() {
			f := t.Field(i)
			ft := f.Type
			for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
				ft = ft.Elem()
			}
			// An embedded struct of an unexported type still promotes its
			// exported fields, so it is walked; other unexported fields
			// are skipped (CR-056).
			if !f.IsExported() && (!f.Anonymous || ft.Kind() != reflect.Struct) {
				continue
			}
			path := f.Name
			if prefix != "" {
				path = prefix + "." + f.Name
			}
			if ft.Kind() == reflect.Struct {
				walk(ft, path)
				continue
			}
			out = append(out, path)
		}
	}
	walk(t, "")
	return out
}

// nonZeroAt reports whether v has a non-zero value at path, looking through
// pointers and into every slice element.
func nonZeroAt(v reflect.Value, path []string) bool {
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice && len(path) > 0 {
		for i := range v.Len() {
			if nonZeroAt(v.Index(i), path) {
				return true
			}
		}
		return false
	}
	if len(path) == 0 {
		return !v.IsZero()
	}
	return nonZeroAt(v.FieldByName(path[0]), path[1:])
}

// vulnerabilityMapped is every Vulnerability field the mapper reads.
var vulnerabilityMapped = []string{
	"CVEID", "Title", "Description", "FAQs", "Tag", "CNA", "ExploitStatus", "Mitigation", "Workaround",
	"Products.ProductID", "Products.Name", "Products.Impact", "Products.Severity",
	"Products.ScoreSet.BaseScore", "Products.ScoreSet.TemporalScore", "Products.ScoreSet.Vector",
	"Products.KBs.Article", "Products.KBs.RestartRequired", "Products.KBs.SubType",
	"Products.KBs.FixedBuild", "Products.KBs.ArticleURL", "Products.KBs.DownloadURL",
	"URL", "Acknowledgments.Name", "Acknowledgments.URL",
	"Revisions.Number", "Revisions.Date", "Revisions.Description",
}

// supersedenceMapped and supersedenceOmitted classify every Supercedence
// field: the loader stores KBID and the successor KBIDs, which the mapper
// returns (design D4, D10).
var (
	supersedenceMapped  = []string{"KBID", "Supersededby.KBIDs"}
	supersedenceOmitted = map[string]string{
		"UpdateID":               "upstream's build never writes it (pkg/supercedence/builder/builder.go:49-55); O3",
		"Product":                "upstream's build never writes it (pkg/supercedence/builder/builder.go:49-55); O3",
		"Supersededby.UpdateIDs": "upstream's build never writes it (pkg/supercedence/builder/builder.go:49-55); O3",
	}
)

// TestMsrcFieldCoverage fails when upstream gains or loses a field: every
// leaf is mapped or omitted with a reason, nothing listed is stale, and the
// golden fixtures set every mapped Vulnerability field (ADR-003
// mitigation; design D10).
func TestMsrcFieldCoverage(t *testing.T) {
	check := func(name string, typ reflect.Type, mapped []string, omitted map[string]string) {
		leaves := leafPaths(typ)
		for _, p := range leaves {
			_, isOmitted := omitted[p]
			if !slices.Contains(mapped, p) && !isOmitted {
				t.Errorf("%s.%s is neither mapped nor omitted with a reason", name, p)
			}
		}
		for _, p := range mapped {
			if !slices.Contains(leaves, p) {
				t.Errorf("%s: mapped path %s no longer exists upstream", name, p)
			}
		}
		for p, why := range omitted {
			if !slices.Contains(leaves, p) {
				t.Errorf("%s: omitted path %s no longer exists upstream", name, p)
			}
			if strings.TrimSpace(why) == "" {
				t.Errorf("%s.%s is omitted without a reason", name, p)
			}
		}
	}
	check("Vulnerability", reflect.TypeFor[vulnmodel.Vulnerability](), vulnerabilityMapped, nil)
	check("Supercedence", reflect.TypeFor[supmodel.Supercedence](), supersedenceMapped, supersedenceOmitted)

	for _, p := range vulnerabilityMapped {
		if !nonZeroAt(reflect.ValueOf(fixtureVulnerability), strings.Split(p, ".")) {
			t.Errorf("the golden fixture leaves mapped field %s zero", p)
		}
	}
}

// The walker: an embedded struct of an unexported type is walked, since it
// promotes its exported fields; other unexported fields are skipped
// (CR-056).
func TestLeafPaths(t *testing.T) {
	type hidden struct{ B string }
	type inner struct {
		A string
		c string //nolint:unused // proves unexported fields are skipped
	}
	type outer struct {
		ID int64
		hidden
		Items []inner
		Ptr   *inner
	}
	if got, want := leafPaths(reflect.TypeFor[outer]()), []string{"ID", "hidden.B", "Items.A", "Ptr.A"}; !slices.Equal(got, want) {
		t.Errorf("leafPaths = %v, want %v", got, want)
	}
}
