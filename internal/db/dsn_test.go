package db

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec database-setup, "One schema per source": source connection string.
func TestSourceDSN(t *testing.T) {
	for _, base := range []string{
		"postgres://vulnfeed_ingest:pw@db.example:6543/vulnfeed?sslmode=disable&application_name=vf",
		"host=db.example port=6543 user=vulnfeed_ingest password=pw dbname=vulnfeed sslmode=disable application_name=vf",
	} {
		t.Run(base[:8], func(t *testing.T) {
			got, err := SourceDSN(base, "oval")
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := pgxpool.ParseConfig(got)
			if err != nil {
				t.Fatalf("SourceDSN output does not parse: %v", err)
			}
			cc := cfg.ConnConfig
			if cc.RuntimeParams["search_path"] != "oval" {
				t.Errorf("search_path = %q, want oval", cc.RuntimeParams["search_path"])
			}
			if cc.Host != "db.example" || cc.Port != 6543 || cc.User != "vulnfeed_ingest" ||
				cc.Password != "pw" || cc.Database != "vulnfeed" || cc.RuntimeParams["application_name"] != "vf" {
				t.Errorf("parameters not kept: host=%s port=%d user=%s db=%s params=%v",
					cc.Host, cc.Port, cc.User, cc.Database, cc.RuntimeParams)
			}
		})
	}

	if _, err := SourceDSN("postgres://u@h/vulnfeed", "public"); err == nil {
		t.Error("SourceDSN accepted schema public; want only the source schemas")
	}
	if _, err := SourceDSN("postgres://[bad", "cve"); err == nil {
		t.Error("SourceDSN accepted an unparseable connection string")
	}
}

// Spec service-config, "Connection attempts time out by default"
// (bound-serve-database-access design D2): SourceDSN and ServeDSN add
// connect_timeout=5 unless the string or PGCONNECT_TIMEOUT sets one; an
// explicit 0 (wait forever) gets 5 too.
func TestConnectTimeoutDefault(t *testing.T) {
	const (
		url = "postgres://vulnfeed_serve:pw@db.example:6543/vulnfeed?sslmode=disable" //nolint:gosec // G101: a fake password the test checks never leaks
		kw  = "host=db.example port=6543 user=vulnfeed_serve password=pw dbname=vulnfeed sslmode=disable"
	)
	builders := map[string]func(string) (string, error){
		"SourceDSN": func(base string) (string, error) { return SourceDSN(base, "cve") },
		"ServeDSN":  ServeDSN,
	}
	for bname, build := range builders {
		for name, tc := range map[string]struct {
			base string
			env  string
			want time.Duration
		}{
			"url, none":           {url, "", 5 * time.Second},
			"keyword, none":       {kw, "", 5 * time.Second},
			"url, own 15":         {url + "&connect_timeout=15", "", 15 * time.Second},
			"keyword, own 15":     {kw + " connect_timeout=15", "", 15 * time.Second},
			"url, explicit 0":     {url + "&connect_timeout=0", "", 5 * time.Second},
			"keyword, explicit 0": {kw + " connect_timeout=0", "", 5 * time.Second},
			"url, env 15":         {url, "15", 15 * time.Second},
			"keyword, env 15":     {kw, "15", 15 * time.Second},
		} {
			t.Run(bname+"/"+name, func(t *testing.T) {
				if tc.env != "" {
					t.Setenv("PGCONNECT_TIMEOUT", tc.env)
				}
				got, err := build(tc.base)
				if err != nil {
					t.Fatal(err)
				}
				cfg, err := pgxpool.ParseConfig(got)
				if err != nil {
					t.Fatalf("output does not parse: %v", err)
				}
				if ct := cfg.ConnConfig.ConnectTimeout; ct != tc.want {
					t.Errorf("ConnectTimeout = %v, want %v", ct, tc.want)
				}
				if tc.env != "" && strings.Contains(got, "connect_timeout") {
					t.Errorf("PGCONNECT_TIMEOUT is set, yet a parameter was added: %s", got)
				}
				if d := Describe(got); strings.Contains(d, "pw") {
					t.Errorf("Describe leaks the password: %s", d)
				}
			})
		}
	}

	if _, err := ServeDSN("postgres://u:s3cret@[bad"); err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("ServeDSN of an unparseable string = %v, want an error naming no password", err)
	}
}

// Spec database-setup, "Passwords never appear in logs or errors".
func TestDescribeHidesPassword(t *testing.T) {
	for _, dsn := range []string{
		"postgres://vulnfeed_serve:s3cret@db.example:6543/vulnfeed",
		"host=db.example port=6543 user=vulnfeed_serve password=s3cret dbname=vulnfeed",
	} {
		got := Describe(dsn)
		for _, want := range []string{"db.example", "6543", "vulnfeed_serve", "vulnfeed"} {
			if !strings.Contains(got, want) {
				t.Errorf("Describe(%q) = %q, missing %q", dsn, got, want)
			}
		}
		if strings.Contains(got, "s3cret") {
			t.Errorf("Describe leaks the password: %q", got)
		}
	}
	if got := Describe("postgres://u:s3cret@[bad"); strings.Contains(got, "s3cret") {
		t.Errorf("Describe leaks the password of an unparseable string: %q", got)
	}
}
