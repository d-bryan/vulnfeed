package oval

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// TestParity is the storage-move check of owned-sqlite-storage phase 2 (spec
// section 6): with every parity release loaded through LoadFile and
// published, every line of every testdata/parity golden, recorded from the
// PostgreSQL path, answers the same status and an equal body (parityEqual:
// bytes, except the arrays whose order is unspecified). It serves through
// the full API, as the recorder did.
func TestParity(t *testing.T) {
	root := publishParity(t)
	s := NewStore(root, parityOVAL, slog.New(slog.DiscardHandler))
	t.Cleanup(s.Close)
	h := ovalHandler(t, s)

	replayed, recorded := 0, 0
	for _, name := range parityGoldenNames() {
		raw, err := os.ReadFile(filepath.Join("testdata", "parity", name+".golden")) //nolint:gosec // G304: a golden name under testdata/
		if err != nil {
			t.Fatal(err)
		}
		recorded += bytes.Count(raw, []byte("\n"))
		t.Run(name, func(t *testing.T) {
			for _, l := range readParityGolden(t, name) {
				replayed++
				status, body := parityGet(t, h, l.Path)
				if status != l.Status || !parityEqual(parityOp(l.Path), body, l.Body) {
					t.Errorf("GET %s:\n got %d %s\nwant %d %s", l.Path, status, clip(body), l.Status, clip(l.Body))
				}
			}
		})
	}
	if replayed != recorded || replayed == 0 {
		t.Errorf("replayed %d requests, the goldens hold %d lines; want every line replayed", replayed, recorded)
	}
}

// clip shortens a body for a failure message.
func clip(b []byte) string {
	const most = 600
	if len(b) <= most {
		return string(b)
	}
	return string(b[:most]) + "..."
}
