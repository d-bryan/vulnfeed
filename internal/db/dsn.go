// Package db holds vulnfeed's own PostgreSQL plumbing: the per-source
// connection strings that select a schema through search_path (ADR-002),
// the preparation ingest runs before loading a source, and password-free
// descriptions of connections for logs and errors.
//
// The upstream libraries open their own connections from the strings this
// package builds; no upstream type appears here.
package db

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SourceSchemas are the schemas of the four sources, in a fixed order.
var SourceSchemas = []string{"cve", "cpe", "oval", "msrc"}

// StatusSchema holds the service's own status table (add-local-deployment
// design D3).
const StatusSchema = "meta"

// Schemas lists every schema preparation creates.
func Schemas() []string { return append(slices.Clone(SourceSchemas), StatusSchema) }

// SourceDSN returns base with search_path set to schema, keeping every other
// parameter. base may be a URL or a keyword/value connection string; schema
// must be one of SourceSchemas.
func SourceDSN(base, schema string) (string, error) {
	if !slices.Contains(SourceSchemas, schema) {
		return "", fmt.Errorf("unknown source schema %q", schema)
	}
	cfg, err := pgxpool.ParseConfig(base)
	if err != nil {
		return "", errors.New("not a valid PostgreSQL connection string")
	}
	if _, ok := cfg.ConnConfig.RuntimeParams["search_path"]; ok {
		return "", errors.New("connection string already sets search_path")
	}

	if isURL(base) {
		u, err := url.Parse(base)
		if err != nil {
			return "", errors.New("not a valid PostgreSQL connection URL")
		}
		q := u.Query()
		q.Set("search_path", schema)
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	return strings.TrimSpace(base) + " search_path=" + schema, nil
}

// Describe returns a description of a connection string for logs and
// errors: host, port, database and user, never the password.
func Describe(dsn string) string {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return "(unparseable connection string)"
	}
	cc := cfg.ConnConfig
	return fmt.Sprintf("host=%s port=%d database=%s user=%s", cc.Host, cc.Port, cc.Database, cc.User)
}

func isURL(s string) bool {
	return strings.HasPrefix(s, "postgres://") || strings.HasPrefix(s, "postgresql://")
}
