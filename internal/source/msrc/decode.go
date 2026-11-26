package msrc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	supmodel "github.com/vulsio/windows-vuln-feed/pkg/supercedence/model"
	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"
)

// records reads a JSON array one element at a time, checking each (design
// D3). Memory is bounded by one record, not by the file.
type records[T any] struct {
	dec  *json.Decoder
	file string
	n    int
	done bool
	// check validates a decoded record. keep false skips it; an error fails
	// the file.
	check func(*T) (keep bool, err error)
}

// newRecords reads the opening '[' of file's array from r.
func newRecords[T any](r io.Reader, file string, check func(*T) (bool, error)) (*records[T], error) {
	dec := json.NewDecoder(r)
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("%s: not a JSON array: %w", file, err)
	}
	if tok != json.Delim('[') {
		return nil, fmt.Errorf("%s: not a JSON array", file)
	}
	return &records[T]{dec: dec, file: file, check: check}, nil
}

// Next returns the next kept record, or nil at the end of the array. The
// end is the closing ']' with nothing after it.
func (r *records[T]) Next() (*T, error) {
	for !r.done {
		if !r.dec.More() {
			if err := r.end(); err != nil {
				return nil, err
			}
			r.done = true
			break
		}
		r.n++
		var v T
		if err := r.dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s: record %d: %w", r.file, r.n, err)
		}
		keep, err := r.check(&v)
		if err != nil {
			return nil, fmt.Errorf("%s: record %d: %w", r.file, r.n, err)
		}
		if keep {
			return &v, nil
		}
	}
	return nil, nil
}

// end reads the closing ']' and checks that only whitespace follows.
func (r *records[T]) end() error {
	tok, err := r.dec.Token()
	if err != nil {
		return fmt.Errorf("%s: after record %d: %w", r.file, r.n, err)
	}
	if tok != json.Delim(']') {
		return fmt.Errorf("%s: after record %d: unexpected %v", r.file, r.n, tok)
	}
	if _, err := r.dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: data after the array", r.file)
	}
	return nil
}

// newVulnerabilities reads the vulnerability file's records. Each needs a
// CVEID, and no text in it may hold U+0000, which PostgreSQL rejects in
// jsonb (design D3). Every record is kept, those without a CVE-form ID
// included (O5).
func newVulnerabilities(r io.Reader) (*records[vulnmodel.Vulnerability], error) {
	return newRecords(r, vulnerabilityFile, func(v *vulnmodel.Vulnerability) (bool, error) {
		if v.CVEID == "" {
			return false, errors.New("no CVEID")
		}
		if hasNUL(reflect.ValueOf(v)) {
			return false, fmt.Errorf("%s: text holds a NUL character", v.CVEID)
		}
		return true, nil
	})
}

// newSupersedences reads the supersedence file's entries. Each needs a KBID
// and non-empty successors, free of U+0000. An entry with no successors
// carries no supersedence and is skipped (design D3, O4).
func newSupersedences(r io.Reader) (*records[supmodel.Supercedence], error) {
	return newRecords(r, supersedenceFile, func(s *supmodel.Supercedence) (bool, error) {
		if s.KBID == "" {
			return false, errors.New("no KBID")
		}
		if hasNUL(reflect.ValueOf(s)) {
			return false, fmt.Errorf("%s: text holds a NUL character", s.KBID)
		}
		if s.Supersededby == nil || len(s.Supersededby.KBIDs) == 0 {
			return false, nil
		}
		for _, kb := range s.Supersededby.KBIDs {
			if kb == "" {
				return false, fmt.Errorf("%s: empty successor KBID", s.KBID)
			}
		}
		return true, nil
	})
}

// hasNUL reports whether any string reachable from v holds U+0000. It walks
// every field, so a field upstream adds is checked too.
func hasNUL(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return strings.ContainsRune(v.String(), 0)
	case reflect.Pointer, reflect.Interface:
		return !v.IsNil() && hasNUL(v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			if hasNUL(v.Field(i)) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if hasNUL(v.Index(i)) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			if hasNUL(k) || hasNUL(v.MapIndex(k)) {
				return true
			}
		}
	}
	return false
}
