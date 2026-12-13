package cve

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// coverageRoot is one feed's upstream record type, with every leaf field
// path classified as mapped to our DTO or omitted with a reason (design
// D9). Paths are dotted Go field names relative to the record, embedded
// structs included: "Cvss3.Cvss3.BaseScore".
type coverageRoot struct {
	// slice is the CveDetail field holding this feed's records, e.g. "Nvds".
	slice string
	typ   reflect.Type
	// mapped lists the paths the mapper reads.
	mapped []string
	// omitted maps each deliberately unmapped path, or a subtree such as
	// "Containers.Timeline", to its reason. Paths the structural rules
	// (omitReason) classify need no entry.
	omitted map[string]string
	// fixtures are the upstream records the golden tests map; together they
	// must give every mapped path a non-zero value.
	fixtures []any
}

// coverageRoots is filled one feed at a time (tasks 7.2 to 7.9);
// TestCoverageRootsComplete (task 7.10) requires all eight.
var coverageRoots []coverageRoot

var timeType = reflect.TypeFor[time.Time]()

// leafPaths lists every leaf field path of t: fields of struct type are
// walked (anonymous ones under their type name), as are the element types
// of slices and pointers; time.Time is a leaf.
func leafPaths(t reflect.Type) []reflect.StructField {
	var out []reflect.StructField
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
			if ft.Kind() == reflect.Struct && ft != timeType {
				walk(ft, path)
				continue
			}
			f.Name = path
			out = append(out, f)
		}
	}
	walk(t, "")
	return out
}

// omitReason classifies the fields every upstream model has and no DTO
// carries; any other field must be listed in mapped or omitted.
func omitReason(f reflect.StructField) string {
	last := f.Name[strings.LastIndex(f.Name, ".")+1:]
	switch {
	case last == "ID" && f.Type.Kind() == reflect.Int64:
		return "GORM primary key"
	case strings.HasSuffix(last, "ID") && f.Type.Kind() == reflect.Uint:
		return "GORM foreign key"
	case last == "DetectionMethod":
		return `gorm:"-": set only by upstream's search, never stored`
	case strings.HasPrefix(f.Name, "Model.") || last == "Model":
		return "GORM bookkeeping"
	}
	return ""
}

// omittedBy returns the omitted entry that covers path: the path itself or
// a subtree containing it.
func omittedBy(omitted map[string]string, path string) (string, bool) {
	for key := range omitted {
		if path == key || strings.HasPrefix(path, key+".") {
			return key, true
		}
	}
	return "", false
}

// nonZeroAt reports whether v has a non-zero value at path, looking through
// pointers and into every slice element.
func nonZeroAt(v reflect.Value, path []string) bool {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice {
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

// Design D9 (ADR-003 "New risks"): every upstream field of every registered
// feed is mapped or omitted with a reason, no listed path is stale, and the
// fixtures exercise every mapped path.
func TestFieldCoverage(t *testing.T) {
	for _, r := range coverageRoots {
		t.Run(r.slice, func(t *testing.T) {
			var all []string
			usedOmits := map[string]bool{}
			for _, f := range leafPaths(r.typ) {
				all = append(all, f.Name)
				key, isOmitted := omittedBy(r.omitted, f.Name)
				usedOmits[key] = usedOmits[key] || isOmitted
				isMapped := slices.Contains(r.mapped, f.Name)
				rule := omitReason(f)
				switch {
				case isMapped && (isOmitted || rule != ""):
					t.Errorf("%s is both mapped and omitted", f.Name)
				case isOmitted && key == f.Name && rule != "":
					// A subtree entry may cover keys the rules also cover.
					t.Errorf("%s is omitted twice (listed, and by the rule %q)", f.Name, rule)
				case !isMapped && !isOmitted && rule == "":
					t.Errorf("%s.%s is neither mapped nor omitted (new upstream field?)", r.typ.Name(), f.Name)
				}
			}
			for _, p := range r.mapped {
				if !slices.Contains(all, p) {
					t.Errorf("mapped path %s no longer exists upstream", p)
				}
			}
			for p := range r.omitted {
				if !usedOmits[p] {
					t.Errorf("omitted path %s no longer exists upstream", p)
				}
			}
			for _, p := range r.mapped {
				hit := false
				for _, fx := range r.fixtures {
					if nonZeroAt(reflect.ValueOf(fx), strings.Split(p, ".")) {
						hit = true
						break
					}
				}
				if !hit {
					t.Errorf("no fixture sets mapped path %s", p)
				}
			}
		})
	}
}

// The walker itself: embedded structs, slices, pointers and time leaves.
func TestLeafPaths(t *testing.T) {
	type inner struct {
		A string
		b string //nolint:unused // proves unexported fields are skipped
	}
	// hidden is embedded under an unexported type name: its exported field
	// is promoted and must be listed (CR-056).
	type hidden struct{ B string }
	type outer struct {
		ID       int64
		Embedded           // embedded, as upstream embeds Cvss3 or CpeBase
		hidden             // embedded, of an unexported type
		Items    []inner   // slice of struct
		Ptr      *inner    // pointer to struct
		At       time.Time // leaf
		When     *time.Time
	}
	var got []string
	for _, f := range leafPaths(reflect.TypeFor[outer]()) {
		got = append(got, f.Name)
	}
	want := []string{"ID", "Embedded.A", "hidden.B", "Items.A", "Ptr.A", "At", "When"}
	if !slices.Equal(got, want) {
		t.Errorf("leafPaths = %v, want %v", got, want)
	}
	if !nonZeroAt(reflect.ValueOf(outer{Items: []inner{{}, {A: "x"}}}), []string{"Items", "A"}) {
		t.Error("nonZeroAt missed a value in the second slice element")
	}
	if nonZeroAt(reflect.ValueOf(outer{}), []string{"Ptr", "A"}) {
		t.Error("nonZeroAt found a value behind a nil pointer")
	}
}

// Embedded is exported, as upstream's embedded types are, so that
// TestLeafPaths can embed it.
type Embedded struct{ A string }
