package cpe

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestParity is the storage-move check of owned-sqlite-storage phase 3
// (spec section 6, Verification): for each scenario, the feeds it loaded
// are published through LoadFile into a fresh storage.dir, and every line
// of its golden, recorded from the PostgreSQL path, answers the same status
// and the same body, byte for byte, through the full API. No CPE array has
// an unspecified order (Global constraints, Order), so nothing compares as a
// set.
func TestParity(t *testing.T) {
	replayed, recorded := 0, 0
	for _, sc := range parityScenarios {
		raw, err := os.ReadFile(filepath.Join("testdata", "parity", sc.Name+".golden")) //nolint:gosec // G304: a golden name under testdata/
		if err != nil {
			t.Fatal(err)
		}
		recorded += bytes.Count(raw, []byte("\n"))
		t.Run(sc.Name, func(t *testing.T) {
			root := t.TempDir()
			publishParity(t, root, sc.Loaded...)
			h := cpeHandler(t, newTestStore(t, root, sc.Feeds))
			for _, l := range readParityGolden(t, sc.Name) {
				replayed++
				status, body := parityGet(t, h, l.Path)
				if status != l.Status || !bytes.Equal(body, l.Body) {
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
