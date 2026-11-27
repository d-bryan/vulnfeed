//go:build integration

package oval

import (
	"context"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// Spec ingest-runs, "A stalled fetch fails its item": scenarios "Server
// stops sending mid-body" and "Hold released after a stalled fetch"
// (TEST-011, TEST-016; harden-ingest-fetch design D1). The Fedora port's
// real fetch step reads from a server that sends the headers and part of
// the body, then stops. With the limits lowered, the item fails with a
// timeout and is recorded unavailable, fedora/45's earlier rows stay, the
// next item loads, and a second run right after is not busy.
func TestStalledFetchFailsItem(t *testing.T) {
	pg, dsn := loadDB(t)
	// Earlier rows: fedora/45 from the sample feed.
	newFedoraServer(t, "pub", "45")
	mustLoadItem(t, dsn, "fedora", "45", fedoraFetch)
	before := stored(t, dsn)
	if len(before["fedora/45"]) == 0 {
		t.Fatal("the sample load stored no fedora/45 definitions")
	}

	release := make(chan struct{})
	stall := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100000")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><repomd`)
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(stall.Close)
	t.Cleanup(func() { close(release) })
	saved := fedoraPubUpdateURL
	fedoraPubUpdateURL = stall.URL + "/pub/%s/Everything/%s/repodata/repomd.xml"
	t.Cleanup(func() { fedoraPubUpdateURL = saved })

	const idle = 300 * time.Millisecond
	t.Cleanup(ingest.SetFetchLimitsForTest(idle, 5*time.Second))
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}

	cfg := config.OVALSource{Fedora: []string{"45"}, SUSE: config.OVALSUSE{SUSEEnterpriseServer: []string{"15"}}}
	src := NewSource(cfg, WithFetchSteps(map[string]FetchStep{
		"suse-enterprise-server": filesStep(slesSamples(t).Files[0]),
	}))
	items := src.Items()
	if len(items) != 2 || items[0].Family != "fedora" || items[1].Family != "suse-enterprise-server" {
		t.Fatalf("items = %+v, want fedora/45 then suse-enterprise-server/15", items)
	}
	opts := ingest.Options{IngestDSN: pg.IngestDSN, Logger: slog.New(slog.DiscardHandler)}

	start := time.Now()
	res, err := ingest.Run(context.Background(), src, items, opts)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res != (ingest.Result{Succeeded: 1, Failed: 1}) {
		t.Errorf("result = %+v, want one item failed and one loaded", res)
	}
	if d := time.Since(start); d > 30*time.Second {
		t.Errorf("the run took %v; the stall should fail in about %v", d, idle)
	}

	recs := records(t, pg)
	fedora, ok := recs["oval/fedora/45"]
	if !ok {
		t.Fatalf("no record for fedora/45: %v", slices.Sorted(maps.Keys(recs)))
	}
	item := status.Item{Source: Name, Release: "45", Enabled: true}
	if st := status.Derive(item, &fedora, time.Hour, time.Now()); st != status.Unavailable {
		t.Errorf("fedora/45 is %s, want %s", st, status.Unavailable)
	}
	if !strings.Contains(fedora.LastError, "timeout") {
		t.Errorf("fedora/45 error = %q, want one naming a timeout", fedora.LastError)
	}
	if sles, ok := recs["oval/suse-enterprise-server/15"]; !ok || sles.LastError != "" {
		t.Errorf("suse-enterprise-server/15 record = %+v, %v; want a success after the stalled item", sles, ok)
	}
	after := stored(t, dsn)
	if !slices.Equal(after["fedora/45"], before["fedora/45"]) {
		t.Error("the stalled fetch changed fedora/45's definitions")
	}

	// The hold ended with the run (TEST-016).
	res, err = ingest.Run(context.Background(), src, items[1:], opts)
	if err != nil || res.Busy != 0 || res.Succeeded != 1 {
		t.Errorf("second run = %+v, %v; want it to load, not be busy", res, err)
	}
}

// records returns every status record by source/family/release.
func records(t *testing.T, pg *dbtest.Postgres) map[string]status.Record {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.Background()) }()
	recs, err := status.List(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]status.Record, len(recs))
	for _, r := range recs {
		out[strings.Join([]string{r.Source, r.Feed, r.Release}, "/")] = r
	}
	return out
}
