package ingest

import (
	"strings"
	"testing"
)

// Spec ingest-runs, "Recorded errors carry no secrets": the redactor removes
// the database password and proxy credentials in every form they can take
// in an error message, and keeps everything else.
func TestRedact(t *testing.T) {
	redact := newRedactor(
		"postgres://vulnfeed_ingest:p%40ss%2Fw0rd@db:5432/vulnfeed",
		"http://us%65r:s%65cret@proxy.internal:3128",
	)
	for _, tc := range []struct {
		name, in string
		gone     []string
		kept     []string
	}{
		{"raw password", "auth failed for password p@ss/w0rd", []string{"p@ss/w0rd"}, []string{"auth failed"}},
		{
			"source DSN, lowercase escapes", "connect postgres://vulnfeed_ingest:p%40ss%2fw0rd@db:5432/vulnfeed?search_path=cve: refused",
			[]string{"p%40ss%2fw0rd", "p%40ss"},
			[]string{"db:5432/vulnfeed?search_path=cve", "refused"},
		},
		{
			"keyword DSN", "host=db user=vulnfeed_ingest password=p@ss/w0rd dbname=vulnfeed",
			[]string{"p@ss/w0rd"},
			[]string{"host=db", "dbname=vulnfeed"},
		},
		{
			"quoted keyword password", "host=db password='p@ss w0rd' dbname=vulnfeed",
			[]string{"p@ss w0rd"},
			[]string{"dbname=vulnfeed"},
		},
		{
			"proxy as written", "proxyconnect tcp: http://us%65r:s%65cret@proxy.internal:3128 refused",
			[]string{"s%65cret", "us%65r:"},
			[]string{"proxy.internal:3128"},
		},
		{"proxy password decoded", "407 for user with password secret", []string{"secret"}, []string{"407"}},
		{
			"unknown URL credentials", "GET https://other:hunter2@mirror.example/feed: 401",
			[]string{"hunter2"},
			[]string{"mirror.example/feed", "401"},
		},
		{
			"plain URLs untouched", "GET https://ghcr.io/v2/vulsio/vuls-data-raw-nvd-api-cve/manifests/latest and https://example.com/a@b",
			nil,
			[]string{"https://ghcr.io/v2/vulsio/vuls-data-raw-nvd-api-cve/manifests/latest", "https://example.com/a@b"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := redact(tc.in)
			for _, g := range tc.gone {
				if strings.Contains(got, g) {
					t.Errorf("redact(%q) = %q still contains %q", tc.in, got, g)
				}
			}
			for _, k := range tc.kept {
				if !strings.Contains(got, k) {
					t.Errorf("redact(%q) = %q lost %q", tc.in, got, k)
				}
			}
		})
	}
}
