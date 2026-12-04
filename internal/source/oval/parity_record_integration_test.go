//go:build integration

package oval

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// TestRecordParity records the API's answer to every parity seed, with the
// data in PostgreSQL, in testdata/parity/<family>-<release>.golden and
// misc.golden. It walks every paged answer through nextCursor and records
// each page under its full path. It is a one-shot recorder and runs only
// with VULNFEED_RECORD_PARITY=1: the goldens are evidence of the PostgreSQL
// path, so an ordinary run must never rewrite them. Task 10 of
// owned-sqlite-storage phase 2 deletes it and keeps the goldens.
func TestRecordParity(t *testing.T) {
	if os.Getenv("VULNFEED_RECORD_PARITY") != "1" {
		t.Skip("set VULNFEED_RECORD_PARITY=1 to re-record testdata/parity")
	}
	pg, dsn := loadDB(t)
	for _, l := range parityLoads {
		src := NewSource(parityOVAL, WithFetchSteps(map[string]FetchStep{l.Family: l.Step(t)}))
		if err := src.loadPostgres(context.Background(), dsn, ingest.Item{Family: l.Family, Release: l.Release}); err != nil {
			t.Fatalf("load %s/%s: %v", l.Family, l.Release, err)
		}
	}
	s, err := NewStore(pg.ServeDSN, parityOVAL, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	h := ovalHandler(t, s)

	lines := map[string][]string{}
	statuses := map[int]int{}
	for _, seed := range paritySeeds(t) {
		file := parityFile(seed)
		path := seed
		for pages := 0; ; pages++ {
			if pages == 10_000 {
				t.Fatalf("%s: the walk did not end", seed)
			}
			status, body := parityGet(t, h, path)
			statuses[status]++
			lines[file] = append(lines[file], path+"\t"+strconv.Itoa(status)+"\t"+string(body))
			next := nextCursor(t, path, status, body)
			if next == "" {
				break
			}
			path = withCursor(t, seed, next)
		}
	}

	dir := filepath.Join("testdata", "parity")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range parityGoldenNames() {
		if len(lines[name]) == 0 {
			t.Errorf("%s: no request recorded", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".golden"), []byte(strings.Join(lines[name], "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s.golden: %d lines", name, len(lines[name]))
		delete(lines, name)
	}
	for name := range lines {
		t.Errorf("requests recorded for %s, which is no golden file", name)
	}
	t.Logf("statuses: %v", statuses)
}

// nextCursor is the nextCursor of a 200 page of a paged operation, or "".
func nextCursor(t *testing.T, path string, status int, body []byte) string {
	t.Helper()
	if status != http.StatusOK {
		return ""
	}
	switch parityOp(path) {
	case "listOvalByPackage", "listOvalAdvisories":
	default:
		return ""
	}
	var p struct {
		NextCursor string `json:"nextCursor"`
	}
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return p.NextCursor
}

// withCursor is seed with its cursor set to cursor.
func withCursor(t *testing.T, seed, cursor string) string {
	t.Helper()
	u, err := url.Parse(seed)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("cursor", cursor)
	u.RawQuery = q.Encode()
	return u.String()
}
