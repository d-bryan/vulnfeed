//go:build integration

package main

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
)

// withCpeSteps makes the binary know only the cpe source, loading the given
// fixture steps.
func withCpeSteps(t *testing.T, steps map[string]cpe.LoadStep) {
	t.Helper()
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return []ingest.Source{cpe.NewSource(cfg.Sources.CPE, cpe.WithLoadSteps(steps))}
	}
	t.Cleanup(func() { newSources = saved })
}

// cpeRow is one fixture CPE: its title, its CPE 2.3 string (2.2 URI for
// jvn) and whether it is deprecated.
type cpeRow struct {
	title, cpe string
	deprecated bool
}

// cpeStep inserts rows as fetchType through upstream's InsertCpes, one CPE
// per FetchedCPE, as the real steps insert what they fetch.
func cpeStep(fetchType models.FetchType, rows ...cpeRow) cpe.LoadStep {
	var cpes models.FetchedCPEs
	for _, r := range rows {
		f := models.FetchedCPE{Title: r.title, CPEs: []string{r.cpe}}
		if r.deprecated {
			cpes.Deprecated = append(cpes.Deprecated, f)
		} else {
			cpes.CPEs = append(cpes.CPEs, f)
		}
	}
	return func(drv cpedb.DB) (int, error) { return len(rows), drv.InsertCpes(fetchType, cpes) }
}

func failCpeStep(msg string) cpe.LoadStep {
	return func(cpedb.DB) (int, error) { return 0, errors.New(msg) }
}

// cpeStatus returns each cpe feed's entry from GET /v1/sources.
func cpeStatus(t *testing.T) map[string]map[string]any {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	code, items := listSources(t, cfg)
	if code != http.StatusOK {
		t.Fatalf("/v1/sources status = %d", code)
	}
	out := map[string]map[string]any{}
	for _, it := range items {
		if it["source"] == "cpe" {
			out[it["feed"].(string)] = it
		}
	}
	return out
}

// storedCpes lists the stored CPE 2.3 strings of one fetch type, sorted,
// read as the ingest role.
func storedCpes(t *testing.T, fetchType models.FetchType) []string {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := db.SourceDSN(cfg.Database.IngestDSN, "cpe")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT cpe_fs FROM categorized_cpes WHERE fetch_type = $1", string(fetchType))
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

const (
	kernelFS = "cpe:2.3:o:linux:linux_kernel:6.1:*:*:*:*:*:*:*"
	goFS     = "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"
	goFS2    = "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"
)

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Unreachable feed" (TEST-011, CPE case); "CPE loads record the upstream
// version": scenario "Version recorded".
func TestIngestCpeFeedFailsExit3(t *testing.T) {
	serveDB(t)
	withCpeSteps(t, map[string]cpe.LoadStep{
		"nvd":  cpeStep(models.NVD, cpeRow{title: "Linux Kernel 6.1", cpe: kernelFS}),
		"vuls": cpeStep(models.Vuls, cpeRow{title: "Go 1.3rc1", cpe: goFS}),
	})
	if code, _, stderr := runCLI(t, "ingest", "cpe"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}

	withCpeSteps(t, map[string]cpe.LoadStep{
		"nvd":  failCpeStep("download nvd: connection refused"),
		"vuls": cpeStep(models.Vuls, cpeRow{title: "Go 1.4", cpe: goFS2}),
	})
	code, _, stderr := runCLI(t, "ingest", "cpe")
	if code != 3 {
		t.Fatalf("second run: exit %d, want 3; stderr:\n%s", code, stderr)
	}

	if got := storedCpes(t, models.NVD); !slices.Equal(got, []string{kernelFS}) {
		t.Errorf("nvd CPEs after the failed reload = %v, want the earlier [%s]", got, kernelFS)
	}
	if got := storedCpes(t, models.Vuls); !slices.Equal(got, []string{goFS2}) {
		t.Errorf("vuls CPEs = %v, want the reloaded [%s]", got, goFS2)
	}
	st := cpeStatus(t)
	if st["nvd"]["status"] != "unavailable" || !strings.Contains(st["nvd"]["lastError"].(string), "connection refused") {
		t.Errorf("nvd status = %v, want unavailable with the error", st["nvd"])
	}
	if st["vuls"]["status"] != "ok" || st["vuls"]["upstreamVersion"] != "v0.10.0" {
		t.Errorf("vuls status = %v, want ok with upstreamVersion v0.10.0", st["vuls"])
	}
}
