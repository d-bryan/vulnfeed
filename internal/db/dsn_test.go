package db

import (
	"strings"
	"testing"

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
