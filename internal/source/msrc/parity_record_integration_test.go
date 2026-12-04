//go:build integration

package msrc

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
)

// TestRecordParity records the API's answer to every parityRequest, with the
// data in PostgreSQL, as testdata/parity/<Name>.golden. It is a one-shot
// recorder and runs only with VULNFEED_RECORD_PARITY=1: the goldens are
// evidence of the PostgreSQL path, so an ordinary run must never rewrite
// them. Task 11 of owned-sqlite-storage deletes it and keeps the goldens.
func TestRecordParity(t *testing.T) {
	if os.Getenv("VULNFEED_RECORD_PARITY") != "1" {
		t.Skip("set VULNFEED_RECORD_PARITY=1 to re-record testdata/parity")
	}
	vulns, sup := parityFixture(t)
	pg := preparedDB(t)
	up := msrctest.New(t)
	up.Publish(t, "main", shaA, vulns, sup)
	in, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	src := NewSource(config.MSRCSource{Enabled: true, Ref: "main"}, "", WithBaseURLs(up.URL, up.URL))
	if err := src.Load(context.Background(), in, src.Items()[0]); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	apis := map[bool]Reader{}
	for _, enabled := range []bool{true, false} {
		s, err := NewStore(pg.ServeDSN, config.MSRCSource{Enabled: enabled, Ref: "main"}, logger)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		apis[enabled] = s
	}

	dir := filepath.Join("testdata", "parity")
	for _, r := range parityRequests {
		rec := get(t, msrcAPI(t, apis[r.Enabled]), r.Path)
		golden := append([]byte(strconv.Itoa(rec.Code)+"\n"), rec.Body.Bytes()...)
		if err := os.WriteFile(filepath.Join(dir, r.Name+".golden"), golden, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d", r.Name, rec.Code)
	}
}
