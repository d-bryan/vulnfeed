package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// ovalSamples is the oval module's sample feed directory.
const ovalSamples = "../../internal/source/oval/testdata/feeds"

// ovalStorage points storage.dir at a new empty directory and the ingest
// DSN at a database that does not answer: `ingest oval` loads into
// storage.dir and must never need PostgreSQL. It returns storage.dir.
func ovalStorage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("VULNFEED_STORAGE_DIR", dir)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	return dir
}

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

// ovalStatus returns each oval entry of GET /v1/sources by family/release,
// as serve derives it from the status files and the published generations
// in storage.dir; the PostgreSQL half of the list is left empty.
func ovalStatus(t *testing.T) map[string]status.SourceStatus {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	e := statusEndpoint(cfg, nil, nil)
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return nil, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/sources = %d %s", rec.Code, rec.Body)
	}
	var body status.SourceList
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	out := map[string]status.SourceStatus{}
	for _, it := range body.Items {
		if it.Source == oval.Name {
			out[it.Feed+"/"+it.Release] = it
		}
	}
	return out
}

// ovalGeneration is the meta of family/rel's published generation, or the
// zero Meta when nothing is published.
func ovalGeneration(t *testing.T, dir, family, rel string) store.Meta {
	t.Helper()
	m, err := store.Current(t.Context(), dir, oval.Name, family+"-"+rel)
	if errors.Is(err, store.ErrNotPublished) {
		return store.Meta{}
	}
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Missing URL" (TEST-011, OVAL case; phase 2's
// gate); "OVAL loads record the upstream version": scenario "Version
// recorded". After a first load of every alpine and debian item, a run
// where debian/12 answers 404 exits 3, flags debian/12 unavailable with its
// published generation kept, and loads the rest. No PostgreSQL is needed.
func TestIngestOvalReleaseFailsExit3(t *testing.T) {
	dir := ovalStorage(t)
	keep := []string{"debian", "alpine"}
	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t), "alpine": alpineStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}
	debian12 := ovalGeneration(t, dir, "debian", "12")
	for _, k := range [][2]string{{"debian", "13"}, {"debian", "12"}, {"alpine", "3.24"}, {"alpine", "3.23"}} {
		if m := ovalGeneration(t, dir, k[0], k[1]); m.Records == 0 {
			t.Fatalf("first run published no definitions for %s/%s: %+v", k[0], k[1], m)
		}
	}

	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t, "12"), "alpine": alpineStep(t)})
	code, _, stderr := runCLI(t, "ingest", "oval")
	if code != 3 {
		t.Fatalf("second run: exit %d, want 3; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "preparing database") {
		t.Errorf("ingest oval prepared the database:\n%s", stderr)
	}

	if m := ovalGeneration(t, dir, "debian", "12"); m.Generation != debian12.Generation {
		t.Errorf("debian/12 publishes %s after the failed reload, want the earlier %s", m.Generation, debian12.Generation)
	}
	st := ovalStatus(t)
	if s := st["debian/12"]; s.Status != status.Unavailable || !strings.Contains(s.LastError, "404") {
		t.Errorf("debian/12 status = %+v, want unavailable with the 404", s)
	}
	for _, k := range []string{"debian/13", "alpine/3.24", "alpine/3.23"} {
		if s := st[k]; s.Status != status.OK || s.UpstreamVersion != "v0.15.3" {
			t.Errorf("%s status = %+v, want ok with upstreamVersion v0.15.3", k, s)
		}
	}
}

// Spec oval-source, "An OVAL load with a repeated definition ID fails":
// scenario "Repeated definition ID" (TEST-011, OVAL case;
// fix-oval-read-consistency design D4). After a first load of debian/12, a
// run of that one item whose feed repeats a definition exits 1, flags
// debian/12 unavailable with an error naming debian, 12 and the ID, and
// keeps its published generation.
func TestIngestOvalRepeatedDefinitionIDExit1(t *testing.T) {
	dir := ovalStorage(t)
	keep := []string{"debian"}
	withOvalSteps(t, keep, map[string]oval.FetchStep{"debian": debianStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval", "--family", "debian", "--release", "12"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}
	before := ovalGeneration(t, dir, "debian", "12")
	if before.Records == 0 {
		t.Fatalf("first run published no debian/12 definitions: %+v", before)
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

	if m := ovalGeneration(t, dir, "debian", "12"); m.Generation != before.Generation {
		t.Errorf("debian/12 publishes %s after the failed reload, want the earlier %s", m.Generation, before.Generation)
	}
	s := ovalStatus(t)["debian/12"]
	if s.Status != status.Unavailable || !strings.Contains(s.LastError, id) || !strings.Contains(s.LastError, "debian 12") {
		t.Errorf("debian/12 status = %+v, want unavailable naming debian 12 and %s", s, id)
	}
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Release the feed does not hold" (TEST-011, OVAL case at CLI level;
// CR-051, strengthen-test-suite design D6). Oracle's file holds 9 and 10,
// not the configured 8.9: the run exits 1, nothing is published for
// oracle/8.9, and /v1/sources flags it unavailable with an error naming the
// family and the release.
func TestIngestOvalReleaseNotHeldExit1(t *testing.T) {
	dir := ovalStorage(t)
	t.Setenv("VULNFEED_SOURCES_OVAL_ORACLE", "8.9")
	withOvalSteps(t, []string{"oracle"}, map[string]oval.FetchStep{"oracle": oracleStep(t)})
	code, _, stderr := runCLI(t, "ingest", "oval", "--family", "oracle", "--release", "8.9")
	if code != 1 {
		t.Fatalf("exit %d, want 1; stderr:\n%s", code, stderr)
	}
	s, ok := ovalStatus(t)["oracle/8.9"]
	if !ok {
		t.Fatalf("/v1/sources lists no oracle/8.9: %v", ovalStatus(t))
	}
	if s.Status != status.Unavailable || !strings.Contains(s.LastError, "oracle") || !strings.Contains(s.LastError, "8.9") {
		t.Errorf("oracle/8.9 status = %+v, want unavailable with an error naming oracle and 8.9", s)
	}
	if m := ovalGeneration(t, dir, "oracle", "8.9"); m != (store.Meta{}) {
		t.Errorf("oracle/8.9 published %+v, want nothing", m)
	}
}

// ovalRevisionProbe is the oval source with LoadFile replaced: it records
// goval's config.Revision when an item loads, and loads nothing.
type ovalRevisionProbe struct {
	*oval.Source
	seen string
}

func (p *ovalRevisionProbe) LoadFile(context.Context, *store.Build, ingest.Item) (store.Meta, error) {
	if p.seen == "" {
		p.seen = ovalconfig.Revision
	}
	return store.Meta{}, ingest.ErrUnchanged
}

// Spec ingest-runs, "Source upstream settings are set by ingest only":
// scenario "OVAL revision in place before the first item". goval's fetchers
// send config.Revision in the User-Agent, so ingest sets it before the
// first item loads.
func TestIngestAppliesOvalRevision(t *testing.T) {
	ovalStorage(t)
	old := ovalconfig.Revision
	t.Cleanup(func() { ovalconfig.Revision = old })
	ovalconfig.Revision = ""
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	probe := &ovalRevisionProbe{Source: oval.NewSource(cfg.Sources.OVAL)}
	withSources(t, probe)
	if code, _, stderr := runCLI(t, "ingest", "oval", "--family", "alpine", "--release", "3.24"); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	if probe.seen == "" || probe.seen != probe.UpstreamVersion() {
		t.Errorf("goval config.Revision = %q when the first item loaded, want %q", probe.seen, probe.UpstreamVersion())
	}
}
