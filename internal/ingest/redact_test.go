package ingest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// Spec ingest-runs, "Recorded errors carry no secrets": the redactor removes
// the database password and proxy credentials in every form they can take
// in an error message, and keeps everything else.
func TestRedact(t *testing.T) {
	redact, _ := newRedactors(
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

// connectError returns the real error pgx gives for dsn, which must not be
// reachable.
func connectError(t *testing.T, dsn string) error {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), dsn)
	if err == nil {
		_ = conn.Close(context.Background())
		t.Fatalf("connected to %s", dsn)
	}
	return err
}

// openDBError wraps err the way the three upstreams' OpenDB do (go-cve
// v0.16.2, go-cpe v0.10.0 and goval v0.15.3 db/rdb.go).
func openDBError(sourceDSN string, err error) string {
	return fmt.Errorf("Failed to open DB. dbtype: %s, dbpath: %s, err: %w", "postgres", sourceDSN, err).Error() //nolint:staticcheck // upstream's capitalised text, copied
}

// Spec source-status, "Recorded errors name no database location":
// scenarios "Connection string in a failure" and "Connection error in a
// failure" (CR-023; harden-ingest-runs design D6, owner decision O1). The
// recorded text loses the ingest connection's host, port, database and
// role in every form, and keeps the rest; the log text keeps the host; the
// proxy's host stays in both.
func TestRedactForRecord(t *testing.T) {
	// Fake credentials the test checks never leak.
	const (
		proxy      = "http://user:secret@proxy.internal:3128"                                   //nolint:gosec // G101: a fake password
		refusedDSN = "postgres://vulnfeed_ingest:pw@127.0.0.1:1/vulnfeed?connect_timeout=2"     //nolint:gosec // G101: a fake password
		invalidDSN = "postgres://vulnfeed_ingest:pw@db.invalid:5432/vulnfeed?connect_timeout=2" //nolint:gosec // G101: a fake password
		urlDSN     = "postgres://vulnfeed_ingest:pw@db.internal:5432/vulnfeed"                  //nolint:gosec // G101: a fake password
	)
	for _, tc := range []struct {
		name, ingestDSN string
		msg             func(t *testing.T, ingestDSN string) string
		gone            []string
		kept            []string
		logKept         string
	}{
		{
			name:      "refused, wrapped by upstream",
			ingestDSN: refusedDSN,
			msg: func(t *testing.T, dsn string) string {
				src, err := db.SourceDSN(dsn, "cve")
				if err != nil {
					t.Fatal(err)
				}
				return openDBError(src, connectError(t, src))
			},
			gone:    []string{"127.0.0.1", "vulnfeed_ingest", "/vulnfeed", "database=vulnfeed", "pw"},
			kept:    []string{"Failed to open DB", "dbtype: postgres", "connection refused"},
			logKept: "127.0.0.1",
		},
		{
			name:      "unresolvable host",
			ingestDSN: invalidDSN,
			msg: func(t *testing.T, dsn string) string {
				return connectError(t, dsn).Error()
			},
			gone:    []string{"db.invalid", "5432", "vulnfeed_ingest", "database=vulnfeed"},
			kept:    []string{"failed to connect to"},
			logKept: "db.invalid",
		},
		{
			name:      "URL DSN in text",
			ingestDSN: urlDSN,
			msg: func(*testing.T, string) string {
				return "migrate: postgres://vulnfeed_ingest:pw@db.internal:5432/vulnfeed?search_path=cve: relation exists via " + proxy
			},
			gone:    []string{"db.internal", "5432", "vulnfeed_ingest", "/vulnfeed", "secret"},
			kept:    []string{"migrate: postgres://", "search_path=cve", "relation exists", "proxy.internal:3128"},
			logKept: "db.internal",
		},
		{
			name:      "keyword DSN in text",
			ingestDSN: "host=db.internal port=6543 dbname=feeds user=ingester password=pw",
			msg: func(*testing.T, string) string {
				return "open host=db.internal port=6543 dbname=feeds user=ingester password=pw search_path=cve: timeout"
			},
			gone:    []string{"db.internal", "6543", "feeds", "ingester", "pw "},
			kept:    []string{"search_path=cve", "timeout"},
			logKept: "db.internal",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			forLog, forRecord := newRedactors(tc.ingestDSN, proxy)
			in := tc.msg(t, tc.ingestDSN)
			got := forRecord(in)
			for _, g := range tc.gone {
				if strings.Contains(got, g) {
					t.Errorf("forRecord(%q)\n= %q\nstill contains %q", in, got, g)
				}
			}
			for _, k := range tc.kept {
				if !strings.Contains(got, k) {
					t.Errorf("forRecord(%q)\n= %q\nlost %q", in, got, k)
				}
			}
			if l := forLog(in); !strings.Contains(l, tc.logKept) {
				t.Errorf("forLog(%q) = %q lost the host %q", in, l, tc.logKept)
			}
		})
	}
}
