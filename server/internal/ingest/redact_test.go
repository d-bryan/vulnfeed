package ingest

import (
	"strings"
	"testing"
)

// Spec ingest-runs, "Recorded errors carry no secrets": the redactor removes
// the proxy credentials in every form they can take in an error message,
// the userinfo of any URL and any keyword-form password, and keeps
// everything else.
func TestRedact(t *testing.T) {
	redact, _ := newRedactors("http://us%65r:s%65cret@proxy.internal:3128")
	for _, tc := range []struct {
		name, in string
		gone     []string
		kept     []string
	}{
		{
			"URL userinfo, lowercase escapes", "connect postgres://vulnfeed_ingest:p%40ss%2fw0rd@db:5432/vulnfeed?search_path=cve: refused",
			[]string{"p%40ss%2fw0rd", "p%40ss"},
			[]string{"db:5432/vulnfeed?search_path=cve", "refused"},
		},
		{
			"keyword password", "host=db user=vulnfeed_ingest password=p@ss/w0rd dbname=vulnfeed",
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

// Spec source-status, "Recorded errors name no database location" (CR-023;
// harden-ingest-runs design D6, owner decision O1), kept after PostgreSQL:
// the record redactor still applies every generic pattern of location, so
// a recorded error drops URL userinfo, password= values, the address in
// "dial tcp <addr>: " and the host in "lookup <host>: ", in every message
// an upstream or Go's net package can give; the log text keeps the hosts,
// and the proxy's host stays in both.
func TestRedactorsKeepGenericPatterns(t *testing.T) {
	const proxy = "http://user:secret@proxy.internal:3128" //nolint:gosec // G101: a fake password
	for _, tc := range []struct {
		name, in string
		gone     []string
		kept     []string
		logKept  string
	}{
		{
			name:    "URL userinfo",
			in:      "GET https://other:hunter2@mirror.example/feed: 401 via " + proxy,
			gone:    []string{"other:", "hunter2", "secret"},
			kept:    []string{"mirror.example/feed", "401", "proxy.internal:3128"},
			logKept: "mirror.example",
		},
		{
			name:    "keyword password",
			in:      "open host=db.internal port=6543 dbname=feeds user=ingester password=pw search_path=cve: timeout",
			gone:    []string{"db.internal", "6543", "feeds", "ingester", "pw "},
			kept:    []string{"search_path=cve", "timeout"},
			logKept: "db.internal",
		},
		{
			name:    "dial tcp",
			in:      "Get \"https://ghcr.io/v2/\": dial tcp mirror.internal:443: connect: connection refused",
			gone:    []string{"mirror.internal:443"},
			kept:    []string{"https://ghcr.io/v2/", "dial tcp ", "connection refused"},
			logKept: "mirror.internal:443",
		},
		{
			name:    "dial tcp IP",
			in:      "dial tcp 10.0.0.9:443: i/o timeout",
			gone:    []string{"10.0.0.9"},
			kept:    []string{"dial tcp ", "i/o timeout"},
			logKept: "10.0.0.9",
		},
		{
			name:    "lookup",
			in:      "dial tcp: lookup mirror.internal on 10.0.0.53:53: no such host",
			gone:    []string{"mirror.internal", "10.0.0.53"},
			kept:    []string{"lookup ", "no such host"},
			logKept: "mirror.internal",
		},
		{
			name:    "upstream dbpath",
			in:      "Failed to open DB. dbtype: sqlite3, dbpath: /tmp/x/cve.sqlite3, err: disk I/O error",
			gone:    []string{"/tmp/x/cve.sqlite3"},
			kept:    []string{"Failed to open DB", "dbtype: sqlite3", "disk I/O error"},
			logKept: "/tmp/x/cve.sqlite3",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forLog, forRecord := newRedactors(proxy)
			got := forRecord(tc.in)
			for _, g := range tc.gone {
				if strings.Contains(got, g) {
					t.Errorf("forRecord(%q)\n= %q\nstill contains %q", tc.in, got, g)
				}
			}
			for _, k := range tc.kept {
				if !strings.Contains(got, k) {
					t.Errorf("forRecord(%q)\n= %q\nlost %q", tc.in, got, k)
				}
			}
			l := forLog(tc.in)
			if !strings.Contains(l, tc.logKept) {
				t.Errorf("forLog(%q) = %q lost %q", tc.in, l, tc.logKept)
			}
			if strings.Contains(l, "secret") || strings.Contains(l, "hunter2") {
				t.Errorf("forLog(%q) = %q keeps a credential", tc.in, l)
			}
		})
	}
}
