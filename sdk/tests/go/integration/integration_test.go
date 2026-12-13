//go:build integration

// Integration tests of the Go SDK against the local fixture stack: every
// scenario of capability sdk-scenarios, and the kb-superseded example
// (capability integration-testing; add-integration-testing design D6, D7).
// Identifiers and values come only from test/fixtures/expected.yaml.
// Run with make test-integration LANG=go.
package integration

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
	"gopkg.in/yaml.v3"
)

type expected struct {
	Sources struct {
		Enabled  []string `yaml:"enabled"`
		Disabled []string `yaml:"disabled"`
	} `yaml:"sources"`
	CVE struct {
		Known   string   `yaml:"known"`
		Feeds   []string `yaml:"feeds"`
		Unknown string   `yaml:"unknown"`
	} `yaml:"cve"`
	CPE struct {
		Known      string   `yaml:"known"`
		Title      string   `yaml:"title"`
		FirstMatch string   `yaml:"firstMatch"`
		CveIDs     []string `yaml:"cveIds"`
	} `yaml:"cpe"`
	OVAL struct {
		Family              string   `yaml:"family"`
		Release             string   `yaml:"release"`
		Package             string   `yaml:"package"`
		DefinitionIDs       []string `yaml:"definitionIds"`
		UnconfiguredRelease string   `yaml:"unconfiguredRelease"`
	} `yaml:"oval"`
	KB struct {
		Known        string   `yaml:"known"`
		SupersededBy []string `yaml:"supersededBy"`
		Current      string   `yaml:"current"`
	} `yaml:"kb"`
	MSRC struct {
		CVE     string `yaml:"cve"`
		Product string `yaml:"product"`
		Article string `yaml:"article"`
	} `yaml:"msrc"`
}

const repo = "../../.."

var (
	ctx     = context.Background()
	want    = load()
	full    = client(env("VULNFEED_URL", "http://127.0.0.1:8080"))
	partial = client(env("VULNFEED_PARTIAL_URL", "http://127.0.0.1:8081"))
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func load() expected {
	var e expected
	raw, err := os.ReadFile(filepath.Join(repo, "test", "fixtures", "expected.yaml"))
	if err != nil {
		panic(err)
	}
	if err := yaml.Unmarshal(raw, &e); err != nil {
		panic(err)
	}
	return e
}

func client(url string) *vulnfeed.APIClient {
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	return vulnfeed.NewAPIClient(cfg)
}

// problem fails unless the call failed with the given status and a typed ErrorModel.
func problem(t *testing.T, wantStatus int, resp *http.Response, err error) *vulnfeed.ErrorModel {
	t.Helper()
	if err == nil {
		t.Fatalf("the call succeeded, want status %d", wantStatus)
	}
	status, model := vulnfeed.AsProblem(err, resp)
	if status != wantStatus || model == nil {
		t.Fatalf("status %d, ErrorModel %v; want %d and an ErrorModel", status, model, wantStatus)
	}
	return model
}

func label(s vulnfeed.SourceStatus) string {
	parts := []string{s.Source}
	for _, p := range []*string{s.Feed, s.Release} {
		if p != nil && *p != "" {
			parts = append(parts, *p)
		}
	}
	return strings.Join(parts, "/")
}

func statuses(t *testing.T, api *vulnfeed.APIClient) map[string]string {
	t.Helper()
	list, _, err := api.MetaAPI.ListSources(ctx).Execute()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, s := range list.GetItems() {
		out[label(s)] = s.Status
	}
	return out
}

// scenario: Every configured source is listed
func TestEveryConfiguredSourceIsListed(t *testing.T) {
	got := statuses(t, full)
	for _, item := range want.Sources.Enabled {
		if got[item] != "ok" {
			t.Errorf("%s: status %q, want ok", item, got[item])
		}
	}
	for _, item := range want.Sources.Disabled {
		if got[item] != "disabled" {
			t.Errorf("%s: status %q, want disabled", item, got[item])
		}
	}
}

// scenario: Known CVE has records from its feeds
func TestKnownCveHasRecordsFromItsFeeds(t *testing.T) {
	cve, _, err := full.CveAPI.GetCve(ctx, want.CVE.Known).Execute()
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{
		"nvd": len(cve.Nvd), "vulncheck": len(cve.Vulncheck), "euvd": len(cve.Euvd), "cisco": len(cve.Cisco),
		"paloalto": len(cve.Paloalto), "mitre": len(cve.Mitre), "fortinet": len(cve.Fortinet), "jvn": len(cve.Jvn),
	}
	for _, feed := range want.CVE.Feeds {
		if counts[feed] == 0 {
			t.Errorf("feed %s has no record", feed)
		}
	}
	for _, item := range want.Sources.Disabled {
		if feed, ok := strings.CutPrefix(item, "cve/"); ok && counts[feed] != 0 {
			t.Errorf("disabled feed %s has %d records", feed, counts[feed])
		}
	}
}

// scenario: Unknown CVE ID is not found
func TestUnknownCveIdIsNotFound(t *testing.T) {
	_, resp, err := full.CveAPI.GetCve(ctx, want.CVE.Unknown).Execute()
	problem(t, http.StatusNotFound, resp, err)
}

// scenario: Malformed CVE ID is rejected
func TestMalformedCveIdIsRejected(t *testing.T) {
	_, resp, err := full.CveAPI.GetCve(ctx, "CVE-12").Execute()
	if model := problem(t, http.StatusUnprocessableEntity, resp, err); len(model.Errors) == 0 {
		t.Fatal("the ErrorModel has no errors entry")
	}
}

// scenario: Batch leaves out unknown IDs
func TestBatchLeavesOutUnknownIds(t *testing.T) {
	body := *vulnfeed.NewCveBatchRequest([]string{want.CVE.Known, want.CVE.Unknown})
	batch, _, err := full.CveAPI.GetCvesBatch(ctx).CveBatchRequest(body).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Cves) != 1 || batch.Cves[0].CveId != want.CVE.Known {
		t.Fatalf("cves = %d entries, want one for the known CVE", len(batch.Cves))
	}
}

// scenario: Batch over the limit
func TestBatchOverTheLimit(t *testing.T) {
	ids := make([]string, 51)
	for i := range ids {
		ids[i] = fmt.Sprintf("CVE-2000-%04d", 1000+i)
	}
	_, resp, err := full.CveAPI.GetCvesBatch(ctx).CveBatchRequest(*vulnfeed.NewCveBatchRequest(ids)).Execute()
	problem(t, http.StatusUnprocessableEntity, resp, err)
}

// scenario: Paging with a small limit
func TestPagingWithASmallLimit(t *testing.T) {
	var got []string
	cursor := ""
	for pages := 0; ; pages++ {
		if pages > 1000 {
			t.Fatal("more than 1000 pages")
		}
		req := full.CveAPI.ListCveIds(ctx).Cpe(want.CPE.Known).Limit(2)
		if cursor != "" {
			req = req.Cursor(cursor)
		}
		page, _, err := req.Execute()
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Items) > 2 {
			t.Fatalf("a page of %d items with limit 2", len(page.Items))
		}
		got = append(got, page.Items...)
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	sameSet(t, got, want.CPE.CveIDs)
}

// sameSet fails unless got holds every wanted value exactly once and nothing else.
func sameSet(t *testing.T, got, wanted []string) {
	t.Helper()
	g, w := slices.Clone(got), slices.Clone(wanted)
	sort.Strings(g)
	sort.Strings(w)
	if !slices.Equal(g, w) {
		t.Fatalf("got %v, want each of %v exactly once", g, w)
	}
}

// scenario: Title search finds the known CPE
func TestTitleSearchFindsTheKnownCpe(t *testing.T) {
	res, _, err := full.CpeAPI.SearchCpes(ctx).Title(want.CPE.Title).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Matches) == 0 || res.Matches[0].Uri != want.CPE.FirstMatch {
		t.Fatalf("first match %v, want %s", res.Matches, want.CPE.FirstMatch)
	}
}

// scenario: Known CPE lists its CVEs
func TestKnownCpeListsItsCves(t *testing.T) {
	var got []string
	cursor := ""
	for {
		req := full.CveAPI.ListCvesByCpe(ctx).Cpe(want.CPE.Known)
		if cursor != "" {
			req = req.Cursor(cursor)
		}
		page, _, err := req.Execute()
		if err != nil {
			t.Fatal(err)
		}
		for _, cve := range page.Items {
			got = append(got, cve.CveId)
		}
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	sameSet(t, got, want.CPE.CveIDs)
}

func definitions(t *testing.T, api *vulnfeed.APIClient, release string) ([]string, *http.Response, error) {
	t.Helper()
	var got []string
	cursor := ""
	for {
		req := api.OvalAPI.ListOvalByPackage(ctx, want.OVAL.Family, release, want.OVAL.Package)
		if cursor != "" {
			req = req.Cursor(cursor)
		}
		page, resp, err := req.Execute()
		if err != nil {
			return nil, resp, err
		}
		for _, d := range page.Items {
			got = append(got, d.DefinitionId)
		}
		if page.NextCursor == nil {
			return got, resp, nil
		}
		cursor = *page.NextCursor
	}
}

// scenario: Known package lists its definitions
func TestKnownPackageListsItsDefinitions(t *testing.T) {
	got, _, err := definitions(t, full, want.OVAL.Release)
	if err != nil {
		t.Fatal(err)
	}
	sameSet(t, got, want.OVAL.DefinitionIDs)
}

// scenario: Unconfigured release is not found
func TestUnconfiguredReleaseIsNotFound(t *testing.T) {
	_, resp, err := definitions(t, full, want.OVAL.UnconfiguredRelease)
	problem(t, http.StatusNotFound, resp, err)
}

// scenario: Superseding KBs in ascending order
func TestSupersedingKbsInAscendingOrder(t *testing.T) {
	s, _, err := full.MsrcAPI.GetKbSupersedence(ctx, want.KB.Known).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(s.SupersededBy.KbIds, want.KB.SupersededBy) {
		t.Fatalf("kbIds %v, want %v", s.SupersededBy.KbIds, want.KB.SupersededBy)
	}
}

// scenario: KB prefix is rejected
func TestKbPrefixIsRejected(t *testing.T) {
	_, resp, err := full.MsrcAPI.GetKbSupersedence(ctx, "KB"+want.KB.Known).Execute()
	problem(t, http.StatusUnprocessableEntity, resp, err)
}

// scenario: Current KB has no supersedence
func TestCurrentKbHasNoSupersedence(t *testing.T) {
	_, resp, err := full.MsrcAPI.GetKbSupersedence(ctx, want.KB.Current).Execute()
	problem(t, http.StatusNotFound, resp, err)
}

// scenario: Known CVE lists fixing KBs
func TestKnownCveListsFixingKbs(t *testing.T) {
	v, _, err := full.MsrcAPI.GetMsrcVulnerability(ctx, want.MSRC.CVE).Execute()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range v.Products {
		if p.Name != want.MSRC.Product {
			continue
		}
		for _, kb := range p.Kbs {
			if kb.Article == want.MSRC.Article {
				return
			}
		}
		t.Fatalf("product %s has no KB %s", p.Name, want.MSRC.Article)
	}
	t.Fatalf("no product %s", want.MSRC.Product)
}

// scenario: Raw response exposes status and content type
func TestRawResponseExposesStatusAndContentType(t *testing.T) {
	_, resp, err := full.MetaAPI.ListSources(ctx).Execute()
	if err != nil {
		t.Fatal(err)
	}
	media, _, _ := strings.Cut(resp.Header.Get("Content-Type"), ";")
	if resp.StatusCode != http.StatusOK || strings.TrimSpace(media) != "application/json" {
		t.Fatalf("status %d, Content-Type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}

// scenario: Partial server reports OVAL never loaded
func TestPartialServerReportsOvalNeverLoaded(t *testing.T) {
	got := statuses(t, partial)
	release := "oval/" + want.OVAL.Family + "/" + want.OVAL.Release
	if got[release] != "never-loaded" {
		t.Fatalf("%s: status %q, want never-loaded", release, got[release])
	}
}

// scenario: OVAL query before load is empty
func TestOvalQueryBeforeLoadIsEmpty(t *testing.T) {
	page, _, err := partial.OvalAPI.ListOvalByPackage(ctx, want.OVAL.Family, want.OVAL.Release, want.OVAL.Package).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatalf("items %d, nextCursor %v; want an empty last page", len(page.Items), page.NextCursor)
	}
}

// example builds examples/go/kb-superseded and runs it with one argument; it
// runs the binary itself, because go run reports every failure as exit 1.
func example(t *testing.T, arg string) (string, int) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "kb-superseded")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = filepath.Join(repo, "examples", "go", "kb-superseded")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, arg)
	cmd.Env = append(os.Environ(), "VULNFEED_URL="+env("VULNFEED_URL", "http://127.0.0.1:8080"))
	out, err := cmd.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out)), code
}

func newest(ids []string) string {
	best := 0
	for _, id := range ids {
		if n, _ := strconv.Atoi(id); n > best {
			best = n
		}
	}
	return strconv.Itoa(best)
}

// sdk-examples: Superseded KB
func TestExampleSupersededKb(t *testing.T) {
	out, code := example(t, want.KB.Known)
	if w := "KB" + want.KB.Known + " is superseded; newest replacement: KB" + newest(want.KB.SupersededBy); out != w || code != 0 {
		t.Fatalf("output %q, exit %d; want %q, 0", out, code, w)
	}
}

// sdk-examples: Current KB
func TestExampleCurrentKb(t *testing.T) {
	out, code := example(t, want.KB.Current)
	if w := "KB" + want.KB.Current + " is current"; out != w || code != 0 {
		t.Fatalf("output %q, exit %d; want %q, 0", out, code, w)
	}
}

// sdk-examples: Invalid KB argument
func TestExampleInvalidKbArgument(t *testing.T) {
	out, code := example(t, "KBabc")
	if out != "invalid KB: KBabc" || code != 1 {
		t.Fatalf("output %q, exit %d; want %q, 1", out, code, "invalid KB: KBabc")
	}
}
