package cve

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/vulsio/go-cve-dictionary/fetcher"

	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// refusingProxy records the host of every request sent through it and
// refuses each, so a fetch fails at once without reaching the network.
type refusingProxy struct {
	*httptest.Server
	mu    sync.Mutex
	hosts []string
}

func (p *refusingProxy) seen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.hosts)
}

// newRefusingProxy starts the proxy and sets it up as ingest does, through
// ingest.SetUpstreamSettings; the default transport is restored after the
// test. It fails the test before any fetch if the transport would not send
// a GHCR request through the proxy, so a broken setup cannot reach the
// network.
func newRefusingProxy(t *testing.T) *refusingProxy {
	t.Helper()
	p := &refusingProxy{}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.hosts = append(p.hosts, r.Host) // CONNECT host:443 for https
		p.mu.Unlock()
		http.Error(w, "refused by the test proxy", http.StatusForbidden)
	}))
	t.Cleanup(p.Close)
	tr := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = tr })
	if err := ingest.SetUpstreamSettings(p.URL); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://ghcr.io/v2/", nil)
	if err != nil {
		t.Fatal(err)
	}
	dt, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatalf("http.DefaultTransport is %T", http.DefaultTransport)
	}
	if u, err := dt.Proxy(req); err != nil || u == nil || u.Host != p.Listener.Addr().String() {
		t.Fatalf("the default transport would not use the test proxy: %v, %v", u, err)
	}
	// Upstream's fetch makes its temporary directory here.
	t.Setenv("TMPDIR", t.TempDir())
	return p
}

// Spec service-config, "The ingest proxy covers every fetch": scenario
// "GHCR fetch through the proxy". With http-proxy empty, go-cve's GHCR
// fetch takes its no-proxy branch (fetcher/fetcher.go FetchFromGHCR at
// v0.16.2) and reaches ghcr.io through http.DefaultTransport, which
// carries ingest.http_proxy.
func TestGHCRFetchUsesProxy(t *testing.T) {
	p := newRefusingProxy(t)
	if _, err := fetcher.FetchFromGHCR("vuls-data-raw-paloalto-json"); err == nil {
		t.Fatal("the GHCR fetch succeeded through a proxy that refuses everything")
	}
	if hosts := p.seen(); len(hosts) == 0 || hosts[0] != "ghcr.io:443" {
		t.Errorf("the proxy saw %v, want ghcr.io:443 first", hosts)
	}
}
