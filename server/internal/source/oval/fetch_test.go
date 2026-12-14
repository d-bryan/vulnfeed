package oval

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// refusingProxy records the host of every request sent through it and
// refuses each, so a fetch step fails at once without reaching the network.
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

func newRefusingProxy(t *testing.T) *refusingProxy {
	t.Helper()
	p := &refusingProxy{}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.hosts = append(p.hosts, r.Host) // CONNECT host:443 for https, the host for http
		p.mu.Unlock()
		http.Error(w, "refused by the test proxy", http.StatusForbidden)
	}))
	t.Cleanup(p.Close)
	// goval's fetchers use http.DefaultTransport, which ingest sets up
	// with the proxy (harden-ingest-fetch design D2, O1 b).
	tr := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = tr })
	if err := ingest.SetUpstreamSettings(p.URL); err != nil {
		t.Fatal(err)
	}
	return p
}

// Design D3 (task 6.3): every family has a fetch and a build step, and its
// fetch step calls the upstream fetcher D3 names (the ported one for
// fedora), seen as the first host it asks for. Nothing leaves the machine:
// the proxy refuses every request.
func TestEveryFamilyHasAStep(t *testing.T) {
	want := map[string]string{
		"debian":                 "www.debian.org:443",
		"ubuntu":                 "security-metadata.canonical.com:443",
		"alpine":                 "secdb.alpinelinux.org:443",
		"redhat":                 "access.redhat.com:443",
		"oracle":                 "linux.oracle.com:443",
		"amazon":                 "cdn.amazonlinux.com:443",
		"fedora":                 "dl.fedoraproject.org:443",
		"suse-enterprise-server": "ftp.suse.com:443",
		"opensuse-leap":          "ftp.suse.com:443",
	}
	if len(want) != len(families) {
		t.Fatalf("%d families, %d expected hosts", len(families), len(want))
	}
	for i := range families {
		f := &families[i]
		t.Run(f.name, func(t *testing.T) {
			if f.fetch == nil || f.build == nil {
				t.Fatalf("fetch step set %v, build step set %v; want both", f.fetch != nil, f.build != nil)
			}
			p := newRefusingProxy(t)
			rel := f.releases(defaultOVAL)[0]
			if _, err := f.fetch(rel); err == nil {
				t.Fatal("the fetch succeeded through a proxy that refuses everything")
			}
			hosts := p.seen()
			if len(hosts) == 0 || hosts[0] != want[f.name] {
				t.Errorf("%s/%s asked for %v first, want %s", f.name, rel, hosts, want[f.name])
			}
		})
	}
}
