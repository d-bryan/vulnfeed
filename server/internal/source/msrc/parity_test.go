package msrc

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/config"
)

// TestParity is owner decision O2 of owned-sqlite-storage: with the data
// moved from PostgreSQL to a published generation, every parity request
// answers byte for byte what testdata/parity recorded from the PostgreSQL
// path. It serves through api.New(...).Handler(), as the recorder did, so
// both sides went through the same Huma pipeline.
func TestParity(t *testing.T) {
	goldens, err := filepath.Glob(filepath.Join("testdata", "parity", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if len(goldens) != len(parityRequests) {
		t.Fatalf("%d golden files, %d parity requests; want one golden per request", len(goldens), len(parityRequests))
	}

	e := newFileEnv(t)
	vulns, sup := parityFixture(t)
	e.upstream.Publish(t, "main", shaB, vulns, sup)
	if err := e.run(t, e.source("main"), nil); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	stores := map[bool]*Store{}
	for _, enabled := range []bool{true, false} {
		s := NewStore(e.root, config.MSRCSource{Enabled: enabled, Ref: "main"}, logger)
		t.Cleanup(s.Close)
		stores[enabled] = s
	}

	for _, r := range parityRequests {
		t.Run(r.Name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "parity", r.Name+".golden")) //nolint:gosec // G304: a request name under testdata/
			if err != nil {
				t.Fatal(err)
			}
			rec := get(t, msrcAPI(t, stores[r.Enabled]), r.Path)
			got := append([]byte(strconv.Itoa(rec.Code)+"\n"), rec.Body.Bytes()...)
			if !bytes.Equal(got, want) {
				t.Errorf("GET %s:\n got %q\nwant %q", r.Path, got, want)
			}
		})
	}
}
