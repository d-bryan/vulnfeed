//go:build contract

// Contract tests of the Go SDK against the Prism mock of the pinned 3.1 spec
// (capability contract-testing; add-contract-testing design D4 to D6).
// Run with make test-contract LANG=go.
package contract

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

func mockURL() string {
	if u := os.Getenv("VULNFEED_MOCK_URL"); u != "" {
		return u
	}
	return "http://127.0.0.1:4010"
}

func client(url string, headers map[string]string) *vulnfeed.APIClient {
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: url}}
	for k, v := range headers {
		cfg.AddDefaultHeader(k, v)
	}
	return vulnfeed.NewAPIClient(cfg)
}

var (
	ctx = context.Background()
	api = client(mockURL(), nil)
)

// check names the operation and the reason unless the call succeeded with 200
// and returned a decoded value.
func check[T any](op string, v *T, resp *http.Response, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %v", op, err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: response %v, want 200", op, resp)
	}
	if v == nil {
		return fmt.Errorf("%s: no decoded value", op)
	}
	return nil
}

// ok fails the test with check's message, so every contract test names its
// operation when the SDK errs, answers other than 200, or decodes nothing.
func ok[T any](t *testing.T, op string, v *T, resp *http.Response, err error) *T {
	t.Helper()
	if e := check(op, v, resp, err); e != nil {
		t.Fatal(e)
	}
	return v
}

// op: listSources
func TestContractListSources(t *testing.T) {
	v, resp, err := api.MetaAPI.ListSources(ctx).Execute()
	ok(t, "listSources", v, resp, err)
}

// op: searchCpes
// A seeded dynamic body: the static placeholder for the float score is out of
// float32 range (tests/README.md, "searchCpes uses a dynamic mock body").
func TestContractSearchCpes(t *testing.T) {
	dynamic := client(mockURL(), map[string]string{"Prefer": "dynamic=true"})
	v, resp, err := dynamic.CpeAPI.SearchCpes(ctx).Title("Go Programming Language").Limit(5).Execute()
	ok(t, "searchCpes", v, resp, err)
}

// op: listCpeVendorProducts
func TestContractListCpeVendorProducts(t *testing.T) {
	v, resp, err := api.CpeAPI.ListCpeVendorProducts(ctx).Limit(5).Execute()
	ok(t, "listCpeVendorProducts", v, resp, err)
}

// op: listCpes
func TestContractListCpes(t *testing.T) {
	v, resp, err := api.CpeAPI.ListCpes(ctx, "golang", "go").Limit(5).Execute()
	ok(t, "listCpes", v, resp, err)
}

// op: listCveAdvisories
func TestContractListCveAdvisories(t *testing.T) {
	v, resp, err := api.CveAPI.ListCveAdvisories(ctx, "cisco").Limit(5).Execute()
	ok(t, "listCveAdvisories", v, resp, err)
}

// op: getCvesBatch
func TestContractGetCvesBatch(t *testing.T) {
	body := *vulnfeed.NewCveBatchRequest([]string{"CVE-2024-3400", "CVE-2024-3094"})
	v, resp, err := api.CveAPI.GetCvesBatch(ctx).CveBatchRequest(body).Execute()
	ok(t, "getCvesBatch", v, resp, err)
}

// op: listCvesByCpe
func TestContractListCvesByCpe(t *testing.T) {
	v, resp, err := api.CveAPI.ListCvesByCpe(ctx).Cpe("cpe:/a:paloaltonetworks:pan-os").Limit(5).Execute()
	ok(t, "listCvesByCpe", v, resp, err)
}

// op: listCveIds
// One call; the static nextCursor is a placeholder and is never followed.
func TestContractListCveIds(t *testing.T) {
	v, resp, err := api.CveAPI.ListCveIds(ctx).Limit(5).Execute()
	ok(t, "listCveIds", v, resp, err)
}

// op: getCve
func TestContractGetCve(t *testing.T) {
	v, resp, err := api.CveAPI.GetCve(ctx, "CVE-2024-3400").Execute()
	ok(t, "getCve", v, resp, err)
}

// op: getKbSupersedence
func TestContractGetKbSupersedence(t *testing.T) {
	v, resp, err := api.MsrcAPI.GetKbSupersedence(ctx, "4503327").Execute()
	ok(t, "getKbSupersedence", v, resp, err)
}

// op: getMsrcVulnerability
func TestContractGetMsrcVulnerability(t *testing.T) {
	v, resp, err := api.MsrcAPI.GetMsrcVulnerability(ctx, "CVE-2024-38063").Execute()
	ok(t, "getMsrcVulnerability", v, resp, err)
}

// op: listOvalAdvisories
func TestContractListOvalAdvisories(t *testing.T) {
	v, resp, err := api.OvalAPI.ListOvalAdvisories(ctx, "debian", "12").Limit(5).Execute()
	ok(t, "listOvalAdvisories", v, resp, err)
}

// op: listOvalByCve
func TestContractListOvalByCve(t *testing.T) {
	v, resp, err := api.OvalAPI.ListOvalByCve(ctx, "debian", "12", "CVE-2024-6387").Arch("x86_64").Execute()
	ok(t, "listOvalByCve", v, resp, err)
}

// op: listOvalByPackage
func TestContractListOvalByPackage(t *testing.T) {
	v, resp, err := api.OvalAPI.ListOvalByPackage(ctx, "debian", "12", "openssl").Arch("x86_64").Limit(5).Execute()
	ok(t, "listOvalByPackage", v, resp, err)
}

// op: getCve
// scenario of contract-testing: Documented not found response
func TestContractGetCveDocumentedNotFound(t *testing.T) {
	// The SDK accepts only application/json; the mock serves the documented 404
	// as application/problem+json only when the request also accepts that.
	notFound := client(mockURL(), map[string]string{"Prefer": "code=404", "Accept": "application/problem+json"})
	_, resp, err := notFound.CveAPI.GetCve(ctx, "CVE-2024-3400").Execute()
	if err == nil {
		t.Fatal("getCve with Prefer: code=404 succeeded")
	}
	status, model := vulnfeed.AsProblem(err, resp)
	if status != http.StatusNotFound || model == nil || model.GetTitle() == "" {
		t.Fatalf("getCve: AsProblem = %d, %+v; want 404 and a titled ErrorModel", status, model)
	}
}

// stub serves one recorded body from test/contract/added-fields (design D6).
func stub(t *testing.T, name string) *vulnfeed.APIClient {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "test", "contract", "added-fields", name))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return client(srv.URL, nil)
}

// scenario of contract-testing: Unparseable response
func TestUnparseableResponseNamesTheOperation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cveId": "CVE-2024-3400", "nvd": [`))
	}))
	t.Cleanup(srv.Close)
	v, resp, err := client(srv.URL, nil).CveAPI.GetCve(ctx, "CVE-2024-3400").Execute()
	e := check("getCve", v, resp, err)
	if e == nil {
		t.Fatal("a truncated getCve body passed the contract check")
	}
	if !strings.HasPrefix(e.Error(), "getCve: ") {
		t.Fatalf("the contract check failed with %q, which does not name getCve", e)
	}
}

// op: listCveIds
// scenario of contract-testing: Added page-level field is ignored
func TestAddedPageLevelFieldIsIgnored(t *testing.T) {
	v, resp, err := stub(t, "list-cve-ids.json").CveAPI.ListCveIds(ctx).Execute()
	page := ok(t, "listCveIds", v, resp, err)
	items := page.GetItems()
	if len(items) != 2 || items[0] != "CVE-2024-3094" || items[1] != "CVE-2024-3400" || page.GetNextCursor() != "Q1ZFLTIwMjQtMzQwMA" {
		t.Fatalf("listCveIds: items %v, nextCursor %q", items, page.GetNextCursor())
	}
}

// op: getCve
// scenario of contract-testing: Added item-level field is ignored
func TestAddedItemLevelFieldIsIgnored(t *testing.T) {
	v, resp, err := stub(t, "get-cve.json").CveAPI.GetCve(ctx, "CVE-2024-3400").Execute()
	cve := ok(t, "getCve", v, resp, err)
	nvd := cve.GetNvd()
	if cve.GetCveId() != "CVE-2024-3400" || len(nvd) != 1 || nvd[0].GetCveId() != "CVE-2024-3400" {
		t.Fatalf("getCve: cveId %q, nvd %+v", cve.GetCveId(), nvd)
	}
}
