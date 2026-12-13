package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	vulnfeed "github.com/d-bryan/vulnfeed-sdk/sdks/go"
)

// Capability sdk-customization (add-sdk-customization design D4, D5).

// sourcesServer answers listSources with one item whose status the pinned spec
// does not list, and records the User-Agent of the request.
func sourcesServer(t *testing.T, agent *string) *vulnfeed.APIClient {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*agent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"source":"cve","feed":"nvd","enabled":true,"status":"paused"}]}`))
	}))
	t.Cleanup(srv.Close)
	cfg := vulnfeed.NewConfiguration()
	cfg.Servers = vulnfeed.ServerConfigurations{{URL: srv.URL}}
	return vulnfeed.NewAPIClient(cfg)
}

// sdk-customization: Go SDK request
func TestRequestCarriesTheProjectUserAgent(t *testing.T) {
	var agent string
	if _, _, err := sourcesServer(t, &agent).MetaAPI.ListSources(context.Background()).Execute(); err != nil {
		t.Fatal(err)
	}
	if want := "vulnfeed-sdk-go/" + vulnfeed.SDK_VERSION; agent != want {
		t.Fatalf("User-Agent %q, want %q", agent, want)
	}
}

// sdk-customization: New source status
func TestUnknownSourceStatusDecodes(t *testing.T) {
	var agent string
	list, _, err := sourcesServer(t, &agent).MetaAPI.ListSources(context.Background()).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Source != "cve" {
		t.Fatalf("items %+v", list.Items)
	}
}
