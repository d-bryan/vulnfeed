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

// recordBudget bounds each record, counted with the separator and
// whitespace before it (spec msrc-source, "Each MSRC record has a size
// budget"; harden-ingest-fetch design D6, owner decision O3 a). The largest
// record measured is 245,372 bytes (measurements.md). It is a design
// choice, not a setting.
const recordBudget = 16 << 20 // 16 MiB

// errRecordTooLarge means a record, or the whitespace before it, passed
// the record budget.
var errRecordTooLarge = errors.New("record too large")

// budgetReader passes at most limit bytes of r in total, counted from the
// start, and then fails with errRecordTooLarge. records moves limit
// forward before each record, so the decoder's buffer, and with it the
// memory a load uses, is bounded by one record plus the budget's slack.
type budgetReader struct {
	r           io.Reader
	read, limit int64
}

func (b *budgetReader) Read(p []byte) (int, error) {
	if b.read >= b.limit {
		return 0, errRecordTooLarge
	}
	if int64(len(p)) > b.limit-b.read {
		p = p[:b.limit-b.read]
	}
	n, err := b.r.Read(p)
	b.read += int64(n)
	return n, err
}

// records reads a JSON array one element at a time, checking each (design
// D3). Memory is bounded by one record, not by the file: no record, with
// the whitespace before it, may pass budget bytes (harden-ingest-fetch
// design D6).
type records[T any] struct {
	dec    *json.Decoder
	in     *budgetReader
	budget int64
	file   string
	n      int
	done   bool
	// check validates a decoded record. keep false skips it; an error fails
	// the file.
	check func(*T) (keep bool, err error)
}

// newRecords reads the opening '[' of file's array from r, with budget
// bytes for each record (recordBudget, outside tests).
func newRecords[T any](r io.Reader, file string, budget int64, check func(*T) (bool, error)) (*records[T], error) {
	in := &budgetReader{r: r, limit: budget}
	dec := json.NewDecoder(in)
	rs := &records[T]{dec: dec, in: in, budget: budget, file: file, check: check}
	tok, err := dec.Token()
	if err != nil {
		return nil, rs.tooLarge(err, fmt.Errorf("%s: not a JSON array: %w", file, err))
	}
	if tok != json.Delim('[') {
		return nil, fmt.Errorf("%s: not a JSON array", file)
	}
	return rs, nil
}

// allow gives the next record, with the whitespace before it, the budget,
// counted from the decoder's position. The bytes the decoder has read
// ahead count against it.
func (r *records[T]) allow() {
	r.in.limit = r.dec.InputOffset() + r.budget
}

// tooLarge returns the record-budget error for record n when err is one,
// and other otherwise.
func (r *records[T]) tooLarge(err, other error) error {
	if errors.Is(err, errRecordTooLarge) {
		return fmt.Errorf("%s: record %d: %w (over %s)", r.file, r.n+1, errRecordTooLarge, byteSize(r.budget))
	}
	return other
}

// byteSize writes n in MiB when it is a whole number of them, else in KiB.
func byteSize(n int64) string {
	if n%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d KiB", n>>10)
}

// Next returns the next kept record, or nil at the end of the array. The
// end is the closing ']' with nothing after it.
func (r *records[T]) Next() (*T, error) {
	for !r.done {
		r.allow()
		if !r.dec.More() {
			if err := r.end(); err != nil {
				return nil, err
			}
			r.done = true
			break
		}
		var v T
		if err := r.dec.Decode(&v); err != nil {
			return nil, r.tooLarge(err, fmt.Errorf("%s: record %d: %w", r.file, r.n+1, err))
		}
		r.n++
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

// end reads the closing ']' and checks that only whitespace follows, with
// the budget of one more record: a whitespace run past it, before or after
// the ']', fails as a record too large.
func (r *records[T]) end() error {
	r.allow()
	tok, err := r.dec.Token()
	if err != nil {
		return r.tooLarge(err, fmt.Errorf("%s: after record %d: %w", r.file, r.n, err))
	}
	if tok != json.Delim(']') {
		return fmt.Errorf("%s: after record %d: unexpected %v", r.file, r.n, tok)
	}
	r.allow()
	if _, err := r.dec.Token(); !errors.Is(err, io.EOF) {
		return r.tooLarge(err, fmt.Errorf("%s: data after the array", r.file))
	}
	return nil
}

// newVulnerabilities reads the vulnerability file's records. Each needs a
// CVEID, and no text in it may hold U+0000. SQLite stores such text, but the
// PostgreSQL load refused it (jsonb, design D3), so the rule stays to keep
// the load's semantics: a file the old load failed still fails. Every record
// is kept, those without a CVE-form ID included (O5): LoadFile, not the
// decoder, skips those.
func newVulnerabilities(r io.Reader, budget int64) (*records[vulnmodel.Vulnerability], error) {
	return newRecords(r, vulnerabilityFile, budget, func(v *vulnmodel.Vulnerability) (bool, error) {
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
func newSupersedences(r io.Reader, budget int64) (*records[supmodel.Supercedence], error) {
	return newRecords(r, supersedenceFile, budget, func(s *supmodel.Supercedence) (bool, error) {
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
