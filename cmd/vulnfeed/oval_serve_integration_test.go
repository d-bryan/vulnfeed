//go:build integration

package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	fetchutil "github.com/vulsio/goval-dictionary/fetcher/util"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
)

// ovalHandler builds serve's handler for the configuration in the
// environment, as the read-only serve role.
func ovalHandler(t *testing.T) http.Handler {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeDB)
	return h
}

// ovalGet calls path and decodes a 200 answer into T.
func ovalGet[T any](t *testing.T, h http.Handler, path string) T {
	t.Helper()
	rec := serveGet(t, h, path)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %s", path, rec.Code, rec.Body)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return v
}

// ubuntuStep serves the noble sample for any release.
func ubuntuStep(t *testing.T) oval.FetchStep {
	return func(rel string) (oval.Fetched, error) {
		return oval.Fetched{Files: []fetchutil.FetchResult{
			ovalFile(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", rel, "https://security-metadata.canonical.com/oval/oci.com.ubuntu.noble.cve.oval.xml.bz2"),
		}}, nil
	}
}

// Spec oval-source, "OVAL definitions by package", "OVAL definitions by
// CVE" and "List OVAL advisories"; spec pagination, TEST-012 (OVAL case).
// After fixture loads through `vulnfeed ingest oval`, serve answers all
// three operations, and a cursor walk of listOvalAdvisories at limit=1 and
// at the default returns each advisory once, in order.
func TestServeOvalOperations(t *testing.T) {
	serveDB(t)
	withOvalSteps(t, []string{"debian", "alpine"}, map[string]oval.FetchStep{"debian": debianStep(t), "alpine": alpineStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval"); code != 0 {
		t.Fatalf("ingest: exit %d; stderr:\n%s", code, stderr)
	}
	h := ovalHandler(t)

	// listOvalByPackage is paged (owner decision O9): a walk at limit=1.
	var perl []string
	cursor := ""
	for range 10 {
		path := "/v1/oval/debian/12/packages/libxml-parser-perl?limit=1"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		p := ovalGet[api.Page[oval.OvalDefinition]](t, h, path)
		for _, d := range p.Items {
			perl = append(perl, d.DefinitionID)
		}
		if cursor = p.NextCursor; cursor == "" {
			break
		}
	}
	if len(perl) != 2 || perl[0] >= perl[1] {
		t.Errorf("debian/12 libxml-parser-perl walk = %v, want two definitions in order", perl)
	}
	byCve := ovalGet[oval.OvalDefinitions](t, h, "/v1/oval/debian/12/cves/CVE-2006-10003")
	if len(byCve.Definitions) != 1 || byCve.Definitions[0].Debian == nil || byCve.Definitions[0].Debian.Dsa != "DSA-6182" {
		t.Errorf("debian/12 CVE-2006-10003 = %+v, want the DSA-6182 definition", byCve.Definitions)
	}
	alpine := ovalGet[api.Page[oval.OvalDefinition]](t, h, "/v1/oval/alpine/3.24/packages/busybox")
	if len(alpine.Items) == 0 {
		t.Error("alpine/3.24 busybox: no definitions")
	}
	if page := ovalGet[api.Page[oval.OvalAdvisoryCves]](t, h, "/v1/oval/alpine/3.24/advisories"); len(page.Items) != 0 {
		t.Errorf("alpine/3.24 advisories = %v, want an empty page", page.Items)
	}

	for _, limit := range []string{"1", ""} {
		var got []string
		cursor := ""
		for range 20 {
			path := "/v1/oval/debian/12/advisories?limit=" + limit
			if limit == "" {
				path = "/v1/oval/debian/12/advisories?"
			}
			if cursor != "" {
				path += "&cursor=" + cursor
			}
			p := ovalGet[api.Page[oval.OvalAdvisoryCves]](t, h, path)
			for _, it := range p.Items {
				got = append(got, it.AdvisoryID)
			}
			if cursor = p.NextCursor; cursor == "" {
				break
			}
		}
		if want := []string{"DSA-5527", "DSA-5936", "DSA-6182"}; !slices.Equal(got, want) {
			t.Errorf("walk at limit %q = %v, want %v", limit, got, want)
		}
	}
}

// Spec oval-source, "Only configured releases are served": scenario
// "Release removed from configuration". ubuntu/22.04 is loaded, then
// dropped from sources.oval.ubuntu; after a restart it answers 404 though
// its rows remain, and 24.04 still answers.
func TestServeOvalRemovedRelease(t *testing.T) {
	serveDB(t)
	withOvalSteps(t, []string{"ubuntu"}, map[string]oval.FetchStep{"ubuntu": ubuntuStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval"); code != 0 {
		t.Fatalf("ingest: exit %d; stderr:\n%s", code, stderr)
	}
	if n := ovalDefinitions(t)["ubuntu/22.04"]; n == 0 {
		t.Fatal("ubuntu/22.04 was not loaded")
	}

	t.Setenv("VULNFEED_SOURCES_OVAL_UBUNTU", "24.04")
	h := ovalHandler(t)
	rec := serveGet(t, h, "/v1/oval/ubuntu/22.04/cves/CVE-2024-6387")
	if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Errorf("ubuntu/22.04 after removal = %d %s, want 404 problem+json", rec.Code, rec.Body)
	}
	got := ovalGet[oval.OvalDefinitions](t, h, "/v1/oval/ubuntu/24.04/cves/CVE-2006-10002")
	if len(got.Definitions) != 1 {
		t.Errorf("ubuntu/24.04 CVE-2006-10002: %d definitions, want 1", len(got.Definitions))
	}
	if n := ovalDefinitions(t)["ubuntu/22.04"]; n == 0 {
		t.Error("ubuntu/22.04's rows are gone; removal from configuration must not delete them")
	}
}
