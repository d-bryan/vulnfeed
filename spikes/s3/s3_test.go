package s3

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/inconshreveable/log15"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/viper"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	"github.com/vulsio/goval-dictionary/db"
)

// The project's test image (internal/db/dbtest.Image), pinned by digest.
const pgImage = "docker.io/library/postgres:18.7-trixie@sha256:c699303802144847d238196173655dbbecf7a96aeca1565f2b02eb671a1f0b6b"

var (
	ctr     *postgres.PostgresContainer
	results []caseResult
	resMu   sync.Mutex
)

// caseResult is one release's evidence, written to evidence/results.json.
type caseResult struct {
	Case          string
	Diagnostic    bool
	Family        string
	Release       string
	Err           string `json:",omitempty"`
	Duration      string
	PeakHeapMiB   uint64
	Files         []FileReport
	Roots         []RootReport
	CountDefs     int    // driver.CountDefs(family, release): what FR-007 sees for the configured name
	SamplePackage string `json:",omitempty"`
	ByPackName    int
	SampleCVE     string `json:",omitempty"`
	ByCveID       int
	TableRows     map[string]int64
	Loaded        bool // the pass criterion: no error and definitions under the configured release
}

func TestMain(m *testing.M) {
	ctx := context.Background()
	lf, err := os.Create("evidence/upstream-log15.jsonl")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	log15.Root().SetHandler(log15.StreamHandler(lf, log15.JsonFormat()))

	// The same globals internal/ingest.SetUpstreamSettings sets.
	viper.Set("batch-size", 25)
	viper.Set("threads", runtime.NumCPU())
	viper.Set("wait", 0)
	viper.Set("full", false)
	viper.Set("without-jvncert", false)
	viper.Set("no-details", false)
	viper.Set("log-json", true)
	viper.Set("http-proxy", "")
	ovalconfig.Revision = "spike-s3"

	ctr, err = postgres.Run(ctx, pgImage,
		postgres.WithDatabase("vulnfeed"),
		postgres.WithUsername("vulnfeed"),
		postgres.WithPassword("spike"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "start postgres:", err)
		os.Exit(1)
	}
	code := m.Run()

	sort.SliceStable(results, func(i, j int) bool { return results[i].Diagnostic != results[j].Diagnostic && !results[i].Diagnostic })
	b, _ := json.MarshalIndent(results, "", "  ")
	_ = os.WriteFile("evidence/results.json", b, 0o644)
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	fmt.Printf("process max RSS: %d MiB\n", ru.Maxrss/1024/1024) // darwin reports bytes
	_ = ctr.Terminate(ctx)
	_ = lf.Close()
	os.Exit(code)
}

func dsn(t *testing.T, dbname, schema string) string {
	t.Helper()
	base, err := ctr.ConnectionString(context.Background(), "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	base = strings.Replace(base, "/vulnfeed?", "/"+dbname+"?", 1)
	if schema != "" {
		base += "&search_path=" + schema
	}
	return base
}

// freshOvalDB creates database <name> with schema oval and returns the
// ingest driver for it, built the way ingest builds it (NewDB migrates).
func freshOvalDB(t *testing.T, name string) (db.DB, *sql.DB) {
	t.Helper()
	admin, err := sql.Open("pgx", dsn(t, "vulnfeed", ""))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("pgx", dsn(t, name, ""))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec("CREATE SCHEMA oval"); err != nil {
		t.Fatal(err)
	}
	driver, err := db.NewDB("postgres", dsn(t, name, "oval"), false, db.Option{})
	if err != nil {
		t.Fatal(err)
	}
	return driver, conn
}

// peakHeap samples HeapInuse until stop is closed.
func peakHeap(stop <-chan struct{}) <-chan uint64 {
	out := make(chan uint64, 1)
	go func() {
		var peak uint64
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		var ms runtime.MemStats
		for {
			runtime.ReadMemStats(&ms)
			if ms.HeapInuse > peak {
				peak = ms.HeapInuse
			}
			select {
			case <-stop:
				out <- peak
				return
			case <-tick.C:
			}
		}
	}()
	return out
}

type releaseCase struct {
	name, family, release string
	run                   func(db.DB) (Report, error)
	diagnostic            bool
}

func runCase(t *testing.T, rc releaseCase) {
	runtime.GC()
	dbname := "s3_" + strings.NewReplacer("-", "_", ".", "_").Replace(rc.name)
	driver, conn := freshOvalDB(t, dbname)
	defer conn.Close()
	defer driver.CloseDB()

	res := caseResult{Case: rc.name, Diagnostic: rc.diagnostic, Family: rc.family, Release: rc.release, TableRows: map[string]int64{}}
	stop := make(chan struct{})
	peak := peakHeap(stop)
	start := time.Now()
	rep, err := rc.run(driver)
	res.Duration = time.Since(start).Round(time.Second).String()
	close(stop)
	res.PeakHeapMiB = <-peak / 1024 / 1024
	res.Files, res.Roots = rep.Files, rep.Roots
	if err != nil {
		res.Err = err.Error()
		t.Errorf("%s: glue failed after %s: %v", rc.name, res.Duration, err)
	}

	for _, tbl := range []string{"roots", "definitions", "packages", "advisories", "cves", "references", "bugzillas", "cpes"} {
		var n int64
		if err := conn.QueryRow("SELECT count(*) FROM oval." + tbl).Scan(&n); err != nil {
			t.Errorf("count %s: %v", tbl, err)
		}
		res.TableRows[tbl] = n
	}

	n, err := driver.CountDefs(rc.family, rc.release)
	if err != nil {
		t.Errorf("CountDefs(%s, %s): %v", rc.family, rc.release, err)
	}
	res.CountDefs = n

	// FR-007 shaped reads for the configured release name: one package and
	// one CVE that the release actually holds.
	_ = conn.QueryRow(`SELECT p.name FROM oval.packages p JOIN oval.definitions d ON d.id = p.definition_id
		JOIN oval.roots r ON r.id = d.root_id WHERE r.family = $1 AND r.os_version = $2
		GROUP BY p.name ORDER BY count(*) DESC, p.name LIMIT 1`, rc.family, rc.release).Scan(&res.SamplePackage)
	if res.SamplePackage != "" {
		defs, err := driver.GetByPackName(rc.family, rc.release, res.SamplePackage, "")
		if err != nil {
			t.Errorf("GetByPackName: %v", err)
		}
		res.ByPackName = len(defs)
	}
	_ = conn.QueryRow(`SELECT c.cve_id FROM oval.cves c JOIN oval.advisories a ON a.id = c.advisory_id
		JOIN oval.definitions d ON d.id = a.definition_id JOIN oval.roots r ON r.id = d.root_id
		WHERE r.family = $1 AND r.os_version = $2 ORDER BY c.cve_id DESC LIMIT 1`, rc.family, rc.release).Scan(&res.SampleCVE)
	if res.SampleCVE != "" {
		defs, err := driver.GetByCveID(rc.family, rc.release, res.SampleCVE, "")
		if err != nil {
			t.Errorf("GetByCveID: %v", err)
		}
		res.ByCveID = len(defs)
	}

	res.Loaded = res.Err == "" && res.CountDefs > 0
	if res.Err == "" && !res.Loaded {
		t.Errorf("%s: no error, but CountDefs(%s, %s) = 0", rc.name, rc.family, rc.release)
	}
	t.Logf("%s: loaded=%v err=%q duration=%s peakHeap=%dMiB countDefs=%d roots=%v files=%v rows=%v pkg=%s/%d cve=%s/%d",
		rc.name, res.Loaded, res.Err, res.Duration, res.PeakHeapMiB, res.CountDefs, res.Roots, res.Files, res.TableRows,
		res.SamplePackage, res.ByPackName, res.SampleCVE, res.ByCveID)

	resMu.Lock()
	results = append(results, res)
	resMu.Unlock()
}

func suseCase(name, typeFlag, family, release string) releaseCase {
	return releaseCase{name: name, family: family, release: release, run: func(d db.DB) (Report, error) {
		return fetchSUSE(d, typeFlag, []string{release})
	}}
}

func fedoraCase(name, release string, diagnostic bool) releaseCase {
	run := func(d db.DB) (Report, error) { return fetchFedora(d, []string{release}) }
	if diagnostic {
		run = func(d db.DB) (Report, error) { return fetchFedoraEverythingOnly(d, []string{release}) }
	}
	return releaseCase{name: name, family: ovalconfig.Fedora, release: release, run: run, diagnostic: diagnostic}
}

// TestS3 is TEST-003 as written: the ported glue for every configured
// SUSE and Fedora release (06-ARCHITECTURE.md, sources.oval).
func TestS3(t *testing.T) {
	for _, rc := range []releaseCase{
		suseCase("sles-15", "suse-enterprise-server", ovalconfig.SUSEEnterpriseServer, "15"),
		suseCase("sles-12", "suse-enterprise-server", ovalconfig.SUSEEnterpriseServer, "12"),
		suseCase("leap-16.0", "opensuse-leap", ovalconfig.OpenSUSELeap, "16.0"),
		suseCase("leap-15.6", "opensuse-leap", ovalconfig.OpenSUSELeap, "15.6"),
		fedoraCase("fedora-45", "45", false),
		fedoraCase("fedora-44", "44", false),
	} {
		t.Run(rc.name, func(t *testing.T) { runCase(t, rc) })
	}
}

// TestS3FedoraDiagnostic is not the method as written: the Fedora fetch
// without the Modular repository (fedora_diag.go).
func TestS3FedoraDiagnostic(t *testing.T) {
	for _, rc := range []releaseCase{
		fedoraCase("diag-fedora-45-everything-only", "45", true),
		fedoraCase("diag-fedora-44-everything-only", "44", true),
	} {
		t.Run(rc.name, func(t *testing.T) { runCase(t, rc) })
	}
}
