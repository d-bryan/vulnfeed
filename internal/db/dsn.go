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

// SourceSchemas are the PostgreSQL schemas of the sources that still store
// their data there, in a fixed order. msrc keeps its data under storage.dir
// and has no schema; a database that already holds an msrc schema keeps it,
// and nothing reads or drops it.
var SourceSchemas = []string{"cve", "cpe", "oval"}

// StatusSchema holds the service's own status table (add-local-deployment
// design D3).
const StatusSchema = "meta"

// Schemas lists every schema preparation creates.
func Schemas() []string { return append(slices.Clone(SourceSchemas), StatusSchema) }

// defaultConnectTimeout is the connect_timeout, in seconds, of a serve or
// per-source connection string that sets none (bound-serve-database-access
// design D2, O1). pgconn applies it to the whole connection process, DNS,
// TCP and startup, so a host that never answers fails within it.
const defaultConnectTimeout = "5"

// SourceDSN returns base with search_path set to schema, and connect_timeout
// set to 5 seconds when neither base nor PGCONNECT_TIMEOUT sets one, keeping
// every other parameter. base may be a URL or a keyword/value connection
// string; schema must be one of SourceSchemas.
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
	return withParams(base, cfg, "search_path", schema)
}

// ServeDSN returns base, serve's own connection string, with connect_timeout
// set to 5 seconds when neither base nor PGCONNECT_TIMEOUT sets one
// (bound-serve-database-access design D2). An explicit connect_timeout=0
// cannot be told from an unset one through the parsed configuration, and
// gets 5 seconds as well: waiting forever is what this default removes.
func ServeDSN(base string) (string, error) {
	cfg, err := pgxpool.ParseConfig(base)
	if err != nil {
		return "", errors.New("not a valid PostgreSQL connection string")
	}
	return withParams(base, cfg)
}

// withParams returns base with each key/value pair of kv set, plus the
// default connect_timeout when cfg, parsed from base, has none. cfg reflects
// both the string and PGCONNECT_TIMEOUT, so an operator's value from either
// place is kept. A URL gets query parameters; a keyword/value string gets
// pairs appended, which pgconn reads after any earlier pair of the same key.
func withParams(base string, cfg *pgxpool.Config, kv ...string) (string, error) {
	if cfg.ConnConfig.ConnectTimeout == 0 {
		kv = append(kv, "connect_timeout", defaultConnectTimeout)
	}
	if len(kv) == 0 {
		return base, nil
	}
	if isURL(base) {
		u, err := url.Parse(base)
		if err != nil {
			return "", errors.New("not a valid PostgreSQL connection URL")
		}
		q := u.Query()
		for i := 0; i < len(kv); i += 2 {
			q.Set(kv[i], kv[i+1])
		}
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	var b strings.Builder
	b.WriteString(strings.TrimSpace(base))
	for i := 0; i < len(kv); i += 2 {
		b.WriteString(" " + kv[i] + "=" + kv[i+1])
	}
	return b.String(), nil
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
