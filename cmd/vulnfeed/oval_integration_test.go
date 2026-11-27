//go:build integration

package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
)

// ovalSamples is the oval module's sample feed directory.
const ovalSamples = "../../internal/source/oval/testdata/feeds"

// withOvalSteps makes the binary know only the oval source, configured
// with the families in keep (each with its configured releases) and loading
// through the given fetch steps.
func withOvalSteps(t *testing.T, keep []string, steps map[string]oval.FetchStep) {
	t.Helper()
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		var o config.OVALSource
		for _, f := range keep {
			switch f {
			case "debian":
				o.Debian = cfg.Sources.OVAL.Debian
			case "alpine":
				o.Alpine = cfg.Sources.OVAL.Alpine
			case "ubuntu":
				o.Ubuntu = cfg.Sources.OVAL.Ubuntu
			case "oracle":
				o.Oracle = cfg.Sources.OVAL.Oracle
			default:
				t.Fatalf("withOvalSteps does not know family %s", f)
			}
		}
		return []ingest.Source{oval.NewSource(o, oval.WithFetchSteps(steps))}
	}
	t.Cleanup(func() { newSources = saved })
}

// ovalFile reads one sample as upstream's fetcher would return it for rel.
func ovalFile(t *testing.T, name, rel, url string) fetchutil.FetchResult {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ovalSamples, name)) //nolint:gosec // G304: a test-chosen name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	return fetchutil.FetchResult{Target: rel, URL: url, Body: b}
}

// debianStep serves the bookworm sample for any release; failing names the
// releases that answer with goval's 404 error instead.
func debianStep(t *testing.T, failing ...string) oval.FetchStep {
	return func(rel string) (oval.Fetched, error) {
		for _, f := range failing {
			if rel == f {
				return oval.Fetched{}, errors.New("Failed to fetch. err: [Failed to HTTP GET. url: https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2, response: 404 Not Found]")
			}
		}
		return oval.Fetched{Files: []fetchutil.FetchResult{
			ovalFile(t, "debian/oval-definitions-bookworm.xml", rel, "https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2"),
		}}, nil
	}
}

// alpineStep serves the v3.24 samples for any release.
func alpineStep(t *testing.T) oval.FetchStep {
	return func(rel string) (oval.Fetched, error) {
		return oval.Fetched{Files: []fetchutil.FetchResult{
			ovalFile(t, "alpine/v3.24-main.yaml", rel, "https://secdb.alpinelinux.org/v"+rel+"/main.yaml"),
			ovalFile(t, "alpine/v3.24-community.yaml", rel, "https://secdb.alpinelinux.org/v"+rel+"/community.yaml"),
		}}, nil
	}
}

// oracleStep serves Oracle's sample, which holds Oracle Linux 9 and 10,
// for any release.
func oracleStep(t *testing.T) oval.FetchStep {
	return func(string) (oval.Fetched, error) {
		return oval.Fetched{Files: []fetchutil.FetchResult{
			ovalFile(t, "oracle/com.oracle.elsa-2025.xml", "", "https://linux.oracle.com/security/oval/com.oracle.elsa-all.xml.bz2"),
		}}, nil
	}
}

// ovalStatus returns each oval entry of GET /v1/sources by family/release.
func ovalStatus(t *testing.T) map[string]map[string]any {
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
		if it["source"] == "oval" {
			out[it["feed"].(string)+"/"+it["release"].(string)] = it
		}
	}
	return out
}

// ovalDefinitions counts each root's definitions by goval
// "family/os_version", read as the ingest role.
func ovalDefinitions(t *testing.T) map[string]int {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := db.SourceDSN(cfg.Database.IngestDSN, "oval")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT r.family || '/' || r.os_version, count(*)::int
		FROM roots r JOIN definitions d ON d.root_id = r.id GROUP BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			t.Fatal(err)
		}
		out[k] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Missing URL" (TEST-011, OVAL case; phase 2's
// gate); "OVAL loads record the upstream version": scenario "Version
// recorded". After a first load of every alpine and debian item, a run
// where debian/12 answers 404 exits 3, flags debian/12 unavailable with its
// earlier rows kept, and loads the rest.
func TestIngestOvalReleaseFailsExit3(t *testing.T) {
	serveDB(t)
	keep := []string{"debian", "alpine"}
	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t), "alpine": alpineStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}
	before := ovalDefinitions(t)
	for _, k := range []string{"debian/13", "debian/12", "alpine/3.24", "alpine/3.23"} {
		if before[k] == 0 {
			t.Fatalf("first run stored no definitions for %s: %v", k, before)
		}
	}

	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t, "12"), "alpine": alpineStep(t)})
	code, _, stderr := runCLI(t, "ingest", "oval")
	if code != 3 {
		t.Fatalf("second run: exit %d, want 3; stderr:\n%s", code, stderr)
	}

	if after := ovalDefinitions(t); after["debian/12"] != before["debian/12"] {
		t.Errorf("debian/12 has %d definitions after the failed reload, want the earlier %d", after["debian/12"], before["debian/12"])
	}
	st := ovalStatus(t)
	if s := st["debian/12"]; s["status"] != "unavailable" || !strings.Contains(s["lastError"].(string), "404") {
		t.Errorf("debian/12 status = %v, want unavailable with the 404", s)
	}
	for _, k := range []string{"debian/13", "alpine/3.24", "alpine/3.23"} {
		if s := st[k]; s["status"] != "ok" || s["upstreamVersion"] != "v0.15.3" {
			t.Errorf("%s status = %v, want ok with upstreamVersion v0.15.3", k, s)
		}
	}
}

// Spec oval-source, "An OVAL load with a repeated definition ID fails":
// scenario "Repeated definition ID" (TEST-011, OVAL case;
// fix-oval-read-consistency design D4). After a first load of debian/12, a
// run of that one item whose feed repeats a definition exits 1, flags
// debian/12 unavailable with an error naming debian, 12 and the ID, and
// keeps its earlier definitions.
func TestIngestOvalRepeatedDefinitionIDExit1(t *testing.T) {
	serveDB(t)
	keep := []string{"debian"}
	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval", "--family", "debian", "--release", "12"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}
	before := ovalDefinitions(t)
	if before["debian/12"] == 0 {
		t.Fatalf("first run stored no debian/12 definitions: %v", before)
	}

	const id = "oval:org.debian:def:71475824035904533640313774911074609996"
	repeated := func(rel string) (oval.Fetched, error) {
		f := ovalFile(t, "debian/oval-definitions-bookworm.xml", rel, "https://www.debian.org/security/oval/oval-definitions-bookworm.xml.bz2")
		body := string(f.Body)
		start, end := strings.Index(body, `<definition id="`+id+`"`), strings.Index(body, "</definition>")+len("</definition>")
		if start < 0 || end < start {
			t.Fatalf("the sample has no definition %s first", id)
		}
		f.Body = []byte(body[:end] + "\n" + body[start:end] + body[end:])
		return oval.Fetched{Files: []fetchutil.FetchResult{f}}, nil
	}
	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": repeated})
	if code, _, stderr := runCLI(t, "ingest", "oval", "--family", "debian", "--release", "12"); code != 1 {
		t.Fatalf("second run: exit %d, want 1; stderr:\n%s", code, stderr)
	}

	if after := ovalDefinitions(t); after["debian/12"] != before["debian/12"] {
		t.Errorf("debian/12 has %d definitions after the failed reload, want the earlier %d", after["debian/12"], before["debian/12"])
	}
	s := ovalStatus(t)["debian/12"]
	lastError, _ := s["lastError"].(string)
	if s["status"] != "unavailable" || !strings.Contains(lastError, id) || !strings.Contains(lastError, "debian 12") {
		t.Errorf("debian/12 status = %v, want unavailable naming debian 12 and %s", s, id)
	}
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Release the feed does not hold" (TEST-011, OVAL case at CLI level;
// CR-051, strengthen-test-suite design D6). Oracle's file holds 9 and 10,
// not the configured 8.9: the run exits 1 and /v1/sources flags oracle/8.9
// unavailable with an error naming the family and the release.
func TestIngestOvalReleaseNotHeldExit1(t *testing.T) {
	serveDB(t)
	t.Setenv("VULNFEED_SOURCES_OVAL_ORACLE", "8.9")
	withOvalSteps(t, []string{"oracle"}, map[string]oval.FetchStep{"oracle": oracleStep(t)})
	code, _, stderr := runCLI(t, "ingest", "oval", "--family", "oracle", "--release", "8.9")
	if code != 1 {
		t.Fatalf("exit %d, want 1; stderr:\n%s", code, stderr)
	}
	s := ovalStatus(t)["oracle/8.9"]
	if s == nil {
		t.Fatalf("/v1/sources lists no oracle/8.9: %v", ovalStatus(t))
	}
	msg, _ := s["lastError"].(string)
	if s["status"] != "unavailable" || !strings.Contains(msg, "oracle") || !strings.Contains(msg, "8.9") {
		t.Errorf("oracle/8.9 status = %v, want unavailable with an error naming oracle and 8.9", s)
	}
	if n := ovalDefinitions(t)["oracle/8.9"]; n != 0 {
		t.Errorf("oracle/8.9 stored %d definitions, want none", n)
	}
}
